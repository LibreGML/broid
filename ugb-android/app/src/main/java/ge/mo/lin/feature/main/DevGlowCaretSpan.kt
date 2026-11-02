package ge.mo.lin.feature.main

import android.graphics.Canvas
import android.graphics.LinearGradient
import android.graphics.Paint
import android.graphics.RadialGradient
import android.graphics.RectF
import android.graphics.Shader
import android.text.style.ReplacementSpan
import kotlin.math.sin

/**
 * 打字机尾部炫光光标：青→蓝竖条 + 外晕 + 呼吸脉冲。
 * 需配合 TextView LAYER_TYPE_SOFTWARE 才能看到 Blur 外晕。
 */
class DevGlowCaretSpan(
    private val density: Float,
    private val phase: Float,
) : ReplacementSpan() {

    private val bar = Paint(Paint.ANTI_ALIAS_FLAG)
    private val bloom = Paint(Paint.ANTI_ALIAS_FLAG)
    private val tip = Paint(Paint.ANTI_ALIAS_FLAG)

    override fun getSize(
        paint: Paint,
        text: CharSequence?,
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
        return (10f * density).toInt()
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
        val h = (paint.textSize * 1.12f).coerceAtLeast(15f * density)
        val w = 2.6f * density
        val pulse = 0.52f + 0.48f * sin(phase * Math.PI * 2).toFloat()
        val spark = 0.35f + 0.65f * sin((phase + 0.25f) * Math.PI * 2).toFloat()
        val left = x + 2.6f * density
        val topY = y + paint.ascent() + (paint.descent() - paint.ascent() - h) * 0.5f
        val rect = RectF(left, topY, left + w, topY + h)
        val cx = rect.centerX()
        val cy = rect.centerY()
        val radius = w * 0.9f

        // 大范围径向光晕（软蓝青）
        val bloomR = 7.5f * density * (0.85f + 0.25f * pulse)
        bloom.shader = RadialGradient(
            cx,
            cy,
            bloomR,
            intArrayOf(
                android.graphics.Color.argb((120 * pulse).toInt().coerceIn(40, 140), 0x4F, 0xD0, 0xFF),
                android.graphics.Color.argb((70 * pulse).toInt().coerceIn(20, 90), 0x2F, 0x7B, 0xFF),
                android.graphics.Color.TRANSPARENT,
            ),
            floatArrayOf(0f, 0.45f, 1f),
            Shader.TileMode.CLAMP,
        )
        canvas.drawCircle(cx, cy, bloomR, bloom)
        bloom.shader = null

        // 竖条外模糊晕
        bloom.maskFilter = android.graphics.BlurMaskFilter(
            3.8f * density,
            android.graphics.BlurMaskFilter.Blur.NORMAL,
        )
        bloom.color = android.graphics.Color.argb(
            (100 * pulse).toInt().coerceIn(36, 120),
            0x5A,
            0xD8,
            0xFF,
        )
        canvas.drawRoundRect(
            RectF(
                rect.left - 2.4f * density,
                rect.top - 2f * density,
                rect.right + 2.4f * density,
                rect.bottom + 2f * density,
            ),
            radius * 2.2f,
            radius * 2.2f,
            bloom,
        )
        bloom.maskFilter = null

        // 主竖条：青顶 → 电蓝 → 深蓝
        bar.shader = LinearGradient(
            rect.left,
            rect.top,
            rect.left,
            rect.bottom,
            intArrayOf(0xFF9AF0FF.toInt(), 0xFF3D8BFF.toInt(), 0xFF1246B8.toInt()),
            floatArrayOf(0f, 0.42f, 1f),
            Shader.TileMode.CLAMP,
        )
        bar.alpha = (255 * (0.78f + 0.22f * pulse)).toInt().coerceIn(200, 255)
        canvas.drawRoundRect(rect, radius, radius, bar)
        bar.shader = null

        // 顶部高光点：像激光笔尖
        tip.shader = RadialGradient(
            cx,
            rect.top + 1.2f * density,
            2.8f * density,
            intArrayOf(
                android.graphics.Color.argb((230 * spark).toInt().coerceIn(120, 255), 0xFF, 0xFF, 0xFF),
                android.graphics.Color.argb((140 * spark).toInt().coerceIn(60, 180), 0x7A, 0xE7, 0xFF),
                android.graphics.Color.TRANSPARENT,
            ),
            floatArrayOf(0f, 0.4f, 1f),
            Shader.TileMode.CLAMP,
        )
        canvas.drawCircle(cx, rect.top + 1.2f * density, 2.8f * density, tip)
        tip.shader = null
    }
}
