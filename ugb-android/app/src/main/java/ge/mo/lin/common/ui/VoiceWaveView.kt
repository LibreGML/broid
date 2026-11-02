package ge.mo.lin.common.ui

import android.animation.ValueAnimator
import android.content.Context
import android.graphics.Canvas
import android.graphics.Color
import android.graphics.Paint
import android.util.AttributeSet
import android.view.View
import android.view.animation.LinearInterpolator
import kotlin.math.sin

/**
 * 聊天语音气泡波形：空闲静态竖杠；播放时各竖杠独立伸缩（类 QQ 播放态）。
 */
class VoiceWaveView @JvmOverloads constructor(
    context: Context,
    attrs: AttributeSet? = null,
    defStyleAttr: Int = 0,
) : View(context, attrs, defStyleAttr) {

    private val paint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        color = Color.WHITE
        style = Paint.Style.FILL
    }
    private val barCount = 5
    private val idleLevels = floatArrayOf(0.38f, 0.62f, 0.95f, 0.58f, 0.42f)
    private val levels = idleLevels.copyOf()
    private var playing = false
    private var animator: ValueAnimator? = null

    fun setWaveColor(color: Int) {
        if (paint.color == color) return
        paint.color = color
        invalidate()
    }

    fun setPlaying(value: Boolean) {
        if (playing == value) {
            if (value && animator?.isRunning != true) startAnim()
            return
        }
        playing = value
        if (playing) startAnim() else stopAnim()
    }

    fun isPlaying(): Boolean = playing

    private fun startAnim() {
        animator?.cancel()
        animator = ValueAnimator.ofFloat(0f, (Math.PI * 2).toFloat()).apply {
            duration = 720
            repeatCount = ValueAnimator.INFINITE
            interpolator = LinearInterpolator()
            addUpdateListener { anim ->
                val phase = anim.animatedValue as Float
                for (i in 0 until barCount) {
                    // 各竖杠相位错开，形成此起彼伏的伸缩
                    val wave = ((sin((phase * 1.6f + i * 0.95f).toDouble()) + 1.0) * 0.5).toFloat()
                    val accent = ((sin((phase * 2.4f + i * 1.35f).toDouble()) + 1.0) * 0.5).toFloat()
                    levels[i] = (0.22f + wave * 0.55f + accent * 0.23f).coerceIn(0.18f, 1f)
                }
                invalidate()
            }
            start()
        }
    }

    private fun stopAnim() {
        animator?.cancel()
        animator = null
        for (i in 0 until barCount) levels[i] = idleLevels[i]
        invalidate()
    }

    override fun onDetachedFromWindow() {
        animator?.cancel()
        animator = null
        super.onDetachedFromWindow()
    }

    override fun onDraw(canvas: Canvas) {
        val w = width.toFloat().coerceAtLeast(1f)
        val h = height.toFloat().coerceAtLeast(1f)
        val gap = w * 0.12f
        val barW = ((w - gap * (barCount - 1)) / barCount).coerceAtLeast(1.5f)
        val radius = barW / 2f
        for (i in 0 until barCount) {
            val bh = (h * levels[i]).coerceIn(h * 0.18f, h)
            val left = i * (barW + gap)
            val top = (h - bh) / 2f
            canvas.drawRoundRect(left, top, left + barW, top + bh, radius, radius, paint)
        }
    }
}
