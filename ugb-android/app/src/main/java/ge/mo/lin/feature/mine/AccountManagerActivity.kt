package ge.mo.lin.feature.mine

import android.content.Intent
import android.graphics.Outline
import android.os.Bundle
import android.view.LayoutInflater
import android.view.View
import android.view.ViewOutlineProvider
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.lifecycle.lifecycleScope
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.databinding.ActivityAccountManagerBinding
import kotlinx.coroutines.launch

/** 账号管理：当前登录账号 + 原账号安全能力（手机号/改密/登录设备）。 */
class AccountManagerActivity : BaseActivity<ActivityAccountManagerBinding>() {
    override fun inflateBinding(inflater: LayoutInflater) = ActivityAccountManagerBinding.inflate(inflater)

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
        binding.rowChangePassword.setOnClickListener {
            startActivity(Intent(this, ChangePasswordActivity::class.java))
        }
        binding.rowLoginDevices.setOnClickListener {
            startActivity(Intent(this, LoginDevicesActivity::class.java))
        }
        binding.avatar.outlineProvider = object : ViewOutlineProvider() {
            override fun getOutline(view: View, outline: Outline) {
                outline.setOval(0, 0, view.width.coerceAtLeast(1), view.height.coerceAtLeast(1))
            }
        }
        binding.avatar.clipToOutline = true
        bindCurrentAccount()
    }

    private fun bindCurrentAccount() {
        val sessions = NetworkModule.sessions
        binding.accountName.text = sessions.nickname.ifBlank { "用户${sessions.userId}" }
        binding.accountId.text = "ID:${sessions.userId}"
        binding.phoneValue.text = getString(R.string.account_phone_unset)
        lifecycleScope.launch {
            runCatching { NetworkModule.api.currentUser() }
                .onSuccess { me ->
                    binding.accountName.text = me.nickname.ifBlank { binding.accountName.text }
                    val id = me.publicId?.takeIf { it.isNotBlank() } ?: me.id
                    binding.accountId.text = "ID:$id"
                    ge.mo.lin.common.ui.CircularAvatar.load(binding.avatar, me.avatarUrl)
                    val phone = me.phone?.takeIf { it.isNotBlank() }
                    binding.phoneValue.text = when {
                        phone == null -> getString(R.string.account_phone_unset)
                        phone.length >= 7 -> phone.take(3) + "****" + phone.takeLast(4)
                        else -> phone
                    }
                }
        }
    }
}
