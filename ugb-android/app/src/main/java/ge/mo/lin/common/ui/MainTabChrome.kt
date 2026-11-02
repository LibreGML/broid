package ge.mo.lin.common.ui

import android.view.View
import android.view.ViewGroup
import androidx.core.view.WindowInsetsCompat
import kotlin.math.roundToInt

/** 主壳底栏亚克力层尺寸：列表需垫同等底部 inset，并 clipToPadding=false 才能透出滚动内容。 */
object MainTabChrome {
    const val TAB_BAR_DP = 55

    fun bottomOverlayPx(view: View, insets: WindowInsetsCompat): Int {
        val nav = insets.getInsets(WindowInsetsCompat.Type.navigationBars()).bottom
        return (TAB_BAR_DP * view.resources.displayMetrics.density).roundToInt() + nav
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
