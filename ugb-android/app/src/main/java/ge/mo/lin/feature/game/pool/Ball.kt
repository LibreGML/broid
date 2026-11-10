package ge.mo.lin.feature.game.pool

import android.graphics.Color
import kotlin.math.hypot

/**
 * 台球状态：位置、速度、半径、颜色、编号。单位全部是 px（屏幕像素，左上角为原点）。
 *
 * 第 8 步起：多颗球并存，球与球之间做等质量弹性碰撞（[Ball] 本身不含碰撞逻辑，
 * 碰撞在 PoolGameView 里按球对处理），仍然没有旋转/塞、没有袋口弹壁。
 *
 * 不参与物理。
 */
class Ball(
    var x: Float,
    var y: Float,
    val radius: Float,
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
     * 角速度（rad/s）。本阶段只作为摩擦判据的输入存在：
     * [wx]/[wy] 是滚动轴分量（接触点滑移 u = (vx - R·wy, vy + R·wx)），
     * [wz] 是绕竖轴的侧旋（留给后续库边模块，本阶段不参与运算）。
     *
     * 目前**没有任何地方写入**它们（除了滚动分支的无滑约束钳制），
     * 力矩积分在下一阶段接入，见 docs/specs/web-pool-physics-model.md §3。
     */
    @Volatile
    var wx: Float = 0f

    @Volatile
    var wy: Float = 0f

    @Volatile
    var wz: Float = 0f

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
