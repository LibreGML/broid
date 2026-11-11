package ge.mo.lin.feature.game.pool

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

/**
 * 私聊 1v1 联机台球：
 * - 瞄准中节流上传 AIM（球杆方向/力度/加塞）
 * - 出杆乐观本地 shoot + 异步 STRIKE；滚动中 FRAME 球位；SETTLE 权威校准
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
    @Volatile private var lastAppliedAt: String = ""
    @Volatile private var lastLiveSeq: Long = -1L
    @Volatile private var uploading: Boolean = false
    @Volatile private var striking: Boolean = false
    @Volatile private var replayingRemote: Boolean = false
    @Volatile private var skipApplyUntilAt: String = ""
    @Volatile private var aimDirty: Boolean = false
    @Volatile private var frameUploading: Boolean = false

    private var aimJob: Job? = null
    private var frameJob: Job? = null

    init {
        view.onAimGesture = { markAimDirty() }
        view.onShotSettled = settle@{
            if (replayingRemote) {
                // 对端回放结束：等服务端 settle 校准，本地不上传
                replayingRemote = false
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
                runCatching {
                    api.poolShot(
                        id,
                        PoolShotRequest(
                            aimDeg = aim,
                            power = power,
                            spinX = spin[0].toDouble(),
                            spinY = spin[1].toDouble(),
                            stateJson = stateJson,
                        ),
                        revision = revision,
                    )
                }.onSuccess { env ->
                    val g = env.data
                    skipApplyUntilAt = g.updatedAt
                    applyRemote(g, fromSelf = true)
                    onRemoteGame(g)
                }.onFailure(onError)
                uploading = false
                striking = false
            }
        }
        aimJob = scope.launch {
            while (isActive) {
                delay(AIM_SYNC_MS)
                if (!canShoot || striking || uploading || replayingRemote || view.isBallMoving()) continue
                if (!aimDirty) continue
                aimDirty = false
                pushAim()
            }
        }
        frameJob = scope.launch {
            while (isActive) {
                delay(FRAME_SYNC_MS)
                if (!striking || uploading || replayingRemote || frameUploading) continue
                if (!view.isBallMoving()) continue
                val id = gameId
                if (id.isBlank()) continue
                val stateJson = view.exportSyncStateJson()
                frameUploading = true
                runCatching {
                    api.poolFrame(id, PoolFrameRequest(stateJson = stateJson), revision = null)
                }.onSuccess { env ->
                    val g = env.data
                    revision = g.updatedAt.takeIf { it.isNotBlank() }
                    lastLiveSeq = maxOf(lastLiveSeq, g.liveSeq)
                    skipApplyUntilAt = g.updatedAt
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
        runCatching {
            api.poolAim(
                id,
                PoolAimRequest(
                    aimDx = dir[0].toDouble(),
                    aimDy = dir[1].toDouble(),
                    aimOffsetDeg = view.aimOffsetDegrees().toDouble(),
                    power = view.powerPercent() / 100.0,
                    spinX = spin[0].toDouble(),
                    spinY = spin[1].toDouble(),
                ),
                // 瞄准高频：不带 revision，避免 409 打断
                revision = null,
            )
        }.onSuccess { env ->
            val g = env.data
            revision = g.updatedAt.takeIf { it.isNotBlank() }
            lastLiveSeq = maxOf(lastLiveSeq, g.liveSeq)
            skipApplyUntilAt = g.updatedAt
            onRemoteGame(g)
        }
        // 瞄准失败不弹 tip，下一拍再试
    }

    fun applyRemote(g: PoolGame, fromSelf: Boolean = false) {
        gameId = g.id.ifBlank { gameId }
        revision = g.updatedAt.takeIf { it.isNotBlank() }
        canShoot = g.status == "PLAYING" && g.canShoot && g.phase != "ROLLING"
        view.inputEnabled = canShoot && !view.isBallMoving() && !replayingRemote
        // 开局/再战尚无台面快照时，按服务端 turnUserId 写入先手座位
        if (g.status == "PLAYING" && g.stateJson.isBlank() &&
            (g.phase == "IDLE" || g.phase == "" || g.phase == "SETTLED")
        ) {
            view.seedCurrentSeat(turnSeat(g))
        }

        if (!fromSelf && g.updatedAt.isNotBlank() && g.updatedAt == lastAppliedAt) {
            // 仍可能要处理同 revision 不会发生；liveSeq 变了才更新
            if (g.liveSeq <= lastLiveSeq) return
        }
        if (!fromSelf && g.updatedAt.isNotBlank() && g.updatedAt == skipApplyUntilAt && g.phase != "ROLLING") {
            lastAppliedAt = g.updatedAt
            lastLiveSeq = maxOf(lastLiveSeq, g.liveSeq)
            return
        }

        when (g.phase) {
            "AIMING" -> {
                if (fromSelf || canShoot) {
                    lastLiveSeq = maxOf(lastLiveSeq, g.liveSeq)
                    lastAppliedAt = g.updatedAt
                    return
                }
                if (g.liveSeq <= lastLiveSeq) return
                lastLiveSeq = g.liveSeq
                lastAppliedAt = g.updatedAt
                view.post {
                    if (!view.isBallMoving() && !replayingRemote) {
                        view.applyRemoteAim(
                            g.aimDx.toFloat(),
                            g.aimDy.toFloat(),
                            g.power.toFloat().coerceIn(0f, 1f),
                            g.spinX.toFloat(),
                            g.spinY.toFloat(),
                        )
                    }
                }
            }
            "ROLLING" -> {
                if (fromSelf || striking) {
                    lastLiveSeq = maxOf(lastLiveSeq, g.liveSeq)
                    lastAppliedAt = g.updatedAt
                    return
                }
                // 已在回放/滚动：后续帧软贴球位
                if ((replayingRemote || view.isBallMoving()) && g.stateJson.isNotBlank()) {
                    if (g.liveSeq <= lastLiveSeq) return
                    lastLiveSeq = g.liveSeq
                    lastAppliedAt = g.updatedAt
                    view.post { view.applyRollingPositionsJson(g.stateJson) }
                    return
                }
                if (g.liveSeq <= lastLiveSeq && view.isBallMoving()) return
                if (g.liveSeq <= lastLiveSeq && replayingRemote) return
                lastLiveSeq = g.liveSeq
                lastAppliedAt = g.updatedAt
                view.post {
                    if (replayingRemote || view.isBallMoving()) {
                        if (g.stateJson.isNotBlank()) view.applyRollingPositionsJson(g.stateJson)
                        return@post
                    }
                    if (g.stateJson.isNotBlank()) {
                        view.applySyncStateJson(g.stateJson)
                    }
                    replayingRemote = true
                    view.inputEnabled = false
                    val ok = view.replayStrike(
                        g.aimDx.toFloat(),
                        g.aimDy.toFloat(),
                        g.power.toFloat().coerceIn(0f, 1f),
                        g.spinX.toFloat(),
                        g.spinY.toFloat(),
                    )
                    if (!ok) {
                        replayingRemote = false
                        if (g.stateJson.isNotBlank()) view.applySyncStateJson(g.stateJson)
                    }
                }
            }
            "SETTLED", "IDLE", "" -> {
                if (view.isBallMoving() && !fromSelf) return
                lastLiveSeq = maxOf(lastLiveSeq, g.liveSeq)
                lastAppliedAt = g.updatedAt
                when {
                    g.stateJson.isNotBlank() -> view.post {
                        if (!view.isBallMoving() || fromSelf) {
                            if (!view.isBallMoving()) {
                                view.applySyncStateJson(g.stateJson)
                            }
                            view.inputEnabled = canShoot
                            replayingRemote = false
                        }
                    }
                    g.status == "PLAYING" || g.status == "WAITING" -> view.post {
                        if (!view.isBallMoving()) {
                            // 联机无台面快照时只同步先手，禁止整桌 reset（否则会冲掉开球摆位）
                            view.seedCurrentSeat(turnSeat(g))
                            view.inputEnabled = canShoot
                        }
                    }
                    else -> view.inputEnabled = false
                }
            }
            else -> {
                lastLiveSeq = maxOf(lastLiveSeq, g.liveSeq)
                lastAppliedAt = g.updatedAt
            }
        }
    }

    fun release() {
        aimJob?.cancel()
        aimJob = null
        frameJob?.cancel()
        frameJob = null
        view.onShotSettled = null
        view.onAimGesture = null
        view.inputEnabled = true
        replayingRemote = false
    }

    private fun markAimDirty() {
        if (canShoot && !striking && !replayingRemote) aimDirty = true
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
        if (!canShoot || uploading || striking || replayingRemote) return false
        val id = gameId
        if (id.isBlank()) return false
        val dir = view.aimDirection()
        val spin = view.spinPoint()
        val power = view.powerPercent() / 100.0
        val preState = view.exportSyncStateJson()
        // 乐观出杆：先本地开球，再异步 STRIKE
        if (!local.shoot()) return false
        striking = true
        aimDirty = false
        view.inputEnabled = false
        scope.launch {
            val struck = runCatching {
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
                    revision = revision,
                )
            }
            struck.onSuccess { env ->
                skipApplyUntilAt = env.data.updatedAt
                revision = env.data.updatedAt.takeIf { it.isNotBlank() }
                lastLiveSeq = maxOf(lastLiveSeq, env.data.liveSeq)
                onRemoteGame(env.data)
            }.onFailure {
                striking = false
                onError(it)
            }
        }
        return true
    }

    override fun resetIfStopped(): Boolean = false

    override fun isBallMoving(): Boolean = local.isBallMoving()

    companion object {
        private const val AIM_SYNC_MS = 40L
        private const val FRAME_SYNC_MS = 55L
    }
}
