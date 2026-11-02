package ge.mo.lin.feature.trend

import android.content.Context
import android.graphics.Canvas
import android.graphics.Paint
import android.graphics.Path
import android.os.SystemClock
import android.util.AttributeSet
import androidx.appcompat.widget.AppCompatTextView
import kotlin.math.PI
import kotlin.math.sin

/** Fixed bounds: only the wave moves. Recording state owns the animation lifecycle. */
class CommentVoiceHoldView @JvmOverloads constructor(
    context: Context,
    attrs: AttributeSet? = null,
) : AppCompatTextView(context, attrs) {
    private val wavePaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        style = Paint.Style.STROKE
        strokeWidth = resources.displayMetrics.density * 1.5f
    }
    private val wavePath = Path()

    /** 录音波浪色（默认评论青蓝） */
    var waveColor: Int = 0x28237FA5
        set(value) {
            field = value
            invalidate()
        }

    /** 上滑取消时的波浪色 */
    var waveCancelColor: Int = 0x24D65A77
        set(value) {
            field = value
            invalidate()
        }

    var level = 0.12f
    var canceling = false
        set(value) {
            field = value
            invalidate()
        }
    var recording = false
        set(value) {
            field = value
            invalidate()
        }

    override fun onDraw(canvas: Canvas) {
        if (recording) {
            val saved = canvas.save()
            canvas.clipRect(paddingLeft.toFloat(), 0f, (width - paddingRight).toFloat(), height.toFloat())
            wavePaint.color = if (canceling) waveCancelColor else waveColor
            val phase = SystemClock.uptimeMillis() / 650.0
            val amplitude = height * (0.05f + 0.09f * level.coerceIn(0f, 1f))
            for (band in 0..2) {
                wavePath.reset()
                val center = height * (0.25f + band * 0.25f)
                for (x in 0..width step 4) {
                    val y = center +
                        sin(x.toDouble() / width.coerceAtLeast(1) * PI * 3 - phase + band * 0.7)
                            .toFloat() * amplitude
                    if (x == 0) wavePath.moveTo(0f, y) else wavePath.lineTo(x.toFloat(), y)
                }
                canvas.drawPath(wavePath, wavePaint)
            }
            canvas.restoreToCount(saved)
            if (isAttachedToWindow && windowVisibility == VISIBLE) postInvalidateOnAnimation()
        }
        super.onDraw(canvas)
    }
}
