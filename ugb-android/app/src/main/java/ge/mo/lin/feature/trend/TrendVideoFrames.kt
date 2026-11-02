package ge.mo.lin.feature.trend

import android.content.Context
import android.content.ContextWrapper
import android.graphics.Bitmap
import android.media.MediaMetadataRetriever
import android.media.MediaDataSource
import android.net.Uri
import android.os.Build
import android.view.View
import android.widget.ImageView
import android.util.LruCache
import androidx.lifecycle.LifecycleOwner
import androidx.lifecycle.lifecycleScope
import coil.dispose
import ge.mo.lin.common.config.ApiConfig
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.withContext
import kotlinx.coroutines.launch
import java.io.File
import java.io.IOException

/** Local JPEG posters for new posts; legacy remote frames use native ranged reads, never full-file downloads. */
internal object TrendVideoFrames {
    private val queues = TrendFrameQueues()
    private val frames = object : LruCache<String, Bitmap>(16 * 1024 * 1024) {
        override fun sizeOf(key: String, value: Bitmap) = value.allocationByteCount
    }

    fun source(raw: String, allowSelectedContent: Boolean = false, streaming: Boolean = true): Uri? {
        val resolved = (if (streaming) TrendMediaSourcePolicy.stream(raw, ApiConfig.baseUrl) else TrendMediaSourcePolicy.original(raw, ApiConfig.baseUrl))
            ?: if (allowSelectedContent) TrendMediaSourcePolicy.selectedContent(raw) else null
        return resolved?.let(Uri::parse)
    }

    private suspend fun frame(context: Context, raw: String, allowSelectedContent: Boolean): Bitmap? {
        val uri = source(raw, allowSelectedContent) ?: throw IOException("视频地址无效")
        val local = uri.scheme == "content"
        if (local) withContext(Dispatchers.IO) {
            // Read permission is checked even on a cached frame; stale provider grants
            // must not be replaced with authority implied by a remote feed string.
            check(context.contentResolver.getType(uri)?.startsWith("video/", ignoreCase = true) == true) { "所选文件不是视频" }
            context.contentResolver.openFileDescriptor(uri, "r")?.use { } ?: error("本地视频不可读")
        }
        val key = uri.toString()
        frames.get(key)?.let { return it }
        return queues.decode(local) {
            withContext(Dispatchers.IO) {
                val retriever = MediaMetadataRetriever()
                var ranges: VideoByteRanges? = null
                try {
                    if (local) retriever.setDataSource(context, uri)
                    else {
                        val reader = VideoByteRanges(uri.toString(), ge.mo.lin.common.network.NetworkModule.mediaReadClient)
                        ranges = reader
                        retriever.setDataSource(object : MediaDataSource() {
                            override fun getSize() = reader.size()
                            override fun readAt(position: Long, buffer: ByteArray, offset: Int, size: Int) = reader.readAt(position, buffer, offset, size)
                            override fun close() = reader.close()
                        })
                    }
                    val duration = retriever.extractMetadata(MediaMetadataRetriever.METADATA_KEY_DURATION)?.toLongOrNull() ?: 0
                    val time = (duration / 3).coerceAtMost(1000L).coerceAtLeast(0) * 1000
                    val bitmap = if (Build.VERSION.SDK_INT >= 27) retriever.getScaledFrameAtTime(time, MediaMetadataRetriever.OPTION_CLOSEST_SYNC, 640, 640)
                        ?: retriever.getFrameAtTime(0)
                    else retriever.getFrameAtTime(time, MediaMetadataRetriever.OPTION_CLOSEST_SYNC)
                    bitmap?.also { frames.put(key, it) }
                } finally { try { retriever.release() } finally { ranges?.close() } }
            }
        }
    }

    /** Caller uploads and deletes this temporary JPEG; no video copy is made. */
    suspend fun createPoster(context: Context, local: Uri): File = withContext(Dispatchers.IO) {
        check(local.scheme == "content") { "视频封面需要本地视频" }
        val bitmap = frame(context, local.toString(), allowSelectedContent = true) ?: throw IOException("无法提取视频封面")
        val file = File.createTempFile("trend_poster_", ".jpg", context.cacheDir)
        try {
            file.outputStream().use { check(bitmap.compress(Bitmap.CompressFormat.JPEG, 88, it)) { "视频封面保存失败" } }
            file
        } catch (failure: Throwable) { file.delete(); throw failure }
    }

    private data class Binding(val job: Job, val listener: View.OnAttachStateChangeListener)

    fun clear(image: ImageView) {
        (image.tag as? Binding)?.let { it.job.cancel(); image.removeOnAttachStateChangeListener(it.listener) }
        image.tag = null
        image.setTag(ge.mo.lin.R.id.videoFrameIdentity, null)
        image.dispose()
    }

    fun bind(image: ImageView, raw: String, allowSelectedContent: Boolean = false, progressive: Boolean = false,
        onLoaded: (() -> Unit)? = null, onFailure: (() -> Unit)? = null) {
        clear(image)
        image.setImageDrawable(null)
        image.scaleType = ImageView.ScaleType.CENTER_CROP
        var context = image.context
        while (context is ContextWrapper && context !is LifecycleOwner) context = context.baseContext
        val owner = context as? LifecycleOwner ?: return
        val identity = Any()
        val contextForMedia = image.context.applicationContext
        val listener = object : View.OnAttachStateChangeListener {
            override fun onViewAttachedToWindow(view: View) = Unit
            override fun onViewDetachedFromWindow(view: View) { clear(image) }
        }
        image.setTag(ge.mo.lin.R.id.videoFrameIdentity, identity)
        val job = owner.lifecycleScope.launch {
            try {
                val bitmap = frame(contextForMedia, raw, allowSelectedContent) ?: throw IOException("视频封面读取失败")
                if (image.getTag(ge.mo.lin.R.id.videoFrameIdentity) === identity) {
                    if (progressive) ge.mo.lin.common.ui.ProgressiveFeedImages.showBitmap(image, bitmap)
                    else image.setImageBitmap(bitmap)
                    onLoaded?.invoke()
                }
            } catch (failure: Throwable) {
                if (failure is CancellationException) throw failure
                if (image.getTag(ge.mo.lin.R.id.videoFrameIdentity) === identity) onFailure?.invoke()
            }
        }
        image.tag = Binding(job, listener)
        image.addOnAttachStateChangeListener(listener)
    }
}
