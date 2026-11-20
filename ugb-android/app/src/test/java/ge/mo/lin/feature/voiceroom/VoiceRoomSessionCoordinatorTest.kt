package ge.mo.lin.feature.voiceroom

import ge.mo.lin.common.data.PartyRoomRepository
import ge.mo.lin.common.network.ApiService
import ge.mo.lin.common.network.TokenAuthenticator
import ge.mo.lin.common.network.AuthInterceptor
import ge.mo.lin.common.network.TokenPair
import ge.mo.lin.common.network.TokenStore
import ge.mo.lin.common.realtime.RealtimeCredential
import ge.mo.lin.common.realtime.RealtimeGateway
import ge.mo.lin.common.realtime.RealtimeLoginException
import kotlinx.coroutines.async
import kotlinx.coroutines.awaitAll
import kotlinx.coroutines.runBlocking
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import retrofit2.Retrofit
import com.jakewharton.retrofit2.converter.kotlinx.serialization.asConverterFactory
import kotlinx.serialization.json.Json
import java.util.concurrent.TimeUnit

private class FakeRealtimeGateway(private val failLogin: Boolean = false) : RealtimeGateway {
    override val isLoggedIn: Boolean = false
    var logins = 0
        private set

    override suspend fun login(credential: RealtimeCredential) {
        logins++
        if (failLogin) throw RealtimeLoginException(700, "login rejected")
    }

    override suspend fun logout() = Unit
}

private class FakeTokenStore : TokenStore {
    override var accessToken = "token-1"
    override var refreshToken = "refresh-1"
    var cleared = false
        private set

    override fun clear() {
        cleared = true
    }
}

class VoiceRoomSessionCoordinatorTest {
    private lateinit var server: MockWebServer

    @Before
    fun setUp() {
        server = MockWebServer()
        server.start()
    }

    @After
    fun tearDown() {
        server.shutdown()
    }

    private fun api(): ApiService {
        val json = Json { ignoreUnknownKeys = true; explicitNulls = false }
        return Retrofit.Builder().baseUrl(server.url("/"))
            .addConverterFactory(json.asConverterFactory("application/json".toMediaType()))
            .build()
            .create(ApiService::class.java)
    }

    private fun enqueueJson(status: Int, body: String) {
        server.enqueue(MockResponse().setResponseCode(status).setBody(body))
    }

    private val joinEnvelope = """
        {"data":{"roomId":"9007199254740993","rtcRoomKey":"rtc-big","role":"MEMBER","memberId":"9007199254740999",
        "memberStatus":"ACTIVE","roomStatus":"OPEN","revision":3,"joinedAt":"2026-09-16T08:00:00Z"},
        "meta":{"requestId":"req-join","timestamp":"2026-09-16T08:00:00Z"}}
    """.trimIndent()
    private val leaveEnvelope = """
        {"data":{"roomId":"9007199254740993","rtcRoomKey":"rtc-big","memberStatus":"LEFT","roomStatus":"OPEN","revision":4},
        "meta":{"requestId":"req-leave","timestamp":"2026-09-16T08:00:01Z"}}
    """.trimIndent()
    private val credentialError = """
        {"error":{"code":"IM_VENDOR_CONFIG_MISSING","message":"语音服务暂未配置","requestId":"req-cred"}}
    """.trimIndent()

    @Test
    fun privateRoomOnlyRetriesWhenCallerSubmitsPasswordThenKeepsNormalExit() = runBlocking {
        val denied = """{"error":{"code":"PARTY_ROOM_FORBIDDEN","message":"房间密码错误"}}"""
        enqueueJson(403, denied)
        enqueueJson(403, denied)
        enqueueJson(200, joinEnvelope)
        enqueueJson(200, leaveEnvelope)
        val realtime = FakeRealtimeGateway()
        var credentials = 0
        val coordinator = VoiceRoomSessionCoordinator(
            repository = PartyRoomRepository(api()),
            realtime = realtime,
            credentials = { credentials++; RealtimeCredential(1, "u", "sig") },
        )

        val challenge = coordinator.enter("9007199254740993", "")
        assertTrue(challenge is VoiceRoomSessionCoordinator.EnterResult.PasswordRequired)
        assertNull(coordinator.activeRoomId)
        assertEquals(0, credentials)
        assertEquals("{}", server.takeRequest(1, TimeUnit.SECONDS)?.body?.readUtf8())
        // Waiting/cancelling the prompt causes no automatic JOIN, leave or login.
        assertNull(server.takeRequest(100, TimeUnit.MILLISECONDS))
        assertEquals(1, server.requestCount)

        assertTrue(coordinator.enter("9007199254740993", "", "wrong") is VoiceRoomSessionCoordinator.EnterResult.PasswordRequired)
        assertNull(coordinator.activeRoomId)
        assertEquals("""{"password":"wrong"}""", server.takeRequest(1, TimeUnit.SECONDS)?.body?.readUtf8())
        assertNull(server.takeRequest(100, TimeUnit.MILLISECONDS))
        assertEquals(0, realtime.logins)

        assertTrue(coordinator.enter("9007199254740993", "", "correct password") is VoiceRoomSessionCoordinator.EnterResult.Ready)
        assertEquals("""{"password":"correct password"}""", server.takeRequest(1, TimeUnit.SECONDS)?.body?.readUtf8())
        assertEquals(1, credentials)
        // The current room is reused without retaining or resending its password.
        assertTrue(coordinator.enter("9007199254740993", "") is VoiceRoomSessionCoordinator.EnterResult.Ready)
        assertEquals(3, server.requestCount)
        coordinator.exit()
        coordinator.exit()
        assertEquals("/api/party/rooms/9007199254740993/leave", server.takeRequest(1, TimeUnit.SECONDS)?.path)
        assertEquals(4, server.requestCount)
    }

    @Test
    fun deniedPrivateSwitchDoesNotReplaceOrLeaveExistingRoom() = runBlocking {
        enqueueJson(200, joinEnvelope)
        enqueueJson(403, """{"error":{"code":"PARTY_ROOM_FORBIDDEN","message":"房间密码错误"}}""")
        val coordinator = VoiceRoomSessionCoordinator(
            repository = PartyRoomRepository(api()),
            realtime = FakeRealtimeGateway(),
            credentials = { RealtimeCredential(1, "u", "sig") },
        )
        coordinator.enter("9007199254740993", "")
        assertTrue(coordinator.enter("9007199254740994", "", "wrong") is VoiceRoomSessionCoordinator.EnterResult.PasswordRequired)
        assertEquals("9007199254740993", coordinator.activeRoomId)
        assertEquals(2, server.requestCount)
        assertEquals("/api/party/rooms/9007199254740993/join", server.takeRequest(1, TimeUnit.SECONDS)?.path)
        assertEquals("/api/party/rooms/9007199254740994/join", server.takeRequest(1, TimeUnit.SECONDS)?.path)
        assertNull(server.takeRequest(100, TimeUnit.MILLISECONDS))
    }

    @Test
    fun successfulSwitchJoinsNewRoomBeforeLeavingPreviousRoom() = runBlocking {
        enqueueJson(200, joinEnvelope)
        enqueueJson(200, joinEnvelope.replace("9007199254740993", "9007199254740994"))
        enqueueJson(200, leaveEnvelope)
        val coordinator = VoiceRoomSessionCoordinator(
            repository = PartyRoomRepository(api()),
            realtime = FakeRealtimeGateway(),
            credentials = { RealtimeCredential(1, "u", "sig") },
        )
        coordinator.enter("9007199254740993", "")
        assertTrue(coordinator.enter("9007199254740994", "") is VoiceRoomSessionCoordinator.EnterResult.Ready)
        assertEquals("9007199254740994", coordinator.activeRoomId)
        assertEquals("/api/party/rooms/9007199254740993/join", server.takeRequest(1, TimeUnit.SECONDS)?.path)
        assertEquals("/api/party/rooms/9007199254740994/join", server.takeRequest(1, TimeUnit.SECONDS)?.path)
        assertEquals("/api/party/rooms/9007199254740993/leave", server.takeRequest(1, TimeUnit.SECONDS)?.path)
        assertEquals(3, server.requestCount)
    }

    @Test
    fun unrelatedForbiddenDoesNotPromptForRoomPassword() = runBlocking {
        enqueueJson(403, """{"error":{"code":"OTHER_FORBIDDEN","message":"无权操作"}}""")
        val coordinator = VoiceRoomSessionCoordinator(
            repository = PartyRoomRepository(api()),
            realtime = FakeRealtimeGateway(),
            credentials = { error("must not fetch credentials") },
        )
        assertTrue(coordinator.enter("9007199254740993", "") is VoiceRoomSessionCoordinator.EnterResult.Failed)
        assertNull(coordinator.activeRoomId)
        assertEquals(1, server.requestCount)
    }

    @Test
    fun enterJoinsWithEnvelopeAndKeepsBigIdentifierStrings() = runBlocking {
        enqueueJson(200, joinEnvelope)
        val coordinator = VoiceRoomSessionCoordinator(
            repository = PartyRoomRepository(api()),
            realtime = FakeRealtimeGateway(),
            credentials = { RealtimeCredential(1, "9007199254740999", "sig") },
        )

        val result = coordinator.enter("9007199254740993", "测试房")

        assertTrue(result is VoiceRoomSessionCoordinator.EnterResult.Ready)
        val snapshot = (result as VoiceRoomSessionCoordinator.EnterResult.Ready).snapshot
        assertEquals("9007199254740993", snapshot.roomId)
        assertEquals("9007199254740999", snapshot.memberId)
        assertEquals("MEMBER", snapshot.role)
        val recorded = server.takeRequest()
        assertEquals("/api/party/rooms/9007199254740993/join", recorded.path)
        assertEquals("{}", recorded.body.readUtf8())
    }

    @Test
    fun missingVoiceCredentialsKeepBusinessSessionWithoutOpeningRealtimeOrLeaving() = runBlocking {
        enqueueJson(200, joinEnvelope)
        enqueueJson(503, credentialError)
        enqueueJson(200, leaveEnvelope)
        val realtime = FakeRealtimeGateway()
        var opens = 0
        val coordinator = VoiceRoomSessionCoordinator(
            repository = PartyRoomRepository(api()),
            realtime = realtime,
            credentials = { api().imCredential().let { credential ->
                check(credential.configured && credential.userSig.isNotBlank()) { "语音服务暂未配置" }
                RealtimeCredential(credential.sdkAppId.toInt(), credential.userId, credential.userSig)
            } },
        )
        coordinator.opener = VoiceRoomOpener { _, _ -> opens++ }

        val result = coordinator.enter("9007199254740993", "测试房")

        assertTrue(result is VoiceRoomSessionCoordinator.EnterResult.Ready)
        assertEquals("9007199254740993", (result as VoiceRoomSessionCoordinator.EnterResult.Ready).snapshot.roomId)
        assertEquals("9007199254740993", coordinator.activeRoomId)
        assertEquals(0, realtime.logins)
        assertEquals(0, opens)
        assertEquals("/api/party/rooms/9007199254740993/join", server.takeRequest(1, TimeUnit.SECONDS)?.path)
        assertEquals("/api/integrations/im/usersig", server.takeRequest(1, TimeUnit.SECONDS)?.path)
        assertEquals(2, server.requestCount)
        assertNull(server.takeRequest(100, TimeUnit.MILLISECONDS))
    }

    @Test
    fun failedTencentLoginKeepsBusinessSessionWithoutOpeningRealtimeOrLeaving() = runBlocking {
        enqueueJson(200, joinEnvelope)
        enqueueJson(200, leaveEnvelope)
        val realtime = FakeRealtimeGateway(failLogin = true)
        var opens = 0
        val coordinator = VoiceRoomSessionCoordinator(
            repository = PartyRoomRepository(api()),
            realtime = realtime,
            credentials = { RealtimeCredential(1, "9007199254740999", "sig") },
        )
        coordinator.opener = VoiceRoomOpener { _, _ -> opens++ }

        val result = coordinator.enter("9007199254740993", "测试房")

        assertTrue(result is VoiceRoomSessionCoordinator.EnterResult.Ready)
        assertEquals("9007199254740993", (result as VoiceRoomSessionCoordinator.EnterResult.Ready).snapshot.roomId)
        assertEquals("9007199254740993", coordinator.activeRoomId)
        assertEquals(1, realtime.logins)
        assertEquals(0, opens)
        assertEquals("/api/party/rooms/9007199254740993/join", server.takeRequest(1, TimeUnit.SECONDS)?.path)
        assertEquals(1, server.requestCount)
        assertNull(server.takeRequest(100, TimeUnit.MILLISECONDS))
    }

    @Test
    fun joinFailureReturnsFailedWithoutCompensation() = runBlocking {
        enqueueJson(404, """{"error":{"code":"PARTY_ROOM_NOT_FOUND","message":"派对房间不存在","requestId":"req-404"}}""")
        val coordinator = VoiceRoomSessionCoordinator(
            repository = PartyRoomRepository(api()),
            realtime = FakeRealtimeGateway(),
            credentials = { RealtimeCredential(1, "u", "sig") },
        )

        val result = coordinator.enter("9007199254740993", "测试房")

        assertTrue(result is VoiceRoomSessionCoordinator.EnterResult.Failed)
        assertEquals("派对房间不存在", (result as VoiceRoomSessionCoordinator.EnterResult.Failed).message)
        assertEquals(1, server.requestCount)
    }

    @Test
    fun concurrentEntersShareASingleJoinRequest() = runBlocking {
        enqueueJson(200, joinEnvelope)
        val coordinator = VoiceRoomSessionCoordinator(
            repository = PartyRoomRepository(api()),
            realtime = FakeRealtimeGateway(),
            credentials = { RealtimeCredential(1, "9007199254740999", "sig") },
        )

        val results = (1..2).map {
            async { coordinator.enter("9007199254740993", "测试房") }
        }.awaitAll()

        assertTrue(results.all { it is VoiceRoomSessionCoordinator.EnterResult.Ready })
        assertEquals(1, server.requestCount)
    }

    @Test
    fun exitLeavesOnceAndStaysIdempotent() = runBlocking {
        enqueueJson(200, joinEnvelope)
        enqueueJson(200, leaveEnvelope)
        val coordinator = VoiceRoomSessionCoordinator(
            repository = PartyRoomRepository(api()),
            realtime = FakeRealtimeGateway(),
            credentials = { RealtimeCredential(1, "9007199254740999", "sig") },
        )
        coordinator.enter("9007199254740993", "测试房")

        coordinator.exit()
        coordinator.exit()

        assertEquals(2, server.requestCount)
        assertEquals("/api/party/rooms/9007199254740993/join", server.takeRequest().path)
        assertEquals("/api/party/rooms/9007199254740993/leave", server.takeRequest().path)
    }

    @Test
    fun unauthorizedJoinRefreshesTokenAndRetries() = runBlocking {
        val store = FakeTokenStore()
        server.enqueue(MockResponse().setResponseCode(401))
        server.enqueue(MockResponse().setResponseCode(200).setBody(joinEnvelope))
        var expired = false
        val client = OkHttpClient.Builder()
            .addInterceptor(AuthInterceptor(store))
            .authenticator(
                TokenAuthenticator(store, refreshToken = { TokenPair("token-2", "refresh-2") }, onSessionExpired = { expired = true })
            ).build()
        val json = Json { ignoreUnknownKeys = true; explicitNulls = false }
        val authenticatedApi = Retrofit.Builder().baseUrl(server.url("/"))
            .client(client)
            .addConverterFactory(json.asConverterFactory("application/json".toMediaType()))
            .build()
            .create(ApiService::class.java)

        val repository = PartyRoomRepository(authenticatedApi)
        val session = repository.join("9007199254740993")

        assertEquals("9007199254740993", session.roomId)
        assertEquals("token-2", store.accessToken)
        assertTrue(!expired)
        assertEquals(2, server.requestCount)
        server.takeRequest()
        val retried = server.takeRequest()
        assertTrue(retried.getHeader("Authorization").orEmpty().contains("token-2"))
    }

    @Test
    fun rejectedRefreshClearsStoreAndSurfacesSessionExpired() = runBlocking {
        val store = FakeTokenStore()
        server.enqueue(MockResponse().setResponseCode(401))
        var expired = false
        val client = OkHttpClient.Builder()
            .addInterceptor(AuthInterceptor(store))
            .authenticator(TokenAuthenticator(store, refreshToken = {
                throw retrofit2.HttpException(retrofit2.Response.error<TokenPair>(401,
                    okhttp3.ResponseBody.create("application/json".toMediaType(), "{}")))
            }, onSessionExpired = { expired = true }))
            .build()
        val json = Json { ignoreUnknownKeys = true; explicitNulls = false }
        val authenticatedApi = Retrofit.Builder().baseUrl(server.url("/"))
            .client(client)
            .addConverterFactory(json.asConverterFactory("application/json".toMediaType()))
            .build()
            .create(ApiService::class.java)

        val repository = PartyRoomRepository(authenticatedApi)
        val failed = runCatching { repository.join("9007199254740993") }

        assertTrue(failed.isFailure)
        assertTrue(store.cleared)
        assertTrue(expired)
    }

    @Test
    fun concurrentUnauthorizedCallsRefreshOnlyOnce() {
        val store = FakeTokenStore()
        var refreshCalls = 0
        val authenticator = TokenAuthenticator(
            store,
            refreshToken = { refreshCalls++; TokenPair("token-n", "refresh-n") },
            onSessionExpired = {},
        )
        val failedRequest = okhttp3.Request.Builder()
            .url("https://example.invalid/api/party/rooms/1")
            .header("Authorization", "Bearer token-1")
            .build()
        val failedResponse = okhttp3.Response.Builder()
            .code(401)
            .message("unauthorized")
            .request(failedRequest)
            .protocol(okhttp3.Protocol.HTTP_1_1)
            .build()

        // 并发 401 的两个调用串行进入单飞锁：第二个必须复用已轮换 token，
        // 不再触发第二次 refresh（复现生产假登出竞态的回归护栏）。
        val retry1 = authenticator.authenticate(null, failedResponse)
        val retry2 = authenticator.authenticate(null, failedResponse)

        org.junit.Assert.assertEquals(1, refreshCalls)
        org.junit.Assert.assertNotNull(retry1)
        org.junit.Assert.assertNotNull(retry2)
        org.junit.Assert.assertEquals("Bearer token-n", retry2?.header("Authorization"))
        assertEquals("token-n", store.accessToken)
    }
}
