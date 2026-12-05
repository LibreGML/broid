package ge.mo.lin.feature.mine

import android.content.ClipData
import android.content.ClipboardManager
import android.content.Context
import android.content.Intent
import android.content.res.ColorStateList
import android.graphics.Color
import android.graphics.drawable.GradientDrawable
import android.animation.ObjectAnimator
import android.animation.ValueAnimator
import android.os.Bundle
import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import android.view.animation.LinearInterpolator
import android.widget.ImageView
import android.widget.LinearLayout
import android.widget.PopupMenu
import android.widget.TextView
import androidx.core.graphics.ColorUtils
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.isVisible
import androidx.core.view.updateLayoutParams
import androidx.core.view.updatePadding
import androidx.lifecycle.lifecycleScope
import androidx.recyclerview.widget.GridLayoutManager
import androidx.recyclerview.widget.LinearLayoutManager
import androidx.recyclerview.widget.RecyclerView
import coil.load
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.config.MediaUrl
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.DirectConversationRequest
import ge.mo.lin.common.network.GiftWallAtlasItem
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.network.PublicProfile
import ge.mo.lin.common.network.UserPhotoItem
import ge.mo.lin.common.prefs.ChatThemePalette
import ge.mo.lin.common.prefs.ChatThemeUi
import ge.mo.lin.common.ui.ScrollFadeReveal
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.databinding.ActivityUserProfileBinding
import ge.mo.lin.feature.gift.GiftIcons
import ge.mo.lin.feature.trend.ImageViewerActivity
import ge.mo.lin.feature.trend.TrendDetailActivity
import kotlinx.coroutines.launch
import java.util.Calendar

/** 他人主页：形象照片、资料卡片、个人动态、礼物墙；直播态头像光环；底栏跟随「聊天设置」主题。 */
class UserProfileActivity : BaseActivity<ActivityUserProfileBinding>() {
    private val api = NetworkModule.api
    private val sessions = NetworkModule.sessions
    private val targetId: String by lazy { intent.getStringExtra(EXTRA_USER_ID).orEmpty() }
    private var isFollowing = false
    /** 服务端返回的真实关注关系：按钮动作以此为准（本地 isFollowing 仅用于渲染）。 */
    private var serverFollowing: Boolean? = null
    /** 当前访客是否可打开对方关注/粉丝列表；加载前对他人默认 false（防 fail-open）。 */
    private var fansListVisible = false
    private var profileLoaded = false
    /** 我是否已拉黑对方（决定省略号菜单文案）。 */
    private var blockedByMe = false
    private var blockActionBusy = false
    private var liveRoomId: String? = null
    private var liveRoomTitle: String? = null
    /** 可预览的远端头像 / 主页背景（空则点击提示暂无）。 */
    private var previewAvatarUrl: String? = null
    private var previewBackgroundUrl: String? = null
    private var trendFadeReveal: ScrollFadeReveal? = null
    private var skeletonPulse: ObjectAnimator? = null
    private val photoAlbumAdapter = ProfilePhotoAlbumAdapter { urls, index ->
        ImageViewerActivity.start(this, urls, index)
    }
    private val giftWallAdapter = ProfileGiftWallAdapter()
    private val deletingTrendIds = mutableSetOf<String>()
    private val openOwnTrendDetail = registerForActivityResult(
        androidx.activity.result.contract.ActivityResultContracts.StartActivityForResult(),
    ) { result ->
        if (result.resultCode == RESULT_OK) loadUserTrends()
    }
    private val trendAdapter by lazy {
        val self = targetId.isNotBlank() && targetId == sessions.userId
        ge.mo.lin.feature.trend.UgbTrendCardAdapter(
            onOpen = { item ->
                val intent = Intent(this, TrendDetailActivity::class.java)
                    .putExtra(TrendDetailActivity.EXTRA_TREND_ID, item.id)
                if (self) openOwnTrendDetail.launch(intent) else startActivity(intent)
            },
            onDelete = if (self) { item -> confirmDeleteOwnTrend(item) } else null,
        )
    }

    override val fitsSystemWindowInsets = false

    override fun inflateBinding(inflater: LayoutInflater) = ActivityUserProfileBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        window.setBackgroundDrawableResource(android.R.color.transparent)
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { _, insets ->
            val bars = insets.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout())
            binding.statusBarSpace.layoutParams = binding.statusBarSpace.layoutParams
                .also { it.height = bars.top }
            binding.statusBarSpace.requestLayout()
            val baseBottom = (8f * resources.displayMetrics.density).toInt()
            binding.bottomChrome.updatePadding(bottom = baseBottom + bars.bottom)
            binding.scrollView.updatePadding(bottom = 0)
            insets
        }
        ViewCompat.requestApplyInsets(binding.root)
        binding.backButton.setOnClickListener { finish() }
        binding.moreButton.setOnClickListener { showMoreMenu() }
        binding.copyUid.setOnClickListener {
            val uid = binding.uidTv.text?.toString().orEmpty()
            if (uid.isNotEmpty()) {
                val cm = getSystemService(Context.CLIPBOARD_SERVICE) as ClipboardManager
                cm.setPrimaryClip(ClipData.newPlainText("ugb_uid", uid))
            }
        }
        binding.statFollowingCard.setOnClickListener { openFansList(showFollowing = true) }
        binding.statFollowersCard.setOnClickListener { openFansList(showFollowing = false) }
        binding.followButton.setOnClickListener { toggleFollow() }
        binding.chatButton.setOnClickListener { openChat() }
        // 头部空白区 / 背景图：预览主页背景；头像单独处理（直播中可选进房）。
        binding.header.setOnClickListener { openBackgroundPreview() }
        binding.headerBg.setOnClickListener { openBackgroundPreview() }
        binding.avatarFrame.setOnClickListener { onAvatarClicked() }
        binding.avatar.setOnClickListener { onAvatarClicked() }

        binding.photoAlbumList.layoutManager =
            LinearLayoutManager(this, LinearLayoutManager.HORIZONTAL, false)
        binding.photoAlbumList.adapter = photoAlbumAdapter
        binding.profileTrendList.layoutManager = LinearLayoutManager(this)
        binding.profileTrendList.adapter = trendAdapter
        binding.profileTrendList.isNestedScrollingEnabled = false
        trendFadeReveal = ScrollFadeReveal(binding.scrollView, binding.profileTrendList).also { it.attach() }
        binding.giftWallList.layoutManager = GridLayoutManager(this, 4)
        binding.giftWallList.adapter = giftWallAdapter
        binding.giftWallList.isNestedScrollingEnabled = false

        applyActionTheme()
        showLoadingPlaceholders()
        load()
    }

    override fun onResume() {
        super.onResume()
        applyActionTheme()
    }

    override fun onDestroy() {
        stopSkeletonPulse()
        trendFadeReveal?.detach()
        trendFadeReveal = null
        super.onDestroy()
    }

    /** 网络未返回前保持与有数据相同的页面骨架，避免关注/粉丝顶到头像上、白区空塌。 */
    private fun showLoadingPlaceholders() = with(binding) {
        nickname.text = getString(R.string.profile_loading_nickname)
        nickname.alpha = 0.72f
        uidTv.text = getString(R.string.profile_uid_loading)
        binding.followButton.isEnabled = false
        uidTv.isVisible = true
        copyUid.isVisible = false
        ipTv.isVisible = false
        countFollowing.text = getString(R.string.profile_stat_placeholder)
        countFollowers.text = getString(R.string.profile_stat_placeholder)
        profileCardSkeleton.isVisible = true
        signature.isVisible = false
        interestTags.isVisible = false
        interestTags.removeAllViews()
        photoAlbumBlock.isVisible = false
        profileTrendList.isVisible = false
        profileTrendEmpty.isVisible = true
        giftWallList.isVisible = false
        giftWallStats.isVisible = false
        giftWallEmpty.isVisible = true
        startSkeletonPulse()
    }

    private fun startSkeletonPulse() {
        stopSkeletonPulse()
        val target = binding.profileCardSkeleton
        skeletonPulse = ObjectAnimator.ofFloat(target, View.ALPHA, 1f, 0.45f, 1f).apply {
            duration = 1200L
            repeatCount = ValueAnimator.INFINITE
            interpolator = LinearInterpolator()
            start()
        }
    }

    private fun stopSkeletonPulse() {
        skeletonPulse?.cancel()
        skeletonPulse = null
        binding.profileCardSkeleton.alpha = 1f
    }

    /** 关注 / 聊天 / 直播环：跟随设置「聊天设置」主题。 */
    private fun applyActionTheme() {
        val theme = ChatThemePalette.current()
        val density = resources.displayMetrics.density
        renderFollowButton(theme)
        binding.chatButton.background = ChatThemeUi.primaryButton(theme, density)
        binding.chatButtonLabel.setTextColor(Color.WHITE)
        binding.chatButtonIcon.imageTintList = ColorStateList.valueOf(Color.WHITE)
        binding.avatarLiveRing.setThemeColors(theme.accent, theme.soft)
    }

    private fun showMoreMenu() {
        PopupMenu(this, binding.moreButton).apply {
            menu.add(0, MENU_REPORT, 0, R.string.chat_setting_report)
            menu.add(
                0,
                MENU_BLOCK,
                1,
                if (blockedByMe) R.string.chat_setting_unblacklist else R.string.chat_setting_blacklist,
            )
            setOnMenuItemClickListener { item ->
                when (item.itemId) {
                    MENU_REPORT -> {
                        ReportUserSheet.show(this@UserProfileActivity)
                        true
                    }
                    MENU_BLOCK -> {
                        toggleBlock()
                        true
                    }
                    else -> false
                }
            }
        }.show()
    }

    private fun toggleBlock() {
        val uid = targetId
        if (uid.isBlank() || blockActionBusy) return
        blockActionBusy = true
        val removing = blockedByMe
        lifecycleScope.launch {
            val result = if (removing) {
                runCatching { api.unblockUser(uid) }
            } else {
                runCatching { api.blockUser(uid) }
            }
            result
                .onSuccess {
                    blockedByMe = !removing
                    if (removing) {
                        UgbTip.show(this@UserProfileActivity, R.string.chat_unblacklist_done)
                    } else {
                        isFollowing = false
                        applyActionTheme()
                        UgbTip.show(this@UserProfileActivity, R.string.chat_blacklist_done)
                    }
                }
                .onFailure {
                    UgbTip.show(
                        this@UserProfileActivity,
                        ApiErrorMapper.message(it).ifBlank {
                            getString(
                                if (removing) R.string.blacklist_unblock_failed
                                else R.string.blacklist_load_failed,
                            )
                        },
                    )
                }
            blockActionBusy = false
        }
    }

    private fun refreshBlockedState() {
        val uid = targetId
        if (uid.isBlank()) return
        lifecycleScope.launch {
            runCatching { api.myBlocks() }
                .onSuccess { list ->
                    blockedByMe = list.any { it.id == uid }
                }
        }
    }

    private fun loadUserTrends() {
        if (targetId.isBlank()) return
        lifecycleScope.launch {
            val rows = runCatching {
                api.trends(limit = 50, userId = targetId).data.items
            }.getOrDefault(emptyList())
            trendAdapter.submitList(rows) { trendFadeReveal?.onDataChanged() }
            binding.profileTrendEmpty.visibility = if (rows.isEmpty()) View.VISIBLE else View.GONE
            binding.profileTrendList.visibility = if (rows.isEmpty()) View.GONE else View.VISIBLE
        }
    }

    private fun confirmDeleteOwnTrend(item: ge.mo.lin.common.network.TrendItem) {
        if (item.id.isBlank() || item.id in deletingTrendIds) return
        ge.mo.lin.ui.common.UgbDialog.Builder(this)
            .setTitle(getString(R.string.trend_delete_confirm_title))
            .setMessage(getString(R.string.trend_delete_confirm_message))
            .setPositiveButtonStyle(R.drawable.bg_trend_send)
            .setNegativeButtonStyle(
                R.drawable.bg_trend_comment_cancel,
                androidx.core.content.ContextCompat.getColor(this, R.color.trend_comment_blue),
            )
            .setNegativeButton(getString(R.string.common_cancel))
            .setPositiveButton(getString(R.string.trend_delete)) {
                if (!deletingTrendIds.add(item.id)) return@setPositiveButton
                lifecycleScope.launch {
                    runCatching { api.deleteTrend(item.id) }
                        .onSuccess {
                            UgbTip.success(this@UserProfileActivity, getString(R.string.trend_delete_done))
                            loadUserTrends()
                        }
                        .onFailure {
                            UgbTip.show(this@UserProfileActivity, ApiErrorMapper.message(it))
                        }
                    deletingTrendIds.remove(item.id)
                }
            }
            .show()
    }

    private fun loadGiftWall() {
        if (targetId.isBlank()) return
        lifecycleScope.launch {
            runCatching { api.userGiftWall(targetId, side = "received").data }
                .onSuccess { atlas ->
                    val received = atlas.items.filter { it.lit && it.count > 0 }
                    giftWallAdapter.submit(received)
                    val empty = received.isEmpty()
                    binding.giftWallEmpty.visibility = if (empty) View.VISIBLE else View.GONE
                    binding.giftWallList.visibility = if (empty) View.GONE else View.VISIBLE
                    binding.giftWallStats.visibility = if (empty) View.GONE else View.VISIBLE
                    if (!empty) {
                        binding.giftWallStats.text = getString(
                            R.string.profile_gift_stats,
                            atlas.stats.uniqueGifts.coerceAtLeast(received.size),
                            atlas.stats.totalCount.coerceAtLeast(received.sumOf { it.count }),
                        )
                    }
                }
                .onFailure {
                    giftWallAdapter.submit(emptyList())
                    binding.giftWallEmpty.visibility = View.VISIBLE
                    binding.giftWallList.visibility = View.GONE
                    binding.giftWallStats.visibility = View.GONE
                }
        }
    }

    private fun openFansList(showFollowing: Boolean) {
        val self = targetId.isNotBlank() && targetId == sessions.userId
        if (self) {
            FansAttentionActivity.open(this, showFollowing = showFollowing, userId = targetId)
            return
        }
        if (!profileLoaded) return
        if (!fansListVisible) {
            UgbTip.show(this, getString(R.string.privacy_fans_list_private))
            return
        }
        FansAttentionActivity.open(this, showFollowing = showFollowing, userId = targetId)
    }

    private fun load() {
        if (targetId.isBlank()) return
        refreshBlockedState()
        lifecycleScope.launch {
            runCatching { api.userProfile(targetId, recordVisit = 1) }
                .onSuccess { profile ->
                    profileLoaded = true
                    fansListVisible = profile.id == sessions.userId || profile.fansListVisible
                    render(profile)
                    // 主页能打开说明双方未互拒访问；仍以黑名单列表为准刷新菜单态
                    refreshBlockedState()
                    loadUserTrends()
                    loadGiftWall()
                }
                .onFailure {
                    UgbTip.show(binding.root, ApiErrorMapper.message(it))
                }
        }
    }

    private fun render(profile: PublicProfile) = with(binding) {
        stopSkeletonPulse()
        isFollowing = profile.isFollowing
        serverFollowing = profile.isFollowing
        binding.followButton.isEnabled = true
        blockedByMe = profile.blockedByMe
        nickname.alpha = 1f
        nickname.text = profile.nickname.ifBlank { getString(R.string.mine_tab_title) }
        previewAvatarUrl = MediaUrl.resolve(profile.avatarUrl)?.takeIf { it.isNotBlank() }
        ge.mo.lin.common.ui.CircularAvatar.load(avatar, profile.avatarUrl)
        val bg = MediaUrl.resolve(profile.backgroundUrl)?.takeIf { it.isNotBlank() }
        previewBackgroundUrl = bg
        if (bg != null) {
            val requestUrl = ge.mo.lin.common.ui.ProgressiveFeedImages.sizedPreviewUrl(bg, 720)
            if (headerBg.getTag(R.id.ugb_coil_bound_url) != requestUrl || headerBg.drawable == null) {
                headerBg.setTag(R.id.ugb_coil_bound_url, requestUrl)
                val w = resources.displayMetrics.widthPixels.coerceAtLeast(720)
                val h = (280f * resources.displayMetrics.density).toInt().coerceAtLeast(320)
                headerBg.load(requestUrl) {
                    size(w, h)
                    memoryCacheKey("profile-bg:$requestUrl")
                    diskCacheKey("profile-bg:$requestUrl")
                    crossfade(headerBg.drawable == null)
                    placeholder(R.drawable.bg_mine_top)
                    error(R.drawable.bg_mine_top)
                    fallback(R.drawable.bg_mine_top)
                }
            }
            ge.mo.lin.common.media.ImageWarmup.prefetch(this@UserProfileActivity, profile.avatarUrl, profile.backgroundUrl)
        } else {
            headerBg.setTag(R.id.ugb_coil_bound_url, null)
            headerBg.setImageResource(R.drawable.bg_mine_top)
        }
        val ip = profile.region?.takeIf(String::isNotBlank) ?: profile.city?.takeIf(String::isNotBlank)
        ipTv.isVisible = !ip.isNullOrBlank()
        ipTv.text = ip?.let { getString(R.string.mine_ip_fmt, it) }.orEmpty()
        val uid = profile.publicId ?: profile.id
        uidTv.text = uid
        uidTv.isVisible = uid.isNotBlank()
        copyUid.isVisible = uid.isNotBlank()
        uidTv.updateLayoutParams<LinearLayout.LayoutParams> {
            marginStart = (MineIdSpacing.marginStartDp(ipTv.isVisible) * resources.displayMetrics.density).toInt()
        }
        val age = profile.birthYear
            ?.takeIf { it in 1900..Calendar.getInstance().get(Calendar.YEAR) }
            ?.let { Calendar.getInstance().get(Calendar.YEAR) - it }
        genderPill.visibility = if (age == null) View.GONE else View.VISIBLE
        if (age != null) {
            genderAgeTv.text = age.toString()
            genderIcon.setImageResource(
                if (profile.gender == "FEMALE") R.drawable.ic_gender_girl_red else R.drawable.ic_gender_boy_blue,
            )
        }
        newbieBadge.visibility = if (profile.isNewbie) View.VISIBLE else View.GONE
        ge.mo.lin.common.ui.VipBadge.bind(vipBadge, profile.vipActive, profile.vipTier)
        val voice = ge.mo.lin.common.util.VoiceTypes.normalize(profile.voiceType).orEmpty()
        if (voice.isNotEmpty()) {
            voiceBadge.visibility = View.VISIBLE
            voiceBadge.text = voice
        } else {
            voiceBadge.visibility = View.GONE
        }
        if (profile.popularityLevel > 0) {
            popularityBadge.visibility = View.VISIBLE
            popularityBadge.text = getString(R.string.profile_popularity_level, profile.popularityLevel)
        } else {
            popularityBadge.visibility = View.GONE
        }
        renderPersonaBadges(profile.personaTags)
        countFollowing.text = profile.followingCount.toString()
        countFollowers.text = profile.followersCount.toString()
        profileCardSkeleton.isVisible = false
        signature.text = profile.bio?.takeIf { it.isNotBlank() }
            ?: getString(R.string.mine_signature_empty)
        signature.isVisible = true
        photoAlbumAdapter.submit(profile.photos)
        photoAlbumBlock.isVisible = profile.photos.isNotEmpty()
        if (profile.photos.isNotEmpty()) {
            ge.mo.lin.common.media.ImageWarmup.prefetch(
                this@UserProfileActivity,
                *profile.photos.map { it.url }.toTypedArray(),
            )
        }
        renderInterestTags(profile.interests)
        interestTags.isVisible = interestTags.childCount > 0
        applyActionTheme()
        val self = profile.id == sessions.userId
        followButton.visibility = if (self) View.GONE else View.VISIBLE
        moreButton.visibility = if (self) View.GONE else View.VISIBLE
        bottomChrome.visibility = if (self) View.GONE else View.VISIBLE
        liveRoomId = null
        liveRoomTitle = null
        avatarLiveRing.setLive(false)
        loadLiveState(profile)
    }

    private fun onAvatarClicked() {
        if (!liveRoomId.isNullOrBlank()) {
            showLiveAvatarMenu()
            return
        }
        openAvatarPreview()
    }

    private fun openAvatarPreview() {
        val url = previewAvatarUrl
        if (url.isNullOrBlank()) {
            UgbTip.show(binding.root, R.string.profile_preview_no_avatar)
            return
        }
        ImageViewerActivity.start(this, listOf(url), 0)
    }

    private fun openBackgroundPreview() {
        val url = previewBackgroundUrl
        if (url.isNullOrBlank()) {
            UgbTip.show(binding.root, R.string.profile_preview_no_background)
            return
        }
        ImageViewerActivity.start(this, listOf(url), 0)
    }

    private fun showLiveAvatarMenu() {
        PopupMenu(this, binding.avatar).apply {
            menu.add(0, MENU_AVATAR_PREVIEW, 0, R.string.profile_preview_avatar)
            menu.add(0, MENU_AVATAR_ENTER_LIVE, 1, R.string.popular_host_enter_now)
            setOnMenuItemClickListener { item ->
                when (item.itemId) {
                    MENU_AVATAR_PREVIEW -> {
                        openAvatarPreview()
                        true
                    }
                    MENU_AVATAR_ENTER_LIVE -> {
                        enterLiveRoom()
                        true
                    }
                    else -> false
                }
            }
        }.show()
    }

    private fun enterLiveRoom() {
        val id = liveRoomId ?: return
        startActivity(
            Intent(this, ge.mo.lin.feature.voiceroom.VoiceRoomSessionActivity::class.java)
                .putExtra(ge.mo.lin.feature.voiceroom.VoiceRoomSessionActivity.EXTRA_ROOM_ID, id)
                .putExtra(
                    ge.mo.lin.feature.voiceroom.VoiceRoomSessionActivity.EXTRA_ROOM_TITLE,
                    liveRoomTitle.orEmpty(),
                ),
        )
    }

    private fun loadLiveState(profile: PublicProfile) {
        lifecycleScope.launch {
            val room = runCatching {
                api.partyRooms(page = 1, pageSize = 40).data.items
                    .firstOrNull { it.ownerUserId == profile.id || it.owner.id == profile.id }
            }.getOrNull()
            if (room == null) {
                liveRoomId = null
                liveRoomTitle = null
                binding.avatarLiveRing.setLive(false)
                return@launch
            }
            liveRoomId = room.id
            liveRoomTitle = room.title
            applyActionTheme()
            binding.avatarLiveRing.setLive(true)
        }
    }

    private fun renderFollowButton(theme: ChatThemePalette = ChatThemePalette.current()) {
        val density = resources.displayMetrics.density
        val following = isFollowing
        binding.followButtonLabel.text = getString(if (following) R.string.profile_following else R.string.mine_follow)
        if (following) {
            binding.followButton.background = GradientDrawable().apply {
                setColor(0xFFF3F4F6.toInt())
                cornerRadius = 22f * density
            }
            binding.followButtonLabel.setTextColor(0xFF9CA3AF.toInt())
            binding.followButtonIcon.imageTintList = ColorStateList.valueOf(0xFF9CA3AF.toInt())
        } else {
            binding.followButton.background = ChatThemeUi.softFillButton(theme, density)
            val ink = ColorUtils.blendARGB(theme.accent, Color.BLACK, 0.28f)
            binding.followButtonLabel.setTextColor(ink)
            binding.followButtonIcon.imageTintList = ColorStateList.valueOf(theme.accent)
        }
        binding.followButtonIcon.setImageResource(R.drawable.ic_profile_follow_heart)
    }

    private fun toggleFollow() {
        val target = targetId
        if (target.isBlank()) return
        // 未拿到目标用户关系前不下发：避免对已关注的人重复 follow。
        val action = FollowTogglePlan.action(serverFollowing, profileLoaded) ?: return
        lifecycleScope.launch {
            runCatching {
                when (action) {
                    FollowAction.FOLLOW -> api.followUser(target)
                    FollowAction.UNFOLLOW -> api.unfollowUser(target)
                }
            }.onSuccess { result ->
                serverFollowing = result.following
                isFollowing = result.following
                renderFollowButton()
                load()
            }.onFailure {
                UgbTip.show(binding.root, ApiErrorMapper.message(it))
            }
        }
    }

    private fun openChat() {
        lifecycleScope.launch {
            runCatching { api.directConversation(DirectConversationRequest(targetId)) }
                .onSuccess { result ->
                    startActivity(
                        Intent(this@UserProfileActivity, ChatActivity::class.java)
                            .putExtra(ChatActivity.EXTRA_CONVERSATION_ID, result.data.conversationId)
                            .putExtra(ChatActivity.EXTRA_PEER_NAME, binding.nickname.text?.toString().orEmpty())
                            .putExtra(ChatActivity.EXTRA_PEER_ID, targetId),
                    )
                }
                .onFailure {
                    UgbTip.show(binding.root, ApiErrorMapper.message(it))
                }
        }
    }

    private fun renderPersonaBadges(tags: List<String>) = with(binding) {
        personaBadges.removeAllViews()
        val density = resources.displayMetrics.density
        val gap = (6 * density).toInt()
        val theme = ChatThemePalette.current()
        // 与萌新/声线同款小胶囊：实心底 + 白字，色相在主题 accent 附近轻旋，避免大白块
        val fills = listOf(
            theme.accent,
            ColorUtils.blendARGB(theme.accent, 0xFF5B8DEF.toInt(), 0.35f),
            ColorUtils.blendARGB(theme.accent, 0xFF3EBD4E.toInt(), 0.28f),
            ColorUtils.blendARGB(theme.bubbleEnd, theme.accent, 0.4f),
            ColorUtils.blendARGB(theme.accent, 0xFFE8A23A.toInt(), 0.30f),
            ColorUtils.blendARGB(theme.accent, Color.BLACK, 0.12f),
        )
        val ordered = PersonaTagCatalog.flattenDisplay(tags).ifEmpty {
            tags.map { it.trim() }.filter { it.isNotBlank() }.distinct()
        }
        ordered.take(PersonaTagCatalog.MAX_TOTAL).forEachIndexed { index, tag ->
            val chip = TextView(this@UserProfileActivity).apply {
                text = tag
                textSize = 10f
                setTextColor(Color.WHITE)
                includeFontPadding = false
                setTypeface(typeface, android.graphics.Typeface.BOLD)
                background = GradientDrawable().apply {
                    setColor(fills[index % fills.size])
                    cornerRadius = 9f * density
                }
                gravity = android.view.Gravity.CENTER
                maxLines = 1
                ellipsize = android.text.TextUtils.TruncateAt.END
                minHeight = (18 * density).toInt()
                setPadding((8 * density).toInt(), 0, (8 * density).toInt(), 0)
            }
            val lp = com.google.android.flexbox.FlexboxLayout.LayoutParams(
                ViewGroup.LayoutParams.WRAP_CONTENT,
                (18 * density).toInt(),
            ).apply {
                setMargins(0, 0, gap, gap)
            }
            personaBadges.addView(chip, lp)
        }
    }

    private fun renderInterestTags(tags: List<String>) = with(binding) {
        interestTags.removeAllViews()
        interestTags.visibility = if (tags.isEmpty()) View.GONE else View.VISIBLE
        val density = resources.displayMetrics.density
        val theme = ChatThemePalette.current()
        tags.take(6).forEach { tag ->
            val pill = TextView(this@UserProfileActivity).apply {
                text = tag
                textSize = 12f
                setTextColor(ColorUtils.blendARGB(theme.accent, Color.BLACK, 0.35f))
                includeFontPadding = false
                background = GradientDrawable().apply {
                    setColor(ColorUtils.setAlphaComponent(theme.accent, 0x18))
                    cornerRadius = 12f * density
                }
                setPadding((10 * density).toInt(), (5 * density).toInt(), (10 * density).toInt(), (5 * density).toInt())
                layoutParams = LinearLayout.LayoutParams(
                    ViewGroup.LayoutParams.WRAP_CONTENT, ViewGroup.LayoutParams.WRAP_CONTENT,
                ).apply { marginEnd = (8 * density).toInt() }
            }
            interestTags.addView(pill)
        }
    }

    companion object {
        const val EXTRA_USER_ID = "user_id"
        private const val MENU_REPORT = 1
        private const val MENU_BLOCK = 2
        private const val MENU_AVATAR_PREVIEW = 3
        private const val MENU_AVATAR_ENTER_LIVE = 4

        fun start(context: Context, userId: String) {
            context.startActivity(Intent(context, UserProfileActivity::class.java).putExtra(EXTRA_USER_ID, userId))
        }
    }
}

private class ProfilePhotoAlbumAdapter(
    private val onOpen: (urls: List<String>, index: Int) -> Unit,
) : RecyclerView.Adapter<ProfilePhotoAlbumAdapter.Holder>() {
    private var items: List<UserPhotoItem> = emptyList()
    private var previewUrls: List<String> = emptyList()

    fun submit(list: List<UserPhotoItem>) {
        items = list
        previewUrls = list.mapNotNull { MediaUrl.resolve(it.url)?.takeIf(String::isNotBlank) }
        notifyDataSetChanged()
    }

    override fun getItemCount(): Int = items.size

    override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): Holder {
        val view = LayoutInflater.from(parent.context).inflate(R.layout.item_mine_photo, parent, false)
        return Holder(view)
    }

    override fun onBindViewHolder(holder: Holder, position: Int) {
        ge.mo.lin.common.ui.FastThumbs.bind(
            holder.photo,
            items[position].url,
            placeholder = R.drawable.bg_mine_avatar,
        )
        holder.photo.setOnClickListener {
            if (previewUrls.isEmpty()) return@setOnClickListener
            val resolved = MediaUrl.resolve(items[position].url)?.takeIf { it.isNotBlank() } ?: return@setOnClickListener
            val index = previewUrls.indexOf(resolved).coerceAtLeast(0)
            onOpen(previewUrls, index)
        }
    }

    class Holder(view: View) : RecyclerView.ViewHolder(view) {
        val photo: ImageView = view.findViewById(R.id.photo)
    }
}

private class ProfileGiftWallAdapter : RecyclerView.Adapter<ProfileGiftWallAdapter.Holder>() {
    private var items: List<GiftWallAtlasItem> = emptyList()

    fun submit(list: List<GiftWallAtlasItem>) {
        items = list
        notifyDataSetChanged()
    }

    override fun getItemCount(): Int = items.size

    override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): Holder {
        val view = LayoutInflater.from(parent.context)
            .inflate(R.layout.item_mine_gift_wall_cell, parent, false)
        return Holder(view)
    }

    override fun onBindViewHolder(holder: Holder, position: Int) {
        val item = items[position]
        val key = item.giftCode.ifBlank { item.name }
        GiftIcons.bind(holder.icon, key)
        holder.icon.colorFilter = null
        holder.icon.alpha = 1f
        holder.name.text = item.name.ifBlank { "礼物" }
        holder.name.alpha = 1f
        holder.badge.visibility = View.VISIBLE
        holder.badge.text = if (item.count > 99) "99+" else item.count.toString()
    }

    class Holder(view: View) : RecyclerView.ViewHolder(view) {
        val icon: ImageView = view.findViewById(R.id.giftWallIcon)
        val name: TextView = view.findViewById(R.id.giftWallName)
        val badge: TextView = view.findViewById(R.id.giftWallBadge)
    }
}

