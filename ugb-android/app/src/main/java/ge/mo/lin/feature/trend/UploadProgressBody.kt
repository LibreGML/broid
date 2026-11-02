package ge.mo.lin.feature.trend

import okhttp3.RequestBody
import okio.BufferedSink
import okio.ForwardingSink
import okio.buffer

/** Reports bytes written to the actual request, never a simulated timer. */
internal class UploadProgressBody(private val delegate: RequestBody, private val onProgress: (Float) -> Unit) : RequestBody() {
    override fun contentType() = delegate.contentType()
    override fun contentLength() = delegate.contentLength()
    override fun writeTo(sink: BufferedSink) {
        val length = contentLength()
        var written = 0L
        // Kept inside writeTo: an actual transport/auth retry starts a new byte count.
        var lastPercent = 0
        onProgress(0f)
        val counting = object : ForwardingSink(sink) {
            override fun write(source: okio.Buffer, byteCount: Long) {
                super.write(source, byteCount)
                written += byteCount
                if (length > 0) {
                    // Uploads are bounded to 64 MiB; Long arithmetic preserves the real final byte.
                    val percent = (written.coerceAtMost(length) * 100L / length).toInt()
                    if (percent > lastPercent) {
                        lastPercent = percent
                        // A floor from real bytes also avoids Float rounding the penultimate byte to 1f.
                        onProgress(percent / 100f)
                    }
                }
            }
        }.buffer()
        delegate.writeTo(counting)
        counting.flush()
    }
}
