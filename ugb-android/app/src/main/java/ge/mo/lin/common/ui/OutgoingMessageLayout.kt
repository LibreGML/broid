package ge.mo.lin.common.ui

import android.content.Context
import android.util.AttributeSet
import android.view.View
import android.view.ViewGroup
import kotlin.math.max
import kotlin.math.min

/** Sizes just the message surface. Delivery status is a separate sibling below it. */
class OutgoingMessageLayout @JvmOverloads constructor(
    context: Context, attrs: AttributeSet? = null,
) : ViewGroup(context, attrs) {
    private val d = resources.displayMetrics.density
    private var content: View? = null
    private var insetX = 0
    private var insetY = 0

    val hasMessageContent: Boolean
        get() = (0 until childCount).any { getChildAt(it).visibility != GONE }

    override fun onMeasure(widthMeasureSpec: Int, heightMeasureSpec: Int) {
        content = (0 until childCount).map { getChildAt(it) }.firstOrNull { it.visibility != GONE }
        val c = content
        if (c == null) {
            setMeasuredDimension(resolveSize(0, widthMeasureSpec), resolveSize(0, heightMeasureSpec))
            return
        }
        val limit = if (MeasureSpec.getMode(widthMeasureSpec) == MeasureSpec.UNSPECIFIED)
            (280 * d).toInt() else min(MeasureSpec.getSize(widthMeasureSpec), (280 * d).toInt())
        val horizontal = (15 * d).toInt()
        val vertical = (10 * d).toInt()
        val fixedHeight = c.layoutParams?.height ?: LayoutParams.WRAP_CONTENT
        c.measure(MeasureSpec.makeMeasureSpec((limit - 2 * horizontal).coerceAtLeast(0), MeasureSpec.AT_MOST),
            if (fixedHeight >= 0) MeasureSpec.makeMeasureSpec(fixedHeight, MeasureSpec.EXACTLY)
            else MeasureSpec.makeMeasureSpec(0, MeasureSpec.UNSPECIFIED))
        val width = min(limit, max((48 * d).toInt(), c.measuredWidth + 2 * horizontal))
        val height = max((44 * d).toInt(), c.measuredHeight + 2 * vertical)
        setMeasuredDimension(resolveSize(width, widthMeasureSpec), resolveSize(height, heightMeasureSpec))
        insetX = ((measuredWidth - c.measuredWidth) / 2).coerceAtLeast(0)
        insetY = ((measuredHeight - c.measuredHeight) / 2).coerceAtLeast(0)
    }

    override fun onLayout(changed: Boolean, l: Int, t: Int, r: Int, b: Int) {
        content?.let { it.layout(insetX, insetY, insetX + it.measuredWidth, insetY + it.measuredHeight) }
    }

    override fun generateDefaultLayoutParams(): LayoutParams = LayoutParams(LayoutParams.WRAP_CONTENT, LayoutParams.WRAP_CONTENT)
    override fun generateLayoutParams(attrs: AttributeSet?): LayoutParams = LayoutParams(context, attrs)
}
