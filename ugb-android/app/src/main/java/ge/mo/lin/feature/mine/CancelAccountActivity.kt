package ge.mo.lin.feature.mine

import android.os.Bundle
import android.view.LayoutInflater
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.databinding.ActivityCancelAccountBinding
import ge.mo.lin.ui.common.UgbDialog

/** 注销账号须知页，对齐 CUCU CancelAccountActivity。 */
class CancelAccountActivity : BaseActivity<ActivityCancelAccountBinding>() {
    override fun inflateBinding(inflater: LayoutInflater) = ActivityCancelAccountBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { _, insets ->
            val bars = insets.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout())
            binding.statusBarSpace.layoutParams = binding.statusBarSpace.layoutParams.also { it.height = bars.top }
            binding.statusBarSpace.requestLayout()
            insets
        }
        ViewCompat.requestApplyInsets(binding.root)
        binding.backButton.setOnClickListener { finish() }
        binding.nextButton.setOnClickListener {
            UgbDialog.Builder(this)
                .setMessage(R.string.cancel_account_confirm)
                .setNegativeButton(R.string.back)
                .setPositiveButton(R.string.cancel_account_confirm_ok) {
                    // 注销接口未接：不能提示「已提交」，也不能关页让用户以为已受理。
                    UgbTip.show(this, PendingFeatures.CANCEL_ACCOUNT)
                }
                .show()
        }
    }
}
