package ge.mo.lin.common.ui

import android.graphics.*
import android.graphics.drawable.BitmapDrawable
import android.graphics.drawable.Drawable
import android.view.View
import android.view.ViewTreeObserver
import android.widget.ImageView
import androidx.core.graphics.drawable.toBitmap
import coil.imageLoader
import coil.request.ImageRequest
import coil.request.SuccessResult
import ge.mo.lin.R
import ge.mo.lin.common.config.ApiConfig
import kotlinx.coroutines.*
import okhttp3.HttpUrl.Companion.toHttpUrlOrNull
import kotlin.math.exp
import kotlin.math.roundToInt

/** A bounded real thumbnail, followed by the original, using the app's existing secure loader. */
object ProgressiveFeedImages {
    internal fun previewUrl(raw: String, base: String = ApiConfig.baseUrl): String {
        val url = raw.toHttpUrlOrNull() ?: return raw
        val api = base.toHttpUrlOrNull() ?: return raw
        val prefix = api.encodedPath.trimEnd('/') + "/api/ugb/media/file/"
        val namespace = url.encodedPath.removePrefix(prefix).substringBefore('/')
        return if (url.scheme == api.scheme && url.host == api.host && url.port == api.port &&
            url.encodedPath.startsWith(prefix) && namespace in setOf("trend", "avatar", "photo", "background", "room_cover"))
            url.newBuilder().setQueryParameter("ugb_preview", "48").build().toString() else raw
    }

    fun bind(image: ImageView, url: String?, onStart: (() -> Unit)? = null,
        onLoaded: (() -> Unit)? = null, onError: (() -> Unit)? = null) {
        clear(image)
        if (url.isNullOrBlank()) { image.setImageResource(R.drawable.bg_trend_image_placeholder); return }
        image.setImageResource(R.drawable.bg_trend_image_placeholder)
        val handle = Handle(image) {
            onStart?.invoke()
            val loader = image.context.imageLoader
            // Start the original immediately; a preview must never delay the actual resource.
            var displayed = false
            val previewJob = scope.launch {
                val thumbnail = loader.execute(ImageRequest.Builder(image.context).data(previewUrl(url)).size(48).allowHardware(false).build()).drawable
                if (thumbnail != null && !displayed) {
                    val blurred = withContext(Dispatchers.Default) {
                        val small = thumbnail.toBitmap(48, 48, Bitmap.Config.ARGB_8888)
                        blur(small, 2f)
                    }
                    if (!displayed) image.setImageDrawable(BitmapDrawable(image.resources, blurred))
                }
            }
            val result = withContext(Dispatchers.IO) {
                loader.execute(
                    ImageRequest.Builder(image.context).data(url)
                        .size(image.width.coerceAtLeast(1), image.height.coerceAtLeast(1))
                        .allowHardware(false)
                        .build(),
                )
            }
            displayed = true
            previewJob.cancel()
            val original = (result as? SuccessResult)?.drawable
            if (original == null) { onError?.invoke(); return@Handle }
            revealImage(image, original)
            onLoaded?.invoke()
        }
        image.setTag(R.id.feedImageRequest, handle); handle.attach()
    }

    /** Legacy video frame extraction starts at the same viewport boundary. */
    fun defer(image: ImageView, action: () -> Unit) {
        clear(image)
        val handle = Handle(image, restartOnDetach = true) { action() }
        image.setTag(R.id.feedImageRequest, handle); handle.attach()
    }

    fun showBitmap(image: ImageView, bitmap: Bitmap) {
        revealImage(image, BitmapDrawable(image.resources,bitmap))
    }

    private fun revealImage(image: ImageView, content: Drawable) {
        val before = image.drawable ?: android.graphics.drawable.ColorDrawable(0xFFF2EFF6.toInt())
        val transition = android.graphics.drawable.TransitionDrawable(arrayOf(before,content)).apply { isCrossFadeEnabled = true }
        image.setImageDrawable(transition)
        transition.startTransition(140)
    }

    fun clear(image: ImageView) {
        (image.getTag(R.id.feedImageRequest) as? Handle)?.dispose()
        image.setTag(R.id.feedImageRequest, null)
    }

    private class Handle(val image: ImageView, val restartOnDetach: Boolean = false, val action: suspend Handle.() -> Unit) : View.OnAttachStateChangeListener, ViewTreeObserver.OnPreDrawListener {
        val scope = CoroutineScope(SupervisorJob() + Dispatchers.Main.immediate)
        var job: Job? = null
        var complete = false
        private var observing: ViewTreeObserver? = null
        fun attach() { image.addOnAttachStateChangeListener(this); if (image.isAttachedToWindow) observe() }
        private fun observe() { unobserve(); observing=image.viewTreeObserver; observing?.addOnPreDrawListener(this); image.invalidate() }
        private fun unobserve() { observing?.takeIf { it.isAlive }?.removeOnPreDrawListener(this); observing=null }
        override fun onPreDraw(): Boolean {
            if (complete || job?.isActive == true || !image.isShown || image.width <= 0 || image.height <= 0) return true
            val window = Rect(); image.getWindowVisibleDisplayFrame(window)
            val position = IntArray(2); image.getLocationOnScreen(position)
            val ahead = 300 * image.resources.displayMetrics.density
            if (position[1]+image.height >= window.top-ahead && position[1] <= window.bottom+ahead) {
                unobserve()
                job=scope.launch {
                    try { action(); complete=true }
                    catch (cancel: CancellationException) { throw cancel }
                    catch (_: Exception) { complete=true }
                }
            }
            return true
        }
        override fun onViewAttachedToWindow(v: View) { if(!complete) observe() }
        override fun onViewDetachedFromWindow(v: View) { unobserve(); scope.coroutineContext.cancelChildren(); if(restartOnDetach) complete=false }
        fun dispose() { unobserve(); image.removeOnAttachStateChangeListener(this); scope.cancel() }
    }

    /** Separable Gaussian on at most 48x48 pixels; never blur full-resolution bitmaps. */
    private fun blur(bitmap: Bitmap, radius: Float): Bitmap {
        val w=bitmap.width; val h=bitmap.height
        val sigma=radius.coerceIn(.6f,8f)
        val reach=(sigma*3).roundToInt().coerceIn(2,24)
        val kernel=FloatArray(reach*2+1) { exp(-((it-reach)*(it-reach))/(2f*sigma*sigma)) }
        val total=kernel.sum(); kernel.indices.forEach { kernel[it]/=total }
        val source=IntArray(w*h); bitmap.getPixels(source,0,w,0,0,w,h)
        val mid=IntArray(source.size); val output=IntArray(source.size)
        fun pass(input:IntArray,out:IntArray,horizontal:Boolean) {
            for(y in 0 until h) for(x in 0 until w) {
                var r=0f; var g=0f; var b=0f
                for(k in -reach..reach) {
                    val px=if(horizontal)(x+k).coerceIn(0,w-1)else x
                    val py=if(horizontal)y else(y+k).coerceIn(0,h-1)
                    val color=input[py*w+px]; val weight=kernel[k+reach]
                    r+=Color.red(color)*weight; g+=Color.green(color)*weight; b+=Color.blue(color)*weight
                }
                out[y*w+x]=Color.rgb(r.roundToInt(),g.roundToInt(),b.roundToInt())
            }
        }
        pass(source,mid,true);pass(mid,output,false)
        return Bitmap.createBitmap(output,w,h,Bitmap.Config.ARGB_8888)
    }
}
