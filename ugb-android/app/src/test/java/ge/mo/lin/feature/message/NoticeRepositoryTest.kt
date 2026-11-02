package ge.mo.lin.feature.message

import ge.mo.lin.common.data.NoticeRepository
import ge.mo.lin.common.network.ApiService
import kotlinx.coroutines.runBlocking
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Before
import org.junit.Test
import retrofit2.Retrofit
import com.jakewharton.retrofit2.converter.kotlinx.serialization.asConverterFactory
import kotlinx.serialization.json.Json

class NoticeRepositoryTest {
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

    private fun repository(): NoticeRepository {
        val json = Json { ignoreUnknownKeys = true; explicitNulls = false }
        val api = Retrofit.Builder().baseUrl(server.url("/"))
            .addConverterFactory(json.asConverterFactory("application/json".toMediaType()))
            .build()
            .create(ApiService::class.java)
        return NoticeRepository(api)
    }

    @Test
    fun noticeListDecodesEnvelopeWithPagination() = runBlocking {
        server.enqueue(
            MockResponse().setResponseCode(200).setBody(
                """
                {"data":{"items":[
                  {"id":"2","title":"维护公告","content":"今晚维护","noticeType":"SYSTEM","publishAt":"2026-09-17T08:00:00Z"},
                  {"id":"1","title":"上新公告","content":"新功能上线","noticeType":"SYSTEM"}
                ],"total":2,"page":1,"limit":20},
                 "meta":{"requestId":"req-notice"}}
                """.trimIndent()
            )
        )
        val list = repository().notices(page = 1, limit = 20)

        assertEquals(2, list.items.size)
        assertEquals(2, list.total)
        assertEquals("维护公告", list.items[0].title)
        assertEquals("SYSTEM", list.items[0].noticeType)
        val request = server.takeRequest()
        assertEquals("/api/ugb/notice/list?page=1&limit=20", request.path)
    }
}
