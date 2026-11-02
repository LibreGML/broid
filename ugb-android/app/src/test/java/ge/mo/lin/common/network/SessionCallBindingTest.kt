package ge.mo.lin.common.network

import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.withContext
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import org.junit.Assert.*
import org.junit.Test
import java.util.concurrent.CountDownLatch
import java.util.concurrent.Executors
import java.util.concurrent.TimeUnit

class SessionCallBindingTest {
    private class Tokens : TokenStore {
        @Volatile private var state = TokenSnapshot("actor-a-access", "actor-a-refresh", 1)
        override var accessToken: String
            get() = state.accessToken
            set(value) { state = state.copy(accessToken = value) }
        override var refreshToken: String
            get() = state.refreshToken
            set(value) { state = state.copy(refreshToken = value) }
        override fun snapshot() = state
        override fun clear() { state = TokenSnapshot("", "", state.generation + 1) }
        fun switchAccount() { state = TokenSnapshot("actor-b-access", "actor-b-refresh", state.generation + 1) }
    }
    private fun client(tokens: Tokens) = OkHttpClient.Builder()
        .addInterceptor(AuthInterceptor(tokens)).addNetworkInterceptor(SessionGenerationGuard(tokens))
        .callTimeout(10, TimeUnit.SECONDS).build()

    @Test fun queuedOldIntentCannotUseTheNewAccountsCredential() {
        MockWebServer().use { server ->
            server.start()
            val tokens = Tokens()
            val call = SessionBoundCallFactory(client(tokens), tokens).newCall(Request.Builder().url(server.url("/asset")).build())
            assertFalse(call.request().toString().contains("actor-a-access"))
            assertFalse(call.request().toString().contains("actor-a-refresh"))
            tokens.switchAccount()
            assertThrows(SessionChangedException::class.java) { call.execute().close() }
            assertEquals(0, server.requestCount)
            assertEquals("actor-b-access", tokens.accessToken)
        }
    }

    @Test fun sameFamilyRefreshUsesTheLatestTokenWithoutCancellingIntent() {
        MockWebServer().use { server ->
            server.start(); server.enqueue(MockResponse().setBody("ok"))
            val tokens = Tokens()
            val call = SessionBoundCallFactory(client(tokens), tokens).newCall(Request.Builder().url(server.url("/asset")).build())
            tokens.accessToken = "actor-a-rotated"
            call.execute().use { assertEquals("ok", it.body!!.string()) }
            assertEquals("Bearer actor-a-rotated", server.takeRequest().getHeader("Authorization"))
        }
    }

    @Test fun switchBetweenInterceptorsAndWireNeverSendsRequest() {
        MockWebServer().use { server ->
            server.start()
            val tokens = Tokens(); val entered = CountDownLatch(1); val release = CountDownLatch(1)
            val delayed = client(tokens).newBuilder().addInterceptor { chain ->
                entered.countDown(); check(release.await(10,TimeUnit.SECONDS)); chain.proceed(chain.request())
            }.build()
            val call = SessionBoundCallFactory(delayed,tokens).newCall(Request.Builder().url(server.url("/asset")).build())
            val executor = Executors.newSingleThreadExecutor()
            try {
                val result = executor.submit<Boolean> { try { call.execute().close(); false } catch (_: SessionChangedException) { true } }
                assertTrue(entered.await(10,TimeUnit.SECONDS)); tokens.switchAccount(); release.countDown()
                assertTrue(result.get(10,TimeUnit.SECONDS)); assertEquals(0,server.requestCount)
            } finally { release.countDown(); executor.shutdownNow() }
        }
    }

    @Test fun slowOldResponseCannotBeReadAfterAccountSwitch() {
        MockWebServer().use { server ->
            server.start(); server.enqueue(MockResponse().setBody("private response").setBodyDelay(300,TimeUnit.MILLISECONDS))
            val tokens = Tokens()
            val call = SessionBoundCallFactory(client(tokens),tokens).newCall(Request.Builder().url(server.url("/me")).build())
            call.execute().use { response ->
                tokens.switchAccount()
                assertThrows(SessionChangedException::class.java) { response.body!!.string() }
            }
            assertEquals("actor-b-access",tokens.accessToken)
        }
    }

    @Test fun assetIntentStaysBoundAcrossCoroutineSuspensionAndContextIsRestored() = runBlocking {
        MockWebServer().use { server ->
            server.start()
            val tokens = Tokens(); val factory = SessionBoundCallFactory(client(tokens),tokens)
            SessionIntent.run(tokens.snapshot()) {
                withContext(Dispatchers.Default) {
                    tokens.switchAccount()
                    val call = factory.newCall(Request.Builder().url(server.url("/asset")).build())
                    assertThrows(SessionChangedException::class.java) { call.execute().close() }
                }
            }
            assertNull(SessionIntent.current.get()); assertEquals(0,server.requestCount)
        }
    }

    @Test fun definitiveRefreshFailureRetainsExistingUnauthorizedContract() {
        MockWebServer().use { server ->
            server.start(); server.enqueue(MockResponse().setResponseCode(401))
            val tokens = Tokens().apply { refreshToken = "" }
            val auth = TokenAuthenticator(tokens, { null }, {})
            val factory = SessionBoundCallFactory(client(tokens).newBuilder().authenticator(auth).build(),tokens)
            factory.newCall(Request.Builder().url(server.url("/me")).build()).execute().use { assertEquals(401,it.code) }
            assertEquals("",tokens.accessToken)
        }
    }
}
