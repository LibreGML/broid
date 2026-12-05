package ge.mo.lin.feature.mine

import android.content.ClipData
import android.content.ClipboardManager
import android.content.Context
import android.content.Intent
import android.graphics.Bitmap
import android.graphics.BitmapFactory
import androidx.core.content.FileProvider
import coil.imageLoader
import com.google.zxing.BinaryBitmap
import com.google.zxing.MultiFormatReader
import com.google.zxing.RGBLuminanceSource
import com.google.zxing.common.HybridBinarizer
import ge.mo.lin.common.config.MediaUrl
import ge.mo.lin.common.media.ShareableMediaCache
import ge.mo.lin.common.security.TlsPolicy
import java.io.File
import java.io.FileOutputStream
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.HttpUrl.Companion.toHttpUrlOrNull

object ChatMediaActions {
    private val http get() = ge.mo.lin.common.network.NetworkModule.mediaReadClient

    suspend fun downloadToCache(context: Context, url: String, prefix: String): File? =
        withContext(Dispatchers.IO) {
            val resolved = ge.mo.lin.common.security.ExternalImageUrlPolicy.httpsUrl(
                MediaUrl.resolve(url) ?: url
            ) ?: return@withContext null
            var created: File? = null
            val downloaded = runCatching {
                val req = Request.Builder().url(resolved).build()
                http.newCall(req).execute().use { resp ->
                    if (!resp.isSuccessful) return@runCatching null
                    val body = resp.body ?: return@runCatching null
                    if (body.contentLength() > 8L * 1024 * 1024) return@runCatching null
                    val suffix = when (body.contentType()?.let { "${it.type}/${it.subtype}" }) {
                        "image/jpeg" -> ".jpg"
                        "image/png" -> ".png"
                        "image/webp" -> ".webp"
                        else -> ".tmp"
                    }
                    val dest = ShareableMediaCache.create(context.cacheDir, prefix, suffix)
                    created = dest
                    FileOutputStream(dest).use { out -> body.byteStream().use { input ->
                        val bytes = ByteArray(8192); var total = 0L
                        while (true) { val count = input.read(bytes); if (count < 0) break; total += count; check(total <= 8L * 1024 * 1024); out.write(bytes, 0, count) }
                    } }
                    dest
                }
            }.getOrNull()
            if (downloaded == null) created?.delete()
            downloaded
        }

    suspend fun copyImageToClipboard(context: Context, url: String): Boolean {
        val file = downloadToCache(context, url, "clip_img") ?: return false
        return runCatching {
            val uri = FileProvider.getUriForFile(context, "ge.mo.lin.fileprovider", file)
            val cm = context.getSystemService(Context.CLIPBOARD_SERVICE) as ClipboardManager
            val clip = ClipData.newUri(context.contentResolver, "image", uri)
            if (android.os.Build.VERSION.SDK_INT >= 33) { clip.description.extras = android.os.PersistableBundle().apply { putBoolean(android.content.ClipDescription.EXTRA_IS_SENSITIVE, true) } }
            cm.setPrimaryClip(clip)
            true
        }.getOrDefault(false)
    }

    fun openExternal(context: Context, file: File, mime: String): Boolean = runCatching {
        val uri = FileProvider.getUriForFile(context, "ge.mo.lin.fileprovider", file)
        val intent = Intent(Intent.ACTION_VIEW).apply {
            setDataAndType(uri, mime)
            clipData = ClipData.newRawUri("media", uri)
            addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION)
            addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
        }
        context.startActivity(Intent.createChooser(intent, null).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK))
    }.isSuccess

    suspend fun decodeQr(context: Context, url: String): String? = withContext(Dispatchers.IO) {
        val file = downloadToCache(context, url, "qr_img") ?: return@withContext null
        try {
            val bounds = BitmapFactory.Options().apply { inJustDecodeBounds = true }
            BitmapFactory.decodeFile(file.absolutePath, bounds)
            if (bounds.outWidth <= 0 || bounds.outHeight <= 0) return@withContext null
            // 原先上限 4096：4000² 位图配同尺寸 IntArray 就是 64MB，低端机直接 OOM
            val sample = QrDecodePlan.sampleSize(bounds.outWidth, bounds.outHeight)
            val bmp = BitmapFactory.decodeFile(file.absolutePath, BitmapFactory.Options().apply { inSampleSize = sample }) ?: return@withContext null
            try { decodeQrBitmap(bmp) } finally { bmp.recycle() }
        } finally {
            file.delete()
        }
    }

    /** 复用像素缓冲：连续扫几张图时不必每张都新分配 width*height 的 IntArray。 */
    private var pixelBuffer: IntArray = IntArray(0)

    fun decodeQrBitmap(bitmap: Bitmap): String? {
        val width = bitmap.width
        val height = bitmap.height
        if (width <= 0 || height <= 0) return null
        val size = width * height
        if (pixelBuffer.size < size) pixelBuffer = IntArray(size)
        val pixels = pixelBuffer
        bitmap.getPixels(pixels, 0, width, 0, 0, width, height)
        val hints = mapOf(
            com.google.zxing.DecodeHintType.TRY_HARDER to true,
            com.google.zxing.DecodeHintType.POSSIBLE_FORMATS to listOf(com.google.zxing.BarcodeFormat.QR_CODE),
        )
        val reader = MultiFormatReader().also { it.setHints(hints) }
        val source = RGBLuminanceSource(width, height, pixels)
        runCatching {
            return reader.decode(BinaryBitmap(HybridBinarizer(source))).text
        }
        // 深色底浅色码：再试反色
        val inverted = source.invert()
        return runCatching {
            reader.reset()
            reader.decode(BinaryBitmap(HybridBinarizer(inverted))).text
        }.getOrNull()
    }

    suspend fun clearCoilDiskForUrl(context: Context, url: String) {
        withContext(Dispatchers.IO) {
            val resolved = MediaUrl.resolve(url) ?: url
            runCatching {
                val loader = context.imageLoader
                loader.diskCache?.remove(resolved)
                val parsed = resolved.toHttpUrlOrNull()
                val sessions = ge.mo.lin.common.network.NetworkModule.sessions
                if (parsed != null) {
                    val key = ge.mo.lin.common.network.NetworkModule.privateMediaPolicy.cacheKey(parsed, sessions.userId, sessions.snapshot().generation)
                    loader.memoryCache?.remove(coil.memory.MemoryCache.Key(key))
                }
                loader.memoryCache?.remove(coil.memory.MemoryCache.Key(resolved))
            }
            val generated = File(context.cacheDir, "ugb_media").listFiles()?.toList().orEmpty()
            (context.cacheDir.listFiles()?.toList().orEmpty() + generated).forEach { f ->
                if (f.name.contains("chat_") || f.name.contains("clip_img") || f.name.contains("qr_img") ||
                    f.name.contains("open_img") || f.name.contains("voice_")
                ) {
                    // keep other temps; only wipe files that match this url fragment
                    val frag = resolved.substringAfterLast('/').take(24)
                    if (frag.isNotBlank() && f.name.contains(frag.take(8))) {
                        f.delete()
                    }
                }
            }
        }
    }

    fun extractMediaUrl(content: String): String =
        Regex("""https?://\S+|/?api/\S+""").find(content)?.value.orEmpty()
}
