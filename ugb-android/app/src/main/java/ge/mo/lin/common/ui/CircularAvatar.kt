package ge.mo.lin.common.ui

import android.graphics.Outline
import android.util.TypedValue
import android.view.View
import android.view.ViewOutlineProvider
import android.widget.ImageView
import coil.load
import coil.transform.CircleCropTransformation
import ge.mo.lin.R
import ge.mo.lin.common.config.MediaUrl

/** 全局强制圆形头像：裁剪 + Coil CircleCrop，杜绝黑方块。 */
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
        // 背景只作占位底色，加载成功后 src 盖住它；勿用会盖住图片的前景。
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
            view.setImageResource(placeholder)
            return
        }
        val side = measuredSide(view).coerceAtLeast(48)
        view.load(resolved) {
            size(side)
            transformations(CircleCropTransformation())
            placeholder(placeholder)
            error(error)
            fallback(error)
            allowHardware(false)
            crossfade(true)
        }
    }

    /** 布局未完成时用 layoutParams / 默认 48dp，避免 1×1 裁剪把图裁没。 */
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
