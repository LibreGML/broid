package ge.mo.lin.feature.mine

import ge.mo.lin.common.util.runCatchingCancellable
import ge.mo.lin.common.security.protectSensitiveTouch
import android.os.Bundle
import android.text.Editable
import android.text.TextWatcher
import android.view.LayoutInflater
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.lifecycle.lifecycleScope
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.ChangePasswordRequest
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.security.enableSecureFlag
import ge.mo.lin.databinding.ActivityChangePasswordBinding
import kotlinx.coroutines.launch
import ge.mo.lin.common.ui.UgbTip

/** 修改密码（账户安全入口）：接 Go `/api/ugb/mine/password`。 */
class ChangePasswordActivity : BaseActivity<ActivityChangePasswordBinding>() {
    private val api = NetworkModule.api

    override fun inflateBinding(inflater: LayoutInflater) = ActivityChangePasswordBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        enableSecureFlag()
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { _, insets ->
            val bars = insets.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout())
            binding.statusBarSpace.layoutParams = binding.statusBarSpace.layoutParams.also { it.height = bars.top }
            binding.statusBarSpace.requestLayout()
            insets
        }
        ViewCompat.requestApplyInsets(binding.root)

        binding.backButton.setOnClickListener { finish() }

        val watcher = object : TextWatcher {
            override fun beforeTextChanged(s: CharSequence?, start: Int, count: Int, after: Int) = Unit
            override fun onTextChanged(s: CharSequence?, start: Int, before: Int, count: Int) = refreshSubmitState()
            override fun afterTextChanged(s: Editable?) = Unit
        }
        binding.oldPassword.addTextChangedListener(watcher)
        binding.newPassword.addTextChangedListener(watcher)
        binding.confirmPassword.addTextChangedListener(watcher)
        refreshSubmitState()

        binding.submitButton.protectSensitiveTouch()
        binding.submitButton.setOnClickListener {
            if (!binding.submitButton.isEnabled) return@setOnClickListener
            val old = binding.oldPassword.text?.toString().orEmpty()
            val neu = binding.newPassword.text?.toString().orEmpty()
            val confirm = binding.confirmPassword.text?.toString().orEmpty()
            when {
                old.isBlank() || neu.isBlank() || confirm.isBlank() ->
                    UgbTip.show(this, R.string.change_password_required)
                !ge.mo.lin.common.security.PasswordRules.validChange(neu) ->
                    UgbTip.show(this, R.string.account_password_invalid_length)
                neu != confirm ->
                    UgbTip.show(this, R.string.change_password_mismatch)
                else -> submit(old, neu)
            }
        }
    }

    private fun submit(old: String, neu: String) {
        binding.submitButton.isEnabled = false
        lifecycleScope.launch {
            runCatchingCancellable {
                api.changePassword(ChangePasswordRequest(oldPassword = old, newPassword = neu))
            }.onSuccess {
                UgbTip.show(this@ChangePasswordActivity, R.string.change_password_submitted)
                finish()
            }.onFailure {
                UgbTip.show(this@ChangePasswordActivity, ApiErrorMapper.message(it))
                refreshSubmitState()
            }
        }
    }

    private fun refreshSubmitState() {
        val ready = binding.oldPassword.text?.isNotBlank() == true &&
            ge.mo.lin.common.security.PasswordRules.validChange(binding.newPassword.text?.toString().orEmpty()) &&
            binding.confirmPassword.text?.isNotBlank() == true
        binding.submitButton.isEnabled = ready
        binding.submitButton.alpha = if (ready) 1f else 0.45f
    }

}
