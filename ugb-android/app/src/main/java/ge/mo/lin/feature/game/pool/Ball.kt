package ge.mo.lin.feature.game.pool

import android.graphics.Color
import kotlin.math.hypot

/**
 * 台球状态：位置、速度、半径、颜色、编号。单位全部是 px（屏幕像素，左上角为原点）。
 *
 * 多颗球并存，球与球之间做等质量碰撞（碰撞在 PoolGameView 里按球对处理）；
 * 角速度 [wx]/[wy]/[wz] 参与摩擦、加塞与渲染时的滚动朝向。
 */
class Ball(
    var x: Float,
    var y: Float,
    /** 半径（px）：布局变化（横竖/浮层尺寸）时随台面比例尺更新。 */
    var radius: Float,
    var vx: Float = 0f,
    var vy: Float = 0f,
    /** 球面颜色。 */
    val color: Int = Color.WHITE,
    /** 球号（母球为 0）；画布上显示成白底数字圆盘。 */
    val number: Int = 0,
    /** 母球：白色、无编号、可拖拽。 */
    val isCue: Boolean = false,
) {
    /** 是否已经进袋（进袋后留在对象里，只是不再上场）。 */
    var pocketed: Boolean = false

    /**
     * 是否休眠：速度低于阈值后置零并标记，物理循环里直接跳过，
     * 既不积分也不参与碰撞（省掉大量两两检测）。
     */
    @Volatile
    var sleeping: Boolean = false

    /**
     * 渲染插值用的上一子步位置：由 PoolGameView 在每个物理子步开始前写入，
     * 绘制时与当前 [x]/[y] 按累加器比例混合。**不参与任何物理计算**。
     */
    @Volatile
    var prevX: Float = x

    @Volatile
    var prevY: Float = y

    /**
     * 角速度（rad/s）：[wx]/[wy] 是滚动轴分量（接触点滑移 u = (vx - R·wy, vy + R·wx)），
     * [wz] 是绕竖轴的侧旋（与库边耦合）。见 docs/specs/web-pool-physics-model.md §3。
     */
    @Volatile
    var wx: Float = 0f

    @Volatile
    var wy: Float = 0f

    @Volatile
    var wz: Float = 0f

    /**
     * 联机校正的视觉残差（px）：权威帧把球「拉」到新位置时，旧位置与新位置之差记在这里，
     * 绘制时逐帧衰减到 0，球看起来是平滑追上而不是瞬移。**不参与物理**。
     */
    @Volatile
    var renderOffsetX: Float = 0f

    @Volatile
    var renderOffsetY: Float = 0f

    val speed: Float
        get() = hypot(vx, vy)

    /** 是否已静止（速度低于阈值）或已进袋。 */
    fun isStopped(threshold: Float): Boolean = pocketed || speed <= threshold

    fun stop() {
        vx = 0f
        vy = 0f
        wx = 0f
        wy = 0f
        wz = 0f
        sleeping = true
    }
}
