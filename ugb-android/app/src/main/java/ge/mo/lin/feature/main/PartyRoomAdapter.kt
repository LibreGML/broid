package ge.mo.lin.feature.main

import android.graphics.Color
import android.graphics.Outline
import android.graphics.drawable.GradientDrawable
import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import android.view.ViewOutlineProvider
import android.widget.ImageView
import androidx.recyclerview.widget.DiffUtil
import androidx.recyclerview.widget.ListAdapter
import androidx.recyclerview.widget.RecyclerView
import coil.load
import ge.mo.lin.R
import ge.mo.lin.common.network.PartyCategory
import ge.mo.lin.common.network.PartyRoom
import ge.mo.lin.databinding.ItemPartyRoomBinding
import kotlin.math.absoluteValue

class PartyRoomAdapter(
    private val onRoomClick: (PartyRoom) -> Unit,
) : ListAdapter<PartyRoom, PartyRoomAdapter.RoomViewHolder>(RoomDiff) {
    private var categories = emptyMap<String, PartyCategory>()

    fun setCategories(items: List<PartyCategory>) {
        val updated = items.associateBy(PartyCategory::id)
        if (updated == categories) return
        categories = updated
        notifyItemRangeChanged(0, itemCount, PAYLOAD_CATEGORY)
    }

    override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): RoomViewHolder = RoomViewHolder(
        ItemPartyRoomBinding.inflate(LayoutInflater.from(parent.context), parent, false)
    )

    override fun onBindViewHolder(holder: RoomViewHolder, position: Int) {
        holder.bind(getItem(position), categories[getItem(position).category], position)
    }

    override fun onBindViewHolder(holder: RoomViewHolder, position: Int, payloads: MutableList<Any>) {
        if (payloads.contains(PAYLOAD_CATEGORY)) {
            holder.bindCategory(getItem(position), categories[getItem(position).category])
        } else {
            super.onBindViewHolder(holder, position, payloads)
        }
    }

    inner class RoomViewHolder(
        private val binding: ItemPartyRoomBinding,
    ) : RecyclerView.ViewHolder(binding.root) {
        fun bind(room: PartyRoom, category: PartyCategory?, @Suppress("UNUSED_PARAMETER") position: Int) = with(binding) {
            root.setOnClickListener { onRoomClick(room) }
            roomFrame.visibility = View.GONE
            roomFrame.setImageDrawable(null)
            exposureBadge.visibility = View.GONE
            exposureBadge.setImageDrawable(null)
            val hasCover = !room.coverUrl.isNullOrBlank()
            if (hasCover) {
                cover.visibility = View.VISIBLE
                coverScrim.visibility = View.VISIBLE
                homeRoomChildCl.background = null
                roundCard(homeRoomChildCl, radiusDp = 14f)
                roundCover(cover, radiusDp = 14f)
                val resolved = ge.mo.lin.common.config.MediaUrl.resolve(room.coverUrl)
                val feed = ge.mo.lin.common.ui.ProgressiveFeedImages.feedUrl(resolved ?: "")
                if (cover.getTag(R.id.ugb_coil_bound_url) != feed || cover.drawable == null) {
                    cover.setTag(R.id.ugb_coil_bound_url, feed)
                    val side = (180f * itemView.resources.displayMetrics.density).toInt()
                    cover.load(feed) {
                        size(side)
                        memoryCacheKey("party-cover:$feed")
                        diskCacheKey("party-cover:$feed")
                        crossfade(cover.drawable == null)
                        placeholder(R.drawable.bg_voice_room_cover)
                        fallback(R.drawable.bg_voice_room_cover)
                        error(R.drawable.bg_voice_room_cover)
                    }
                }
                listeners.setTextColor(0xE6181818.toInt())
            } else {
                cover.visibility = View.GONE
                cover.setTag(R.id.ugb_coil_bound_url, null)
                cover.setImageDrawable(null)
                coverScrim.visibility = View.GONE
                applyRandomGradient(homeRoomChildCl, room.id)
                listeners.setTextColor(0x99181818.toInt())
            }
            // 公告仅在语聊房内展示；宫格左上角改为房间名
            title.visibility = View.GONE
            announcement.visibility = View.GONE
            bindRoomNameTag(room)
            bindPreviewMembers(room)
        }

        private fun bindPreviewMembers(room: PartyRoom) = with(binding) {
            avatarList.removeAllViews()
            val closed = room.status.equals("CLOSED", true) || room.status.equals("ENDED", true)
            if (closed) {
                avatarList.visibility = View.GONE
                listeners.visibility = View.VISIBLE
                listeners.text = itemView.context.getString(R.string.home_recent_room_closed)
                return@with
            }
            val remote = room.previewMembers.take(4).ifEmpty { listOfNotNull(room.owner) }
            val fillerRes = intArrayOf(
                R.drawable.ugb_preview_avatar_1,
                R.drawable.ugb_preview_avatar_2,
                R.drawable.ugb_preview_avatar_3,
            )
            val targetCount = when {
                room.listenerCount >= 4 -> 4
                room.listenerCount >= 2 -> room.listenerCount
                else -> 3
            }.coerceAtMost(4)
            listeners.visibility = View.VISIBLE
            listeners.text = room.listenerCount.coerceAtLeast(1).toString()
            avatarList.visibility = View.VISIBLE
            val density = itemView.resources.displayMetrics.density
            val size = (18f * density + 0.5f).toInt()
            val overlap = (7f * density + 0.5f).toInt()
            val border = (1f * density + 0.5f).toInt().coerceAtLeast(1)
            repeat(targetCount) { index ->
                val frame = android.widget.FrameLayout(itemView.context).apply {
                    layoutParams = android.widget.LinearLayout.LayoutParams(
                        size + border * 2,
                        size + border * 2,
                    ).also { lp ->
                        if (index > 0) lp.marginStart = -overlap
                    }
                    foregroundGravity = android.view.Gravity.CENTER
                    setBackgroundColor(Color.WHITE)
                    ovalCover(this)
                    setPadding(border, border, border, border)
                    clipToPadding = true
                }
                val iv = ImageView(itemView.context).apply {
                    layoutParams = android.widget.FrameLayout.LayoutParams(size, size)
                    scaleType = ImageView.ScaleType.CENTER_CROP
                    ovalCover(this)
                }
                val member = remote.getOrNull(index)
                if (member != null && !member.avatarUrl.isNullOrBlank()) {
                    ge.mo.lin.common.ui.CircularAvatar.load(
                        iv,
                        member.avatarUrl,
                        placeholder = fillerRes[index % fillerRes.size],
                    )
                } else {
                    ge.mo.lin.common.ui.CircularAvatar.force(iv)
                    iv.setImageResource(fillerRes[index % fillerRes.size])
                }
                frame.addView(iv)
                avatarList.addView(frame)
            }
        }

        fun bindCategory(room: PartyRoom, @Suppress("UNUSED_PARAMETER") category: PartyCategory?) {
            bindRoomNameTag(room)
        }

        private fun bindRoomNameTag(room: PartyRoom) = with(binding) {
            val name = room.title.trim()
            if (name.isBlank()) {
                category.visibility = View.GONE
            } else {
                category.visibility = View.VISIBLE
                category.text = name
            }
        }
    }

    private object RoomDiff : DiffUtil.ItemCallback<PartyRoom>() {
        override fun areItemsTheSame(oldItem: PartyRoom, newItem: PartyRoom) = oldItem.id == newItem.id
        override fun areContentsTheSame(oldItem: PartyRoom, newItem: PartyRoom) = oldItem == newItem
    }

    private companion object {
        const val PAYLOAD_CATEGORY = "category"

        /** 浅色马卡龙渐变池：按房间 id 稳定取色，视觉上「随机」。 */
        private val PASTEL_PAIRS = arrayOf(
            intArrayOf(0xFFFFE4EC.toInt(), 0xFFFFF7FA.toInt()),
            intArrayOf(0xFFE8FFF4.toInt(), 0xFFF7FFFB.toInt()),
            intArrayOf(0xFFE8F4FF.toInt(), 0xFFF7FBFF.toInt()),
            intArrayOf(0xFFFFF0E4.toInt(), 0xFFFFF8F2.toInt()),
            intArrayOf(0xFFF3E8FF.toInt(), 0xFFFAF5FF.toInt()),
            intArrayOf(0xFFE8FFFB.toInt(), 0xFFF5FFFD.toInt()),
            intArrayOf(0xFFFFE8F6.toInt(), 0xFFFFF5FA.toInt()),
            intArrayOf(0xFFEAF0FF.toInt(), 0xFFF7F9FF.toInt()),
            intArrayOf(0xFFFFF5E0.toInt(), 0xFFFFFBF0.toInt()),
            intArrayOf(0xFFE5F8FF.toInt(), 0xFFF4FCFF.toInt()),
            intArrayOf(0xFFF0FFE8.toInt(), 0xFFF8FFF4.toInt()),
            intArrayOf(0xFFFFEDEB.toInt(), 0xFFFFF8F7.toInt()),
        )

        fun applyRandomGradient(view: View, roomId: String) {
            // Int.MIN_VALUE 的 absoluteValue 仍是负数，取模会越界崩溃；用掩码保证非负。
            val pair = PASTEL_PAIRS[(roomId.hashCode() and Int.MAX_VALUE) % PASTEL_PAIRS.size]
            val radius = 14f * view.resources.displayMetrics.density
            view.background = GradientDrawable(
                GradientDrawable.Orientation.TL_BR,
                pair,
            ).apply {
                cornerRadius = radius
            }
            roundCard(view, radiusDp = 14f)
        }

        fun roundCard(view: View, radiusDp: Float) {
            val radiusPx = radiusDp * view.resources.displayMetrics.density
            view.outlineProvider = object : ViewOutlineProvider() {
                override fun getOutline(v: View, outline: Outline) {
                    outline.setRoundRect(0, 0, v.width, v.height, radiusPx)
                }
            }
            view.clipToOutline = true
        }
    }
}

/** 房间角标：仅女神/男神标签。 */
internal fun displayCategoryLabel(category: PartyCategory?, roomCategory: String): String {
    val id = category?.id?.takeIf { it.isNotBlank() } ?: roomCategory
    val raw = category?.label?.takeIf { it.isNotBlank() } ?: roomCategory
    return ge.mo.lin.feature.voiceroom.PartyRoomCategories.displayLabel(id, raw)
}

private fun roundCover(view: View, radiusDp: Float) {
    val radiusPx = radiusDp * view.resources.displayMetrics.density
    view.outlineProvider = object : ViewOutlineProvider() {
        override fun getOutline(v: View, outline: Outline) {
            outline.setRoundRect(0, 0, v.width, v.height, radiusPx)
        }
    }
    view.clipToOutline = true
}

private fun ovalCover(view: View) {
    view.outlineProvider = object : ViewOutlineProvider() {
        override fun getOutline(v: View, outline: Outline) {
            outline.setOval(0, 0, v.width, v.height)
        }
    }
    view.clipToOutline = true
}
