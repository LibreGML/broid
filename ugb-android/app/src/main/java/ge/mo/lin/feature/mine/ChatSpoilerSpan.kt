package ge.mo.lin.feature.mine

import android.graphics.Canvas
import android.graphics.Paint
import android.graphics.RectF
import android.os.SystemClock
import android.text.Spanned
import android.text.TextPaint
import android.text.style.CharacterStyle
import android.text.style.MetricAffectingSpan
import android.text.style.ReplacementSpan
import androidx.core.graphics.ColorUtils
import kotlin.math.cos
import kotlin.math.max
import kotlin.math.sin
import kotlin.random.Random

/**
 * Telegram 风格剧透（ReplacementSpan）。
 *
 * - 未揭开：颗粒直接蒙住文字（无矩形白底），宽度 = 揭开后正文宽度
 * - 揭开中：revealProgress∈(0,1) 时本类不画，由 [ChatMessageTextView] 擦除动画负责
 * - 揭开完：revealProgress≥1 画正文；**保留 Span**，避免 removeSpan 引起重排
 *
 * 粒子缓冲每粒 8 float：regionIndex, nx, ny, radiusDp, phase, vx, vy, baseAlpha
 */
internal class ChatSpoilerSpan(
    val particleRgb: Int,
    /** 遮罩内纯文本，揭开动画由 TextView 自行淡入绘制 */
    val plainText: String,
    var revealProgress: Float = 0f,
) : ReplacementSpan() {

    var regions: List<RectF> = emptyList()
    /** 与 [regions] 等长，每段遮罩对应 Layout 基线，揭开画字用 */
    var regionBaselines: FloatArray = FloatArray(0)
    var particles: FloatArray = Empty
        private set
    /** 与 [PARTICLE_STYLE] 对齐；样式改版后强制重建 */
    var particleStyle: Int = 0
        private set
    /** 持久化键（消息 id + 序号 + plain）；揭开后写入本地，重进会话仍保持揭开 */
    var persistId: String = ""
    /** 同消息多 TextView 作用域（表单元格等），供 [persistId] 生成 */
    var persistScope: String = ""
    var persistIndex: Int = -1

    val isFullyRevealed: Boolean get() = revealProgress >= 0.999f
    val needsAnimation: Boolean get() = revealProgress < 0.999f

    private var cachedWidth = -1
    private var cachedStart = -1
    private var cachedEnd = -1
    private var density: Float = 3f
    private val fill = Paint(Paint.ANTI_ALIAS_FLAG).apply { style = Paint.Style.FILL }

    fun rebuildParticles(density: Float) {
        this.density = density.coerceAtLeast(1f)
        if (regions.isEmpty()) {
            rebuildParticlesForSize(
                widthPx = paintMeasureFallback(),
                heightPx = (this.density * 14f).coerceAtLeast(8f),
            )
            return
        }
        val dens = this.density
        val areaDp = regions.sumOf { ((it.width() / dens) * (it.height() / dens)).toDouble() }
        // 密到能蒙住字；无白底时靠更大更密的颗粒盖住
        val count = max(22, (areaDp / 2.6).toInt().coerceAtMost(320))
        val weights = regions.map { max(1f, it.width() * it.height()) }
        val totalW = weights.sum()
        val rnd = Random((regions.hashCode() * 9973) xor (count * 17) xor PARTICLE_STYLE)
        val buf = FloatArray(count * STRIDE)
        for (i in 0 until count) {
            var pick = rnd.nextFloat() * totalW
            var idx = 0
            for (w in weights.indices) {
                pick -= weights[w]
                if (pick <= 0f) {
                    idx = w
                    break
                }
                idx = w
            }
            val ang = rnd.nextFloat() * (Math.PI * 2).toFloat()
            val speed = 0.75f + rnd.nextFloat() * 1.4f
            val o = i * STRIDE
            buf[o] = idx.toFloat()
            // 铺满文字宽度（略内收 2%），揭开后字有多长蒙层就多长
            buf[o + 1] = 0.02f + rnd.nextFloat() * 0.96f
            buf[o + 2] = 0.04f + rnd.nextFloat() * 0.92f
            buf[o + 3] = 0.55f + rnd.nextFloat() * 0.95f
            buf[o + 4] = rnd.nextFloat() * (Math.PI * 2).toFloat()
            buf[o + 5] = cos(ang) * speed
            buf[o + 6] = sin(ang) * speed
            buf[o + 7] = 0.70f + rnd.nextFloat() * 0.28f
        }
        particles = buf
        particleStyle = PARTICLE_STYLE
    }

    private fun paintMeasureFallback(): Float =
        cachedWidth.toFloat().coerceAtLeast(plainText.length * density * 6f).coerceAtLeast(8f)

    private fun rebuildParticlesForSize(widthPx: Float, heightPx: Float) {
        val dens = density
        val areaDp = (widthPx / dens) * (heightPx / dens)
        val count = max(22, (areaDp / 2.6).toInt().coerceAtMost(320))
        val rnd = Random((plainText.hashCode() * 7919) xor (count * 17) xor PARTICLE_STYLE)
        val buf = FloatArray(count * STRIDE)
        for (i in 0 until count) {
            val ang = rnd.nextFloat() * (Math.PI * 2).toFloat()
            val speed = 0.75f + rnd.nextFloat() * 1.4f
            val o = i * STRIDE
            buf[o] = 0f
            buf[o + 1] = 0.02f + rnd.nextFloat() * 0.96f
            buf[o + 2] = 0.04f + rnd.nextFloat() * 0.92f
            buf[o + 3] = 0.55f + rnd.nextFloat() * 0.95f
            buf[o + 4] = rnd.nextFloat() * (Math.PI * 2).toFloat()
            buf[o + 5] = cos(ang) * speed
            buf[o + 6] = sin(ang) * speed
            buf[o + 7] = 0.70f + rnd.nextFloat() * 0.28f
        }
        particles = buf
        particleStyle = PARTICLE_STYLE
    }

    override fun getSize(
        paint: Paint,
        text: CharSequence,
        start: Int,
        end: Int,
        fm: Paint.FontMetricsInt?,
    ): Int {
        if (fm != null) {
            val pfm = paint.fontMetricsInt
            fm.ascent = pfm.ascent
            fm.descent = pfm.descent
            fm.top = pfm.top
            fm.bottom = pfm.bottom
        }
        if (cachedWidth < 0 || cachedStart != start || cachedEnd != end) {
            // 与揭开后排版同一套度量（含粗体等 MetricAffectingSpan），避免揭开宽度跳变
            val tp = measurePaint(paint, text, start, end)
            cachedWidth = tp.measureText(text, start, end).toInt().coerceAtLeast(1)
            cachedStart = start
            cachedEnd = end
        }
        return cachedWidth
    }

    override fun draw(
        canvas: Canvas,
        text: CharSequence,
        start: Int,
        end: Int,
        x: Float,
        top: Int,
        y: Int,
        bottom: Int,
        paint: Paint,
    ) {
        when {
            revealProgress >= 0.999f -> {
                val tp = drawPaint(paint, text, start, end)
                canvas.drawText(text, start, end, x, y.toFloat(), tp)
            }
            revealProgress > 0.001f -> {
                // 揭开动画由 TextView 擦除绘制，这里留空
            }
            else -> {
                drawIdleMask(canvas, paint, x, y.toFloat())
            }
        }
    }

    private fun drawIdleMask(canvas: Canvas, paint: Paint, x: Float, baseline: Float) {
        val dens = density.coerceAtLeast(1f)
        // 严格用 getSize 缓存宽 = 揭开后文字宽
        val w = cachedWidth.toFloat().coerceAtLeast(2f * dens)
        val ink = android.graphics.Rect()
        paint.getTextBounds("国", 0, 1, ink)
        val top: Float
        val bottom: Float
        if (ink.height() > 0) {
            top = baseline + ink.top
            bottom = baseline + ink.bottom
        } else {
            val size = paint.textSize
            top = baseline - size * 0.92f
            bottom = baseline + size * 0.16f
        }
        if (bottom <= top || w < 1f) return
        if (particles.isEmpty() || particleStyle != PARTICLE_STYLE) {
            rebuildParticlesForSize(w, bottom - top)
        }
        val timeSec = (SystemClock.uptimeMillis() % 100_000L) / 1000f
        val jitterAmp = 0.55f * dens
        val stride = STRIDE
        var i = 0
        val rw = w
        val rh = (bottom - top).coerceAtLeast(1f)
        // 仅四角极轻淡出，去掉硬直角边，但不缩短蒙层长度
        val fadeX = (rw * 0.08f).coerceAtLeast(1.2f * dens)
        val fadeY = (rh * 0.14f).coerceAtLeast(1.0f * dens)
        while (i + stride <= particles.size) {
            val nx = particles[i + 1]
            val ny = particles[i + 2]
            val radius = particles[i + 3] * dens
            val phase = particles[i + 4]
            val baseA = particles[i + 7]
            val jx = sin(timeSec * 3.2f + phase) * jitterAmp
            val jy = cos(timeSec * 2.7f + phase * 1.4f) * jitterAmp
            val pulse = 0.82f + 0.18f * (0.5f + 0.5f * sin(timeSec * 4.4f + phase))
            val cx = x + nx * rw + jx
            val cy = top + ny * rh + jy
            val edgeMul = minOf(
                ((cx - x) / fadeX).coerceIn(0f, 1f),
                ((x + w - cx) / fadeX).coerceIn(0f, 1f),
                ((cy - top) / fadeY).coerceIn(0f, 1f),
                ((bottom - cy) / fadeY).coerceIn(0f, 1f),
            )
            val soft = 0.65f + 0.35f * edgeMul
            val alpha = (baseA * pulse * soft * 255f).toInt().coerceIn(0, 255)
            if (alpha >= 8) {
                fill.color = ColorUtils.setAlphaComponent(particleRgb, alpha)
                canvas.drawCircle(cx, cy, radius, fill)
            }
            i += stride
        }
    }

    companion object {
        const val STRIDE = 8
        /** 密颗粒蒙字 + 等宽不重排；改版时递增 */
        const val PARTICLE_STYLE = 7
        val Empty = FloatArray(0)

        fun particleRgb(outgoing: Boolean): Int =
            if (outgoing) android.graphics.Color.WHITE
            else android.graphics.Color.rgb(52, 52, 60)

        private fun measurePaint(paint: Paint, text: CharSequence, start: Int, end: Int): TextPaint {
            val tp = TextPaint(paint)
            if (text is Spanned) {
                text.getSpans(start, end, MetricAffectingSpan::class.java).forEach { span ->
                    if (span !is ChatSpoilerSpan) span.updateMeasureState(tp)
                }
            }
            return tp
        }

        private fun drawPaint(paint: Paint, text: CharSequence, start: Int, end: Int): TextPaint {
            val tp = TextPaint(paint)
            if (text is Spanned) {
                text.getSpans(start, end, MetricAffectingSpan::class.java).forEach { span ->
                    if (span !is ChatSpoilerSpan) span.updateMeasureState(tp)
                }
                text.getSpans(start, end, CharacterStyle::class.java).forEach { span ->
                    if (span !is ChatSpoilerSpan && span !is MetricAffectingSpan) {
                        span.updateDrawState(tp)
                    }
                }
            }
            return tp
        }
    }
}
