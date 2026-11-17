package ge.mo.lin.common.ui

import android.graphics.Rect
import android.graphics.drawable.BitmapDrawable
import android.graphics.drawable.ColorDrawable
import android.graphics.drawable.Drawable
import android.graphics.drawable.TransitionDrawable
import android.view.View
import android.view.ViewTreeObserver
import android.widget.ImageView
import coil.imageLoader
import coil.request.ImageRequest
import coil.request.SuccessResult
import ge.mo.lin.R
import ge.mo.lin.common.config.ApiConfig
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import kotlinx.coroutines.cancelChildren
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import okhttp3.HttpUrl.Companion.toHttpUrlOrNull

/**
 * 列表用派生预览（ugb_preview=360），大图查看器用原图。
 * 旧逻辑会「预览+原图双开」，列表仍拉全量原图，导致动态极慢。
 */
object ProgressiveFeedImages {
    enum class Quality { FEED, FULL }

    private val previewNamespaces = setOf(
        "trend", "avatar", "photo", "background", "room_cover", "chat_image",
    )

    /** 48px 模糊占位（兼容旧调用/测试）。 */
    internal fun previewUrl(raw: String, base: String = ApiConfig.baseUrl): String =
        sizedPreviewUrl(raw, 48, base)

    /** 列表主图：360 边长 JPEG，体积远小于原图。 */
    internal fun feedUrl(raw: String, base: String = ApiConfig.baseUrl): String =
        sizedPreviewUrl(raw, 360, base)

    internal fun sizedPreviewUrl(raw: String, edge: Int, base: String = ApiConfig.baseUrl): String {
        val url = raw.toHttpUrlOrNull() ?: return raw
        val api = base.toHttpUrlOrNull() ?: return raw
        val prefix = api.encodedPath.trimEnd('/') + "/api/ugb/media/file/"
        val privatePrefix = api.encodedPath.trimEnd('/') + "/api/ugb/media/private/"
        val path = url.encodedPath
        val prefixHit = when {
            path.startsWith(prefix) -> prefix
            path.startsWith(privatePrefix) -> privatePrefix
            else -> return raw
        }
        val namespace = path.removePrefix(prefixHit).substringBefore('/')
        if (url.scheme != api.scheme || url.host != api.host || url.port != api.port) return raw
        if (namespace !in previewNamespaces) return raw
        return url.newBuilder().setQueryParameter("ugb_preview", edge.toString()).build().toString()
    }

    fun bind(
        image: ImageView,
        url: String?,
        quality: Quality = Quality.FEED,
        onStart: (() -> Unit)? = null,
        onLoaded: (() -> Unit)? = null,
        onError: (() -> Unit)? = null,
    ) {
        if (url.isNullOrBlank()) {
            clear(image)
            image.setTag(R.id.ugb_coil_bound_url, null)
            image.setImageResource(R.drawable.bg_trend_image_placeholder)
            return
        }
        val requestUrl = when (quality) {
            Quality.FEED -> feedUrl(url)
            Quality.FULL -> url
        }
        val bindKey = "$quality|$requestUrl"
        if (image.getTag(R.id.ugb_coil_bound_url) == bindKey && image.drawable != null &&
            image.drawable !is ColorDrawable
        ) {
            onLoaded?.invoke()
            return
        }
        clear(image)
        image.setImageResource(R.drawable.bg_trend_image_placeholder)
        val handle = Handle(image) {
            onStart?.invoke()
            val loader = image.context.imageLoader
            val w = image.width.coerceAtLeast(1)
            val h = image.height.coerceAtLeast(1)
            val result = withContext(Dispatchers.IO) {
                loader.execute(
                    ImageRequest.Builder(image.context)
                        .data(requestUrl)
                        .size(w, h)
                        .allowHardware(true)
                        .build(),
                )
            }
            val original = (result as? SuccessResult)?.drawable
            if (original == null) {
                image.setTag(R.id.ugb_coil_bound_url, null)
                onError?.invoke()
                return@Handle
            }
            image.setTag(R.id.ugb_coil_bound_url, bindKey)
            revealImage(image, original)
            onLoaded?.invoke()
        }
        image.setTag(R.id.feedImageRequest, handle)
        handle.attach()
    }

    /** Legacy video frame extraction starts at the same viewport boundary. */
    fun defer(image: ImageView, action: () -> Unit) {
        clear(image)
        val handle = Handle(image, restartOnDetach = true) { action() }
        image.setTag(R.id.feedImageRequest, handle)
        handle.attach()
    }

    fun showBitmap(image: ImageView, bitmap: android.graphics.Bitmap) {
        revealImage(image, BitmapDrawable(image.resources, bitmap))
    }

    private fun revealImage(image: ImageView, content: Drawable) {
        val before = image.drawable ?: ColorDrawable(0xFFF2EFF6.toInt())
        val transition = TransitionDrawable(arrayOf(before, content)).apply { isCrossFadeEnabled = true }
        image.setImageDrawable(transition)
        transition.startTransition(120)
    }

    fun clear(image: ImageView) {
        (image.getTag(R.id.feedImageRequest) as? Handle)?.dispose()
        image.setTag(R.id.feedImageRequest, null)
    }

    private class Handle(
        val image: ImageView,
        val restartOnDetach: Boolean = false,
        val action: suspend Handle.() -> Unit,
    ) : View.OnAttachStateChangeListener, ViewTreeObserver.OnPreDrawListener {
        val scope = CoroutineScope(SupervisorJob() + Dispatchers.Main.immediate)
        var job: Job? = null
        var complete = false
        private var observing: ViewTreeObserver? = null
        fun attach() {
            image.addOnAttachStateChangeListener(this)
            if (image.isAttachedToWindow) observe()
        }
        private fun observe() {
            unobserve()
            observing = image.viewTreeObserver
            observing?.addOnPreDrawListener(this)
            image.invalidate()
        }
        private fun unobserve() {
            observing?.takeIf { it.isAlive }?.removeOnPreDrawListener(this)
            observing = null
        }
        override fun onPreDraw(): Boolean {
            if (complete || job?.isActive == true || !image.isShown || image.width <= 0 || image.height <= 0) return true
            val window = Rect()
            image.getWindowVisibleDisplayFrame(window)
            val position = IntArray(2)
            image.getLocationOnScreen(position)
            val ahead = 400 * image.resources.displayMetrics.density
            if (position[1] + image.height >= window.top - ahead && position[1] <= window.bottom + ahead) {
                unobserve()
                job = scope.launch {
                    try {
                        action()
                        complete = true
                    } catch (cancel: CancellationException) {
                        throw cancel
                    } catch (_: Exception) {
                        complete = true
                    }
                }
            }
            return true
        }
        override fun onViewAttachedToWindow(v: View) {
            if (!complete) observe()
        }
        override fun onViewDetachedFromWindow(v: View) {
            unobserve()
            scope.coroutineContext.cancelChildren()
            if (restartOnDetach) complete = false
        }
        fun dispose() {
            unobserve()
            image.removeOnAttachStateChangeListener(this)
            scope.cancel()
        }
    }
}
