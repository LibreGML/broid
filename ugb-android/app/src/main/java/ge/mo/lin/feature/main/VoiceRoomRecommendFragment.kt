package ge.mo.lin.feature.main

import android.content.Intent
import android.graphics.Color
import android.graphics.Typeface
import android.os.Bundle
import android.util.TypedValue
import android.view.Gravity
import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import android.widget.FrameLayout
import android.widget.ImageView
import androidx.appcompat.widget.AppCompatTextView
import androidx.core.content.ContextCompat
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.ViewModelProvider
import androidx.lifecycle.lifecycleScope
import androidx.lifecycle.repeatOnLifecycle
import androidx.recyclerview.widget.GridLayoutManager
import coil.load
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseFragment
import ge.mo.lin.common.network.PartyRoom
import ge.mo.lin.databinding.FragmentVoiceRoomRecommendBinding
import ge.mo.lin.feature.voiceroom.PartyRoomCategories
import ge.mo.lin.feature.voiceroom.VoiceRoomSessionActivity
import ge.mo.lin.common.auth.NameVerifyGate
import kotlinx.coroutines.launch
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.ensureActive

class VoiceRoomRecommendFragment : BaseFragment<FragmentVoiceRoomRecommendBinding>(), ScrollToTop {
    val startupContentReady: Boolean
        get() = view != null && !viewModel.state.value.loading &&
            (viewModel.state.value.initialized || viewModel.state.value.error != null)
    private val viewModel: VoiceRoomRecommendViewModel by lazy {
        ViewModelProvider(this)[VoiceRoomRecommendViewModel::class.java]
    }
    private val roomAdapter = PartyRoomAdapter(::openRoom)
    private var contentReveal: ge.mo.lin.common.ui.FeedLoadingController? = null
    private var pullBeforeIds: Set<String>? = null
    private var pullCategory: String? = null
    private var renderedCategoryKey = ""
    private var lastRoomPromptShown = false

    private fun lastRoomPromptPrefs() =
        requireContext().getSharedPreferences("ugb_voice_prompt", android.content.Context.MODE_PRIVATE)

    private fun markLastRoomPromptShown() {
        lastRoomPromptShown = true
        lastRoomPromptPrefs().edit().putBoolean("last_room_dialog_shown", true).apply()
    }

    override fun inflateBinding(inflater: LayoutInflater, container: ViewGroup?): FragmentVoiceRoomRecommendBinding =
        FragmentVoiceRoomRecommendBinding.inflate(inflater, container, false)

    override fun onViewCreated(view: View, savedInstanceState: Bundle?) {
        super.onViewCreated(view, savedInstanceState)
        val baseSearchTopMargin = dp(7)
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { _, insets ->
            val topInset = insets.getInsets(WindowInsetsCompat.Type.statusBars()).top
            val params = binding.searchRow.layoutParams as ViewGroup.MarginLayoutParams
            val targetMargin = baseSearchTopMargin + topInset
            if (params.topMargin != targetMargin) {
                params.topMargin = targetMargin
                binding.searchRow.layoutParams = params
            }
            ge.mo.lin.common.ui.MainTabChrome.applyBottomOverlayPadding(binding.contentScroll, insets)
            insets
        }
        ViewCompat.requestApplyInsets(binding.root)
        // 列表延伸到吸顶栏下方：半透粉色玻璃能隐约看见滚动内容；不裁剪上沿。
        binding.refreshLayout.clipChildren = false
        binding.contentScroll.clipChildren = false
        binding.contentScroll.clipToPadding = false
        binding.stickyHeaderBg.bringToFront()
        binding.searchRow.bringToFront()
        binding.categoryScroll.bringToFront()
        // 叠层用 translationZ，outline=none 避免底边投影破坏无缝过渡
        binding.stickyHeaderBg.outlineProvider = null
        binding.searchRow.outlineProvider = null
        binding.categoryScroll.outlineProvider = null
        // 透明度由 bg_home_sticky_header 渐变 alpha 控制（顶≈0.85 → 底全透明），勿再设 View.alpha
        binding.stickyHeaderBg.alpha = 1f
        binding.stickyHeaderBg.translationZ = 10f
        binding.searchRow.translationZ = 11f
        binding.categoryScroll.translationZ = 11f

        // 内容顶垫 = 吸顶实高 − 底部淡出延伸，避免运营卡被顶出一大截空白
        val stickyFadeExtra = dp(32)
        fun syncContentTopPad() {
            val pad = (binding.stickyHeaderBg.height - stickyFadeExtra).coerceAtLeast(0)
            binding.refreshLayout.indicatorInsetTopPx = pad
            if (pad > 0 && binding.contentScroll.paddingTop != pad) {
                binding.contentScroll.setPadding(
                    binding.contentScroll.paddingLeft,
                    pad,
                    binding.contentScroll.paddingRight,
                    binding.contentScroll.paddingBottom, // 保留亚克力底栏 inset
                )
            }
        }
        binding.stickyHeaderBg.addOnLayoutChangeListener { _, _, _, _, _, _, _, _, _ ->
            syncContentTopPad()
        }
        binding.stickyHeaderBg.post { syncContentTopPad() }
        binding.roomList.clipChildren = false
        binding.roomList.clipToPadding = false
        binding.roomList.apply {
            layoutManager = GridLayoutManager(requireContext(), 2)
            adapter = roomAdapter
            isNestedScrollingEnabled = false
        }
        binding.roomList.itemAnimator = null
        contentReveal = ge.mo.lin.common.ui.FeedLoadingController(binding.roomList, R.layout.item_party_room, showSkeleton = false)
        binding.roomSubTabs.subTabGoddess.setOnClickListener {
            viewModel.selectCategory(PartyRoomCategories.GODDESS)
        }
        binding.roomSubTabs.subTabGod.setOnClickListener {
            viewModel.selectCategory(PartyRoomCategories.GOD)
        }
        binding.roomSubTabs.subTabRecent.setOnClickListener {
            viewModel.selectCategory(PartyRoomCategories.RECENT)
        }
        // 创建房间仅保留上方运营卡片入口，副栏胶囊隐藏。
        binding.roomSubTabs.subTabCreateRoom.visibility = View.GONE
        binding.roomSubTabs.subTabCreateRoom.setOnClickListener(null)
        val wavePink = ContextCompat.getColor(requireContext(), R.color.ugb_home_accent_pink)
        binding.roomSubTabs.subTabGoddessUnderline.setColorFilter(wavePink)
        binding.roomSubTabs.subTabGodUnderline.setColorFilter(wavePink)
        binding.roomSubTabs.subTabRecentUnderline.setColorFilter(wavePink)
        binding.contentScroll.setOnScrollChangeListener { _, _, scrollY, _, oldScrollY ->
            if (scrollY <= oldScrollY) return@setOnScrollChangeListener
            val remaining = binding.contentScroll.getChildAt(0).height - binding.contentScroll.height - scrollY
            if (remaining <= dp(240)) viewModel.loadMore()
        }
        binding.refreshLayout.setColorSchemeResources(R.color.ugb_tab_selected)
        binding.refreshLayout.setOnRefreshListener {
            pullBeforeIds = viewModel.state.value.rooms.map { it.id }.toSet()
            pullCategory = viewModel.state.value.selectedCategory
            viewModel.refresh()
        }
        binding.createRoomButton.visibility = View.VISIBLE
        binding.createRoomButton.setOnClickListener {
            NameVerifyGate.openCreateRoom(this)
        }
        binding.searchButton.setOnClickListener {
            startActivity(Intent(requireContext(), ge.mo.lin.feature.voiceroom.RoomSearchActivity::class.java))
        }
        binding.matchFab.visibility = View.GONE
        binding.gameTabHeader.root.visibility = View.GONE
        // 精选运营三卡：对齐交友 Tab 已有能力，避免空点。
        fun clipHotButton(view: android.view.View, radiusDp: Float = 12f) {
            val r = radiusDp * resources.displayMetrics.density
            view.outlineProvider = object : android.view.ViewOutlineProvider() {
                override fun getOutline(v: android.view.View, outline: android.graphics.Outline) {
                    outline.setRoundRect(0, 0, v.width, v.height, r)
                }
            }
            view.clipToOutline = true
        }
        listOf(binding.hotFeatureImage, binding.hotMatchImage, binding.hotSongImage).forEach { iv ->
            iv.addOnLayoutChangeListener { v, _, _, _, _, _, _, _, _ -> clipHotButton(v) }
            clipHotButton(iv)
        }
        binding.hotFeatureImage.setOnClickListener {
            ge.mo.lin.feature.mall.MallHubActivity.start(requireContext())
        }
        binding.hotMatchImage.setOnClickListener {
            ge.mo.lin.feature.message.FateMatchActivity.start(requireContext())
        }
        binding.hotSongImage.setOnClickListener {
            NameVerifyGate.openCreateRoom(this)
        }
        binding.stateMessage.setOnClickListener { viewModel.retry() }
        viewLifecycleOwner.lifecycleScope.launch {
            viewLifecycleOwner.repeatOnLifecycle(Lifecycle.State.STARTED) {
                viewModel.state.collect(::render)
            }
        }
        viewModel.load()
        loadLastRoomBar()
    }

    override fun onResume() {
        super.onResume()
        if (viewModel.state.value.recentMode) {
            viewModel.refresh()
        }
    }

    override fun scrollToTop() {
        binding.contentScroll.smoothScrollTo(0, 0)
    }

    private fun render(state: VoiceRoomRecommendUiState) {
        if ((state.loading || state.refreshing) && state.rooms.isEmpty()) contentReveal?.setLoading(true)
        binding.loading.visibility = if (state.loading && state.rooms.isEmpty()) View.VISIBLE else View.GONE
        val message = when {
            state.error != null && state.rooms.isEmpty() -> getString(R.string.voice_room_retry, state.error)
            state.favoriteMode && state.rooms.isEmpty() -> getString(R.string.voice_favorite_empty)
            state.recentMode && state.rooms.isEmpty() && state.initialized -> getString(R.string.home_recent_empty)
            state.initialized && state.rooms.isEmpty() -> getString(R.string.voice_room_empty)
            state.loadingMore -> getString(R.string.voice_room_loading_more)
            else -> null
        }
        binding.stateMessage.text = message.orEmpty()
        binding.stateMessage.isClickable = state.error != null
        val showEmptyArt = state.rooms.isEmpty() && state.error == null && state.initialized && !state.loading && !state.refreshing
        val showMessage = message != null
        binding.stateEmptyBox.visibility = if (showEmptyArt || showMessage) View.VISIBLE else View.GONE
        binding.stateEmptyImage.visibility = if (showEmptyArt) View.VISIBLE else View.GONE
        binding.stateMessage.visibility = if (showMessage) View.VISIBLE else View.GONE
        if (showEmptyArt) {
            binding.stateEmptyImage.setImageResource(
                if (state.favoriteMode) R.drawable.img_empty_favorite else R.drawable.home_empty_rooms,
            )
        }
        renderCategories(state.selectedCategory, state.favoriteMode)
        renderSubTabs(state.selectedCategory)
        applyCategoryMode(state)
    }

    /**
     * 顶栏收藏会切整页；精选页内女神/男神/最近只换下方宫格。
     * 运营三卡 / 礼物条在非收藏时始终保留。
     */
    private fun applyCategoryMode(state: VoiceRoomRecommendUiState) {
        binding.gameTabHeader.root.visibility = View.GONE
        binding.footerBanner.visibility = View.GONE
        binding.matchFab.visibility = View.GONE
        if (state.favoriteMode) {
            binding.hotConfigLayout.visibility = View.GONE
            binding.giftBanner.visibility = View.GONE
            binding.roomSubTabs.root.visibility = View.GONE
            roomAdapter.setCategories(state.categories)
            roomAdapter.submitList(state.rooms) { onRoomsCommitted(state) }
            return
        }
        renderHotConfig(state.hotBanners)
        renderGiftBanner(state.recentGifts)
        binding.roomSubTabs.root.visibility = View.VISIBLE
        // 副栏始终按当前选中刷新一次，避免首帧漏画波浪
        renderSubTabs(state.selectedCategory)
        roomAdapter.setCategories(state.categories)
        roomAdapter.submitList(state.rooms) { onRoomsCommitted(state) }
    }

    private fun onRoomsCommitted(state: VoiceRoomRecommendUiState) {
        if (state.loading || state.refreshing || viewModel.state.value.loading || viewModel.state.value.refreshing) {
            return
        }
        contentReveal?.ready(state.rooms.map { it.id })
        // 宫格封面 + 预览头像灌磁盘，重进首页秒开
        val coverUrls = state.rooms.mapNotNull { it.coverUrl }
        val avatarUrls = state.rooms.flatMap { room ->
            room.previewMembers.mapNotNull { it.avatarUrl } + listOfNotNull(room.owner.avatarUrl)
        }
        ge.mo.lin.common.media.ImageWarmup.prefetch(requireContext(), *coverUrls.toTypedArray())
        ge.mo.lin.common.media.ImageWarmup.prefetchAvatars(requireContext(), avatarUrls)
        val before = pullBeforeIds
        val sameCategory = state.selectedCategory == pullCategory
        val updated = before != null && sameCategory && state.rooms.firstOrNull()?.id?.let { it !in before } == true
        if (before != null && state.auxLoading == 0) {
            binding.refreshLayout.finishRefresh(state.error == null && !state.auxFailed, updated)
            pullBeforeIds = null
        }
    }

    private fun renderSubTabs(selectedId: String?) {
        val recentSelected = PartyRoomCategories.isRecentTab(selectedId)
        val godSelected = !recentSelected && selectedId.equals(PartyRoomCategories.GOD, ignoreCase = true)
        val goddessSelected = !recentSelected && !godSelected
        styleSubTab(
            text = binding.roomSubTabs.subTabGoddessText,
            underline = binding.roomSubTabs.subTabGoddessUnderline,
            selected = goddessSelected,
        )
        styleSubTab(
            text = binding.roomSubTabs.subTabGodText,
            underline = binding.roomSubTabs.subTabGodUnderline,
            selected = godSelected,
        )
        styleSubTab(
            text = binding.roomSubTabs.subTabRecentText,
            underline = binding.roomSubTabs.subTabRecentUnderline,
            selected = recentSelected,
        )
    }

    private fun styleSubTab(text: android.widget.TextView, underline: View, selected: Boolean) {
        text.setTextSize(TypedValue.COMPLEX_UNIT_DIP, if (selected) 17f else 16f)
        text.setTextColor(
            if (selected) Color.rgb(24, 24, 24)
            else ContextCompat.getColor(requireContext(), R.color.ugb_home_tab_normal)
        )
        text.setTypeface(Typeface.DEFAULT, if (selected) Typeface.BOLD else Typeface.NORMAL)
        if (underline is ImageView) {
            underline.setColorFilter(
                ContextCompat.getColor(requireContext(), R.color.ugb_home_accent_pink),
            )
        }
        underline.alpha = 1f
        underline.visibility = if (selected) View.VISIBLE else View.GONE
    }

    private fun renderHotConfig(banners: List<ge.mo.lin.common.network.HomeBannerItem>) {
        val feature = banners.firstOrNull { it.imageKey == "home_hot_feature" }
        val match = banners.firstOrNull { it.imageKey == "home_hot_match" }
        val song = banners.firstOrNull { it.imageKey == "home_hot_song" }
        binding.hotConfigLayout.visibility =
            if (feature == null && match == null && song == null) View.GONE else View.VISIBLE
    }

    private fun renderGiftBanner(records: List<ge.mo.lin.common.network.RecentGiftItem>) {
        // 始终保留条带占位；只展示 2h 内新鲜送礼，过期回落文明提示，避免几天前事件一直挂着。
        binding.giftBanner.visibility = View.VISIBLE
        val latest = ge.mo.lin.feature.gift.GiftBannerFeed.latestFresh(records)
        if (latest == null) {
            binding.giftBannerText.text = getString(R.string.home_gift_banner_placeholder)
            binding.giftBannerWatch.visibility = View.GONE
            binding.giftBannerWatch.setOnClickListener(null)
            binding.giftBanner.setOnClickListener(null)
            binding.giftBanner.isClickable = false
            return
        }
        binding.giftBannerWatch.visibility = View.VISIBLE
        binding.giftBannerText.text = listOf(
            latest.senderNickname,
            getString(R.string.home_gift_sent_to),
            latest.giftName + "x" + latest.giftCount,
            getString(R.string.home_watch_party),
        ).filter(String::isNotBlank).joinToString(" ")
        val openRoom = View.OnClickListener {
            startActivity(
                Intent(requireContext(), VoiceRoomSessionActivity::class.java)
                    .putExtra(VoiceRoomSessionActivity.EXTRA_ROOM_ID, latest.roomId)
                    .putExtra(VoiceRoomSessionActivity.EXTRA_ROOM_TITLE, latest.roomTitle),
            )
        }
        binding.giftBannerWatch.setOnClickListener(openRoom)
        binding.giftBanner.setOnClickListener(openRoom)
        binding.giftBanner.isClickable = true
    }

    private fun renderCategories(selectedId: String?, favoriteMode: Boolean) {
        val key = "fav|featured|$selectedId|$favoriteMode"
        if (renderedCategoryKey == key) return
        renderedCategoryKey = key
        binding.categoryContainer.removeAllViews()
        addCategory(
            label = getString(R.string.voice_category_favorite),
            visual = "",
            id = VoiceRoomRecommendViewModel.FAVORITE_CATEGORY_ID,
            selected = favoriteMode,
        )
        // 女神/男神只筛宫格：顶栏仍保持「精选」选中
        addCategory(
            label = getString(R.string.voice_category_featured),
            visual = "",
            id = null,
            selected = !favoriteMode,
        )
    }

    private fun addCategory(label: String, visual: String, id: String?, selected: Boolean) {
        val frame = FrameLayout(requireContext()).apply {
            clipChildren = false
            setPaddingRelative(dpF(10.5f), 0, dpF(if (selected) 17.5f else 10.5f), 0)
        }
        val text = AppCompatTextView(requireContext()).apply {
            this.text = label
            gravity = Gravity.CENTER
            includeFontPadding = true
            setTextSize(TypedValue.COMPLEX_UNIT_DIP, if (selected) 19f else 16f)
            setTextColor(
                if (selected) Color.rgb(24, 24, 24)
                else ContextCompat.getColor(requireContext(), R.color.ugb_home_tab_normal)
            )
            setTypeface(typeface, if (selected) Typeface.BOLD else Typeface.NORMAL)
        }
        frame.addView(
            text,
            FrameLayout.LayoutParams(
                ViewGroup.LayoutParams.WRAP_CONTENT,
                ViewGroup.LayoutParams.WRAP_CONTENT,
                Gravity.CENTER,
            ).apply {
                if (selected) bottomMargin = dpF(2.6f)
            },
        )
        if (selected) {
            val pink = ContextCompat.getColor(requireContext(), R.color.ugb_home_accent_pink)
            val underline = ImageView(requireContext()).apply {
                setImageResource(R.drawable.icon_indicator_bottom_line)
                setColorFilter(pink)
            }
            frame.addView(
                underline,
                FrameLayout.LayoutParams(dp(38), dp(13), Gravity.CENTER_HORIZONTAL or Gravity.BOTTOM).apply {
                    bottomMargin = dpF(6.6f)
                },
            )
            val heart = ImageView(requireContext()).apply {
                setImageResource(R.drawable.icon_indicator_heart)
                setColorFilter(pink)
            }
            frame.addView(
                heart,
                FrameLayout.LayoutParams(dp(8), dp(9), Gravity.END or Gravity.TOP).apply {
                    marginEnd = dpF(10.7f)
                    topMargin = dpF(6.6f)
                },
            )
        }
        frame.setOnClickListener { viewModel.selectCategory(id) }
        binding.categoryContainer.addView(
            frame,
            ViewGroup.LayoutParams(ViewGroup.LayoutParams.WRAP_CONTENT, ViewGroup.LayoutParams.MATCH_PARENT),
        )
    }

    private fun openRoom(room: PartyRoom) {
        recordVisit(room.id)
        startActivity(roomIntent(room.id, room.title, room.coverUrl, room.category))
    }

    private fun roomIntent(roomId: String, title: String, coverUrl: String?, category: String) =
        Intent(requireContext(), VoiceRoomSessionActivity::class.java)
            .putExtra(VoiceRoomSessionActivity.EXTRA_ROOM_ID, roomId)
            .putExtra(VoiceRoomSessionActivity.EXTRA_ROOM_TITLE, title)
            .putExtra(VoiceRoomSessionActivity.EXTRA_ROOM_COVER, coverUrl)
            .putExtra(VoiceRoomSessionActivity.EXTRA_ROOM_CATEGORY, category)

    private fun recordVisit(roomId: String) {
        if (roomId.isBlank()) return
        viewLifecycleOwner.lifecycleScope.launch {
            runCatching {
                ge.mo.lin.common.network.NetworkModule.api.recordRoomVisit(
                    ge.mo.lin.common.network.RoomVisitRequest(roomId),
                )
            }
        }
    }

    private fun loadLastRoomBar() {
        binding.matchFab.visibility = View.GONE
        viewLifecycleOwner.lifecycleScope.launch {
            try {
                val result = ge.mo.lin.common.network.NetworkModule.api.lastRoomVisit()
                ensureActive()
                if (!isAdded) return@launch
                val room = result.data.room
                if (room == null) binding.lastRoomBar.root.visibility = View.GONE
                else bindMiniEntry(room.roomId, room.title, room.coverUrl)
                markLastRoomPromptShown()
            } catch (cancelled: CancellationException) {
                throw cancelled
            } catch (_: Exception) {
                ensureActive()
                if (!isAdded) return@launch
                binding.lastRoomBar.root.visibility = View.GONE
                markLastRoomPromptShown()
            }
        }
    }

    @Suppress("UNUSED_PARAMETER")
    private fun bindMiniEntry(roomId: String, title: String, coverUrl: String?) {
        binding.lastRoomBar.root.visibility = View.GONE
    }

    override fun onDestroyView() {
        contentReveal?.dispose(); contentReveal = null
        pullBeforeIds = null
        super.onDestroyView()
    }

    private fun dp(value: Int) = (value * resources.displayMetrics.density + 0.5f).toInt()

    private fun dpF(value: Float) = (value * resources.displayMetrics.density + 0.5f).toInt()
}
