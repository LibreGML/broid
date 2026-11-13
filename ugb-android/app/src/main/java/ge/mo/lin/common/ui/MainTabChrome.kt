package ge.mo.lin.common.ui

import android.view.View
import android.view.ViewGroup
import androidx.core.view.WindowInsetsCompat
import kotlin.math.roundToInt

/** 主壳悬浮底栏尺寸：列表需垫同等底部 inset，并 clipToPadding=false 才能透出滚动内容。 */
object MainTabChrome {
    /**
     * 紧凑胶囊高度：3+3 栏边距 + 5+5 选中胶囊内边距 + 24 图标 + 1 间距 + ~12 文案 ≈ 53。
     * [tabBarPx] 随 fontScale 微调，避免大字体裁字。
     */
    const val TAB_BAR_DP = 56
    /** 左右悬浮边距 */
    const val HORIZONTAL_MARGIN_DP = 18
    /** 胶囊底边距手势导航的额外空隙（不含 nav inset） */
    const val BOTTOM_GAP_DP = 10

    fun tabBarPx(view: View): Int {
        val d = view.resources.displayMetrics.density
        val fontScale = view.resources.configuration.fontScale.coerceIn(1f, 1.35f)
        val fitted = ((3 + 3 + 5 + 5 + 24 + 1 + 12f * fontScale) * d).roundToInt()
        return maxOf((TAB_BAR_DP * d).roundToInt(), fitted)
    }

    fun horizontalMarginPx(view: View): Int =
        (HORIZONTAL_MARGIN_DP * view.resources.displayMetrics.density).roundToInt()

    fun bottomGapPx(view: View): Int =
        (BOTTOM_GAP_DP * view.resources.displayMetrics.density).roundToInt()

    fun bottomOverlayPx(view: View, insets: WindowInsetsCompat): Int {
        val nav = insets.getInsets(WindowInsetsCompat.Type.navigationBars()).bottom
        return tabBarPx(view) + bottomGapPx(view) + nav
    }

    fun applyBottomOverlayPadding(scrollable: View, insets: WindowInsetsCompat) {
        val bottom = bottomOverlayPx(scrollable, insets)
        if (scrollable.paddingBottom != bottom) {
            scrollable.setPadding(
                scrollable.paddingLeft,
                scrollable.paddingTop,
                scrollable.paddingRight,
                bottom,
            )
        }
        (scrollable as? ViewGroup)?.clipToPadding = false
    }
}
