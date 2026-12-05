package ge.mo.lin.feature.trend

import android.content.Intent
import android.os.Bundle
import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import android.widget.EditText
import android.widget.ImageView
import android.widget.LinearLayout
import android.widget.TextView
import androidx.core.content.ContextCompat
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.lifecycle.lifecycleScope
import androidx.recyclerview.widget.DiffUtil
import androidx.recyclerview.widget.LinearLayoutManager
import androidx.recyclerview.widget.ListAdapter
import androidx.recyclerview.widget.RecyclerView
import coil.load
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseFragment
import ge.mo.lin.common.location.CityCatalogLocal
import ge.mo.lin.common.location.LocationHelper
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.CityCatalog
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.network.TrendItem
import ge.mo.lin.feature.friend.CityPickerSheet
import ge.mo.lin.databinding.FragmentTrendTabBinding
import ge.mo.lin.feature.main.ScrollToTop
import kotlinx.coroutines.launch
import ge.mo.lin.common.util.runCatchingCancellable
import kotlinx.coroutines.ensureActive
import kotlinx.coroutines.Job
import kotlinx.serialization.json.Json
import ge.mo.lin.common.ui.UgbTip

/** 广场 tab：关注 / 动态 / 同城。同城标题取资料城市，不定位。 */
class TrendFragment : BaseFragment<FragmentTrendTabBinding>(), ScrollToTop {
    private val api = NetworkModule.api
    private val adapter = TrendAdapter(
        onClick = ::openDetail,
        onLike = ::toggleLike,
        onAvatar = ::openProfile,
        onHi = ::sendHi,
        onFollow = ::toggleFollowFromFeed,
        onComment = ::openDetailForComment,
        onShare = ::shareTrend,
    )
    private var followBusyIds = mutableSetOf<String>()
    private var selectedTab = TAB_TREND
    private var trendLoading: ge.mo.lin.common.ui.FeedLoadingController? = null
    private var feedJob: kotlinx.coroutines.Job? = null
    val startupContentReady: Boolean get() = view != null && feedJob?.isCompleted == true
    private var firstVisibleResume = true
    private var createdAt = 0L
    private var feedGeneration = 0
    private var loadingTab: String? = null
    private var pullBeforeIds: Set<String>? = null
    private var pullTab: String? = null
    /** Profile city (default). Manual pick overrides for the city tab only. */
    private var profileCity: String = ""
    private var selectedCity: String = ""
    private var cityCatalog: CityCatalog? = null
    private var cityPrompted = false
    private var profileCityLoaded = false
    /** Detect mid-lifetime account switch so prefs / profile city rebind. */
    private var boundUserId: String = ""
    private val cityPrefs by lazy {
        requireContext().applicationContext.getSharedPreferences(PREFS_CITY_TAB, android.content.Context.MODE_PRIVATE)
    }

    override fun inflateBinding(
        inflater: LayoutInflater,
        container: ViewGroup?,
    ): FragmentTrendTabBinding = FragmentTrendTabBinding.inflate(inflater, container, false)

    override fun onViewCreated(view: View, savedInstanceState: Bundle?) {
        super.onViewCreated(view, savedInstanceState)
        firstVisibleResume = true
        createdAt = android.os.SystemClock.uptimeMillis()
        ViewCompat.setOnApplyWindowInsetsListener(view) { v, insets ->
            val bars = insets.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout())
            binding.feedRefresh.indicatorInsetTopPx = bars.top
            binding.statusBarSpace.layoutParams = binding.statusBarSpace.layoutParams
                .also { it.height = bars.top }
            binding.statusBarSpace.requestLayout()
            ge.mo.lin.common.ui.MainTabChrome.applyBottomOverlayPadding(binding.trendScroll, insets)
            val fabLp = binding.publishFab.layoutParams as android.widget.FrameLayout.LayoutParams
            val fabBottom = ge.mo.lin.common.ui.MainTabChrome.bottomOverlayPx(view, insets) +
                (12 * resources.displayMetrics.density).toInt()
            if (fabLp.bottomMargin != fabBottom) {
                fabLp.bottomMargin = fabBottom
                binding.publishFab.layoutParams = fabLp
            }
            insets
        }
        ViewCompat.requestApplyInsets(view)
        // 选中波浪/爱心：跟首页·交友同色，去掉素材默认青绿
        val wavePink = androidx.core.content.ContextCompat.getColor(requireContext(), R.color.ugb_home_accent_pink)
        listOf(
            binding.tabFollowIndicator,
            binding.tabTrendIndicator,
            binding.tabCityIndicator,
            binding.tabTrendHeart,
        ).forEach { it.setColorFilter(wavePink) }
        binding.trendList.layoutManager = LinearLayoutManager(requireContext())
        binding.trendList.itemAnimator = null // 点赞等局部刷新勿走默认 change 动画，避免整卡闪一下
        binding.trendList.adapter = adapter
        trendLoading = ge.mo.lin.common.ui.FeedLoadingController(binding.trendList, R.layout.item_trend)
        binding.feedRefresh.setOnRefreshListener {
            pullTab = selectedTab
            pullBeforeIds = adapter.currentList.map { it.id }.toSet()
            refreshCurrentFeed()
        }
        binding.tabFollow.setOnClickListener { selectTab(TAB_FOLLOW) }
        binding.tabTrend.setOnClickListener { selectTab(TAB_TREND) }
        binding.tabCity.setOnClickListener {
            if (selectedTab == TAB_CITY) openCityPicker() else selectTab(TAB_CITY)
        }
        binding.tabCityChevron.setOnClickListener { openCityPicker() }
        binding.publishFab.setOnClickListener { openPublish() }
        binding.noticeBell.setOnClickListener {
            startActivity(
                ge.mo.lin.feature.message.NoticeActivity.intent(
                    requireContext(),
                    ge.mo.lin.feature.message.NoticeActivity.TYPE_SYSTEM,
                    R.string.message_entry_system,
                ),
            )
        }
        boundUserId = NetworkModule.sessions.userId
        if (savedInstanceState != null) {
            selectedCity = savedInstanceState.getString(STATE_SELECTED_CITY).orEmpty()
            profileCity = savedInstanceState.getString(STATE_PROFILE_CITY).orEmpty()
            cityPrompted = savedInstanceState.getBoolean(STATE_CITY_PROMPTED, false)
            profileCityLoaded = savedInstanceState.getBoolean(STATE_PROFILE_LOADED, false)
        } else {
            selectedCity = cityPrefs.getString(selectedCityKey(), "").orEmpty()
        }
        bindCityTabLabel()
        loadProfileCity()
        selectTab(savedInstanceState?.getString("feed_trend_tab") ?: selectedTab)
    }

    private fun selectedCityKey(): String {
        val uid = NetworkModule.sessions.userId.trim().ifBlank { "anon" }
        return "${KEY_SELECTED_CITY}_$uid"
    }

    override fun onDestroyView() {
        feedGeneration++
        feedJob?.cancel()
        feedJob = null
        trendLoading?.dispose()
        trendLoading = null
        pullBeforeIds = null
        super.onDestroyView()
    }

    override fun onResume() {
        super.onResume()
        val uid = NetworkModule.sessions.userId
        if (boundUserId.isNotBlank() && uid != boundUserId) {
            boundUserId = uid
            selectedCity = cityPrefs.getString(selectedCityKey(), "").orEmpty()
            profileCity = ""
            profileCityLoaded = false
            cityPrompted = false
            bindCityTabLabel()
            loadProfileCity()
        } else {
            boundUserId = uid
        }
        val useWarmData = firstVisibleResume && android.os.SystemClock.uptimeMillis() - createdAt < 15000L
        firstVisibleResume = false
        if (!useWarmData) refreshCurrentFeed()
    }

    override fun onSaveInstanceState(outState: Bundle) {
        outState.putString("feed_trend_tab", selectedTab)
        outState.putString(STATE_SELECTED_CITY, selectedCity)
        outState.putString(STATE_PROFILE_CITY, profileCity)
        outState.putBoolean(STATE_CITY_PROMPTED, cityPrompted)
        outState.putBoolean(STATE_PROFILE_LOADED, profileCityLoaded)
        super.onSaveInstanceState(outState)
    }

    override fun scrollToTop() {
        binding.appBar.setExpanded(true, true)
        binding.trendScroll.smoothScrollTo(0, 0)
    }

    fun selectExternalTab(tab: String) {
        selectTab(tab)
    }

    private fun selectTab(tab: String) {
        val oldTab = selectedTab
        selectedTab = when (tab) {
            TAB_FOLLOW -> TAB_FOLLOW
            TAB_CITY -> TAB_CITY
            else -> TAB_TREND
        }
        val follow = selectedTab == TAB_FOLLOW
        val trend = selectedTab == TAB_TREND
        val city = selectedTab == TAB_CITY

        styleTab(binding.tabFollow, binding.tabFollowIndicator, null, follow)
        styleTab(binding.tabTrend, binding.tabTrendIndicator, binding.tabTrendHeart, trend)
        styleCityTab(city)

        binding.trendList.visibility = View.VISIBLE
        if (oldTab != selectedTab) {
            trendLoading?.dispose()
            trendLoading = ge.mo.lin.common.ui.FeedLoadingController(binding.trendList, R.layout.item_trend)
            adapter.submitList(null)
        }
        binding.publishFab.visibility = View.VISIBLE
        binding.publishFab.setBackgroundResource(R.drawable.bg_trend_fab)
        binding.publishFabLabel.setTextColor(0xFFFFFFFF.toInt())
        binding.publishFabIcon.clearColorFilter()
        binding.publishFabIcon.imageTintList =
            android.content.res.ColorStateList.valueOf(0xFFFFFFFF.toInt())
        binding.publishFabIcon.setImageResource(R.drawable.ic_fab_publish_white)
        binding.publishFabIcon.visibility = View.VISIBLE
        binding.publishFabIcon.layoutParams = (binding.publishFabIcon.layoutParams as android.widget.FrameLayout.LayoutParams).apply {
            width = (26 * resources.displayMetrics.density).toInt()
            height = (26 * resources.displayMetrics.density).toInt()
            gravity = android.view.Gravity.CENTER_HORIZONTAL or android.view.Gravity.TOP
            topMargin = (10 * resources.displayMetrics.density).toInt()
        }
        binding.publishFabLabel.visibility = View.VISIBLE
        binding.publishFabLabel.text = getString(R.string.trend_publish)
        if (city && effectiveCity().isBlank() && profileCityLoaded && !cityPrompted) {
            cityPrompted = true
            openCityPicker()
        }
        refreshCurrentFeed()
    }

    private fun styleCityTab(active: Boolean) {
        styleTab(binding.tabCity, binding.tabCityIndicator, null, active)
        val ink = if (active) {
            0xFF181818.toInt()
        } else {
            ContextCompat.getColor(requireContext(), R.color.ugb_ink_soft)
        }
        binding.tabCityChevron.setColorFilter(ink)
    }

    private fun effectiveCity(): String =
        LocationHelper.normalizeCity(selectedCity.ifBlank { profileCity })

    private fun bindCityTabLabel() {
        val label = effectiveCity().ifBlank { getString(R.string.trend_tab_city_fallback) }
        binding.tabCity.text = label
    }

    private fun loadProfileCity() {
        val uidAtStart = NetworkModule.sessions.userId
        viewLifecycleOwner.lifecycleScope.launch {
            val city = try {
                LocationHelper.normalizeCity(api.currentUser().city.orEmpty())
            } catch (cancelled: kotlinx.coroutines.CancellationException) {
                throw cancelled
            } catch (_: Exception) {
                ""
            }
            if (!isAdded || view == null) return@launch
            if (NetworkModule.sessions.userId != uidAtStart) return@launch
            profileCity = city
            profileCityLoaded = true
            // Align pick with this account: blank → profile; stale other-account pick already keyed by uid.
            if (selectedCity.isBlank() && city.isNotBlank()) {
                selectedCity = city
                persistSelectedCity()
            }
            bindCityTabLabel()
            if (selectedTab == TAB_CITY) {
                if (effectiveCity().isBlank() && !cityPrompted) {
                    cityPrompted = true
                    openCityPicker()
                }
                refreshCurrentFeed()
            }
        }
    }

    private fun persistSelectedCity() {
        cityPrefs.edit().putString(selectedCityKey(), selectedCity).apply()
    }

    private fun openCityPicker() {
        val cached = cityCatalog
        if (cached != null && cached.provinces.isNotEmpty()) {
            showCityPicker(cached)
            return
        }
        viewLifecycleOwner.lifecycleScope.launch {
            val remote = runCatching { api.cityCatalog().data }.getOrNull()
            val catalog = when {
                remote != null && remote.provinces.isNotEmpty() -> remote
                else -> runCatching { CityCatalogLocal.load(requireContext().applicationContext) }.getOrNull()
            }
            if (!isAdded || view == null) return@launch
            if (catalog == null || catalog.provinces.isEmpty()) {
                UgbTip.show(binding.root, "城市列表加载失败")
                return@launch
            }
            cityCatalog = catalog
            showCityPicker(catalog)
        }
    }

    private fun showCityPicker(catalog: CityCatalog) {
        if (!isAdded) return
        CityPickerSheet.show(
            context = requireContext(),
            catalog = catalog,
            onLocate = {},
            onPicked = { city ->
                selectedCity = LocationHelper.normalizeCity(city)
                persistSelectedCity()
                bindCityTabLabel()
                if (selectedTab != TAB_CITY) selectTab(TAB_CITY) else refreshCurrentFeed()
            },
            onClear = {
                selectedCity = profileCity
                persistSelectedCity()
                bindCityTabLabel()
                if (selectedTab != TAB_CITY) selectTab(TAB_CITY) else refreshCurrentFeed()
            },
            showLocate = false,
            clearLabel = getString(R.string.trend_tab_city_reset_profile),
        )
    }

    private fun refreshCurrentFeed() {
        loadSelectedFeed(selectedTab)
    }

    private fun styleTab(
        label: TextView,
        indicator: View,
        heart: View?,
        active: Boolean,
    ) {
        label.setTextColor(
            if (active) {
                0xFF181818.toInt()
            } else {
                androidx.core.content.ContextCompat.getColor(requireContext(), R.color.ugb_ink_soft)
            },
        )
        label.textSize = if (active) 18f else 16f
        label.setTypeface(null, if (active) android.graphics.Typeface.BOLD else android.graphics.Typeface.NORMAL)
        indicator.visibility = if (active) View.VISIBLE else View.GONE
        heart?.visibility = if (active) View.VISIBLE else View.GONE
    }

    private fun loadSelectedFeed(tab: String) {
        // Always cancel+reload: same-tab city picks must not be coalesced away.
        val generation = ++feedGeneration
        feedJob?.cancel()
        loadingTab = tab
        binding.trendEmpty.visibility = View.GONE
        binding.trendScroll.visibility = View.VISIBLE
        trendLoading?.setLoading(true)
        feedJob = viewLifecycleOwner.lifecycleScope.launch {
            try {
                val items = when (tab) {
                    TAB_FOLLOW -> {
                        val following = api.myFollowing().map { it.id.toString() }.toSet()
                        if (following.isEmpty()) {
                            emptyList()
                        } else {
                            api.trends(limit = 50).data.items.filter { it.userId in following }
                        }
                    }
                    TAB_CITY -> {
                        val city = effectiveCity()
                        if (city.isBlank()) emptyList() else api.trends(limit = 50, city = city).data.items
                    }
                    else -> api.trends().data.items
                }
                if (generation != feedGeneration || tab != selectedTab) return@launch
                adapter.submitList(items) {
                    if (generation == feedGeneration && tab == selectedTab && view != null) {
                        finishFeed(items.map { it.id }, true, tab)
                    }
                }
                val emptyRes = when {
                    tab == TAB_CITY && effectiveCity().isBlank() -> R.string.trend_tab_city_empty
                    else -> R.string.trend_feed_empty
                }
                showFeedState(items.isEmpty(), emptyRes)
            } catch (cancelled: kotlinx.coroutines.CancellationException) {
                throw cancelled
            } catch (error: Exception) {
                if (generation != feedGeneration || tab != selectedTab || view == null) return@launch
                val ids = adapter.currentList.map { it.id }
                finishFeed(ids, false, tab)
                showFeedState(ids.isEmpty(), R.string.trend_feed_empty)
                UgbTip.show(binding.root, ApiErrorMapper.message(error))
            }
        }
    }

    private fun finishFeed(ids: List<String>, success: Boolean, tab: String) {
        val before = pullBeforeIds
        val sameTab = pullTab == tab
        val updated = success && before != null && sameTab && ids.firstOrNull()?.let { it !in before } == true
        trendLoading?.ready(ids, refreshing = success && before != null && sameTab)
        if (before != null) {
            binding.feedRefresh.finishRefresh(success, updated)
            pullBeforeIds = null
        }
    }

    private val likeJobs = HashMap<String, Job>()

    private fun toggleLike(item: TrendItem) {
        // 乐观更新：先改心形/数字，失败再回滚；配合 Diff payload 只刷赞区，避免整卡重绑闪图。
        val wasLiked = item.liked
        val wasCount = item.likesCount
        val optimisticLiked = !wasLiked
        val optimisticCount = (wasCount + if (optimisticLiked) 1 else -1).coerceAtLeast(0)
        applyLikeState(item.id, optimisticLiked, optimisticCount)
        // 连点时后一个请求可能先返回：同一条动态只保留最后一次请求，状态才与服务端一致。
        likeJobs.remove(item.id)?.cancel()
        // viewLifecycleOwner：视图销毁后协程随 view 取消，onFailure 不会再碰已置空的 binding。
        likeJobs[item.id] = viewLifecycleOwner.lifecycleScope.launch {
            try {
                runCatchingCancellable {
                    if (wasLiked) api.unlikeTrend(item.id) else api.likeTrend(item.id)
                }.onSuccess { result ->
                    applyLikeState(item.id, result.data.liked, result.data.likesCount)
                }.onFailure {
                    // 取消已在上面的工具里重新抛出；这里再兜一层，避免视图已销毁时崩溃。
                    ensureActive()
                    applyLikeState(item.id, wasLiked, wasCount)
                    UgbTip.show(binding.root, ApiErrorMapper.message(it))
                }
            } finally {
                likeJobs.remove(item.id)
            }
        }
    }

    private fun applyLikeState(trendId: String, liked: Boolean, likesCount: Int) {
        val updated = adapter.currentList.map {
            if (it.id == trendId) it.copy(liked = liked, likesCount = likesCount) else it
        }
        adapter.submitList(updated)
    }


    private fun showFeedState(empty: Boolean, emptyRes: Int) {
        binding.trendEmptyMessage.setText(emptyRes)
        binding.trendEmpty.visibility = if (empty) View.VISIBLE else View.GONE
        binding.trendScroll.visibility = if (empty) View.GONE else View.VISIBLE
    }

    private fun openDetail(item: TrendItem) {
        startActivity(
            Intent(requireContext(), TrendDetailActivity::class.java)
                .putExtra(TrendDetailActivity.EXTRA_TREND_ID, item.id),
        )
    }

    /** 评论：进详情并自动聚焦评论框。 */
    private fun openDetailForComment(item: TrendItem) {
        startActivity(
            Intent(requireContext(), TrendDetailActivity::class.java)
                .putExtra(TrendDetailActivity.EXTRA_TREND_ID, item.id)
                .putExtra(TrendDetailActivity.EXTRA_FOCUS_COMMENT, true),
        )
    }

    /** 分享：直接拉起系统分享动态文本。 */
    private fun shareTrend(item: TrendItem) {
        val payload = "${item.nickname}：${displayTrendContent(item.content)}"
        val send = Intent(Intent.ACTION_SEND).apply {
            type = "text/plain"
            putExtra(Intent.EXTRA_TEXT, payload)
        }
        val chooser = Intent.createChooser(send, getString(R.string.trend_share))
        runCatching { startActivity(chooser) }.onFailure {
            UgbTip.show(binding.root, R.string.trend_share_no_app)
        }
    }

    private fun openProfile(item: TrendItem) {
        if (item.userId.isBlank()) {
            openDetail(item)
            return
        }
        ge.mo.lin.feature.mine.UserProfileActivity.start(requireContext(), item.userId)
    }

    /** 列表 Hi：建/复用私聊会话后进 Chat（对齐动态详情 Hi）。 */
    private fun sendHi(item: TrendItem) {
        val uid = item.userId.takeIf { it.isNotBlank() } ?: return
        val me = ge.mo.lin.common.storage.SessionStore().userId
        if (uid == me) return
        viewLifecycleOwner.lifecycleScope.launch {
            runCatching {
                val conv = api.directConversation(
                    ge.mo.lin.common.network.DirectConversationRequest(uid),
                )
                startActivity(
                    Intent(requireContext(), ge.mo.lin.feature.mine.ChatActivity::class.java)
                        .putExtra(ge.mo.lin.feature.mine.ChatActivity.EXTRA_CONVERSATION_ID, conv.data.conversationId)
                        .putExtra(ge.mo.lin.feature.mine.ChatActivity.EXTRA_PEER_ID, uid)
                        .putExtra(ge.mo.lin.feature.mine.ChatActivity.EXTRA_PEER_NAME, item.nickname)
                        .putExtra(ge.mo.lin.feature.mine.ChatActivity.EXTRA_PEER_AVATAR, item.avatarUrl),
                )
            }.onFailure {
                UgbTip.show(binding.root, ApiErrorMapper.message(it))
            }
        }
    }

    /** 列表关注：已关注显示文案并可取消；本地即时刷新按钮态。 */
    private fun toggleFollowFromFeed(item: TrendItem) {
        val uid = item.userId.takeIf { it.isNotBlank() } ?: return
        val me = ge.mo.lin.common.storage.SessionStore().userId
        if (uid == me) return
        if (!followBusyIds.add(uid)) return
        viewLifecycleOwner.lifecycleScope.launch {
            runCatching {
                if (item.following) api.unfollowUser(uid) else api.followUser(uid)
            }.onSuccess { result ->
                adapter.patchFollowing(uid, result.following)
            }.onFailure {
                UgbTip.show(binding.root, ApiErrorMapper.message(it))
            }
            followBusyIds.remove(uid)
        }
    }

    private fun openPublish() {
        viewLifecycleOwner.lifecycleScope.launch {
            if (!TrendQuotaGate.ensureCanPublish(requireActivity())) return@launch
            showTrendPublishChooser()
        }
    }

    /** 发布方式：照片·视频 / 写文字 + 取消。 */
    private fun showTrendPublishChooser() {
        val sheet = com.google.android.material.bottomsheet.BottomSheetDialog(
            requireContext(),
            R.style.Theme_Ugb_BottomSheet,
        )
        val density = resources.displayMetrics.density
        val topRadius = 20f * density
        val container = LinearLayout(requireContext()).apply {
            orientation = LinearLayout.VERTICAL
            setBackgroundResource(R.drawable.bg_bottom_sheet_round)
            setPadding(0, (8 * density).toInt(), 0, (8 * density).toInt())
            // 仅左上/右上圆角：底部向下扩半径，裁掉下圆角
            outlineProvider = object : android.view.ViewOutlineProvider() {
                override fun getOutline(view: View, outline: android.graphics.Outline) {
                    outline.setRoundRect(0, 0, view.width, view.height + topRadius.toInt(), topRadius)
                }
            }
            clipToOutline = true
        }
        fun addRow(
            label: String,
            iconRes: Int? = null,
            showNew: Boolean = false,
            action: (() -> Unit)? = null,
        ) {
            val row = LinearLayout(requireContext()).apply {
                orientation = LinearLayout.HORIZONTAL
                gravity = android.view.Gravity.CENTER
                minimumHeight = (52 * density).toInt()
                setPadding((16 * density).toInt(), 0, (16 * density).toInt(), 0)
                if (action != null) {
                    setOnClickListener {
                        sheet.dismiss()
                        action()
                    }
                }
            }
            if (iconRes != null) {
                row.addView(
                    ImageView(requireContext()).apply {
                        setImageResource(iconRes)
                        layoutParams = LinearLayout.LayoutParams(
                            (18 * density).toInt(),
                            (18 * density).toInt(),
                        ).apply { marginEnd = (5 * density).toInt() }
                        scaleType = ImageView.ScaleType.CENTER_INSIDE
                    },
                )
            }
            row.addView(
                TextView(requireContext()).apply {
                    text = label
                    textSize = 16f
                    setTextColor(0xFF181818.toInt())
                    gravity = android.view.Gravity.CENTER
                },
            )
            if (showNew) {
                row.addView(
                    TextView(requireContext()).apply {
                        text = getString(R.string.trend_publish_new)
                        textSize = 9f
                        setTextColor(0xFFFFFFFF.toInt())
                        setBackgroundColor(0xFFFF3B5C.toInt())
                        setPadding((4 * density).toInt(), (1 * density).toInt(), (4 * density).toInt(), (1 * density).toInt())
                        val lp = LinearLayout.LayoutParams(
                            ViewGroup.LayoutParams.WRAP_CONTENT,
                            ViewGroup.LayoutParams.WRAP_CONTENT,
                        )
                        lp.marginStart = (6 * density).toInt()
                        layoutParams = lp
                    },
                )
            }
            container.addView(row)
        }
        addRow(
            getString(R.string.trend_publish_photo_video),
            iconRes = R.drawable.icon_publish_menu_photo_video,
        ) {
            startActivity(Intent(requireContext(), SelectVideoAndPhotoActivity::class.java))
        }
        addRow(getString(R.string.writetext_title)) {
            startActivity(Intent(requireContext(), WriteTextActivity::class.java))
        }
        container.addView(
            View(requireContext()).apply {
                setBackgroundColor(0xFFF0F0F0.toInt())
                layoutParams = LinearLayout.LayoutParams(
                    ViewGroup.LayoutParams.MATCH_PARENT,
                    (8 * density).toInt(),
                )
            },
        )
        addRow(getString(R.string.trend_publish_cancel)) {
            // dismiss only
        }
        sheet.setContentView(container)
        sheet.setOnShowListener {
            // 去掉 Material 默认直角白底板，露出内容区上圆角
            sheet.findViewById<View>(com.google.android.material.R.id.design_bottom_sheet)
                ?.setBackgroundColor(android.graphics.Color.TRANSPARENT)
        }
        sheet.behavior.skipCollapsed = true
        sheet.show()
    }

    companion object {
        const val TAB_FOLLOW = "follow"
        const val TAB_TREND = "trend"
        const val TAB_CITY = "city"
        private const val STATE_SELECTED_CITY = "feed_trend_city"
        private const val STATE_PROFILE_CITY = "feed_trend_profile_city"
        private const val STATE_CITY_PROMPTED = "feed_trend_city_prompted"
        private const val STATE_PROFILE_LOADED = "feed_trend_profile_loaded"
        private const val PREFS_CITY_TAB = "ugb_trend_city_tab"
        private const val KEY_SELECTED_CITY = "selected_city"
    }
}

private class TrendAdapter(
    private val onClick: (TrendItem) -> Unit,
    private val onLike: (TrendItem) -> Unit,
    private val onAvatar: (TrendItem) -> Unit = onClick,
    private val onHi: (TrendItem) -> Unit = onClick,
    private val onFollow: (TrendItem) -> Unit = onClick,
    private val onComment: (TrendItem) -> Unit = onClick,
    private val onShare: (TrendItem) -> Unit = onClick,
) : ListAdapter<TrendItem, TrendAdapter.Holder>(DIFF) {

    class Holder(view: View) : RecyclerView.ViewHolder(view) {
        val avatar: ImageView = view.findViewById(R.id.avatar)
        val nickname: TextView = view.findViewById(R.id.nickname)
        val cityChip: ge.mo.lin.common.ui.CenteredChipTextView = view.findViewById(R.id.cityChip)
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

    fun patchFollowing(userId: String, following: Boolean) {
        if (userId.isBlank()) return
        val next = currentList.map { if (it.userId == userId) it.copy(following = following) else it }
        submitList(next)
    }

    override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): Holder {
        val view = LayoutInflater.from(parent.context).inflate(R.layout.item_trend, parent, false)
        return Holder(view)
    }

    override fun getItemCount(): Int = currentList.size

    override fun onBindViewHolder(holder: Holder, position: Int, payloads: MutableList<Any>) {
        if (payloads.any { it == PAYLOAD_LIKE }) {
            bindLike(holder, getItem(position))
            return
        }
        if (payloads.any { it == PAYLOAD_FOLLOW }) {
            bindFollow(holder, getItem(position))
            return
        }
        onBindViewHolder(holder, position)
    }

    override fun onBindViewHolder(holder: Holder, position: Int) {
        val item = getItem(position)
        holder.itemView.setOnClickListener { onClick(item) }
        ge.mo.lin.common.ui.ProgressiveFeedImages.bind(holder.avatar, ge.mo.lin.common.config.MediaUrl.resolve(item.avatarUrl)) {
            holder.avatar.setImageResource(R.drawable.bg_mine_avatar)
        }
        if (item.avatarUrl.isNullOrBlank()) holder.avatar.setImageResource(R.drawable.bg_mine_avatar)
        holder.avatar.clipToOutline = true
        holder.avatar.outlineProvider = object : android.view.ViewOutlineProvider() {
            override fun getOutline(view: View, outline: android.graphics.Outline) { outline.setOval(0, 0, view.width, view.height) }
        }
        holder.avatar.setOnClickListener { onAvatar(item) }
        holder.nickname.setOnClickListener { onAvatar(item) }
        holder.nickname.text = item.nickname
        // 萌新改由资料 isNewbie（注册未满三月）；动态列表暂无作者注册时间，不常显。
        holder.newbieBadge.visibility = View.GONE
        val city = item.city.orEmpty().trim()
        holder.cityChip.visibility = if (city.isBlank()) View.GONE else View.VISIBLE
        if (city.isNotBlank()) holder.cityChip.text = city
        val relative = relativeTime(item.createdAt).orEmpty()
        holder.meta.text = relative
        holder.meta.visibility = if (relative.isBlank()) View.GONE else View.VISIBLE
        holder.content.text = displayTrendContent(item.content)
        bindLike(holder, item)
        holder.commentButton.text = if (item.commentsCount > 0) {
            item.commentsCount.toString()
        } else {
            holder.itemView.context.getString(R.string.trend_comment)
        }
        holder.commentButton.setOnClickListener { onComment(item) }
        holder.shareButton.setOnClickListener { onShare(item) }
        // 话题胶囊：解析 content 中首个 #话题#
        val topic = Regex("#([^#]{1,24})#").find(item.content)?.groupValues?.get(1)
        holder.topicPill.visibility = if (topic.isNullOrBlank()) View.GONE else View.VISIBLE
        topic?.let { holder.topicName.text = it }
        holder.hiPill.setOnClickListener { onHi(item) }
        bindFollow(holder, item)
        // 图片/视频/语音：mediaJson 为 URL 数组；点击进图片查看器（page038）。
        holder.imageGrid.removeAllViews()
        val parts = TrendMedia.parts(item.mediaJson, ge.mo.lin.common.config.ApiConfig.baseUrl)
        val urls = parts.visuals
        if (!TrendVideoUi.bind(holder.imageGrid, urls)) {
            TrendImageGrid.bind(holder.imageGrid, urls, item.likesCount, item.commentsCount)
        }
        TrendVoiceUi.bind(holder.voiceSlot, parts.audioUrl)
    }

    private fun bindFollow(holder: Holder, item: TrendItem) {
        val me = ge.mo.lin.common.storage.SessionStore().userId
        val isSelf = item.userId.isNotBlank() && item.userId == me
        // 自己的动态不展示右上角 Hi / 关注。
        if (isSelf) {
            holder.actionPill.visibility = View.GONE
            holder.hiPill.setOnClickListener(null)
            holder.followPill.setOnClickListener(null)
            return
        }
        holder.actionPill.visibility = View.VISIBLE
        holder.hiPill.visibility = View.VISIBLE
        holder.followPill.visibility = View.VISIBLE
        holder.followPill.text = holder.itemView.context.getString(
            if (item.following) R.string.trend_following else R.string.trend_follow,
        )
        holder.followPill.setTextColor(
            if (item.following) 0xFF9CA3AF.toInt() else 0xFF4D9BF5.toInt(),
        )
        holder.followPill.setOnClickListener { onFollow(item) }
    }

    private fun bindLike(holder: Holder, item: TrendItem) {
        holder.likeButton.setImageResource(
            if (item.liked) R.drawable.icon_trend_praise else R.drawable.icon_trend_no_praise,
        )
        holder.likeCount.text = item.likesCount.toString()
        holder.likeButton.setOnClickListener {
            val pos = holder.bindingAdapterPosition
            if (pos == RecyclerView.NO_POSITION) return@setOnClickListener
            onLike(getItem(pos))
        }
    }

    private fun relativeTime(createdAt: String?): String? {
        if (createdAt.isNullOrBlank()) return null
        return try {
            val format = java.text.SimpleDateFormat("yyyy-MM-dd'T'HH:mm:ss", java.util.Locale.US)
            format.timeZone = java.util.TimeZone.getTimeZone("UTC")
            val parsed = format.parse(createdAt.substringBefore('.')) ?: return null
            val diffMin = (System.currentTimeMillis() - parsed.time) / 60000
            when {
                diffMin < 1 -> "刚刚"
                diffMin < 60 -> "$diffMin 分钟前"
                diffMin < 60 * 24 -> "${diffMin / 60}小时前"
                else -> "${diffMin / (60 * 24)}天前"
            }
        } catch (_: Exception) {
            null
        }
    }

    private companion object {
        const val PAYLOAD_LIKE = "like"
        const val PAYLOAD_FOLLOW = "follow"

        val DIFF = object : DiffUtil.ItemCallback<TrendItem>() {
            override fun areItemsTheSame(oldItem: TrendItem, newItem: TrendItem) =
                oldItem.id == newItem.id

            override fun areContentsTheSame(oldItem: TrendItem, newItem: TrendItem) =
                oldItem == newItem

            override fun getChangePayload(oldItem: TrendItem, newItem: TrendItem): Any? {
                // 仅点赞态变化时局部刷新，避免清掉图片网格再绑一遍。
                val likeOnly = oldItem.copy(liked = newItem.liked, likesCount = newItem.likesCount) == newItem &&
                    (oldItem.liked != newItem.liked || oldItem.likesCount != newItem.likesCount)
                if (likeOnly) return PAYLOAD_LIKE
                val followOnly = oldItem.copy(following = newItem.following) == newItem &&
                    oldItem.following != newItem.following
                return if (followOnly) PAYLOAD_FOLLOW else null
            }
        }
    }
}
