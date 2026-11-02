package ge.mo.lin.common.ui

import android.graphics.Outline
import android.view.View
import android.view.ViewOutlineProvider
import android.widget.ImageView
import coil.request.ImageRequest
import coil.transform.RoundedCornersTransformation

/** 全 App 内容图统一圆角（禁止直角方图）。 */
object RoundedImages {
    const val DEFAULT_DP = 12f

    fun clip(view: View, radiusDp: Float = DEFAULT_DP) {
        val density = view.resources.displayMetrics.density
        val radius = radiusDp * density
        view.outlineProvider = object : ViewOutlineProvider() {
            override fun getOutline(v: View, outline: Outline) {
                outline.setRoundRect(0, 0, v.width, v.height, radius)
            }
        }
        view.clipToOutline = true
    }

    fun ImageRequest.Builder.rounded(radiusDp: Float = DEFAULT_DP): ImageRequest.Builder {
        val px = radiusDp * (
            android.content.res.Resources.getSystem().displayMetrics.density
            )
        return transformations(RoundedCornersTransformation(px))
    }

    fun ImageView.applyRounded(radiusDp: Float = DEFAULT_DP) {
        clip(this, radiusDp)
    }
}
