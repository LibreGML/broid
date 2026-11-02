package ge.mo.lin.feature.mine

import android.animation.ValueAnimator
import android.content.Context
import android.graphics.Canvas
import android.graphics.Matrix
import android.graphics.Paint
import android.graphics.RectF
import android.graphics.SweepGradient
import android.util.AttributeSet
import android.view.View
import android.view.animation.LinearInterpolator
import androidx.core.graphics.ColorUtils
import ge.mo.lin.common.prefs.ChatThemePalette

/**
 * 头像外侧直播态光环：旋转渐变扫光 + 轻微脉动描边。
 */
class LiveAvatarRingView @JvmOverloads constructor(
    context: Context,
    attrs: AttributeSet? = null,
    defStyleAttr: Int = 0,
) : View(context, attrs, defStyleAttr) {

    private val density = resources.displayMetrics.density
    private val strokePaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        style = Paint.Style.STROKE
        strokeCap = Paint.Cap.ROUND
    }
    private val glowPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        style = Paint.Style.STROKE
        strokeCap = Paint.Cap.ROUND
    }
    private val oval = RectF()
    private val matrix = Matrix()
    private var sweep: SweepGradient? = null
    private var rotationDeg = 0f
    private var pulse = 0f
    private var animator: ValueAnimator? = null
    private var pulseAnimator: ValueAnimator? = null
    private var accent = ChatThemePalette.current().accent
    private var soft = ChatThemePalette.current().soft

    fun setThemeColors(accentColor: Int, softColor: Int) {
        accent = accentColor
        soft = softColor
        rebuildGradient()
        invalidate()
    }

    fun setLive(active: Boolean) {
        visibility = if (active) VISIBLE else GONE
        if (active) start() else stop()
    }

    override fun onAttachedToWindow() {
        super.onAttachedToWindow()
        if (visibility == VISIBLE) start()
    }

    override fun onDetachedFromWindow() {
        stop()
        super.onDetachedFromWindow()
    }

    override fun onSizeChanged(w: Int, h: Int, oldw: Int, oldh: Int) {
        super.onSizeChanged(w, h, oldw, oldh)
        val inset = 3f * density
        oval.set(inset, inset, w - inset, h - inset)
        rebuildGradient()
    }

    override fun onDraw(canvas: Canvas) {
        super.onDraw(canvas)
        val g = sweep ?: return
        val cx = width / 2f
        val cy = height / 2f
        matrix.reset()
        matrix.postRotate(rotationDeg, cx, cy)
        g.setLocalMatrix(matrix)
        strokePaint.shader = g
        strokePaint.strokeWidth = (3.2f + pulse * 0.8f) * density
        glowPaint.color = ColorUtils.setAlphaComponent(accent, (55 + pulse * 40).toInt().coerceIn(0, 255))
        glowPaint.strokeWidth = (6f + pulse * 2f) * density
        canvas.drawOval(oval, glowPaint)
        canvas.drawOval(oval, strokePaint)
    }

    private fun rebuildGradient() {
        if (width == 0 || height == 0) return
        val cx = width / 2f
        val cy = height / 2f
        val mid = ColorUtils.blendARGB(accent, 0xFFFFFFFF.toInt(), 0.35f)
        sweep = SweepGradient(
            cx,
            cy,
            intArrayOf(accent, mid, soft, accent, ColorUtils.setAlphaComponent(accent, 0)),
            floatArrayOf(0f, 0.22f, 0.48f, 0.72f, 1f),
        )
    }

    private fun start() {
        if (animator?.isRunning == true) return
        animator = ValueAnimator.ofFloat(0f, 360f).apply {
            duration = 2800L
            repeatCount = ValueAnimator.INFINITE
            interpolator = LinearInterpolator()
            addUpdateListener {
                rotationDeg = it.animatedValue as Float
                invalidate()
            }
            start()
        }
        pulseAnimator = ValueAnimator.ofFloat(0f, 1f).apply {
            duration = 1400L
            repeatCount = ValueAnimator.INFINITE
            repeatMode = ValueAnimator.REVERSE
            addUpdateListener {
                pulse = it.animatedValue as Float
                invalidate()
            }
            start()
        }
    }

    private fun stop() {
        animator?.cancel()
        animator = null
        pulseAnimator?.cancel()
        pulseAnimator = null
    }
}
