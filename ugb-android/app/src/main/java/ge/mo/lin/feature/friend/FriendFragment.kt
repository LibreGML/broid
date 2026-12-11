package ge.mo.lin.feature.friend

import android.Manifest
import android.content.ClipData
import android.content.ClipboardManager
import android.content.Context
import android.content.Intent
import android.os.Bundle
import android.view.Gravity
import android.view.KeyEvent
import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import android.view.ViewOutlineProvider
import android.view.inputmethod.EditorInfo
import android.widget.ArrayAdapter
import android.widget.LinearLayout
import android.widget.ListPopupWindow
import android.widget.TextView
import androidx.activity.result.contract.ActivityResultContracts
import androidx.core.content.ContextCompat
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.children
import androidx.core.view.isVisible
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.ViewModelProvider
import androidx.lifecycle.lifecycleScope
import androidx.lifecycle.repeatOnLifecycle
import androidx.recyclerview.widget.DiffUtil
import androidx.recyclerview.widget.LinearLayoutManager
import androidx.recyclerview.widget.ListAdapter
import androidx.recyclerview.widget.RecyclerView
import com.google.android.material.appbar.AppBarLayout
import coil.load
import com.tencent.mmkv.MMKV
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseFragment
import ge.mo.lin.common.config.MediaUrl
import ge.mo.lin.common.location.CityCatalogLocal
import ge.mo.lin.common.location.LocationHelper
import ge.mo.lin.common.network.DiscoverUserItem
import ge.mo.lin.common.presence.PresenceClient
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.databinding.FragmentFriendTabBinding
import ge.mo.lin.databinding.ItemFriendUserBinding
import ge.mo.lin.feature.main.ScrollToTop
import ge.mo.lin.feature.mine.UserProfileActivity
import ge.mo.lin.feature.web.WebViewActivity
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.launch
import kotlin.math.min

/** 交友 tab：运营位 + 全量用户列表（搜索/筛选）；列表/卡片双模式。 */
class FriendFragment : BaseFragment<FragmentFriendTabBinding>(), ScrollToTop {
    val startupContentReady: Boolean
        get() = view != null && !viewModel.state.value.loading &&
            (viewModel.state.value.initialized || viewModel.state.value.error != null)
    private val viewModel: FriendTabViewModel by lazy {
        ViewModelProvider(this)[FriendTabViewModel::class.java]
    }
    private val userAdapter = FriendUserAdapter(
        onOpen = { UserProfileActivity.start(requireContext(), it.id) },
        onFollow = { viewModel.toggleFollow(it) },
    )
    private var feedLoading: ge.mo.lin.common.ui.FeedLoadingController? = null
    private var pullBeforeIds: Set<String>? = null
    private var draggingAgeRange = false
    private var filterPopup: ListPopupWindow? = null
    private val presenceIds = MutableStateFlow(emptySet<String>())
    private var cardMode = false
    private var lastCardPrefixId: String? = null
    private val locationPermission = registerForActivityResult(
        ActivityResultContracts.RequestMultiplePermissions(),
    ) { grants ->
        val ok = grants[Manifest.permission.ACCESS_FINE_LOCATION] == true ||
            grants[Manifest.permission.ACCESS_COARSE_LOCATION] == true
        if (ok) {
            locateNow()
        } else {
            UgbTip.show(binding.root, R.string.friend_city_locate_denied)
        }
    }

    override fun inflateBinding(inflater: LayoutInflater, container: ViewGroup?): FragmentFriendTabBinding =
        FragmentFriendTabBinding.inflate(inflater, container, false)

    override fun onViewCreated(view: View, savedInstanceState: Bundle?) {
        super.onViewCreated(view, savedInstanceState)
        ViewCompat.setOnApplyWindowInsetsListener(view) { _, insets ->
            val bars = insets.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout())
            binding.feedRefresh.indicatorInsetTopPx = bars.top
            binding.statusBarSpace.layoutParams = binding.statusBarSpace.layoutParams
                .also { it.height = bars.top }
            binding.statusBarSpace.requestLayout()
            ge.mo.lin.common.ui.MainTabChrome.applyBottomOverlayPadding(binding.userList, insets)
            ge.mo.lin.common.ui.MainTabChrome.applyBottomOverlayPadding(binding.userCardStack, insets)
            insets
        }
        ViewCompat.requestApplyInsets(view)
        val accentPink = ContextCompat.getColor(requireContext(), R.color.ugb_home_accent_pink)
        binding.tabFindIndicator.setColorFilter(accentPink)
        binding.tabFindHeart.setColorFilter(accentPink)
        // AppBar 承载筛选头；列表在独立 scrolling pane，虚拟化 + 嵌套滚动塌缩头部。
        binding.userList.layoutManager = LinearLayoutManager(requireContext())
        binding.userList.adapter = userAdapter
        binding.userList.isNestedScrollingEnabled = true
        binding.userList.clipToPadding = true
        binding.userList.clipChildren = true
        feedLoading = ge.mo.lin.common.ui.FeedLoadingController(binding.userList, R.layout.item_friend_user)
        binding.userList.addOnScrollListener(object : RecyclerView.OnScrollListener() {
            override fun onScrolled(recyclerView: RecyclerView, dx: Int, dy: Int) {
                updatePresenceWatch()
                if (dy <= 0 || cardMode) return
                val lm = recyclerView.layoutManager as? LinearLayoutManager ?: return
                val last = lm.findLastVisibleItemPosition()
                if (last >= (userAdapter.itemCount - 4).coerceAtLeast(0)) {
                    viewModel.loadMore()
                }
            }
        })
        binding.friendAppBar.addOnOffsetChangedListener(
            AppBarLayout.OnOffsetChangedListener { _, _ -> dismissFilterPopup() },
        )
        binding.userCardStack.listener = object : DiscoverCardStackView.Listener {
            override fun onOpen(user: DiscoverUserItem) {
                UserProfileActivity.start(requireContext(), user.id)
            }
            override fun onFollow(user: DiscoverUserItem) {
                viewModel.toggleFollow(user)
            }
            override fun onNearEnd() {
                viewModel.loadMore()
            }
            override fun onVisibleUsersChanged() = updatePresenceWatch()
        }
        cardMode = MMKV.defaultMMKV().decodeBool(KEY_CARD_MODE, false)
        applyViewMode(animateToggle = false)
        binding.modeListButton.setOnClickListener { setCardMode(false) }
        binding.modeCardButton.setOnClickListener { setCardMode(true) }
        binding.feedRefresh.setOnRefreshListener {
            pullBeforeIds = viewModel.state.value.users.map { it.id }.toSet()
            viewModel.refresh()
        }
        binding.userEmpty.setOnClickListener { viewModel.refresh() }
        binding.userError.setOnClickListener { viewModel.refresh() }
        binding.searchButton.setOnClickListener { submitSearch() }
        binding.citySelector.setOnClickListener { openCityPicker() }
        binding.locateCityButton.setOnClickListener { requestLocate() }
        binding.resetFilters.setOnClickListener {
            binding.searchInput.setText("")
            viewModel.resetFilters()
            bindFilterChips()
        }
        binding.shuffleBatchButton.setOnClickListener { viewModel.shuffleDiscover() }
        binding.searchInput.setOnEditorActionListener { _, actionId, event ->
            val go = actionId == EditorInfo.IME_ACTION_SEARCH ||
                (event?.keyCode == KeyEvent.KEYCODE_ENTER && event.action == KeyEvent.ACTION_DOWN)
            if (go) {
                submitSearch()
                true
            } else {
                false
            }
        }
        binding.cardMatch.setOnClickListener {
            ge.mo.lin.feature.message.FateMatchActivity.start(requireContext())
        }
        binding.cardMbti.setOnClickListener { openMbti() }
        setupAgeSlider()
        bindFilterChips()
        viewLifecycleOwner.lifecycleScope.launch {
            viewLifecycleOwner.repeatOnLifecycle(Lifecycle.State.STARTED) {
                viewModel.state.collect(::render)
            }
        }
        viewLifecycleOwner.lifecycleScope.launch {
            viewLifecycleOwner.repeatOnLifecycle(Lifecycle.State.RESUMED) {
                try {
                    PresenceClient.observe(presenceIds).collect(::renderPresence)
                } finally {
                    renderPresence(emptyMap())
                }
            }
        }
        viewModel.load()
    }

    private fun updatePresenceWatch() {
        if (view == null) return
        val list = binding.userList
        presenceIds.value = if (cardMode) {
            binding.userCardStack.visibleUserIds()
        } else {
            val manager = list.layoutManager as LinearLayoutManager
            val first = manager.findFirstVisibleItemPosition()
            val last = manager.findLastVisibleItemPosition()
            if (first == RecyclerView.NO_POSITION) emptySet() else (first..last).mapNotNullTo(mutableSetOf()) {
                userAdapter.currentList.getOrNull(it)?.id
            }
        }
    }

    private fun renderPresence(statuses: Map<String, Boolean>) {
        if (view == null) return
        userAdapter.updatePresence(binding.userList, statuses)
        binding.userCardStack.updatePresence(statuses)
    }

    override fun onResume() {
        super.onResume()
        viewModel.load()
    }

    override fun scrollToTop() {
        binding.friendAppBar.setExpanded(true, true)
        binding.userList.stopScroll()
        binding.userList.scrollToPosition(0)
    }

    private fun submitSearch() {
        viewModel.setKeyword(binding.searchInput.text?.toString().orEmpty())
        viewModel.applySearch()
    }

    private fun setCardMode(enabled: Boolean) {
        if (cardMode == enabled) return
        cardMode = enabled
        MMKV.defaultMMKV().encode(KEY_CARD_MODE, enabled)
        applyViewMode(animateToggle = true)
        syncCardStack(viewModel.state.value.users, forceReset = enabled)
        updatePresenceWatch()
    }

    private fun applyViewMode(animateToggle: Boolean) {
        binding.userList.visibility = if (cardMode) View.GONE else View.VISIBLE
        binding.userCardStack.visibility = if (cardMode) View.VISIBLE else View.GONE
        if (cardMode) {
            // 圆形头像卡片：保证 ID/关注行完整露出
            val h = (resources.displayMetrics.heightPixels * 0.48f).toInt().coerceIn(dp(360), dp(440))
            binding.userCardStack.layoutParams = binding.userCardStack.layoutParams.also { it.height = h }
        }
        val onBg = ContextCompat.getDrawable(requireContext(), R.drawable.bg_friend_mode_toggle_on)
        val inkMuted = ContextCompat.getColor(requireContext(), R.color.friend_ink_muted)
        binding.modeListButton.background = if (cardMode) null else onBg
        binding.modeCardButton.background = if (cardMode) onBg else null
        binding.modeListButton.imageTintList = android.content.res.ColorStateList.valueOf(
            if (cardMode) inkMuted else 0xFFFFFFFF.toInt(),
        )
        binding.modeCardButton.imageTintList = android.content.res.ColorStateList.valueOf(
            if (cardMode) 0xFFFFFFFF.toInt() else inkMuted,
        )
        if (animateToggle) {
            val target = if (cardMode) binding.modeCardButton else binding.modeListButton
            target.animate().cancel()
            target.scaleX = 0.86f
            target.scaleY = 0.86f
            target.animate().scaleX(1f).scaleY(1f).setDuration(180).start()
        }
    }

    private fun syncCardStack(users: List<DiscoverUserItem>, forceReset: Boolean = false) {
        if (!cardMode) return
        val prefix = users.firstOrNull()?.id
        val reset = forceReset || prefix != lastCardPrefixId || users.isEmpty()
        lastCardPrefixId = prefix
        binding.userCardStack.submit(users, resetCursor = reset)
    }

    private fun openCityPicker() {
        viewModel.ensureCityCatalog(
            localFallback = {
                runCatching { CityCatalogLocal.load(requireContext().applicationContext) }.getOrNull()
            },
            onReady = { catalog ->
                if (!isAdded) return@ensureCityCatalog
                CityPickerSheet.show(
                    context = requireContext(),
                    catalog = catalog,
                    onLocate = { requestLocate() },
                    onPicked = { city -> viewModel.setCity(city) },
                    onClear = { viewModel.setCity("") },
                )
            },
            onError = { message ->
                if (isAdded) UgbTip.show(binding.root, message)
            },
        )
    }

    private fun requestLocate() {
        if (LocationHelper.hasPermission(requireContext())) {
            locateNow()
        } else {
            locationPermission.launch(
                arrayOf(
                    Manifest.permission.ACCESS_FINE_LOCATION,
                    Manifest.permission.ACCESS_COARSE_LOCATION,
                ),
            )
        }
    }

    private fun locateNow() {
        viewLifecycleOwner.lifecycleScope.launch {
            binding.locateCityButton.isEnabled = false
            binding.locateCityButton.text = getString(R.string.friend_city_locating)
            val fix = LocationHelper.currentFix(requireContext())
            if (fix == null) {
                binding.locateCityButton.isEnabled = true
                binding.locateCityButton.text = getString(R.string.friend_city_locate)
                UgbTip.show(binding.root, R.string.friend_city_locate_failed)
                return@launch
            }
            // Prefer server reverse-geocode; fall back to Android Geocoder when map quota fails.
            val localCity = LocationHelper.reverseCity(requireContext(), fix.latitude, fix.longitude)
            viewModel.locateByGps(
                requireContext(),
                fix.latitude,
                fix.longitude,
                localCityFallback = localCity,
            )
            binding.locateCityButton.isEnabled = true
            binding.locateCityButton.text = getString(R.string.friend_city_locate)
        }
    }

    private fun openMbti() {
        WebViewActivity.start(
            requireContext(),
            "file:///android_asset/h5/mbti.html",
            getString(R.string.friend_banner_mbti),
        )
    }


    private fun setupAgeSlider() {
        val min = ge.mo.lin.common.util.AgeBounds.MIN.toFloat()
        val max = ge.mo.lin.common.util.AgeBounds.MAX.toFloat()
        binding.ageRangeSlider.valueFrom = min
        binding.ageRangeSlider.valueTo = max
        binding.ageRangeSlider.values = listOf(min, max)
        binding.ageRangeSlider.setLabelFormatter { getString(R.string.friend_age_value_format, it.toInt()) }
        binding.ageRangeSlider.addOnChangeListener { slider, _, fromUser ->
            val low = slider.values.first().toInt()
            val high = slider.values.last().toInt()
            binding.ageRangeLabel.text = getString(R.string.friend_age_range_format, low, high)
            // Keyboard and accessibility edits do not have a touch-stop callback.
            if (fromUser && !draggingAgeRange) viewModel.setAgeRange(low, high)
        }
        binding.ageRangeSlider.addOnSliderTouchListener(object : com.google.android.material.slider.RangeSlider.OnSliderTouchListener {
            override fun onStartTrackingTouch(slider: com.google.android.material.slider.RangeSlider) {
                draggingAgeRange = true
                binding.friendCoordinator.requestDisallowInterceptTouchEvent(true)
            }
            override fun onStopTrackingTouch(slider: com.google.android.material.slider.RangeSlider) {
                draggingAgeRange = false
                binding.friendCoordinator.requestDisallowInterceptTouchEvent(false)
                viewModel.setAgeRange(slider.values.first().toInt(), slider.values.last().toInt())
            }
        })
    }

    private fun bindAgeRange(state: FriendTabUiState) {
        if (draggingAgeRange) return
        val min = ge.mo.lin.common.util.AgeBounds.MIN
        val max = ge.mo.lin.common.util.AgeBounds.MAX
        val low = (state.minAge ?: min).coerceIn(min, max)
        val high = (state.maxAge ?: max).coerceIn(low, max)
        val values = listOf(low.toFloat(), high.toFloat())
        if (binding.ageRangeSlider.values != values) binding.ageRangeSlider.values = values
        binding.ageRangeLabel.text = getString(R.string.friend_age_range_format, low, high)
    }
    private fun bindFilterChips() {
        val state = viewModel.state.value
        bindChipRow(
            container = binding.genderChips,
            options = listOf(
                null to getString(R.string.friend_filter_gender_all),
                "女" to getString(R.string.friend_filter_gender_female),
                "男" to getString(R.string.friend_filter_gender_male),
            ),
            selectedKey = state.gender,
            onSelect = { viewModel.setGender(it) },
        )
        bindAgeRange(state)
        bindMenuChip(
            container = binding.zodiacChips,
            selected = state.zodiac,
            allLabel = getString(R.string.friend_filter_zodiac_all),
            options = ge.mo.lin.common.util.Zodiac.ALL_NAMES,
            onSelect = { viewModel.setZodiac(it) },
        )
        bindMenuChip(
            container = binding.voiceChips,
            selected = state.voiceType,
            allLabel = getString(R.string.friend_filter_voice_all),
            options = VOICE_TYPES,
            onSelect = { viewModel.setVoiceType(it) },
        )
    }

    /** 星座 / 声线：白底描边下拉；选中后珊瑚实心。 */
    private fun bindMenuChip(
        container: LinearLayout,
        selected: String?,
        allLabel: String,
        options: List<String>,
        onSelect: (String?) -> Unit,
    ) {
        container.removeAllViews()
        val label = selected?.takeIf { it.isNotBlank() } ?: allLabel
        val chipSelected = !selected.isNullOrBlank()
        val chip = TextView(requireContext()).apply {
            text = "$label  ▾"
            textSize = 13f
            setTextColor(
                if (chipSelected) 0xFFFFFFFF.toInt()
                else ContextCompat.getColor(requireContext(), R.color.friend_ink),
            )
            includeFontPadding = false
            background = ContextCompat.getDrawable(
                requireContext(),
                if (chipSelected) R.drawable.bg_friend_filter_choice_selected else R.drawable.bg_friend_filter_choice,
            )
            gravity = Gravity.CENTER
            maxLines = 1
            ellipsize = android.text.TextUtils.TruncateAt.END
            minHeight = dp(40)
            setPadding(dp(10), dp(8), dp(10), dp(8))
            layoutParams = LinearLayout.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT,
                ViewGroup.LayoutParams.WRAP_CONTENT,
            )
            setOnClickListener { anchor ->
                showFilterMenu(
                    anchor = anchor,
                    allLabel = allLabel,
                    options = options,
                    selected = selected,
                    onSelect = {
                        onSelect(it)
                        bindFilterChips()
                    },
                )
            }
        }
        container.addView(chip)
    }

    private fun dismissFilterPopup() {
        filterPopup?.dismiss()
        filterPopup = null
    }

    private fun showFilterMenu(
        anchor: View,
        allLabel: String,
        options: List<String>,
        selected: String?,
        onSelect: (String?) -> Unit,
    ) {
        dismissFilterPopup()
        val labels = buildList {
            add(allLabel)
            addAll(options)
        }
        val adapter = object : ArrayAdapter<String>(
            requireContext(),
            R.layout.item_friend_filter_menu,
            R.id.menuLabel,
            labels,
        ) {
            override fun getView(position: Int, convertView: View?, parent: ViewGroup): View {
                val view = super.getView(position, convertView, parent) as TextView
                val value = if (position == 0) null else labels[position]
                val isSelected = value == selected || (value == null && selected.isNullOrBlank())
                view.setTextColor(
                    ContextCompat.getColor(
                        requireContext(),
                        if (isSelected) R.color.friend_accent_soft else R.color.friend_ink,
                    ),
                )
                view.setTypeface(null, if (isSelected) android.graphics.Typeface.BOLD else android.graphics.Typeface.NORMAL)
                // 必须用圆角 drawable；setBackgroundColor 会抹掉圆角。
                view.background = ContextCompat.getDrawable(
                    requireContext(),
                    if (isSelected) {
                        R.drawable.bg_friend_filter_menu_item_selected
                    } else {
                        R.drawable.bg_friend_filter_menu_item
                    },
                )
                return view
            }
        }
        val loc = IntArray(2)
        anchor.getLocationOnScreen(loc)
        val screenH = resources.displayMetrics.heightPixels
        val spaceBelow = (screenH - loc[1] - anchor.height - dp(24)).coerceAtLeast(dp(120))
        val rowH = dp(44)
        val contentH = labels.size * rowH + dp(16)
        // 限制高度贴在按钮下方展开，避免 WRAP_CONTENT 过高被系统翻到屏幕另一头。
        val menuH = min(contentH, min(spaceBelow, (screenH * 0.45f).toInt()))
        val popup = ListPopupWindow(requireContext()).apply {
            setAdapter(adapter)
            anchorView = anchor
            isModal = true
            width = min(anchor.width.coerceAtLeast(dp(168)), (resources.displayMetrics.widthPixels * 0.72f).toInt())
            height = menuH
            setBackgroundDrawable(
                ContextCompat.getDrawable(requireContext(), R.drawable.bg_friend_filter_menu),
            )
            verticalOffset = dp(4)
            setOnItemClickListener { _, _, position, _ ->
                onSelect(if (position == 0) null else labels[position])
                dismiss()
            }
            setOnDismissListener { if (filterPopup === this) filterPopup = null }
        }
        filterPopup = popup
        popup.show()
        popup.listView?.apply {
            divider = null
            dividerHeight = 0
            setPadding(dp(6), dp(6), dp(6), dp(6))
            clipToPadding = false
            isVerticalScrollBarEnabled = false
            isHorizontalScrollBarEnabled = false
            overScrollMode = View.OVER_SCROLL_IF_CONTENT_SCROLLS
            // 打开时滚到当前选中项，但仍从按钮正下方弹出。
            val selectedIndex = when {
                selected.isNullOrBlank() -> 0
                else -> labels.indexOf(selected).coerceAtLeast(0)
            }
            if (selectedIndex > 0) setSelection(selectedIndex)
        }
    }

    private fun bindChipRow(
        container: LinearLayout,
        options: List<Pair<String?, String>>,
        selectedKey: String?,
        onSelect: (String?) -> Unit,
    ) {
        container.removeAllViews()
        options.forEachIndexed { index, (key, label) ->
            val selected = key == selectedKey
            val chip = TextView(requireContext()).apply {
                text = label
                textSize = 13f
                setTextColor(
                    if (selected) 0xFFFFFFFF.toInt()
                    else ContextCompat.getColor(requireContext(), R.color.friend_ink_muted),
                )
                includeFontPadding = false
                setTypeface(null, if (selected) android.graphics.Typeface.BOLD else android.graphics.Typeface.NORMAL)
                background = ContextCompat.getDrawable(
                    requireContext(),
                    if (selected) R.drawable.bg_friend_filter_choice_selected else R.drawable.bg_friend_segment_idle,
                )
                gravity = Gravity.CENTER
                maxLines = 1
                layoutParams = LinearLayout.LayoutParams(
                    0,
                    ViewGroup.LayoutParams.MATCH_PARENT,
                    1f,
                ).apply {
                    if (index < options.lastIndex) marginEnd = dp(2)
                }
                setOnClickListener {
                    onSelect(key)
                    bindFilterChips()
                }
            }
            container.addView(chip)
        }
    }

    private fun render(state: FriendTabUiState) = with(binding) {
        bindAgeRange(state)
        if (searchInput.text?.toString() != state.keyword && !searchInput.isFocused) {
            searchInput.setText(state.keyword)
        }
        if (state.city.isBlank()) {
            citySelector.text = getString(R.string.friend_city_pick_hint)
            citySelector.setTextColor(ContextCompat.getColor(requireContext(), R.color.friend_ink_hint))
        } else {
            citySelector.text = getString(R.string.friend_city_selected_fmt, state.city)
            citySelector.setTextColor(ContextCompat.getColor(requireContext(), R.color.friend_ink))
        }
        locateCityButton.isEnabled = !state.locating
        // 首屏已容下全部结果时没有「下一批」可取，直接禁用而不是跳到空第 2 页。
        shuffleBatchButton.isEnabled = DiscoverShufflePolicy.canShuffle(
            page = state.page,
            hasMore = state.hasMore,
            total = state.total,
            pageSize = FriendTabViewModel.PAGE_SIZE,
        )
        locateCityButton.text = getString(
            if (state.locating) R.string.friend_city_locating else R.string.friend_city_locate,
        )
        state.locateMessage?.let { city ->
            UgbTip.show(root, getString(R.string.friend_city_locate_ok_fmt, city))
            viewModel.clearLocateMessage()
        }
        resultSummary.text = if (state.initialized) {
            getString(
                R.string.friend_user_count_fmt_text,
                ge.mo.lin.common.prefs.NumberDisplay.format(state.total),
            )
        } else {
            ""
        }
        userError.visibility = if (state.error == null) View.GONE else View.VISIBLE
        userError.text = state.error?.let { getString(R.string.mine_profile_retry, it) }.orEmpty()
        // 空态只由「已初始化 + 无结果」决定，不再看 loading。
        //
        // 原来带上 !state.loading：每次点搜索 loadPage 都会把 loading 置 true，
        // showEmpty 瞬间变 false，于是「空态」先翻成「筛选面板 + 结果区」，结果回来
        // 又翻回空态 —— 无结果的关键词反复搜索就是点一次闪一次。
        // 现在搜索中沿用上一次布局（上次是空态就还是空态），结果回来再一次性切换，
        // 与微信/QQ 的搜索行为一致：同一条件重复搜索界面不动。
        val showEmpty =
            state.initialized && state.users.isEmpty() && state.error == null
        userEmpty.visibility = if (showEmpty) View.VISIBLE else View.GONE
        // 空态紧贴搜索栏下方；隐藏筛选与结果区，避免把空态挤出可视区
        filterPanel.visibility = if (showEmpty) View.GONE else View.VISIBLE
        resultHeader.visibility = if (showEmpty) View.GONE else View.VISIBLE
        if (showEmpty) {
            userList.visibility = View.GONE
            userCardStack.visibility = View.GONE
        } else {
            userList.visibility = if (cardMode) View.GONE else View.VISIBLE
            userCardStack.visibility = if (cardMode) View.VISIBLE else View.GONE
        }
        if (state.loading && state.users.isEmpty()) feedLoading?.setLoading(true)
        syncCardStack(state.users)
        userAdapter.submitList(state.users) {
            updatePresenceWatch()
            if (state.loading || viewModel.state.value.loading) {
                if (state.users.isNotEmpty()) feedLoading?.ready(state.users.map { it.id })
                return@submitList
            }
            val before = pullBeforeIds
            val updated = before != null && state.users.firstOrNull()?.id?.let { it !in before } == true
            feedLoading?.ready(state.users.map { it.id }, refreshing = before != null && state.error == null)
            if (before != null) {
                binding.feedRefresh.finishRefresh(state.error == null, updated)
                pullBeforeIds = null
            }
        }
    }

    override fun onDestroyView() {
        dismissFilterPopup()
        presenceIds.value = emptySet()
        binding.userCardStack.listener = null
        draggingAgeRange = false
        feedLoading?.dispose()
        feedLoading = null
        pullBeforeIds = null
        super.onDestroyView()
    }

    private fun dp(value: Int): Int =
        (value * resources.displayMetrics.density).toInt()

    private companion object {
        const val KEY_CARD_MODE = "friend_discover_card_mode"
        val VOICE_TYPES = ge.mo.lin.common.util.VoiceTypes.ALL
    }
}

private class FriendUserAdapter(
    private val onOpen: (DiscoverUserItem) -> Unit,
    private val onFollow: (DiscoverUserItem) -> Unit,
) : ListAdapter<DiscoverUserItem, FriendUserAdapter.Holder>(DIFF) {

    private var presence = emptyMap<String, Boolean>()

    class Holder(val binding: ItemFriendUserBinding) : RecyclerView.ViewHolder(binding.root) {
        var userId = ""
    }

    fun updatePresence(list: RecyclerView, statuses: Map<String, Boolean>) {
        presence = statuses
        list.children.forEach { child ->
            val holder = list.getChildViewHolder(child) as? Holder ?: return@forEach
            holder.binding.onlineDot.isVisible = presence[holder.userId] == true
        }
    }

    override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): Holder {
        val binding = ItemFriendUserBinding.inflate(LayoutInflater.from(parent.context), parent, false)
        return Holder(binding)
    }

    override fun onBindViewHolder(holder: Holder, position: Int) {
        val user = getItem(position)
        val binding = holder.binding
        val context = binding.root.context
        val uid = user.publicId?.takeIf { it.isNotBlank() } ?: user.id
        binding.root.setOnClickListener { onOpen(user) }
        ge.mo.lin.common.ui.CircularAvatar.load(binding.avatar, user.avatarUrl)
        holder.userId = user.id
        binding.onlineDot.isVisible = presence[user.id] == true
        binding.nickname.text = user.nickname.ifBlank { "用户${user.id}" }
        binding.bio.text = user.bio?.takeIf { it.isNotBlank() } ?: "这个人很懒，什么都没写"
        binding.publicId.text = context.getString(R.string.friend_user_id_fmt, uid)
        val copyId = View.OnClickListener {
            val cm = context.getSystemService(Context.CLIPBOARD_SERVICE) as ClipboardManager
            cm.setPrimaryClip(ClipData.newPlainText("ugb_uid", uid))
            UgbTip.show(binding.root, R.string.friend_user_id_copied)
        }
        binding.idChip.setOnClickListener(copyId)
        binding.copyId.setOnClickListener(copyId)
        val density = context.resources.displayMetrics.density
        binding.metaRow.removeAllViews()
        data class MetaTag(val label: String, val bg: Int, val color: Int)
        val tags = buildList {
            user.gender?.takeIf { it.isNotBlank() }?.let { g ->
                val normalized = when (g.trim().lowercase()) {
                    "female", "f", "2", "女", "女生" -> "女"
                    "male", "m", "1", "男", "男生" -> "男"
                    else -> g
                }
                when (normalized) {
                    "女" -> add(MetaTag("女", R.drawable.bg_friend_tag_female, R.color.friend_tag_female_text))
                    "男" -> add(MetaTag("男", R.drawable.bg_friend_tag_male, R.color.friend_tag_male_text))
                    else -> add(MetaTag(normalized, R.drawable.bg_friend_tag_city, R.color.friend_tag_city_text))
                }
            }
            user.age?.takeIf { it > 0 }?.let {
                add(MetaTag("${it}岁", R.drawable.bg_friend_tag_age, R.color.friend_tag_age_text))
            }
            user.city?.takeIf { it.isNotBlank() }?.let {
                add(MetaTag(it, R.drawable.bg_friend_tag_city, R.color.friend_tag_city_text))
            }
        }
        binding.metaRow.visibility = if (tags.isEmpty()) View.GONE else View.VISIBLE
        tags.forEachIndexed { index, meta ->
            val tag = TextView(context).apply {
                text = meta.label
                textSize = 11f
                setTextColor(ContextCompat.getColor(context, meta.color))
                includeFontPadding = false
                background = ContextCompat.getDrawable(context, meta.bg)
                gravity = Gravity.CENTER
                setPadding(
                    (8 * density).toInt(),
                    (3 * density).toInt(),
                    (8 * density).toInt(),
                    (3 * density).toInt(),
                )
                layoutParams = LinearLayout.LayoutParams(
                    ViewGroup.LayoutParams.WRAP_CONTENT,
                    ViewGroup.LayoutParams.WRAP_CONTENT,
                ).apply {
                    if (index > 0) marginStart = (6 * density).toInt()
                }
            }
            binding.metaRow.addView(tag)
        }
        val following = user.isFollowing
        binding.actionButton.text = context.getString(
            if (following) R.string.follow_action_done else R.string.follow_action,
        )
        binding.actionButton.setBackgroundResource(
            if (following) R.drawable.bg_friend_follow_done else R.drawable.bg_friend_follow,
        )
        binding.actionButton.setTextColor(
            if (following) {
                ContextCompat.getColor(context, R.color.friend_ink_muted)
            } else {
                0xFFFFFFFF.toInt()
            },
        )
        binding.actionButton.setOnClickListener { onFollow(user) }
    }

    private companion object {
        val DIFF = object : DiffUtil.ItemCallback<DiscoverUserItem>() {
            override fun areItemsTheSame(oldItem: DiscoverUserItem, newItem: DiscoverUserItem) =
                oldItem.id == newItem.id

            override fun areContentsTheSame(oldItem: DiscoverUserItem, newItem: DiscoverUserItem) =
                oldItem == newItem
        }
    }
}
