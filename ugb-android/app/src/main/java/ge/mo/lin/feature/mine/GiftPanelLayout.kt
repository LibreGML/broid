package ge.mo.lin.feature.mine

import android.app.Activity
import android.content.Context
import android.graphics.Color
import android.graphics.Rect
import android.view.MotionEvent
import android.view.View
import android.view.ViewGroup
import android.webkit.WebView
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.recyclerview.widget.GridLayoutManager
import androidx.recyclerview.widget.RecyclerView
import com.google.android.material.bottomsheet.BottomSheetBehavior
import com.google.android.material.bottomsheet.BottomSheetDialog
import ge.mo.lin.R
import ge.mo.lin.common.ui.UgbSheets
import com.google.android.material.R as MaterialR

/**
 * 礼物 / 一起玩 BottomSheet：
 * - 与资料编辑「特征标签」同机制：面板本体白底圆角延伸到屏底，导航栏同色（`UgbSheets`）
 * - show 前按内容定高；清手势 inset；内容用 padding 抬高
 * - 亚克力仅为叠层，不在透明面板下另垫一层
 * - 经验卡：`docs/ops/bottomsheet-predictive-back.md`
 */
object GiftPanelLayout {
    private const val COLS = 4
    /** 12 礼物固定 3 行 x 4 列；行高含选中描边余量。 */
    private const val FIXED_ROWS = 3
    private const val ROW_DP = 108f
    private const val MAX_DP = 340f

    private const val GAME_COLS = 3
    private const val GAME_ROW_DP = 128f
    private const val GAME_GAP_H_DP = 16f
    private const val GAME_GAP_V_DP = 18f
    private const val GAME_MAX_DP = 300f

    fun sizeGrid(host: View, giftCount: Int) {
        val density = host.resources.displayMetrics.density
        val rowH = (ROW_DP * density).toInt()
        val maxH = (MAX_DP * density).toInt()
        val strokePad = (4 * density).toInt()
        val rows = when {
            giftCount <= 0 -> 1
            giftCount >= COLS * FIXED_ROWS -> FIXED_ROWS
            else -> (giftCount + COLS - 1) / COLS
        }.coerceAtMost(FIXED_ROWS)
        val h = (rows * rowH + strokePad).coerceAtMost(maxH + strokePad).coerceAtLeast(rowH)
        val lp = host.layoutParams ?: return
        if (lp.height != h) {
            lp.height = h
            host.layoutParams = lp
        }
        host.findViewById<RecyclerView>(R.id.giftGrid)?.let { rv ->
            lockRecycler(rv)
            applyGiftGridBottomPad(rv, giftCount.coerceAtLeast(1), strokePad)
        }
    }

    private fun applyGiftGridBottomPad(rv: RecyclerView, giftCount: Int, padPx: Int) {
        while (rv.itemDecorationCount > 0) {
            rv.removeItemDecorationAt(0)
        }
        if (giftCount <= 0 || padPx <= 0) return
        val lastRowStart = ((giftCount - 1) / COLS) * COLS
        rv.addItemDecoration(
            object : RecyclerView.ItemDecoration() {
                override fun getItemOffsets(
                    outRect: Rect,
                    view: View,
                    parent: RecyclerView,
                    state: RecyclerView.State,
                ) {
                    val pos = parent.getChildAdapterPosition(view)
                    if (pos >= lastRowStart) {
                        outRect.bottom = padPx
                    }
                }
            },
        )
    }

    fun sizeGameGrid(host: View, gameCount: Int) {
        val density = host.resources.displayMetrics.density
        val rowH = (GAME_ROW_DP * density).toInt()
        val gapV = (GAME_GAP_V_DP * density).toInt()
        val maxH = (GAME_MAX_DP * density).toInt()
        val rows = when {
            gameCount <= 0 -> 1
            else -> (gameCount + GAME_COLS - 1) / GAME_COLS
        }
        val h = (rows * rowH + (rows - 1).coerceAtLeast(0) * gapV)
            .coerceAtMost(maxH)
            .coerceAtLeast(rowH)
        val lp = host.layoutParams ?: return
        if (lp.height != h) {
            lp.height = h
            host.layoutParams = lp
        }
        host.findViewById<RecyclerView>(R.id.gameGrid)?.let { lockRecycler(it) }
    }

    fun fixedGrid(context: Context, spanCount: Int): GridLayoutManager {
        return object : GridLayoutManager(context, spanCount) {
            override fun canScrollVertically(): Boolean = false
            override fun canScrollHorizontally(): Boolean = false
        }
    }

    fun lockRecycler(rv: RecyclerView) {
        rv.isNestedScrollingEnabled = false
        rv.overScrollMode = View.OVER_SCROLL_NEVER
        rv.isVerticalScrollBarEnabled = false
        rv.isHorizontalScrollBarEnabled = false
    }

    fun applyGameGridGaps(rv: RecyclerView) {
        while (rv.itemDecorationCount > 0) {
            rv.removeItemDecorationAt(0)
        }
        val d = rv.resources.displayMetrics.density
        rv.addItemDecoration(
            GridGapDecoration(
                spanCount = GAME_COLS,
                gapH = (GAME_GAP_H_DP * d).toInt(),
                gapV = (GAME_GAP_V_DP * d).toInt(),
            ),
        )
    }

    fun lockWebView(web: WebView) {
        web.isVerticalScrollBarEnabled = false
        web.isHorizontalScrollBarEnabled = false
        web.overScrollMode = View.OVER_SCROLL_NEVER
        ViewCompat.setNestedScrollingEnabled(web, false)
        web.setOnTouchListener { _, event ->
            event.actionMasked == MotionEvent.ACTION_MOVE
        }
    }

    private class GridGapDecoration(
        private val spanCount: Int,
        private val gapH: Int,
        private val gapV: Int,
    ) : RecyclerView.ItemDecoration() {
        override fun getItemOffsets(
            outRect: Rect,
            view: View,
            parent: RecyclerView,
            state: RecyclerView.State,
        ) {
            val pos = parent.getChildAdapterPosition(view)
            if (pos == RecyclerView.NO_POSITION) return
            val col = pos % spanCount
            outRect.left = gapH * col / spanCount
            outRect.right = gapH * (spanCount - 1 - col) / spanCount
            if (pos >= spanCount) {
                outRect.top = gapV
            }
        }
    }

    fun navInset(activity: Activity): Int {
        val density = activity.resources.displayMetrics.density
        val floor = (16 * density).toInt()
        val decor = activity.window?.decorView
        val fromCompat = decor?.let {
            ViewCompat.getRootWindowInsets(it)
                ?.getInsets(WindowInsetsCompat.Type.navigationBars())?.bottom
        } ?: 0
        val fromGesture = decor?.let {
            ViewCompat.getRootWindowInsets(it)
                ?.getInsets(WindowInsetsCompat.Type.systemGestures())?.bottom
        } ?: 0
        @Suppress("DEPRECATION")
        val fromRoot = decor?.rootWindowInsets?.systemWindowInsetBottom ?: 0
        val resId = activity.resources.getIdentifier("navigation_bar_height", "dimen", "android")
        val fromRes = if (resId > 0) activity.resources.getDimensionPixelSize(resId) else 0
        return maxOf(fromCompat, fromGesture, fromRoot, fromRes, floor)
    }

    fun applyContentNavPadding(contentColumn: View, navPx: Int, extraBottomDp: Float = 8f) {
        val extra = (extraBottomDp * contentColumn.resources.displayMetrics.density).toInt()
        contentColumn.setPadding(
            contentColumn.paddingLeft,
            contentColumn.paddingTop,
            contentColumn.paddingRight,
            navPx + extra,
        )
    }

    fun applyNavSpacer(spacer: View, navPx: Int) {
        val lp = spacer.layoutParams ?: return
        if (lp.height != navPx) {
            lp.height = navPx
            spacer.layoutParams = lp
        }
    }

    /** 礼物面板实色（与 `bg_gift_panel_sheet` / frost 一致）。 */
    const val GIFT_SHEET_FILL = 0xFFF7F5FA.toInt()

    /** 一起玩面板实色（与 `bg_chat_game_panel_sheet` / frost 一致，浅紫）。 */
    const val GAME_SHEET_FILL = 0xFFE8D8FF.toInt()

    /**
     * 与特征标签同机制：只有**一块**面板 View 画到底。
     * - [panel] 与 [design_bottom_sheet] 共用同一 [sheetBgRes]（同一 drawable，不是底下再垫一层）
     * - 导航栏同色，仅作预测返回合成兜底；禁止 Material 异形底/描边制造分界线
     */
    fun attach(
        sheet: BottomSheetDialog,
        panel: View,
        activity: Activity,
        sheetBgRes: Int = R.drawable.bg_gift_panel_sheet,
        sheetFill: Int = GIFT_SHEET_FILL,
    ) {
        sheet.setContentView(panel)
        // 唯一面板底色画在内容根上（含 nav padding 区域）
        panel.setBackgroundResource(sheetBgRes)

        val bottom = sheet.findViewById<View>(MaterialR.id.design_bottom_sheet) ?: return
        // 去掉 Material 第二层形状/阴影，避免「面板压在另一层上」
        bottom.outlineProvider = null
        bottom.elevation = 0f
        bottom.stateListAnimator = null
        (bottom.parent as? View)?.apply {
            setBackgroundColor(Color.TRANSPARENT)
            elevation = 0f
        }

        val width = activity.resources.displayMetrics.widthPixels
        panel.measure(
            View.MeasureSpec.makeMeasureSpec(width, View.MeasureSpec.EXACTLY),
            View.MeasureSpec.makeMeasureSpec(0, View.MeasureSpec.UNSPECIFIED),
        )
        val contentH = panel.measuredHeight.coerceAtLeast(1)

        panel.layoutParams = (panel.layoutParams ?: ViewGroup.LayoutParams(
            ViewGroup.LayoutParams.MATCH_PARENT,
            ViewGroup.LayoutParams.MATCH_PARENT,
        )).also {
            it.width = ViewGroup.LayoutParams.MATCH_PARENT
            it.height = ViewGroup.LayoutParams.MATCH_PARENT
        }

        // design_bottom_sheet 只是同一面板的窗口宿主：同 drawable、同高度，贴窗底
        unifyPanelSurface(bottom, contentH, sheetBgRes)

        val behavior = sheet.behavior
        behavior.isFitToContents = true
        behavior.skipCollapsed = true
        behavior.isDraggable = false
        behavior.isGestureInsetBottomIgnored = true
        behavior.peekHeight = contentH
        behavior.expandedOffset = 0

        UgbSheets.edgeToEdge(sheet, sheetFill)
        stripSystemGesturePadding(bottom)
        // edgeToEdge 可能把 bottom 刷成纯色；立刻改回与 panel 同一 drawable
        unifyPanelSurface(bottom, contentH, sheetBgRes)

        behavior.state = BottomSheetBehavior.STATE_EXPANDED

        sheet.setOnShowListener {
            UgbSheets.clearGestureReserve(sheet, sheetFill)
            unifyPanelSurface(bottom, contentH, sheetBgRes)
            stripSystemGesturePadding(bottom)
            bottom.translationY = 0f
            behavior.isFitToContents = true
            behavior.skipCollapsed = true
            behavior.isDraggable = false
            behavior.isGestureInsetBottomIgnored = true
            behavior.peekHeight = contentH
            behavior.expandedOffset = 0
            behavior.state = BottomSheetBehavior.STATE_EXPANDED
            bottom.post {
                UgbSheets.clearGestureReserve(sheet, sheetFill)
                unifyPanelSurface(bottom, contentH, sheetBgRes)
                stripSystemGesturePadding(bottom)
                bottom.translationY = 0f
            }
        }
    }

    /**
     * 窗口宿主与内容根必须是同一块面板皮：同 drawable、无 elevation、高度锁死。
     * 不是「底下再铺一层别的容器」。
     */
    private fun unifyPanelSurface(bottom: View, contentH: Int, sheetBgRes: Int) {
        bottom.setBackgroundResource(sheetBgRes)
        bottom.backgroundTintList = null
        bottom.elevation = 0f
        bottom.stateListAnimator = null
        if (bottom.layoutParams.height != contentH) {
            bottom.layoutParams = bottom.layoutParams.also { it.height = contentH }
        }
    }

    private fun stripSystemGesturePadding(bottom: View) {
        bottom.setPadding(0, 0, 0, 0)
        (bottom.layoutParams as? ViewGroup.MarginLayoutParams)?.let { mlp ->
            if (mlp.bottomMargin != 0) {
                mlp.bottomMargin = 0
                bottom.layoutParams = mlp
            }
        }
        (bottom.parent as? ViewGroup)?.let { parent ->
            parent.setPadding(parent.paddingLeft, parent.paddingTop, parent.paddingRight, 0)
        }
        ViewCompat.setOnApplyWindowInsetsListener(bottom) { v, insets ->
            v.setPadding(0, 0, 0, 0)
            insets
        }
        ViewCompat.requestApplyInsets(bottom)
    }
}
