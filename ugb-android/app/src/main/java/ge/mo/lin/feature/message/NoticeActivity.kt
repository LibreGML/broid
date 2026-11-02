package ge.mo.lin.feature.message

import android.content.Context
import android.content.Intent
import android.graphics.Color
import android.os.Bundle
import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import android.widget.ImageView
import android.widget.TextView
import androidx.constraintlayout.widget.ConstraintLayout
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.updatePadding
import androidx.lifecycle.lifecycleScope
import androidx.recyclerview.widget.LinearLayoutManager
import androidx.recyclerview.widget.RecyclerView
import coil.load
import coil.transform.CircleCropTransformation
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.data.NoticeRepository
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.NoticeItem
import ge.mo.lin.common.prefs.NoticeReadStore
import ge.mo.lin.common.ui.ScrollFadeReveal
import ge.mo.lin.databinding.ActivityNoticeListBinding
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.feature.mine.RechargeActivity
import ge.mo.lin.feature.mine.UserProfileActivity
import ge.mo.lin.feature.trend.TrendDetailActivity
import ge.mo.lin.feature.voiceroom.VoiceRoomSessionActivity
import kotlinx.coroutines.launch

/**
 * 消息 Tab 公告类列表：官方公告 / 系统消息 / 平台安全官。
 * TYPE_SYSTEM 走 system-feed（广播 SYSTEM + 个人收件箱混排）。
 */
class NoticeActivity : BaseActivity<ActivityNoticeListBinding>() {
    private val repository = NoticeRepository()
    private lateinit var adapter: NoticeAdapter
    private var loading = false
    private var page = 1
    private var total = 0L
    private var noticeType: String = TYPE_OFFICIAL
    private var showCover = true
    private var showAction = true
    private var fadeReveal: ScrollFadeReveal? = null

    override val fitsSystemWindowInsets = false

    override fun inflateBinding(inflater: LayoutInflater) = ActivityNoticeListBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        applyFullscreenInsets()
        noticeType = intent.getStringExtra(EXTRA_NOTICE_TYPE) ?: TYPE_OFFICIAL
        NoticeReadStore.markOpened(noticeType)
        val titleRes = intent.getIntExtra(EXTRA_TITLE_RES, R.string.message_entry_notice)
        binding.noticeListTitle.setText(titleRes)
        when (noticeType) {
            TYPE_SYSTEM -> {
                showCover = false
                showAction = false
            }
            TYPE_SAFE -> {
                showCover = false
                showAction = true
            }
            else -> {
                showCover = true
                showAction = true
            }
        }
        adapter = NoticeAdapter(showCover = showCover, showAction = showAction)
        binding.backButton.setOnClickListener { finish() }
        binding.noticeList.layoutManager = LinearLayoutManager(this)
        binding.noticeList.isNestedScrollingEnabled = false
        binding.noticeList.adapter = adapter
        // 标题与列表同属 NestedScrollView：淡入按外层视口判定
        fadeReveal = ScrollFadeReveal(binding.noticeScroll, binding.noticeList).also { it.attach() }
        binding.noticeScroll.setOnScrollChangeListener { v, _, scrollY, _, _ ->
            if (loading || page * PAGE_SIZE >= total) return@setOnScrollChangeListener
            val child = (v as? android.view.ViewGroup)?.getChildAt(0) ?: return@setOnScrollChangeListener
            val remain = child.height - (scrollY + v.height)
            if (remain <= (160 * resources.displayMetrics.density).toInt()) {
                load(page + 1, append = true)
            }
        }
        if (noticeType == TYPE_SYSTEM) {
            lifecycleScope.launch {
                runCatching { repository.readAll() }
            }
        }
        load(1, append = false)
    }

    override fun onDestroy() {
        fadeReveal?.detach()
        fadeReveal = null
        super.onDestroy()
    }

    private fun applyFullscreenInsets() {
        window.statusBarColor = Color.TRANSPARENT
        window.navigationBarColor = Color.TRANSPARENT
        if (android.os.Build.VERSION.SDK_INT >= android.os.Build.VERSION_CODES.Q) {
            window.isNavigationBarContrastEnforced = false
            window.isStatusBarContrastEnforced = false
        }
        androidx.core.view.WindowCompat.getInsetsController(window, window.decorView).apply {
            isAppearanceLightStatusBars = true
            isAppearanceLightNavigationBars = true
        }
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { _, insets ->
            val bars = insets.getInsets(
                WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout(),
            )
            binding.statusBarSpace.layoutParams = binding.statusBarSpace.layoutParams.also {
                it.height = bars.top
            }
            binding.statusBarSpace.requestLayout()
            val baseBottom = (24 * resources.displayMetrics.density).toInt()
            binding.noticeList.updatePadding(bottom = baseBottom + bars.bottom)
            insets
        }
        ViewCompat.requestApplyInsets(binding.root)
    }

    private fun load(targetPage: Int, append: Boolean) {
        if (loading) return
        loading = true
        binding.stateMessage.visibility = if (!append && adapter.itemCount == 0) View.VISIBLE else View.GONE
        lifecycleScope.launch {
            runCatching {
                if (noticeType == TYPE_SYSTEM) {
                    repository.systemFeed(targetPage)
                } else {
                    repository.notices(targetPage, noticeType = noticeType)
                }
            }.onSuccess { list ->
                    page = targetPage
                    total = list.total
                    adapter.appendOrReplace(list.items, append)
                    fadeReveal?.onDataChanged()
                    if (!append) {
                        val maxId = if (noticeType == TYPE_SYSTEM) {
                            list.items
                                .filter { it.id.startsWith("b:") }
                                .mapNotNull { it.id.removePrefix("b:").toLongOrNull() }
                                .maxOrNull() ?: 0L
                        } else {
                            list.items.mapNotNull { it.id.toLongOrNull() }.maxOrNull() ?: 0L
                        }
                        if (maxId > 0L) {
                            NoticeReadStore.markReadUpTo(noticeType, maxId)
                        }
                    }
                    if (adapter.itemCount == 0) {
                        binding.stateMessage.text = getString(R.string.notice_empty)
                        binding.stateMessage.visibility = View.VISIBLE
                    } else {
                        binding.stateMessage.visibility = View.GONE
                    }
                }
                .onFailure { throwable ->
                    binding.stateMessage.visibility = View.VISIBLE
                    binding.stateMessage.text = ApiErrorMapper.message(throwable)
                }
            loading = false
        }
    }

    private class NoticeAdapter(
        private val showCover: Boolean,
        private val showAction: Boolean,
    ) : RecyclerView.Adapter<NoticeAdapter.Holder>() {
        private val items = mutableListOf<NoticeItem>()

        fun appendOrReplace(newItems: List<NoticeItem>, append: Boolean) {
            if (!append) items.clear()
            items.addAll(newItems)
            notifyDataSetChanged()
        }

        override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): Holder {
            val view = LayoutInflater.from(parent.context).inflate(R.layout.view_notice_item, parent, false)
            val holder = Holder(view)
            holder.actorAvatar.clipToOutline = true
            holder.actorAvatar.outlineProvider = object : android.view.ViewOutlineProvider() {
                override fun getOutline(view: View, outline: android.graphics.Outline) {
                    outline.setOval(0, 0, view.width.coerceAtLeast(1), view.height.coerceAtLeast(1))
                }
            }
            val openDetail = View.OnClickListener {
                val currentPosition = holder.bindingAdapterPosition
                if (currentPosition == RecyclerView.NO_POSITION) return@OnClickListener
                val currentItem = items.getOrNull(currentPosition) ?: return@OnClickListener
                (it.context as? NoticeActivity)?.openNoticeDetail(currentItem)
            }
            holder.itemView.setOnClickListener(openDetail)
            holder.card.setOnClickListener(openDetail)
            holder.viewNow.setOnClickListener(openDetail)
            return holder
        }

        override fun getItemCount(): Int = items.size

        override fun onBindViewHolder(holder: Holder, position: Int) {
            val item = items[position]
            val density = holder.itemView.resources.displayMetrics.density
            val hasActor = !item.actorUserId.isNullOrBlank() || !item.actorAvatarUrl.isNullOrBlank()
            val bodyLp = holder.bodyGroup.layoutParams as ConstraintLayout.LayoutParams
            if (hasActor) {
                holder.actorAvatar.visibility = View.VISIBLE
                bodyLp.marginStart = (10 * density).toInt()
                holder.actorAvatar.load(item.actorAvatarUrl) {
                    transformations(CircleCropTransformation())
                    placeholder(R.drawable.bg_mine_avatar)
                    error(R.drawable.bg_mine_avatar)
                    fallback(R.drawable.bg_mine_avatar)
                }
            } else {
                holder.actorAvatar.visibility = View.GONE
                bodyLp.marginStart = 0
            }
            holder.bodyGroup.layoutParams = bodyLp

            holder.title.visibility = if (item.title.isNotBlank() && item.source == "user") View.VISIBLE else View.GONE
            if (holder.title.visibility == View.VISIBLE) {
                holder.title.text = item.title
            }
            holder.content.text = item.content.ifBlank { item.title }
            holder.date.visibility = View.VISIBLE
            holder.date.text = formatNoticeTime(item.publishAt ?: item.createdAt)
            if (showCover && item.source != "user") {
                holder.coverWrap.visibility = View.VISIBLE
                holder.cover.visibility = View.VISIBLE
                holder.cover.setImageResource(
                    if (position % 2 == 0) R.drawable.notice_banner_1 else R.drawable.notice_banner_2,
                )
            } else {
                holder.coverWrap.visibility = View.GONE
                holder.cover.visibility = View.GONE
            }
            val actionVis = if (showAction && item.source != "user") View.VISIBLE else View.GONE
            holder.divider.visibility = actionVis
            holder.viewNow.visibility = actionVis
        }

        class Holder(view: View) : RecyclerView.ViewHolder(view) {
            val card: View = view.findViewById(R.id.noticeCard)
            val actorAvatar: ImageView = view.findViewById(R.id.noticeActorAvatar)
            val bodyGroup: View = view.findViewById(R.id.noticeBodyGroup)
            val coverWrap: View = view.findViewById(R.id.noticeCoverWrap)
            val cover: ImageView = view.findViewById(R.id.noticeCover)
            val title: TextView = view.findViewById(R.id.noticeTitle)
            val content: TextView = view.findViewById(R.id.noticeContent)
            val date: TextView = view.findViewById(R.id.noticeDate)
            val divider: View = view.findViewById(R.id.noticeDivider)
            val viewNow: View = view.findViewById(R.id.noticeViewNow)
        }
    }

    companion object {
        const val EXTRA_NOTICE_TYPE = "notice_type"
        const val EXTRA_TITLE_RES = "title_res"
        const val TYPE_OFFICIAL = "ACTIVITY"
        const val TYPE_SYSTEM = "SYSTEM"
        const val TYPE_SAFE = "SAFE"
        private const val PAGE_SIZE = 20

        fun intent(context: Context, noticeType: String, titleRes: Int): Intent =
            Intent(context, NoticeActivity::class.java)
                .putExtra(EXTRA_NOTICE_TYPE, noticeType)
                .putExtra(EXTRA_TITLE_RES, titleRes)
    }
}

private fun NoticeActivity.openNoticeDetail(item: NoticeItem) {
    val event = item.eventType.orEmpty()
    val refType = item.refType.orEmpty()
    // 社交类优先 actor（发起人），避免假 ref_id 或自评 ref 指错人
    val peerUserId = item.actorUserId?.takeIf { it.isNotBlank() }
        ?: item.refId?.takeIf { it.isNotBlank() && refType == "user" }

    when {
        event in setOf(
            "TREND_REPLY", "TREND_COMMENT", "TREND_LIKE",
        ) || refType == "trend" -> {
            val tid = item.refId?.takeIf { it.isNotBlank() }
            if (tid.isNullOrBlank()) {
                UgbTip.show(this, "动态不存在或已删除")
                return
            }
            startActivity(
                Intent(this, TrendDetailActivity::class.java)
                    .putExtra(TrendDetailActivity.EXTRA_TREND_ID, tid),
            )
        }
        event in setOf(
            "PROFILE_VISIT", "NEW_FOLLOWER", "GIFT_RECEIVED", "FATE_MATCH",
        ) || refType == "user" -> {
            val uid = peerUserId
            if (uid.isNullOrBlank()) {
                UgbTip.show(this, "用户不存在")
                return
            }
            UserProfileActivity.start(this, uid)
        }
        event in setOf("FAMILY_APPLY", "FAMILY_INVITE", "FAMILY_DECIDE", "FAMILY_KICK") ||
            refType == "family" -> {
            UgbTip.show(this, "圈子功能已下线")
        }
        refType == "room" -> {
            val rid = item.refId?.takeIf { it.isNotBlank() } ?: return
            startActivity(
                Intent(this, VoiceRoomSessionActivity::class.java)
                    .putExtra(VoiceRoomSessionActivity.EXTRA_ROOM_ID, rid),
            )
        }
        event in setOf("WALLET_CREDIT", "SIGNIN_REWARD", "VIP_PURCHASE") || refType == "wallet" -> {
            startActivity(Intent(this, RechargeActivity::class.java))
        }
        event == "MALL_ORDER" || refType == "mall" -> {
            ge.mo.lin.feature.mall.MallHubActivity.start(this)
        }
        else -> openNoticeTextDetail(item)
    }
}

private fun Context.openNoticeTextDetail(item: NoticeItem) {
    NoticeDetailActivity.start(
        this,
        item.title,
        formatNoticeTime(item.publishAt ?: item.createdAt),
        item.content,
    )
}

private fun formatNoticeTime(raw: String?): String {
    if (raw.isNullOrBlank()) return ""
    return try {
        val input = java.text.SimpleDateFormat("yyyy-MM-dd'T'HH:mm:ss", java.util.Locale.US)
        input.timeZone = java.util.TimeZone.getTimeZone("UTC")
        val parsed = input.parse(raw.substringBefore('.')) ?: return raw
        java.text.SimpleDateFormat("yyyy-MM-dd HH:mm", java.util.Locale.getDefault()).format(parsed)
    } catch (_: Exception) {
        raw
    }
}
