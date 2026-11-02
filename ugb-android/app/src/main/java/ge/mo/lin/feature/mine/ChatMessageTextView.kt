package ge.mo.lin.feature.mine

import android.content.ClipData
import android.content.ClipboardManager
import android.content.Context
import android.graphics.Canvas
import android.graphics.Rect
import android.graphics.RectF
import android.graphics.drawable.Drawable
import android.text.Spanned
import android.util.AttributeSet
import android.view.MotionEvent
import androidx.appcompat.widget.AppCompatTextView
import androidx.core.content.ContextCompat
import ge.mo.lin.R
import ge.mo.lin.common.ui.UgbTip
import kotlin.math.roundToInt

/**
 * 私聊正文：代码块整块小圆角底 + 右上角复制。
 * 复制热区在 [dispatchTouchEvent] 优先处理，避免被气泡 GestureDetector 吃掉。
 */
class ChatMessageTextView @JvmOverloads constructor(
    context: Context,
    attrs: AttributeSet? = null,
    defStyleAttr: Int = android.R.attr.textViewStyle,
) : AppCompatTextView(context, attrs, defStyleAttr) {

    private val fill = android.graphics.Paint(android.graphics.Paint.ANTI_ALIAS_FLAG).apply {
        style = android.graphics.Paint.Style.FILL
    }
    private val blockRect = RectF()
    private val iconDest = Rect()
    private val hotspots = ArrayList<CopyHotspot>(2)
    private val blockDrawList = ArrayList<BlockDraw>(2)
    private var downHotspot: CopyHotspot? = null

    private data class CopyHotspot(val hit: RectF, val code: String)
    private data class BlockDraw(
        val rect: RectF,
        val radius: Float,
        val color: Int,
        val iconTint: Int,
        val iconBounds: Rect,
    )

    override fun setText(text: CharSequence?, type: BufferType?) {
        super.setText(text, type)
        post {
            recomputeBlocks()
            invalidate()
        }
    }

    override fun onLayout(changed: Boolean, left: Int, top: Int, right: Int, bottom: Int) {
        super.onLayout(changed, left, top, right, bottom)
        recomputeBlocks()
    }

    override fun onDraw(canvas: Canvas) {
        if (blockDrawList.isEmpty()) recomputeBlocks()
        if (blockDrawList.isNotEmpty()) {
            canvas.save()
            canvas.translate(totalPaddingLeft.toFloat(), totalPaddingTop.toFloat())
            for (block in blockDrawList) {
                fill.color = block.color
                canvas.drawRoundRect(block.rect, block.radius, block.radius, fill)
                val drawable = copyDrawable(block.iconTint) ?: continue
                drawable.bounds = block.iconBounds
                drawable.draw(canvas)
            }
            canvas.restore()
        }
        super.onDraw(canvas)
    }

    override fun dispatchTouchEvent(event: MotionEvent): Boolean {
        when (event.actionMasked) {
            MotionEvent.ACTION_DOWN -> {
                if (hotspots.isEmpty()) recomputeBlocks()
                downHotspot = hotspotAt(event.x, event.y)
                if (downHotspot != null) {
                    parent?.requestDisallowInterceptTouchEvent(true)
                    return true
                }
            }
            MotionEvent.ACTION_UP -> {
                val down = downHotspot
                downHotspot = null
                if (down != null) {
                    if (down.hit.contains(event.x, event.y)) copyCode(down.code)
                    return true
                }
            }
            MotionEvent.ACTION_CANCEL -> downHotspot = null
        }
        return super.dispatchTouchEvent(event)
    }

    private fun recomputeBlocks() {
        hotspots.clear()
        blockDrawList.clear()
        val layout = layout ?: return
        val spanned = text as? Spanned ?: return
        if (spanned.isEmpty()) return
        val spans = spanned.getSpans(0, spanned.length, ChatCodeBlockSpan::class.java)
        if (spans.isEmpty()) return

        val density = resources.displayMetrics.density
        val iconSize = (ICON_DP * density).roundToInt()
        val iconPad = (ICON_PAD_DP * density).roundToInt()

        for (span in spans) {
            val start = spanned.getSpanStart(span)
            val end = spanned.getSpanEnd(span)
            if (start < 0 || end <= start) continue
            val firstLine = layout.getLineForOffset(start)
            val lastLine = layout.getLineForOffset((end - 1).coerceAtLeast(start))
            var top = layout.getLineTop(firstLine).toFloat() - span.padVPx
            var bottom = layout.getLineBottom(lastLine).toFloat() + span.padVPx
            top = top.coerceAtLeast(0f)
            bottom = bottom.coerceAtMost(layout.height.toFloat())
            val left = 0f
            val right = (width - totalPaddingLeft - totalPaddingRight)
                .toFloat()
                .coerceAtLeast(layout.width.toFloat())
            if (right <= left || bottom <= top) continue
            blockRect.set(left, top, right, bottom)
            val radius = span.radiusPx.coerceAtMost(blockRect.height() / 2f).coerceAtLeast(0f)

            val iconLeft = (right - iconPad - iconSize).roundToInt()
            val iconTop = (top + iconPad).roundToInt()
            iconDest.set(iconLeft, iconTop, iconLeft + iconSize, iconTop + iconSize)

            blockDrawList.add(
                BlockDraw(
                    rect = RectF(blockRect),
                    radius = radius,
                    color = span.backgroundColor,
                    iconTint = span.iconTint,
                    iconBounds = Rect(iconDest),
                ),
            )
            // 右上角热区放大，避免点不准
            val hit = (48f * density)
            hotspots.add(
                CopyHotspot(
                    hit = RectF(
                        totalPaddingLeft + right - hit,
                        totalPaddingTop + top,
                        totalPaddingLeft + right,
                        totalPaddingTop + top + hit,
                    ),
                    code = span.code,
                ),
            )
        }
    }

    private fun hotspotAt(x: Float, y: Float): CopyHotspot? =
        hotspots.firstOrNull { it.hit.contains(x, y) }

    private fun copyCode(code: String) {
        val cm = context.getSystemService(Context.CLIPBOARD_SERVICE) as ClipboardManager
        cm.setPrimaryClip(ClipData.newPlainText("code", code))
        UgbTip.show(this, R.string.chat_action_copied)
    }

    private fun copyDrawable(tint: Int): Drawable? {
        val d = ContextCompat.getDrawable(context, R.drawable.ic_chat_code_copy)?.mutate() ?: return null
        d.setTint(tint)
        return d
    }

    private companion object {
        const val ICON_DP = 14f
        const val ICON_PAD_DP = 6f
    }
}
