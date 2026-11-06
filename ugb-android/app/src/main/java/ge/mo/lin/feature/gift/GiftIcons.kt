package ge.mo.lin.feature.gift

import android.widget.ImageView
import ge.mo.lin.R
import ge.mo.lin.common.network.GiftItem

/** Local gift icons from assets/svgassets PNG files; drawable fallbacks for legacy wall codes. */
object GiftIcons {

    fun localRes(nameOrCode: String): Int {
        val key = nameOrCode.lowercase()
        return when {
            key.contains("lv") || key.contains("lv包") || key.contains("包") && key.contains("lv") ->
                R.drawable.gift_icon_holder
            key.contains("castle") || key.contains("城堡") -> R.drawable.ugb_gift_castle
            key.contains("crown") || key.contains("皇冠") -> R.drawable.ugb_gift_crown
            key.contains("balloon") || key.contains("气球") -> R.drawable.ugb_gift_balloon
            key.contains("rocket") || key.contains("火箭") -> R.drawable.ugb_gift_rocket
            key.contains("cake") || key.contains("蛋糕") -> R.drawable.ugb_gift_cake
            key.contains("star") || key.contains("星星") || key.contains("星光") ->
                R.drawable.ugb_gift_star
            key.contains("heart") || key.contains("爱心") || key.contains("小心心") ->
                R.drawable.ugb_gift_heart
            key.contains("rose") || key.contains("玫瑰") -> R.drawable.ugb_gift_rose
            else -> R.drawable.gift_icon_holder
        }
    }

    fun localRes(gift: GiftItem): Int {
        val key = gift.giftCode.ifBlank { gift.name }
        return localRes(key)
    }

    fun preferLocal(gift: GiftItem): Boolean =
        GiftAssetResolver.resolve(gift) != null || localRes(gift) != R.drawable.gift_icon_holder

    fun bind(imageView: ImageView, gift: GiftItem) {
        val path = GiftAssetResolver.iconAssetPath(gift)
        if (path != null) {
            loadAssetPng(imageView, path)
        } else {
            imageView.setImageResource(localRes(gift))
        }
    }

    fun bind(imageView: ImageView, codeOrName: String) {
        val path = GiftAssetResolver.iconAssetPath(codeOrName)
        if (path != null) {
            loadAssetPng(imageView, path)
        } else {
            imageView.setImageResource(localRes(codeOrName))
        }
    }
}
