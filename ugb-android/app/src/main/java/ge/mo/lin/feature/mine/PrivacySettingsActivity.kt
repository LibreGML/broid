package ge.mo.lin.feature.mine

import android.os.Bundle
import android.view.LayoutInflater
import androidx.appcompat.widget.SwitchCompat
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.lifecycle.lifecycleScope
import com.tencent.mmkv.MMKV
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.network.VipPrivacyUpdateRequest
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.common.ui.VipGate
import ge.mo.lin.databinding.ActivityPrivacySettingsBinding
import kotlinx.coroutines.launch

/** 隐私设置；在线隐身需会员且以服务端为准. */
class PrivacySettingsActivity : BaseActivity<ActivityPrivacySettingsBinding>() {
    private val kv by lazy { MMKV.defaultMMKV() }
    private val api = NetworkModule.api
    private var syncingHideOnline = false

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
        bindSwitch(binding.switchHidePopularity, KEY_HIDE_POPULARITY, default = false)
        bindSwitch(binding.switchShowFans, KEY_SHOW_FANS, default = false)
        bindSwitch(binding.switchMbti, KEY_SHOW_MBTI, default = true)
        bindHideOnlineSwitch()
        refreshHideOnlineFromServer()
    }

    private fun bindSwitch(sw: SwitchCompat, key: String, default: Boolean) {
        sw.setOnCheckedChangeListener(null)
        sw.isChecked = kv.decodeBool(key, default)
        sw.setOnCheckedChangeListener { _, checked ->
            kv.encode(key, checked)
        }
    }

    private fun bindHideOnlineSwitch() {
        binding.switchHideOnline.setOnCheckedChangeListener { _, checked ->
            if (syncingHideOnline) return@setOnCheckedChangeListener
            lifecycleScope.launch {
                if (checked && !VipGate.requireActive(this@PrivacySettingsActivity, R.string.vip_gate_hide_online)) {
                    syncingHideOnline = true
                    binding.switchHideOnline.isChecked = false
                    syncingHideOnline = false
                    return@launch
                }
                runCatching { api.vipPrivacyUpdate(VipPrivacyUpdateRequest(hideOnline = checked)).data }
                    .onSuccess { prefs ->
                        syncingHideOnline = true
                        binding.switchHideOnline.isChecked = prefs.hideOnline
                        syncingHideOnline = false
                        kv.encode(KEY_HIDE_ONLINE, prefs.hideOnline)
                    }
                    .onFailure {
                        syncingHideOnline = true
                        binding.switchHideOnline.isChecked = !checked
                        syncingHideOnline = false
                        UgbTip.show(this@PrivacySettingsActivity, ApiErrorMapper.message(it))
                    }
            }
        }
    }

    private fun refreshHideOnlineFromServer() {
        lifecycleScope.launch {
            runCatching { api.vipPrivacy().data }
                .onSuccess { prefs ->
                    syncingHideOnline = true
                    binding.switchHideOnline.isChecked = prefs.active && prefs.hideOnline
                    syncingHideOnline = false
                    kv.encode(KEY_HIDE_ONLINE, prefs.hideOnline)
                }
                .onFailure {
                    syncingHideOnline = true
                    binding.switchHideOnline.isChecked = false
                    syncingHideOnline = false
                }
        }
    }

    companion object {
        const val KEY_HIDE_POPULARITY = "ugb_privacy_hide_popularity"
        const val KEY_SHOW_FANS = "ugb_privacy_show_fans"
        const val KEY_SHOW_MBTI = "ugb_privacy_show_mbti"
        const val KEY_HIDE_ONLINE = "ugb_privacy_hide_online"
    }
}
