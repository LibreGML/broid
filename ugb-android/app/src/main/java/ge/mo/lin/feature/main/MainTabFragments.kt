package ge.mo.lin.feature.main

import android.os.Bundle
import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import androidx.annotation.StringRes
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseFragment
import ge.mo.lin.databinding.FragmentMainTabScaffoldBinding

interface ScrollToTop {
    fun scrollToTop()
}

abstract class MainTabScaffoldFragment : BaseFragment<FragmentMainTabScaffoldBinding>(), ScrollToTop {
    @get:StringRes protected abstract val titleRes: Int
    @get:StringRes protected abstract val subtitleRes: Int
    @get:StringRes protected abstract val sectionRes: Int
    @get:StringRes protected abstract val cardOneRes: Int
    @get:StringRes protected abstract val cardTwoRes: Int
    @get:StringRes protected abstract val cardThreeRes: Int

    override fun inflateBinding(inflater: LayoutInflater, container: ViewGroup?): FragmentMainTabScaffoldBinding =
        FragmentMainTabScaffoldBinding.inflate(inflater, container, false)

    override fun onViewCreated(view: View, savedInstanceState: Bundle?) {
        super.onViewCreated(view, savedInstanceState)
        binding.title.setText(resolveTitle())
        binding.subtitle.setText(subtitleRes)
        binding.sectionTitle.setText(sectionRes)
        binding.cardOne.setText(cardOneRes)
        binding.cardTwo.setText(cardTwoRes)
        binding.cardThree.setText(cardThreeRes)
    }

    protected open fun resolveTitle(): String = getString(titleRes)

    override fun scrollToTop() {
        binding.scrollView.smoothScrollTo(0, 0)
    }
}

// 交友/广场/消息/我的 四个 tab 已重做为独立 Fragment（feature/friend、feature/trend、feature/message、feature/main/NewMineFragment），
// 旧骨架 HomeFragment 已由 feature/friend/FriendFragment 取代。
