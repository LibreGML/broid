package ge.mo.lin.feature.mine

import android.os.Bundle
import android.view.LayoutInflater
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.updatePadding
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.databinding.ActivityCardCodeBinding
import ge.mo.lin.common.ui.UgbTip

/** 卡密充值：输入卡密兑换钻石。 */
class CardCodeActivity : BaseActivity<ActivityCardCodeBinding>() {
    override fun inflateBinding(inflater: LayoutInflater) = ActivityCardCodeBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { v, insets ->
            val bars = insets.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout())
            v.updatePadding(top = bars.top, bottom = bars.bottom)
            insets
        }
        binding.backButton.setOnClickListener { finish() }
        binding.submitButton.setOnClickListener {
            val code = binding.cardCodeInput.text?.toString()?.trim().orEmpty()
            if (code.isEmpty()) {
                UgbTip.show(binding.root, R.string.card_code_required)
            } else {
                // 兑换接口还没开放：不能提示「已提交」，否则用户以为卡密已经用掉了。
                UgbTip.show(binding.root, PendingFeatures.CARD_CODE)
            }
        }
    }
}
