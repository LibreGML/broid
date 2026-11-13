package ge.mo.lin.common.widget

import android.content.Context
import android.graphics.Typeface
import android.util.AttributeSet
import android.util.TypedValue
import android.view.Gravity
import android.view.View
import android.widget.FrameLayout
import android.widget.ImageView
import android.widget.LinearLayout
import android.widget.TextView
import androidx.appcompat.widget.AppCompatImageView
import androidx.appcompat.widget.AppCompatTextView
import androidx.core.content.ContextCompat
import ge.mo.lin.R
import ge.mo.lin.common.ui.UgbMotion

/**
 * 悬浮胶囊底栏内 Tab：
 * 选中为 Telegram 式横向宽胶囊（宽>高 stadium），完整包住图标+文案。
 * Tab order (L->R): 交友 / 广场 / 首页 / 消息 / 我的.
 */
class UgbBottomTabBar @JvmOverloads constructor(
    context: Context,
    attrs: AttributeSet? = null,
) : LinearLayout(context, attrs) {
    private var selectedIndex = 2
    private var onTabSelected: ((Int, String) -> Unit)? = null
    private var onTabInteraction: ((Int, Boolean) -> Unit)? = null
    private var onTabLongClick: ((Int, View) -> Boolean)? = null
    private val badges = mutableListOf<TextView>()
    private val icons = mutableListOf<ImageView>()
    private val labels = mutableListOf<TextView>()
    private val tabAnchors = mutableListOf<View>()
    private val tabColumns = mutableListOf<LinearLayout>()

    init {
        orientation = HORIZONTAL
        gravity = Gravity.CENTER
        clipChildren = false
        clipToPadding = false
        isBaselineAligned = false
        setBackgroundColor(0x00000000)
        setPadding(dp(4), dp(3), dp(4), dp(3))
        TAB_LABELS.forEachIndexed { index, label ->
            addView(tab(label, index), LayoutParams(0, LayoutParams.MATCH_PARENT, 1f))
        }
        renderSelection()
    }

    fun setOnTabSelectedListener(listener: (index: Int, label: String) -> Unit) {
        onTabSelected = listener
    }

    fun setOnTabInteractionListener(listener: (index: Int, reselected: Boolean) -> Unit) {
        onTabInteraction = listener
    }

    fun setOnTabLongClickListener(listener: (index: Int, anchor: View) -> Boolean) {
        onTabLongClick = listener
    }

    fun tabAnchor(index: Int): View? = tabAnchors.getOrNull(index)

    fun select(index: Int, notify: Boolean = true) {
        require(index in TAB_LABELS.indices)
        val reselected = selectedIndex == index
        selectedIndex = index
        renderSelection()
        if (notify) {
            onTabSelected?.invoke(index, TAB_LABELS[index])
            onTabInteraction?.invoke(index, reselected)
        }
    }

    fun setBadge(index: Int, count: Int) {
        require(index in TAB_LABELS.indices)
        badges[index].apply {
            visibility = if (count > 0) View.VISIBLE else View.GONE
            text = when {
                count > 99 -> "99+"
                count > 0 -> count.toString()
                else -> ""
            }
        }
    }

    private fun tab(label: String, index: Int): FrameLayout = FrameLayout(context).apply {
        clipChildren = false
        clipToPadding = false
        isClickable = true
        isFocusable = true
        isLongClickable = true
        contentDescription = label
        tabAnchors += this

        val column = LinearLayout(context).apply {
            orientation = LinearLayout.VERTICAL
            gravity = Gravity.CENTER_HORIZONTAL
            clipChildren = false
            clipToPadding = false
            setPadding(dp(CAPSULE_H_PAD), dp(CAPSULE_V_PAD), dp(CAPSULE_H_PAD), dp(CAPSULE_V_PAD))
            minimumWidth = dp(CAPSULE_MIN_WIDTH)
        }
        tabColumns += column
        val icon = AppCompatImageView(context).apply {
            scaleType = ImageView.ScaleType.FIT_CENTER
            setImageResource(TAB_ICONS[index])
        }
        icons += icon
        column.addView(icon, LayoutParams(dp(ICON_DP), dp(ICON_DP)))

        val labelView = AppCompatTextView(context).apply {
            text = label
            setTextSize(TypedValue.COMPLEX_UNIT_SP, 10f)
            includeFontPadding = false
            setTypeface(typeface, Typeface.BOLD)
            gravity = Gravity.CENTER
            maxLines = 1
        }
        labels += labelView
        column.addView(
            labelView,
            LayoutParams(LayoutParams.WRAP_CONTENT, LayoutParams.WRAP_CONTENT).apply {
                topMargin = dp(1)
            },
        )
        addView(
            column,
            FrameLayout.LayoutParams(
                LayoutParams.WRAP_CONTENT,
                LayoutParams.WRAP_CONTENT,
                Gravity.CENTER,
            ),
        )

        val badge = AppCompatTextView(context).apply {
            gravity = Gravity.CENTER
            setTextSize(TypedValue.COMPLEX_UNIT_DIP, 8f)
            setTextColor(0xFFFFFFFF.toInt())
            setBackgroundResource(R.drawable.bg_tab_badge)
            minWidth = dp(14)
            includeFontPadding = false
            setPadding(dp(3), 0, dp(3), 0)
            visibility = View.GONE
        }
        badges += badge
        addView(
            badge,
            FrameLayout.LayoutParams(LayoutParams.WRAP_CONTENT, dp(14)).apply {
                gravity = Gravity.TOP or Gravity.CENTER_HORIZONTAL
                topMargin = dp(2)
                marginStart = dp(18)
            },
        )
        setOnClickListener { select(index) }
        setOnLongClickListener { view ->
            onTabLongClick?.invoke(index, view) == true
        }
        UgbMotion.bindPressScale(this, scale = 0.94f)
    }

    private fun renderSelection() {
        (0 until childCount).forEach { index ->
            val selected = index == selectedIndex
            getChildAt(index).isSelected = selected
            icons[index].isSelected = selected
            labels[index].isSelected = selected
            val column = tabColumns.getOrNull(index)
            if (selected) {
                column?.setPadding(
                    dp(CAPSULE_H_PAD),
                    dp(CAPSULE_V_PAD),
                    dp(CAPSULE_H_PAD),
                    dp(CAPSULE_V_PAD),
                )
                column?.minimumWidth = dp(CAPSULE_MIN_WIDTH)
                column?.setBackgroundResource(R.drawable.bg_main_tab_selected_pill)
                column?.post { widenSelectedCapsule(column) }
            } else {
                column?.background = null
                column?.setPadding(
                    dp(CAPSULE_H_PAD),
                    dp(CAPSULE_V_PAD),
                    dp(CAPSULE_H_PAD),
                    dp(CAPSULE_V_PAD),
                )
                column?.minimumWidth = dp(CAPSULE_MIN_WIDTH)
            }
            labels[index].setTextColor(
                ContextCompat.getColor(
                    context,
                    if (selected) R.color.ugb_tab_selected else R.color.color_181818_40,
                ),
            )
            if (selected) {
                UgbMotion.animateTabSelection(icons[index], labels[index], selected = true)
            }
        }
    }

    /** Telegram 横向胶囊：宽明显大于高；若仍偏方则加左右 padding。 */
    private fun widenSelectedCapsule(column: LinearLayout) {
        if (column.width <= 0 || column.height <= 0) {
            column.post { widenSelectedCapsule(column) }
            return
        }
        var hPad = column.paddingLeft
        var w = column.width
        var h = column.height
        val minExtra = dp(12)
        var guard = 0
        while (w < h + minExtra && hPad < dp(22) && guard < 8) {
            hPad += dp(2)
            column.setPadding(hPad, column.paddingTop, hPad, column.paddingBottom)
            column.minimumWidth = column.minimumWidth.coerceAtLeast(h + minExtra)
            column.measure(
                MeasureSpec.makeMeasureSpec(0, MeasureSpec.UNSPECIFIED),
                MeasureSpec.makeMeasureSpec(0, MeasureSpec.UNSPECIFIED),
            )
            w = column.measuredWidth
            h = column.measuredHeight
            guard++
        }
        column.requestLayout()
    }

    private fun dp(value: Int): Int = (value * resources.displayMetrics.density + 0.5f).toInt()

    private companion object {
        const val ICON_DP = 24
        const val CAPSULE_H_PAD = 16
        const val CAPSULE_V_PAD = 4
        const val CAPSULE_MIN_WIDTH = 56
        val TAB_LABELS = listOf("交友", "广场", "首页", "消息", "我的")
        val TAB_ICONS = intArrayOf(
            R.drawable.selector_tab_home,
            R.drawable.selector_tab_trend,
            R.drawable.selector_tab_voice,
            R.drawable.selector_tab_message,
            R.drawable.selector_tab_mine,
        )
    }
}
