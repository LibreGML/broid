package ge.mo.lin.feature.game.pool

import android.content.Context
import android.graphics.Canvas
import android.graphics.Color
import android.graphics.Paint
import android.graphics.RadialGradient
import android.graphics.Shader
import android.util.AttributeSet
import android.view.View
import ge.mo.lin.R
import kotlin.math.min

/**
 * 加塞按钮：画一颗母球，红点标出当前击球点，一眼看出加了什么塞；点击由 Activity 弹出加塞盘。
 */
class PoolSpinButtonView @JvmOverloads constructor(
    context: Context,
    attrs: AttributeSet? = null,
) : View(context, attrs) {

    private val density = resources.displayMetrics.density
    private var spinX = 0f
    private var spinY = 0f

    private val ballPaint = Paint(Paint.ANTI_ALIAS_FLAG)
    private val ringPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        style = Paint.Style.STROKE
        strokeWidth = 1.5f * density
        color = Color.argb(200, 224, 182, 94)
    }
    private val crossPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        strokeWidth = 0.8f * density
        color = Color.argb(70, 60, 50, 40)
    }
    private val dotPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply { color = Color.rgb(214, 48, 48) }
    private val textPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        color = Color.rgb(240, 222, 186)
        textAlign = Paint.Align.CENTER
        textSize = android.util.TypedValue.applyDimension(android.util.TypedValue.COMPLEX_UNIT_SP, 10f, resources.displayMetrics)
        isFakeBoldText = true
    }

    init {
        isClickable = true
        isFocusable = true
        contentDescription = context.getString(R.string.pool_spin)
    }

    /** 归一化击点（x 右正、y 下正）。 */
    fun setSpin(x: Float, y: Float) {
        if (x == spinX && y == spinY) return
        spinX = x
        spinY = y
        invalidate()
    }

    override fun setEnabled(enabled: Boolean) {
        super.setEnabled(enabled)
        alpha = if (enabled) 1f else 0.45f
    }

    override fun onDraw(canvas: Canvas) {
        val labelH = 14f * density
        val r = min(width.toFloat(), height - labelH) / 2f - 2f * density
        if (r <= 0f) return
        val cx = width / 2f
        val cy = labelH + (height - labelH) / 2f
        ballPaint.shader = RadialGradient(
            cx - r * 0.35f, cy - r * 0.4f, r * 1.4f,
            intArrayOf(Color.WHITE, Color.rgb(232, 228, 216), Color.rgb(150, 146, 136)),
            floatArrayOf(0f, 0.55f, 1f),
            Shader.TileMode.CLAMP,
        )
        canvas.drawCircle(cx, cy, r, ballPaint)
        canvas.drawLine(cx - r * 0.8f, cy, cx + r * 0.8f, cy, crossPaint)
        canvas.drawLine(cx, cy - r * 0.8f, cx, cy + r * 0.8f, crossPaint)
        canvas.drawCircle(cx, cy, r, ringPaint)
        canvas.drawCircle(cx + spinX * r, cy + spinY * r, r * 0.17f, dotPaint)
        canvas.drawText(context.getString(R.string.pool_spin), cx, 11f * density, textPaint)
    }
}
