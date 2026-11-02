package ge.mo.lin.feature.message

import android.content.Intent
import android.net.Uri
import android.os.Build
import android.os.Bundle
import android.provider.Settings
import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import android.widget.ImageView
import android.widget.TextView
import androidx.core.app.NotificationManagerCompat
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.ViewModelProvider
import androidx.lifecycle.lifecycleScope
import androidx.lifecycle.repeatOnLifecycle
import com.tencent.mmkv.MMKV
import ge.mo.lin.common.network.ApiErrorMapper
import androidx.recyclerview.widget.LinearLayoutManager
import androidx.recyclerview.widget.ListAdapter
import androidx.recyclerview.widget.DiffUtil
import androidx.recyclerview.widget.RecyclerView
import ge.mo.lin.MainActivity
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseFragment
import ge.mo.lin.common.data.NoticeRepository
import ge.mo.lin.common.network.ConversationItem
import ge.mo.lin.common.network.FollowUserItem
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.prefs.NoticeReadStore
import ge.mo.lin.common.realtime.TimChatClient
import ge.mo.lin.common.ui.CircularAvatar
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.databinding.FragmentMessageTabBinding
import ge.mo.lin.feature.main.ScrollToTop
import kotlinx.coroutines.async
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.delay
import kotlinx.coroutines.isActive
import kotlinx.coroutines.launch
import java.text.SimpleDateFormat
import java.util.Calendar
import java.util.Date
import java.util.Locale
import java.util.TimeZone

/** 消息 tab：聊天 / 好友 / 关注 + 入口 + 会话列表。 */
class MessageFragment : BaseFragment<FragmentMessageTabBinding>(), ScrollToTop {
    val startupContentReady: Boolean get() = view != null && viewModel.initialLoadFinished && !viewModel.state.value.loading
    private var firstVisibleResume = true
    private var createdAt = 0L

    private enum class ListMode { CHAT, FRIENDS, FOLLOWING }

    private val viewModel: MessageTabViewModel by lazy {
        ViewModelProvider(this)[MessageTabViewModel::class.java]
    }
    private var listMode = ListMode.CHAT
    private var feedLoading: ge.mo.lin.common.ui.FeedLoadingController? = null
    private var contactJob: kotlinx.coroutines.Job? = null
    private var contactGeneration = 0
    private var pullBeforeIds: Set<String>? = null
    private var pullMode: ListMode? = null
    private var conversationRefreshJob: kotlinx.coroutines.Job? = null
    private var entryBadgeAtMs = 0L
    private val friendAdapter = FriendListAdapter(
        onClick = { userId ->
            ge.mo.lin.feature.mine.UserProfileActivity.start(requireContext(), userId.toString())
        },
    )
    private val adapter = ConversationAdapter(
        onClick = { item ->
            ge.mo.lin.feature.mine.ChatHistoryWarmCache.prefetch(item.conversationId)
            startActivity(
                android.content.Intent(requireContext(), ge.mo.lin.feature.mine.ChatActivity::class.java)
                    .putExtra(ge.mo.lin.feature.mine.ChatActivity.EXTRA_CONVERSATION_ID, item.conversationId)
                    .putExtra(ge.mo.lin.feature.mine.ChatActivity.EXTRA_PEER_NAME, item.displayTitle())
                    .putExtra(ge.mo.lin.feature.mine.ChatActivity.EXTRA_PEER_ID, item.otherUserId)
                    .putExtra(ge.mo.lin.feature.mine.ChatActivity.EXTRA_PEER_AVATAR, item.otherAvatarUrl.orEmpty())
                    .putExtra(ge.mo.lin.feature.mine.ChatActivity.EXTRA_CONV_TYPE, item.type)
                    .putExtra(ge.mo.lin.feature.mine.ChatActivity.EXTRA_CONVERSATION_MUTED, item.muted),
            )
        },
        onAvatarClick = { item ->
            if (item.otherUserId.isNotBlank()) {
                ge.mo.lin.feature.mine.UserProfileActivity.start(
                    requireContext(), item.otherUserId,
                )
            }
        },
        onLongClick = { item, anchor ->
            showConversationActions(item, anchor)
            true
        },
    )

    override fun inflateBinding(inflater: LayoutInflater, container: ViewGroup?): FragmentMessageTabBinding =
        FragmentMessageTabBinding.inflate(inflater, container, false)

    override fun onViewCreated(view: View, savedInstanceState: Bundle?) {
        super.onViewCreated(view, savedInstanceState)
        firstVisibleResume = true
        createdAt = android.os.SystemClock.uptimeMillis()
        val restoreMode = savedInstanceState?.getString("feed_message_mode")?.let {
            runCatching { ListMode.valueOf(it) }.getOrNull()
        } ?: listMode
        listMode = ListMode.CHAT
        // 头部渐变满血延伸到状态栏后面，内容经 statusBarSpace 避让。
        ViewCompat.setOnApplyWindowInsetsListener(view) { v, insets ->
            val bars = insets.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout())
            binding.feedRefresh.indicatorInsetTopPx = bars.top
            binding.statusBarSpace.layoutParams = binding.statusBarSpace.layoutParams
                .also { it.height = bars.top }
            binding.statusBarSpace.requestLayout()
            ge.mo.lin.common.ui.MainTabChrome.applyBottomOverlayPadding(binding.scrollView, insets)
            insets
        }
        ViewCompat.requestApplyInsets(view)
        // 选中波浪/爱心：跟首页·交友同色，去掉素材默认青绿
        val wavePink = androidx.core.content.ContextCompat.getColor(requireContext(), R.color.ugb_home_accent_pink)
        listOf(
            binding.chatTabIndicator,
            binding.chatTabHeart,
            binding.friendTabIndicator,
            binding.friendTabHeart,
            binding.followingTabIndicator,
            binding.followingTabHeart,
        ).forEach { it.setColorFilter(wavePink) }
        binding.conversationList.layoutManager = LinearLayoutManager(requireContext())
        binding.conversationList.isNestedScrollingEnabled = false
        binding.conversationList.setHasFixedSize(false)
        binding.conversationList.itemAnimator = null
        binding.conversationList.clipChildren = false
        binding.conversationList.clipToPadding = false
        binding.conversationList.adapter = adapter
        feedLoading = ge.mo.lin.common.ui.FeedLoadingController(binding.conversationList, R.layout.item_conversation)
        binding.feedRefresh.setOnRefreshListener {
            pullMode = listMode
            pullBeforeIds = if (listMode == ListMode.CHAT) adapter.currentList.map { it.conversationId }.toSet()
                else friendAdapter.currentList.map { it.id.toString() }.toSet()
            when (listMode) {
                ListMode.CHAT -> viewModel.load(force = true)
                ListMode.FRIENDS -> loadContactList(true)
                ListMode.FOLLOWING -> loadContactList(false)
            }
        }
        // 世界贵族飘条：禁止静态「恭喜升级公爵」；仅真实推送时再接。
        binding.worldNoticeBanner.visibility = View.GONE
        binding.worldNoticeText.text = ""
        binding.worldNoticeText.isSelected = false
        binding.listError.setOnClickListener { viewModel.retry() }
        binding.entryNotice.setOnClickListener {
            NoticeReadStore.markOpened(NoticeActivity.TYPE_OFFICIAL)
            hideEntryBadge(NoticeActivity.TYPE_OFFICIAL)
            startActivity(
                NoticeActivity.intent(
                    requireContext(),
                    NoticeActivity.TYPE_OFFICIAL,
                    R.string.message_entry_notice,
                ),
            )
        }
        binding.entrySystem.setOnClickListener {
            NoticeReadStore.markOpened(NoticeActivity.TYPE_SYSTEM)
            hideEntryBadge(NoticeActivity.TYPE_SYSTEM)
            startActivity(
                NoticeActivity.intent(
                    requireContext(),
                    NoticeActivity.TYPE_SYSTEM,
                    R.string.message_title_system,
                ),
            )
        }
        binding.entryOfficer.setOnClickListener {
            NoticeReadStore.markOpened(NoticeActivity.TYPE_SAFE)
            hideEntryBadge(NoticeActivity.TYPE_SAFE)
            startActivity(
                NoticeActivity.intent(
                    requireContext(),
                    NoticeActivity.TYPE_SAFE,
                    R.string.message_title_safe,
                ),
            )
        }
        binding.notifyBannerAction.setOnClickListener { openNotificationSettings() }
        binding.notifyBannerClose.setOnClickListener {
            MMKV.defaultMMKV().encode(KEY_NOTIFY_BANNER_DISMISSED, true)
            binding.notifyBanner.visibility = View.GONE
        }
        binding.friendsEmptyAction.setOnClickListener {
            MainActivity.openTab(requireContext(), MainActivity.TAB_FRIEND)
        }
        refreshNotifyBanner()
        bindEntryBadges()
        // 聊天/好友 指示条切换：好友=我的关注列表（真实 Follow 表）。
        binding.chatTab.setOnClickListener { switchTab(ListMode.CHAT) }
        binding.friendTab.setOnClickListener { switchTab(ListMode.FRIENDS) }
        binding.followingTab.setOnClickListener { switchTab(ListMode.FOLLOWING) }
        // 一键已读：真实清零会话未读 + 入口角标，并刷新底栏红点。
        binding.clearUnread.setOnClickListener {
            if (!binding.clearUnread.isEnabled) return@setOnClickListener
            binding.clearUnread.isEnabled = false
            viewLifecycleOwner.lifecycleScope.launch {
                try {
                    val before = viewModel.markAllRead()
                    markAllEntryNoticesRead()
                    clearEntryBadges()
                    val msg = if (before > 0) {
                        getString(R.string.message_clear_unread_done)
                    } else {
                        getString(R.string.message_clear_unread_empty)
                    }
                    UgbTip.success(requireContext(), msg)
                } catch (t: Throwable) {
                    UgbTip.error(requireContext(), ApiErrorMapper.message(t))
                } finally {
                    binding.clearUnread.isEnabled = true
                }
            }
        }
        binding.matchRow.setOnClickListener {
            MatchRecordActivity.start(requireContext())
        }
        // 五个入口图标强制纯圆裁剪，杜绝白/黑方块底
        clipEntryIconsCircular()
        // MaterialCardView 默认 clipToOutline 会切掉角标；关闭后圆角背景仍在，角标完整露出。
        binding.contentPanel.clipChildren = false
        binding.contentPanel.clipToPadding = false
        binding.contentPanel.clipToOutline = false
        binding.scrollView.clipChildren = false
        binding.scrollView.clipToPadding = false
        // 头图随整页滚动上移，避免顶栏滚走后头图仍吸顶残留。
        binding.scrollView.setOnScrollChangeListener { _, _, scrollY, _, _ ->
            val ty = -scrollY.toFloat()
            binding.headerBg.translationY = ty
            binding.headerFade.translationY = ty
        }
        // 好友页/其余入口依赖 IM 与后续模块，入口先就位。
        viewLifecycleOwner.lifecycleScope.launch {
            viewLifecycleOwner.repeatOnLifecycle(Lifecycle.State.STARTED) {
                viewModel.state.collect(::render)
            }
        }
        // TIM / poll / resume 合并为防抖单飞刷新，避免取消风暴打穿会话接口。
        viewLifecycleOwner.lifecycleScope.launch {
            viewLifecycleOwner.repeatOnLifecycle(Lifecycle.State.STARTED) {
                runCatching { TimChatClient.ensureLoggedIn(requireContext().applicationContext) }
                TimChatClient.ensureHub()
                launch {
                    TimChatClient.inboundMessages.collect {
                        if (listMode != ListMode.CHAT) return@collect
                        scheduleConversationRefresh()
                    }
                }
                launch {
                    while (isActive) {
                        delay(20_000)
                        if (listMode == ListMode.CHAT) scheduleConversationRefresh()
                    }
                }
            }
        }
        if (restoreMode == ListMode.CHAT) viewModel.load() else switchTab(restoreMode)
    }

    override fun onResume() {
        super.onResume()
        // 底栏 hide/show 回来、从匹配记录/聊天返回：防抖刷新会话
        val useWarmData = firstVisibleResume && android.os.SystemClock.uptimeMillis() - createdAt < 15000L
        firstVisibleResume = false
        if (listMode == ListMode.CHAT && !useWarmData) {
            scheduleConversationRefresh()
        }
        refreshNotifyBanner()
        refreshEntryBadges()
    }

    /** TIM / 轮询 / onResume 共用：350ms 合并为一次 force load。 */
    private fun scheduleConversationRefresh() {
        if (!isAdded || listMode != ListMode.CHAT) return
        conversationRefreshJob?.cancel()
        conversationRefreshJob = viewLifecycleOwner.lifecycleScope.launch {
            delay(350)
            if (!isAdded || listMode != ListMode.CHAT) return@launch
            viewModel.load(force = true)
        }
    }

    override fun scrollToTop() {
        binding.scrollView.smoothScrollTo(0, 0)
    }

    override fun onSaveInstanceState(outState: Bundle) {
        outState.putString("feed_message_mode", listMode.name)
        super.onSaveInstanceState(outState)
    }

    /** 系统消息推送未开且用户未关闭引导条时展示底部玻璃引导条。 */
    private fun refreshNotifyBanner() {
        val dismissed = MMKV.defaultMMKV().decodeBool(KEY_NOTIFY_BANNER_DISMISSED, false)
        val enabled = NotificationManagerCompat.from(requireContext()).areNotificationsEnabled()
        binding.notifyBanner.visibility =
            if (!dismissed && !enabled) View.VISIBLE else View.GONE
    }

    /** 入口角标：按服务端最新公告 id vs 本地已读水位（点进即清，有新消息再亮）。 */
    private fun bindEntryBadges() {
        refreshEntryBadges()
    }

    private fun refreshEntryBadges() {
        if (!isAdded) return
        val now = android.os.SystemClock.uptimeMillis()
        if (entryBadgeAtMs > 0L && now - entryBadgeAtMs < 30_000L) return
        entryBadgeAtMs = now
        viewLifecycleOwner.lifecycleScope.launch {
            val repo = NoticeRepository()
            data class BadgeSnap(
                val official: ge.mo.lin.common.network.NoticeList,
                val system: ge.mo.lin.common.network.NoticeList,
                val personalUnread: Long,
                val safe: ge.mo.lin.common.network.NoticeList,
            )
            val snap = runCatching {
                coroutineScope {
                    val official = async {
                        repo.notices(page = 1, limit = 50, noticeType = NoticeActivity.TYPE_OFFICIAL)
                    }
                    val system = async { repo.systemFeed(page = 1, limit = 20) }
                    val personalUnread = async { repo.unreadCount().count }
                    val safe = async {
                        repo.notices(page = 1, limit = 20, noticeType = NoticeActivity.TYPE_SAFE)
                    }
                    BadgeSnap(official.await(), system.await(), personalUnread.await(), safe.await())
                }
            }.getOrNull() ?: return@launch
            if (!isAdded) return@launch
            applyOfficialBadge(snap.official.items.mapNotNull { it.id.toLongOrNull() }, snap.official.total)
            // 广播 SYSTEM 用本地水位；个人收件箱只信服务端 personalUnread，避免 b:/u: 数字 id 撞水位。
            val broadcastNewest = snap.system.items
                .filter { it.id.startsWith("b:") }
                .mapNotNull { it.id.removePrefix("b:").toLongOrNull() }
                .maxOrNull() ?: 0L
            NoticeReadStore.rememberNewest(NoticeActivity.TYPE_SYSTEM, broadcastNewest)
            val systemLocalUnread = NoticeReadStore.hasUnread(broadcastNewest, NoticeActivity.TYPE_SYSTEM)
            binding.entrySystemDot.visibility =
                if (snap.personalUnread > 0L || systemLocalUnread) View.VISIBLE else View.GONE
            applyDotBadge(
                NoticeActivity.TYPE_SAFE,
                snap.safe.items.mapNotNull { it.id.toLongOrNull() }.maxOrNull() ?: 0L,
                binding.entryOfficerDot,
            )
        }
    }

    private fun applyOfficialBadge(idsNewestFirst: List<Long>, total: Long) {
        val newest = idsNewestFirst.firstOrNull() ?: 0L
        NoticeReadStore.rememberNewest(NoticeActivity.TYPE_OFFICIAL, newest)
        val count = NoticeReadStore.unreadCount(idsNewestFirst, total, NoticeActivity.TYPE_OFFICIAL)
        binding.entryNoticeBadge.text = if (count > 99) "99+" else count.toString()
        binding.entryNoticeBadge.visibility = if (count > 0) View.VISIBLE else View.GONE
    }

    private fun applyDotBadge(noticeType: String, newestId: Long, dot: View) {
        NoticeReadStore.rememberNewest(noticeType, newestId)
        dot.visibility =
            if (NoticeReadStore.hasUnread(newestId, noticeType)) View.VISIBLE else View.GONE
    }

    private fun hideEntryBadge(noticeType: String) = with(binding) {
        when (noticeType) {
            NoticeActivity.TYPE_OFFICIAL -> entryNoticeBadge.visibility = View.GONE
            NoticeActivity.TYPE_SYSTEM -> entrySystemDot.visibility = View.GONE
            NoticeActivity.TYPE_SAFE -> entryOfficerDot.visibility = View.GONE
        }
    }

    private fun clearEntryBadges() = with(binding) {
        entryNoticeBadge.visibility = View.GONE
        entrySystemDot.visibility = View.GONE
        entryOfficerDot.visibility = View.GONE
    }

    private suspend fun markAllEntryNoticesRead() {
        val types = listOf(
            NoticeActivity.TYPE_OFFICIAL,
            NoticeActivity.TYPE_SYSTEM,
            NoticeActivity.TYPE_SAFE,
        )
        types.forEach { type ->
            val known = NoticeReadStore.newestKnownId(type)
            if (known > 0L) {
                NoticeReadStore.markReadUpTo(type, known)
            }
        }
        val repo = NoticeRepository()
        runCatching { repo.readAll() }
        runCatching {
            coroutineScope {
                types.map { type ->
                    async {
                        if (type == NoticeActivity.TYPE_SYSTEM) {
                            val feed = repo.systemFeed(page = 1, limit = 20)
                            val maxBroadcast = feed.items
                                .filter { it.id.startsWith("b:") }
                                .mapNotNull { it.id.removePrefix("b:").toLongOrNull() }
                                .maxOrNull() ?: 0L
                            if (maxBroadcast > 0L) NoticeReadStore.markReadUpTo(type, maxBroadcast)
                        } else {
                            val list = repo.notices(page = 1, limit = 1, noticeType = type)
                            val maxId = list.items.firstOrNull()?.id?.toLongOrNull() ?: 0L
                            if (maxId > 0L) NoticeReadStore.markReadUpTo(type, maxId)
                        }
                    }
                }.forEach { it.await() }
            }
        }
    }

    private fun clipEntryIconsCircular() {
        val oval = object : android.view.ViewOutlineProvider() {
            override fun getOutline(view: View, outline: android.graphics.Outline) {
                outline.setOval(0, 0, view.width.coerceAtLeast(1), view.height.coerceAtLeast(1))
            }
        }
        listOf(
            binding.entryNotice,
            binding.entrySystem,
            binding.entryOfficer,
        ).forEach { entry ->
            // 外框不裁切，角标完整露出；只裁剪内层圆形图标
            val outer = entry.getChildAt(0) as? android.widget.FrameLayout ?: return@forEach
            outer.clipChildren = false
            outer.clipToPadding = false
            val iconHost = outer.getChildAt(0) as? android.widget.FrameLayout ?: outer
            iconHost.clipChildren = false
            (0 until iconHost.childCount).forEach { i ->
                val child = iconHost.getChildAt(i)
                if (child is ImageView) {
                    child.outlineProvider = oval
                    child.clipToOutline = true
                }
            }
        }
    }

    private fun openNotificationSettings() {
        val ctx = requireContext()
        val intent = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            Intent(Settings.ACTION_APP_NOTIFICATION_SETTINGS).putExtra(Settings.EXTRA_APP_PACKAGE, ctx.packageName)
        } else {
            Intent(Settings.ACTION_APPLICATION_DETAILS_SETTINGS, Uri.parse("package:${ctx.packageName}"))
        }
        startActivity(intent)
    }

    private companion object {
        const val KEY_NOTIFY_BANNER_DISMISSED = "message_notify_banner_dismissed"
    }

    private fun switchTab(mode: ListMode) {
        if (listMode == mode) return
        listMode = mode
        contactGeneration++
        contactJob?.cancel()
        feedLoading?.dispose()
        if (mode != ListMode.CHAT) {
            friendAdapter.submitList(null)
            binding.conversationList.adapter = friendAdapter
        }
        feedLoading = ge.mo.lin.common.ui.FeedLoadingController(binding.conversationList,
            if (mode == ListMode.CHAT) R.layout.item_conversation else R.layout.item_friend_list)
        applyTabChrome(mode)
        binding.entriesRow.visibility = View.VISIBLE
        binding.clearUnread.visibility = if (mode == ListMode.CHAT) View.VISIBLE else View.GONE
        binding.worldNoticeBanner.visibility = View.GONE
        binding.matchRow.visibility = if (mode == ListMode.CHAT) View.VISIBLE else View.GONE
        binding.friendsHeader.visibility = if (mode == ListMode.CHAT) View.GONE else View.VISIBLE
        binding.friendsEmpty.visibility = View.GONE
        when (mode) {
            ListMode.CHAT -> {
                binding.conversationList.visibility = View.VISIBLE
                binding.conversationList.adapter = adapter
                viewModel.load(force = true)
            }
            ListMode.FRIENDS -> loadContactList(friends = true)
            ListMode.FOLLOWING -> loadContactList(friends = false)
        }
    }

    private fun applyTabChrome(mode: ListMode) {
        fun style(
            text: TextView,
            indicator: View,
            heart: View,
            selected: Boolean,
        ) {
            // 未选中：比纯浅灰可读，又不过深（#999 → #808080）
            text.setTextColor(if (selected) 0xFF1A1A1A.toInt() else 0xFF808080.toInt())
            text.setTypeface(null, if (selected) android.graphics.Typeface.BOLD else android.graphics.Typeface.NORMAL)
            text.textSize = if (selected) 22f else 16f
            indicator.visibility = if (selected) View.VISIBLE else View.GONE
            heart.visibility = if (selected) View.VISIBLE else View.GONE
        }
        style(binding.chatTabText, binding.chatTabIndicator, binding.chatTabHeart, mode == ListMode.CHAT)
        style(binding.friendTabText, binding.friendTabIndicator, binding.friendTabHeart, mode == ListMode.FRIENDS)
        style(binding.followingTabText, binding.followingTabIndicator, binding.followingTabHeart, mode == ListMode.FOLLOWING)
    }

    /** 好友=双向关注；关注=我关注的人（含已互关）。 */
    private fun loadContactList(friends: Boolean) {
        val mode = if (friends) ListMode.FRIENDS else ListMode.FOLLOWING
        val generation = ++contactGeneration
        contactJob?.cancel()
        binding.friendsEmpty.visibility = View.GONE
        binding.listError.visibility = View.GONE
        binding.conversationList.visibility = View.VISIBLE
        if (binding.conversationList.adapter !== friendAdapter) binding.conversationList.adapter = friendAdapter
        feedLoading?.setLoading(true)
        contactJob = viewLifecycleOwner.lifecycleScope.launch {
            val result = if (friends) {
                runCatching {
                    NetworkModule.api.socialFriends().data.items.map { item ->
                        FollowUserItem(
                            id = item.id.toLongOrNull() ?: 0L,
                            nickname = item.nickname,
                            avatarUrl = item.avatarUrl,
                            bio = item.friendsSince.takeIf { it.isNotBlank() }?.let { since ->
                                "好友 · ${formatFriendsSince(since)}"
                            } ?: item.bio,
                        )
                    }.filter { it.id > 0L }
                }
            } else {
                runCatching { NetworkModule.api.myFollowing() }
                    .recoverCatching { err ->
                        // 旧服务端空列表曾返回 JSON null；视为空列表，避免整页报错
                        val msg = err.message.orEmpty()
                        if (msg.contains("JSON input: null") || msg.contains("Expected start of the array")) {
                            emptyList()
                        } else {
                            throw err
                        }
                    }
            }
            result
                .onSuccess { list ->
                    if (generation != contactGeneration || listMode != mode || view == null) return@onSuccess
                    binding.conversationList.adapter = friendAdapter
                    friendAdapter.submitList(list) {
                        binding.conversationList.requestLayout()
                        binding.scrollView.requestLayout()
                        if (generation == contactGeneration && listMode == mode && view != null) {
                            finishMessageFeed(list.map { it.id.toString() }, true, mode)
                        }
                    }
                    binding.friendsHeaderTitle.setText(
                        if (friends) R.string.message_friends_section else R.string.message_following_section,
                    )
                    binding.friendsHeaderCount.text = getString(
                        if (friends) R.string.message_friends_count_fmt else R.string.message_following_count_fmt,
                        list.size,
                    )
                    binding.friendsEmptyMessage.setText(
                        if (friends) R.string.message_friends_empty else R.string.message_following_empty,
                    )
                    val empty = list.isEmpty()
                    binding.friendsEmpty.visibility = if (empty) View.VISIBLE else View.GONE
                    binding.conversationList.visibility = if (empty) View.GONE else View.VISIBLE
                }
                .onFailure {
                    if (it is kotlinx.coroutines.CancellationException || generation != contactGeneration || listMode != mode || view == null) return@onFailure
                    finishMessageFeed(friendAdapter.currentList.map { user -> user.id.toString() }, false, mode)
                    val empty = friendAdapter.currentList.isEmpty()
                    binding.friendsEmpty.visibility = if (empty) View.VISIBLE else View.GONE
                    binding.conversationList.visibility = if (empty) View.GONE else View.VISIBLE
                    UgbTip.show(binding.root, ApiErrorMapper.message(it))
                }
        }
    }

    private fun showConversationActions(item: ConversationItem, anchor: View) {
        ConversationActionPopup(requireContext(), item.pinned, item.muted) { action ->
            viewLifecycleOwner.lifecycleScope.launch {
                try {
                    when (action) {
                        ConversationActionPopup.Action.PIN -> {
                            val wasPinned = item.pinned
                            viewModel.togglePin(item.conversationId)
                            UgbTip.success(
                                requireContext(),
                                if (wasPinned) {
                                    getString(R.string.conversation_unpinned)
                                } else {
                                    getString(R.string.conversation_pinned)
                                },
                            )
                        }
                        ConversationActionPopup.Action.UNREAD -> {
                            viewModel.markUnread(item.conversationId)
                            UgbTip.success(requireContext(), getString(R.string.conversation_marked_unread))
                        }
                        ConversationActionPopup.Action.MUTE -> {
                            val nextMuted = !item.muted
                            viewModel.setMuted(item.conversationId, nextMuted)
                            UgbTip.success(
                                requireContext(),
                                getString(
                                    if (nextMuted) R.string.conversation_muted
                                    else R.string.conversation_unmuted,
                                ),
                            )
                        }
                        ConversationActionPopup.Action.DELETE -> {
                            viewModel.hideConversation(item.conversationId)
                            UgbTip.success(requireContext(), getString(R.string.conversation_deleted))
                        }
                    }
                } catch (t: Throwable) {
                    UgbTip.error(requireContext(), ApiErrorMapper.message(t))
                }
            }
        }.showAt(anchor)
    }

    private fun render(state: MessageTabUiState) = with(binding) {
        listError.visibility = if (listMode != ListMode.CHAT || state.error == null) View.GONE else View.VISIBLE
        listError.text = state.error?.let { getString(R.string.mine_profile_retry, it) }.orEmpty()
        if (listMode == ListMode.CHAT) {
            friendsEmpty.visibility = View.GONE
            conversationList.visibility = View.VISIBLE
            if (conversationList.adapter !== adapter) {
                conversationList.adapter = adapter
            }
            val list = state.items.filterNot {
                it.conversationId.startsWith("ugb_special_") ||
                    it.type.equals("FAMILY", true) ||
                    it.type.equals("GROUP", true)
            }
            if (state.loading && list.isEmpty()) feedLoading?.setLoading(true)
            adapter.submitList(list) {
                conversationList.requestLayout()
                scrollView.requestLayout()
                if (listMode == ListMode.CHAT && view != null) {
                    if (state.loading || viewModel.state.value.loading) {
                        // A fresh adapter may receive cached rows while the request
                        // is still running. Show those rows, never template ghosts.
                        if (list.isNotEmpty()) feedLoading?.ready(list.map { it.conversationId })
                    } else {
                        finishMessageFeed(list.map { it.conversationId }, state.error == null, ListMode.CHAT)
                    }
                }
            }
            maybeSilenceNonFollowing(list)
        }
        val unread = state.items.sumOf { it.unreadCount.coerceAtLeast(0) }
        (activity as? ge.mo.lin.MainActivity)?.updateMessageBadge(unread)
    }

    private fun finishMessageFeed(ids: List<String>, success: Boolean, mode: ListMode) {
        val before = pullBeforeIds
        val sameMode = pullMode == mode
        val updated = before != null && sameMode && success && ids.firstOrNull()?.let { it !in before } == true
        feedLoading?.ready(ids, refreshing = before != null && sameMode && success)
        if (before != null) {
            binding.feedRefresh.finishRefresh(success, updated)
            pullBeforeIds = null
        }
    }

    private fun maybeSilenceNonFollowing(items: List<ConversationItem>) {
        if (!ge.mo.lin.common.prefs.ChatPrefs.silenceNonFollowing) return
        viewLifecycleOwner.lifecycleScope.launch {
            val followingIds = runCatching {
                ge.mo.lin.common.network.NetworkModule.api.myFollowing()
                    .map { it.id.toString() }
                    .toSet()
            }.getOrElse { return@launch }
            val repo = ge.mo.lin.common.data.ConversationRepository()
            val already = ge.mo.lin.common.prefs.ChatPrefs.autoSilencedIds()
            items.forEach { item ->
                val peer = item.otherUserId
                if (peer.isBlank() || followingIds.contains(peer)) return@forEach
                if (item.conversationId in already) return@forEach
                runCatching { repo.setMuted(item.conversationId, true) }
                    .onSuccess { ge.mo.lin.common.prefs.ChatPrefs.addAutoSilenced(item.conversationId) }
            }
        }
    }

    override fun onDestroyView() {
        contactGeneration++
        contactJob?.cancel()
        contactJob = null
        feedLoading?.dispose()
        feedLoading = null
        pullBeforeIds = null
        super.onDestroyView()
    }
}

private class ConversationAdapter(
    private val onClick: (ConversationItem) -> Unit,
    private val onAvatarClick: (ConversationItem) -> Unit,
    private val onLongClick: (ConversationItem, View) -> Boolean,
) : ListAdapter<ConversationItem, ConversationAdapter.Holder>(DIFF) {

    class Holder(view: View) : RecyclerView.ViewHolder(view) {
        val avatarFrame: View = view.findViewById(R.id.avatarFrame)
        val avatar: ImageView = view.findViewById(R.id.avatar)
        val avatarDecor: ImageView = view.findViewById(R.id.avatarDecor)
        val unreadBadge: TextView = view.findViewById(R.id.unreadBadge)
        val pinIcon: ImageView = view.findViewById(R.id.pinIcon)
        val nickname: TextView = view.findViewById(R.id.nickname)
        val typeBadge: TextView = view.findViewById(R.id.typeBadge)
        val previewRow: View = view.findViewById(R.id.previewRow)
        val previewTypeIcon: ImageView = view.findViewById(R.id.previewTypeIcon)
        val preview: TextView = view.findViewById(R.id.preview)
        val time: TextView = view.findViewById(R.id.time)
    }

    override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): Holder {
        val view = LayoutInflater.from(parent.context).inflate(R.layout.item_conversation, parent, false)
        return Holder(view)
    }

    override fun onBindViewHolder(holder: Holder, position: Int) {
        val item = getItem(position)
        // 防止 ScrollFadeReveal 预藏态被 Diff/复用带到屏内 item（中间大片空白）
        holder.itemView.animate().cancel()
        holder.itemView.alpha = 1f
        holder.itemView.translationY = 0f
        holder.itemView.scaleX = 1f
        holder.itemView.scaleY = 1f
        holder.itemView.setOnClickListener { onClick(item) }
        holder.itemView.setOnLongClickListener { onLongClick(item, holder.itemView) }
        val avatarClickTarget = holder.itemView.findViewById<View>(R.id.avatarWrap) ?: holder.avatarFrame
        avatarClickTarget.setOnClickListener { onAvatarClick(item) }
        avatarClickTarget.setOnLongClickListener { onLongClick(item, holder.itemView) }
        // 与资料页同源：MediaUrl.resolve + 统一占位，禁止按会话轮换假头像。
        CircularAvatar.load(holder.avatar, item.avatarUrl(), placeholder = R.drawable.bg_mine_avatar)
        // 现代圆形头像：禁止黑方框/华丽装饰框
        holder.avatarDecor.visibility = View.GONE
        holder.avatarDecor.setImageDrawable(null)
        holder.pinIcon.visibility = if (item.pinned) View.VISIBLE else View.GONE
        holder.nickname.text = item.displayTitle()
        holder.typeBadge.text = holder.itemView.context.getString(R.string.conversation_badge_dm)
        holder.typeBadge.setBackgroundResource(R.drawable.bg_conversation_type_badge_dm)
        holder.typeBadge.setTextColor(0xFFD85A9A.toInt())
        val unread = item.unreadCount
        holder.unreadBadge.visibility = if (unread > 0) View.VISIBLE else View.GONE
        if (unread > 0) {
            val label = if (unread > 99) "99+" else unread.toString()
            holder.unreadBadge.text = label
            val circle = unread in 1..9
            val lp = holder.unreadBadge.layoutParams
            val density = holder.itemView.resources.displayMetrics.density
            val size = (18f * density).toInt()
            if (circle) {
                lp.width = size
                lp.height = size
                holder.unreadBadge.layoutParams = lp
                holder.unreadBadge.setPadding(0, 0, 0, 0)
                holder.unreadBadge.setBackgroundResource(R.drawable.bg_msg_unread_badge)
            } else {
                lp.width = ViewGroup.LayoutParams.WRAP_CONTENT
                lp.height = size
                holder.unreadBadge.layoutParams = lp
                val hPad = (5f * density).toInt()
                holder.unreadBadge.setPadding(hPad, 0, hPad, 0)
                holder.unreadBadge.setBackgroundResource(R.drawable.bg_msg_unread_badge_pill)
            }
        }
        if (item.lastMessage.isNotBlank()) {
            val preview = previewText(item.lastMessage)
            holder.preview.text = preview
            holder.previewRow.visibility = View.VISIBLE
            when (preview) {
                "[图片消息]" -> {
                    holder.previewTypeIcon.visibility = View.VISIBLE
                    holder.previewTypeIcon.setImageResource(R.drawable.ic_conv_preview_image)
                }
                "[语音消息]" -> {
                    holder.previewTypeIcon.visibility = View.VISIBLE
                    holder.previewTypeIcon.setImageResource(R.drawable.ic_conv_preview_voice)
                }
                else -> holder.previewTypeIcon.visibility = View.GONE
            }
        } else {
            holder.previewRow.visibility = View.GONE
            holder.previewTypeIcon.visibility = View.GONE
        }
        val time = when {
            item.lastMessageAt == "just_now" -> "刚刚"
            else -> item.lastMessageAt?.let(::formatRelativeTime).orEmpty()
        }
        holder.time.visibility = if (time.isEmpty()) View.GONE else View.VISIBLE
        holder.time.text = time
        holder.itemView.setBackgroundColor(
            if (item.pinned) 0xFFF7F8FA.toInt() else 0xFFFFFFFF.toInt(),
        )
    }

    private companion object {
        val DIFF = object : DiffUtil.ItemCallback<ConversationItem>() {
            override fun areItemsTheSame(oldItem: ConversationItem, newItem: ConversationItem) =
                oldItem.conversationId == newItem.conversationId

            override fun areContentsTheSame(oldItem: ConversationItem, newItem: ConversationItem) =
                oldItem == newItem
        }
    }
}

/** 展示标题：单聊优先对方昵称，群聊/其他用会话标题；ID 全程字符串不重映射。 */
private fun ConversationItem.displayTitle(): String = when {
    otherNickname.isNotBlank() -> otherNickname
    title.isNotBlank() -> title
    else -> otherUserId
}

/** 会话预览：图片/语音压缩为简短中文标签，并屏蔽乱码/URL。 */
private fun previewText(raw: String): String {
    // 引用/回复：列表只展示发出的正文（同 QQ），不展示「引用·xx：…」外壳
    val t = ge.mo.lin.feature.mine.ChatQuoteFormat.plainBody(raw).trim()
    if (t.isEmpty()) return t
    // Server already returns [图片消息]/[语音消息]; keep client-side guards.
    if (t == "[图片消息]" || t.contains("[图片]") || t.contains("/chat_image/") ||
        (t.contains("http") && (t.contains(".jpg") || t.contains(".png") || t.contains(".webp")))
    ) {
        return "[图片消息]"
    }
    if (t == "[视频消息]" || t.contains("[视频]") || t.contains("/chat_video/") ||
        (t.contains("http") && t.contains(".mp4"))
    ) {
        return "[视频消息]"
    }
    if (t == "[语音消息]" || t.contains("[语音]") || t.contains("/chat_voice/")) {
        return "[语音消息]"
    }
    ge.mo.lin.feature.game.dual.MiniGameInvite.previewOf(t)?.let { return it }
    if (t.contains("ugb_gift") || t.startsWith("[礼物]") || t.contains("[礼物]")) {
        return if (t.startsWith("[礼物]")) {
            if (t.length > 36) t.take(36) + "…" else t
        } else {
            "[礼物]"
        }
    }
    if (t.contains("chat_kit")) {
        return when {
            t.contains("ok_api") -> "收到啦"
            else -> "你好呀～"
        }
    }
    // Classic UTF-8-as-Latin1 mojibake (æ/å/Ã…).
    var bad = 0
    for (ch in t) {
        if (ch == 'æ' || ch == 'å' || ch == 'ø' || ch == 'Ã' || ch == 'Â') bad++
    }
    if (bad >= 2) return "[消息]"
    return if (t.length > 36) t.take(36) + "…" else t
}

private fun ConversationItem.avatarUrl(): String? = otherAvatarUrl?.takeIf { it.isNotBlank() }

/** 好友起始日：yyyy-MM-dd（本地时区）。 */
internal fun formatFriendsSince(rfc3339: String): String {
    val parsed = parseRfc3339(rfc3339) ?: return rfc3339.take(10)
    return SimpleDateFormat("yyyy-MM-dd", Locale.getDefault()).format(parsed)
}

/** 相对时间：刚刚 / N分钟前 / 今天 HH:mm / 昨天HH:mm / MM-dd。 */
internal fun formatRelativeTime(rfc3339: String): String {
    val parsed = parseRfc3339(rfc3339) ?: return ""
    val now = Calendar.getInstance()
    val then = Calendar.getInstance().apply { time = parsed }
    val diffMin = (now.timeInMillis - then.timeInMillis) / 60000
    return when {
        diffMin < 1 -> "刚刚"
        diffMin < 60 -> "${diffMin}分钟前"
        sameDay(now, then) -> SimpleDateFormat("HH:mm", Locale.getDefault()).format(parsed)
        isYesterday(now, then) -> "昨天" + SimpleDateFormat("HH:mm", Locale.getDefault()).format(parsed)
        else -> SimpleDateFormat("MM-dd", Locale.getDefault()).format(parsed)
    }
}

private fun sameDay(a: Calendar, b: Calendar): Boolean =
    a.get(Calendar.YEAR) == b.get(Calendar.YEAR) &&
        a.get(Calendar.DAY_OF_YEAR) == b.get(Calendar.DAY_OF_YEAR)

private fun isYesterday(now: Calendar, then: Calendar): Boolean {
    val y = (now.clone() as Calendar).apply { add(Calendar.DAY_OF_YEAR, -1) }
    return sameDay(y, then)
}

/** 解析 Go time.Time 的 RFC3339(Nano) 字符串（可变小数秒 + Z 或 ±hh:mm 偏移）。 */
internal fun parseRfc3339(value: String): Date? {
    val match = Regex("""^(\d{4})-(\d{2})-(\d{2})T(\d{2}):(\d{2}):(\d{2})(?:\.\d+)?(Z|[+-]\d{2}:\d{2})?$""")
        .find(value) ?: return null
    val (year, month, day, hour, minute, second, zone) = match.destructured
    val calendar = Calendar.getInstance(TimeZone.getTimeZone("UTC")).apply {
        clear()
        set(year.toInt(), month.toInt() - 1, day.toInt(), hour.toInt(), minute.toInt(), second.toInt())
    }
    var millis = calendar.timeInMillis
    if (zone.length == 6) {
        val sign = if (zone[0] == '-') 1 else -1
        val offsetMin = zone.substring(1, 3).toInt() * 60 + zone.substring(4, 6).toInt()
        millis += sign * offsetMin * 60000
    }
    return Date(millis)
}


private class FriendListAdapter(
    private val onClick: (Long) -> Unit,
) : ListAdapter<ge.mo.lin.common.network.FollowUserItem, FriendListAdapter.Holder>(DIFF) {

    class Holder(view: View) : RecyclerView.ViewHolder(view) {
        val avatar: ImageView = view.findViewById(R.id.avatar)
        val nickname: TextView = view.findViewById(R.id.nickname)
        val preview: TextView = view.findViewById(R.id.preview)
    }

    override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): Holder {
        val view = LayoutInflater.from(parent.context).inflate(R.layout.item_friend_list, parent, false)
        return Holder(view)
    }

    override fun getItemCount(): Int = currentList.size

    override fun onBindViewHolder(holder: Holder, position: Int) {
        val item = getItem(position)
        holder.itemView.animate().cancel()
        holder.itemView.alpha = 1f
        holder.itemView.translationY = 0f
        holder.itemView.scaleX = 1f
        holder.itemView.scaleY = 1f
        CircularAvatar.load(holder.avatar, item.avatarUrl)
        holder.nickname.text = item.nickname
        holder.preview.text = item.bio.orEmpty().ifBlank { "点击查看资料" }
        holder.preview.visibility = View.VISIBLE
        holder.itemView.setOnClickListener { onClick(item.id) }
    }

    private companion object {
        val DIFF = object : DiffUtil.ItemCallback<ge.mo.lin.common.network.FollowUserItem>() {
            override fun areItemsTheSame(
                oldItem: ge.mo.lin.common.network.FollowUserItem,
                newItem: ge.mo.lin.common.network.FollowUserItem,
            ) = oldItem.id == newItem.id

            override fun areContentsTheSame(
                oldItem: ge.mo.lin.common.network.FollowUserItem,
                newItem: ge.mo.lin.common.network.FollowUserItem,
            ) = oldItem == newItem
        }
    }
}
