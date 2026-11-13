package ge.mo.lin.feature.mine

import android.os.Bundle
import android.view.LayoutInflater
import androidx.appcompat.widget.SwitchCompat
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.lifecycle.lifecycleScope
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.network.VipPrivacyPrefs
import ge.mo.lin.common.network.VipPrivacyUpdateRequest
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.common.ui.VipGate
import ge.mo.lin.databinding.ActivityPrivacySettingsBinding
import kotlinx.coroutines.launch
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock

/** 隐私设置；在线隐身 / 隐藏人气 / 允许查看粉丝需会员且以服务端为准. */
class PrivacySettingsActivity : BaseActivity<ActivityPrivacySettingsBinding>() {
    private val api = NetworkModule.api
    private var syncing = false
    private val updateMutex = Mutex()
    private var lastGoodPrefs: VipPrivacyPrefs? = null

    override fun inflateBinding(inflater: LayoutInflater) = ActivityPrivacySettingsBinding.inflate(inflater)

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
        bindVipSwitch(
            binding.switchHidePopularity,
            gateMessage = R.string.vip_gate_hide_popularity,
        ) { checked -> VipPrivacyUpdateRequest(hidePopularity = checked) }
        bindVipSwitch(
            binding.switchShowFans,
            gateMessage = R.string.vip_gate_allow_view_fans,
        ) { checked -> VipPrivacyUpdateRequest(allowViewFans = checked) }
        bindVipSwitch(
            binding.switchHideOnline,
            gateMessage = R.string.vip_gate_hide_online,
        ) { checked -> VipPrivacyUpdateRequest(hideOnline = checked) }
    }

    override fun onResume() {
        super.onResume()
        refreshFromServer()
    }

    private fun bindVipSwitch(
        sw: SwitchCompat,
        gateMessage: Int,
        body: (Boolean) -> VipPrivacyUpdateRequest,
    ) {
        sw.setOnCheckedChangeListener { _, checked ->
            if (syncing) return@setOnCheckedChangeListener
            lifecycleScope.launch {
                updateMutex.withLock {
                    if (checked && !VipGate.requireActive(this@PrivacySettingsActivity, gateMessage)) {
                        applySwitch(sw, false)
                        return@withLock
                    }
                    runCatching { api.vipPrivacyUpdate(body(checked)).data }
                        .onSuccess { prefs -> applyPrefs(prefs) }
                        .onFailure {
                            applySwitch(sw, !checked)
                            UgbTip.show(this@PrivacySettingsActivity, ApiErrorMapper.message(it))
                        }
                }
            }
        }
    }

    private fun refreshFromServer() {
        lifecycleScope.launch {
            updateMutex.withLock {
                runCatching { api.vipPrivacy().data }
                    .onSuccess { applyPrefs(it) }
                    .onFailure {
                        // 网络失败保留上次成功态，避免把已开开关刷成全关。
                        lastGoodPrefs?.let { applyPrefs(it) }
                    }
            }
        }
    }

    private fun applyPrefs(prefs: VipPrivacyPrefs) {
        lastGoodPrefs = prefs
        syncing = true
        val active = prefs.active
        binding.switchHideOnline.isChecked = active && prefs.hideOnline
        binding.switchHidePopularity.isChecked = active && prefs.hidePopularity
        binding.switchShowFans.isChecked = active && prefs.allowViewFans
        syncing = false
    }

    private fun applySwitch(sw: SwitchCompat, checked: Boolean) {
        syncing = true
        sw.isChecked = checked
        syncing = false
    }
}
