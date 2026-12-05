package ge.mo.lin.feature.game.pool

import ge.mo.lin.common.util.runCatchingCancellable
import ge.mo.lin.common.network.ApiService
import ge.mo.lin.common.network.PoolAimRequest
import ge.mo.lin.common.network.PoolFrameRequest
import ge.mo.lin.common.network.PoolGame
import ge.mo.lin.common.network.PoolShotRequest
import ge.mo.lin.common.network.PoolStrikeRequest
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.isActive
import kotlinx.coroutines.launch
import retrofit2.HttpException

/**
 * 私聊 1v1 联机台球（出杆方权威，服务端只做回合/转发）：
 *
 * - 瞄准：出杆方节流上传 AIM（方向/力度/加塞，自由球阶段附带母球位置）；
 *   对端只记目标，由 [PoolGameView] 在渲染线程平滑转过去，所以看到的是连续的杆而不是跳格。
 * - 出杆：本地先播推杆动画并出球，同时上传 STRIKE（出杆前静止台面 + 杆号 shotNo）。
 * - 滚动：出杆方按固定节奏上传 FRAME（位置 + 速度 + 角速度 + 物理子步号 step）。
 *   对端用同一套物理回放，并在本地子步追到 step 时整体套用该帧，时间轴对齐，几乎无跳变。
 * - 结算：出杆方停球后上传 SHOT（规则裁决后的静止台面），对端以它为准校准。
 */
class OnlinePoolGameRepository(
    private val view: PoolGameView,
    private val api: ApiService,
    private val scope: CoroutineScope,
    private val onRemoteGame: (PoolGame) -> Unit,
    private val onError: (Throwable) -> Unit,
) : PoolGameRepository {

    private val local = LocalPoolGameRepository(view)

    @Volatile private var gameId: String = ""
    @Volatile private var revision: String? = null
    @Volatile private var canShoot: Boolean = false
    @Volatile private var lastLiveSeq: Long = -1L
    @Volatile private var uploading: Boolean = false
    @Volatile private var striking: Boolean = false
    @Volatile private var aimDirty: Boolean = false
    @Volatile private var frameUploading: Boolean = false

    /** 服务端不认识 placing/cueNx 字段（未部署）时关掉摆球同步，避免瞄准请求整体被拒。 */
    @Volatile private var placementSyncSupported = true

    /** 已经开始回放的对端杆号；0 表示服务端没回传杆号（旧版本），退回按「是否在回放」判断。 */
    @Volatile private var replayedShotNo = -1

    @Volatile private var lastStatus = ""

    /** 已经套用过的结算快照（避免同一份快照反复重置台面）。 */
    @Volatile private var appliedSettledAt = ""

    private var aimJob: Job? = null
    private var frameJob: Job? = null

    init {
        view.onAimGesture = { markAimDirty() }
        view.onShotSettled = settle@{
            if (!striking) {
                // 对端那一杆本地回放结束：等对端结算快照校准，本地不上传
                return@settle
            }
            val id = gameId
            if (id.isBlank() || uploading) return@settle
            val aim = view.aimOffsetDegrees().toDouble()
            val power = view.powerPercent() / 100.0
            val spin = view.spinPoint()
            val stateJson = view.exportSyncStateJson()
            uploading = true
            scope.launch {
                var attempt = 0
                while (true) {
                    val result = runCatchingCancellable {
                        api.poolShot(
                            id,
                            PoolShotRequest(
                                aimDeg = aim,
                                power = power,
                                spinX = spin[0].toDouble(),
                                spinY = spin[1].toDouble(),
                                stateJson = stateJson,
                            ),
                            revision = null,
                        )
                    }
                    val env = result.getOrNull()
                    if (env != null) {
                        val g = env.data
                        revision = g.updatedAt.takeIf { it.isNotBlank() }
                        lastLiveSeq = maxOf(lastLiveSeq, g.liveSeq)
                        appliedSettledAt = g.updatedAt
                        striking = false
                        uploading = false
                        applyMeta(g)
                        onRemoteGame(g)
                        break
                    }
                    // 结算是回合交接的唯一依据：网络抖动时重试几次，别让双方卡住
                    if (++attempt >= SETTLE_RETRIES || !isActive) {
                        striking = false
                        uploading = false
                        result.exceptionOrNull()?.let(onError)
                        break
                    }
                    delay(SETTLE_RETRY_MS * attempt)
                }
            }
        }
        aimJob = scope.launch {
            while (isActive) {
                delay(AIM_SYNC_MS)
                if (!canShoot || striking || uploading || view.isBallMoving()) continue
                if (!aimDirty) continue
                aimDirty = false
                pushAim()
            }
        }
        frameJob = scope.launch {
            while (isActive) {
                delay(FRAME_SYNC_MS)
                if (!striking || uploading || frameUploading) continue
                if (!view.isBallMoving()) continue
                val id = gameId
                if (id.isBlank()) continue
                val stateJson = view.exportFrameJson()
                frameUploading = true
                runCatchingCancellable {
                    api.poolFrame(id, PoolFrameRequest(stateJson = stateJson), revision = null)
                }.onSuccess { env ->
                    val g = env.data
                    revision = g.updatedAt.takeIf { it.isNotBlank() }
                    lastLiveSeq = maxOf(lastLiveSeq, g.liveSeq)
                }
                frameUploading = false
            }
        }
    }

    fun bindGameId(id: String) {
        gameId = id
    }

    private suspend fun pushAim() {
        val id = gameId
        if (id.isBlank() || !canShoot) return
        val dir = view.aimDirection()
        val spin = view.spinPoint()
        val place = if (placementSyncSupported) view.placementState() else null
        runCatchingCancellable {
            api.poolAim(
                id,
                PoolAimRequest(
                    aimDx = dir[0].toDouble(),
                    aimDy = dir[1].toDouble(),
                    aimOffsetDeg = view.aimOffsetDegrees().toDouble(),
                    power = view.powerPercent() / 100.0,
                    spinX = spin[0].toDouble(),
                    spinY = spin[1].toDouble(),
                    placing = place != null,
                    cueNx = place?.get(0)?.toDouble(),
                    cueNy = place?.get(1)?.toDouble(),
                ),
                // 瞄准高频：不带 revision，避免 409 打断
                revision = null,
            )
        }.onSuccess { env ->
            val g = env.data
            revision = g.updatedAt.takeIf { it.isNotBlank() }
            lastLiveSeq = maxOf(lastLiveSeq, g.liveSeq)
        }.onFailure { e ->
            if (place != null && e is HttpException && e.code() == 400) {
                placementSyncSupported = false
                aimDirty = true
            }
        }
        // 瞄准失败不弹 tip，下一拍再试
    }

    /** 回合/可操作状态（每次服务端回包都要更新）。 */
    private fun applyMeta(g: PoolGame) {
        gameId = g.id.ifBlank { gameId }
        revision = g.updatedAt.takeIf { it.isNotBlank() }
        canShoot = g.status == "PLAYING" && g.canShoot && g.phase != "ROLLING"
        view.inputEnabled = canShoot && !striking && !view.isBallMoving() && !view.isRemoteReplaying()
    }

    fun applyRemote(g: PoolGame) {
        val prevStatus = lastStatus
        lastStatus = g.status
        applyMeta(g)
        // 再战：服务端清空台面并重掷先手 → 本地重新摆球
        if (g.status == "PLAYING" && g.stateJson.isBlank() &&
            (prevStatus == "FINISHED" || prevStatus == "DRAW")
        ) {
            replayedShotNo = -1
            appliedSettledAt = ""
            view.post {
                view.resetBallsIfStopped()
                view.seedCurrentSeat(turnSeat(g))
                view.inputEnabled = canShoot
            }
            return
        }
        // 开局/再战尚无台面快照：按服务端 turnUserId 写入先手座位（服务端在对方接受时随机决定）
        if (g.status == "PLAYING" && g.stateJson.isBlank() &&
            (g.phase == "IDLE" || g.phase == "" || g.phase == "SETTLED" || g.phase == "AIMING")
        ) {
            if (!view.isBallMoving()) view.seedCurrentSeat(turnSeat(g))
        }
        // 自己出的杆：滚动/结算都由本地权威，忽略回声
        if (striking || uploading) {
            lastLiveSeq = maxOf(lastLiveSeq, g.liveSeq)
            return
        }
        val fresh = g.liveSeq > lastLiveSeq
        when (g.phase) {
            "AIMING" -> {
                if (!fresh) return
                lastLiveSeq = g.liveSeq
                if (canShoot || g.shooterUserId.isBlank() || isMine(g)) return
                if (view.isBallMoving()) return
                view.applyRemoteAim(
                    g.aimDx.toFloat(),
                    g.aimDy.toFloat(),
                    g.power.toFloat().coerceIn(0f, 1f),
                    g.spinX.toFloat(),
                    g.spinY.toFloat(),
                )
                if (g.placing) view.applyRemotePlacement(g.cueNx.toFloat(), g.cueNy.toFloat())
            }
            "ROLLING" -> {
                if (!fresh) return
                lastLiveSeq = g.liveSeq
                if (isMine(g) || g.stateJson.isBlank()) return
                val meta = SyncMeta.of(g.stateJson)
                val newShot = when {
                    meta.shotNo > 0 -> meta.shotNo != replayedShotNo
                    else -> !view.isRemoteReplaying()
                }
                if (newShot) {
                    replayedShotNo = meta.shotNo
                    if (meta.step <= 0L) {
                        // 出杆瞬间的静止台面：对齐后用同一套物理回放（含推杆动画）
                        view.post {
                            view.applySyncStateJson(g.stateJson)
                            val ok = view.replayStrike(
                                g.aimDx.toFloat(),
                                g.aimDy.toFloat(),
                                g.power.toFloat().coerceIn(0f, 1f),
                                g.spinX.toFloat(),
                                g.spinY.toFloat(),
                                meta.shotNo,
                            )
                            if (!ok) view.queueRemoteFrame(g.stateJson)
                            view.inputEnabled = false
                        }
                    } else {
                        // 错过了出杆瞬间：从这一帧接着模拟
                        view.post {
                            view.queueRemoteFrame(g.stateJson)
                            view.inputEnabled = false
                        }
                    }
                } else if (meta.step > 0L) {
                    view.post { view.queueRemoteFrame(g.stateJson) }
                }
            }
            "SETTLED", "IDLE", "" -> {
                lastLiveSeq = maxOf(lastLiveSeq, g.liveSeq)
                if (g.stateJson.isBlank()) {
                    if (g.status == "PLAYING" && !view.isBallMoving()) {
                        // 联机无台面快照时只同步先手，禁止整桌 reset（否则会冲掉开球摆位）
                        view.post { view.seedCurrentSeat(turnSeat(g)) }
                    }
                    return
                }
                if (g.updatedAt.isNotBlank() && g.updatedAt == appliedSettledAt) return
                // 本地还在回放这杆：等回放跑完再校准（下一次轮询会再带来同一份快照）
                if (view.isBallMoving() || view.isRemoteReplaying()) return
                view.post {
                    if (view.applySyncStateJson(g.stateJson)) {
                        appliedSettledAt = g.updatedAt
                        view.inputEnabled = canShoot
                    }
                }
            }
        }
    }

    private fun isMine(g: PoolGame): Boolean {
        val mine = if (g.mySeat == PLAYER_B) g.guestUserId else g.hostUserId
        return g.shooterUserId.isNotBlank() && g.shooterUserId == mine
    }

    fun release() {
        aimJob?.cancel()
        aimJob = null
        frameJob?.cancel()
        frameJob = null
        view.onShotSettled = null
        view.onAimGesture = null
        view.inputEnabled = true
    }

    private fun markAimDirty() {
        if (canShoot && !striking) aimDirty = true
    }

    /** host=座位0 / guest=座位1，与 [PoolGame.mySeat] 一致。 */
    private fun turnSeat(g: PoolGame): Int =
        if (g.turnUserId.isNotBlank() && g.turnUserId == g.guestUserId) PLAYER_B else PLAYER_A

    override fun snapshot(): PoolGameUiState = local.snapshot()

    override fun setOnStateChanged(callback: (() -> Unit)?) = local.setOnStateChanged(callback)

    override fun setOnAimChanged(callback: ((Float) -> Unit)?) {
        local.setOnAimChanged { deg ->
            markAimDirty()
            callback?.invoke(deg)
        }
    }

    override fun aimDegrees(): Float = local.aimDegrees()

    override fun setAimDegrees(degrees: Float) {
        if (!canShoot) return
        local.setAimDegrees(degrees)
        markAimDirty()
    }

    override fun rotateAim(degrees: Float) {
        if (!canShoot) return
        local.rotateAim(degrees)
        markAimDirty()
    }

    override fun powerPercent(): Int = local.powerPercent()

    override fun setPowerPercent(percent: Int) {
        if (!canShoot) return
        local.setPowerPercent(percent)
        markAimDirty()
    }

    override fun spin(): FloatArray = local.spin()

    override fun setSpin(normalizedX: Float, normalizedY: Float) {
        if (!canShoot) return
        local.setSpin(normalizedX, normalizedY)
        markAimDirty()
    }

    override fun setSpinFromDisc(
        touchX: Float,
        touchY: Float,
        centerX: Float,
        centerY: Float,
        radiusPx: Float,
    ) {
        if (!canShoot) return
        local.setSpinFromDisc(touchX, touchY, centerX, centerY, radiusPx)
        markAimDirty()
    }

    override fun clearSpin() {
        if (!canShoot) return
        local.clearSpin()
        markAimDirty()
    }

    override fun shoot(): Boolean {
        if (!canShoot || uploading || striking || view.isRemoteReplaying()) return false
        val id = gameId
        if (id.isBlank()) return false
        val dir = view.aimDirection()
        val spin = view.spinPoint()
        val power = view.powerPercent() / 100.0
        // 乐观出杆：本地先推杆出球（杆号 +1），再把出杆前台面连同新杆号异步发给对端
        if (!local.shoot()) return false
        val preState = view.exportSyncStateJson()
        striking = true
        aimDirty = false
        view.inputEnabled = false
        scope.launch {
            runCatchingCancellable {
                api.poolStrike(
                    id,
                    PoolStrikeRequest(
                        aimDx = dir[0].toDouble(),
                        aimDy = dir[1].toDouble(),
                        aimOffsetDeg = view.aimOffsetDegrees().toDouble(),
                        power = power,
                        spinX = spin[0].toDouble(),
                        spinY = spin[1].toDouble(),
                        stateJson = preState,
                    ),
                    revision = null,
                )
            }.onSuccess { env ->
                revision = env.data.updatedAt.takeIf { it.isNotBlank() }
                lastLiveSeq = maxOf(lastLiveSeq, env.data.liveSeq)
                onRemoteGame(env.data)
            }.onFailure {
                // 本地已经出杆，结算时仍会上传 SHOT；这里只提示
                onError(it)
            }
        }
        return true
    }

    override fun resetIfStopped(): Boolean = false

    override fun isBallMoving(): Boolean = local.isBallMoving()

    /** 台面 JSON 里的同步元数据（杆号/子步号），解析失败按 0 处理。 */
    private class SyncMeta(val shotNo: Int, val step: Long) {
        companion object {
            fun of(raw: String): SyncMeta = runCatching {
                val o = org.json.JSONObject(raw)
                SyncMeta(o.optInt("shotNo", 0), o.optLong("step", 0L))
            }.getOrDefault(SyncMeta(0, 0L))
        }
    }

    companion object {
        private const val AIM_SYNC_MS = 40L
        private const val FRAME_SYNC_MS = 60L
        private const val SETTLE_RETRIES = 4
        private const val SETTLE_RETRY_MS = 400L
    }
}
