package ge.mo.lin.feature.game.pool

import ge.mo.lin.common.network.ApiService
import ge.mo.lin.common.network.PoolGame
import ge.mo.lin.common.network.PoolShotRequest
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.launch

/**
 * 私聊 1v1 联机台球：本地物理结算后上传完整桌面快照；对方回合只应用服务端 stateJson。
 */
class OnlinePoolGameRepository(
    private val view: PoolGameView,
    private val api: ApiService,
    private val scope: CoroutineScope,
    private val onRemoteGame: (PoolGame) -> Unit,
    private val onError: (Throwable) -> Unit,
) : PoolGameRepository {

    private val local = LocalPoolGameRepository(view)

    @Volatile
    private var gameId: String = ""

    @Volatile
    private var revision: String? = null

    @Volatile
    private var canShoot: Boolean = false

    @Volatile
    private var lastAppliedAt: String = ""

    @Volatile
    private var uploading: Boolean = false

    /** 跳过刚上传后的回声（避免重复 apply 打断下一杆瞄准）。 */
    @Volatile
    private var skipApplyUntilAt: String = ""

    init {
        view.onShotSettled = {
            val id = gameId
            if (id.isNotBlank() && !uploading) {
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
                        applyRemote(g, fromUpload = true)
                        onRemoteGame(g)
                    }.onFailure(onError)
                    uploading = false
                }
            }
        }
    }

    fun bindGameId(id: String) {
        gameId = id
    }

    fun applyRemote(g: PoolGame, fromUpload: Boolean = false) {
        gameId = g.id.ifBlank { gameId }
        revision = g.updatedAt.takeIf { it.isNotBlank() }
        canShoot = g.status == "PLAYING" && g.canShoot
        view.inputEnabled = canShoot && !view.isBallMoving()

        if (!fromUpload && g.updatedAt.isNotBlank() && g.updatedAt == lastAppliedAt) return
        if (!fromUpload && g.updatedAt.isNotBlank() && g.updatedAt == skipApplyUntilAt) {
            lastAppliedAt = g.updatedAt
            return
        }
        if (view.isBallMoving() && !fromUpload) return

        lastAppliedAt = g.updatedAt
        when {
            g.stateJson.isNotBlank() -> {
                view.post {
                    if (!view.isBallMoving()) {
                        view.applySyncStateJson(g.stateJson)
                        view.inputEnabled = canShoot
                    }
                }
            }
            g.status == "PLAYING" || g.status == "WAITING" -> {
                // rematch / 开局空桌：本地重摆
                view.post {
                    if (!view.isBallMoving()) {
                        view.resetBallsIfStopped()
                        view.inputEnabled = canShoot
                    }
                }
            }
            else -> view.inputEnabled = false
        }
    }

    fun release() {
        view.onShotSettled = null
        view.inputEnabled = true
    }

    override fun snapshot(): PoolGameUiState = local.snapshot()

    override fun setOnStateChanged(callback: (() -> Unit)?) = local.setOnStateChanged(callback)

    override fun setOnAimChanged(callback: ((Float) -> Unit)?) = local.setOnAimChanged(callback)

    override fun aimDegrees(): Float = local.aimDegrees()

    override fun setAimDegrees(degrees: Float) {
        if (!canShoot) return
        local.setAimDegrees(degrees)
    }

    override fun rotateAim(degrees: Float) {
        if (!canShoot) return
        local.rotateAim(degrees)
    }

    override fun powerPercent(): Int = local.powerPercent()

    override fun setPowerPercent(percent: Int) {
        if (!canShoot) return
        local.setPowerPercent(percent)
    }

    override fun spin(): FloatArray = local.spin()

    override fun setSpin(normalizedX: Float, normalizedY: Float) {
        if (!canShoot) return
        local.setSpin(normalizedX, normalizedY)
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
    }

    override fun clearSpin() {
        if (!canShoot) return
        local.clearSpin()
    }

    override fun shoot(): Boolean {
        if (!canShoot || uploading) return false
        return local.shoot()
    }

    override fun resetIfStopped(): Boolean = false

    override fun isBallMoving(): Boolean = local.isBallMoving()
}
