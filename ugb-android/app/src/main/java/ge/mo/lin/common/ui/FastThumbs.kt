package ge.mo.lin.common.ui

import android.widget.ImageView
import coil.load
import coil.request.CachePolicy
import ge.mo.lin.R
import ge.mo.lin.common.config.MediaUrl

/**
 * 形象照 / 宫格缩略图：固定走 ugb_preview=360，稳定缓存键，同 URL 不重绑。
 * 点开大图仍用原 URL（ImageViewer Quality.FULL）。
 */
object FastThumbs {
    fun bind(
        image: ImageView,
        rawUrl: String?,
        placeholder: Int = R.drawable.bg_mine_avatar,
        edge: Int = 360,
        sidePx: Int = 0,
    ) {
        val resolved = MediaUrl.resolve(rawUrl)
        if (resolved.isNullOrBlank()) {
            image.setTag(R.id.ugb_coil_bound_url, null)
            image.setImageResource(placeholder)
            return
        }
        val requestUrl = ProgressiveFeedImages.sizedPreviewUrl(resolved, edge)
        if (image.getTag(R.id.ugb_coil_bound_url) == requestUrl && image.drawable != null) return
        val had = image.drawable != null
        image.setTag(R.id.ugb_coil_bound_url, requestUrl)
        val side = when {
            sidePx > 0 -> sidePx
            image.width > 1 -> image.width
            image.layoutParams?.width ?: 0 > 1 -> image.layoutParams.width
            else -> (120f * image.resources.displayMetrics.density).toInt()
        }
        image.load(requestUrl) {
            size(side.coerceAtLeast(96))
            memoryCacheKey("thumb:$requestUrl:$side")
            diskCacheKey("thumb:$requestUrl:$side")
            memoryCachePolicy(CachePolicy.ENABLED)
            diskCachePolicy(CachePolicy.ENABLED)
            placeholder(placeholder)
            error(placeholder)
            fallback(placeholder)
            crossfade(!had)
        }
    }
}
