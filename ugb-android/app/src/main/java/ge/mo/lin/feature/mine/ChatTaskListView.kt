package ge.mo.lin.feature.mine

import android.content.Context
import android.graphics.drawable.Drawable
import android.graphics.drawable.GradientDrawable
import android.graphics.drawable.LayerDrawable
import android.util.AttributeSet
import android.util.TypedValue
import android.view.Gravity
import android.view.View
import android.widget.ImageView
import android.widget.LinearLayout
import android.widget.TextView
import androidx.core.content.ContextCompat
import androidx.core.graphics.ColorUtils
import ge.mo.lin.R

/**
 * 任务清单卡：圆角浅底 + 圆勾选（未选描边 / 已选主题色底+白对勾）+ completed。
 * 无标题；是否可点由 [bind] 的 interactive 控制（仅发送方）。
 */
class ChatTaskListView @JvmOverloads constructor(
    context: Context,
    attrs: AttributeSet? = null,
) : LinearLayout(context, attrs) {

    private val density = resources.displayMetrics.density
    private val rowsHost: LinearLayout
    private val footer: TextView
    private var accent = 0xFF7A5AF8.toInt()
    private var onToggle: ((Int) -> Unit)? = null
    private var interactive = false

    init {
        orientation = VERTICAL
        val padH = (14 * density).toInt()
        val padV = (10 * density).toInt()
        setPadding(padH, padV, padH, (12 * density).toInt())
        minimumWidth = (220 * density).toInt()
        clipToPadding = false
        rowsHost = LinearLayout(context).apply {
            orientation = VERTICAL
            layoutParams = LayoutParams(LayoutParams.MATCH_PARENT, LayoutParams.WRAP_CONTENT)
        }
        footer = TextView(context).apply {
            setTextSize(TypedValue.COMPLEX_UNIT_SP, 13f)
            gravity = Gravity.CENTER
            includeFontPadding = false
            val lp = LayoutParams(LayoutParams.MATCH_PARENT, LayoutParams.WRAP_CONTENT)
            lp.topMargin = (10 * density).toInt()
            layoutParams = lp
        }
        addView(rowsHost)
        addView(footer)
        tag = VIEW_TAG
    }

    fun bind(
        data: ChatTaskList.Data,
        accentColor: Int,
        interactive: Boolean,
        onToggle: (Int) -> Unit,
        onLong: () -> Boolean,
    ) {
        this.accent = accentColor
        this.interactive = interactive
        this.onToggle = if (interactive) onToggle else null
        applyCardBackground()
        rowsHost.removeAllViews()
        val dividerColor = ColorUtils.setAlphaComponent(accent, 40)
        data.items.forEachIndexed { index, item ->
            if (index > 0) rowsHost.addView(divider(dividerColor))
            rowsHost.addView(row(index, item))
        }
        footer.setTextColor(accent)
        footer.text = "${data.done} of ${data.total} completed"
        isLongClickable = true
        setOnLongClickListener { onLong() }
    }

    private fun applyCardBackground() {
        background = GradientDrawable().apply {
            shape = GradientDrawable.RECTANGLE
            cornerRadius = 18f * density
            // 浅底 + 主题轻染色，接近图中 lavender 卡
            setColor(ColorUtils.compositeColors(ColorUtils.setAlphaComponent(accent, 32), 0xFFF6F2FF.toInt()))
        }
    }

    private fun divider(color: Int): View =
        View(context).apply {
            layoutParams = LayoutParams(LayoutParams.MATCH_PARENT, (1 * density).toInt().coerceAtLeast(1)).apply {
                topMargin = (1 * density).toInt()
                bottomMargin = (1 * density).toInt()
            }
            setBackgroundColor(color)
        }

    private fun row(index: Int, item: ChatTaskList.Item): LinearLayout {
        val row = LinearLayout(context).apply {
            orientation = HORIZONTAL
            gravity = Gravity.CENTER_VERTICAL
            val v = (11 * density).toInt()
            setPadding(0, v, 0, v)
            // 扩大点按热区，但仅发送方可点
            isClickable = interactive
            isFocusable = interactive
            if (interactive) {
                setOnClickListener {
                    // 防抖：同一行短时间重复点忽略（外层还有 message 级锁）
                    val now = System.currentTimeMillis()
                    if (now - lastClickMs < 400L) return@setOnClickListener
                    lastClickMs = now
                    onToggle?.invoke(index)
                }
            } else {
                setOnClickListener(null)
            }
        }
        val checkSize = (24 * density).toInt()
        val check = ImageView(context).apply {
            layoutParams = LayoutParams(checkSize, checkSize).apply {
                marginEnd = (12 * density).toInt()
            }
            setImageDrawable(checkDrawable(item.checked))
            scaleType = ImageView.ScaleType.CENTER_INSIDE
            importantForAccessibility = IMPORTANT_FOR_ACCESSIBILITY_NO
        }
        val label = TextView(context).apply {
            layoutParams = LayoutParams(0, LayoutParams.WRAP_CONTENT, 1f)
            text = item.text
            setTextColor(0xFF1A1A1A.toInt())
            setTextSize(TypedValue.COMPLEX_UNIT_SP, 16f)
            includeFontPadding = false
            maxLines = 4
            if (item.checked) {
                paint.isStrikeThruText = true
                alpha = 0.70f
            } else {
                paint.isStrikeThruText = false
                alpha = 1f
            }
        }
        row.addView(check)
        row.addView(label)
        return row
    }

    /** 未选：空心圆；已选：主题色圆底 + 白色对勾（不对勾整图 tint）。 */
    private fun checkDrawable(checked: Boolean): Drawable {
        val stroke = (1.8f * density).toInt().coerceAtLeast(2)
        val circle = GradientDrawable().apply {
            shape = GradientDrawable.OVAL
            setStroke(stroke, accent)
            setColor(if (checked) accent else 0x00000000)
        }
        if (!checked) return circle
        val mark = ContextCompat.getDrawable(context, R.drawable.ic_check_mark_white)?.mutate()
            ?: return circle
        val layer = LayerDrawable(arrayOf(circle, mark))
        val inset = (3.5f * density).toInt().coerceAtLeast(3)
        layer.setLayerInset(1, inset, inset, inset, inset)
        return layer
    }

    private var lastClickMs = 0L

    companion object {
        const val VIEW_TAG = "chat_task_list"
    }
}
