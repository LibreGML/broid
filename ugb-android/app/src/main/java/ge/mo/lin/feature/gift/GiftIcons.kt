package ge.mo.lin.feature.gift

import ge.mo.lin.R
import ge.mo.lin.common.network.GiftItem

/** 本地礼物图标：透明底 PNG，禁止方底/圆底底板。 */
object GiftIcons {
    fun localRes(nameOrCode: String): Int {
        val key = nameOrCode.lowercase()
        return when {
            key.contains("castle") || key.contains("城堡") -> R.drawable.ugb_gift_castle
            // 皇冠价仅服务端 ugb_gift.price_diamond（当前 99999）；客户端只展示 API，禁止本地改价。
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

    /** 有本地精修图时优先本地，避免远端方底图盖掉透明素材。 */
    fun preferLocal(gift: GiftItem): Boolean =
        localRes(gift) != R.drawable.gift_icon_holder
}
