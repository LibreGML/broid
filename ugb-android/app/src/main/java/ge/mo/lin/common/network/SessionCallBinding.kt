package ge.mo.lin.common.network

import kotlinx.coroutines.asContextElement
import kotlinx.coroutines.withContext
import okhttp3.Call
import okhttp3.Interceptor
import okhttp3.Request
import okhttp3.Response
import okhttp3.ResponseBody
import okhttp3.HttpUrl.Companion.toHttpUrl
import okio.Buffer
import okio.ForwardingSource
import okio.buffer
import java.io.IOException

class SessionChangedException : IOException("登录状态已变化，请重新操作")

/** Applies to API/refresh only; public images and Tencent keep their own clients. */
class ApiOriginGuard(baseUrl: String) : Interceptor {
    private val base = baseUrl.toHttpUrl()
    private val prefix = base.encodedPath.trimEnd('/') + "/"
    override fun intercept(chain: Interceptor.Chain): Response {
        val url = chain.request().url
        val ambiguousPath = url.pathSegments.any { it == "." || it == ".." || '/' in it || '\\' in it || '\u0000' in it }
        if (url.scheme != base.scheme || url.host != base.host || url.port != base.port ||
            url.username.isNotEmpty() || url.password.isNotEmpty() || ambiguousPath || !url.encodedPath.startsWith(prefix)) {
            throw IOException("接口跳转地址不合法")
        }
        return chain.proceed(chain.request())
    }
}

/** Carries the originating account through a multi-request asset coroutine. */
object SessionIntent {
    internal val current = ThreadLocal<TokenSnapshot?>()
    suspend fun <T> run(snapshot: TokenSnapshot, block: suspend () -> T): T =
        withContext(current.asContextElement(snapshot)) { block() }
}

/** Capture before enqueue: dispatcher delay must never select a newer account. */
class SessionBoundCallFactory(private val delegate: Call.Factory, private val tokens: TokenStore) : Call.Factory {
    override fun newCall(request: Request): Call {
        val snapshot = request.tag(TokenSnapshot::class.java) ?: SessionIntent.current.get() ?: tokens.snapshot()
        return delegate.newCall(request.newBuilder().tag(TokenSnapshot::class.java, snapshot).build())
    }
}

/** Check immediately before the wire and during reads, including slow bodies. */
class SessionGenerationGuard(private val tokens: TokenStore) : Interceptor {
    override fun intercept(chain: Interceptor.Chain): Response {
        val snapshot = chain.request().tag(TokenSnapshot::class.java) ?: throw SessionChangedException()
        fun checkGeneration() { if (tokens.snapshot().generation != snapshot.generation) throw SessionChangedException() }
        checkGeneration()
        val response = chain.proceed(chain.request())
        // Preserve the existing 401 contract; the shared authenticator already
        // prevents a stale family's response from clearing a newer login.
        if (response.code == 401) return response
        try { checkGeneration() } catch (error: IOException) { response.close(); throw error }
        val body = response.body ?: return response
        val guarded = object : ResponseBody() {
            private val guardedSource by lazy {
                object : ForwardingSource(body.source()) {
                    override fun read(sink: Buffer, byteCount: Long): Long {
                        try {
                            checkGeneration()
                            val size = super.read(sink, byteCount)
                            checkGeneration()
                            return size
                        } catch (error: IOException) { close(); throw error }
                    }
                }.buffer()
            }
            override fun contentType() = body.contentType()
            override fun contentLength() = body.contentLength()
            override fun source() = guardedSource
        }
        return response.newBuilder().body(guarded).build()
    }
}
