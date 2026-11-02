package ge.mo.lin.feature.mall

import android.content.Context
import android.content.Intent
import android.os.Bundle
import android.view.LayoutInflater
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.lifecycle.lifecycleScope
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.MallMerchantApplyRequest
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.databinding.ActivityMallApplyBinding
import kotlinx.coroutines.launch

/** 商家入驻申请：表单提交到 POST /api/ugb/mall/apply。 */
class MallApplyActivity : BaseActivity<ActivityMallApplyBinding>() {
    override val fitsSystemWindowInsets = false

    private val api = NetworkModule.api
    private var submitting = false

    override fun inflateBinding(inflater: LayoutInflater) = ActivityMallApplyBinding.inflate(inflater)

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
        binding.submitButton.setOnClickListener { submit() }
    }

    private fun submit() {
        if (submitting) return
        val brand = binding.brandInput.text?.toString().orEmpty().trim()
        val contact = binding.contactInput.text?.toString().orEmpty().trim()
        val phone = binding.phoneInput.text?.toString().orEmpty().trim()
        val category = binding.categoryInput.text?.toString().orEmpty().trim()
        val city = binding.cityInput.text?.toString().orEmpty().trim()
        val remark = binding.remarkInput.text?.toString().orEmpty().trim()
        val collectPref = when (binding.collectGroup.checkedRadioButtonId) {
            R.id.collectSelf -> "SELF"
            R.id.collectPlatform -> "PLATFORM"
            else -> "UNSURE"
        }
        if (brand.isEmpty()) {
            UgbTip.show(this, R.string.mall_apply_brand_required)
            return
        }
        if (contact.isEmpty()) {
            UgbTip.show(this, R.string.mall_apply_contact_required)
            return
        }
        if (!phone.matches(Regex("^1\\d{10}$"))) {
            UgbTip.show(this, R.string.mall_apply_phone_invalid)
            return
        }
        submitting = true
        binding.submitButton.alpha = 0.6f
        lifecycleScope.launch {
            runCatching {
                api.mallApply(
                    MallMerchantApplyRequest(
                        brandName = brand,
                        contactName = contact,
                        contactPhone = phone,
                        category = category,
                        city = city,
                        collectPref = collectPref,
                        remark = remark,
                    ),
                )
            }.onSuccess {
                UgbTip.show(this@MallApplyActivity, R.string.mall_apply_success)
                finish()
            }.onFailure {
                UgbTip.show(this@MallApplyActivity, ApiErrorMapper.message(it))
            }
            submitting = false
            binding.submitButton.alpha = 1f
        }
    }

    companion object {
        fun start(context: Context) {
            context.startActivity(Intent(context, MallApplyActivity::class.java))
        }
    }
}
