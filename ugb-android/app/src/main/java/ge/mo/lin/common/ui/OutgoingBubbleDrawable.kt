package ge.mo.lin.common.ui

import android.content.Context
import android.graphics.Canvas
import android.graphics.ColorFilter
import android.graphics.LinearGradient
import android.graphics.Matrix
import android.graphics.Outline
import android.graphics.Paint
import android.graphics.Path
import android.graphics.PixelFormat
import android.graphics.Rect
import android.graphics.Shader
import android.graphics.drawable.Drawable
import ge.mo.lin.R
import kotlin.math.min

/** Continuous, full corners; the same outline defines the lifted preview shadow. */
class OutgoingBubbleDrawable(
    context: Context,
    private val incoming: Boolean = false,
    palette: Palette? = null,
) : Drawable() {
    data class Palette(val mid: Int, val start: Int, val end: Int)

    private val density = context.resources.displayMetrics.density
    private val defaultMid = context.getColor(R.color.chat_outgoing_bubble)
    private val defaultStart = context.getColor(R.color.chat_bubble_start)
    private val defaultEnd = context.getColor(R.color.chat_bubble_end)
    private val fill = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        color = palette?.mid ?: defaultMid
    }
    private var gradientStart = palette?.start ?: defaultStart
    private var gradientEnd = palette?.end ?: defaultEnd
    private val silhouette = Path()
    private val outlineShape = Path()
    private var drawableAlpha = 255

    /** 主题切换时原地改色，避免重建 ViewHolder。 */
    fun applyPalette(palette: Palette?) {
        if (incoming) return
        val mid = palette?.mid ?: defaultMid
        val start = palette?.start ?: defaultStart
        val end = palette?.end ?: defaultEnd
        if (fill.color == mid && gradientStart == start && gradientEnd == end) return
        fill.color = mid
        gradientStart = start
        gradientEnd = end
        if (!bounds.isEmpty) onBoundsChange(bounds)
        invalidateSelf()
    }

    override fun onBoundsChange(bounds: Rect) {
        val w = bounds.width() / density
        val h = bounds.height() / density
        val r = min(23f, min(w / 2f, h / 2f))
        val end = min(12f, r)
        val k = .72f
        silhouette.rewind()
        silhouette.moveTo(r, 0f)
        silhouette.lineTo(w - r, 0f)
        silhouette.cubicTo(w - r + r * k, 0f, w, r - r * k, w, r)
        silhouette.lineTo(w, h - end)
        silhouette.cubicTo(w, h - end + end * k, w - end + end * k, h, w - end, h)
        silhouette.lineTo(r, h)
        silhouette.cubicTo(r - r * k, h, 0f, h - r + r * k, 0f, h - r)
        silhouette.lineTo(0f, r)
        silhouette.cubicTo(0f, r - r * k, r - r * k, 0f, r, 0f)
        silhouette.close()
        if (incoming) silhouette.transform(Matrix().apply { setScale(-1f, 1f); postTranslate(w, 0f) })
        outlineShape.set(silhouette)
        outlineShape.transform(Matrix().apply { setScale(density, density) })
        outlineShape.offset(bounds.left.toFloat(), bounds.top.toFloat())
        if (incoming) { fill.shader = null; fill.color = android.graphics.Color.WHITE }
        else fill.shader = LinearGradient(0f, 0f, w.coerceAtLeast(1f), h.coerceAtLeast(1f),
            intArrayOf(gradientStart, fill.color, gradientEnd),
            floatArrayOf(0f, .52f, 1f), Shader.TileMode.CLAMP)
    }

    override fun draw(canvas: Canvas) {
        val save = canvas.save()
        canvas.translate(bounds.left.toFloat(), bounds.top.toFloat())
        canvas.scale(density, density)
        fill.alpha = drawableAlpha
        canvas.drawPath(silhouette, fill)
        canvas.restoreToCount(save)
    }

    @Suppress("DEPRECATION")
    override fun getOutline(outline: Outline) {
        if (outlineShape.isEmpty) outline.setEmpty() else outline.setConvexPath(outlineShape)
        outline.alpha = drawableAlpha / 255f
    }

    override fun setAlpha(alpha: Int) { drawableAlpha = alpha.coerceIn(0, 255); invalidateSelf() }
    override fun getAlpha(): Int = drawableAlpha
    override fun setColorFilter(colorFilter: ColorFilter?) { fill.colorFilter = colorFilter; invalidateSelf() }
    @Deprecated("Drawable opacity is not used on modern Android")
    override fun getOpacity(): Int = PixelFormat.TRANSLUCENT
}
