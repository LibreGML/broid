package ge.mo.lin.common.ui

import android.content.Context
import android.graphics.Canvas
import android.graphics.Paint
import android.graphics.Rect
import android.graphics.Typeface
import android.util.AttributeSet
import android.util.TypedValue
import android.view.View

/**
 * City/meta chip label: sizes to ink bounds + padding and draws ink flush to both
 * padding edges so L/R gaps stay equal (TextView font metrics often look right-heavy).
 */
class CenteredChipTextView @JvmOverloads constructor(
    context: Context,
    attrs: AttributeSet? = null,
    defStyleAttr: Int = 0,
) : View(context, attrs, defStyleAttr) {

    private val paint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        style = Paint.Style.FILL
        textAlign = Paint.Align.LEFT
        typeface = Typeface.DEFAULT
        isSubpixelText = true
        isFakeBoldText = false
    }

    private val textBounds = Rect()

    var text: CharSequence = ""
        set(value) {
            if (field != value) {
                field = value
                requestLayout()
                invalidate()
            }
        }

    init {
        paint.color = 0xFF3B82B8.toInt()
        paint.textSize = TypedValue.applyDimension(
            TypedValue.COMPLEX_UNIT_SP, 11f, resources.displayMetrics,
        )
        if (attrs != null) {
            val ta = context.obtainStyledAttributes(
                attrs,
                intArrayOf(android.R.attr.text, android.R.attr.textColor, android.R.attr.textSize),
            )
            try {
                ta.getText(0)?.let { text = it }
                if (ta.hasValue(1)) paint.color = ta.getColor(1, paint.color)
                if (ta.hasValue(2)) paint.textSize = ta.getDimension(2, paint.textSize)
            } finally {
                ta.recycle()
            }
        }
    }

    fun setTextColor(color: Int) {
        if (paint.color != color) {
            paint.color = color
            invalidate()
        }
    }

    override fun onMeasure(widthMeasureSpec: Int, heightMeasureSpec: Int) {
        val content = text.toString()
        val padH = paddingLeft + paddingRight
        val padV = paddingTop + paddingBottom
        val textW: Int
        val textH: Int
        if (content.isEmpty()) {
            textW = 0
            textH = 0
        } else {
            paint.getTextBounds(content, 0, content.length, textBounds)
            // Exact ink width so horizontal padding is visually equal after flush draw.
            textW = textBounds.width().coerceAtLeast(1)
            textH = textBounds.height().coerceAtLeast(1)
        }
        val wantW = (textW + padH).coerceAtLeast(suggestedMinimumWidth)
        val wantH = (textH + padV).coerceAtLeast(suggestedMinimumHeight)
        setMeasuredDimension(
            resolveSize(wantW, widthMeasureSpec),
            resolveSize(wantH, heightMeasureSpec),
        )
    }

    override fun onDraw(canvas: Canvas) {
        super.onDraw(canvas)
        val content = text.toString()
        if (content.isEmpty()) return
        paint.getTextBounds(content, 0, content.length, textBounds)
        val padL = paddingLeft.toFloat()
        val padR = paddingRight.toFloat()
        val padT = paddingTop.toFloat()
        val padB = paddingBottom.toFloat()
        val contentW = width - padL - padR
        val contentH = height - padT - padB
        val inkW = textBounds.width().toFloat().coerceAtLeast(1f)
        val inkH = textBounds.height().toFloat().coerceAtLeast(1f)
        // Flush ink to the content box: left edge at padL, vertically centered.
        // (If parent gave extra width, still center the ink box inside content.)
        val inkLeft = padL + (contentW - inkW) / 2f
        val inkTop = padT + (contentH - inkH) / 2f
        val x = inkLeft - textBounds.left
        val y = inkTop - textBounds.top
        canvas.drawText(content, x, y, paint)
    }
}
