package ge.mo.lin.feature.mine

import android.graphics.Canvas
import android.graphics.Paint
import android.text.style.ReplacementSpan

/** 行尾占位，保证代码文本到右边缘有内边距（硬换行行生效）。 */
internal class ChatCodeRightPadSpan(private val widthPx: Int) : ReplacementSpan() {
    override fun getSize(
        paint: Paint,
        text: CharSequence?,
        start: Int,
        end: Int,
        fm: Paint.FontMetricsInt?,
    ): Int = widthPx.coerceAtLeast(0)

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
    ) = Unit
}
