package ge.mo.lin.common.media

import android.content.Context
import android.util.TypedValue
import coil.imageLoader
import coil.request.ImageRequest
import ge.mo.lin.common.config.MediaUrl
import ge.mo.lin.common.ui.ProgressiveFeedImages
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext

/**
 * 冷启动 / 重进 App：把高频图提前灌进 Coil 磁盘与内存，
 * 避免「我的」背景、头像、语聊封面首屏再走网络。
 */
object ImageWarmup {
    private const val PREF = "ugb_image_warmup_v1"
    private const val KEY_AVATAR = "avatar"
    private const val KEY_BACKGROUND = "background"

    fun rememberProfile(context: Context, avatarUrl: String?, backgroundUrl: String?) {
        val prefs = context.applicationContext.getSharedPreferences(PREF, Context.MODE_PRIVATE)
        prefs.edit()
            .putString(KEY_AVATAR, avatarUrl?.trim().orEmpty())
            .putString(KEY_BACKGROUND, backgroundUrl?.trim().orEmpty())
            .apply()
    }

    fun clear(context: Context) {
        context.applicationContext.getSharedPreferences(PREF, Context.MODE_PRIVATE).edit().clear().apply()
    }

    /** 启动瞬间：用上次记住的资料图预热（不依赖网络）。 */
    fun prefetchRememberedProfile(context: Context) {
        val prefs = context.applicationContext.getSharedPreferences(PREF, Context.MODE_PRIVATE)
        prefetch(
            context,
            prefs.getString(KEY_AVATAR, null),
            prefs.getString(KEY_BACKGROUND, null),
        )
    }

    fun prefetch(context: Context, vararg rawUrls: String?) {
        val app = context.applicationContext
        val density = app.resources.displayMetrics.density
        val avatarSide = TypedValue.applyDimension(TypedValue.COMPLEX_UNIT_DIP, 128f, app.resources.displayMetrics).toInt()
        val screenW = app.resources.displayMetrics.widthPixels.coerceAtLeast(720)
        val bgH = (280f * density).toInt().coerceAtLeast(320)
        val coverSide = TypedValue.applyDimension(TypedValue.COMPLEX_UNIT_DIP, 180f, app.resources.displayMetrics).toInt()
        val loader = app.imageLoader
        rawUrls.mapNotNull { MediaUrl.resolve(it)?.takeIf(String::isNotBlank) }
            .distinct()
            .forEach { resolved ->
                val feed = ProgressiveFeedImages.feedUrl(resolved)
                val detail = ProgressiveFeedImages.sizedPreviewUrl(resolved, 720)
                // 头像原图（CircularAvatar 用原 URL + 分档尺寸）
                loader.enqueue(
                    ImageRequest.Builder(app)
                        .data(resolved)
                        .size(avatarSide)
                        .build(),
                )
                // 列表/封面 360
                loader.enqueue(
                    ImageRequest.Builder(app)
                        .data(feed)
                        .size(coverSide)
                        .build(),
                )
                // 「我的」背景 / 语聊房大图 720
                loader.enqueue(
                    ImageRequest.Builder(app)
                        .data(detail)
                        .size(screenW, bgH)
                        .build(),
                )
            }
    }

    /** 语聊房麦位头像批量预热。 */
    fun prefetchAvatars(context: Context, urls: Collection<String?>, sideDp: Float = 96f) {
        val app = context.applicationContext
        val side = TypedValue.applyDimension(TypedValue.COMPLEX_UNIT_DIP, sideDp, app.resources.displayMetrics).toInt()
        val loader = app.imageLoader
        urls.mapNotNull { MediaUrl.resolve(it)?.takeIf(String::isNotBlank) }
            .distinct()
            .forEach { resolved ->
                loader.enqueue(
                    ImageRequest.Builder(app)
                        .data(resolved)
                        .size(side)
                        .build(),
                )
            }
    }

    suspend fun prefetchBlocking(context: Context, vararg rawUrls: String?) = withContext(Dispatchers.IO) {
        prefetch(context, *rawUrls)
    }
}
