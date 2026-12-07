package ge.mo.lin.feature.main

import ge.mo.lin.common.util.runCatchingCancellable
import android.content.ClipData
import android.content.ClipboardManager
import android.content.Context
import android.content.Intent
import android.graphics.ColorMatrix
import android.graphics.ColorMatrixColorFilter
import android.graphics.Typeface
import android.net.Uri
import android.os.Bundle
import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import android.widget.ImageView
import android.widget.LinearLayout
import android.widget.TextView
import androidx.activity.result.PickVisualMediaRequest
import androidx.activity.result.contract.ActivityResultContracts
import androidx.core.content.ContextCompat
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.ViewModelProvider
import androidx.lifecycle.lifecycleScope
import androidx.lifecycle.repeatOnLifecycle
import androidx.recyclerview.widget.GridLayoutManager
import androidx.recyclerview.widget.LinearLayoutManager
import androidx.recyclerview.widget.RecyclerView
import com.google.android.material.bottomsheet.BottomSheetDialog
import coil.load
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseFragment
import ge.mo.lin.common.config.ApiConfig
import ge.mo.lin.common.config.MediaUrl
import ge.mo.lin.common.media.MediaAuditWait
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.EditProfileRequest
import ge.mo.lin.common.network.GiftWallAtlasItem
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.network.UserPhotoItem
import ge.mo.lin.databinding.FragmentMineBinding
import ge.mo.lin.feature.gift.GiftIcons
import ge.mo.lin.feature.mine.MineIdSpacing
import ge.mo.lin.feature.mine.SettingsActivity
import ge.mo.lin.feature.mine.EditUserInfoActivity
import ge.mo.lin.feature.mine.FansAttentionActivity
import ge.mo.lin.feature.mine.RechargeActivity
import ge.mo.lin.feature.mine.VisitorsActivity
import ge.mo.lin.feature.trend.TrendDetailActivity
import kotlinx.coroutines.Job
import kotlinx.coroutines.currentCoroutineContext
import kotlinx.coroutines.delay
import kotlinx.coroutines.isActive
import kotlinx.coroutines.launch
import kotlinx.coroutines.ensureActive
import ge.mo.lin.common.network.RecentGiftItem
import ge.mo.lin.common.prefs.GiftBannerSeenStore
import ge.mo.lin.common.widget.AcrylicBlurView
import ge.mo.lin.feature.gift.GiftBannerFeed
import ge.mo.lin.feature.voiceroom.VoiceRoomSessionActivity
import ge.mo.lin.common.ui.UgbTip
import coil.transform.CircleCropTransformation

class NewMineFragment : BaseFragment<FragmentMineBinding>(), ScrollToTop {
    private val viewModel: MineViewModel by lazy {
        ViewModelProvider(this)[MineViewModel::class.java]
    }
    private val photoAlbumAdapter = MinePhotoAlbumAdapter()
    private val giftWallAdapter = MineGiftWallAdapter()
    private val mineTrendAdapter = ge.mo.lin.feature.trend.UgbTrendCardAdapter(
        onOpen = { item ->
            openTrendDetail.launch(
                Intent(requireContext(), TrendDetailActivity::class.java)
                    .putExtra(TrendDetailActivity.EXTRA_TREND_ID, item.id),
            )
        },
        onDelete = { item -> confirmDeleteMineTrend(item) },
    )
    private var giftTickerJob: Job? = null
    private var giftWallSide: String = "received"
    private val api = NetworkModule.api
    private val deletingTrendIds = mutableSetOf<String>()
    /** 从编辑/充值等页返回时强制拉完整资料。 */
    private var profileDirty = false
    private var boundBackgroundUrl: String? = null
    private var photoAlbumLoadedForUser: String? = null

    private val openTrendDetail = registerForActivityResult(
        ActivityResultContracts.StartActivityForResult(),
    ) { result ->
        if (result.resultCode == android.app.Activity.RESULT_OK) {
            loadMineTrends()
        }
    }

    private val pickBackground = registerForActivityResult(
        ActivityResultContracts.PickVisualMedia(),
    ) { uri -> uri?.let { uploadBackground(it) } }

    override fun inflateBinding(inflater: LayoutInflater, container: ViewGroup?): FragmentMineBinding =
        FragmentMineBinding.inflate(inflater, container, false)

    override fun onViewCreated(view: View, savedInstanceState: Bundle?) {
        super.onViewCreated(view, savedInstanceState)
        binding.avatar.clipToOutline = true
        binding.avatar.outlineProvider = object : android.view.ViewOutlineProvider() {
            override fun getOutline(view: View, outline: android.graphics.Outline) {
                outline.setOval(0, 0, view.width, view.height)
            }
        }
        // 钱包胶囊：图标圆形裁剪。
        binding.walletEntryIcon.clipToOutline = true
        binding.walletEntryIcon.outlineProvider = object : android.view.ViewOutlineProvider() {
            override fun getOutline(view: View, outline: android.graphics.Outline) {
                outline.setOval(0, 0, view.width, view.height)
            }
        }
        val pillRadius = 30f * resources.displayMetrics.density
        binding.walletEntry.clipToOutline = true
        binding.walletEntry.outlineProvider = object : android.view.ViewOutlineProvider() {
            override fun getOutline(view: View, outline: android.graphics.Outline) {
                outline.setRoundRect(0, 0, view.width, view.height, pillRadius)
            }
        }
        binding.walletEntryBlur.setupWith(
            target = binding.headerBlurCapture,
            overlay = AcrylicBlurView.BLACK_OVERLAY,
            radiusDp = 36f,
            downsample = 4f,
        )
        binding.header.clipChildren = false
        binding.header.clipToPadding = false
        binding.scrollView.clipChildren = false
        // 白色面板顶圆角：与 bg_mine_sheet_top 一致，仅裁切上沿，避免直角白底叠层。
        val sheetTopRadius = 24f * resources.displayMetrics.density
        binding.mineSheet.clipToOutline = true
        binding.mineSheet.outlineProvider = object : android.view.ViewOutlineProvider() {
            override fun getOutline(view: View, outline: android.graphics.Outline) {
                outline.setRoundRect(0, 0, view.width, view.height + sheetTopRadius.toInt(), sheetTopRadius)
            }
        }
        // 红角标完整圆形：关闭裁剪。
        binding.statsRow.clipChildren = false
        binding.statsRow.clipToPadding = false
        binding.followEntry.clipChildren = false
        binding.followEntry.clipToPadding = false
        binding.visitorEntry.clipChildren = false
        binding.visitorEntry.clipToPadding = false
        // 头图滚透到状态栏后面：状态栏内边距转到头部内部占位 View。
        ViewCompat.setOnApplyWindowInsetsListener(view) { v, insets ->
            val bars = insets.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout())
            binding.statusBarSpace.layoutParams = binding.statusBarSpace.layoutParams
                .also { it.height = bars.top }
            binding.statusBarSpace.requestLayout()
            ge.mo.lin.common.ui.MainTabChrome.applyBottomOverlayPadding(binding.scrollView, insets)
            insets
        }
        ViewCompat.requestApplyInsets(view)
        binding.photoAlbumList.layoutManager =
            LinearLayoutManager(requireContext(), LinearLayoutManager.HORIZONTAL, false)
        binding.photoAlbumList.adapter = photoAlbumAdapter
        binding.headerBg.setOnClickListener {
            pickBackground.launch(PickVisualMediaRequest(ActivityResultContracts.PickVisualMedia.ImageOnly))
        }
        binding.profileError.setOnClickListener { viewModel.retry() }
        binding.copyUid.setOnClickListener {
            val uid = binding.uidTv.text?.toString().orEmpty()
            if (uid.isNotEmpty()) {
                val cm = requireContext().getSystemService(Context.CLIPBOARD_SERVICE) as ClipboardManager
                cm.setPrimaryClip(ClipData.newPlainText("ugb_uid", uid))
            }
        }
        // 真实入口跳转（目标页均已实现）。
        binding.walletEntry.setOnClickListener {
            profileDirty = true
            ge.mo.lin.feature.mine.WalletActivity.start(requireContext())
        }
        binding.rechargeCard.setOnClickListener { goDirty(RechargeActivity::class.java) }
        binding.goRecharge.setOnClickListener { goDirty(RechargeActivity::class.java) }
        binding.merchantsCard.setOnClickListener {
            ge.mo.lin.feature.mall.MallShelfActivity.startOfficial(requireContext())
        }
        binding.editEntry.setOnClickListener { goDirty(EditUserInfoActivity::class.java) }
        binding.editProfile.setOnClickListener { goDirty(EditUserInfoActivity::class.java) }
        binding.profileCompletenessCard.setOnClickListener { goDirty(EditUserInfoActivity::class.java) }
        binding.followEntry.setOnClickListener {
            viewModel.markFansRead()
            FansAttentionActivity.open(requireContext(), showFollowing = true)
        }
        binding.fansEntry.setOnClickListener {
            viewModel.markFansRead()
            FansAttentionActivity.open(requireContext(), showFollowing = false)
        }
        binding.visitorEntry.setOnClickListener {
            viewModel.markVisitorsRead()
            go(VisitorsActivity::class.java)
        }
        binding.settingsEntry.setOnClickListener {
            ge.mo.lin.feature.mine.AboutPlanetAssets.prefetch()
            startActivity(Intent(requireContext(), SettingsActivity::class.java))
        }
        binding.lvVipCard.setOnClickListener {
            ge.mo.lin.feature.mine.VipActivity.start(requireContext())
        }
        binding.mineTrendList.layoutManager = LinearLayoutManager(requireContext())
        binding.mineTrendList.adapter = mineTrendAdapter
        binding.mineTrendList.isNestedScrollingEnabled = false
        binding.giftWallList.layoutManager = GridLayoutManager(requireContext(), 4)
        binding.giftWallList.adapter = giftWallAdapter
        binding.giftWallList.isNestedScrollingEnabled = false
        binding.giftSideReceived.setOnClickListener { selectGiftWallSide("received") }
        binding.giftSideSent.setOnClickListener { selectGiftWallSide("sent") }
        // 关于我 / 动态 / 礼物：默认「关于我」。波浪/爱心跟首页粉，去掉青绿。
        val wavePink = ContextCompat.getColor(requireContext(), R.color.ugb_home_accent_pink)
        binding.giftUnderline.setColorFilter(wavePink)
        binding.aboutTabMeHeart.setColorFilter(wavePink)
        val tabs = linkedMapOf(
            binding.aboutTabMe to binding.aboutMePage,
            binding.aboutTabTrend to binding.trendPage,
            binding.aboutTabGift to binding.giftPage,
        )
        tabs.forEach { (tab, _) ->
            tab.setOnClickListener {
                selectAboutTab(tabs, tab)
                when {
                    tab === binding.aboutTabGift -> {
                        loadGiftWall(giftWallSide)
                        scrollAboutSectionIntoView()
                    }
                    tab === binding.aboutTabTrend -> {
                        loadMineTrends()
                        scrollAboutSectionIntoView()
                    }
                }
            }
        }
        selectAboutTab(tabs, binding.aboutTabMe)
        viewLifecycleOwner.lifecycleScope.launch {
            viewLifecycleOwner.repeatOnLifecycle(Lifecycle.State.STARTED) {
                viewModel.state.collect { render(it) }
            }
        }
        viewModel.load()
    }

    private var profilePhotoCount: Int = 0

    /**
     * 全站礼物飘条：多房送礼汇入同一队列，按时间逐条播；
     * 每条 recordNo 只播一次，过期事件直接丢弃，绝不循环重播历史。
     */
    private fun startMineGiftTicker() {
        giftTickerJob?.cancel()
        binding.mineGiftBanner.animate().cancel()
        binding.mineGiftBanner.visibility = View.GONE
        giftTickerJob = viewLifecycleOwner.lifecycleScope.launch {
            while (isActive) {
                val items = runCatchingCancellable {
                    NetworkModule.api.recentGifts(limit = 20).data.items
                }.getOrDefault(emptyList())
                ensureActive()
                val queue = GiftBannerFeed.playable(items)
                if (queue.isEmpty()) {
                    binding.mineGiftBanner.visibility = View.GONE
                    delay(12_000)
                    continue
                }
                for (item in queue) {
                    if (!isActive) return@launch
                    // 开播即标记，避免中途离页后同一条再次入队
                    if (!GiftBannerSeenStore.markSeen(item.recordNo)) continue
                    playGiftBannerOnce(item)
                    delay(700)
                }
                // 本批播完后空转轮询，只等新事件
                delay(8_000)
            }
        }
    }

    private suspend fun playGiftBannerOnce(item: RecentGiftItem) {
        val banner = binding.mineGiftBanner
        val text = listOf(
            item.senderNickname.takeIf { it.isNotBlank() },
            getString(R.string.home_gift_sent_to),
            buildString {
                append(item.giftName.ifBlank { "礼物" })
                append('x')
                append(item.giftCount.coerceAtLeast(1))
            },
        ).filterNotNull().joinToString(" ")
        if (text.isBlank()) return

        binding.mineGiftBannerText.text = text
        ge.mo.lin.common.ui.CircularAvatar.load(
            binding.mineGiftBannerAvatar,
            url = null,
            placeholder = R.drawable.bg_mine_avatar,
        )
        val openRoom = View.OnClickListener {
            if (item.roomId.isBlank()) return@OnClickListener
            startActivity(
                Intent(requireContext(), VoiceRoomSessionActivity::class.java)
                    .putExtra(VoiceRoomSessionActivity.EXTRA_ROOM_ID, item.roomId)
                    .putExtra(VoiceRoomSessionActivity.EXTRA_ROOM_TITLE, item.roomTitle),
            )
        }
        binding.mineGiftBannerWatch.setOnClickListener(openRoom)
        banner.setOnClickListener(openRoom)

        val travel = resources.displayMetrics.widthPixels.toFloat()
        banner.animate().cancel()
        // 浮层平移，不改布局高度，避免挤压下方资料
        banner.bringToFront()
        banner.visibility = View.VISIBLE
        banner.alpha = 1f
        banner.translationX = travel
        val durationMs = 4_200L
        banner.animate()
            .translationX(-travel)
            .setDuration(durationMs)
            .setInterpolator(android.view.animation.LinearInterpolator())
            .start()
        delay(durationMs)
        if (!currentCoroutineContext().isActive) return
        banner.visibility = View.GONE
        banner.translationX = 0f
    }

    private fun scrollAboutSectionIntoView() {
        binding.scrollView.post {
            var y = 0
            var v: View? = binding.aboutTabs
            val root = binding.scrollView.getChildAt(0)
            while (v != null && v !== root) {
                y += v.top
                v = v.parent as? View
            }
            binding.scrollView.smoothScrollTo(0, (y - dp(12)).coerceAtLeast(0))
        }
    }

    override fun onResume() {
        super.onResume()
        if (profileDirty) {
            profileDirty = false
            photoAlbumLoadedForUser = null
            boundBackgroundUrl = null
            viewModel.refresh()
        } else {
            viewModel.refreshOnResume()
        }
        startMineGiftTicker()
        if (binding.giftPage.visibility == View.VISIBLE) {
            loadGiftWall(giftWallSide)
        }
    }

    private fun selectGiftWallSide(side: String) {
        giftWallSide = if (side == "sent") "sent" else "received"
        val received = giftWallSide == "received"
        binding.giftSideReceived.setBackgroundResource(
            if (received) R.drawable.bg_friend_chip_selected else 0,
        )
        binding.giftSideSent.setBackgroundResource(
            if (received) 0 else R.drawable.bg_friend_chip_selected,
        )
        binding.giftSideReceived.setTextColor(
            if (received) 0xFFFFFFFF.toInt() else 0xFF8A4A6A.toInt(),
        )
        binding.giftSideSent.setTextColor(
            if (received) 0xFF8A4A6A.toInt() else 0xFFFFFFFF.toInt(),
        )
        binding.giftSideReceived.setTypeface(null, if (received) Typeface.BOLD else Typeface.NORMAL)
        binding.giftSideSent.setTypeface(null, if (received) Typeface.NORMAL else Typeface.BOLD)
        loadGiftWall(giftWallSide)
    }

    private fun loadGiftWall(side: String) {
        viewLifecycleOwner.lifecycleScope.launch {
            runCatching { api.mineGiftWall(side).data }
                .onSuccess { atlas ->
                    ensureActive()
                    giftWallAdapter.submit(atlas.items)
                    val totalCells = atlas.items.size
                    val lit = atlas.stats.uniqueGifts
                    binding.giftWallStats.text = if (atlas.side == "sent") {
                        getString(
                            R.string.mine_gift_stats_sent,
                            lit,
                            totalCells,
                            atlas.stats.totalCount,
                            atlas.stats.totalU,
                        )
                    } else {
                        getString(
                            R.string.mine_gift_stats_received,
                            lit,
                            totalCells,
                            atlas.stats.totalCount,
                            atlas.stats.totalU,
                        )
                    }
                    val empty = atlas.items.isEmpty()
                    binding.giftWallEmpty.visibility = if (empty) View.VISIBLE else View.GONE
                    binding.giftWallList.visibility = if (empty) View.GONE else View.VISIBLE
                }
                .onFailure {
                    ensureActive()
                    giftWallAdapter.submit(emptyList())
                    binding.giftWallEmpty.visibility = View.VISIBLE
                    binding.giftWallList.visibility = View.GONE
                    binding.giftWallStats.text = getString(R.string.mine_gift_catalog_empty)
                }
        }
    }

    override fun onDestroyView() {
        super.onDestroyView()
    }

    override fun onPause() {
        giftTickerJob?.cancel()
        giftTickerJob = null
        binding.mineGiftBanner.animate().cancel()
        binding.mineGiftBanner.visibility = View.GONE
        binding.mineGiftBanner.translationX = 0f
        super.onPause()
    }

    override fun scrollToTop() {
        binding.scrollView.smoothScrollTo(0, 0)
    }

    private fun go(target: Class<*>) {
        startActivity(android.content.Intent(requireContext(), target))
    }

    private fun goDirty(target: Class<*>) {
        profileDirty = true
        go(target)
    }

    /** 背景：720 预览 + 稳定尺寸键，冷启动走磁盘；同 URL 不重绑。 */
    private fun bindHeaderBackground(rawUrl: String?) {
        val remoteBg = MediaUrl.resolve(rawUrl)
        if (remoteBg.isNullOrBlank()) {
            if (boundBackgroundUrl != null || binding.headerBg.drawable == null) {
                boundBackgroundUrl = null
                binding.headerBg.setTag(R.id.ugb_coil_bound_url, null)
                binding.headerBg.setImageResource(R.drawable.bg_mine_top)
            }
            return
        }
        val requestUrl = ge.mo.lin.common.ui.ProgressiveFeedImages.sizedPreviewUrl(remoteBg, 720)
        if (boundBackgroundUrl == requestUrl && binding.headerBg.drawable != null) return
        val hadContent = boundBackgroundUrl != null && binding.headerBg.drawable != null
        boundBackgroundUrl = requestUrl
        binding.headerBg.setTag(R.id.ugb_coil_bound_url, requestUrl)
        val w = resources.displayMetrics.widthPixels.coerceAtLeast(720)
        val h = (280f * resources.displayMetrics.density).toInt().coerceAtLeast(320)
        binding.headerBg.load(requestUrl) {
            size(w, h)
            memoryCacheKey("mine-bg:$requestUrl")
            diskCacheKey("mine-bg:$requestUrl")
            placeholder(R.drawable.bg_mine_top)
            error(R.drawable.bg_mine_top)
            fallback(R.drawable.bg_mine_top)
            crossfade(!hadContent)
        }
        ge.mo.lin.common.media.ImageWarmup.rememberProfile(
            requireContext(),
            viewModel.state.value.avatarUrl,
            rawUrl,
        )
    }

    private fun selectAboutTab(
        tabs: Map<TextView, LinearLayout>,
        selected: TextView,
    ) {
        tabs.forEach { (tab, page) ->
            val active = tab === selected
            // aboutMePage 高度为 0，仅作切换锚点；资料卡片始终在下方展示于「关于我」态。
            if (page.id != R.id.aboutMePage) {
                page.visibility = if (active) View.VISIBLE else View.GONE
            }
            if (tab === binding.aboutTabMe) {
                val accent = ContextCompat.getColor(requireContext(), R.color.ugb_home_accent_pink)
                tab.setTextColor(if (active) accent else 0xFF999999.toInt())
                tab.textSize = if (active) 19f else 15f
                tab.setTypeface(tab.typeface, if (active) Typeface.BOLD else Typeface.NORMAL)
                binding.giftUnderline.visibility = if (active) View.VISIBLE else View.INVISIBLE
                binding.aboutTabMeHeart.visibility = if (active) View.VISIBLE else View.INVISIBLE
            } else {
                tab.setTypeface(tab.typeface, if (active) Typeface.BOLD else Typeface.NORMAL)
                tab.setTextColor(if (active) 0xFF181818.toInt() else 0xFF999999.toInt())
                tab.textSize = 15f
            }
        }
        val showAboutBlocks = selected === binding.aboutTabMe
        binding.photoAlbumBlock.visibility =
            if (showAboutBlocks && photoAlbumAdapter.itemCount > 0) View.VISIBLE else View.GONE
        binding.profileCardBlock.visibility = if (showAboutBlocks) View.VISIBLE else View.GONE
    }

    private fun loadMineTrends() {
        viewLifecycleOwner.lifecycleScope.launch {
            val meId = NetworkModule.sessions.userId
            val rows = runCatching {
                if (meId.isBlank()) emptyList()
                else api.trends(limit = 50, userId = meId).data.items
            }.getOrDefault(emptyList())
            mineTrendAdapter.submitList(rows)
            binding.mineTrendEmpty.visibility = if (rows.isEmpty()) View.VISIBLE else View.GONE
            binding.mineTrendList.visibility = if (rows.isEmpty()) View.GONE else View.VISIBLE
        }
    }

    private fun confirmDeleteMineTrend(item: ge.mo.lin.common.network.TrendItem) {
        if (item.id.isBlank() || item.id in deletingTrendIds || !isAdded) return
        ge.mo.lin.ui.common.UgbDialog.Builder(requireContext())
            .setTitle(getString(R.string.trend_delete_confirm_title))
            .setMessage(getString(R.string.trend_delete_confirm_message))
            .setPositiveButtonStyle(R.drawable.bg_trend_send)
            .setNegativeButtonStyle(
                R.drawable.bg_trend_comment_cancel,
                ContextCompat.getColor(requireContext(), R.color.trend_comment_blue),
            )
            .setNegativeButton(getString(R.string.common_cancel))
            .setPositiveButton(getString(R.string.trend_delete)) {
                if (!deletingTrendIds.add(item.id)) return@setPositiveButton
                viewLifecycleOwner.lifecycleScope.launch {
                    runCatching { api.deleteTrend(item.id) }
                        .onSuccess {
                            if (!isAdded) return@onSuccess
                            UgbTip.success(requireContext(), getString(R.string.trend_delete_done))
                            val next = mineTrendAdapter.currentList.filterNot { it.id == item.id }
                            mineTrendAdapter.submitList(next)
                            binding.mineTrendEmpty.visibility = if (next.isEmpty()) View.VISIBLE else View.GONE
                            binding.mineTrendList.visibility = if (next.isEmpty()) View.GONE else View.VISIBLE
                            loadMineTrends()
                        }
                        .onFailure {
                            if (isAdded) UgbTip.show(binding.root, ApiErrorMapper.message(it))
                        }
                    deletingTrendIds.remove(item.id)
                }
            }
            .show()
    }

    private fun dp(value: Int): Int = (value * resources.displayMetrics.density + 0.5f).toInt()

    private fun bindMineBadge(badge: TextView, count: Int) {
        if (count <= 0) {
            badge.visibility = View.GONE
            badge.text = ""
            return
        }
        badge.visibility = View.VISIBLE
        badge.text = if (count > 99) "99+" else count.toString()
    }

    private fun bindVisitorBadge(badge: TextView, unread: Int) {
        if (unread <= 0) {
            badge.visibility = View.GONE
            badge.text = ""
            return
        }
        badge.visibility = View.VISIBLE
        val label = if (unread > 99) "99+" else unread.toString()
        badge.text = label
        badge.setBackgroundResource(R.drawable.bg_msg_unread_badge)
        badge.textSize = 9f
        badge.includeFontPadding = false
        badge.gravity = android.view.Gravity.CENTER
        badge.textAlignment = View.TEXT_ALIGNMENT_CENTER
        // 正圆固定边长 + 零 padding，数字落在几何中心
        val side = dp(16)
        val lp = badge.layoutParams
        if (label.length <= 1) {
            lp.width = side
            lp.height = side
            badge.setPadding(0, 0, 0, 0)
        } else {
            lp.width = ViewGroup.LayoutParams.WRAP_CONTENT
            lp.height = side
            badge.minWidth = side
            val padH = dp(4)
            badge.setPadding(padH, 0, padH, 0)
        }
        badge.layoutParams = lp
    }

    private fun renderProfileCompleteness(state: MineUiState) {
        var score = 0
        if (!state.avatarUrl.isNullOrBlank()) score += 25
        if (state.nickname.isNotBlank()) score += 25
        if (!state.bio.isNullOrBlank()) score += 25
        if (profilePhotoCount > 0) score += 25
        binding.profileCompletenessBar.progress = score
        binding.profileCompletenessPercent.text =
            getString(R.string.mine_profile_completeness_percent_fmt, score)
        binding.profileCompletenessCard.visibility =
            if (score >= 100) View.GONE else View.VISIBLE
    }

        /** 对齐 CUCU 默认签名；修正历史脏数据缺字。 */
    private fun normalizeMineBio(raw: String?): String {
        val t = raw?.trim().orEmpty()
        if (t.isEmpty()) return "愿遇到有趣合拍的你"
        if (t.contains("有合拍") && !t.contains("有趣")) return "愿遇到有趣合拍的你"
        return t
    }

    private fun render(state: MineUiState) = with(binding) {
        profileError.visibility = if (state.error == null) View.GONE else View.VISIBLE
        profileError.text = state.error?.let { getString(R.string.mine_profile_retry, it) }.orEmpty()
        nickname.text = state.nickname.ifBlank { getString(R.string.mine_tab_title) }
        val idText = when {
            !state.publicId.isNullOrBlank() -> state.publicId
            state.userId.isNotBlank() -> state.userId
            else -> null
        }
        uidTv.text = idText?.let { getString(R.string.mine_id_fmt, it) }
            ?: getString(R.string.mine_user_id_loading)
        val ip = state.ipLabel
        ipTv.visibility = if (ip.isNullOrBlank()) View.GONE else View.VISIBLE
        ipTv.text = ip?.let { getString(R.string.mine_ip_fmt, it) }.orEmpty()
        // IP 隐藏时 UID 徽章紧贴，留白与 CUCU 同排版胶囊样式。
        (uidTv.layoutParams as? android.widget.LinearLayout.LayoutParams)?.marginStart =
            dp(MineIdSpacing.marginStartDp(!ip.isNullOrBlank()))
        val age = state.ageLabel
        genderPill.visibility = if (age == null) View.GONE else View.VISIBLE
        if (age != null) {
            genderAgeTv.text = age.toString()
            genderIcon.setImageResource(
                if (state.gender == "FEMALE") R.drawable.ic_gender_girl_red else R.drawable.ic_gender_boy_blue,
            )
        }
        badgeNew.visibility = if (state.isNewbie) View.VISIBLE else View.GONE
        ge.mo.lin.common.ui.VipBadge.bind(vipBadge, state.vipActive, state.vipTier)
        countFollow.text = state.followingCount.toString()
        countFans.text = state.followersCount.toString()
        countVisitor.text = state.visitorCount.toString()
        // 红角标 = 未读新增；进入对应列表后清零。
        bindMineBadge(followBadge, state.newFans)
        bindVisitorBadge(visitorBadge, state.newVisitors)
        renderProfileCompleteness(state)
        lvVipDesc.text = state.vipDesc.ifBlank { getString(R.string.mine_lv_vip_desc) }
        diamondBalance.text = getString(R.string.mine_diamond_balance, state.balanceDiamond.toString())
        val bioText = normalizeMineBio(state.bio)
        signature.text = bioText
        signature.visibility = View.VISIBLE
        binding.signatureQuote.visibility = View.VISIBLE
        val zodiacText = state.zodiacLabel
        if (zodiacText.isNullOrBlank()) {
            zodiacBirthday.visibility = View.GONE
        } else {
            zodiacBirthday.visibility = View.VISIBLE
            zodiacBirthday.text = zodiacText
        }
        renderInterestTags(state.interests)
        // 真实头像：与聊天列表同源；同 URL 不重绑（CircularAvatar 内去重）。
        ge.mo.lin.common.ui.CircularAvatar.load(avatar, state.avatarUrl)
        // 主页大背景：独立 backgroundUrl；未上传用默认图，绝不回落头像。
        bindHeaderBackground(state.backgroundUrl)
        if (photoAlbumLoadedForUser != state.userId) {
            photoAlbumLoadedForUser = state.userId
            loadPhotoAlbum()
        }
        nickname.setTextColor(0xFFFFFFFF.toInt())
        uidTv.setTextColor(0xB3FFFFFF.toInt())
        ipTv.setTextColor(0xB3FFFFFF.toInt())
        copyUid.setColorFilter(0x99FFFFFF.toInt())
        countFollow.setTextColor(0xFFFFFFFF.toInt())
        countFans.setTextColor(0xFFFFFFFF.toInt())
        countVisitor.setTextColor(0xFFFFFFFF.toInt())
        labelFollow.setTextColor(0xB3FFFFFF.toInt())
        labelFans.setTextColor(0xB3FFFFFF.toInt())
        labelVisitor.setTextColor(0xB3FFFFFF.toInt())
        // IP 属地：没有服务端数据时不伪造「江苏」，直接隐藏这一行。
        if (ip.isNullOrBlank()) {
            ipTv.visibility = View.GONE
            (uidTv.layoutParams as? android.widget.LinearLayout.LayoutParams)?.marginStart = 0
        }
    }

    private fun loadPhotoAlbum() {
        viewLifecycleOwner.lifecycleScope.launch {
            runCatching { api.myPhotos() }
                .onSuccess { result ->
                    ensureActive()
                    photoAlbumAdapter.submit(result.items)
                    profilePhotoCount = result.items.size
                    // 形象照灌磁盘，重进「我的」秒开
                    ge.mo.lin.common.media.ImageWarmup.prefetch(
                        requireContext(),
                        *result.items.map { it.url }.toTypedArray(),
                    )
                    renderProfileCompleteness(viewModel.state.value)
                    val accent = ContextCompat.getColor(requireContext(), R.color.ugb_home_accent_pink)
                    val onAbout = binding.aboutTabMe.currentTextColor == accent ||
                        binding.profileCardBlock.visibility == View.VISIBLE
                    binding.photoAlbumBlock.visibility =
                        if (onAbout && result.items.isNotEmpty()) View.VISIBLE else View.GONE
                }
                .onFailure {
                    ensureActive()
                    photoAlbumAdapter.submit(emptyList())
                    binding.photoAlbumBlock.visibility = View.GONE
                }
        }
    }

    private fun uploadBackground(uri: Uri) {
        viewLifecycleOwner.lifecycleScope.launch {
            runCatching {
                UgbTip.show(requireContext(), "背景审核中…")
                val mediaId = MediaAuditWait.uploadAndAwait(
                    contentResolver = requireContext().contentResolver,
                    cacheDir = requireContext().cacheDir,
                    api = api,
                    uri = uri,
                    kind = "background",
                    filePrefix = "mine_bg",
                    unreadableMessage = getString(R.string.edit_avatar_unreadable),
                )
                api.updateMe(EditProfileRequest(backgroundMediaId = mediaId))
            }.onSuccess {
                ensureActive()
                UgbTip.show(binding.root, getString(R.string.edit_background_saved))
                boundBackgroundUrl = null
                viewModel.refresh()
            }.onFailure {
                ensureActive()
                MediaAuditWait.tipFailure(requireContext(), it)
                viewModel.refresh()
            }
        }
    }

    /** 兴趣标签。 */
    private fun renderInterestTags(tags: List<String>) = with(binding) {
        interestTags.removeAllViews()
        interestTags.visibility = if (tags.isEmpty()) View.GONE else View.VISIBLE
        val density = resources.displayMetrics.density
        tags.take(4).forEach { tag ->
            val pill = TextView(requireContext()).apply {
                text = tag
                textSize = 12f
                setTextColor(0xBF181818.toInt())
                includeFontPadding = false
                background = ContextCompat.getDrawable(requireContext(), R.drawable.bg_mine_tag_pill)
                setPadding((8 * density).toInt(), (4 * density).toInt(), (8 * density).toInt(), (4 * density).toInt())
                layoutParams = LinearLayout.LayoutParams(
                    ViewGroup.LayoutParams.WRAP_CONTENT,
                    ViewGroup.LayoutParams.WRAP_CONTENT,
                ).apply { marginEnd = (6 * density).toInt() }
            }
            interestTags.addView(pill)
        }
    }
}

private class MinePhotoAlbumAdapter : RecyclerView.Adapter<MinePhotoAlbumAdapter.Holder>() {
    private var items: List<UserPhotoItem> = emptyList()

    fun submit(list: List<UserPhotoItem>) {
        items = list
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
    }

    class Holder(view: View) : RecyclerView.ViewHolder(view) {
        val photo: ImageView = view.findViewById(R.id.photo)
    }
}

private class MineGiftWallAdapter : RecyclerView.Adapter<MineGiftWallAdapter.Holder>() {
    private var items: List<GiftWallAtlasItem> = emptyList()
    private val grayFilter = ColorMatrixColorFilter(ColorMatrix().apply { setSaturation(0f) })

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
        holder.name.text = item.name.ifBlank { "礼物" }
        if (item.lit && item.count > 0) {
            holder.icon.colorFilter = null
            holder.icon.alpha = 1f
            holder.name.alpha = 1f
            holder.badge.visibility = View.VISIBLE
            holder.badge.text = if (item.count > 99) "99+" else item.count.toString()
        } else {
            holder.icon.colorFilter = grayFilter
            holder.icon.alpha = 0.45f
            holder.name.alpha = 0.55f
            holder.badge.visibility = View.GONE
        }
    }

    class Holder(view: View) : RecyclerView.ViewHolder(view) {
        val icon: ImageView = view.findViewById(R.id.giftWallIcon)
        val name: TextView = view.findViewById(R.id.giftWallName)
        val badge: TextView = view.findViewById(R.id.giftWallBadge)
    }
}
