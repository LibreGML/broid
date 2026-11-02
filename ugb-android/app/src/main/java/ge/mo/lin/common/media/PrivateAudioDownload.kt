package ge.mo.lin.common.media

import android.content.Context
import ge.mo.lin.common.config.MediaUrl
import ge.mo.lin.common.network.NetworkModule
import kotlinx.coroutines.suspendCancellableCoroutine
import okhttp3.Call
import okhttp3.Callback
import okhttp3.HttpUrl.Companion.toHttpUrlOrNull
import okhttp3.Request
import okhttp3.Response
import java.io.File
import java.io.IOException

/** Authenticate and refresh with OkHttp before giving MediaPlayer a local file. */
object PrivateAudioDownload {
    suspend fun fetch(context: Context, raw: String): File = suspendCancellableCoroutine { continuation ->
        val url = MediaUrl.resolve(raw)?.toHttpUrlOrNull()
        if (url == null || url.scheme != "https") {
            continuation.resumeWith(Result.failure(IOException("语音地址不合法")))
            return@suspendCancellableCoroutine
        }
        val file = runCatching { MediaCacheHygiene.createVoice(context.cacheDir) }.getOrElse {
            continuation.resumeWith(Result.failure(IOException("无法准备语音缓存")))
            return@suspendCancellableCoroutine
        }
        val generation = NetworkModule.sessions.snapshot().generation
        val call = NetworkModule.mediaReadClient.newCall(Request.Builder().url(url).build())
        continuation.invokeOnCancellation { call.cancel(); file.delete() }
        call.enqueue(object : Callback {
            override fun onFailure(call: Call, e: IOException) {
                file.delete()
                if (continuation.isActive) continuation.resumeWith(Result.failure(IOException("语音读取失败")))
            }
            override fun onResponse(call: Call, response: Response) {
                val outcome = runCatching {
                    response.use { result ->
                        val body = result.body ?: throw IOException("语音内容为空")
                        if (!result.isSuccessful || body.contentLength() > 8L * 1024 * 1024) throw IOException("语音读取失败")
                        body.byteStream().use { input -> file.outputStream().use { output ->
                            val buffer = ByteArray(8192)
                            var total = 0L
                            while (true) {
                                val size = input.read(buffer)
                                if (size < 0) break
                                total += size
                                if (total > 8L * 1024 * 1024 || call.isCanceled()) throw IOException("语音读取失败")
                                output.write(buffer, 0, size)
                            }
                            if (total == 0L) throw IOException("语音内容为空")
                        } }
                    }
                    if (generation != NetworkModule.sessions.snapshot().generation) throw IOException("登录状态已变化")
                    file
                }
                if (outcome.isFailure || !continuation.isActive) file.delete()
                if (continuation.isActive) continuation.resumeWith(outcome)
            }
        })
    }
}
