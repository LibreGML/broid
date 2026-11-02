package ge.mo.lin.feature.login

import com.jakewharton.retrofit2.converter.kotlinx.serialization.asConverterFactory
import ge.mo.lin.common.network.ApiService
import ge.mo.lin.common.network.PasswordLoginRequest
import kotlinx.coroutines.runBlocking
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonPrimitive
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import org.junit.Assert.*
import org.junit.Test
import retrofit2.Retrofit
import java.util.concurrent.TimeUnit

class PasswordRegistrationTest {
    private fun request(password: String = " pass word ") = PasswordLoginRequest("13800138000", password, "test-device", "1", "1", "1")

    @Test fun unsetPasswordStopsAtVerificationAndRegistrationSendsCodeWithoutNormalizingPassword() = runBlocking {
        val server = MockWebServer()
        server.start()
        try {
            val json = Json { ignoreUnknownKeys = true }
            val api = Retrofit.Builder().baseUrl(server.url("/"))
                .addConverterFactory(json.asConverterFactory("application/json".toMediaType())).build().create(ApiService::class.java)
            server.enqueue(MockResponse().setResponseCode(400).setBody("""{"error":{"code":"AUTH_PASSWORD_UNSET","message":"verify first"}}"""))
            val input = request()
            assertEquals(PasswordLoginResult.VerificationRequired, api.loginPasswordOrVerify(input))
            assertEquals(1, server.requestCount)
            assertEquals("/api/auth/password/login", server.takeRequest(1, TimeUnit.SECONDS)?.path)
            assertNull(server.takeRequest(100, TimeUnit.MILLISECONDS))

            server.enqueue(MockResponse().setBody("""{"accessToken":"a","refreshToken":"r","expiresIn":3600,"user":{"id":"9007199254740993","nickname":"test","role":"USER"}}"""))
            val session = api.passwordRegister(input.verifiedRegistration("123456"))
            assertEquals("9007199254740993", session.user.id)
            val registered = requireNotNull(server.takeRequest(1, TimeUnit.SECONDS))
            assertEquals("/api/auth/password/register", registered.path)
            val payload = json.parseToJsonElement(registered.body.readUtf8()).jsonObject
            assertEquals("123456", payload.getValue("code").jsonPrimitive.content)
            assertEquals(input.password, payload.getValue("password").jsonPrimitive.content)
        } finally { server.shutdown() }
    }

    @Test fun invalidOrMissingCodeCannotCreateRegistrationPayload() {
        for (code in listOf("", "12345", "1234567", "１２３４５６", "abcdef")) {
            assertTrue(runCatching { request().verifiedRegistration(code) }.isFailure)
        }
    }

    @Test fun passwordLimitsCountUnicodeCharactersAndUtf8BytesWithoutTrimming() {
        assertTrue(validLoginPassword(" pass "))
        assertFalse(validLoginPassword("12345"))
        assertTrue(validLoginPassword("a".repeat(64)))
        assertFalse(validLoginPassword("a".repeat(65)))
        assertTrue(validLoginPassword("密".repeat(24)))
        assertFalse(validLoginPassword("密".repeat(25)))
        assertTrue(validLoginPassword("😀".repeat(6)))
        assertFalse(validLoginPassword("😀".repeat(19)))
    }
}
