package ge.mo.lin.feature.mall

import android.graphics.Outline
import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import android.view.ViewOutlineProvider
import android.widget.ImageView
import android.widget.TextView
import androidx.recyclerview.widget.RecyclerView
import coil.load
import coil.transform.CircleCropTransformation
import ge.mo.lin.R
import ge.mo.lin.common.config.MediaUrl
import ge.mo.lin.common.network.MallShopDescriptor

class MallBrandRailAdapter(
    private val onShop: (MallShopDescriptor) -> Unit,
) : RecyclerView.Adapter<MallBrandRailAdapter.VH>() {
    private val items = mutableListOf<MallShopDescriptor>()

    fun submit(list: List<MallShopDescriptor>) {
        items.clear()
        items.addAll(list)
        notifyDataSetChanged()
    }

    override fun getItemCount(): Int = items.size

    override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): VH {
        val view = LayoutInflater.from(parent.context).inflate(R.layout.item_mall_brand_rail, parent, false)
        val radius = 22f * parent.resources.displayMetrics.density
        view.outlineProvider = object : ViewOutlineProvider() {
            override fun getOutline(v: View, outline: Outline) {
                outline.setRoundRect(0, 0, v.width, v.height, radius)
            }
        }
        view.clipToOutline = true
        return VH(view)
    }

    override fun onBindViewHolder(holder: VH, position: Int) = holder.bind(items[position], onShop)

    class VH(view: View) : RecyclerView.ViewHolder(view) {
        private val cover: ImageView = view.findViewById(R.id.coverImage)
        private val logo: ImageView = view.findViewById(R.id.logoImage)
        private val name: TextView = view.findViewById(R.id.nameText)
        private val meta: TextView = view.findViewById(R.id.metaText)
        private val badge: TextView = view.findViewById(R.id.badgeText)

        fun bind(shop: MallShopDescriptor, onShop: (MallShopDescriptor) -> Unit) {
            name.text = shop.name
            val tag = shop.categoryTags.firstOrNull().orEmpty()
            meta.text = shop.collectLabel.ifBlank { tag }
            meta.visibility = if (meta.text.isNullOrBlank()) View.GONE else View.VISIBLE
            val badgeText = shop.badge.ifBlank {
                when (shop.kind.uppercase()) {
                    "DEMO" -> itemView.context.getString(R.string.mall_badge_demo)
                    "COMING_SOON" -> itemView.context.getString(R.string.mall_coming_soon)
                    else -> shop.collectLabel
                }
            }
            badge.visibility = if (badgeText.isBlank()) View.GONE else View.VISIBLE
            badge.text = badgeText
            val coverUrl = MediaUrl.resolve(shop.coverUrl) ?: shop.coverUrl
            val logoUrl = MediaUrl.resolve(shop.logoUrl) ?: shop.logoUrl
            cover.load(coverUrl.ifBlank { null }) {
                placeholder(R.drawable.bg_mine_avatar)
                error(R.drawable.bg_mine_avatar)
            }
            logo.load(logoUrl.ifBlank { coverUrl.ifBlank { null } }) {
                transformations(CircleCropTransformation())
                placeholder(R.drawable.bg_mine_avatar)
                error(R.drawable.bg_mine_avatar)
            }
            itemView.setOnClickListener { onShop(shop) }
        }
    }
}
