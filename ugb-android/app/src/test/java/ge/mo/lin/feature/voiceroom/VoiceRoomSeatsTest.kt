package ge.mo.lin.feature.voiceroom

import ge.mo.lin.common.data.PartyRoomRepository
import ge.mo.lin.common.network.ApiService
import ge.mo.lin.common.network.PartySeatItem
import ge.mo.lin.common.network.PartySeatOccupant
import kotlinx.coroutines.runBlocking
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Assert.assertNull
import org.junit.Before
import org.junit.Test
import retrofit2.Retrofit
import com.jakewharton.retrofit2.converter.kotlinx.serialization.asConverterFactory
import kotlinx.serialization.json.Json

class VoiceRoomSeatsTest {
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

    private fun repository(): PartyRoomRepository {
        val json = Json { ignoreUnknownKeys = true; explicitNulls = false }
        val api = Retrofit.Builder().baseUrl(server.url("/"))
            .addConverterFactory(json.asConverterFactory("application/json".toMediaType()))
            .build()
            .create(ApiService::class.java)
        return PartyRoomRepository(api)
    }

    private fun enqueueJson(status: Int, body: String) {
        server.enqueue(MockResponse().setResponseCode(status).setBody(body))
    }

    @Test
    fun seatListKeepsBigIdentifiersAndOccupantSummary() = runBlocking {
        enqueueJson(
            200,
            """
            {"data":{"items":[
              {"id":"11","roomId":"9007199254740993","seatNo":1,"occupantMemberId":"9007199254740999",
               "occupant":{"id":"9007199254740994","nickname":"房主","avatarId":"9007199254740996"},
               "status":"OPEN","muted":true,"occupiedAt":"2026-09-16T08:00:00Z","updatedAt":"2026-09-16T08:00:00Z"},
              {"id":"12","roomId":"9007199254740993","seatNo":2,"occupantMemberId":null,"occupant":null,
               "status":"LOCKED","muted":false}
            ],"revision":9},"meta":{"requestId":"req-seats","timestamp":"2026-09-16T08:00:00Z"}}
            """.trimIndent()
        )
        val list = repository().seats("9007199254740993")

        assertEquals(2, list.items.size)
        assertEquals(9, list.revision)
        val occupied = list.items[0]
        assertEquals("9007199254740993", occupied.roomId)
        assertEquals("9007199254740999", occupied.occupantMemberId)
        assertEquals("房主", occupied.occupant?.nickname)
        assertEquals("9007199254740996", occupied.occupant?.avatarId)
        org.junit.Assert.assertTrue(occupied.muted)
        val locked = list.items[1]
        assertNull(locked.occupant)
        assertEquals("LOCKED", locked.status)
        assertEquals("/api/party/rooms/9007199254740993/seats", server.takeRequest().path)
    }

    @Test
    fun handListDecodesMembers() = runBlocking {
        enqueueJson(
            200,
            """
            {"data":{"items":[{"memberId":"9007199254740999","userId":"9007199254740995","nickname":"听众"}],"revision":4},
             "meta":{"requestId":"req-hands"}}
            """.trimIndent()
        )
        val list = repository().hands("9007199254740993")

        assertEquals(1, list.items.size)
        assertEquals("9007199254740999", list.items[0].memberId)
        assertEquals("听众", list.items[0].nickname)
        assertEquals("/api/party/rooms/9007199254740993/hands", server.takeRequest().path)
    }

    @Test
    fun seatStateMappingFollowsTheAuthoritativeTable() {
        val render = VoiceRoomSeatRender
        val base = PartySeatItem(id = "1", roomId = "r", seatNo = 1)

        assertEquals(VoiceRoomSeatState.INIT, render.state(base))
        assertEquals(VoiceRoomSeatState.CLOSED, render.state(base.copy(status = "LOCKED")))
        assertEquals(
            VoiceRoomSeatState.ON,
            render.state(base.copy(occupantMemberId = "9", occupant = PartySeatOccupant("9", "n"))),
        )
        assertEquals(
            VoiceRoomSeatState.AUDIO_MUTED,
            render.state(
                base.copy(
                    occupantMemberId = "9",
                    occupant = PartySeatOccupant("9", "n"),
                    muted = true,
                )
            ),
        )
        // Empty-but-locked stays CLOSED regardless of occupancy fields.
        assertEquals(VoiceRoomSeatState.CLOSED, render.state(base.copy(status = "LOCKED", occupantMemberId = null)))
    }

    @Test
    fun eventFeedPassesCursorAndDecodesChineseSystemMessages() = runBlocking {
        enqueueJson(
            200,
            """
            {"data":{"items":[
              {"id":"5","action":"MEMBER_JOINED","text":"听众 进入房间","createdAt":"2026-09-16T08:00:00Z"},
              {"id":"6","action":"SEAT_ASSIGNED","text":"听众 上到了 1 号麦位","createdAt":"2026-09-16T08:00:05Z"}
            ],"revision":6},"meta":{"requestId":"req-events"}}
            """.trimIndent()
        )
        val list = repository().events("9007199254740993", afterId = "4")

        assertEquals(2, list.items.size)
        assertEquals("听众 进入房间", list.items[0].text)
        assertEquals("MEMBER_JOINED", list.items[0].action)
        assertEquals(6, list.revision)
        val request = server.takeRequest()
        assertEquals("/api/party/rooms/9007199254740993/events?afterId=4&limit=30", request.path)
    }

    @Test
    fun settingsPatchPostsBaseRevisionAndFields() = runBlocking {
        enqueueJson(
            200,
            """
            {"data":{"id":"9007199254740993","ownerUserId":"9007199254740994","title":"新标题","category":"CITY_WALK","revision":7,
                     "owner":{"id":"9007199254740994","nickname":"房主"}},
             "meta":{"requestId":"req-settings"}}
            """.trimIndent()
        )
        val room = repository().updateSettings(
            "9007199254740993",
            ge.mo.lin.common.network.PartyRoomSettingsRequest(
                baseRevision = 6, title = "新标题", visibility = "PRIVATE", password = "pw", capacity = 20,
            )
        )
        assertEquals("新标题", room.title)
        val request = server.takeRequest()
        assertEquals("PATCH", request.method)
        assertEquals("/api/party/rooms/9007199254740993/settings", request.path)
        val body = request.body.readUtf8()
        assertTrue(body.contains("\"baseRevision\":6"))
        assertTrue(body.contains("\"title\":\"新标题\""))
        assertTrue(body.contains("\"visibility\":\"PRIVATE\""))
        assertTrue(body.contains("\"password\":\"pw\""))
        assertTrue(body.contains("\"capacity\":20"))
    }

    @Test
    fun seatActionsHitTheDocumentedPathsWithExactBodies() = runBlocking {
        val repo = repository()
        val seatEnvelope = """{"data":{"id":"3","roomId":"9007199254740993","seatNo":2},"meta":{"requestId":"r"}}"""
        val flagsEnvelope = """{"data":{"roomId":"9007199254740993","memberId":"5","handRaised":true},"meta":{"requestId":"r"}}"""

        enqueueJson(200, seatEnvelope)
        repo.applySeat("9007199254740993", 2)
        server.takeRequest().let { request ->
            assertEquals("/api/party/rooms/9007199254740993/seats/2/apply", request.path)
            assertEquals(0L, request.bodySize)
        }

        enqueueJson(200, seatEnvelope)
        repo.muteSeat("9007199254740993", 2, true)
        assertEquals("""{"muted":true}""", server.takeRequest().body.readUtf8())

        enqueueJson(200, seatEnvelope)
        repo.lockSeat("9007199254740993", 2, false)
        assertEquals("""{"locked":false}""", server.takeRequest().body.readUtf8())

        enqueueJson(200, seatEnvelope)
        repo.approveHand("9007199254740993", "9007199254740999", 2)
        server.takeRequest().let { request ->
            assertEquals("/api/party/rooms/9007199254740993/hands/9007199254740999/approve", request.path)
            assertEquals("""{"seatNo":2}""", request.body.readUtf8())
        }

        enqueueJson(200, flagsEnvelope)
        repo.raiseHand("9007199254740993")
        assertEquals("/api/party/rooms/9007199254740993/hands", server.takeRequest().path)

        enqueueJson(200, flagsEnvelope)
        repo.cancelHand("9007199254740993")
        val delete = server.takeRequest()
        assertEquals("DELETE", delete.method)
        assertEquals("/api/party/rooms/9007199254740993/hands", delete.path)

        enqueueJson(200, seatEnvelope)
        repo.kickSeat("9007199254740993", 3)
        assertEquals("/api/party/rooms/9007199254740993/seats/3/kick", server.takeRequest().path)
    }
}
