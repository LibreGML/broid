package ge.mo.lin.feature.trend

import okhttp3.OkHttpClient
import okhttp3.mockwebserver.Dispatcher
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import okhttp3.mockwebserver.RecordedRequest
import okhttp3.mockwebserver.SocketPolicy
import okio.Buffer
import org.junit.Assert.*
import org.junit.Test
import java.io.IOException
import java.util.concurrent.CountDownLatch
import java.util.concurrent.Executors
import java.util.concurrent.TimeUnit

class VideoByteRangesTest {
    private fun ranged(server: MockWebServer, data: ByteArray) {
        server.dispatcher = object : Dispatcher() {
            override fun dispatch(request: RecordedRequest): MockResponse {
                val match = Regex("bytes=(\\d+)-(\\d+)").matchEntire(request.getHeader("Range").orEmpty())!!
                val start = match.groupValues[1].toInt(); val end = match.groupValues[2].toInt()
                return MockResponse().setResponseCode(206).setHeader("Content-Range", "bytes $start-$end/${data.size}")
                    .setBody(Buffer().write(data, start, end - start + 1))
            }
        }
    }

    @Test fun seeksToTailAndCachesOnlyRequestedBlocks() = MockWebServer().use { server ->
        val data = ByteArray(5 * 65536 + 4096) { (it % 251).toByte() }
        ranged(server, data); server.start()
        VideoByteRanges(server.url("/video.mp4").toString(), OkHttpClient()).use { source ->
            assertEquals(data.size.toLong(), source.size())
            val actual = ByteArray(24)
            assertEquals(24, source.readAt(data.size - 24L, actual, 0, 24))
            assertArrayEquals(data.takeLast(24).toByteArray(), actual)
            assertEquals(24, source.readAt(data.size - 24L, actual, 0, 24))
            assertEquals(2, server.requestCount)
            assertEquals(-1, source.readAt(data.size.toLong(), actual, 0, 1))
            assertEquals("bytes=0-0", server.takeRequest().getHeader("Range"))
            assertEquals("bytes=327680-331775", server.takeRequest().getHeader("Range"))
        }
    }

    @Test fun refusesFullResponsesAndMismatchedRanges() {
        for (response in listOf(
            MockResponse().setResponseCode(200).setBody("not partial"),
            MockResponse().setResponseCode(206).setHeader("Content-Range", "bytes 1-1/80").setBody("x"),
            MockResponse().setResponseCode(206).setHeader("Content-Range", "bytes 0-0/80").setBody("xx"),
        )) MockWebServer().use { server ->
            server.enqueue(response); server.start()
            VideoByteRanges(server.url("/video.mp4").toString(), OkHttpClient()).use { source ->
                try { source.size(); fail("Invalid range accepted") } catch (_: IOException) { }
            }
        }
    }

    @Test fun enforcesByteBudgetAndClosedState() = MockWebServer().use { server ->
        ranged(server, ByteArray(80)); server.start()
        val source = VideoByteRanges(server.url("/video.mp4").toString(), OkHttpClient(), blockSize = 16, maxBytes = 33)
        val buffer = ByteArray(4)
        assertEquals(4, source.readAt(0, buffer, 0, 4))
        assertEquals(4, source.readAt(16, buffer, 0, 4))
        try { source.readAt(32, buffer, 0, 4); fail("Budget ignored") } catch (_: IOException) { }
        assertEquals(3, server.requestCount)
        source.close(); source.close()
        try { source.readAt(0, buffer, 0, 1); fail("Closed source readable") } catch (_: IOException) { }
    }

    @Test fun closeCancelsAnInFlightRead() = MockWebServer().use { server ->
        server.enqueue(MockResponse().setSocketPolicy(SocketPolicy.NO_RESPONSE)); server.start()
        val source = VideoByteRanges(server.url("/video.mp4").toString(), OkHttpClient())
        val executor = Executors.newSingleThreadExecutor()
        try {
            val result = executor.submit<Boolean> { try { source.size(); false } catch (_: IOException) { true } }
            assertNotNull(server.takeRequest(3, TimeUnit.SECONDS))
            source.close()
            assertTrue(result.get(3, TimeUnit.SECONDS))
        } finally { source.close(); executor.shutdownNow() }
    }
}
