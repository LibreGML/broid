package ge.mo.lin.common.media

import android.content.Context
import android.graphics.Bitmap
import android.media.MediaMetadataRetriever
import android.media.ThumbnailUtils
import android.net.Uri
import android.os.Build
import android.provider.MediaStore
import android.util.Size
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.async
import kotlinx.coroutines.withContext
import kotlinx.coroutines.withTimeoutOrNull
import java.io.File

/**
 * 本地视频抽帧做封面（动态发布 / 动态预览 / 私聊视频共用）。
 *
 * 各厂商 MediaMetadataRetriever 对 HEVC / HDR / 10bit / 特殊容器以及不同 provider 的 content Uri
 * 行为不一致：有的 setDataSource 直接抛异常，有的取帧返回 null，个别机型原生调用会长时间卡住。
 * 因此依次尝试：已拷贝的本地文件 → 文件描述符 → Uri；多种取帧选项；最后用系统缩略图服务兜底。
 * 整体限时，超时只丢弃结果，绝不让调用方（上传流程）跟着卡死。
 */
object VideoPoster {
    private const val DEFAULT_TIMEOUT_MS = 12_000L
    private const val DEFAULT_MAX_EDGE = 960

    // Native retriever calls are not interruptible; a timed-out extraction finishes here and is discarded.
    private val detached = CoroutineScope(SupervisorJob() + Dispatchers.IO)

    /** 返回已缩放到 [maxEdge] 内的 ARGB_8888 帧；所有策略都失败或超时返回 null。 */
    suspend fun frame(
        context: Context,
        file: File?,
        uri: Uri?,
        maxEdge: Int = DEFAULT_MAX_EDGE,
        timeoutMs: Long = DEFAULT_TIMEOUT_MS,
    ): Bitmap? {
        val app = context.applicationContext
        val work = detached.async { runCatching { extract(app, file, uri, maxEdge) }.getOrNull() }
        return withTimeoutOrNull(timeoutMs) { work.await() } ?: run { work.cancel(); null }
    }

    /** 抽帧并写成临时 JPEG（调用方负责上传后删除）；失败返回 null，由调用方决定是否无封面继续。 */
    suspend fun writeJpeg(
        context: Context,
        file: File?,
        uri: Uri?,
        prefix: String = "poster_",
        quality: Int = 88,
    ): File? {
        val bitmap = frame(context, file, uri) ?: return null
        return withContext(Dispatchers.IO) {
            val out = File.createTempFile(prefix, ".jpg", context.cacheDir)
            val ok = runCatching { out.outputStream().use { bitmap.compress(Bitmap.CompressFormat.JPEG, quality, it) } }
                .getOrDefault(false)
            if (ok && out.length() > 0) out else { out.delete(); null }
        }
    }

    private fun extract(context: Context, file: File?, uri: Uri?, maxEdge: Int): Bitmap? {
        val raw = fromRetriever(context, file, uri, maxEdge) ?: fromThumbnailService(context, file, uri, maxEdge)
        return raw?.let { normalize(it, maxEdge) }
    }

    private fun fromRetriever(context: Context, file: File?, uri: Uri?, maxEdge: Int): Bitmap? {
        val sources = buildList<(MediaMetadataRetriever) -> Unit> {
            if (file != null && file.length() > 0) add { it.setDataSource(file.absolutePath) }
            if (uri != null) {
                add { retriever ->
                    // The retriever dups the descriptor; closing ours right after is documented as safe.
                    context.contentResolver.openFileDescriptor(uri, "r")?.use { retriever.setDataSource(it.fileDescriptor) }
                        ?: error("video not readable")
                }
                add { it.setDataSource(context, uri) }
            }
        }
        for (open in sources) {
            val retriever = MediaMetadataRetriever()
            try {
                if (runCatching { open(retriever) }.isFailure) continue
                grab(retriever, maxEdge)?.let { return it }
            } finally {
                runCatching { retriever.release() }
            }
        }
        return null
    }

    private fun grab(retriever: MediaMetadataRetriever, maxEdge: Int): Bitmap? {
        val durationMs = runCatching {
            retriever.extractMetadata(MediaMetadataRetriever.METADATA_KEY_DURATION)?.toLongOrNull()
        }.getOrNull() ?: 0L
        // Skip a possible black first frame but stay within the first second.
        val timeUs = (durationMs / 3).coerceIn(0L, 1_000L) * 1_000L
        val attempts = buildList<() -> Bitmap?> {
            if (Build.VERSION.SDK_INT >= 27) {
                add { retriever.getScaledFrameAtTime(timeUs, MediaMetadataRetriever.OPTION_CLOSEST_SYNC, maxEdge, maxEdge) }
            }
            add { retriever.getFrameAtTime(timeUs, MediaMetadataRetriever.OPTION_CLOSEST_SYNC) }
            add { retriever.getFrameAtTime(0L, MediaMetadataRetriever.OPTION_NEXT_SYNC) }
            add { retriever.getFrameAtTime(timeUs, MediaMetadataRetriever.OPTION_CLOSEST) }
            if (Build.VERSION.SDK_INT >= 28) add { retriever.getFrameAtIndex(0) }
        }
        for (attempt in attempts) {
            runCatching(attempt).getOrNull()?.let { return it }
        }
        return null
    }

    private fun fromThumbnailService(context: Context, file: File?, uri: Uri?, maxEdge: Int): Bitmap? {
        val size = Size(maxEdge, maxEdge)
        if (Build.VERSION.SDK_INT >= 29) {
            uri?.let { runCatching { context.contentResolver.loadThumbnail(it, size, null) }.getOrNull() }?.let { return it }
            file?.let { runCatching { ThumbnailUtils.createVideoThumbnail(it, size, null) }.getOrNull() }?.let { return it }
            return null
        }
        @Suppress("DEPRECATION")
        return file?.let {
            runCatching { ThumbnailUtils.createVideoThumbnail(it.absolutePath, MediaStore.Images.Thumbnails.MINI_KIND) }.getOrNull()
        }
    }

    /** HDR 机型可能给出 RGBA_F16 / HARDWARE 帧；统一转成可压缩、可缓存的 ARGB_8888 并限制尺寸。 */
    private fun normalize(source: Bitmap, maxEdge: Int): Bitmap? {
        var bitmap = source
        if (bitmap.config != Bitmap.Config.ARGB_8888) {
            bitmap = bitmap.copy(Bitmap.Config.ARGB_8888, false) ?: return null
        }
        val edge = maxOf(bitmap.width, bitmap.height)
        if (bitmap.width <= 0 || bitmap.height <= 0) return null
        if (edge > maxEdge) {
            val scale = maxEdge.toFloat() / edge
            bitmap = Bitmap.createScaledBitmap(
                bitmap,
                (bitmap.width * scale).toInt().coerceAtLeast(1),
                (bitmap.height * scale).toInt().coerceAtLeast(1),
                true,
            )
        }
        return bitmap
    }
}
