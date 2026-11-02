package ge.mo.lin.common.base

import android.graphics.Color
import android.os.Bundle
import android.view.LayoutInflater
import androidx.activity.SystemBarStyle
import androidx.activity.enableEdgeToEdge
import androidx.annotation.StringRes
import androidx.appcompat.app.AppCompatActivity
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.updatePadding
import androidx.viewbinding.ViewBinding
import ge.mo.lin.common.ui.UgbMotion
import ge.mo.lin.common.ui.UgbTip

abstract class BaseActivity<VB : ViewBinding> : AppCompatActivity() {
    protected lateinit var binding: VB
        private set

    /**
     * 全局安全区适配：根布局按系统栏/刘海自动补上、下内边距。
     * 根背景仍满屏绘制（background 不受 padding 影响），内容整体落进安全区。
     * 全屏沉浸页（语聊房/登录等）覆写为 false，自行用 statusBarSpace 处理。
     */
    protected open val fitsSystemWindowInsets = true

    /** 深色内容页（语聊房）用浅色图标；默认浅色页用深色图标。 */
    protected open val edgeToEdgeLightBars = true

    /**
     * 内容区轻微上浮淡入。默认关（窗体横向转场已足够）；无窗体转场的页可开。
     */
    protected open val contentEnterMotion = false

    override fun dispatchTouchEvent(event: android.view.MotionEvent): Boolean {
        val sensitive = window.attributes.flags and android.view.WindowManager.LayoutParams.FLAG_SECURE != 0
        if (sensitive && ge.mo.lin.common.security.TouchObscuration.blocked(event.flags, partial = false)) return true
        return super.dispatchTouchEvent(event)
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        applyEdgeToEdge()
        super.onCreate(savedInstanceState)
        binding = inflateBinding(layoutInflater)
        setContentView(binding.root)
        applyWindowInsets()
        if (contentEnterMotion && savedInstanceState == null) {
            binding.root.post { UgbMotion.playContentEnter(binding.root) }
        }
    }

    protected open fun applyEdgeToEdge() {
        if (edgeToEdgeLightBars) {
            enableEdgeToEdge(
                statusBarStyle = SystemBarStyle.light(Color.TRANSPARENT, Color.TRANSPARENT),
                navigationBarStyle = SystemBarStyle.light(Color.TRANSPARENT, Color.TRANSPARENT),
            )
        } else {
            enableEdgeToEdge(
                statusBarStyle = SystemBarStyle.dark(Color.TRANSPARENT),
                navigationBarStyle = SystemBarStyle.dark(Color.TRANSPARENT),
            )
        }
        // 全面屏：手势导航条透明，禁止系统强制对比色底板
        androidx.core.view.WindowCompat.getInsetsController(window, window.decorView).apply {
            isAppearanceLightStatusBars = edgeToEdgeLightBars
            isAppearanceLightNavigationBars = edgeToEdgeLightBars
        }
        if (android.os.Build.VERSION.SDK_INT >= android.os.Build.VERSION_CODES.Q) {
            window.isNavigationBarContrastEnforced = false
            window.isStatusBarContrastEnforced = false
        }
        window.navigationBarColor = Color.TRANSPARENT
        window.statusBarColor = Color.TRANSPARENT
    }

    protected open fun applyWindowInsets() {
        if (!fitsSystemWindowInsets) return
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { view, insets ->
            val bars = insets.getInsets(
                WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout()
            )
            view.updatePadding(top = bars.top, bottom = bars.bottom)
            WindowInsetsCompat.CONSUMED
        }
    }

    protected open fun showMessage(@StringRes message: Int) {
        UgbTip.show(this, message)
    }

    protected open fun showMessage(message: CharSequence) {
        UgbTip.show(this, message)
    }

    protected abstract fun inflateBinding(inflater: LayoutInflater): VB
}
