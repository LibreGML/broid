package ge.mo.lin.feature.trend

import android.content.Context
import android.graphics.Canvas
import android.graphics.Paint
import android.graphics.Path
import android.os.SystemClock
import android.provider.Settings
import android.util.AttributeSet
import android.view.View

/** A stationary thumbnail is revealed from its bottom edge using real upload bytes. */
class UploadProgressView @JvmOverloads constructor(context: Context, attrs: AttributeSet? = null) : View(context, attrs) {
    private val paint = Paint(Paint.ANTI_ALIAS_FLAG)
    private val check = Path()
    private var progress = 0f
    private var state = UploadState.QUEUED
    private var completedAt = 0L
    private val density = resources.displayMetrics.density
    private val reducedMotion = Settings.Global.getFloat(context.contentResolver, Settings.Global.ANIMATOR_DURATION_SCALE, 1f) == 0f
    internal fun bind(value: Float, next: UploadState) {
        progress = value.coerceIn(0f, 1f)
        if (next == UploadState.DONE && state != next) completedAt = SystemClock.uptimeMillis()
        state = next
        contentDescription = when (state) {
            UploadState.FAILED, UploadState.AUDIT_FAILED -> "上传或审核失败，点击重试"
            UploadState.AUDITING -> "审核中"
            UploadState.DONE -> "上传完成"
            else -> "上传进度${(progress * 100).toInt()}%"
        }
        invalidate()
    }
    override fun onDraw(canvas: Canvas) {
        super.onDraw(canvas)
        if (state == UploadState.DONE) {
            val age = SystemClock.uptimeMillis() - completedAt
            if (reducedMotion || age > 850) return
            val scale = if (age < 230) 0.75f + 0.35f * kotlin.math.sin(age / 230f * Math.PI / 2).toFloat() else 1f
            paint.color = 0xFFFFFFFF.toInt()
            paint.alpha = if (age < 430) 255 else ((850 - age) / 420f * 255).toInt().coerceIn(0, 255)
            paint.style = Paint.Style.STROKE
            paint.strokeWidth = 2.2f * density
            paint.strokeCap = Paint.Cap.ROUND
            canvas.save()
            canvas.scale(scale, scale, width / 2f, height / 2f)
            paint.setShadowLayer(3f * density, 0f, density, 0xAA000000.toInt())
            check.reset(); check.moveTo(width * .39f, height * .50f); check.lineTo(width * .47f, height * .58f); check.lineTo(width * .63f, height * .41f)
            canvas.drawPath(check, paint)
            paint.clearShadowLayer()
            canvas.restore()
            postInvalidateOnAnimation()
            return
        }
        paint.style = Paint.Style.FILL
        paint.color = when (state) {
            UploadState.FAILED, UploadState.AUDIT_FAILED -> 0x994A1425.toInt()
            UploadState.AUDITING -> 0x990D1020.toInt()
            else -> 0x990D1020.toInt()
        }
        val cover = when (state) {
            UploadState.AUDITING -> height.toFloat()
            UploadState.DONE -> 0f
            else -> height * (1f - progress)
        }
        canvas.drawRect(0f, 0f, width.toFloat(), cover, paint)
        paint.color = 0xFFFFFFFF.toInt()
        when (state) {
            UploadState.FAILED, UploadState.AUDIT_FAILED -> {
                paint.textSize = 11f * resources.displayMetrics.scaledDensity
                paint.textAlign = Paint.Align.CENTER
                canvas.drawText(if (state == UploadState.AUDIT_FAILED) "审核失败" else "点击重试", width / 2f, height / 2f + 4 * density, paint)
            }
            UploadState.AUDITING -> {
                paint.textSize = 11f * resources.displayMetrics.scaledDensity
                paint.textAlign = Paint.Align.CENTER
                canvas.drawText("审核中", width / 2f, height / 2f + 4 * density, paint)
            }
            else -> {
                val r = 15f * density
                paint.style = Paint.Style.STROKE; paint.strokeWidth = 1.5f * density
                paint.alpha = 65
                canvas.drawCircle(width / 2f, height / 2f, r, paint)
                paint.alpha = 255
                canvas.drawArc(width / 2f-r, height / 2f-r, width / 2f+r, height / 2f+r, -90f, 360f * progress, false, paint)
            }
        }
    }
    override fun onDetachedFromWindow() { clearAnimation(); super.onDetachedFromWindow() }
}
enum class UploadState { QUEUED, UPLOADING, FAILED, AUDITING, AUDIT_FAILED, DONE }
data class UploadVisual(val progress: Float = 0f, val state: UploadState = UploadState.QUEUED)
