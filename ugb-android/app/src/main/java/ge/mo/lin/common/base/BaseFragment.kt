package ge.mo.lin.common.base

import android.os.Bundle
import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.updatePadding
import androidx.fragment.app.Fragment
import androidx.viewbinding.ViewBinding
import ge.mo.lin.common.prefs.ChatThemeUi
import ge.mo.lin.common.ui.UgbMotion

abstract class BaseFragment<VB : ViewBinding> : Fragment() {
    private var _binding: VB? = null
    protected val binding: VB get() = checkNotNull(_binding) { "ViewBinding is only valid between onCreateView and onDestroyView" }

    /** Tab 页首次创建时内容轻入场；子类可关。 */
    protected open val contentEnterMotion = true

    override fun onCreateView(inflater: LayoutInflater, container: ViewGroup?, savedInstanceState: Bundle?): View {
        val view = inflateBinding(inflater, container).also { _binding = it }.root
        // 状态栏安全区：页面根背景满血延伸到状态栏后面（状态栏颜色贴合页面顶色），
        // 内容通过根内边距避开状态栏。
        ViewCompat.setOnApplyWindowInsetsListener(view) { v, insets ->
            val bars = insets.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout())
            v.updatePadding(top = bars.top)
            insets
        }
        return view
    }

    override fun onViewCreated(view: View, savedInstanceState: Bundle?) {
        super.onViewCreated(view, savedInstanceState)
        view.post { ChatThemeUi.applyEditorChromeToTree(view) }
        if (contentEnterMotion && savedInstanceState == null) {
            view.post { UgbMotion.playContentEnter(view) }
        }
    }

    override fun onResume() {
        super.onResume()
        view?.let { v -> v.post { ChatThemeUi.applyEditorChromeToTree(v) } }
    }

    override fun onDestroyView() {
        _binding = null
        super.onDestroyView()
    }

    protected abstract fun inflateBinding(inflater: LayoutInflater, container: ViewGroup?): VB
}
