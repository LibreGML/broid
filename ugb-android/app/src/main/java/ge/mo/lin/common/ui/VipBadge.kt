package ge.mo.lin.common.ui

import android.view.View
import android.widget.TextView
import ge.mo.lin.R

/** 尊贵标识：仅未过期会员展示钻级徽章. */
object VipBadge {
    fun bind(view: TextView, active: Boolean, tier: String?) {
        if (!active) {
            view.visibility = View.GONE
            return
        }
        val t = tier.orEmpty().uppercase()
        val (labelRes, bgRes) = when (t) {
            "PURPLE" -> R.string.vip_badge_purple to R.drawable.bg_vip_badge_purple
            "GOLD", "SVIP" -> R.string.vip_badge_gold to R.drawable.bg_vip_badge_gold
            "RED", "VIP" -> R.string.vip_badge_red to R.drawable.bg_vip_badge_red
            "BLUE" -> R.string.vip_badge_blue to R.drawable.bg_vip_badge_blue
            else -> R.string.vip_badge_blue to R.drawable.bg_vip_badge_blue
        }
        view.setBackgroundResource(bgRes)
        view.setText(labelRes)
        view.visibility = View.VISIBLE
    }
}
