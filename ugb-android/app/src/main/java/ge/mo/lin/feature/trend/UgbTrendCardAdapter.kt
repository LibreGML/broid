package ge.mo.lin.feature.trend

import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import android.widget.ImageView
import android.widget.TextView
import androidx.recyclerview.widget.DiffUtil
import androidx.recyclerview.widget.ListAdapter
import androidx.recyclerview.widget.RecyclerView
import coil.load
import ge.mo.lin.R
import ge.mo.lin.common.config.MediaUrl
import ge.mo.lin.common.network.TrendItem
import ge.mo.lin.common.ui.CenteredChipTextView

/** 我的 / 他人主页共用的动态杂志卡列表。 */
class UgbTrendCardAdapter(
    private val onOpen: (TrendItem) -> Unit,
    private val onDelete: ((TrendItem) -> Unit)? = null,
) : ListAdapter<TrendItem, UgbTrendCardAdapter.Holder>(DIFF) {

    class Holder(view: View) : RecyclerView.ViewHolder(view) {
        val heroRow: View = view.findViewById(R.id.trendHeroRow)
        val heroWell: View = view.findViewById(R.id.trendHeroWell)
        val hero: ImageView = view.findViewById(R.id.trendHero)
        val heroContent: TextView = view.findViewById(R.id.trendHeroContent)
        val heroTime: TextView = view.findViewById(R.id.trendHeroTime)
        val heroCity: CenteredChipTextView = view.findViewById(R.id.trendHeroCity)
        val heroWideFrame: View = view.findViewById(R.id.trendHeroWideFrame)
        val heroWideWell: View = view.findViewById(R.id.trendHeroWideWell)
        val heroWide: ImageView = view.findViewById(R.id.trendHeroWide)
        val mediaRow: View = view.findViewById(R.id.trendMediaRow)
        val cells: List<View> = listOf(
            view.findViewById(R.id.trendCell1),
            view.findViewById(R.id.trendCell2),
            view.findViewById(R.id.trendCell3),
        )
        val thumbs: List<ImageView> = listOf(
            view.findViewById(R.id.trendThumb1),
            view.findViewById(R.id.trendThumb2),
            view.findViewById(R.id.trendThumb3),
        )
        val moreBadge: TextView = view.findViewById(R.id.trendMoreBadge)
        val content: TextView = view.findViewById(R.id.trendContent)
        val metaRow: View = view.findViewById(R.id.trendMetaRow)
        val timeChip: TextView = view.findViewById(R.id.trendTimeChip)
        val cityChip: CenteredChipTextView = view.findViewById(R.id.trendCityChip)
        val deleteBtn: TextView = view.findViewById(R.id.trendDelete)
        val likeChip: TextView = view.findViewById(R.id.trendLikeChip)
        val commentChip: TextView = view.findViewById(R.id.trendCommentChip)
    }

    override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): Holder {
        val view = LayoutInflater.from(parent.context).inflate(R.layout.item_mine_trend_card, parent, false)
        return Holder(view)
    }

    override fun onBindViewHolder(holder: Holder, position: Int) {
        val item = getItem(position)
        val allUrls = parseTrendImages(item.mediaJson)
        val density = holder.itemView.resources.displayMetrics.density
        val radiusPx = 14f * density
        roundMediaWell(holder.heroWell, radiusPx)
        roundMediaWell(holder.heroWideWell, radiusPx)
        holder.cells.forEach { roundMediaWell(it, radiusPx) }

        val relative = formatTrendTime(item.createdAt)
        val city = item.city.trim()
        holder.likeChip.text = "赞 ${item.likesCount.coerceAtLeast(0)}"
        holder.commentChip.text = "评 ${item.commentsCount.coerceAtLeast(0)}"

        when {
            allUrls.isEmpty() -> {
                holder.heroRow.visibility = View.GONE
                holder.heroWideFrame.visibility = View.GONE
                holder.mediaRow.visibility = View.GONE
                holder.moreBadge.visibility = View.GONE
                bindFooterText(holder, item.content, relative, city, topMarginDp = 0f, density = density)
            }
            allUrls.size == 1 -> {
                holder.mediaRow.visibility = View.GONE
                holder.moreBadge.visibility = View.GONE
                showPortraitHero(
                    holder, allUrls[0], item.content, relative, city,
                    detectLandscape = true, density = density,
                )
            }
            else -> {
                holder.heroRow.visibility = View.GONE
                holder.heroWideFrame.visibility = View.GONE
                holder.mediaRow.visibility = View.VISIBLE
                val shown = allUrls.take(3)
                holder.cells.forEachIndexed { index, cell ->
                    val url = shown.getOrNull(index)
                    if (url == null) {
                        cell.visibility = View.GONE
                    } else {
                        cell.visibility = View.VISIBLE
                        bindFitThumb(holder.thumbs[index], url)
                    }
                }
                val extra = allUrls.size - 3
                if (extra > 0) {
                    holder.moreBadge.visibility = View.VISIBLE
                    holder.moreBadge.text = "+$extra"
                } else {
                    holder.moreBadge.visibility = View.GONE
                }
                bindFooterText(holder, item.content, relative, city, topMarginDp = 12f, density = density)
            }
        }

        val canDelete = onDelete != null
        holder.deleteBtn.visibility = if (canDelete) View.VISIBLE else View.GONE
        if (canDelete) {
            holder.deleteBtn.setOnClickListener { onDelete?.invoke(item) }
        } else {
            holder.deleteBtn.setOnClickListener(null)
        }
        holder.itemView.setOnClickListener { onOpen(item) }
    }

    private fun showPortraitHero(
        holder: Holder,
        url: String,
        content: String,
        relative: String,
        city: String,
        detectLandscape: Boolean = false,
        density: Float = 1f,
    ) {
        holder.heroRow.visibility = View.VISIBLE
        holder.heroWideFrame.visibility = View.GONE
        holder.content.visibility = View.GONE
        holder.metaRow.visibility = View.VISIBLE
        holder.timeChip.visibility = View.GONE
        holder.cityChip.visibility = View.GONE
        holder.heroContent.visibility = if (content.isBlank()) View.INVISIBLE else View.VISIBLE
        holder.heroContent.text = content
        holder.heroTime.visibility = if (relative.isBlank()) View.GONE else View.VISIBLE
        holder.heroTime.text = relative
        holder.heroCity.visibility = if (city.isBlank()) View.GONE else View.VISIBLE
        if (city.isNotBlank()) holder.heroCity.text = city
        holder.hero.scaleType = ImageView.ScaleType.FIT_CENTER
        val heroW = holder.hero.width.coerceAtLeast(holder.hero.layoutParams?.width ?: 0).coerceAtLeast(1)
        val heroH = holder.hero.height.coerceAtLeast(holder.hero.layoutParams?.height ?: 0).coerceAtLeast(1)
        holder.hero.load(url) {
            size(heroW.coerceAtLeast(320), heroH.coerceAtLeast(320))
            crossfade(true)
            allowHardware(false)
            placeholder(R.drawable.bg_mine_trend_media_well)
            error(R.drawable.bg_mine_trend_media_well)
            if (detectLandscape) {
                listener(
                    onSuccess = { _, result ->
                        val d = result.drawable ?: return@listener
                        val iw = d.intrinsicWidth.coerceAtLeast(1)
                        val ih = d.intrinsicHeight.coerceAtLeast(1)
                        if (iw >= ih) {
                            holder.itemView.post {
                                showLandscapeHero(holder, url, content, relative, city, density)
                            }
                        }
                    },
                )
            }
        }
    }

    private fun showLandscapeHero(
        holder: Holder,
        url: String,
        content: String,
        relative: String,
        city: String,
        density: Float,
    ) {
        holder.heroRow.visibility = View.GONE
        holder.heroWideFrame.visibility = View.VISIBLE
        bindFitThumb(holder.heroWide, url)
        bindFooterText(holder, content, relative, city, topMarginDp = 12f, density = density)
    }

    private fun bindFooterText(
        holder: Holder,
        content: String,
        relative: String,
        city: String,
        topMarginDp: Float,
        density: Float,
    ) {
        holder.metaRow.visibility = View.VISIBLE
        holder.content.visibility = if (content.isBlank()) View.GONE else View.VISIBLE
        holder.content.text = content
        val contentLp = holder.content.layoutParams as? ViewGroup.MarginLayoutParams
        if (contentLp != null) {
            contentLp.topMargin = (topMarginDp * density).toInt()
            holder.content.layoutParams = contentLp
        }
        holder.timeChip.visibility = if (relative.isBlank()) View.GONE else View.VISIBLE
        holder.timeChip.text = relative
        holder.cityChip.visibility = if (city.isBlank()) View.GONE else View.VISIBLE
        if (city.isNotBlank()) holder.cityChip.text = city
    }

    private fun roundMediaWell(view: View, radiusPx: Float) {
        view.clipToOutline = true
        view.outlineProvider = object : android.view.ViewOutlineProvider() {
            override fun getOutline(v: View, outline: android.graphics.Outline) {
                outline.setRoundRect(0, 0, v.width.coerceAtLeast(1), v.height.coerceAtLeast(1), radiusPx)
            }
        }
    }

    private fun bindFitThumb(image: ImageView, url: String) {
        image.scaleType = ImageView.ScaleType.FIT_CENTER
        val w = image.width.coerceAtLeast(image.layoutParams?.width ?: 0).coerceAtLeast(1)
        val h = image.height.coerceAtLeast(image.layoutParams?.height ?: 0).coerceAtLeast(1)
        image.load(url) {
            size(w.coerceAtLeast(160), h.coerceAtLeast(160))
            crossfade(true)
            placeholder(R.drawable.bg_mine_trend_media_well)
            error(R.drawable.bg_mine_trend_media_well)
        }
    }

    companion object {
        private val DIFF = object : DiffUtil.ItemCallback<TrendItem>() {
            override fun areItemsTheSame(oldItem: TrendItem, newItem: TrendItem) = oldItem.id == newItem.id
            override fun areContentsTheSame(oldItem: TrendItem, newItem: TrendItem) = oldItem == newItem
        }

        fun parseTrendImages(mediaJson: String): List<String> {
            if (mediaJson.isBlank()) return emptyList()
            val raw = runCatching {
                val arr = org.json.JSONArray(mediaJson)
                (0 until arr.length()).mapNotNull { i ->
                    arr.optString(i)?.trim()?.takeIf { it.isNotBlank() }
                }
            }.getOrDefault(emptyList())
            return raw.mapNotNull { url ->
                val path = runCatching { java.net.URI(url).path.orEmpty().lowercase() }.getOrDefault("")
                when {
                    path.endsWith(".mp4") -> null
                    listOf(".m4a", ".aac", ".mp3", ".amr", ".3gp", ".wav").any { path.endsWith(it) } -> null
                    else -> MediaUrl.resolve(url)
                }
            }.filterNotNull()
        }

        fun formatTrendTime(raw: String?): String {
            if (raw.isNullOrBlank()) return ""
            val instant = runCatching {
                java.time.Instant.parse(raw)
            }.recoverCatching {
                java.time.LocalDateTime.parse(raw.take(19), java.time.format.DateTimeFormatter.ofPattern("yyyy-MM-dd'T'HH:mm:ss"))
                    .atZone(java.time.ZoneId.systemDefault()).toInstant()
            }.recoverCatching {
                java.time.LocalDateTime.parse(raw.take(19), java.time.format.DateTimeFormatter.ofPattern("yyyy-MM-dd HH:mm:ss"))
                    .atZone(java.time.ZoneId.systemDefault()).toInstant()
            }.getOrNull() ?: return ""
            val minutes = java.time.Duration.between(instant, java.time.Instant.now()).toMinutes()
            return when {
                minutes < 1 -> "刚刚"
                minutes < 60 -> "${minutes}分钟前"
                minutes < 60 * 24 -> "${minutes / 60}小时前"
                minutes < 60 * 24 * 7 -> "${minutes / (60 * 24)}天前"
                else -> {
                    val z = instant.atZone(java.time.ZoneId.systemDefault())
                    "%d-%02d-%02d".format(z.year, z.monthValue, z.dayOfMonth)
                }
            }
        }
    }
}
