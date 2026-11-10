package ge.mo.lin.feature.game.pool

import android.content.Context
import android.graphics.Canvas
import android.graphics.Color
import android.graphics.Paint
import android.util.AttributeSet
import android.view.GestureDetector
import android.view.MotionEvent
import android.view.View
import ge.mo.lin.R
import kotlin.math.hypot
import kotlin.math.min
import kotlin.math.sqrt

/**
 * 最小加塞圆盘：白球俯视图 + 9 个击点（中心 / 上下左右 / 四斜角）。
 *
 * 只负责“选点”和“画红点”，不碰物理。选中后把圆盘内的绝对坐标、圆心和半径
 * 交给 [onSpinChanged]，由 Activity 调 [PoolGameView.setSpinFromDisc]。
 * 双击任意位置复位到中心，走 [onSpinReset]（对应 [PoolGameView.clearSpin]）。
 */
class SpinPadView @JvmOverloads constructor(
    context: Context,
    attrs: AttributeSet? = null,
) : View(context, attrs) {

    /** (touchX, touchY, centerX, centerY, radiusPx)，坐标都在本 View 内。 */
    var onSpinChanged: ((Float, Float, Float, Float, Float) -> Unit)? = null

    /** 双击复位。 */
    var onSpinReset: (() -> Unit)? = null

    private val density = resources.displayMetrics.density
    private var centerX = 0f
    private var centerY = 0f
    private var radius = 0f
    private var spinX = 0f
    private var spinY = 0f

    private val ballPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        color = Color.rgb(255, 246, 230)
        style = Paint.Style.FILL
    }
    private val shadowPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        color = 0x33000000
        style = Paint.Style.FILL
    }
    private val rimPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        color = Color.rgb(217, 201, 168)
        style = Paint.Style.STROKE
        strokeWidth = 1.5f * density
    }
    private val dotPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        color = Color.rgb(176, 158, 128)
        style = Paint.Style.FILL
    }
    private val markerPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        color = Color.rgb(226, 59, 59)
        style = Paint.Style.FILL
    }
    private val markerRingPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        color = Color.WHITE
        style = Paint.Style.STROKE
        strokeWidth = 1.2f * density
    }

    private val gestureDetector = GestureDetector(
        context,
        object : GestureDetector.SimpleOnGestureListener() {
            override fun onDown(e: MotionEvent): Boolean = true

            override fun onSingleTapUp(e: MotionEvent): Boolean {
                performClick()
                selectNearest(e.x, e.y)
                return true
            }

            override fun onDoubleTap(e: MotionEvent): Boolean {
                resetToCenter()
                return true
            }
        },
    )

    init {
        isClickable = true
        contentDescription = context.getString(R.string.pool_spin)
    }

    /** 打开圆盘时同步当前击球点（归一化，右正/下正）。 */
    fun setInitialSpin(normalizedX: Float, normalizedY: Float) {
        var x = normalizedX
        var y = normalizedY
        val r = hypot(x, y)
        if (r > SPIN_LIMIT) {
            x = x / r * SPIN_LIMIT
            y = y / r * SPIN_LIMIT
        }
        spinX = x
        spinY = y
        invalidate()
    }

    override fun onSizeChanged(w: Int, h: Int, oldw: Int, oldh: Int) {
        super.onSizeChanged(w, h, oldw, oldh)
        centerX = w / 2f
        centerY = h / 2f
        radius = min(w, h) / 2f - 8f * density
    }

    override fun onDraw(canvas: Canvas) {
        super.onDraw(canvas)

        canvas.drawCircle(centerX, centerY + 2f * density, radius, shadowPaint)
        canvas.drawCircle(centerX, centerY, radius, ballPaint)
        canvas.drawCircle(centerX, centerY, radius, rimPaint)

        val dotR = 2.4f * density
        for ((nx, ny) in SPIN_POINTS) {
            canvas.drawCircle(
                centerX + nx * radius,
                centerY + ny * radius,
                dotR,
                dotPaint,
            )
        }

        val mx = centerX + spinX * radius
        val my = centerY + spinY * radius
        canvas.drawCircle(mx, my, 6.5f * density, markerPaint)
        canvas.drawCircle(mx, my, 6.5f * density, markerRingPaint)
    }

    override fun onTouchEvent(event: MotionEvent): Boolean {
        gestureDetector.onTouchEvent(event)
        return true
    }

    override fun performClick(): Boolean {
        super.performClick()
        return true
    }

    /** 任意点按都吸附到最近的 9 个击点之一，保证只有 9 个离散状态。 */
    private fun selectNearest(x: Float, y: Float) {
        if (radius <= 0f) return
        val nx = (x - centerX) / radius
        val ny = (y - centerY) / radius
        var bestX = 0f
        var bestY = 0f
        var bestDist = Float.MAX_VALUE
        for ((px, py) in SPIN_POINTS) {
            val dx = nx - px
            val dy = ny - py
            val d = dx * dx + dy * dy
            if (d < bestDist) {
                bestDist = d
                bestX = px
                bestY = py
            }
        }
        applySpin(bestX, bestY, notify = true)
    }

    private fun resetToCenter() {
        spinX = 0f
        spinY = 0f
        invalidate()
        onSpinReset?.invoke()
    }

    private fun applySpin(nx: Float, ny: Float, notify: Boolean) {
        spinX = nx
        spinY = ny
        invalidate()
        if (notify) {
            onSpinChanged?.invoke(
                centerX + nx * radius,
                centerY + ny * radius,
                centerX,
                centerY,
                radius,
            )
        }
    }

    private companion object {
        /** 与 PoolGameView 的 0.78 有效半径保持一致。 */
        const val SPIN_LIMIT = 0.78f

        /** 斜角点的单轴分量：0.78 / √2。 */
        val DIAGONAL = SPIN_LIMIT / sqrt(2f)

        /** 中心 + 上下左右 + 四斜角；y 向下为正。 */
        val SPIN_POINTS = arrayOf(
            0f to 0f,
            0f to -SPIN_LIMIT,
            0f to SPIN_LIMIT,
            -SPIN_LIMIT to 0f,
            SPIN_LIMIT to 0f,
            -DIAGONAL to -DIAGONAL,
            DIAGONAL to -DIAGONAL,
            -DIAGONAL to DIAGONAL,
            DIAGONAL to DIAGONAL,
        )
    }
}
