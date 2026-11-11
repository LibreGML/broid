package ge.mo.lin.feature.game.pool

import android.annotation.SuppressLint
import android.content.Context
import android.graphics.Canvas
import android.graphics.Color
import android.graphics.LinearGradient
import android.graphics.Paint
import android.graphics.RectF
import android.graphics.Shader
import android.util.AttributeSet
import android.view.HapticFeedbackConstants
import android.view.MotionEvent
import android.view.View
import ge.mo.lin.R
import kotlin.math.PI
import kotlin.math.abs
import kotlin.math.cos
import kotlin.math.sin

/**
 * 竖向微调滚轮（右手拇指位）：上下搓动像拨一个圆柱滚轮，每 dp 转 [DEG_PER_DP] 度，
 * 适合在拖动粗瞄之后做 0.1° 级别的精修。纹路随拨动滚动，带圆柱明暗。
 */
class PoolAimRollerView @JvmOverloads constructor(
    context: Context,
    attrs: AttributeSet? = null,
) : View(context, attrs) {

    /** 转动回调（度，正数顺时针）。 */
    var onRotate: ((Float) -> Unit)? = null

    private val density = resources.displayMetrics.density
    private var phase = 0f
    private var lastY = 0f
    private var dragging = false
    private var accumForTick = 0f

    private val body = RectF()
    private val bodyPaint = Paint(Paint.ANTI_ALIAS_FLAG)
    private val shadePaint = Paint(Paint.ANTI_ALIAS_FLAG)
    private val strokePaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        style = Paint.Style.STROKE
        strokeWidth = 1.2f * density
        color = Color.argb(150, 224, 182, 94)
    }
    private val ribPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply { strokeWidth = 1.6f * density }
    private val textPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        color = Color.rgb(240, 222, 186)
        textAlign = Paint.Align.CENTER
        textSize = android.util.TypedValue.applyDimension(android.util.TypedValue.COMPLEX_UNIT_SP, 10f, resources.displayMetrics)
        isFakeBoldText = true
    }
    private val arrowPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        color = Color.argb(200, 224, 182, 94)
        textAlign = Paint.Align.CENTER
        textSize = android.util.TypedValue.applyDimension(android.util.TypedValue.COMPLEX_UNIT_SP, 9f, resources.displayMetrics)
    }

    init {
        isClickable = true
        isHapticFeedbackEnabled = true
        contentDescription = context.getString(R.string.pool_aim_roller_desc)
    }

    override fun setEnabled(enabled: Boolean) {
        super.setEnabled(enabled)
        alpha = if (enabled) 1f else 0.45f
        if (!enabled) dragging = false
    }

    override fun onSizeChanged(w: Int, h: Int, oldw: Int, oldh: Int) {
        val bw = minOf(w * 0.7f, 30f * density)
        val left = (w - bw) / 2f
        body.set(left, 30f * density, left + bw, h - 18f * density)
        bodyPaint.shader = LinearGradient(
            body.left, 0f, body.right, 0f,
            intArrayOf(Color.rgb(24, 19, 13), Color.rgb(74, 60, 41), Color.rgb(24, 19, 13)),
            null,
            Shader.TileMode.CLAMP,
        )
        // 圆柱上下两端压暗
        shadePaint.shader = LinearGradient(
            0f, body.top, 0f, body.bottom,
            intArrayOf(Color.argb(200, 0, 0, 0), Color.TRANSPARENT, Color.TRANSPARENT, Color.argb(200, 0, 0, 0)),
            floatArrayOf(0f, 0.22f, 0.78f, 1f),
            Shader.TileMode.CLAMP,
        )
    }

    override fun onDraw(canvas: Canvas) {
        val r = body.width() / 2f
        canvas.drawRoundRect(body, r, r, bodyPaint)
        canvas.save()
        canvas.clipRect(body)
        // 纹路：等角度分布在圆柱上，投影到屏幕上中间稀、两端密
        val cy = body.centerY()
        val half = body.height() / 2f
        val count = 22
        for (i in 0 until count) {
            val a = (i.toFloat() / count) * 2f * PI.toFloat() + phase
            val c = cos(a)
            if (c <= 0f) continue
            val y = cy + sin(a) * half
            val light = (60 + 160 * c).toInt().coerceIn(0, 255)
            ribPaint.color = Color.argb(light, 236, 214, 170)
            canvas.drawLine(body.left + 4f * density, y, body.right - 4f * density, y, ribPaint)
        }
        canvas.drawRect(body, shadePaint)
        canvas.restore()
        canvas.drawRoundRect(body, r, r, strokePaint)
        canvas.drawText(context.getString(R.string.pool_aim_fine), width / 2f, 13f * density, textPaint)
        canvas.drawText("▲  ▼", width / 2f, 25f * density, arrowPaint)
        canvas.drawText(context.getString(R.string.pool_aim_fine_hint), width / 2f, height - 5f * density, arrowPaint)
    }

    @SuppressLint("ClickableViewAccessibility")
    override fun onTouchEvent(event: MotionEvent): Boolean {
        if (!isEnabled) return false
        when (event.actionMasked) {
            MotionEvent.ACTION_DOWN -> {
                dragging = true
                lastY = event.y
                parent?.requestDisallowInterceptTouchEvent(true)
                return true
            }
            MotionEvent.ACTION_MOVE -> {
                if (!dragging) return false
                val dy = event.y - lastY
                lastY = event.y
                if (dy == 0f) return true
                val dp = dy / density
                // 往上搓 = 顺时针（拇指自然方向），往下 = 逆时针
                val deg = -dp * DEG_PER_DP
                phase += dy / (body.height() / 2f).coerceAtLeast(1f)
                accumForTick += abs(deg)
                if (accumForTick >= 0.5f) {
                    accumForTick = 0f
                    performHapticFeedback(HapticFeedbackConstants.CLOCK_TICK)
                }
                onRotate?.invoke(deg)
                invalidate()
                return true
            }
            MotionEvent.ACTION_UP, MotionEvent.ACTION_CANCEL -> {
                dragging = false
                return true
            }
        }
        return false
    }

    companion object {
        /** 搓 10dp ≈ 0.4°：比台面拖动精细一个数量级。 */
        private const val DEG_PER_DP = 0.04f
    }
}
