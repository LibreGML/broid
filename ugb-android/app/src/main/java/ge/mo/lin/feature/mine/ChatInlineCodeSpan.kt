package ge.mo.lin.feature.mine

import android.graphics.Canvas
import android.graphics.Paint
import android.graphics.RectF
import android.graphics.Typeface
import android.text.TextPaint
import android.text.style.ReplacementSpan
import kotlin.math.ceil

/**
 * 行内代码：等宽 + 圆角底 + 水平/垂直内边距（约 3dp）。
 * 用 ReplacementSpan 自绘；整段可点按复制（由 [ChatMessageTextView] 命中）。
 */
internal class ChatInlineCodeSpan(
    private val bgColor: Int,
    /** 复制到剪贴板的原文（不含反引号） */
    val code: String,
) : ReplacementSpan() {

    private val bgPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        style = Paint.Style.FILL
        color = bgColor
    }
    private val rect = RectF()

    override fun getSize(
        paint: Paint,
        text: CharSequence?,
        start: Int,
        end: Int,
        fm: Paint.FontMetricsInt?,
    ): Int {
        if (text == null || end <= start) return 0
        val tp = codePaint(paint)
        val pad = padPx(paint)
        if (fm != null) {
            val pfm = tp.fontMetricsInt
            val extra = ceil(pad).toInt()
            fm.ascent = pfm.ascent - extra
            fm.descent = pfm.descent + extra
            fm.top = minOf(fm.ascent, pfm.top - extra)
            fm.bottom = maxOf(fm.descent, pfm.bottom + extra)
        }
        return ceil(tp.measureText(text, start, end) + pad * 2f).toInt().coerceAtLeast(0)
    }

    override fun draw(
        canvas: Canvas,
        text: CharSequence?,
        start: Int,
        end: Int,
        x: Float,
        top: Int,
        y: Int,
        bottom: Int,
        paint: Paint,
    ) {
        if (text == null || end <= start) return
        val tp = codePaint(paint)
        val pad = padPx(paint)
        val radius = radiusPx(paint)
        val textW = tp.measureText(text, start, end)
        val metrics = tp.fontMetrics
        val bgTop = y + metrics.ascent - pad
        val bgBottom = y + metrics.descent + pad
        rect.set(x, bgTop, x + textW + pad * 2f, bgBottom)
        bgPaint.color = bgColor
        canvas.drawRoundRect(rect, radius, radius, bgPaint)
        // 保留传入 paint 的颜色（气泡入/出站字色）
        tp.color = paint.color
        tp.alpha = paint.alpha
        canvas.drawText(text, start, end, x + pad, y.toFloat(), tp)
    }

    private fun codePaint(paint: Paint): TextPaint {
        val tp = TextPaint(paint)
        tp.typeface = Typeface.MONOSPACE
        tp.textSize = paint.textSize * TEXT_SCALE
        return tp
    }

    private fun density(paint: Paint): Float {
        val d = (paint as? TextPaint)?.density ?: 0f
        return if (d > 0.1f) d else 3f
    }

    private fun padPx(paint: Paint): Float = PAD_DP * density(paint)

    private fun radiusPx(paint: Paint): Float = RADIUS_DP * density(paint)

    companion object {
        private const val TEXT_SCALE = 0.92f
        /** 设计「约 3px」按 dp 落地，各密度下留白一致。 */
        private const val PAD_DP = 3f
        private const val RADIUS_DP = 4f

        fun backgroundColor(outgoing: Boolean): Int =
            if (outgoing) android.graphics.Color.argb(72, 0, 0, 0)
            else android.graphics.Color.argb(28, 0, 0, 0)
    }
}
