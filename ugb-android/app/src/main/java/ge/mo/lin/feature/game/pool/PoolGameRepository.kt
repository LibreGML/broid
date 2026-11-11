package ge.mo.lin.feature.game.pool

/**
 * 界面用的台球状态快照。
 * 与 [PoolGameView] 的内部字段解耦：Activity 只认这个类型，换成本地/联机实现都不改 UI。
 */
data class PoolGameUiState(
    val current: Int,
    val finished: Boolean,
    val winner: Int,
    val isBreak: Boolean,
    val ballInHand: Boolean,
    val groupA: BallGroup?,
    val groupB: BallGroup?,
    val foulPlayer: Int,
    val foulActive: Boolean,
    /** 该玩家球组的球号（未定组为空数组）。 */
    val numbersA: IntArray,
    val numbersB: IntArray,
    /** 与 numbersA / numbersB 一一对应：是否已经进袋。 */
    val pottedA: BooleanArray,
    val pottedB: BooleanArray,
    /** 结束原因（胜负横幅），未结束为空。 */
    val endReason: String = "",
)

/**
 * 台球仓库：界面只通过这里读状态、发操作，不再直接摸 View 的字段。
 *
 * 当前由 [LocalPoolGameRepository] 包住 [PoolGameView]（行为不变，单机）；
 * 联机版由同事实现同一接口（房间同步、远端出杆），UI 无需改动。
 */
interface PoolGameRepository {

    /** 取一次状态快照。 */
    fun snapshot(): PoolGameUiState

    /** 状态变化回调（可能来自渲染线程，调用方自行切主线程）；传 null 取消。 */
    fun setOnStateChanged(callback: (() -> Unit)?)

    /** 瞄准角变化回调（划屏粗瞄 / 齿轮 / 重开球）；传 null 取消。 */
    fun setOnAimChanged(callback: ((Float) -> Unit)?)

    /** 当前微调角度（度）。 */
    fun aimDegrees(): Float

    /** 直接设置微调角度（滑块）。 */
    fun setAimDegrees(degrees: Float)

    /** 在当前角度上增减（齿轮）。 */
    fun rotateAim(degrees: Float)

    /** 力度百分比 0..100。 */
    fun powerPercent(): Int

    /** 设置力度百分比 0..100（滑块）。 */
    fun setPowerPercent(percent: Int)

    /** 当前加塞击点 [x, y]（归一化，右正/下正）。 */
    fun spin(): FloatArray

    /** 设置归一化加塞击点。 */
    fun setSpin(normalizedX: Float, normalizedY: Float)

    /** 圆盘触摸点 → 归一化击点。 */
    fun setSpinFromDisc(touchX: Float, touchY: Float, centerX: Float, centerY: Float, radiusPx: Float)

    /** 清空加塞。 */
    fun clearSpin()

    /** 出杆；false = 有球在动 / 母球进袋 / 力度为 0 / 已结束。 */
    fun shoot(): Boolean

    /** 静止时重摆；false = 球还在动。 */
    fun resetIfStopped(): Boolean

    /** 球是否还在运动。 */
    fun isBallMoving(): Boolean
}

/**
 * 单机实现：全部转给 [PoolGameView]，不改变任何既有行为。
 * 等联机仓库到位后，在 Activity 里换掉这一行即可。
 */
class LocalPoolGameRepository(private val view: PoolGameView) : PoolGameRepository {

    override fun snapshot(): PoolGameUiState = view.hudState().toUiState()

    override fun setOnStateChanged(callback: (() -> Unit)?) {
        view.onHudChanged = callback
    }

    override fun setOnAimChanged(callback: ((Float) -> Unit)?) {
        view.onAimOffsetChanged = callback
    }

    override fun aimDegrees(): Float = view.aimOffsetDegrees()

    override fun setAimDegrees(degrees: Float) = view.setAimOffset(degrees)

    override fun rotateAim(degrees: Float) = view.nudgeAim(degrees)

    override fun powerPercent(): Int = view.powerPercent()

    override fun setPowerPercent(percent: Int) {
        view.setPower(percent / 100f)
    }

    override fun spin(): FloatArray = view.spinPoint()

    override fun setSpin(normalizedX: Float, normalizedY: Float) {
        view.setSpinPoint(normalizedX, normalizedY)
    }

    override fun setSpinFromDisc(
        touchX: Float,
        touchY: Float,
        centerX: Float,
        centerY: Float,
        radiusPx: Float,
    ) = view.setSpinFromDisc(touchX, touchY, centerX, centerY, radiusPx)

    override fun clearSpin() = view.clearSpin()

    override fun shoot(): Boolean = view.shootCue()

    override fun resetIfStopped(): Boolean = view.resetBallsIfStopped()

    override fun isBallMoving(): Boolean = view.isBallMoving()

    private fun PoolGameView.PoolHudState.toUiState(): PoolGameUiState = PoolGameUiState(
        current = current,
        finished = finished,
        winner = winner,
        isBreak = isBreak,
        ballInHand = ballInHand,
        groupA = groupA,
        groupB = groupB,
        foulPlayer = foulPlayer,
        foulActive = foulActive,
        numbersA = numbersA,
        numbersB = numbersB,
        pottedA = pottedA,
        pottedB = pottedB,
        endReason = endReason,
    )
}
