package ge.mo.lin

import android.app.Dialog
import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.content.IntentFilter
import android.graphics.Color
import android.graphics.drawable.ColorDrawable
import android.os.Bundle
import android.graphics.Outline
import android.view.Gravity
import android.view.LayoutInflater
import android.view.View
import android.view.ViewOutlineProvider
import android.view.Window
import android.widget.FrameLayout
import androidx.activity.OnBackPressedCallback
import androidx.activity.SystemBarStyle
import androidx.activity.enableEdgeToEdge
import androidx.core.content.ContextCompat
import androidx.fragment.app.Fragment
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.Lifecycle.State
import androidx.lifecycle.lifecycleScope
import androidx.lifecycle.repeatOnLifecycle
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import coil.load
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.network.SessionEvents
import ge.mo.lin.common.ui.MainTabChrome
import ge.mo.lin.common.widget.AcrylicBlurView
import ge.mo.lin.databinding.ActivityMainBinding
import ge.mo.lin.databinding.DialogExitConfirmBinding
import ge.mo.lin.feature.friend.FriendFragment
import ge.mo.lin.feature.main.DeveloperIntroDialog
import ge.mo.lin.feature.main.NewMineFragment
import ge.mo.lin.feature.main.ScrollToTop
import ge.mo.lin.feature.message.MessageFragment
import ge.mo.lin.feature.trend.TrendFragment
import ge.mo.lin.feature.main.VoiceRoomRecommendFragment
import ge.mo.lin.feature.login.LoginMainActivity
import ge.mo.lin.feature.login.PostLoginRouter
import ge.mo.lin.feature.mine.ProfileOnboardingActivity
import ge.mo.lin.feature.voiceroom.VoiceRoomSessionActivity
import ge.mo.lin.feature.voiceroom.VoiceRoomSessionCoordinator
import ge.mo.lin.feature.voiceroom.VoiceRoomSessionModule
import kotlinx.coroutines.launch
import kotlinx.coroutines.delay
import kotlinx.coroutines.Job

class MainActivity : BaseActivity<ActivityMainBinding>() {
    private var selectedTab = DEFAULT_TAB
    private var homeSecretTapCount = 0
    private var homeSecretTapAt = 0L
    private var exitDialog: Dialog? = null
    private var launchPortal: LaunchPortalView? = null
    private var launchPortalStartedAt = 0L
    private var portalRevealJob: Job? = null
    private var mainShellReady = false
    private var launchTabsPrepared = false
    private var launchPreloadJob: Job? = null
    private val tabTransition = ge.mo.lin.common.ui.TabContentTransition()
    private var pendingTab: Int? = null
    private var devIntroReceiverRegistered = false
    private val showDevIntroReceiver = object : BroadcastReceiver() {
        override fun onReceive(context: Context?, intent: Intent?) {
            if (intent?.action != ACTION_SHOW_DEV_INTRO) return
            binding.root.post {
                DeveloperIntroDialog.show(this@MainActivity, binding.bottomTabs.tabAnchor(TAB_VOICE))
            }
        }
    }

    // 主壳自行处理安全区：悬浮胶囊底栏，底边距 = 导航 inset + 空隙。
    override val fitsSystemWindowInsets = false
    override val contentEnterMotion = false

    override fun inflateBinding(inflater: LayoutInflater): ActivityMainBinding = ActivityMainBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        // 主壳自行 enableEdgeToEdge（见 applyEdgeToEdge），避免 Base 再套一层。
        super.onCreate(savedInstanceState)
        // The starting window has the same logo as Splash; it is only a bridge
        // until our real content/portal owns the frame, never a permanent logo.
        window.setBackgroundDrawable(ColorDrawable(LaunchPortalView.BACKGROUND))
        if (savedInstanceState == null && intent.getBooleanExtra(LaunchPortalView.EXTRA_REVEAL, false)) {
            beginLaunchPortal()
        }
        if (!NetworkModule.sessions.hasSession) {
            goLogin()
            return
        }
        // 未完成引导：不初始化五 Tab（含进程恢复直接拉起 Main）
        if (!NetworkModule.sessions.onboardingCompleted) {
            PostLoginRouter.launchClearTask(this, ProfileOnboardingActivity::class.java)
            return
        }
        // 本地曾完成也必须等服务端确认，避免脏缓存误进首页
        binding.root.visibility = android.view.View.INVISIBLE
        lifecycleScope.launch {
            val me = runCatching { NetworkModule.api.currentUser() }.getOrNull()
            if (me != null) {
                NetworkModule.sessions.onboardingCompleted = me.onboardingCompleted
                ge.mo.lin.common.media.ImageWarmup.rememberProfile(
                    this@MainActivity,
                    me.avatarUrl,
                    me.backgroundUrl,
                )
                ge.mo.lin.common.media.ImageWarmup.prefetch(
                    this@MainActivity,
                    me.avatarUrl,
                    me.backgroundUrl,
                )
                if (!me.onboardingCompleted) {
                    PostLoginRouter.launchClearTask(
                        this@MainActivity,
                        ProfileOnboardingActivity::class.java,
                    )
                    return@launch
                }
            } else if (!NetworkModule.sessions.onboardingCompleted) {
                PostLoginRouter.launchClearTask(
                    this@MainActivity,
                    ProfileOnboardingActivity::class.java,
                )
                return@launch
            }
            binding.root.visibility = android.view.View.VISIBLE
            setupMainShell(savedInstanceState)
            mainShellReady = true
            revealLaunchPortalWhenReady()
        }
    }

    private fun beginLaunchPortal() {
        if (launchPortal != null || isFinishing || isDestroyed) return
        val epoch = intent.getLongExtra(LaunchPortalView.EXTRA_EPOCH, android.os.SystemClock.uptimeMillis())
        val portal = LaunchPortalView(this, epoch)
        launchPortal = portal
        addContentView(portal, android.view.ViewGroup.LayoutParams(-1, -1))
        if (mainShellReady) preloadLaunchTabs()
        // Keep the brand surface until the real shell has a measured frame.
        portal.postOnAnimation {
            if (launchPortal !== portal || isFinishing || isDestroyed) return@postOnAnimation
            launchPortalStartedAt = android.os.SystemClock.uptimeMillis()
            revealLaunchPortalWhenReady()
        }
    }

    private fun revealLaunchPortalWhenReady() {
        val portal = launchPortal ?: return
        if (!mainShellReady || launchPortalStartedAt == 0L || portalRevealJob?.isActive == true) return
        portalRevealJob = lifecycleScope.launch {
            // Finish only the actual text entrance. Background tab requests never gate this transition.
            val entranceRemaining = portal.entranceRemainingMillis
            if (entranceRemaining > 0L) delay(entranceRemaining)
            if (launchPortal !== portal) return@launch
            val startReveal = revealFrame@{
                if (launchPortal !== portal || !mainShellReady || isFinishing || isDestroyed) return@revealFrame
                portal.reveal {
                    // Keep live content opaque beneath the dissolving illustration.
                    binding.root.translationY = 6f * resources.displayMetrics.density
                    binding.root.animate().translationY(0f).setDuration(1000)
                        .setInterpolator(android.view.animation.PathInterpolator(.4f, 0f, .2f, 1f)).start()
                }
                launchPortal = null
                launchPortalStartedAt = 0L
                intent.removeExtra(LaunchPortalView.EXTRA_REVEAL)
                intent.removeExtra(LaunchPortalView.EXTRA_EPOCH)
            }
            if (android.os.Build.VERSION.SDK_INT >= 29 && binding.root.isHardwareAccelerated) {
                // Start after the first real shell frame reaches the renderer, not before its heavy draw.
                binding.root.viewTreeObserver.registerFrameCommitCallback { binding.root.post { startReveal() } }
                binding.root.invalidate()
            } else {
                binding.root.postOnAnimation { binding.root.post { startReveal() } }
            }
        }
    }

    private fun setupMainShell(savedInstanceState: Bundle?) {
        ViewCompat.setOnApplyWindowInsetsListener(binding.main) { _, insets ->
            val bars = insets.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout())
            val barH = MainTabChrome.tabBarPx(binding.bottomBarContainer)
            val hMargin = MainTabChrome.horizontalMarginPx(binding.bottomBarContainer)
            val bottomGap = MainTabChrome.bottomGapPx(binding.bottomBarContainer) + bars.bottom
            val lp = binding.bottomBarContainer.layoutParams as android.view.ViewGroup.MarginLayoutParams
            var changed = false
            if (lp.height != barH) {
                lp.height = barH
                changed = true
            }
            if (lp.bottomMargin != bottomGap) {
                lp.bottomMargin = bottomGap
                changed = true
            }
            if (lp.marginStart != hMargin || lp.marginEnd != hMargin) {
                lp.marginStart = hMargin
                lp.marginEnd = hMargin
                changed = true
            }
            if (changed) binding.bottomBarContainer.layoutParams = lp
            binding.bottomBarContainer.setBackgroundColor(Color.TRANSPARENT)
            binding.bottomBarContainer.setPadding(0, 0, 0, 0)
            binding.bottomTabs.layoutParams = FrameLayout.LayoutParams(
                FrameLayout.LayoutParams.MATCH_PARENT,
                FrameLayout.LayoutParams.MATCH_PARENT,
            )
            applyFloatingTabOutline()
            window.navigationBarColor = Color.TRANSPARENT
            if (android.os.Build.VERSION.SDK_INT >= android.os.Build.VERSION_CODES.Q) {
                window.isNavigationBarContrastEnforced = false
            }
            insets
        }
        ViewCompat.requestApplyInsets(binding.main)
        applyFloatingTabOutline()
        binding.bottomBarBackground.setupWith(
            target = binding.tabContent,
            overlay = AcrylicBlurView.DEFAULT_OVERLAY,
            radiusDp = 36f,
            downsample = 4f,
        )
        selectedTab = savedInstanceState?.getInt(STATE_SELECTED_TAB)
            ?: intent.getIntExtra(EXTRA_SELECTED_TAB, DEFAULT_TAB).takeIf { it in TAB_RANGE }
            ?: DEFAULT_TAB
        binding.bottomTabs.setOnTabInteractionListener(::onTabInteraction)
        registerDevIntroReceiver()
        binding.bottomTabs.select(selectedTab, notify = false)
        showTab(selectedTab)
        if (launchPortal != null) preloadLaunchTabs()
        applyTrendSubtabExtra(intent)
        onBackPressedDispatcher.addCallback(this, object : OnBackPressedCallback(true) {
            override fun handleOnBackPressed() {
                showExitConfirm()
            }
        })
        lifecycleScope.launch {
            repeatOnLifecycle(Lifecycle.State.STARTED) {
                if (!NetworkModule.sessions.hasSession) {
                    goLogin()
                    return@repeatOnLifecycle
                }
                SessionEvents.expired.collect { event ->
                    if (NetworkModule.sessions.shouldHandleExpiry(event)) goLogin()
                }
            }
        }
        // 「回到房间」悬浮条跟随全局房间会话：每次回到主壳及最小化 / 回房 / 关闭时刷新（#22）。
        lifecycleScope.launch {
            repeatOnLifecycle(Lifecycle.State.STARTED) {
                VoiceRoomSessionModule.coordinator(this@MainActivity).minimizedRoom
                    .collect { loadGlobalMiniEntry() }
            }
        }
    }

    /** 悬浮胶囊：半高圆角裁切亚克力层。 */
    private fun applyFloatingTabOutline() {
        val bar = binding.bottomBarContainer
        bar.clipToOutline = true
        bar.outlineProvider = object : ViewOutlineProvider() {
            override fun getOutline(view: View, outline: Outline) {
                val r = view.height / 2f
                if (view.width <= 0 || view.height <= 0 || r <= 0f) {
                    outline.setEmpty()
                } else {
                    outline.setRoundRect(0, 0, view.width, view.height, r)
                }
            }
        }
        bar.invalidateOutline()
    }

    private fun preloadLaunchTabs() {
        if (launchPreloadJob?.isActive == true || launchTabsPrepared) return
        launchPreloadJob = lifecycleScope.launch {
            val manager = supportFragmentManager
            // Warm the default/home-adjacent tabs first; farther tabs after a short idle
            // so cold-start first paint stays light without changing tab behavior.
            val order = (TAB_FRIEND..TAB_MESSAGE).sortedBy { index ->
                when (index) {
                    selectedTab -> 0
                    selectedTab - 1, selectedTab + 1 -> 1
                    else -> 2
                }
            }
            for (index in order) {
                delay(if (index == selectedTab || index == selectedTab - 1 || index == selectedTab + 1) 40 else 120)
                if (isFinishing || isDestroyed || manager.isStateSaved) return@launch
                if (manager.findFragmentByTag(tag(index)) != null) continue
                val fragment = createTab(index)
                manager.beginTransaction().setReorderingAllowed(true)
                    .add(R.id.tabContent, fragment, tag(index)).hide(fragment)
                    .setMaxLifecycle(fragment, State.STARTED).commitNow()
            }
            launchTabsPrepared = true
        }
    }

    private fun goLogin() {
        ge.mo.lin.common.location.RegionSession.clear(this)
        startActivity(
            Intent(this, LoginMainActivity::class.java)
                .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK or Intent.FLAG_ACTIVITY_CLEAR_TASK),
        )
        finish()
    }

    override fun applyEdgeToEdge() {
        enableEdgeToEdge(
            statusBarStyle = SystemBarStyle.light(Color.TRANSPARENT, Color.TRANSPARENT),
            navigationBarStyle = SystemBarStyle.light(Color.TRANSPARENT, Color.TRANSPARENT),
        )
        if (android.os.Build.VERSION.SDK_INT >= android.os.Build.VERSION_CODES.Q) {
            window.isNavigationBarContrastEnforced = false
            window.isStatusBarContrastEnforced = false
        }
        window.navigationBarColor = Color.TRANSPARENT
        window.statusBarColor = Color.TRANSPARENT
    }

    /**
     * CUCU VoiceRoomMiniEntry：主壳全局悬浮，各 Tab 可见，可自由拖动。
     * 优先展示 [VoiceRoomSessionCoordinator] 里「已最小化、仍在房内」的会话（房间名 + 麦克风状态，#22）；
     * 没有最小化会话时才回落到服务端最近访问记录。
     */
    private fun loadGlobalMiniEntry() {
        val minimized = VoiceRoomSessionModule.coordinator(this).minimizedRoom.value
        if (minimized != null) {
            bindMiniEntry(
                roomId = minimized.roomId,
                title = minimized.title,
                coverUrl = minimized.coverUrl,
                category = minimized.category,
                hint = getString(
                    when (minimized.mic) {
                        VoiceRoomSessionCoordinator.MicState.ON -> R.string.voice_room_mini_mic_on
                        VoiceRoomSessionCoordinator.MicState.MUTED -> R.string.voice_room_mini_mic_muted
                        VoiceRoomSessionCoordinator.MicState.OFF_SEAT -> R.string.voice_room_mini_listening
                    },
                ),
                onClose = { VoiceRoomSessionModule.exitAsync(closeIfRejected = true) },
            )
            return
        }
        lifecycleScope.launch {
            runCatching { ge.mo.lin.common.network.NetworkModule.api.lastRoomVisit() }
                .onSuccess { result ->
                    // 请求期间用户可能刚最小化了一个房间：以全局会话为准。
                    if (VoiceRoomSessionModule.coordinator(this@MainActivity).minimizedRoom.value != null) {
                        return@onSuccess
                    }
                    val room = result.data.room
                    if (room == null) {
                        binding.globalLastRoomBar.root.visibility = android.view.View.GONE
                        return@onSuccess
                    }
                    bindMiniEntry(
                        roomId = room.roomId,
                        title = room.title,
                        coverUrl = room.coverUrl,
                        category = null,
                        hint = getString(R.string.home_back_to_room),
                        onClose = {
                            lifecycleScope.launch {
                                // 房主 leave 会被拒，需改走 close，否则房间一直 OPEN。
                                val leave = runCatching {
                                    ge.mo.lin.common.network.NetworkModule.api.partyLeave(room.roomId)
                                }
                                if (leave.isFailure) {
                                    runCatching {
                                        ge.mo.lin.common.network.NetworkModule.api.partyClose(room.roomId)
                                    }
                                }
                            }
                        },
                    )
                }
                .onFailure {
                    if (VoiceRoomSessionModule.coordinator(this@MainActivity).minimizedRoom.value == null) {
                        binding.globalLastRoomBar.root.visibility = android.view.View.GONE
                    }
                }
        }
    }

    private fun bindMiniEntry(
        roomId: String,
        title: String,
        coverUrl: String?,
        category: String?,
        hint: String,
        onClose: () -> Unit,
    ) {
        val bar = binding.globalLastRoomBar
        bar.root.visibility = android.view.View.VISIBLE
        bar.lastRoomTitle.text = title
        bar.lastRoomHint.text = hint
        bar.lastRoomCover.load(ge.mo.lin.common.config.MediaUrl.resolve(coverUrl)) {
            placeholder(R.drawable.bg_mine_avatar)
            error(R.drawable.bg_mine_avatar)
        }
        bar.lastRoomCover.outlineProvider = object : android.view.ViewOutlineProvider() {
            override fun getOutline(v: android.view.View, outline: android.graphics.Outline) {
                outline.setOval(0, 0, v.width, v.height)
            }
        }
        bar.lastRoomCover.clipToOutline = true
        enableMiniEntryDrag(bar.root)
        bar.root.setOnClickListener {
            startActivity(
                Intent(this@MainActivity, VoiceRoomSessionActivity::class.java)
                    .putExtra(VoiceRoomSessionActivity.EXTRA_ROOM_ID, roomId)
                    .putExtra(VoiceRoomSessionActivity.EXTRA_ROOM_TITLE, title)
                    .putExtra(VoiceRoomSessionActivity.EXTRA_ROOM_COVER, coverUrl.orEmpty())
                    .apply { if (category != null) putExtra(VoiceRoomSessionActivity.EXTRA_ROOM_CATEGORY, category) },
            )
        }
        bar.lastRoomClose.setOnClickListener {
            bar.root.visibility = android.view.View.GONE
            onClose()
        }
    }

    /** 回到房间悬浮条：按住拖动，松手保留位置；短按仍进房。 */
    private fun enableMiniEntryDrag(target: android.view.View) {
        if (target.getTag(R.id.globalLastRoomBar) == true) return
        target.setTag(R.id.globalLastRoomBar, true)
        var downRawX = 0f
        var downRawY = 0f
        var startTx = 0f
        var startTy = 0f
        var dragging = false
        val touchSlop = android.view.ViewConfiguration.get(this).scaledTouchSlop
        target.setOnTouchListener { v, event ->
            val parent = v.parent as? android.view.ViewGroup ?: return@setOnTouchListener false
            when (event.actionMasked) {
                android.view.MotionEvent.ACTION_DOWN -> {
                    downRawX = event.rawX
                    downRawY = event.rawY
                    startTx = v.translationX
                    startTy = v.translationY
                    dragging = false
                    false
                }
                android.view.MotionEvent.ACTION_MOVE -> {
                    val dx = event.rawX - downRawX
                    val dy = event.rawY - downRawY
                    if (!dragging && (kotlin.math.abs(dx) > touchSlop || kotlin.math.abs(dy) > touchSlop)) {
                        dragging = true
                    }
                    if (!dragging) return@setOnTouchListener false
                    val minTx = -v.left.toFloat()
                    val maxTx = (parent.width - v.right).toFloat()
                    val minTy = -v.top.toFloat()
                    val maxTy = (parent.height - v.bottom).toFloat()
                    v.translationX = (startTx + dx).coerceIn(minTx, maxTx)
                    v.translationY = (startTy + dy).coerceIn(minTy, maxTy)
                    true
                }
                android.view.MotionEvent.ACTION_UP, android.view.MotionEvent.ACTION_CANCEL -> {
                    val was = dragging
                    dragging = false
                    was
                }
                else -> false
            }
        }
    }

    private fun showExitConfirm() {
        if (exitDialog?.isShowing == true) return
        val dialog = Dialog(this)
        dialog.requestWindowFeature(Window.FEATURE_NO_TITLE)
        val content = DialogExitConfirmBinding.inflate(layoutInflater)
        dialog.setContentView(content.root)
        dialog.window?.setBackgroundDrawable(ColorDrawable(Color.TRANSPARENT))
        dialog.window?.setLayout(
            (resources.displayMetrics.widthPixels * 0.78f).toInt(),
            android.view.ViewGroup.LayoutParams.WRAP_CONTENT,
        )
        content.leaveButton.setOnClickListener {
            dialog.dismiss()
            finishAffinity()
        }
        content.stayButton.setOnClickListener { dialog.dismiss() }
        dialog.setOnDismissListener { exitDialog = null }
        exitDialog = dialog
        dialog.show()
    }

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        setIntent(intent)
        if (intent.getBooleanExtra(LaunchPortalView.EXTRA_REVEAL, false)) {
            if (!NetworkModule.sessions.hasSession) { goLogin(); return }
            if (!NetworkModule.sessions.onboardingCompleted) {
                PostLoginRouter.launchClearTask(this, ProfileOnboardingActivity::class.java)
                return
            }
            beginLaunchPortal()
        }
        val tab = intent.getIntExtra(EXTRA_SELECTED_TAB, -1)
        if (tab in TAB_RANGE) {
            if (tab != selectedTab) {
                selectedTab = tab
                binding.bottomTabs.select(tab, notify = false)
                showTab(tab)
            }
            applyTrendSubtabExtra(intent)
        }
    }

    private fun applyTrendSubtabExtra(intent: Intent) {
        if (!intent.hasExtra(EXTRA_TREND_SUBTAB)) return
        val sub = intent.getIntExtra(EXTRA_TREND_SUBTAB, TREND_SUBTAB_FEED)
        val key = when (sub) {
            TREND_SUBTAB_FOLLOW -> TrendFragment.TAB_FOLLOW
            else -> TrendFragment.TAB_TREND
        }
        binding.root.post {
            (supportFragmentManager.findFragmentByTag(tag(TAB_TREND)) as? TrendFragment)
                ?.selectExternalTab(key)
        }
    }

    override fun onSaveInstanceState(outState: Bundle) {
        outState.putInt(STATE_SELECTED_TAB, selectedTab)
        super.onSaveInstanceState(outState)
    }

    override fun onDestroy() {
        unregisterDevIntroReceiver()
        tabTransition.settle()
        mainShellReady = false
        portalRevealJob?.cancel()
        portalRevealJob = null
        launchPortal = null
        super.onDestroy()
    }

    private fun registerDevIntroReceiver() {
        if (devIntroReceiverRegistered) return
        val filter = IntentFilter(ACTION_SHOW_DEV_INTRO)
        ContextCompat.registerReceiver(
            this,
            showDevIntroReceiver,
            filter,
            ContextCompat.RECEIVER_EXPORTED,
        )
        devIntroReceiverRegistered = true
    }

    private fun unregisterDevIntroReceiver() {
        if (!devIntroReceiverRegistered) return
        runCatching { unregisterReceiver(showDevIntroReceiver) }
        devIntroReceiverRegistered = false
    }

    fun updateMessageBadge(unreadCount: Int) {
        binding.bottomTabs.setBadge(TAB_MESSAGE, unreadCount)
    }

    fun updateMineBadge(notificationCount: Int) {
        binding.bottomTabs.setBadge(TAB_MINE, notificationCount)
    }

    /** 供子 Fragment / 运营位跳转：切换底栏并可选广场子 Tab。 */
    fun selectTab(index: Int, trendSubtab: Int? = null) {
        if (index !in TAB_RANGE) return
        if (index != selectedTab) {
            selectedTab = index
            binding.bottomTabs.select(index, notify = false)
            showTab(index)
        }
        if (index == TAB_TREND && trendSubtab != null) {
            applyTrendSubtabExtra(
                Intent().putExtra(EXTRA_TREND_SUBTAB, trendSubtab),
            )
        }
    }

    private fun onTabInteraction(index: Int, reselected: Boolean) {
        // 首页图标连按 4 次打开开发者面板（避免与底栏横向 scrub 长按冲突）
        noteHomeSecretTaps(index)
        if (reselected) {
            (supportFragmentManager.findFragmentByTag(tag(index)) as? ScrollToTop)?.scrollToTop()
            return
        }
        selectedTab = index
        showTab(index)
    }

    private fun noteHomeSecretTaps(index: Int) {
        if (index != TAB_VOICE) {
            homeSecretTapCount = 0
            return
        }
        val now = android.os.SystemClock.uptimeMillis()
        // 与系统双击判定同源：ViewConfiguration.getDoubleTapTimeout()（默认 300ms）
        val maxGapMs = android.view.ViewConfiguration.getDoubleTapTimeout().toLong()
        homeSecretTapCount = if (now - homeSecretTapAt <= maxGapMs) homeSecretTapCount + 1 else 1
        homeSecretTapAt = now
        if (homeSecretTapCount < HOME_SECRET_TAP_REQUIRED) return
        homeSecretTapCount = 0
        android.util.Log.i("UgbDevIntro", "home-tab x4 tap → show developer card")
        DeveloperIntroDialog.show(this, binding.bottomTabs.tabAnchor(TAB_VOICE))
    }

    override fun onPostResume() {
        super.onPostResume()
        pendingTab?.let { pendingTab = null; if (mainShellReady) showTab(it) }
    }

    override fun onPause() {
        tabTransition.settle()
        super.onPause()
    }

    private fun showTab(index: Int) {
        val manager = supportFragmentManager
        if(manager.isStateSaved) { pendingTab = index; return }
        tabTransition.settle()
        val previous = manager.primaryNavigationFragment
        val target = manager.findFragmentByTag(tag(index)) ?: createTab(index)
        // Synchronous ownership prevents rapid taps creating duplicate fragments.
        manager.beginTransaction().apply {
            setReorderingAllowed(true)
            manager.fragments.filter { it.isAdded && it.id == R.id.tabContent }.forEach {
                if(it != target && it != previous) hide(it)
                if(it != target) setMaxLifecycle(it, State.STARTED)
            }
            if(target.isAdded) show(target) else add(R.id.tabContent,target,tag(index))
            setMaxLifecycle(target,State.RESUMED)
            setPrimaryNavigationFragment(target)
        }.commitNow()
        val targetView = target.view ?: return
        targetView.bringToFront()
        fun hideOutgoing() {
            if(manager.isDestroyed || manager.isStateSaved) { pendingTab = selectedTab; return }
            manager.beginTransaction().apply {
                manager.fragments.filter { it.isAdded && it.id == R.id.tabContent && it != target }.forEach { hide(it) }
            }.commitNow()
        }
        if(previous != null && previous != target && previous.view?.isShown == true) {
            tabTransition.enter(targetView, ::hideOutgoing)
        } else {
            targetView.alpha = 1f
            hideOutgoing()
        }
    }

    private fun createTab(index: Int): Fragment = when (index) {
        TAB_FRIEND -> FriendFragment()
        TAB_TREND -> TrendFragment()
        TAB_VOICE -> VoiceRoomRecommendFragment()
        TAB_MESSAGE -> MessageFragment()
        TAB_MINE -> NewMineFragment()
        else -> error("Unknown tab index: $index")
    }

    private fun tag(index: Int): String = "main-tab-$index"

    companion object {
        const val EXTRA_SELECTED_TAB = "tab_selected"
        const val EXTRA_TREND_SUBTAB = "trend_subtab"
        /** adb: `am broadcast -a ge.mo.lin.SHOW_DEV_INTRO -p ge.mo.lin` */
        const val ACTION_SHOW_DEV_INTRO = "ge.mo.lin.SHOW_DEV_INTRO"
        const val TAB_FRIEND = 0
        const val TAB_TREND = 1
        const val TAB_VOICE = 2
        const val TAB_MESSAGE = 3
        const val TAB_MINE = 4
        const val TREND_SUBTAB_FOLLOW = 0
        const val TREND_SUBTAB_FEED = 1
        private const val STATE_SELECTED_TAB = "selected_tab"
        private const val DEFAULT_TAB = TAB_VOICE
        private const val HOME_SECRET_TAP_REQUIRED = 4
        private val TAB_RANGE = TAB_FRIEND..TAB_MINE

        fun openTab(context: android.content.Context, tab: Int, trendSubtab: Int? = null) {
            val intent = Intent(context, MainActivity::class.java)
                .addFlags(Intent.FLAG_ACTIVITY_CLEAR_TOP or Intent.FLAG_ACTIVITY_SINGLE_TOP)
                .putExtra(EXTRA_SELECTED_TAB, tab)
            if (trendSubtab != null) {
                intent.putExtra(EXTRA_TREND_SUBTAB, trendSubtab)
            }
            context.startActivity(intent)
        }
    }
}
