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

/**
 * 统一底部弹层。
 *
 * 预测返回按住时：系统常把「透明导航栏」合成成黑条。因此 Dialog 的
 * [android.view.Window.setNavigationBarColor] 必须与 Sheet 面板同色（默认白），
 * 不能依赖透明导航 + 内容透出。内容安全区仍用 [padContentForNavigationBar]。
 *
 * 经验卡（根因 / 禁踩坑 / 验收）：`docs/ops/bottomsheet-predictive-back.md`
 */
object UgbSheets {
    /** 浅色 Sheet 默认面板色（与 `bg_persona_picker_page` 等白底一致）。 */
    const val DEFAULT_SHEET_FILL = Color.WHITE

    fun dialog(context: Context): BottomSheetDialog =
        BottomSheetDialog(context, R.style.Theme_Ugb_BottomSheet)

    /**
     * setContentView 之后、show 之前调用。
     * @param sheetFill 面板/导航栏同色；预测返回时靠此色填导航区，禁止再用透明。
     */
    fun edgeToEdge(
        sheet: BottomSheetDialog,
        sheetFill: Int = DEFAULT_SHEET_FILL,
    ) {
        sheet.behavior.isFitToContents = true
        sheet.behavior.skipCollapsed = true
        sheet.behavior.isGestureInsetBottomIgnored = true

        applyNavBarFill(sheet, sheetFill)

        val bottom = sheet.findViewById<View>(MaterialR.id.design_bottom_sheet)
        if (bottom != null) {
            // 面板本体铺满同色；父级保持透明以免挡住遮罩
            bottom.setBackgroundColor(sheetFill)
            (bottom.parent as? View)?.setBackgroundColor(Color.TRANSPARENT)
            stripSystemGesturePadding(bottom)
        }
    }

    /**
     * show 之后调用：Material `enableEdgeToEdge` 会事后把导航栏刷回透明，必须再写回同色；
     * 并清掉可能写回的 gesture padding。
     */
    fun clearGestureReserve(
        sheet: BottomSheetDialog,
        sheetFill: Int = DEFAULT_SHEET_FILL,
    ) {
        applyNavBarFill(sheet, sheetFill)
        val bottom = sheet.findViewById<View>(MaterialR.id.design_bottom_sheet) ?: return
        sheet.behavior.isGestureInsetBottomIgnored = true
        stripSystemGesturePadding(bottom)
        bottom.post {
            applyNavBarFill(sheet, sheetFill)
            stripSystemGesturePadding(bottom)
        }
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

    /** Dialog 导航栏与面板同色；关对比度底板，避免预测返回露黑。 */
    fun applyNavBarFill(sheet: BottomSheetDialog, sheetFill: Int = DEFAULT_SHEET_FILL) {
        val win = sheet.window ?: return
        WindowCompat.setDecorFitsSystemWindows(win, false)
        @Suppress("DEPRECATION")
        win.navigationBarColor = sheetFill
        @Suppress("DEPRECATION")
        win.statusBarColor = Color.TRANSPARENT
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
            win.isNavigationBarContrastEnforced = false
            win.isStatusBarContrastEnforced = false
        }
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.P) {
            @Suppress("DEPRECATION")
            win.navigationBarDividerColor = Color.TRANSPARENT
        }
        val light = androidx.core.graphics.ColorUtils.calculateLuminance(sheetFill) > 0.5
        WindowCompat.getInsetsController(win, win.decorView).apply {
            isAppearanceLightNavigationBars = light
            isAppearanceLightStatusBars = true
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
