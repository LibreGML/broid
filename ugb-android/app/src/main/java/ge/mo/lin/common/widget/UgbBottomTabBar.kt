package ge.mo.lin.common.widget

import android.animation.ValueAnimator
import android.content.Context
import android.graphics.Typeface
import android.util.AttributeSet
import android.util.TypedValue
import android.view.Gravity
import android.view.HapticFeedbackConstants
import android.view.MotionEvent
import android.view.View
import android.view.ViewConfiguration
import android.view.animation.PathInterpolator
import android.widget.FrameLayout
import android.widget.ImageView
import android.widget.LinearLayout
import android.widget.TextView
import androidx.appcompat.widget.AppCompatImageView
import androidx.appcompat.widget.AppCompatTextView
import androidx.core.content.ContextCompat
import ge.mo.lin.R
import ge.mo.lin.common.ui.UgbMotion
import kotlin.math.abs

/**
 * 悬浮胶囊底栏：选中为 Telegram 式横向高亮胶囊。
 * 按住横向滑动时胶囊跟手跳到所在图标（仅预览选中态），松手再切换页面。
 * Tab order (L->R): 交友 / 广场 / 首页 / 消息 / 我的.
 */
class UgbBottomTabBar @JvmOverloads constructor(
    context: Context,
    attrs: AttributeSet? = null,
) : FrameLayout(context, attrs) {
    private var selectedIndex = 2
    private var previewIndex = 2
    private var onTabSelected: ((Int, String) -> Unit)? = null
    private var onTabInteraction: ((Int, Boolean) -> Unit)? = null
    private val badges = mutableListOf<TextView>()
    private val icons = mutableListOf<ImageView>()
    private val labels = mutableListOf<TextView>()
    private val tabAnchors = mutableListOf<View>()
    private val tabColumns = mutableListOf<LinearLayout>()

    private val pill = View(context).apply {
        setBackgroundResource(R.drawable.bg_main_tab_selected_pill)
        importantForAccessibility = IMPORTANT_FOR_ACCESSIBILITY_NO
    }
    private val row = LinearLayout(context).apply {
        orientation = LinearLayout.HORIZONTAL
        gravity = Gravity.CENTER
        clipChildren = false
        clipToPadding = false
        isBaselineAligned = false
        setPadding(dp(4), dp(3), dp(4), dp(3))
    }

    private val touchSlop = ViewConfiguration.get(context).scaledTouchSlop
    private var downX = 0f
    private var downY = 0f
    private var downIndex = -1
    private var scrubbing = false
    private var trackingPointerId = MotionEvent.INVALID_POINTER_ID
    private var pillAnimator: ValueAnimator? = null
    private var pillLeft = 0f
    private var pillTop = 0f
    private var pillWidth = 0f
    private var pillHeight = 0f
    private var pillLaidOut = false

    init {
        clipChildren = false
        clipToPadding = false
        isClickable = true
        isFocusable = true
        setBackgroundColor(0x00000000)
        addView(
            pill,
            LayoutParams(0, 0).apply { gravity = Gravity.TOP or Gravity.START },
        )
        addView(row, LayoutParams(LayoutParams.MATCH_PARENT, LayoutParams.MATCH_PARENT))
        TAB_LABELS.forEachIndexed { index, label ->
            row.addView(tab(label, index), LinearLayout.LayoutParams(0, LayoutParams.MATCH_PARENT, 1f))
        }
        post { applyVisualSelection(selectedIndex, animatePill = false, bounce = false) }
    }

    fun setOnTabSelectedListener(listener: (index: Int, label: String) -> Unit) {
        onTabSelected = listener
    }

    fun setOnTabInteractionListener(listener: (index: Int, reselected: Boolean) -> Unit) {
        onTabInteraction = listener
    }

    fun tabAnchor(index: Int): View? = tabAnchors.getOrNull(index)

    fun select(index: Int, notify: Boolean = true) {
        require(index in TAB_LABELS.indices)
        val reselected = selectedIndex == index
        selectedIndex = index
        previewIndex = index
        applyVisualSelection(index, animatePill = true, bounce = notify && !reselected)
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

    override fun onInterceptTouchEvent(ev: MotionEvent): Boolean {
        when (ev.actionMasked) {
            MotionEvent.ACTION_DOWN -> {
                trackingPointerId = ev.getPointerId(0)
                downX = ev.x
                downY = ev.y
                downIndex = indexAtX(ev.x)
                scrubbing = false
            }
            MotionEvent.ACTION_MOVE -> {
                val idx = ev.findPointerIndex(trackingPointerId)
                if (idx < 0) return scrubbing
                val x = ev.getX(idx)
                val y = ev.getY(idx)
                if (!scrubbing &&
                    (abs(x - downX) > touchSlop || abs(y - downY) > touchSlop)
                ) {
                    // 横向为主才进入 Telegram 式 scrub；竖直滑动交给系统
                    if (abs(x - downX) >= abs(y - downY)) {
                        scrubbing = true
                        parent?.requestDisallowInterceptTouchEvent(true)
                        previewAt(indexAtX(x), haptic = false)
                        return true
                    }
                }
            }
            MotionEvent.ACTION_UP, MotionEvent.ACTION_CANCEL -> {
                trackingPointerId = MotionEvent.INVALID_POINTER_ID
                scrubbing = false
            }
        }
        return scrubbing
    }

    override fun onTouchEvent(event: MotionEvent): Boolean {
        when (event.actionMasked) {
            MotionEvent.ACTION_DOWN -> {
                trackingPointerId = event.getPointerId(0)
                downX = event.x
                downY = event.y
                downIndex = indexAtX(event.x)
                scrubbing = false
                return true
            }
            MotionEvent.ACTION_MOVE -> {
                val idx = event.findPointerIndex(trackingPointerId)
                if (idx < 0) return false
                val x = event.getX(idx)
                if (!scrubbing) {
                    if (abs(x - downX) > touchSlop) {
                        scrubbing = true
                        parent?.requestDisallowInterceptTouchEvent(true)
                    } else {
                        return true
                    }
                }
                previewAt(indexAtX(x), haptic = true)
                return true
            }
            MotionEvent.ACTION_UP -> {
                val idx = event.findPointerIndex(trackingPointerId)
                val x = if (idx >= 0) event.getX(idx) else event.x
                val target = if (scrubbing) indexAtX(x) else downIndex.coerceIn(TAB_LABELS.indices)
                val wasScrubbing = scrubbing
                scrubbing = false
                trackingPointerId = MotionEvent.INVALID_POINTER_ID
                parent?.requestDisallowInterceptTouchEvent(false)
                if (target in TAB_LABELS.indices) {
                    // 松手提交：切换页面；点按未滑动也走同一路径
                    select(target, notify = true)
                }
                return wasScrubbing || target in TAB_LABELS.indices
            }
            MotionEvent.ACTION_CANCEL -> {
                scrubbing = false
                trackingPointerId = MotionEvent.INVALID_POINTER_ID
                parent?.requestDisallowInterceptTouchEvent(false)
                applyVisualSelection(selectedIndex, animatePill = true, bounce = false)
                return true
            }
        }
        return super.onTouchEvent(event)
    }

    private fun previewAt(index: Int, haptic: Boolean) {
        if (index !in TAB_LABELS.indices || index == previewIndex) return
        previewIndex = index
        if (haptic) {
            performHapticFeedback(HapticFeedbackConstants.CLOCK_TICK)
        }
        applyVisualSelection(index, animatePill = true, bounce = true)
    }

    private fun tab(label: String, index: Int): FrameLayout = FrameLayout(context).apply {
        clipChildren = false
        clipToPadding = false
        isClickable = true
        isFocusable = true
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
        column.addView(icon, LinearLayout.LayoutParams(dp(ICON_DP), dp(ICON_DP)))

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
            LinearLayout.LayoutParams(LayoutParams.WRAP_CONTENT, LayoutParams.WRAP_CONTENT).apply {
                topMargin = dp(1)
            },
        )
        addView(
            column,
            LayoutParams(LayoutParams.WRAP_CONTENT, LayoutParams.WRAP_CONTENT, Gravity.CENTER),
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
            LayoutParams(LayoutParams.WRAP_CONTENT, dp(14)).apply {
                gravity = Gravity.TOP or Gravity.CENTER_HORIZONTAL
                topMargin = dp(2)
                marginStart = dp(18)
            },
        )
        // 点按仍可用；横向 scrub 由父级 intercept 接管（开发者面板改由首页连按触发，不再长按）
        setOnClickListener { select(index) }
        UgbMotion.bindPressScale(this, scale = 0.94f)
    }

    private fun applyVisualSelection(index: Int, animatePill: Boolean, bounce: Boolean) {
        TAB_LABELS.indices.forEach { i ->
            val selected = i == index
            tabAnchors.getOrNull(i)?.isSelected = selected
            icons.getOrNull(i)?.isSelected = selected
            labels.getOrNull(i)?.isSelected = selected
            tabColumns.getOrNull(i)?.background = null
            labels.getOrNull(i)?.setTextColor(
                ContextCompat.getColor(
                    context,
                    if (selected) R.color.ugb_tab_selected else R.color.color_181818_40,
                ),
            )
            if (selected && bounce) {
                icons.getOrNull(i)?.let { icon ->
                    labels.getOrNull(i)?.let { label ->
                        UgbMotion.animateTabSelection(icon, label, selected = true)
                    }
                }
            }
        }
        movePillTo(index, animate = animatePill)
    }

    private fun movePillTo(index: Int, animate: Boolean) {
        val column = tabColumns.getOrNull(index) ?: return
        val anchor = tabAnchors.getOrNull(index) ?: return
        if (column.width <= 0 || column.height <= 0 || anchor.width <= 0) {
            column.post { movePillTo(index, animate) }
            return
        }
        // 胶囊相对整栏定位；宽度取「包住内容」与「宽>高 stadium」较大者，不改动各 Tab 布局
        val contentLeft = (row.left + anchor.left + column.left).toFloat()
        val contentTop = (row.top + anchor.top + column.top).toFloat()
        val contentW = column.width.toFloat()
        val contentH = column.height.toFloat()
        val minStadiumW = contentH + dp(12)
        val targetW = maxOf(contentW, minStadiumW)
        val targetH = contentH
        val targetLeft = contentLeft + (contentW - targetW) / 2f
        val targetTop = contentTop

        if (!animate || !pillLaidOut) {
            pillAnimator?.cancel()
            applyPillFrame(targetLeft, targetTop, targetW, targetH)
            pillLaidOut = true
            return
        }
        val startL = pillLeft
        val startT = pillTop
        val startW = pillWidth
        val startH = pillHeight
        pillAnimator?.cancel()
        pillAnimator = ValueAnimator.ofFloat(0f, 1f).apply {
            duration = PILL_ANIM_MS
            interpolator = PILL_INTERPOLATOR
            addUpdateListener { anim ->
                val f = anim.animatedValue as Float
                applyPillFrame(
                    startL + (targetLeft - startL) * f,
                    startT + (targetTop - startT) * f,
                    startW + (targetW - startW) * f,
                    startH + (targetH - startH) * f,
                )
            }
            start()
        }
    }

    private fun applyPillFrame(left: Float, top: Float, width: Float, height: Float) {
        pillLeft = left
        pillTop = top
        pillWidth = width
        pillHeight = height
        val lp = pill.layoutParams as LayoutParams
        val w = width.toInt().coerceAtLeast(1)
        val h = height.toInt().coerceAtLeast(1)
        val l = left.toInt()
        val t = top.toInt()
        if (lp.width != w || lp.height != h || lp.leftMargin != l || lp.topMargin != t) {
            lp.width = w
            lp.height = h
            lp.leftMargin = l
            lp.topMargin = t
            pill.layoutParams = lp
        }
        pill.visibility = View.VISIBLE
    }

    private fun indexAtX(x: Float): Int {
        if (tabAnchors.isEmpty()) return selectedIndex
        tabAnchors.forEachIndexed { i, anchor ->
            val left = row.left + anchor.left
            val right = left + anchor.width
            if (x >= left && x < right) return i
        }
        val first = row.left + tabAnchors.first().left
        val last = row.left + tabAnchors.last().left + tabAnchors.last().width
        return when {
            x < first -> 0
            x >= last -> tabAnchors.lastIndex
            else -> {
                // 落在间隙：取最近中心
                tabAnchors.indices.minByOrNull { i ->
                    val a = tabAnchors[i]
                    val cx = row.left + a.left + a.width / 2f
                    abs(x - cx)
                } ?: selectedIndex
            }
        }
    }

    override fun onDetachedFromWindow() {
        pillAnimator?.cancel()
        pillAnimator = null
        super.onDetachedFromWindow()
    }

    private fun dp(value: Int): Int = (value * resources.displayMetrics.density + 0.5f).toInt()

    private companion object {
        const val ICON_DP = 24
        const val CAPSULE_H_PAD = 16
        const val CAPSULE_V_PAD = 4
        const val CAPSULE_MIN_WIDTH = 56
        const val PILL_ANIM_MS = 180L
        val PILL_INTERPOLATOR = PathInterpolator(0.2f, 0f, 0f, 1f)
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
