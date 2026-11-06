package ge.mo.lin.feature.mine

import android.app.Activity
import android.content.Context
import android.graphics.Color
import android.graphics.Rect
import android.os.Build
import android.view.MotionEvent
import android.view.View
import android.view.ViewGroup
import android.webkit.WebView
import androidx.core.view.ViewCompat
import androidx.core.view.WindowCompat
import androidx.core.view.WindowInsetsCompat
import androidx.recyclerview.widget.GridLayoutManager
import androidx.recyclerview.widget.RecyclerView
import com.google.android.material.bottomsheet.BottomSheetBehavior
import com.google.android.material.bottomsheet.BottomSheetDialog
import ge.mo.lin.R

/**
 * 礼物 / 一起玩 BottomSheet：
 * - show 前按内容定高，禁止弹出后再改高度（避免中央跳变）
 * - 清掉 Material 手势 inset padding，亚克力铺满到手势条；内容用 padding/spacer 抬高
 * - 面板内内容禁止纵向滑动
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
        // 目录固定 12 礼：始终按 3x4 定高，避免少礼时面板塌缩
        val rows = when {
            giftCount <= 0 -> 1
            giftCount >= COLS * FIXED_ROWS -> FIXED_ROWS
            else -> (giftCount + COLS - 1) / COLS
        }.coerceAtMost(FIXED_ROWS)
        // 末行额外 strokePad，避免选中描边贴底被裁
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

    /** 最后一行 item 底边 inset，给选中描边留空，且不被下方赠送栏盖住。 */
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

    /** 一起玩首页 3 列网格，按行定高并计入间距。 */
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

    /** 不可纵向滑动的网格 LayoutManager。 */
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
            // 吞掉 MOVE，禁止 WebView 内滚动；点击仍走 DOWN/UP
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
        // 手势条指示器区域，冷启动 insets 未就绪时保底 16dp（勿过大以免「假悬空」）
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

    /**
     * setContentView 之后、show 之前调用：锁死高度，清手势避让，贴底展开。
     */
    fun attach(sheet: BottomSheetDialog, panel: View, activity: Activity) {
        sheet.setContentView(panel)
        val bottom = sheet.findViewById<View>(com.google.android.material.R.id.design_bottom_sheet)
            ?: return
        bottom.setBackgroundColor(Color.TRANSPARENT)
        bottom.outlineProvider = null
        (bottom.parent as? View)?.setBackgroundColor(Color.TRANSPARENT)

        val width = activity.resources.displayMetrics.widthPixels
        panel.measure(
            View.MeasureSpec.makeMeasureSpec(width, View.MeasureSpec.EXACTLY),
            View.MeasureSpec.makeMeasureSpec(0, View.MeasureSpec.UNSPECIFIED),
        )
        val contentH = panel.measuredHeight.coerceAtLeast(1)

        // 面板铺满 sheet，避免 sheet 比内容高时底下透出遮罩缝
        panel.layoutParams = (panel.layoutParams ?: ViewGroup.LayoutParams(
            ViewGroup.LayoutParams.MATCH_PARENT,
            ViewGroup.LayoutParams.MATCH_PARENT,
        )).also {
            it.width = ViewGroup.LayoutParams.MATCH_PARENT
            it.height = ViewGroup.LayoutParams.MATCH_PARENT
        }

        val lp = bottom.layoutParams
        lp.height = contentH
        bottom.layoutParams = lp

        val behavior = sheet.behavior
        behavior.isFitToContents = true
        behavior.skipCollapsed = true
        // 面板高度已锁死：禁止拖拽下滑（内容区也不可滑）
        behavior.isDraggable = false
        behavior.isGestureInsetBottomIgnored = true
        behavior.peekHeight = contentH
        stripSystemGesturePadding(bottom)

        sheet.window?.let { win ->
            WindowCompat.setDecorFitsSystemWindows(win, false)
            @Suppress("DEPRECATION")
            win.navigationBarColor = Color.TRANSPARENT
            @Suppress("DEPRECATION")
            win.statusBarColor = Color.TRANSPARENT
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
                win.isNavigationBarContrastEnforced = false
            }
        }

        // show 前就 Expanded，避免先 Collapsed/半屏再下落
        behavior.state = BottomSheetBehavior.STATE_EXPANDED

        sheet.setOnShowListener {
            stripSystemGesturePadding(bottom)
            if (bottom.layoutParams.height != contentH) {
                bottom.layoutParams = bottom.layoutParams.also { it.height = contentH }
            }
            behavior.isFitToContents = true
            behavior.skipCollapsed = true
            behavior.isDraggable = false
            behavior.isGestureInsetBottomIgnored = true
            behavior.peekHeight = contentH
            behavior.state = BottomSheetBehavior.STATE_EXPANDED
            bottom.post {
                stripSystemGesturePadding(bottom)
                if (bottom.paddingBottom != 0) {
                    bottom.setPadding(0, 0, 0, 0)
                }
            }
        }
    }

    /** Material 即使 isGestureInsetBottomIgnored 也可能已写下 padding，强制清零并拦截后续 insets。 */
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
