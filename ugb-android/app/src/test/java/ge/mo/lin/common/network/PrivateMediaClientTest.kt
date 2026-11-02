package ge.mo.lin.common.network

import ge.mo.lin.common.security.PrivateMediaPolicy
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import okhttp3.tls.HandshakeCertificates
import okhttp3.tls.HeldCertificate
import org.junit.Assert.*
import org.junit.Test
import java.io.IOException
import java.util.concurrent.atomic.AtomicInteger

class PrivateMediaClientTest {
    private class Tokens : TokenStore {
        override var accessToken = "isolated-old-access"
        override var refreshToken = "isolated-refresh"
        override fun clear() { accessToken = ""; refreshToken = "" }
    }
    @Test fun authenticatedMediaRefreshesOnceWithoutPublicFallback() {
        val cert = HeldCertificate.Builder().addSubjectAlternativeName("localhost").addSubjectAlternativeName("127.0.0.1").build()
        val serverKeys = HandshakeCertificates.Builder().heldCertificate(cert).build()
        val trust = HandshakeCertificates.Builder().addTrustedCertificate(cert.certificate).build()
        MockWebServer().use { server ->
            server.useHttps(serverKeys.sslSocketFactory(), false); server.start()
            val tokens = Tokens(); val refreshes = AtomicInteger()
            val auth = TokenAuthenticator(tokens, { refreshes.incrementAndGet(); TokenPair("isolated-new-access", "isolated-new-refresh") }, {})
            val policy = PrivateMediaPolicy(server.url("/ugb-api/").toString())
            val client = OkHttpClient.Builder().sslSocketFactory(trust.sslSocketFactory(), trust.trustManager)
                .privateMediaAccess(policy, tokens, auth).build()
            server.enqueue(MockResponse().setResponseCode(401))
            server.enqueue(MockResponse().setBody("normal media"))
            val url = server.url("/ugb-api/api/ugb/media/file/chat_voice/a.m4a")
            client.newCall(Request.Builder().url(url).build()).execute().use { assertEquals(200, it.code) }
            assertEquals(1, refreshes.get())
            assertEquals("/ugb-api/api/ugb/media/private/chat_voice/a.m4a", server.takeRequest().path)
            assertEquals("Bearer isolated-new-access", server.takeRequest().getHeader("Authorization"))
            server.enqueue(MockResponse().setResponseCode(404))
            client.newCall(Request.Builder().url(url).build()).execute().use { assertEquals(404, it.code) }
            assertEquals(3, server.requestCount)
        }
    }
    @Test fun publicImageDoesNotReceiveTokenOrRefreshAndPrivateRedirectIsRejected() {
        val cert = HeldCertificate.Builder().addSubjectAlternativeName("localhost").addSubjectAlternativeName("127.0.0.1").build()
        val serverKeys = HandshakeCertificates.Builder().heldCertificate(cert).build()
        val trust = HandshakeCertificates.Builder().addTrustedCertificate(cert.certificate).build()
        MockWebServer().use { server ->
            server.useHttps(serverKeys.sslSocketFactory(), false); server.start()
            val refreshed = AtomicInteger()
            val client = OkHttpClient.Builder().sslSocketFactory(trust.sslSocketFactory(), trust.trustManager)
                .privateMediaAccess(PrivateMediaPolicy(server.url("/ugb-api/").toString()), Tokens(), okhttp3.Authenticator { _, _ -> refreshed.incrementAndGet(); null }).build()
            server.enqueue(MockResponse().setResponseCode(401))
            client.newCall(Request.Builder().url(server.url("/public-avatar.png")).build()).execute().close()
            assertNull(server.takeRequest().getHeader("Authorization")); assertEquals(0, refreshed.get())
            server.enqueue(MockResponse().setResponseCode(302).setHeader("Location", server.url("/public-avatar.png")))
            assertThrows(IOException::class.java) { client.newCall(Request.Builder().url(server.url("/ugb-api/api/ugb/media/file/chat_image/a.png")).build()).execute().close() }
            assertEquals(2, server.requestCount)
        }
    }
}
