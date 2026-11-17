package ge.mo.lin.common.ui

import android.graphics.Outline
import android.util.TypedValue
import android.view.View
import android.view.ViewOutlineProvider
import android.widget.ImageView
import coil.load
import coil.request.CachePolicy
import coil.transform.CircleCropTransformation
import ge.mo.lin.R
import ge.mo.lin.common.config.MediaUrl

/** 全局强制圆形头像：裁剪 + Coil CircleCrop；分档尺寸保证冷启动命中磁盘缓存。 */
object CircularAvatar {
    fun force(view: ImageView) {
        view.scaleType = ImageView.ScaleType.CENTER_CROP
        view.outlineProvider = object : ViewOutlineProvider() {
            override fun getOutline(view: View, outline: Outline) {
                val w = measuredSide(view)
                val h = measuredSide(view, height = true)
                outline.setOval(0, 0, w, h)
            }
        }
        view.clipToOutline = true
        if (view.background == null) {
            view.setBackgroundResource(R.drawable.bg_avatar_circle)
        }
        view.post {
            view.invalidateOutline()
            view.clipToOutline = true
        }
    }

    fun load(
        view: ImageView,
        url: String?,
        placeholder: Int = R.drawable.bg_mine_avatar,
        error: Int = placeholder,
    ) {
        force(view)
        val resolved = MediaUrl.resolve(url)
        if (resolved.isNullOrBlank()) {
            if (view.getTag(R.id.ugb_coil_bound_url) == null && view.drawable != null) {
                return
            }
            view.setTag(R.id.ugb_coil_bound_url, null)
            view.setImageResource(placeholder)
            return
        }
        val side = decodeBucket(view)
        val bindKey = "$resolved#$side"
        if (view.getTag(R.id.ugb_coil_bound_url) == bindKey && view.drawable != null) {
            return
        }
        view.setTag(R.id.ugb_coil_bound_url, bindKey)
        val hadContent = view.drawable != null && view.drawable.constantState != null
        view.load(resolved) {
            size(side)
            transformations(CircleCropTransformation())
            memoryCacheKey("avatar:$bindKey")
            diskCacheKey("avatar:$bindKey")
            memoryCachePolicy(CachePolicy.ENABLED)
            diskCachePolicy(CachePolicy.ENABLED)
            placeholder(placeholder)
            error(error)
            fallback(error)
            allowHardware(false)
            // 磁盘命中时不要再 crossfade，否则重进 App 仍像「重新加载」
            crossfade(!hadContent)
        }
        // 若首绑时尚未 layout（用了默认档），layout 后若档位升高则补一次，仍走同 URL 磁盘缓存
        if (view.width <= 1) {
            view.post {
                val next = decodeBucket(view)
                if (next > side && view.getTag(R.id.ugb_coil_bound_url) == bindKey) {
                    view.setTag(R.id.ugb_coil_bound_url, null)
                    load(view, url, placeholder, error)
                }
            }
        }
    }

    /**
     * 分档解码边长：避免 48→真实宽高导致缓存键抖动、冷启动反复解码。
     * 档位：96 / 128 / 192 / 256 dp。
     */
    private fun decodeBucket(view: View): Int {
        val density = view.resources.displayMetrics.density
        val raw = measuredSide(view).coerceAtLeast(1)
        val bucketsDp = intArrayOf(96, 128, 192, 256)
        val bucket = bucketsDp.firstOrNull { (it * density) >= raw } ?: bucketsDp.last()
        return (bucket * density).toInt().coerceAtLeast(96)
    }

    private fun measuredSide(view: View, height: Boolean = false): Int {
        val measured = if (height) view.height else view.width
        if (measured > 1) return measured
        val lp = if (height) view.layoutParams?.height ?: 0 else view.layoutParams?.width ?: 0
        if (lp > 1) return lp
        return TypedValue.applyDimension(
            TypedValue.COMPLEX_UNIT_DIP,
            48f,
            view.resources.displayMetrics,
        ).toInt().coerceAtLeast(48)
    }
}
