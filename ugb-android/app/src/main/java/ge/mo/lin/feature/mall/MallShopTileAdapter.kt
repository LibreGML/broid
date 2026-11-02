package ge.mo.lin.feature.mall

import android.graphics.Color
import android.graphics.Outline
import android.graphics.drawable.GradientDrawable
import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import android.view.ViewOutlineProvider
import android.widget.ImageView
import android.widget.TextView
import androidx.recyclerview.widget.RecyclerView
import coil.load
import ge.mo.lin.R
import ge.mo.lin.common.config.MediaUrl
import ge.mo.lin.common.network.MallShopDescriptor

/** Hub 店卡：封面/角标/配色全部来自 Descriptor，禁止 shop.code 硬编码。 */
class MallShopTileAdapter(
    private val onShop: (MallShopDescriptor) -> Unit,
) : RecyclerView.Adapter<MallShopTileAdapter.VH>() {
    private val items = mutableListOf<MallShopDescriptor>()

    fun submit(list: List<MallShopDescriptor>) {
        items.clear()
        items.addAll(list)
        notifyDataSetChanged()
    }

    override fun getItemCount(): Int = items.size

    override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): VH {
        val view = LayoutInflater.from(parent.context).inflate(R.layout.item_mall_shop_tile, parent, false)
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
        private val name: TextView = view.findViewById(R.id.nameText)
        private val slogan: TextView = view.findViewById(R.id.sloganText)
        private val badge: TextView = view.findViewById(R.id.badgeText)

        fun bind(shop: MallShopDescriptor, onShop: (MallShopDescriptor) -> Unit) {
            name.text = shop.name
            slogan.text = shop.slogan.ifBlank {
                shop.categoryTags.joinToString(" · ").ifBlank { shop.collectLabel }
            }
            // 角标：优先服务端 badge；仅当服务端未给时用 kind 的通用文案（非店铺码）
            val badgeText = shop.badge.ifBlank {
                when (shop.kind.uppercase()) {
                    "DEMO" -> itemView.context.getString(R.string.mall_badge_instance)
                    "COMING_SOON" -> itemView.context.getString(R.string.mall_coming_soon)
                    else -> ""
                }
            }
            badge.visibility = if (badgeText.isBlank()) View.GONE else View.VISIBLE
            badge.text = badgeText
            bindCover(shop)
            itemView.setOnClickListener { onShop(shop) }
        }

        private fun bindCover(shop: MallShopDescriptor) {
            val fallback = themeGradient(shop.themeColor, shop.connector.params.accentColor)
            cover.setImageDrawable(fallback)
            // 封面优先 coverUrl；空则尝试 logoUrl（运营只配了店标也能露脸）
            val loadUrl = resolveShopImage(shop.coverUrl) ?: resolveShopImage(shop.logoUrl)
            if (loadUrl == null) return
            cover.load(loadUrl) {
                crossfade(true)
                error(fallback)
            }
        }

        /** http(s)/file / MediaUrl(/api/...)；img/ 走本地 H5 assets。 */
        private fun resolveShopImage(raw: String): String? {
            val trimmed = raw.trim()
            if (trimmed.isEmpty()) return null
            val resolved = MediaUrl.resolve(trimmed) ?: trimmed
            val v = resolved.trim()
            when {
                v.startsWith("http://") || v.startsWith("https://") || v.startsWith("file://") -> return v
                v.startsWith("img/") || v.startsWith("h5/img/") -> {
                    val rel = v.removePrefix("h5/")
                    return "file:///android_asset/h5/$rel"
                }
                else -> return null
            }
        }

        private fun themeGradient(theme: String, accentRaw: String): GradientDrawable {
            val base = parseColor(theme, Color.parseColor("#6B5CFF"))
            val accent = if (accentRaw.isNotBlank()) {
                parseColor(accentRaw, lighten(base))
            } else {
                lighten(base)
            }
            return GradientDrawable(
                GradientDrawable.Orientation.TL_BR,
                intArrayOf(base, accent),
            ).apply { shape = GradientDrawable.RECTANGLE }
        }

        private fun parseColor(raw: String, fallback: Int): Int =
            runCatching { Color.parseColor(raw.trim()) }.getOrElse { fallback }

        private fun lighten(color: Int): Int = Color.argb(
            255,
            (Color.red(color) + 40).coerceAtMost(255),
            (Color.green(color) + 18).coerceAtMost(255),
            (Color.blue(color) + 28).coerceAtMost(255),
        )
    }
}
