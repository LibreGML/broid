package ge.mo.lin.feature.login

import okhttp3.MediaType.Companion.toMediaType
import okhttp3.ResponseBody.Companion.toResponseBody
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import retrofit2.HttpException
import retrofit2.Response

class PasswordErrorFeedbackTest {
    private fun failure(status: Int, reason: String) = HttpException(Response.error<Any>(status,
        """{"error":"$reason","message":"请求失败"}""".toResponseBody("application/json".toMediaType())))

    @Test fun onlyExplicitCredentialRejectionInPasswordModeShakes() {
        assertTrue(isRejectedPassword(LoginStage.PASSWORD, failure(400, "AUTH_PASSWORD_INVALID")))
        assertFalse(isRejectedPassword(LoginStage.CODE, failure(400, "AUTH_PASSWORD_INVALID")))
        assertFalse(isRejectedPassword(LoginStage.PASSWORD, failure(401, "UNAUTHORIZED")))
    }

    @Test fun networkRateLimitAndServerErrorsNeverShakePassword() {
        assertFalse(isRejectedPassword(LoginStage.PASSWORD, java.io.IOException("offline")))
        assertFalse(isRejectedPassword(LoginStage.PASSWORD, failure(429, "AUTH_PASSWORD_INVALID")))
        assertFalse(isRejectedPassword(LoginStage.PASSWORD, failure(503, "AUTH_PASSWORD_INVALID")))
    }
}
