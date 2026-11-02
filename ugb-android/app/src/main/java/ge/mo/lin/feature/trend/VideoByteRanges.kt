package ge.mo.lin.feature.trend

import okhttp3.Call
import okhttp3.OkHttpClient
import okhttp3.Request
import java.io.Closeable
import java.io.IOException
import java.util.concurrent.TimeUnit
import java.util.concurrent.atomic.AtomicBoolean
import java.util.concurrent.atomic.AtomicReference
import kotlin.math.min

/** Bounded random reads for legacy posters; never fetch the whole mdat to reach a tail moov. */
internal class VideoByteRanges(
    private val url: String,
    private val client: OkHttpClient,
    private val blockSize: Int = 64 * 1024,
    private val maxBytes: Long = 4L * 1024 * 1024,
    private val lifetimeMs: Long = 15_000,
) : Closeable {
    private val closed = AtomicBoolean(false)
    private val active = AtomicReference<Call?>()
    private val started = System.nanoTime()
    private var fetched = 0L
    private var length = -1L
    private val blocks = object : LinkedHashMap<Long, ByteArray>(4, .75f, true) {
        override fun removeEldestEntry(eldest: MutableMap.MutableEntry<Long, ByteArray>?) = size > 4
    }

    @Synchronized fun size(): Long {
        checkOpen()
        if (length < 0) fetch(0, 0, null)
        return length
    }

    @Synchronized fun readAt(position: Long, target: ByteArray, offset: Int, requested: Int): Int {
        require(position >= 0 && offset >= 0 && requested >= 0 && offset <= target.size - requested)
        checkOpen()
        if (requested == 0) return 0
        val total = size()
        if (position >= total) return -1
        val blockStart = position / blockSize * blockSize
        val block = blocks[blockStart] ?: fetch(blockStart,
            min(blockStart + blockSize - 1, total - 1), total).also { blocks[blockStart] = it }
        val inside = (position - blockStart).toInt()
        val copied = min(requested, block.size - inside)
        block.copyInto(target, offset, inside, inside + copied)
        return copied
    }

    private fun checkOpen() {
        if (closed.get()) throw IOException("Video range source closed")
        if ((System.nanoTime() - started) / 1_000_000 >= lifetimeMs) throw IOException("Video poster deadline exceeded")
    }

    private fun fetch(start: Long, end: Long, expectedTotal: Long?): ByteArray {
        checkOpen()
        val expected = (end - start + 1).toInt()
        if (expected <= 0 || fetched + expected > maxBytes) throw IOException("Video poster byte limit exceeded")
        val call = client.newCall(Request.Builder().url(url).header("Range", "bytes=$start-$end")
            .header("Accept-Encoding", "identity").build())
        val remaining = lifetimeMs - (System.nanoTime() - started) / 1_000_000
        call.timeout().timeout(remaining.coerceIn(1, 8_000), TimeUnit.MILLISECONDS)
        active.set(call)
        if (closed.get()) { call.cancel(); throw IOException("Video range source closed") }
        try {
            return call.execute().use { response ->
                if (response.code != 206) throw IOException("Video server did not honor range")
                val range = Regex("bytes (\\d+)-(\\d+)/(\\d+)").matchEntire(response.header("Content-Range").orEmpty())
                    ?: throw IOException("Invalid video content range")
                val (from, to, total) = range.destructured
                val actualTotal = total.toLongOrNull() ?: throw IOException("Invalid video size")
                if (from.toLongOrNull() != start || to.toLongOrNull() != end || actualTotal <= end ||
                    actualTotal > 128L * 1024 * 1024 || (expectedTotal != null && actualTotal != expectedTotal))
                    throw IOException("Video range does not match request")
                val body = response.body ?: throw IOException("Missing video range")
                if (body.contentLength() >= 0 && body.contentLength() != expected.toLong())
                    throw IOException("Unexpected video range length")
                val bytes = ByteArray(expected + 1)
                var count = 0
                body.byteStream().use { input ->
                    while (count < bytes.size) {
                        val n = input.read(bytes, count, bytes.size - count)
                        if (n < 0) break
                        if (n == 0) throw IOException("Empty video range read")
                        count += n
                    }
                }
                if (count != expected) throw IOException("Truncated or oversized video range")
                fetched += count
                length = actualTotal
                bytes.copyOf(expected)
            }
        } finally { active.compareAndSet(call, null) }
    }

    override fun close() {
        if (!closed.compareAndSet(false, true)) return
        active.getAndSet(null)?.cancel()
        synchronized(this) { blocks.clear() }
    }
}
