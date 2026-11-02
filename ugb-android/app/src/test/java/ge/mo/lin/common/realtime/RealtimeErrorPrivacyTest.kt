package ge.mo.lin.common.realtime

import ge.mo.lin.common.network.ApiErrorMapper
import kotlinx.serialization.SerializationException
import org.junit.Assert.*
import org.junit.Test
import java.io.IOException

class RealtimeErrorPrivacyTest {
    private val secret = "private-test-signature-marker"

    @Test fun sdkErrorsKeepCodesAndRecoveryWithoutExposingVendorPayload() {
        val expired = TimSendException(-10001, "key is expired; UserSig=$secret")
        assertTrue(expired.needsFreshCredential)
        assertFalse(expired.toString().contains(secret))
        assertTrue(expired.message.orEmpty().contains("-10001"))
        val login = RealtimeLoginException(6206, "login failed: UserSig=$secret")
        assertFalse(login.toString().contains(secret))
        assertTrue(login.message.orEmpty().contains("6206"))
        assertFalse(ApiErrorMapper.message(login).contains(secret))
    }

    @Test fun decodingAndTransportPayloadsNeverBecomeUserMessages() {
        for (error in listOf(SerializationException("accessToken=$secret"), IOException("https://example.test/?token=$secret"))) {
            assertFalse(ApiErrorMapper.message(error).contains(secret))
            assertFalse(ApiErrorMapper.message(error).contains("example.test"))
            assertNull(ApiErrorMapper.reason(error))
        }
    }
}
