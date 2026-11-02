package ge.mo.lin.feature.trend

import okhttp3.RequestBody.Companion.toRequestBody
import okhttp3.MediaType.Companion.toMediaType
import okio.Buffer
import okio.buffer
import org.junit.Assert.*
import org.junit.Test

class UploadProgressBodyTest {
    @Test fun reportsActualBytesWithoutChangingPayloadAndResetsOnReplay() {
        val payload = ByteArray(192 * 1024 + 11) { (it % 127).toByte() }
        val observed = mutableListOf<Float>()
        val body = UploadProgressBody(payload.toRequestBody("image/jpeg".toMediaType()), { observed.add(it) })
        repeat(2) {
            observed.clear()
            val sink = Buffer()
            body.writeTo(sink)
            assertArrayEquals(payload, sink.readByteArray())
            assertEquals(0f, observed.first(), 0f)
            assertEquals(1f, observed.last(), 0f)
            assertTrue(observed.zipWithNext().all { (before, after) -> after >= before })
            assertEquals(payload.size.toLong(), body.contentLength())
            assertEquals("image/jpeg", body.contentType().toString())
        }
    }
    @Test fun sixtyFourMiBStreamsInEightKiBChunksWithBoundedCallbacksOnEveryAttempt() {
        val length = 64L * 1024 * 1024
        val chunk = ByteArray(8192) { (it % 127).toByte() }
        val delegate = object : okhttp3.RequestBody() {
            override fun contentType() = "video/mp4".toMediaType()
            override fun contentLength() = length
            override fun writeTo(sink: okio.BufferedSink) {
                repeat((length / chunk.size).toInt()) { sink.write(chunk) }
            }
        }
        val observed = mutableListOf<Float>()
        val body = UploadProgressBody(delegate) { observed.add(it) }
        repeat(2) {
            observed.clear()
            var total = 0L
            val counting = object : okio.Sink {
                override fun write(source: Buffer, byteCount: Long) {
                    // The smaller payload test verifies byte identity; here stream/count the full
                    // maximum video twice without retaining 64 MiB or per-byte assertion overhead.
                    source.skip(byteCount)
                    total += byteCount
                }
                override fun flush() = Unit
                override fun close() = Unit
                override fun timeout() = okio.Timeout.NONE
            }
            val sink = counting.buffer()
            body.writeTo(sink)
            sink.flush()
            assertEquals(length, total)
            assertTrue("Only one callback per crossed integer percent", observed.size <= 101)
            assertEquals(0f, observed.first(), 0f)
            assertEquals(1f, observed.last(), 0f)
            assertTrue(observed.zipWithNext().all { (before, after) -> after > before })
        }
    }

    @Test fun unknownLengthDoesNotPretendToKnowAPercentage() {
        val observed = mutableListOf<Float>()
        val delegate = object : okhttp3.RequestBody() {
            override fun contentType() = "image/jpeg".toMediaType()
            override fun writeTo(sink: okio.BufferedSink) { sink.writeUtf8("unknown-size-stream") }
        }
        val sink = Buffer()
        UploadProgressBody(delegate) { observed.add(it) }.writeTo(sink)
        assertEquals("unknown-size-stream", sink.readUtf8())
        assertEquals(listOf(0f), observed)
    }

    @Test fun finalPercentWaitsForTheRealLastByteEvenAtTheMaximumVideoLength() {
        val length = 64L * 1024 * 1024
        val observed = mutableListOf<Float>()
        val delegate = object : okhttp3.RequestBody() {
            override fun contentType() = "video/mp4".toMediaType()
            override fun contentLength() = length
            override fun writeTo(sink: okio.BufferedSink) {
                val chunk = ByteArray(8192)
                repeat((length / chunk.size).toInt() - 1) { sink.write(chunk) }
                sink.write(chunk, 0, chunk.size - 1)
                sink.flush()
                assertTrue("One byte remains; 100% must not be rounded up", observed.last() < 1f)
                sink.writeByte(0)
            }
        }
        val discard = object : okio.Sink {
            override fun write(source: Buffer, byteCount: Long) { source.skip(byteCount) }
            override fun flush() = Unit
            override fun close() = Unit
            override fun timeout() = okio.Timeout.NONE
        }.buffer()
        UploadProgressBody(delegate) { observed.add(it) }.writeTo(discard)
        discard.flush()
        assertEquals(1f, observed.last(), 0f)
        assertTrue(observed.size <= 101)
    }

}
