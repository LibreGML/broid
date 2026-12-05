package ge.mo.lin.feature.mall

import ge.mo.lin.common.util.runCatchingCancellable
import android.content.Context
import android.content.Intent
import android.content.res.ColorStateList
import android.os.Bundle
import android.view.LayoutInflater
import android.widget.RadioButton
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
        applyMallTheme()
        loadMyApplies()
    }

    override fun onResume() {
        super.onResume()
        applyMallTheme()
    }

    private fun applyMallTheme() {
        val theme = MallTheme.current()
        MallTheme.pageBg(binding.root, theme)
        MallTheme.tintBack(binding.backButton, theme)
        MallTheme.inkText(binding.titleText, theme)
        MallTheme.mutedText(binding.introText, theme)
        MallTheme.softFill(binding.applyStatusText, theme, 16f)
        binding.applyStatusText.setTextColor(theme.ink)
        MallTheme.buyButton(binding.submitButton, theme)
        // 收款意向单选：选中=主题色，未选=hint，避免系统默认绿
        val radioTint = ColorStateList(
            arrayOf(
                intArrayOf(android.R.attr.state_checked),
                intArrayOf(-android.R.attr.state_checked),
            ),
            intArrayOf(theme.accent, theme.hint),
        )
        listOf(binding.collectSelf, binding.collectPlatform, binding.collectUnsure).forEach { radio: RadioButton ->
            radio.buttonTintList = radioTint
            radio.setTextColor(theme.ink)
        }
    }

    private var hasPending = false

    /** 我的申请状态：待审核 / 已通过 / 未通过（附原因）。 */
    private fun loadMyApplies() {
        lifecycleScope.launch {
            val items = runCatching { api.mallMyApplies().data.items }.getOrNull() ?: return@launch
            val latest = items.firstOrNull()
            hasPending = items.any { it.status == "PENDING" || it.status == "CONTACTED" }
            if (latest == null) {
                binding.applyStatusText.visibility = android.view.View.GONE
                return@launch
            }
            val lines = buildList {
                add(getString(R.string.mall_apply_status_title))
                add(getString(R.string.mall_apply_status_fmt, latest.brandName, latest.statusLabel.ifBlank { latest.status }))
                if (latest.status == "REJECTED" && latest.rejectReason.isNotBlank()) {
                    add(getString(R.string.mall_apply_reject_fmt, latest.rejectReason))
                }
            }
            binding.applyStatusText.text = lines.joinToString("\n")
            binding.applyStatusText.visibility = android.view.View.VISIBLE
        }
    }

    private fun submit() {
        if (submitting) return
        if (hasPending) {
            UgbTip.show(this, R.string.mall_apply_pending_block)
            return
        }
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
            runCatchingCancellable {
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
