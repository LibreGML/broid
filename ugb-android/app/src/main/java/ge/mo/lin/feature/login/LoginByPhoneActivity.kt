package ge.mo.lin.feature.login

import android.content.Context
import android.content.Intent
import android.graphics.Color
import ge.mo.lin.common.security.protectSensitiveTouch
import android.os.Bundle
import android.text.Editable
import android.text.TextWatcher
import android.view.LayoutInflater
import android.view.View
import androidx.activity.OnBackPressedCallback
import androidx.activity.SystemBarStyle
import androidx.activity.enableEdgeToEdge
import androidx.activity.viewModels
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.lifecycleScope
import androidx.lifecycle.repeatOnLifecycle
import ge.mo.lin.common.security.enableSecureFlag
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.databinding.ActivityLoginByPhoneBinding
import kotlinx.coroutines.launch
import ge.mo.lin.common.ui.UgbTip

class LoginByPhoneActivity : BaseActivity<ActivityLoginByPhoneBinding>() {
    // Layout already uses marginTop 58dp like CUCU (status bar included); do not double-pad.
    override val fitsSystemWindowInsets = false

    private val viewModel: LoginViewModel by viewModels()
    private var passwordVisible = false
    private var renderedStage: LoginStage? = null
    private var autoSubmittedCode: String? = null
    private var passwordRejected = false
    private var authenticatingSuccess = false
    private var authenticatedGeneration: Long? = null
    private val completionGate = LoginCompletionGate()
    private var routingStarted = false
    private var entryGeneration = 0L
    private var entryHadSession = false
    private var passwordColorAnimation: android.animation.ValueAnimator? = null
    private var passwordShake: android.animation.ObjectAnimator? = null
    private val textWatcher = object : TextWatcher {
        override fun beforeTextChanged(s: CharSequence?, start: Int, count: Int, after: Int) = Unit
        override fun onTextChanged(s: CharSequence?, start: Int, before: Int, count: Int) = updateButtonState()
        override fun afterTextChanged(s: Editable?) = Unit
    }

    override fun inflateBinding(inflater: LayoutInflater): ActivityLoginByPhoneBinding =
        ActivityLoginByPhoneBinding.inflate(inflater)

    override fun applyEdgeToEdge() {
        enableEdgeToEdge(
            statusBarStyle = SystemBarStyle.light(Color.TRANSPARENT, Color.TRANSPARENT),
            navigationBarStyle = SystemBarStyle.light(Color.TRANSPARENT, Color.TRANSPARENT),
        )
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        enableSecureFlag()
        val sessions = ge.mo.lin.common.network.NetworkModule.sessions
        val currentGeneration = sessions.snapshot().generation
        val knownEntry = savedInstanceState?.containsKey("login_entry_generation") == true
        entryGeneration = if (knownEntry) savedInstanceState!!.getLong("login_entry_generation") else currentGeneration
        entryHadSession = if (knownEntry) savedInstanceState!!.getBoolean("login_entry_had_session") else sessions.hasSession
        val savedCompletion = savedInstanceState?.takeIf { it.containsKey("login_completed_generation") }
            ?.getLong("login_completed_generation")
        val recovered = recoverPersistedLogin(savedCompletion, knownEntry, entryHadSession,
            entryGeneration, currentGeneration, sessions.hasSession)
        if (recovered != null) {
            authenticatingSuccess = true
            authenticatedGeneration = recovered
            openMain(recovered)
            return
        }
        // DEBUG 测试登录预填号，方便真机/自动化；正式包不预填。
        if (ge.mo.lin.BuildConfig.DEBUG && binding.phoneInput.text.isNullOrBlank()) {
            binding.phoneInput.setText(DEBUG_TEST_PHONE)
            binding.phoneInput.setSelection(DEBUG_TEST_PHONE.length)
        }
        binding.phoneInput.addTextChangedListener(textWatcher)
        binding.codeInput.addTextChangedListener(textWatcher)
        binding.passwordInput.addTextChangedListener(textWatcher)
        binding.codeInput.addTextChangedListener(object : TextWatcher {
            override fun beforeTextChanged(s: CharSequence?, start: Int, count: Int, after: Int) = Unit
            override fun onTextChanged(s: CharSequence?, start: Int, before: Int, count: Int) {
                val code = s?.toString().orEmpty()
                if (code != autoSubmittedCode) autoSubmittedCode = null
                binding.inlineError.visibility = View.INVISIBLE
                binding.codeInput.post {
                    val state = viewModel.state.value
                    if (!state.loading && !authenticatingSuccess && CODE_PATTERN.matches(code) &&
                        binding.codeInput.text.toString() == code && autoSubmittedCode != code) {
                        when (state.stage) {
                            LoginStage.CODE -> { autoSubmittedCode = code; viewModel.login(code) }
                            LoginStage.REGISTER_CODE -> { autoSubmittedCode = code; viewModel.registerWithCode(code) }
                            else -> Unit
                        }
                    }
                }
            }
            override fun afterTextChanged(s: Editable?) = Unit
        })
        binding.passwordInput.addTextChangedListener(object : TextWatcher {
            override fun beforeTextChanged(s: CharSequence?, start: Int, count: Int, after: Int) = Unit
            override fun onTextChanged(s: CharSequence?, start: Int, before: Int, count: Int) {
                if (passwordRejected) clearPasswordError()
            }
            override fun afterTextChanged(s: Editable?) = Unit
        })
        binding.backButton.setOnClickListener { handleBack() }
        binding.helpButton.setOnClickListener {
            ge.mo.lin.feature.web.WebViewActivity.start(
                this,
                "file:///android_asset/h5/faq.html",
                "帮助中心",
            )
        }
        binding.passwordInput.setOnTouchListener { v, event ->
            if (event.action == android.view.MotionEvent.ACTION_UP) {
                val edit = binding.passwordInput
                val drawable = edit.compoundDrawablesRelative[2] ?: edit.compoundDrawables[2]
                if (drawable != null) {
                    val touchX = event.x.toInt()
                    val iconStart = edit.width - edit.paddingEnd - drawable.bounds.width()
                    if (touchX >= iconStart) {
                        passwordVisible = !passwordVisible
                        val selection = edit.selectionEnd
                        edit.inputType = if (passwordVisible) {
                            android.text.InputType.TYPE_CLASS_TEXT or android.text.InputType.TYPE_TEXT_VARIATION_VISIBLE_PASSWORD
                        } else {
                            android.text.InputType.TYPE_CLASS_TEXT or android.text.InputType.TYPE_TEXT_VARIATION_PASSWORD
                        }
                        edit.setCompoundDrawablesRelativeWithIntrinsicBounds(
                            0,
                            0,
                            if (passwordVisible) R.drawable.icon_pwd_visible else R.drawable.icon_pwd_hide,
                            0,
                        )
                        edit.setSelection(selection.coerceAtLeast(0))
                        return@setOnTouchListener true
                    }
                }
            }
            false
        }
        binding.belowLogin.setOnClickListener {
            when (viewModel.state.value.stage) {
                LoginStage.CODE -> viewModel.resend()
                LoginStage.REGISTER_CODE -> viewModel.resend()
                LoginStage.REGISTER_VERIFY -> viewModel.enterPasswordMode()
                LoginStage.PHONE -> viewModel.enterPasswordMode()
                LoginStage.PASSWORD -> viewModel.enterPhoneMode()
            }
        }
        binding.loginButton.protectSensitiveTouch()
        binding.loginButton.setOnClickListener {
            when (viewModel.state.value.stage) {
                LoginStage.PHONE -> viewModel.sendCode(binding.phoneInput.text.toString())
                LoginStage.CODE -> viewModel.login(binding.codeInput.text.toString())
                LoginStage.REGISTER_VERIFY -> viewModel.sendRegistrationCode()
                LoginStage.REGISTER_CODE -> viewModel.registerWithCode(binding.codeInput.text.toString())
                LoginStage.PASSWORD -> viewModel.loginWithPassword(
                    binding.phoneInput.text.toString(),
                    binding.passwordInput.text.toString(),
                )
            }
        }
        onBackPressedDispatcher.addCallback(this, object : OnBackPressedCallback(true) {
            override fun handleOnBackPressed() = handleBack()
        })
        if (savedInstanceState == null && intent.getBooleanExtra(EXTRA_PASSWORD_MODE, false)) {
            viewModel.enterPasswordMode()
        }
        collectState()
    }

    private fun collectState() {
        lifecycleScope.launch {
            repeatOnLifecycle(Lifecycle.State.STARTED) {
                launch { viewModel.state.collect(::render) }
                launch {
                    viewModel.events.collect { event ->
                        when (event) {
                            is LoginEvent.Message -> {
                                if (viewModel.state.value.stage in listOf(LoginStage.CODE, LoginStage.REGISTER_CODE)) {
                                    binding.inlineError.text = event.text
                                    binding.inlineError.visibility = View.VISIBLE
                                } else UgbTip.show(binding.root, event.text, UgbTip.LENGTH_LONG)
                            }
                            is LoginEvent.PasswordRejected -> showPasswordError(event.text)
                        }
                    }
                }
            }
        }
    }

    private fun render(state: LoginUiState) {
        val registration = state.stage == LoginStage.REGISTER_VERIFY || state.stage == LoginStage.REGISTER_CODE
        val codeStage = state.stage == LoginStage.CODE || state.stage == LoginStage.REGISTER_CODE
        val passwordStage = state.stage == LoginStage.PASSWORD
        if (renderedStage != state.stage) {
            binding.inlineError.visibility = View.INVISIBLE
            if (passwordRejected) clearPasswordError()
            if (codeStage) {
                autoSubmittedCode = null
                binding.codeInput.text?.clear()
            }
        }
        renderedStage = state.stage
        binding.mainTip.setText(
            when (state.stage) {
                LoginStage.CODE -> R.string.enter_code
                LoginStage.PASSWORD -> R.string.password_login
                LoginStage.REGISTER_VERIFY, LoginStage.REGISTER_CODE -> R.string.login_registration_title
                LoginStage.PHONE -> R.string.enter_phone
            },
        )
        // CUCU password mode: subtitle tip；其余阶段保持隐形占位。
        if (registration) {
            binding.subTip.visibility = View.VISIBLE
            binding.subTip.setText(R.string.login_registration_verify_tip)
        } else if (passwordStage) {
            binding.subTip.visibility = View.VISIBLE
            binding.subTip.setText(R.string.login_password_security_tip)
            binding.subTip.setTextColor(0xBF181818.toInt())
        } else {
            binding.subTip.visibility = View.INVISIBLE
            binding.subTip.text = ""
        }
        binding.phoneContainer.visibility = if (codeStage || registration) View.GONE else View.VISIBLE
        binding.codeInput.visibility = if (codeStage) View.VISIBLE else View.GONE
        binding.passwordInput.visibility = if (passwordStage) View.VISIBLE else View.GONE
        binding.passwordSpacer.visibility = if (passwordStage || codeStage) View.GONE else View.INVISIBLE
        binding.belowLogin.text = when (state.stage) {
            LoginStage.PHONE -> getString(R.string.use_password_login)
            LoginStage.PASSWORD -> getString(R.string.use_code_login)
            LoginStage.REGISTER_VERIFY -> getString(R.string.use_password_login)
            LoginStage.CODE, LoginStage.REGISTER_CODE -> if (state.retryAfter > 0) {
                "${getString(R.string.resend_code)} ${state.retryAfter}s"
            } else {
                getString(R.string.resend_code)
            }
        }
        binding.belowLogin.isEnabled = !state.loading && !authenticatingSuccess && (!codeStage || state.retryAfter == 0)
        binding.belowLogin.alpha = if (binding.belowLogin.isEnabled) 1f else 0.45f
        binding.progress.visibility = if (state.loading) View.VISIBLE else View.GONE
        binding.codeInput.isEnabled = !state.loading && !authenticatingSuccess
        binding.loginButton.text = when {
            state.loading -> ""
            state.stage == LoginStage.REGISTER_VERIFY -> getString(R.string.login_registration_send_code)
            state.stage == LoginStage.REGISTER_CODE -> getString(R.string.login_registration_confirm)
            else -> getString(R.string.login_or_register)
        }
        updateButtonState()
        when {
            codeStage && !binding.codeInput.hasFocus() -> binding.codeInput.requestFocus()
            passwordStage && !binding.passwordInput.hasFocus() -> binding.passwordInput.requestFocus()
        }
        state.authenticatedGeneration?.let(::presentAuthenticatedLogin)
    }

    private fun presentAuthenticatedLogin(generation: Long) {
        val sessions = ge.mo.lin.common.network.NetworkModule.sessions
        if (!completionGate.claim(generation, sessions.snapshot().generation, sessions.hasSession)) return
        authenticatingSuccess = true
        authenticatedGeneration = generation
        binding.loginButton.isEnabled = false
        binding.belowLogin.isEnabled = false
        binding.belowLogin.alpha = 0.45f
        if (viewModel.state.value.stage in listOf(LoginStage.CODE, LoginStage.REGISTER_CODE)) {
            binding.codeInput.showVerified { openMain(generation) }
        } else openMain(generation)
    }

    private fun updateButtonState() {
        val state = viewModel.state.value
        val valid = when (state.stage) {
            LoginStage.PHONE -> PHONE_PATTERN.matches(binding.phoneInput.text.toString())
            LoginStage.CODE -> CODE_PATTERN.matches(binding.codeInput.text.toString())
            LoginStage.REGISTER_CODE -> CODE_PATTERN.matches(binding.codeInput.text.toString())
            LoginStage.REGISTER_VERIFY -> true
            LoginStage.PASSWORD ->
                PHONE_PATTERN.matches(binding.phoneInput.text.toString()) &&
                    validLoginPassword(binding.passwordInput.text.toString())
        }
        binding.loginButton.isEnabled = valid && !state.loading && !authenticatingSuccess
    }

    private fun showPasswordError(message: String) {
        passwordColorAnimation?.cancel()
        passwordShake?.cancel()
        passwordRejected = true
        binding.inlineError.animate().cancel()
        binding.inlineError.alpha = 1f
        binding.inlineError.text = message
        binding.inlineError.visibility = View.VISIBLE
        setPasswordErrorFraction(1f)
        binding.passwordInput.performHapticFeedback(android.view.HapticFeedbackConstants.KEYBOARD_TAP)
        val d = resources.displayMetrics.density
        passwordShake = android.animation.ObjectAnimator.ofFloat(binding.passwordInput, View.TRANSLATION_X,
            0f, -10*d, 10*d, -6*d, 6*d, -3*d, 3*d, 0f).apply {
            duration = 400
            addListener(object : android.animation.AnimatorListenerAdapter() {
                override fun onAnimationEnd(animation: android.animation.Animator) {
                    if (!isFinishing && passwordRejected) {
                        binding.passwordInput.requestFocus()
                        binding.passwordInput.selectAll()
                    }
                }
            })
            start()
        }
    }

    private fun setPasswordErrorFraction(fraction: Float) {
        val normal = 0xFFF0F0F0.toInt()
        val fill = androidx.core.graphics.ColorUtils.blendARGB(normal, 0xFFFFEFF0.toInt(), fraction)
        binding.passwordInput.background = android.graphics.drawable.GradientDrawable().apply {
            cornerRadius = 20 * resources.displayMetrics.density
            setColor(fill)
            setStroke((1.5f * resources.displayMetrics.density).toInt(),
                androidx.core.graphics.ColorUtils.blendARGB(normal, 0xFFC64654.toInt(), fraction))
        }
    }

    private fun clearPasswordError() {
        passwordRejected = false
        binding.inlineError.animate().alpha(0f).setDuration(180).withEndAction {
            binding.inlineError.visibility = View.INVISIBLE
            binding.inlineError.alpha = 1f
        }.start()
        passwordColorAnimation?.cancel()
        passwordColorAnimation = android.animation.ValueAnimator.ofFloat(1f, 0f).apply {
            duration = 180
            addUpdateListener { setPasswordErrorFraction(it.animatedValue as Float) }
            start()
        }
    }

    private fun handleBack() {
        if (authenticatingSuccess) {
            authenticatedGeneration?.let(::openMain)
            return
        }
        if (!viewModel.backToPhone()) finish()
    }

    override fun onSaveInstanceState(outState: Bundle) {
        outState.putLong("login_entry_generation", entryGeneration)
        outState.putBoolean("login_entry_had_session", entryHadSession)
        authenticatedGeneration?.let { outState.putLong("login_completed_generation", it) }
        super.onSaveInstanceState(outState)
    }

    override fun onDestroy() {
        passwordColorAnimation?.cancel()
        passwordRejected = false
        passwordShake?.cancel()
        binding.inlineError.animate().cancel()
        super.onDestroy()
    }

    private fun openMain(generation: Long) {
        if (routingStarted || isFinishing || isDestroyed) return
        if (!isCurrentCompletion(generation)) { resetStaleCompletion(generation); return }
        routingStarted = true
        lifecycleScope.launch {
            val dest = PostLoginRouter.destinationClass()
            if (isFinishing || isDestroyed) return@launch
            if (!isCurrentCompletion(generation)) { resetStaleCompletion(generation); return@launch }
            PostLoginRouter.launchClearTask(this@LoginByPhoneActivity, dest)
        }
    }

    private fun isCurrentCompletion(generation: Long): Boolean {
        val sessions = ge.mo.lin.common.network.NetworkModule.sessions
        return currentLoginCompletion(generation, sessions.snapshot().generation, sessions.hasSession)
    }

    private fun resetStaleCompletion(generation: Long) {
        authenticatingSuccess = false
        authenticatedGeneration = null
        routingStarted = false
        viewModel.discardStaleCompletion(generation)
        binding.codeInput.resetVerification()
        updateButtonState()
    }

    companion object {
        const val EXTRA_PASSWORD_MODE = "password_mode"
        /** 真机调试默认测试手机号。 */
        const val DEBUG_TEST_PHONE = "18952131770"
        private val PHONE_PATTERN = Regex("^1[3-9]\\d{9}$")
        private val CODE_PATTERN = Regex("^\\d{6}$")

        fun openPassword(context: Context) {
            context.startActivity(
                Intent(context, LoginByPhoneActivity::class.java)
                    .putExtra(EXTRA_PASSWORD_MODE, true),
            )
        }
    }
}
