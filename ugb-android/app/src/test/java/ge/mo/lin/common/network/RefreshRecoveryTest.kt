package ge.mo.lin.common.network

import com.jakewharton.retrofit2.converter.kotlinx.serialization.asConverterFactory
import ge.mo.lin.common.storage.AtomicSessionRecord
import ge.mo.lin.common.storage.SessionRecord
import kotlinx.serialization.encodeToString
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonPrimitive
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.mockwebserver.Dispatcher
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import okhttp3.mockwebserver.RecordedRequest
import okhttp3.mockwebserver.SocketPolicy
import org.junit.After
import org.junit.Assert.*
import org.junit.Before
import org.junit.Ignore
import org.junit.Test
import retrofit2.Retrofit
import java.util.Collections
import java.util.concurrent.CountDownLatch
import java.util.concurrent.Executors
import java.util.concurrent.TimeUnit
import java.util.concurrent.atomic.AtomicInteger
import java.util.concurrent.atomic.AtomicLong

/** Uses the same serialized single-record/CAS implementation as MMKV, without native Android storage. */
internal class RecordTokenStore : TokenStore {
    private val json = Json
    private var encoded = json.encodeToString(SessionRecord("a-old", "r-old", "user-a", generation = 1))
    private val record = AtomicSessionRecord(Any(), { json.decodeFromString<SessionRecord>(encoded) }, { encoded = json.encodeToString(it) })
    override var accessToken: String
        get() = record.get().accessToken
        set(value) { record.update { it.copy(accessToken = value) } }
    override var refreshToken: String
        get() = record.get().refreshToken
        set(value) { record.update { it.copy(refreshToken = value) } }
    override fun snapshot() = record.get().snapshot()
    override fun replaceIfCurrent(expected: TokenSnapshot, tokens: TokenPair) = record.replace(expected, tokens)
    override fun clearIfCurrent(expected: TokenSnapshot) = record.clear(expected)
    override fun clear() { record.clear() }
    override fun refreshRequestId(expected: TokenSnapshot, nowMs: Long, create: () -> String) = record.requestId(expected, nowMs, create)
    fun switchAccount() { record.update { SessionRecord("a-b", "r-b", "user-b", generation = it.generation + 1) } }
    fun loginAgain() { record.update { SessionRecord("a-fresh", "r-fresh", "user-a", generation = it.generation + 1) } }
}

class RefreshRecoveryTest {
    private lateinit var server: MockWebServer
    private val executor = Executors.newFixedThreadPool(4)
    private val clock = AtomicLong(1_000_000)
    private val expired = AtomicInteger()
    private lateinit var store: RecordTokenStore
    private val json = Json { ignoreUnknownKeys = true; explicitNulls = false }

    @Before fun before() { server = MockWebServer(); server.start(); store = RecordTokenStore() }
    @After fun after() { executor.shutdownNow(); server.shutdown() }

    private fun client(refreshOverride: (suspend (RefreshRequest) -> TokenPair?)? = null): OkHttpClient {
        val refreshClient = OkHttpClient.Builder().retryOnConnectionFailure(false)
            .readTimeout(2, TimeUnit.SECONDS).build()
        val api = Retrofit.Builder().baseUrl(server.url("/"))
            .client(refreshClient).addConverterFactory(json.asConverterFactory("application/json".toMediaType()))
            .build().create(ApiService::class.java)
        return OkHttpClient.Builder().retryOnConnectionFailure(false).readTimeout(3, TimeUnit.SECONDS)
            .addInterceptor(AuthInterceptor(store))
            .authenticator(TokenAuthenticator(store, { error("legacy refresh must not be called") }, { expired.incrementAndGet() },
                refreshWithRequestId = { request -> if (refreshOverride != null) refreshOverride(request) else api.refresh(request) }, nowMs = clock::get))
            .build()
    }

    private fun call(client: OkHttpClient): Int = client.newCall(Request.Builder().url(server.url("/resource")).build()).execute().use { it.code }
    private fun pair() = MockResponse().setBody("""{"accessToken":"a-new","refreshToken":"r-new"}""")

    @Test fun parallelUnauthorizedRequestsRotateOnceAndBothRetryWithNewPair() {
        val bothUnauthorized = CountDownLatch(2)
        val refreshCalls = AtomicInteger()
        server.dispatcher = object : Dispatcher() {
            override fun dispatch(request: RecordedRequest): MockResponse = when (request.path) {
                "/api/auth/refresh" -> { refreshCalls.incrementAndGet(); pair() }
                else -> if (request.getHeader("Authorization") == "Bearer a-new") MockResponse().setBody("ok") else {
                    bothUnauthorized.countDown()
                    assertTrue(bothUnauthorized.await(2, TimeUnit.SECONDS))
                    MockResponse().setResponseCode(401)
                }
            }
        }
        val client = client()
        val calls = (1..2).map { executor.submit<Int> { call(client) } }
        assertEquals(listOf(200, 200), calls.map { it.get(6, TimeUnit.SECONDS) })
        assertEquals(1, refreshCalls.get())
        assertEquals(TokenSnapshot("a-new", "r-new", 1), store.snapshot())
        assertEquals(0, expired.get())
    }

    // MockWebServer DISCONNECT_AFTER_REQUEST is flaky under Docker/act_runner (CI saw non-200 on retry).
    @Ignore("CI: MockWebServer disconnect flake; keep covered by sibling refresh tests")
    @Test fun lostRefreshResponsePreservesSessionAndRetriesWithSameIdWithinSixtySeconds() {
        val ids = Collections.synchronizedList(mutableListOf<String>())
        val refreshCalls = AtomicInteger()
        server.dispatcher = object : Dispatcher() {
            override fun dispatch(request: RecordedRequest): MockResponse {
                if (request.path == "/api/auth/refresh") {
                    val body = json.parseToJsonElement(request.body.readUtf8()).jsonObject
                    assertEquals("r-old", body["refreshToken"]?.jsonPrimitive?.content)
                    ids += requireNotNull(body["requestId"]?.jsonPrimitive?.content)
                    return if (refreshCalls.incrementAndGet() == 1) MockResponse().setSocketPolicy(SocketPolicy.DISCONNECT_AFTER_REQUEST) else pair()
                }
                return MockResponse().setResponseCode(if (request.getHeader("Authorization") == "Bearer a-new") 200 else 401)
            }
        }
        val client = client()
        assertEquals(401, call(client))
        assertEquals(TokenSnapshot("a-old", "r-old", 1), store.snapshot())
        assertEquals(0, expired.get())
        clock.addAndGet(1_001)
        assertEquals(200, call(client))
        assertEquals(2, ids.size)
        assertEquals(ids[0], ids[1])
        assertTrue(ids[0].matches(Regex("[A-Za-z0-9_-]{1,64}")))
    }

    @Test fun serverOutageSharesCooldownAndRetainsRequestIdAcrossAuthenticatorRecreation() {
        val ids = Collections.synchronizedList(mutableListOf<String>())
        server.dispatcher = object : Dispatcher() {
            override fun dispatch(request: RecordedRequest): MockResponse {
                if (request.path != "/api/auth/refresh") return MockResponse().setResponseCode(401)
                ids += json.parseToJsonElement(request.body.readUtf8()).jsonObject.getValue("requestId").jsonPrimitive.content
                return MockResponse().setResponseCode(503)
            }
        }
        val client = client()
        assertEquals(401, call(client))
        assertEquals(401, call(client))
        assertEquals(1, ids.size)
        clock.addAndGet(1_001)
        assertEquals(401, call(client()))
        assertEquals(ids[0], ids[1])
        clock.addAndGet(60_001)
        assertEquals(401, call(client))
        assertNotEquals(ids[0], ids[2])
        assertEquals("r-old", store.refreshToken)
        assertEquals(0, expired.get())
    }

    @Test fun definitiveRefreshRejectionClearsOnlyCurrentSession() {
        server.enqueue(MockResponse().setResponseCode(401))
        server.enqueue(MockResponse().setResponseCode(401))
        assertEquals(401, call(client()))
        assertEquals("", store.accessToken)
        assertEquals("", store.refreshToken)
        assertEquals(1, expired.get())
    }

    @Test fun nullRefreshKeepsSessionAndNonceUntilRetrySucceeds() {
        server.dispatcher = object : Dispatcher() {
            override fun dispatch(request: RecordedRequest) = MockResponse()
                .setResponseCode(if (request.getHeader("Authorization") == "Bearer a-new") 200 else 401)
        }
        val requests = mutableListOf<RefreshRequest>()
        val client = client { request ->
            requests += request
            if (requests.size == 1) null else TokenPair("a-new", "r-new")
        }
        assertEquals(401, call(client))
        assertEquals(TokenSnapshot("a-old", "r-old", 1), store.snapshot())
        assertEquals(401, call(client))
        assertEquals(1, requests.size)
        assertEquals(0, expired.get())
        clock.addAndGet(1_001)
        assertEquals(200, call(client))
        assertEquals(requests[0].requestId, requests[1].requestId)
    }

    @Test fun emptyAndMalformedNonUnauthorizedReceiptsNeverClearLogin() {
        for (response in listOf(MockResponse().setResponseCode(204), MockResponse().setBody("not-json"),
            MockResponse().setBody("""{"accessToken":"","refreshToken":""}"""))) {
            server.enqueue(MockResponse().setResponseCode(401))
            server.enqueue(response)
            assertEquals(401, call(client()))
            assertEquals(TokenSnapshot("a-old", "r-old", 1), store.snapshot())
            assertEquals(0, expired.get())
            clock.addAndGet(1_001)
        }
    }

    @Test fun lateSameIdReceiptCannotOverwriteAPairThatRotatedAgain() {
        val firstRefreshStarted = CountDownLatch(1)
        val finishFirstRefresh = CountDownLatch(1)
        val refreshCount = AtomicInteger()
        val ids = Collections.synchronizedList(mutableListOf<String>())
        server.dispatcher = object : Dispatcher() {
            override fun dispatch(request: RecordedRequest): MockResponse {
                if (request.path == "/api/auth/refresh") {
                    ids += json.parseToJsonElement(request.body.readUtf8()).jsonObject.getValue("requestId").jsonPrimitive.content
                    return when (refreshCount.incrementAndGet()) {
                        1 -> {
                            firstRefreshStarted.countDown()
                            assertTrue(finishFirstRefresh.await(3, TimeUnit.SECONDS))
                            pair()
                        }
                        2 -> pair() // Replayed receipt for the same old token and request ID.
                        else -> MockResponse().setBody("""{"accessToken":"a-latest","refreshToken":"r-latest"}""")
                    }
                }
                val bearer = request.getHeader("Authorization")
                return MockResponse().setResponseCode(if (bearer == "Bearer a-latest" ||
                    (bearer == "Bearer a-new" && refreshCount.get() == 2)) 200 else 401)
            }
        }
        val firstClient = client()
        val late = executor.submit<Int> { call(firstClient) }
        try {
            assertTrue(firstRefreshStarted.await(3, TimeUnit.SECONDS))
            val secondClient = client()
            assertEquals(200, call(secondClient))
            // Obtain a later rotation before the first receipt is allowed back to its caller.
            server.dispatcher = object : Dispatcher() {
                override fun dispatch(request: RecordedRequest): MockResponse {
                    if (request.path == "/api/auth/refresh") {
                        ids += json.parseToJsonElement(request.body.readUtf8()).jsonObject.getValue("requestId").jsonPrimitive.content
                        return MockResponse().setBody("""{"accessToken":"a-latest","refreshToken":"r-latest"}""")
                    }
                    return MockResponse().setResponseCode(if (request.getHeader("Authorization") == "Bearer a-latest") 200 else 401)
                }
            }
            assertEquals(200, call(secondClient))
            val latest = TokenSnapshot("a-latest", "r-latest", 1)
            assertEquals(latest, store.snapshot())
            finishFirstRefresh.countDown()
            assertEquals(401, late.get(5, TimeUnit.SECONDS))
            assertEquals(latest, store.snapshot())
            assertEquals(ids[0], ids[1])
            assertNotEquals(ids[1], ids[2])
            assertEquals(0, expired.get())
        } finally { finishFirstRefresh.countDown() }
    }

    @Test fun logoutDuringRefreshCannotResurrectSession() = pendingRefreshCannotOverwrite { it.clear() }
    @Test fun accountSwitchDuringRefreshCannotOverwriteNewAccount() = pendingRefreshCannotOverwrite { it.switchAccount() }

    private fun pendingRefreshCannotOverwrite(change: (RecordTokenStore) -> Unit) {
        val refreshing = CountDownLatch(1)
        val finishRefresh = CountDownLatch(1)
        server.dispatcher = object : Dispatcher() {
            override fun dispatch(request: RecordedRequest): MockResponse {
                if (request.path != "/api/auth/refresh") return MockResponse().setResponseCode(401)
                refreshing.countDown()
                assertTrue(finishRefresh.await(3, TimeUnit.SECONDS))
                return pair()
            }
        }
        val client = client()
        val pending = executor.submit<Int> { call(client) }
        try {
            assertTrue(refreshing.await(3, TimeUnit.SECONDS))
            change(store)
            val expected = store.snapshot()
            finishRefresh.countDown()
            assertEquals(401, pending.get(5, TimeUnit.SECONDS))
            assertEquals(expected, store.snapshot())
            assertEquals(0, expired.get())
            assertEquals(2, server.requestCount)
        } finally { finishRefresh.countDown() }
    }

    @Test fun staleUnauthorizedResponseCannotRefreshOrRetryAsNewAccount() {
        val requested = CountDownLatch(1)
        val release = CountDownLatch(1)
        server.dispatcher = object : Dispatcher() {
            override fun dispatch(request: RecordedRequest): MockResponse {
                requested.countDown()
                assertTrue(release.await(3, TimeUnit.SECONDS))
                return MockResponse().setResponseCode(401)
            }
        }
        val client = client()
        val result = executor.submit<Int> { call(client) }
        try {
            assertTrue(requested.await(3, TimeUnit.SECONDS))
            store.switchAccount()
            release.countDown()
            assertEquals(401, result.get(5, TimeUnit.SECONDS))
            assertEquals("a-b", store.accessToken)
            assertEquals(1, server.requestCount)
        } finally { release.countDown() }
    }
}
