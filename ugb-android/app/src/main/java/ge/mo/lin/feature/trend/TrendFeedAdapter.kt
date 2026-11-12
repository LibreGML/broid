package ge.mo.lin.feature.trend

import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import android.widget.ImageView
import android.widget.LinearLayout
import android.widget.TextView
import androidx.recyclerview.widget.RecyclerView
import ge.mo.lin.common.ui.ProgressiveFeedImages
import ge.mo.lin.R
import ge.mo.lin.common.config.MediaUrl
import ge.mo.lin.common.network.TrendItem

/** 话题详情流：对齐广场动态卡（Hi/关注/话题胶囊/图）。 */
class TrendFeedAdapter(
    private val items: List<TrendItem>,
    private val onClick: ((TrendItem) -> Unit)? = null,
    private val onComment: ((TrendItem) -> Unit)? = null,
    private val onShare: ((TrendItem) -> Unit)? = null,
    private val onHi: ((TrendItem) -> Unit)? = null,
    private val onFollow: ((TrendItem) -> Unit)? = null,
) : RecyclerView.Adapter<TrendFeedAdapter.Holder>() {

    class Holder(view: View) : RecyclerView.ViewHolder(view) {
        val avatar: ImageView = view.findViewById(R.id.avatar)
        val nickname: TextView = view.findViewById(R.id.nickname)
        val meta: TextView = view.findViewById(R.id.metaText)
        val content: TextView = view.findViewById(R.id.contentText)
        val topicPill: View = view.findViewById(R.id.topicPill)
        val topicName: TextView = view.findViewById(R.id.topicName)
        val actionPill: View = view.findViewById(R.id.actionPill)
        val hiPill: ImageView = view.findViewById(R.id.hiPill)
        val followPill: TextView = view.findViewById(R.id.followPill)
        val likeButton: ImageView = view.findViewById(R.id.likeButton)
        val likeCount: TextView = view.findViewById(R.id.likesCount)
        val commentButton: TextView = view.findViewById(R.id.commentButton)
        val shareButton: TextView = view.findViewById(R.id.shareButton)
        val imageGrid: LinearLayout = view.findViewById(R.id.imageGrid)
        val voiceSlot: LinearLayout = view.findViewById(R.id.voiceSlot)
        val newbieBadge: TextView = view.findViewById(R.id.newbieBadge)
    }

    override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): Holder {
        val view = LayoutInflater.from(parent.context).inflate(R.layout.item_trend, parent, false)
        return Holder(view)
    }

    override fun getItemCount(): Int = items.size

    override fun onBindViewHolder(holder: Holder, position: Int) {
        val item = items[position]
        holder.itemView.setOnClickListener { onClick?.invoke(item) }
        ProgressiveFeedImages.bind(holder.avatar, MediaUrl.resolve(item.avatarUrl)) {
            holder.avatar.setImageResource(R.drawable.bg_mine_avatar)
        }
        if (item.avatarUrl.isNullOrBlank()) holder.avatar.setImageResource(R.drawable.bg_mine_avatar)
        holder.avatar.scaleType = ImageView.ScaleType.CENTER_CROP
        holder.avatar.clipToOutline = true
        holder.avatar.outlineProvider = object : android.view.ViewOutlineProvider() {
            override fun getOutline(view: View, outline: android.graphics.Outline) {
                outline.setOval(0, 0, view.width, view.height)
            }
        }
        holder.nickname.text = item.nickname
        holder.newbieBadge.visibility = View.GONE
        holder.meta.text = relativeTime(item.createdAt).orEmpty()
        holder.meta.visibility = if (holder.meta.text.isNullOrBlank()) View.GONE else View.VISIBLE
        holder.content.text = displayTrendContent(item.content)
        holder.likeButton.setImageResource(
            if (item.liked) R.drawable.icon_trend_praise else R.drawable.icon_trend_no_praise,
        )
        holder.likeCount.text = item.likesCount.toString()
        holder.commentButton.text = if (item.commentsCount > 0) {
            item.commentsCount.toString()
        } else {
            holder.itemView.context.getString(R.string.trend_comment)
        }
        holder.commentButton.setOnClickListener {
            (onComment ?: onClick)?.invoke(item)
        }
        holder.shareButton.setOnClickListener { onShare?.invoke(item) }
        val topic = Regex("#([^#]{1,24})#").find(item.content)?.groupValues?.get(1)
        holder.topicPill.visibility = if (topic.isNullOrBlank()) View.GONE else View.VISIBLE
        topic?.let { holder.topicName.text = it }
        val me = ge.mo.lin.common.storage.SessionStore().userId
        val isSelf = item.userId.isNotBlank() && item.userId == me
        if (isSelf) {
            holder.actionPill.visibility = View.GONE
            holder.hiPill.setOnClickListener(null)
            holder.followPill.setOnClickListener(null)
        } else {
            holder.actionPill.visibility = View.VISIBLE
            holder.hiPill.visibility = View.VISIBLE
            holder.followPill.visibility = View.VISIBLE
            holder.hiPill.setOnClickListener { onHi?.invoke(item) }
            holder.followPill.text = holder.itemView.context.getString(
                if (item.following) R.string.trend_following else R.string.trend_follow,
            )
            holder.followPill.setTextColor(
                if (item.following) 0xFF9CA3AF.toInt() else 0xFF4D9BF5.toInt(),
            )
            holder.followPill.setOnClickListener { onFollow?.invoke(item) }
        }
        holder.imageGrid.removeAllViews()
        val parts = TrendMedia.parts(item.mediaJson, ge.mo.lin.common.config.ApiConfig.baseUrl)
        val urls = parts.visuals
        if (!TrendVideoUi.bind(holder.imageGrid, urls)) {
            TrendImageGrid.bind(holder.imageGrid, urls, item.likesCount, item.commentsCount)
        }
        TrendVoiceUi.bind(holder.voiceSlot, parts.audioUrl)
    }

    private fun relativeTime(createdAt: String?): String? {
        if (createdAt.isNullOrBlank()) return null
        val timestamp = ge.mo.lin.common.util.parseTimestampMillis(createdAt) ?: return createdAt
        val mins = (System.currentTimeMillis() - timestamp) / 60_000L
        return when {
            mins < 1 -> "刚刚"
            mins < 60 -> "${mins}分钟前"
            mins < 24 * 60 -> "${mins / 60}小时前"
            mins < 30L * 24 * 60 -> "${mins / (24 * 60)}天前"
            else -> createdAt.take(10)
        }
    }
}
