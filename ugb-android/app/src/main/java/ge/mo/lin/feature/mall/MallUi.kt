package ge.mo.lin.feature.mall

import android.app.Activity
import android.view.View
import android.widget.ImageView
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import coil.load
import ge.mo.lin.R
import ge.mo.lin.common.config.ApiConfig
import ge.mo.lin.common.config.MediaUrl
import ge.mo.lin.common.ui.RoundedImages
import ge.mo.lin.common.ui.RoundedImages.rounded

/** 商城原生页共用：图片解析（媒体路径 / 打包 img/）+ 四角圆角加载 + 状态栏占位。 */
internal object MallUi {
    /** 本地方块商品图（assets/h5/img/mall_cup.webp），避免透明圆形 LOGO 嵌在方卡里发虚。 */
    const val SQUARE_PRODUCT_ICON = "img/mall_cup.webp"

    fun imageUrl(raw: String): String? {
        val v = raw.trim()
        if (v.isEmpty()) return null
        ShopImageSourcePolicy.resolve(v, ApiConfig.baseUrl)?.let { return it }
        return MediaUrl.resolve(v)?.takeIf { it.startsWith("https://") }
    }

    fun loadRounded(view: ImageView, raw: String, radiusDp: Float = 12f) {
        RoundedImages.clip(view, radiusDp)
        val url = imageUrl(raw) ?: imageUrl(SQUARE_PRODUCT_ICON)
        if (url == null) {
            view.setImageResource(R.drawable.ugb_mine_icon_mall)
            return
        }
        view.scaleType = ImageView.ScaleType.CENTER_CROP
        view.load(url) {
            crossfade(true)
            rounded(radiusDp)
            error(R.drawable.ugb_mine_icon_mall)
            placeholder(R.drawable.ugb_mine_icon_mall)
        }
    }

    /** UGB 自营货架强制用本地方块图；入驻店仍走服务端 iconUrl。 */
    fun loadProductIcon(view: ImageView, iconUrl: String, officialShelf: Boolean, radiusDp: Float = 14f) {
        val raw = if (officialShelf) SQUARE_PRODUCT_ICON else iconUrl.ifBlank { SQUARE_PRODUCT_ICON }
        loadRounded(view, raw, radiusDp)
    }

    /** 顶部状态栏占位 + 底部导航栏留白。 */
    fun applyInsets(activity: Activity, root: View, statusBarSpace: View, bottomTarget: View? = null) {
        ViewCompat.setOnApplyWindowInsetsListener(root) { _, insets ->
            val bars = insets.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout())
            statusBarSpace.layoutParams = statusBarSpace.layoutParams.also { it.height = bars.top }
            statusBarSpace.requestLayout()
            val target = bottomTarget ?: root
            target.setPadding(target.paddingLeft, target.paddingTop, target.paddingRight, bars.bottom)
            insets
        }
        ViewCompat.requestApplyInsets(root)
        activity.window?.decorView?.let { ViewCompat.requestApplyInsets(it) }
    }

    fun newRequestId(): String = "mall_" + java.util.UUID.randomUUID().toString().replace("-", "")
}
