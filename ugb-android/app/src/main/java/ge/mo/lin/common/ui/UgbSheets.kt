package ge.mo.lin.common.ui

import android.content.Context
import android.graphics.Color
import android.os.Build
import android.view.View
import android.view.ViewGroup
import androidx.core.view.ViewCompat
import androidx.core.view.WindowCompat
import androidx.core.view.WindowInsetsCompat
import com.google.android.material.bottomsheet.BottomSheetDialog
import ge.mo.lin.R
import com.google.android.material.R as MaterialR

/** 统一底部弹层：上滑进场 + 圆角 + 手势导航栏穿透（不占位）。 */
object UgbSheets {
    fun dialog(context: Context): BottomSheetDialog =
        BottomSheetDialog(context, R.style.Theme_Ugb_BottomSheet)

    /**
     * setContentView 之后、show 之前调用。
     * 导航栏透明、sheet 贴底穿过手势区；内容安全区用 [padContentForNavigationBar]。
     */
    fun edgeToEdge(sheet: BottomSheetDialog) {
        sheet.behavior.isFitToContents = true
        sheet.behavior.skipCollapsed = true
        sheet.behavior.isGestureInsetBottomIgnored = true

        sheet.window?.let { win ->
            WindowCompat.setDecorFitsSystemWindows(win, false)
            @Suppress("DEPRECATION")
            win.navigationBarColor = Color.TRANSPARENT
            @Suppress("DEPRECATION")
            win.statusBarColor = Color.TRANSPARENT
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
                win.isNavigationBarContrastEnforced = false
            }
            WindowCompat.getInsetsController(win, win.decorView).isAppearanceLightNavigationBars = true
        }

        val bottom = sheet.findViewById<View>(MaterialR.id.design_bottom_sheet)
        if (bottom != null) {
            bottom.setBackgroundResource(android.R.color.transparent)
            (bottom.parent as? View)?.setBackgroundColor(Color.TRANSPARENT)
            stripSystemGesturePadding(bottom)
        }
    }

    /** show 之后再清一次 Material 可能事后写回的底部 padding。 */
    fun clearGestureReserve(sheet: BottomSheetDialog) {
        val bottom = sheet.findViewById<View>(MaterialR.id.design_bottom_sheet) ?: return
        sheet.behavior.isGestureInsetBottomIgnored = true
        stripSystemGesturePadding(bottom)
        bottom.post { stripSystemGesturePadding(bottom) }
    }

    /** 内容根布局追加导航栏高度 padding，背景仍可画满到底。 */
    fun padContentForNavigationBar(content: View) {
        val initialLeft = content.paddingLeft
        val initialTop = content.paddingTop
        val initialRight = content.paddingRight
        val initialBottom = content.paddingBottom
        ViewCompat.setOnApplyWindowInsetsListener(content) { v, insets ->
            val nav = insets.getInsets(WindowInsetsCompat.Type.navigationBars()).bottom
            v.setPadding(initialLeft, initialTop, initialRight, initialBottom + nav)
            insets
        }
        ViewCompat.requestApplyInsets(content)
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
