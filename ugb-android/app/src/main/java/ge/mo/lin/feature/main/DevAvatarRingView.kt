package ge.mo.lin.feature.main

import android.animation.ValueAnimator
import android.content.Context
import android.graphics.Canvas
import android.graphics.Paint
import android.graphics.SweepGradient
import android.util.AttributeSet
import android.view.View
import android.view.animation.LinearInterpolator
import androidx.core.graphics.withRotation

/** 头像外圈青色扫光环，对齐 developer-card 的 ring 动效。 */
class DevAvatarRingView @JvmOverloads constructor(
    context: Context,
    attrs: AttributeSet? = null,
) : View(context, attrs) {

    private val paint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        style = Paint.Style.STROKE
        strokeCap = Paint.Cap.ROUND
    }
    private var rotationDeg = 0f
    private var animator: ValueAnimator? = null
    private var shader: SweepGradient? = null

    override fun onSizeChanged(w: Int, h: Int, oldw: Int, oldh: Int) {
        super.onSizeChanged(w, h, oldw, oldh)
        if (w <= 0 || h <= 0) return
        val cx = w / 2f
        val cy = h / 2f
        shader = SweepGradient(
            cx,
            cy,
            intArrayOf(0x00FFFFFF.toInt(), 0xF24FD0FF.toInt(), 0x002F7BFF.toInt(), 0x00FFFFFF.toInt()),
            floatArrayOf(0f, 0.18f, 0.40f, 1f),
        )
        paint.shader = shader
        paint.strokeWidth = 3f * resources.displayMetrics.density
    }

    override fun onAttachedToWindow() {
        super.onAttachedToWindow()
        if (animator == null) {
            animator = ValueAnimator.ofFloat(0f, 360f).apply {
                duration = 4800L
                repeatCount = ValueAnimator.INFINITE
                interpolator = LinearInterpolator()
                addUpdateListener {
                    rotationDeg = it.animatedValue as Float
                    invalidate()
                }
                start()
            }
        }
    }

    override fun onDetachedFromWindow() {
        animator?.cancel()
        animator = null
        super.onDetachedFromWindow()
    }

    override fun onDraw(canvas: Canvas) {
        val w = width.toFloat()
        val h = height.toFloat()
        if (w <= 0f || h <= 0f) return
        val cx = w / 2f
        val cy = h / 2f
        val radius = minOf(w, h) / 2f - paint.strokeWidth
        canvas.withRotation(rotationDeg, cx, cy) {
            drawCircle(cx, cy, radius, paint)
        }
    }
}
