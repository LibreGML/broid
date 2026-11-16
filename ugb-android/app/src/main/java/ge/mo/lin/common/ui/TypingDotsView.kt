package ge.mo.lin.common.ui

import android.animation.ValueAnimator
import android.content.Context
import android.graphics.Canvas
import android.graphics.Paint
import android.util.AttributeSet
import android.view.View
import android.view.animation.LinearInterpolator
import androidx.core.graphics.ColorUtils
import ge.mo.lin.common.prefs.ChatThemePalette
import kotlin.math.sin

/**
 * iMessage / Messenger 风格三点波浪：相位错开的上下浮动 + 透明度呼吸。
 * 点色跟随 [ChatThemePalette.accent]。
 */
class TypingDotsView @JvmOverloads constructor(
    context: Context,
    attrs: AttributeSet? = null,
    defStyleAttr: Int = 0,
) : View(context, attrs, defStyleAttr) {

    private val density = resources.displayMetrics.density
    private val dotRadius = 3.2f * density
    private val gap = 7.5f * density
    private val bounce = 3.6f * density

    private val paint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        style = Paint.Style.FILL
    }

    private var phase = 0f
    private var animator: ValueAnimator? = null
    private var baseColor: Int = ChatThemePalette.DEFAULT_ACCENT

    init {
        // 默认主题色；bind 时再刷
        setDotColor(ChatThemePalette.current().accent)
        importantForAccessibility = IMPORTANT_FOR_ACCESSIBILITY_NO
    }

    fun setDotColor(color: Int) {
        baseColor = color
        invalidate()
    }

    override fun onAttachedToWindow() {
        super.onAttachedToWindow()
        startAnim()
    }

    override fun onDetachedFromWindow() {
        stopAnim()
        super.onDetachedFromWindow()
    }

    override fun onMeasure(widthMeasureSpec: Int, heightMeasureSpec: Int) {
        val w = (dotRadius * 2f * 3f + gap * 2f + density * 4f).toInt()
        val h = (dotRadius * 2f + bounce * 2f + density * 4f).toInt()
        setMeasuredDimension(
            resolveSize(w, widthMeasureSpec),
            resolveSize(h, heightMeasureSpec),
        )
    }

    override fun onDraw(canvas: Canvas) {
        val cy = height / 2f
        val total = dotRadius * 2f * 3f + gap * 2f
        var cx = (width - total) / 2f + dotRadius
        for (i in 0 until 3) {
            val t = phase + i * 0.22f
            val wave = sin(t * Math.PI * 2.0).toFloat()
            val y = cy - wave * bounce
            val alpha = (0.38f + 0.52f * ((wave + 1f) * 0.5f)).coerceIn(0.35f, 0.92f)
            paint.color = ColorUtils.setAlphaComponent(baseColor, (alpha * 255).toInt())
            canvas.drawCircle(cx, y, dotRadius, paint)
            cx += dotRadius * 2f + gap
        }
    }

    private fun startAnim() {
        if (animator?.isRunning == true) return
        animator = ValueAnimator.ofFloat(0f, 1f).apply {
            duration = 1100L
            repeatCount = ValueAnimator.INFINITE
            interpolator = LinearInterpolator()
            addUpdateListener {
                phase = it.animatedFraction
                invalidate()
            }
            start()
        }
    }

    private fun stopAnim() {
        animator?.cancel()
        animator = null
    }
}
