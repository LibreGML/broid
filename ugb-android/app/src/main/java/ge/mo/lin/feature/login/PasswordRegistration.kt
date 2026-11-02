package ge.mo.lin.feature.login

import ge.mo.lin.common.network.PasswordLoginRequest
import ge.mo.lin.common.network.PasswordRegisterRequest
import ge.mo.lin.common.network.ApiService
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.AuthSession

/** No password normalization: login and registration must use exactly the same bytes. */
internal fun validLoginPassword(value: String): Boolean =
    value.codePointCount(0, value.length) in 6..64 && value.toByteArray(Charsets.UTF_8).size <= 72

/** Registration is a separate verified operation; password login never invokes it implicitly. */
internal fun PasswordLoginRequest.verifiedRegistration(code: String): PasswordRegisterRequest {
    require(Regex("^[0-9]{6}$").matches(code))
    require(validLoginPassword(password))
    return PasswordRegisterRequest(phone, password, device, userAgreementVersion, privacyPolicyVersion, clientVersion, code)
}

internal sealed interface PasswordLoginResult {
    data class Authenticated(val session: AuthSession) : PasswordLoginResult
    data object VerificationRequired : PasswordLoginResult
}

internal suspend fun ApiService.loginPasswordOrVerify(request: PasswordLoginRequest): PasswordLoginResult =
    try {
        PasswordLoginResult.Authenticated(passwordLogin(request))
    } catch (error: Exception) {
        if (ApiErrorMapper.reason(error) != "AUTH_PASSWORD_UNSET") throw error
        PasswordLoginResult.VerificationRequired
    }
