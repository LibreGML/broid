package ge.mo.lin.common.media

import android.content.ContentResolver
import android.graphics.Bitmap
import android.graphics.BitmapFactory
import android.graphics.ImageDecoder
import android.graphics.Matrix
import android.media.ExifInterface
import android.net.Uri
import android.os.Build
import android.provider.OpenableColumns
import ge.mo.lin.common.network.ApiService
import ge.mo.lin.common.network.MediaUploadItem
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.network.SessionIntent
import ge.mo.lin.common.network.TokenSnapshot
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.MultipartBody
import okhttp3.RequestBody.Companion.asRequestBody
import okhttp3.RequestBody.Companion.toRequestBody
import java.io.File

/**
 * 全仓唯一的媒体上传入口：读 URI、压缩/转码、流式拷贝带上限、POST /api/ugb/media。
 *
 * 内部固定 Dispatchers.IO，调用方不需要（也不应该）自己再包一层 —— 之前
 * lifecycleScope（Main）里 readBytes() 是 ANR 的直接原因。所有业务只描述
 * 「我要传什么」（[MediaUploadPlan.Kind]），不关心怎么传。
 */
internal object MediaUploader {
    class FailedException(message: String) : Exception(message)

    data class Uploaded(
        val id: String,
        val url: String,
        val mime: String,
        val auditStatus: String,
        val auditReason: String,
        /** 实际上传的字节数（视频消息要展示大小）。 */
        val bytes: Long = 0L,
    )

    private const val COPY_BUFFER = 64 * 1024

    suspend fun upload(
        resolver: ContentResolver,
        cacheDir: File,
        uri: Uri,
        kind: MediaUploadPlan.Kind,
        api: ApiService = NetworkModule.mediaApi,
        origin: TokenSnapshot? = null,
    ): Uploaded = withContext(Dispatchers.IO) {
        val decision = MediaUploadPlan.decide(
            kind,
            mimeOf(resolver, uri),
            displayName(resolver, uri),
            sizeOf(resolver, uri),
        )
        if (decision.action == MediaUploadPlan.Action.REJECT) throw FailedException(decision.message)
        val cache = File(
            cacheDir,
            "ugb_upload_${System.nanoTime()}.${decision.extension}",
        )
        try {
            val mime = when (decision.action) {
                MediaUploadPlan.Action.COPY -> copyWithin(resolver, uri, cache, kind, decision.mime)
                else -> transcodeImage(resolver, uri, cache, kind)
            }
            val part = MultipartBody.Part.createFormData(
                "file",
                cache.name,
                cache.asRequestBody(mime.toMediaType()),
            )
            val wire = post(api, part, kind.wire, origin)
            Uploaded(
                id = wire.id,
                url = wire.url,
                mime = wire.mime.ifBlank { mime },
                auditStatus = wire.auditStatus,
                auditReason = wire.auditReason,
                bytes = cache.length(),
            )
        } finally {
            // 缓存文件只在本次上传生命周期内使用，失败也不留垃圾。
            runCatching { cache.delete() }
        }
    }

    /**
     * 本地已生成好的图片（例如视频封面帧）：不再解码转码，只做上限校验后上传。
     * 封面必须和图片一样经过审核，否则服务端 outbound 会拒绝这条视频消息。
     */
    suspend fun uploadFile(
        file: File,
        kind: MediaUploadPlan.Kind,
        api: ApiService = NetworkModule.mediaApi,
        origin: TokenSnapshot? = null,
    ): Uploaded = withContext(Dispatchers.IO) {
        if (!file.exists() || file.length() <= 0L) throw FailedException("封面文件为空")
        if (file.length() > kind.maxBytes) throw FailedException(MediaUploadPlan.limitMessage(kind))
        val part = MultipartBody.Part.createFormData(
            "file",
            file.name,
            file.asRequestBody("image/jpeg".toMediaType()),
        )
        val wire = post(api, part, kind.wire, origin)
        Uploaded(
            id = wire.id,
            url = wire.url,
            mime = wire.mime.ifBlank { "image/jpeg" },
            auditStatus = wire.auditStatus,
            auditReason = wire.auditReason,
            bytes = file.length(),
        )
    }

    private suspend fun post(
        api: ApiService,
        part: MultipartBody.Part,
        wire: String,
        origin: TokenSnapshot?,
    ): MediaUploadItem {
        val kindBody = wire.toRequestBody("text/plain".toMediaType())
        val call: suspend () -> MediaUploadItem = { api.uploadMedia(part, kindBody).data }
        return if (origin != null) SessionIntent.run(origin) { call() } else call()
    }

    private fun mimeOf(resolver: ContentResolver, uri: Uri): String? =
        runCatching { resolver.getType(uri) }.getOrNull()

    private fun displayName(resolver: ContentResolver, uri: Uri): String? = runCatching {
        resolver.query(uri, arrayOf(OpenableColumns.DISPLAY_NAME), null, null, null)?.use { cursor ->
            if (!cursor.moveToFirst()) return@use null
            val index = cursor.getColumnIndex(OpenableColumns.DISPLAY_NAME)
            if (index < 0 || cursor.isNull(index)) null else cursor.getString(index)
        }
    }.getOrNull()

    /** 先按 OpenableColumns.SIZE 预检；拿不到大小返回 -1，由流式拷贝计数截断。 */
    private fun sizeOf(resolver: ContentResolver, uri: Uri): Long = runCatching {
        resolver.query(uri, arrayOf(OpenableColumns.SIZE), null, null, null)?.use { cursor ->
            if (!cursor.moveToFirst()) return@use -1L
            val index = cursor.getColumnIndex(OpenableColumns.SIZE)
            if (index < 0 || cursor.isNull(index)) -1L else cursor.getLong(index)
        } ?: -1L
    }.getOrDefault(-1L)

    /**
     * 视频 / 动图：流式拷贝并边拷边计数，超过上限立刻中断。
     * 与旧实现的区别是「不先整拷再判大小」，1GB 视频不会再完整落盘一次。
     */
    private fun copyWithin(
        resolver: ContentResolver,
        uri: Uri,
        out: File,
        kind: MediaUploadPlan.Kind,
        mime: String,
    ): String {
        val input = resolver.openInputStream(uri) ?: throw FailedException("无法读取文件")
        input.use { source ->
            out.outputStream().use { sink ->
                val buffer = ByteArray(COPY_BUFFER)
                var total = 0L
                while (true) {
                    val read = source.read(buffer)
                    if (read < 0) break
                    total += read
                    if (total > kind.maxBytes) throw FailedException(MediaUploadPlan.limitMessage(kind))
                    sink.write(buffer, 0, read)
                }
            }
        }
        return mime
    }

    /** 图片：解码（HEIC/HEIF 由 ImageDecoder 支持）→ 最长边缩放 → JPEG，反复降质直到 ≤ 上限。 */
    private fun transcodeImage(
        resolver: ContentResolver,
        uri: Uri,
        out: File,
        kind: MediaUploadPlan.Kind,
    ): String {
        val bitmap = decodeScaled(resolver, uri, kind.maxEdgePx)
        try {
            var quality = kind.quality
            var maxEdge = kind.maxEdgePx
            while (true) {
                val scaled = scaleTo(bitmap, maxEdge)
                out.outputStream().use { scaled.compress(Bitmap.CompressFormat.JPEG, quality, it) }
                if (scaled !== bitmap) scaled.recycle()
                if (out.length() <= kind.maxBytes) return "image/jpeg"
                when {
                    quality > 60 -> quality -= 10
                    maxEdge > 640 -> maxEdge = maxEdge * 2 / 3
                    else -> throw FailedException(MediaUploadPlan.limitMessage(kind))
                }
            }
        } finally {
            bitmap.recycle()
        }
    }

    private fun decodeScaled(resolver: ContentResolver, uri: Uri, maxEdge: Int): Bitmap {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.P) {
            val source = ImageDecoder.createSource(resolver, uri)
            return ImageDecoder.decodeBitmap(source) { decoder, info, _ ->
                // 软件位图便于再缩放与压缩，硬件位图在部分机型上 compress() 会失败。
                decoder.allocator = ImageDecoder.ALLOCATOR_SOFTWARE
                val sample = MediaUploadPlan.sampleSize(info.size.width, info.size.height, maxEdge)
                if (sample > 1) decoder.setTargetSampleSize(sample)
            }
        }
        // API 24-27：BitmapFactory 不认 HEIC/HEIF，取不到时给出明确提示，而不是空图。
        val bounds = BitmapFactory.Options().apply { inJustDecodeBounds = true }
        resolver.openInputStream(uri)?.use { BitmapFactory.decodeStream(it, null, bounds) }
        val sample = MediaUploadPlan.sampleSize(bounds.outWidth, bounds.outHeight, maxEdge)
        val decoded = resolver.openInputStream(uri)?.use { input ->
            BitmapFactory.decodeStream(input, null, BitmapFactory.Options().apply { inSampleSize = sample })
        } ?: throw FailedException("当前系统无法解码这张图片（可能是 HEIC），请改用 JPG/PNG 或更新系统")
        return applyExifRotation(resolver, uri, decoded)
    }

    /** API 24-27 的 BitmapFactory 不会自动纠正方向，按 EXIF 旋转回来。 */
    private fun applyExifRotation(resolver: ContentResolver, uri: Uri, bitmap: Bitmap): Bitmap {
        val degrees = runCatching {
            resolver.openInputStream(uri)?.use { input ->
                when (ExifInterface(input).getAttributeInt(
                    ExifInterface.TAG_ORIENTATION,
                    ExifInterface.ORIENTATION_NORMAL,
                )) {
                    ExifInterface.ORIENTATION_ROTATE_90 -> 90f
                    ExifInterface.ORIENTATION_ROTATE_180 -> 180f
                    ExifInterface.ORIENTATION_ROTATE_270 -> 270f
                    else -> 0f
                }
            } ?: 0f
        }.getOrDefault(0f)
        if (degrees == 0f) return bitmap
        return runCatching {
            Bitmap.createBitmap(bitmap, 0, 0, bitmap.width, bitmap.height, Matrix().apply { postRotate(degrees) }, true)
        }.getOrDefault(bitmap)
    }

    private fun scaleTo(bitmap: Bitmap, maxEdge: Int): Bitmap {
        val edge = MediaUploadPlan.scaledEdge(bitmap.width, bitmap.height, maxEdge)
        if (edge >= maxOf(bitmap.width, bitmap.height)) return bitmap
        val ratio = edge.toDouble() / maxOf(bitmap.width, bitmap.height)
        return Bitmap.createScaledBitmap(
            bitmap,
            (bitmap.width * ratio).toInt().coerceAtLeast(1),
            (bitmap.height * ratio).toInt().coerceAtLeast(1),
            true,
        )
    }
}