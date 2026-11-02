package ge.mo.lin.feature.voiceroom

import ge.mo.lin.common.data.GiftRepository
import ge.mo.lin.common.network.ApiService
import kotlinx.coroutines.runBlocking
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import retrofit2.Retrofit
import com.jakewharton.retrofit2.converter.kotlinx.serialization.asConverterFactory
import kotlinx.serialization.json.Json

class GiftRepositoryTest {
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

    private fun repository(): GiftRepository {
        val json = Json { ignoreUnknownKeys = true; explicitNulls = false }
        val api = Retrofit.Builder().baseUrl(server.url("/"))
            .addConverterFactory(json.asConverterFactory("application/json".toMediaType()))
            .build()
            .create(ApiService::class.java)
        return GiftRepository(api)
    }

    @Test
    fun giftListDecodesBareArrayWithDiamondPrices() = runBlocking {
        server.enqueue(
            MockResponse().setResponseCode(200).setBody(
                """
                {"data":[{"id":"1","giftCode":"rose","name":"玫瑰","priceDiamond":1},
                         {"id":"4","giftCode":"rocket","name":"火箭","priceDiamond":100}],
                 "meta":{"requestId":"req-list"}}
                """.trimIndent()
            )
        )
        val gifts = repository().giftList()

        assertEquals(2, gifts.size)
        assertEquals("玫瑰", gifts[0].name)
        assertEquals(100, gifts[1].priceDiamond)
        assertEquals("/api/ugb/gift/list", server.takeRequest().path)
    }

    @Test
    fun sendGiftPostsIdempotentRequestAndReturnsBalance() = runBlocking {
        server.enqueue(
            MockResponse().setResponseCode(200).setBody(
                """
                {"data":{"recordNo":"uuid-1","balanceDiamond":280,"giftName":"爱心","giftCount":2,"totalDiamond":20},
                 "meta":{"requestId":"req-send"}}
                """.trimIndent()
            )
        )
        val result = repository().sendGift("9007199254740993", "2", count = 2, requestId = "uuid-1")

        assertEquals(280, result.balanceDiamond)
        assertEquals(20, result.totalDiamond)
        val request = server.takeRequest()
        assertEquals("/api/ugb/gift/send", request.path)
        val body = request.body.readUtf8()
        assertTrue(body.contains("\"roomId\":\"9007199254740993\""))
        assertTrue(body.contains("\"giftId\":\"2\""))
        assertTrue(body.contains("\"count\":2"))
        assertTrue(body.contains("\"requestId\":\"uuid-1\""))
    }
}
