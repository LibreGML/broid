package ge.mo.lin.feature.login

import android.app.Application
import android.os.Build
import androidx.lifecycle.AndroidViewModel
import androidx.lifecycle.viewModelScope
import ge.mo.lin.BuildConfig
import ge.mo.lin.R
import ge.mo.lin.common.config.ApiConfig
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.network.PasswordLoginRequest
import ge.mo.lin.common.network.SendSmsRequest
import ge.mo.lin.common.network.SmsLoginRequest
import ge.mo.lin.common.realtime.RealtimeCredential
import ge.mo.lin.common.realtime.TencentRealtimeGateway
import ge.mo.lin.common.storage.SessionStore
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asSharedFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

class LoginViewModel(application: Application) : AndroidViewModel(application) {
    private val api = NetworkModule.api
    private val sessions = NetworkModule.sessions
    private val realtime = TencentRealtimeGateway(application)
    private var countdownJob: Job? = null
    private var pendingPhone = ""
    private var pendingRegistration: PasswordLoginRequest? = null

    private val mutableState = MutableStateFlow(LoginUiState())
    val state = mutableState.asStateFlow()

    private val mutableEvents = MutableSharedFlow<LoginEvent>(extraBufferCapacity = 1)
    val events = mutableEvents.asSharedFlow()

    fun sendCode(phone: String) {
        if (mutableState.value.loading) return
        if (!PHONE_PATTERN.matches(phone)) {
            mutableEvents.tryEmit(LoginEvent.Message(getApplication<Application>().getString(R.string.phone_invalid)))
            return
        }
        viewModelScope.launch {
            setLoading(true)
            runCatching {
                val capabilities = api.authCapabilities()
                if (!capabilities.sms.enabled) throw SmsUnavailableException()
                api.sendSms(SendSmsRequest(phone))
            }.onSuccess { result ->
                pendingPhone = phone
                val registering = pendingRegistration?.phone == phone
                mutableState.update { it.copy(stage = if (registering) LoginStage.REGISTER_CODE else LoginStage.CODE, loading = false, retryAfter = result.retryAfter) }
                startCountdown(result.retryAfter)
                if (BuildConfig.DEBUG) {
                    mutableEvents.tryEmit(
                        LoginEvent.Message(getApplication<Application>().getString(R.string.login_debug_code_hint)),
                    )
                }
            }.onFailure { error ->
                setLoading(false)
                if (error is SmsUnavailableException) {
                    if (pendingRegistration == null) enterPasswordMode()
                    mutableEvents.tryEmit(
                        LoginEvent.Message(getApplication<Application>().getString(R.string.sms_unavailable_use_password)),
                    )
                } else {
                    showFailure(error)
                }
            }
        }
    }

    fun login(code: String) {
        if (mutableState.value.loading) return
        if (!CODE_PATTERN.matches(code)) {
            mutableEvents.tryEmit(LoginEvent.Message(getApplication<Application>().getString(R.string.code_invalid)))
            return
        }
        viewModelScope.launch {
            setLoading(true)
            runCatching {
                val session = api.smsLogin(
                    SmsLoginRequest(
                        phone = pendingPhone,
                        code = code,
                        device = deviceLabel(),
                        userAgreementVersion = ApiConfig.USER_AGREEMENT_VERSION,
                        privacyPolicyVersion = ApiConfig.PRIVACY_POLICY_VERSION,
                        clientVersion = BuildConfig.VERSION_NAME,
                    )
                )
                persistSession(session.accessToken, session.refreshToken, session.user.id, session.user.nickname, SessionStore.LOGIN_PHONE)
            }.onSuccess { generation ->
                completeLogin(generation)
            }.onFailure(::showFailure)
        }
    }

    fun enterPasswordMode() {
        pendingRegistration = null
        countdownJob?.cancel()
        mutableState.value = LoginUiState(stage = LoginStage.PASSWORD)
    }

    fun enterPhoneMode() {
        pendingRegistration = null
        countdownJob?.cancel()
        mutableState.value = LoginUiState(stage = LoginStage.PHONE)
    }

    fun loginWithPassword(phone: String, password: String) {
        if (mutableState.value.loading) return
        if (!PHONE_PATTERN.matches(phone)) {
            mutableEvents.tryEmit(LoginEvent.Message(getApplication<Application>().getString(R.string.phone_invalid)))
            return
        }
        if (!validLoginPassword(password)) {
            mutableEvents.tryEmit(LoginEvent.Message(getApplication<Application>().getString(R.string.login_password_security_tip)))
            return
        }
        viewModelScope.launch {
            setLoading(true)
            runCatching {
                val request = PasswordLoginRequest(
                    phone = phone,
                    password = password,
                    device = deviceLabel(),
                    userAgreementVersion = ApiConfig.USER_AGREEMENT_VERSION,
                    privacyPolicyVersion = ApiConfig.PRIVACY_POLICY_VERSION,
                    clientVersion = BuildConfig.VERSION_NAME,
                )
                val session = when (val result = api.loginPasswordOrVerify(request)) {
                    is PasswordLoginResult.Authenticated -> result.session
                    PasswordLoginResult.VerificationRequired -> {
                        pendingRegistration = request
                        pendingPhone = phone
                        mutableState.update { it.copy(stage = LoginStage.REGISTER_VERIFY, loading = false, retryAfter = 0) }
                        return@launch
                    }
                }
                persistSession(session.accessToken, session.refreshToken, session.user.id, session.user.nickname, SessionStore.LOGIN_PASSWORD)
            }.onSuccess { generation ->
                completeLogin(generation)
            }.onFailure(::showFailure)
        }
    }

    fun resend() {
        if (mutableState.value.retryAfter == 0 && pendingPhone.isNotBlank()) sendCode(pendingPhone)
    }

    fun sendRegistrationCode() {
        val request = pendingRegistration ?: return
        if (mutableState.value.retryAfter == 0) sendCode(request.phone)
    }

    fun registerWithCode(code: String) {
        if (mutableState.value.loading) return
        val request = pendingRegistration ?: return
        if (!CODE_PATTERN.matches(code)) {
            mutableEvents.tryEmit(LoginEvent.Message(getApplication<Application>().getString(R.string.code_invalid)))
            return
        }
        viewModelScope.launch {
            setLoading(true)
            runCatching {
                val session = api.passwordRegister(request.verifiedRegistration(code))
                persistSession(session.accessToken, session.refreshToken, session.user.id, session.user.nickname, SessionStore.LOGIN_PASSWORD)
            }.onSuccess { generation ->
                pendingRegistration = null
                completeLogin(generation)
            }.onFailure(::showFailure)
        }
    }

    fun backToPhone(): Boolean {
        if (mutableState.value.stage == LoginStage.PHONE) return false
        pendingRegistration = null
        countdownJob?.cancel()
        mutableState.value = LoginUiState()
        return true
    }

    private suspend fun persistSession(
        accessToken: String,
        refreshToken: String,
        userId: String,
        nickname: String,
        method: String,
    ): Long {
        sessions.save(accessToken, refreshToken, userId, nickname)
        // Drop anonymous CS guest so prior guest threads cannot bleed into this account.
        ge.mo.lin.feature.mine.CsGuestIds.clear()
        ge.mo.lin.common.presence.PresenceClient.onSessionChanged()
        val generation = sessions.snapshot().generation
        sessions.lastLoginMethod = method
        // IM bootstrap is best-effort: UI rebuild must not block on Tencent
        // account-quota errors (70398) or temporary gateway outages.
        runCatching {
            val credential = api.imCredential()
            check(credential.configured && credential.userSig.isNotBlank()) {
                "腾讯 IM 服务暂不可用"
            }
            realtime.login(
                RealtimeCredential(
                    credential.sdkAppId.toInt(),
                    credential.userId,
                    credential.userSig,
                ),
            )
        }
        return generation
    }

    private fun completeLogin(generation: Long) {
        val current = sessions.snapshot().generation
        mutableState.update {
            it.copy(loading = false, authenticatedGeneration = generation.takeIf {
                currentLoginCompletion(generation, current, sessions.hasSession)
            })
        }
    }

    fun discardStaleCompletion(generation: Long) {
        mutableState.update {
            if (it.authenticatedGeneration == generation) it.copy(authenticatedGeneration = null) else it
        }
    }

    private fun deviceLabel(): String = "${Build.MANUFACTURER} ${Build.MODEL}"

    private fun startCountdown(seconds: Int) {
        countdownJob?.cancel()
        countdownJob = viewModelScope.launch {
            for (remaining in seconds downTo 1) {
                mutableState.update { it.copy(retryAfter = remaining) }
                delay(1_000)
            }
            mutableState.update { it.copy(retryAfter = 0) }
        }
    }

    private fun setLoading(loading: Boolean) {
        mutableState.update { it.copy(loading = loading) }
    }

    private fun showFailure(throwable: Throwable) {
        setLoading(false)
        val message = if (throwable is SmsUnavailableException) {
            getApplication<Application>().getString(R.string.sms_unavailable_use_password)
        } else {
            ApiErrorMapper.message(throwable).ifBlank { throwable.message.orEmpty() }
        }
        if (isRejectedPassword(mutableState.value.stage, throwable)) {
            mutableEvents.tryEmit(LoginEvent.PasswordRejected(message))
        } else {
            mutableEvents.tryEmit(LoginEvent.Message(message))
        }
    }

    private class SmsUnavailableException : IllegalStateException()

    private companion object {
        val PHONE_PATTERN = Regex("^1[3-9]\\d{9}$")
        val CODE_PATTERN = Regex("^\\d{6}$")
    }
}

enum class LoginStage { PHONE, CODE, PASSWORD, REGISTER_VERIFY, REGISTER_CODE }

data class LoginUiState(
    val stage: LoginStage = LoginStage.PHONE,
    val loading: Boolean = false,
    val retryAfter: Int = 0,
    val authenticatedGeneration: Long? = null,
)

sealed interface LoginEvent {
    data class Message(val text: String) : LoginEvent
    data class PasswordRejected(val text: String) : LoginEvent
}
