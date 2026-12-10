package ge.mo.lin.feature.voiceroom

import android.content.ClipData
import android.content.ClipboardManager
import android.graphics.Color
import ge.mo.lin.common.security.protectSensitiveTouch
import android.os.Bundle
import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import android.view.WindowManager
import android.widget.ImageView
import android.widget.LinearLayout
import android.widget.TextView
import androidx.activity.OnBackPressedCallback
import androidx.activity.viewModels
import androidx.core.graphics.toColorInt
import androidx.core.view.ViewCompat
import androidx.core.view.WindowCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.isVisible
import androidx.core.view.updatePadding
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.lifecycleScope
import androidx.lifecycle.repeatOnLifecycle
import androidx.recyclerview.widget.GridLayoutManager
import androidx.recyclerview.widget.LinearLayoutManager
import androidx.recyclerview.widget.RecyclerView
import coil.load
import com.google.android.material.bottomsheet.BottomSheetDialog
import com.google.android.material.materialswitch.MaterialSwitch
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.data.PartyRoomRepository
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.GiftItem
import ge.mo.lin.common.network.PartyRoomEvent
import ge.mo.lin.common.network.PartySeatItem
import ge.mo.lin.common.network.PartySeatOccupant
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.databinding.ActivityVoiceRoomSessionBinding
import ge.mo.lin.feature.gift.GiftEffectPlayer
import ge.mo.lin.feature.gift.GiftPanelController
import ge.mo.lin.ui.common.UgbDialog
import kotlinx.coroutines.launch

/**
 * 语音房业务会话页：join 成功后渲染麦位网格、举手列表与上麦/下麦操作。
 * 麦位业务态数据源是 ugb-server；TUIKit 实时视图（音量/公屏/礼物）在凭据
 * 就绪后由 opener 叠加，本页不承载 RTC 视图。
 */
class VoiceRoomSessionActivity : BaseActivity<ActivityVoiceRoomSessionBinding>() {
    private var passwordDialog: UgbDialog? = null
    private val viewModel: VoiceRoomSessionViewModel by viewModels()
    private val roomId: String by lazy { intent.getStringExtra(EXTRA_ROOM_ID).orEmpty() }
    private val roomTitle: String by lazy {
        val raw = intent.getStringExtra(EXTRA_ROOM_TITLE).orEmpty()
        decodeRoomLabel(raw).ifBlank { getString(R.string.voice_room_default_title) }
    }
    private val roomCover: String by lazy { intent.getStringExtra(EXTRA_ROOM_COVER).orEmpty() }
    private val roomCategory: String by lazy { intent.getStringExtra(EXTRA_ROOM_CATEGORY).orEmpty() }
    private val seatViews = mutableListOf<SeatItemView>()
    private var hostSeatView: SeatItemView? = null
    private var bossSeatView: SeatItemView? = null
    private val chatAdapter = ChatAdapter()
    /** 发送公屏后等 feed 回灌时滚到最新；未回灌前保持 pending。 */
    private var pendingScrollChatToLatest = false
    private var appliedRoomBackgroundKey: String? = null
    private var enterBannerPlayed = false
    private val giftEffectPlayer by lazy { GiftEffectPlayer(this) }
    private val giftPanelController by lazy { GiftPanelController(this, this) }
    private val seenGiftFeedIds = LinkedHashSet<String>()
    private var giftFeedSeeded = false
    private var giftBalanceCollectJob: kotlinx.coroutines.Job? = null
    private var roomFavorited = false
    private var favoriteBusy = false

    /** 背景图铺满全屏；顶栏用 statusBarSpace 避让，底栏自行垫导航 inset。 */
    override val fitsSystemWindowInsets = false
    override val edgeToEdgeLightBars = false

    override fun inflateBinding(inflater: LayoutInflater) = ActivityVoiceRoomSessionBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { _, insets ->
            val bars = insets.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout())
            val density = resources.displayMetrics.density
            val statusFallback = run {
                val id = resources.getIdentifier("status_bar_height", "dimen", "android")
                if (id > 0) resources.getDimensionPixelSize(id) else (32 * density).toInt()
            }
            val topInset = maxOf(bars.top, statusFallback)
            val topGap = topInset + (8 * density).toInt()
            val lp = binding.statusBarSpace.layoutParams
            if (lp.height != topGap) {
                lp.height = topGap
                binding.statusBarSpace.layoutParams = lp
            }
            val navFallback = run {
                val id = resources.getIdentifier("navigation_bar_height", "dimen", "android")
                if (id > 0) resources.getDimensionPixelSize(id) else (24 * density).toInt()
            }
            val bottomInset = maxOf(bars.bottom, if (bars.bottom == 0) navFallback / 2 else 0)
            binding.roomBottomDock.setPadding(
                binding.roomBottomDock.paddingLeft,
                binding.roomBottomDock.paddingTop,
                binding.roomBottomDock.paddingRight,
                bottomInset + (8 * density).toInt(),
            )
            insets
        }
        binding.root.post { ViewCompat.requestApplyInsets(binding.root) }
        ViewCompat.requestApplyInsets(binding.root)
        binding.roomTitle.text = roomTitle
        binding.roomId.text = getString(R.string.voice_room_id_short, roomId)
        applyRoomBackground(roomCover)
        binding.backButton.setOnClickListener { showQuitRoomConfirmDialog() }
        onBackPressedDispatcher.addCallback(
            this,
            object : OnBackPressedCallback(true) {
                override fun handleOnBackPressed() = showQuitRoomConfirmDialog()
            },
        )
        // 建房/搜索/浮条进房都走本页，统一记最近访问，避免只从推荐列表进房才有「回到房间」。
        if (roomId.isNotBlank()) {
            lifecycleScope.launch {
                runCatching {
                    ge.mo.lin.common.network.NetworkModule.api.recordRoomVisit(
                        ge.mo.lin.common.network.RoomVisitRequest(roomId),
                    )
                }
            }
        }
        binding.favoriteButton.setOnClickListener {
            if (favoriteBusy) return@setOnClickListener
            favoriteBusy = true
            lifecycleScope.launch {
                val next = !roomFavorited
                runCatching {
                    if (next) PartyRoomRepository().addFavorite(roomId)
                    else PartyRoomRepository().removeFavorite(roomId)
                }.onSuccess {
                    bindFavoriteButton(next)
                    UgbTip.show(
                        binding.root,
                        if (next) R.string.room_favorite_on else R.string.room_favorite_off,
                    )
                }.onFailure { err ->
                    UgbTip.show(binding.root, ApiErrorMapper.message(err))
                }
                favoriteBusy = false
            }
        }
        lifecycleScope.launch {
            runCatching { PartyRoomRepository().isFavorite(roomId) }
                .onSuccess { bindFavoriteButton(it) }
        }
        binding.floatChatBadge.isVisible = false
        refreshFloatChatBadge()
        binding.moreOnlineButton.setOnClickListener { showHeaderMorePanel() }
        binding.closeButton.setOnClickListener { showQuitRoomConfirmDialog() }
        binding.settingsButton.setOnClickListener { showBottomToolsPanel() }
        binding.emojiButton.setOnClickListener {
            binding.quickRowScroll.isVisible = !binding.quickRowScroll.isVisible
        }
        if (savedInstanceState == null) {
            populateQuickRow()
        }
        binding.inputEntry.setOnClickListener { showBarrageInput() }
        binding.giftButton.setOnClickListener { openGiftPanel() }
        binding.floatChatEntry.setOnClickListener {
            ge.mo.lin.MainActivity.openTab(this, ge.mo.lin.MainActivity.TAB_MESSAGE)
        }
        binding.seatActionButton.setOnClickListener { onSeatActionButtonClicked() }
        binding.retryButton.setOnClickListener { viewModel.retry() }
        binding.chatList.layoutManager = LinearLayoutManager(this).apply { stackFromEnd = true }
        binding.chatList.adapter = chatAdapter
        lifecycleScope.launch {
            repeatOnLifecycle(Lifecycle.State.STARTED) {
                launch { viewModel.state.collect(::render) }
                launch {
                    viewModel.events.collect { event ->
                        when (event) {
                            is VoiceRoomSessionEvent.Message ->
                                UgbTip.show(binding.root, event.text)
                            is VoiceRoomSessionEvent.Closed -> {
                                UgbTip.show(binding.root, event.text)
                                finish()
                            }
                            is VoiceRoomSessionEvent.GiftEffect ->
                                playRoomGiftEffect(
                                    giftCode = event.giftCode,
                                    animationUrl = event.animationUrl,
                                    giftName = event.giftName,
                                    recordNo = event.recordNo,
                                )
                        }
                    }
                }
                launch {
                    // 新消息到达时刷新角标；与消息 Tab 同源 conversations.unreadCount
                    ge.mo.lin.common.realtime.TimChatClient.inboundMessages.collect {
                        refreshFloatChatBadge()
                    }
                }
                launch {
                    while (true) {
                        kotlinx.coroutines.delay(15_000L)
                        refreshFloatChatBadge()
                    }
                }
            }
        }
        viewModel.start(roomId, roomTitle)
        // 从「回到房间」悬浮条或其它入口回到本房：收起态结束，悬浮条消失（#22）。
        viewModel.restoreFromMinimized()
    }

    /**
     * 最小化：保留房间会话，只收起本页并回到主壳，由主壳「回到房间」悬浮条再进入（#22）。
     * 以前访客走 moveTaskToBack 直接退到桌面，房主走 finish 会触发离房。
     */
    private fun minimizeRoom() {
        viewModel.minimize(roomTitle, roomCover, roomCategory)
        finish()
    }

    /**
     * 退出房间：主动退房、断麦、销毁「回到房间」悬浮胶囊，然后关闭页面。
     *
     * 以前这个按钮只调 finish()，退房靠 ViewModel.onCleared 兜底；
     * 而主壳的悬浮胶囊还会回落到服务端「最近访问」记录，
     * 于是退出后胶囊立刻又冒出来，看起来像没退成功。
     */
    private fun quitRoom() {
        viewModel.quitRoom { finish() }
    }

    override fun onResume() {
        super.onResume()
        refreshFloatChatBadge()
        // 从房间设置返回后刷新标题/公告/壁纸
        viewModel.refreshRoom()
    }

    /** 房间设置仅房主可进；普通人点入口直接 Tip，不进设置页。 */
    private fun openRoomSettingsIfOwner() {
        val ready = viewModel.state.value as? VoiceRoomSessionUiState.Ready
        if (ready == null || !isRoomOwner(ready)) {
            UgbTip.show(binding.root, R.string.voice_settings_not_owner)
            return
        }
        startActivity(
            android.content.Intent(this, VoiceRoomSettingsActivity::class.java)
                .putExtra(VoiceRoomSettingsActivity.EXTRA_ROOM_ID, roomId),
        )
    }

    private fun bindFavoriteButton(favorited: Boolean) {
        roomFavorited = favorited
        binding.favoriteButton.text = getString(
            if (favorited) R.string.room_favorite_done else R.string.room_favorite,
        )
        binding.favoriteButton.setBackgroundResource(
            if (favorited) R.drawable.bg_chat_room_collect_on else R.drawable.bg_chat_room_collect,
        )
        binding.favoriteButton.setTextColor(
            if (favorited) "#FFFFE08A".toColorInt() else Color.WHITE,
        )
    }

    private fun refreshFloatChatBadge() {
        lifecycleScope.launch {
            val unread = runCatching {
                ge.mo.lin.common.data.ConversationRepository()
                    .conversations()
                    .items
                    .sumOf { it.unreadCount.coerceAtLeast(0) }
            }.getOrDefault(-1)
            if (isFinishing || isDestroyed) return@launch
            if (unread < 0) return@launch
            val badge = binding.floatChatBadge
            if (unread <= 0) {
                badge.isVisible = false
                badge.text = ""
            } else {
                badge.isVisible = true
                badge.text = if (unread > 99) "99+" else unread.toString()
            }
        }
    }

    /**
     * 自己进房时播左侧进场条（对齐 CUCU LeftWelcomeEnterRoomPopup）。
     * 仅文字横幅，不播进场 SVGA。
     */
    private fun playSelfEnterBannerOnce(state: VoiceRoomSessionUiState.Ready) {
        if (enterBannerPlayed) return
        enterBannerPlayed = true
        binding.enterRoomSvga.isVisible = false
        val popup = binding.enterRoomPopup
        // 自己进场条用当前登录昵称，避免落到「我」或缺省文案。
        val nick = ge.mo.lin.common.network.NetworkModule.sessions.nickname
            .takeIf { it.isNotBlank() }
            ?: state.roomInfo?.owner?.nickname?.takeIf { it.isNotBlank() }
            ?: getString(R.string.room_headline_hall_self)
        popup.welcomeHintTxt.text = getString(R.string.room_enter_banner_fmt, nick)
        popup.root.isVisible = true
        popup.root.translationX = -popup.root.width.coerceAtLeast(1).toFloat()
        popup.root.alpha = 0f
        popup.root.post {
            val w = popup.root.width.coerceAtLeast((240 * resources.displayMetrics.density).toInt())
            popup.root.translationX = -w.toFloat()
            popup.root.animate()
                .translationX(0f)
                .alpha(1f)
                .setDuration(420L)
                .withEndAction {
                    popup.root.postDelayed({
                        popup.root.animate()
                            .translationX(-w.toFloat())
                            .alpha(0f)
                            .setDuration(360L)
                            .withEndAction { popup.root.isVisible = false }
                            .start()
                    }, 2200L)
                }
                .start()
        }
    }

    /** 房间封面铺底 + 暗色遮罩；无封面时用 AI 星野默认皮。 */
    private fun applyRoomBackground(coverUrl: String) {
        val key = coverUrl.trim()
        if (key == appliedRoomBackgroundKey) return
        appliedRoomBackgroundKey = key
        binding.roomBackground.isVisible = true
        binding.roomBackgroundScrim.isVisible = true
        if (key.isBlank()) {
            binding.roomBackground.setImageResource(R.drawable.bg_voice_room_starfield)
        } else {
            val resolved = ge.mo.lin.common.config.MediaUrl.resolve(key) ?: key
            val requestUrl = ge.mo.lin.common.ui.ProgressiveFeedImages.sizedPreviewUrl(resolved, 720)
            val w = resources.displayMetrics.widthPixels.coerceAtLeast(720)
            val h = resources.displayMetrics.heightPixels.coerceAtLeast(1280)
            binding.roomBackground.load(requestUrl) {
                size(w, h)
                memoryCacheKey("room-bg:$requestUrl")
                diskCacheKey("room-bg:$requestUrl")
                crossfade(binding.roomBackground.drawable == null)
                placeholder(R.drawable.bg_voice_room_starfield)
                error(R.drawable.bg_voice_room_starfield)
            }
        }
    }

    /** 快捷语行：点击即发送公屏弹幕（真实审计流）。 */
    private fun populateQuickRow() {
        val density = resources.displayMetrics.density
        val quickPhrases = resources.getStringArray(R.array.room_quick_phrases)
        binding.quickRow.removeAllViews()
        quickPhrases.forEach { phrase ->
            val pill = TextView(this).apply {
                text = phrase
                textSize = 12f
                setTextColor(0xFFFFFFFF.toInt())
                includeFontPadding = false
                background = androidx.core.content.ContextCompat.getDrawable(
                    this@VoiceRoomSessionActivity, R.drawable.bg_room_quick_pill,
                )
                setPadding((12 * density).toInt(), (6 * density).toInt(), (12 * density).toInt(), (6 * density).toInt())
                layoutParams = LinearLayout.LayoutParams(
                    ViewGroup.LayoutParams.WRAP_CONTENT, ViewGroup.LayoutParams.WRAP_CONTENT,
                ).apply { rightMargin = (8 * density).toInt() }
                setOnClickListener { sendBarrageAndFollow(phrase) }
            }
            binding.quickRow.addView(pill)
        }
    }

    /** 顶栏在线头像：麦上用户 + 房主，真实头像优先。 */
    private fun bindOnlineAvatars(state: VoiceRoomSessionUiState.Ready) {
        val density = resources.displayMetrics.density
        val size = (22 * density).toInt()
        val overlap = (-6 * density).toInt()
        val urls = linkedSetOf<String>()
        state.roomInfo?.owner?.avatarUrl?.takeIf { it.isNotBlank() }?.let { urls.add(it) }
        state.seats.mapNotNull { it.occupant?.avatarUrl?.takeIf(String::isNotBlank) }
            .forEach { urls.add(it) }
        // 麦位 + 顶栏头像一并预热，滚动/重进命中磁盘
        ge.mo.lin.common.media.ImageWarmup.prefetchAvatars(this, urls)
        binding.onlineRow.removeAllViews()
        val display = urls.take(5).toList()
        if (display.isEmpty()) {
            populateOnlinePlaceholders()
            return
        }
        display.forEachIndexed { index, url ->
            val av = ImageView(this).apply {
                layoutParams = LinearLayout.LayoutParams(size, size).apply {
                    if (index > 0) marginStart = overlap
                }
                ge.mo.lin.common.ui.CircularAvatar.load(this, url)
            }
            binding.onlineRow.addView(av)
        }
    }

    /** 顶栏在线头像占位（无真实头像时对齐 CUCU 视觉密度）。 */
    private fun populateOnlinePlaceholders() {
        val density = resources.displayMetrics.density
        val size = (22 * density).toInt()
        val overlap = (-6 * density).toInt()
        val placeholders = intArrayOf(
            R.drawable.ugb_avatar_host_woman,
            R.drawable.ugb_avatar_guest_man,
            R.drawable.ugb_avatar_host_woman,
        )
        binding.onlineRow.removeAllViews()
        placeholders.forEachIndexed { index, resId ->
            val av = ImageView(this).apply {
                layoutParams = LinearLayout.LayoutParams(size, size).apply {
                    if (index > 0) marginStart = overlap
                }
                ge.mo.lin.common.ui.CircularAvatar.force(this)
                setImageResource(resId)
            }
            binding.onlineRow.addView(av)
        }
    }

    private fun render(state: VoiceRoomSessionUiState) {
        val ready = state is VoiceRoomSessionUiState.Ready
        // 全站统一：主持+老板顶行 + 普通麦网格；分类仅作标签，不切换布局。
        binding.cpSeatsArea.isVisible = false
        binding.ownerArea.isVisible = false
        binding.hostBossRow.isVisible = ready
        binding.seatsGrid.isVisible = ready
        binding.chatList.isVisible = ready
        binding.retryButton.isVisible = state is VoiceRoomSessionUiState.Failed || state is VoiceRoomSessionUiState.PasswordRequired
        binding.retryButton.setText(if (state is VoiceRoomSessionUiState.PasswordRequired) R.string.voice_room_enter_password else R.string.voice_room_retry_action)
        binding.sessionProgress.isVisible = state is VoiceRoomSessionUiState.Entering
        binding.sessionStatus.isVisible = state !is VoiceRoomSessionUiState.Ready
        binding.statusOverlay.isVisible = !ready
        when (state) {
            is VoiceRoomSessionUiState.Entering -> {
                binding.sessionStatus.text = getString(R.string.voice_room_entering)
            }
            is VoiceRoomSessionUiState.Ready -> {
                bindRoomInfo(state)
                bindOnlineAvatars(state)
                bindSeats(state)
                bindSeatAction(state)
                bindHeadline(state)
                bindChatMessages(state.messages)
                consumeGiftFeed(state.messages)
                playSelfEnterBannerOnce(state)
            }
            is VoiceRoomSessionUiState.Unavailable -> {
                binding.sessionStatus.text = state.message
            }
            is VoiceRoomSessionUiState.Failed -> {
                binding.sessionStatus.text = getString(R.string.voice_room_enter_failed, state.message)
            }
            is VoiceRoomSessionUiState.PasswordRequired -> {
                binding.sessionStatus.text = state.message
                if (state.promptPending && passwordDialog == null) {
                    viewModel.consumePasswordPrompt()
                    showRoomPasswordDialog()
                }
            }
        }
    }

    private fun showRoomPasswordDialog() {
        val dialog = UgbDialog.Builder(this)
            .setTitle(R.string.voice_room_enter_password)
            .setInput(
                hint = getString(R.string.voice_room_password_hint),
                inputType = android.text.InputType.TYPE_CLASS_TEXT or android.text.InputType.TYPE_TEXT_VARIATION_PASSWORD,
            )
            .setNegativeButton(R.string.back)
            .setDismissOnButton(positive = false)
            .setPositiveButton(R.string.voice_room_join_action) { prompt ->
                val password = prompt.getInputText()
                if (password.isBlank()) {
                    UgbTip.show(binding.root, R.string.voice_room_password_hint)
                } else {
                    prompt.dismiss()
                    viewModel.submitPassword(password)
                }
            }
            .create()
        val window = dialog.asDialog()
        window.window?.addFlags(WindowManager.LayoutParams.FLAG_SECURE)
        val input = window.findViewById<android.widget.EditText>(R.id.dialogInput)
        input?.isSaveEnabled = false
        if (android.os.Build.VERSION.SDK_INT >= android.os.Build.VERSION_CODES.O) {
            input?.importantForAutofill = View.IMPORTANT_FOR_AUTOFILL_NO
        }
        window.setOnDismissListener {
            input?.text?.clear()
            passwordDialog = null
        }
        passwordDialog = dialog
        dialog.show()
    }

    override fun onDestroy() {
        passwordDialog?.dismiss()
        passwordDialog = null
        giftEffectPlayer.release()
        super.onDestroy()
    }

    /** 公告区；房主资料走标题点击，不再使用经典中心房主区。 */
    private fun bindRoomInfo(state: VoiceRoomSessionUiState.Ready) {
        val info = state.roomInfo
        val wallpaper = info?.wallpaperUrl?.takeIf(String::isNotBlank)
            ?: info?.coverUrl?.takeIf(String::isNotBlank)
        applyRoomBackground(wallpaper ?: roomCover)
        binding.ownerArea.isVisible = false
        val announcement = info?.announcement?.takeIf(String::isNotBlank)
        binding.announcementText.isVisible = !announcement.isNullOrBlank()
        binding.announcementText.text = announcement.orEmpty()
        binding.roomTitle.setOnClickListener {
            val owner = info?.owner ?: return@setOnClickListener
            showRoomUserProfileSheet(
                PartySeatOccupant(
                    id = owner.id,
                    nickname = owner.nickname,
                    avatarUrl = owner.avatarUrl,
                ),
                isOwner = false,
                seatState = VoiceRoomSeatState.ON,
                item = PartySeatItem(id = "owner", roomId = roomId, seatNo = 0),
            )
        }
    }

    /** 头条条：后端无真实头条竞价前一律隐藏，禁止静态横幅遮挡语聊房。 */
    private fun bindHeadline(state: VoiceRoomSessionUiState.Ready) {
        binding.headlineBar.isVisible = false
    }

    /** 公聊大厅：深色底栏半屏，跨厅消息列表 + 输入（当前为本地演示数据）。 */
    private fun showHeadlineHallSheet() {
        val sheet = BottomSheetDialog(this, R.style.Theme_Ugb_BottomSheet)
        val panel = layoutInflater.inflate(R.layout.dialog_headline_hall, null)
        val list = panel.findViewById<RecyclerView>(R.id.headlineHallList)
        val empty = panel.findViewById<View>(R.id.headlineHallEmpty)
        val input = panel.findViewById<android.widget.EditText>(R.id.headlineHallInput)
        val send = panel.findViewById<TextView>(R.id.headlineHallSend)
        panel.findViewById<View>(R.id.headlineHallClose).setOnClickListener { sheet.dismiss() }

        val messages = mutableListOf(
            HeadlineHallMessage("小月亮", "深夜电台", "有人一起听歌吗？"),
            HeadlineHallMessage("阿Ken", "王者开黑房", "缺一个辅助，速来"),
            HeadlineHallMessage("糖糖", "交友派对", "欢迎新人～"),
        )
        val adapter = HeadlineHallMessageAdapter(messages)
        list.layoutManager = LinearLayoutManager(this)
        list.adapter = adapter

        fun refreshEmpty() {
            val showEmpty = messages.isEmpty()
            empty.isVisible = showEmpty
            list.isVisible = !showEmpty
        }
        refreshEmpty()

        send.setOnClickListener {
            val text = input.text?.toString()?.trim().orEmpty()
            if (text.isEmpty()) return@setOnClickListener
            val roomLabel = roomTitle.ifBlank { getString(R.string.voice_room_default_title) }
            messages.add(HeadlineHallMessage(getString(R.string.room_headline_hall_self), roomLabel, text))
            adapter.notifyItemInserted(messages.lastIndex)
            list.scrollToPosition(messages.lastIndex)
            input.text?.clear()
            refreshEmpty()
            UgbTip.show(binding.root, R.string.room_headline_hall_mock_sent)
        }

        sheet.setContentView(panel)
        sheet.behavior.skipCollapsed = true
        sheet.setOnShowListener {
            val bottomSheet = sheet.findViewById<View>(com.google.android.material.R.id.design_bottom_sheet)
            bottomSheet?.layoutParams?.height = (resources.displayMetrics.heightPixels * 0.62f).toInt()
        }
        sheet.show()
    }

    private data class HeadlineHallMessage(
        val nickname: String,
        val roomName: String,
        val text: String,
    )

    private class HeadlineHallMessageAdapter(
        private val items: List<HeadlineHallMessage>,
    ) : RecyclerView.Adapter<HeadlineHallMessageAdapter.Holder>() {
        class Holder(view: View) : RecyclerView.ViewHolder(view) {
            val nickname: TextView = view.findViewById(R.id.hallMsgNickname)
            val room: TextView = view.findViewById(R.id.hallMsgRoom)
            val content: TextView = view.findViewById(R.id.hallMsgContent)
        }

        override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): Holder {
            val view = LayoutInflater.from(parent.context).inflate(R.layout.item_headline_hall_message, parent, false)
            return Holder(view)
        }

        override fun getItemCount(): Int = items.size

        override fun onBindViewHolder(holder: Holder, position: Int) {
            val item = items[position]
            holder.nickname.text = item.nickname
            holder.room.text = item.roomName
            holder.content.text = item.text
        }
    }

    private fun bindSeats(state: VoiceRoomSessionUiState.Ready) {
        ensureSeatViews()
        // API 未返回席位时仍渲染 8 个空麦，对齐 CUCU 占位视觉。
        val seats = if (state.seats.isEmpty()) {
            (1..SEAT_COUNT).map { no ->
                PartySeatItem(id = "local-$no", roomId = roomId, seatNo = no)
            }
        } else {
            state.seats
        }
        val byNo = seats.associateBy { it.seatNo }
        val hostItem = byNo[1] ?: PartySeatItem(id = "local-1", roomId = roomId, seatNo = 1)
        val bossItem = byNo[2] ?: PartySeatItem(id = "local-2", roomId = roomId, seatNo = 2)
        hostSeatView?.let { bindOneSeat(it, hostItem, state, SeatRole.HOST) }
        bossSeatView?.let { bindOneSeat(it, bossItem, state, SeatRole.BOSS) }
        // 普通麦 3~8 → seatsGrid 6 格
        (3..SEAT_COUNT).forEachIndexed { index, seatNo ->
            val holder = seatViews.getOrNull(index) ?: return@forEachIndexed
            val item = byNo[seatNo] ?: PartySeatItem(id = "local-$seatNo", roomId = roomId, seatNo = seatNo)
            bindOneSeat(holder, item, state, SeatRole.NORMAL)
        }
    }

    private fun ensureSeatViews() {
        if (hostSeatView == null) {
            val host = layoutInflater.inflate(R.layout.view_voice_room_seat_item, binding.hostSeatSlot, false)
            enlargeFeaturedSeat(host)
            binding.hostSeatSlot.addView(host)
            hostSeatView = SeatItemView(host)
        }
        if (bossSeatView == null) {
            val boss = layoutInflater.inflate(R.layout.view_voice_room_seat_item, binding.bossSeatSlot, false)
            enlargeFeaturedSeat(boss)
            binding.bossSeatSlot.addView(boss)
            bossSeatView = SeatItemView(boss)
        }
        if (seatViews.isEmpty()) {
            repeat(NORMAL_SEAT_COUNT) {
                val view = layoutInflater.inflate(R.layout.view_voice_room_seat_item, binding.seatsGrid, false)
                val lp = androidx.gridlayout.widget.GridLayout.LayoutParams().apply {
                    width = 0
                    height = ViewGroup.LayoutParams.WRAP_CONTENT
                    columnSpec = androidx.gridlayout.widget.GridLayout.spec(
                        androidx.gridlayout.widget.GridLayout.UNDEFINED, 1f,
                    )
                    rowSpec = androidx.gridlayout.widget.GridLayout.spec(
                        androidx.gridlayout.widget.GridLayout.UNDEFINED, 1f,
                    )
                    setMargins(4, 4, 4, 4)
                }
                view.layoutParams = lp
                binding.seatsGrid.addView(view)
                seatViews.add(SeatItemView(view))
            }
        }
    }

    private fun enlargeFeaturedSeat(root: View) {
        val frame = root.findViewById<View>(R.id.seatFrame)
        val lp = frame.layoutParams
        lp.width = (72 * resources.displayMetrics.density).toInt()
        lp.height = lp.width
        frame.layoutParams = lp
        root.findViewById<ImageView>(R.id.iv_avatar).layoutParams =
            (root.findViewById<ImageView>(R.id.iv_avatar).layoutParams).also {
                it.width = (58 * resources.displayMetrics.density).toInt()
                it.height = it.width
            }
        root.findViewById<ImageView>(R.id.iv_empty_seat).layoutParams =
            (root.findViewById<ImageView>(R.id.iv_empty_seat).layoutParams).also {
                it.width = (58 * resources.displayMetrics.density).toInt()
                it.height = it.width
            }
        root.findViewById<View>(R.id.iv_seat_ring).layoutParams =
            (root.findViewById<View>(R.id.iv_seat_ring).layoutParams).also {
                it.width = (64 * resources.displayMetrics.density).toInt()
                it.height = it.width
            }
    }

    private enum class SeatRole { HOST, BOSS, NORMAL }

    private fun bindOneSeat(
        holder: SeatItemView,
        item: PartySeatItem,
        state: VoiceRoomSessionUiState.Ready,
        role: SeatRole,
    ) {
        val seatState = VoiceRoomSeatRender.state(item)
        val occupant = item.occupant
        holder.roleTag.isVisible = false
        // CUCU 空麦只显示「N号麦位」，心动值仅上麦后出现，避免空席爱心挤成一片。
        holder.heartRow.isVisible = occupant != null
        holder.heartCount.text = "0"
        when {
            occupant != null -> {
                holder.seatRing.isVisible = false
                holder.emptySeat.isVisible = false
                holder.avatar.isVisible = true
                holder.seatDecor.isVisible = true
                holder.seatDecor.setImageResource(
                    if (role == SeatRole.HOST || role == SeatRole.BOSS) {
                        R.drawable.vr_seat_frame_rose
                    } else {
                        R.drawable.vr_seat_frame_neon
                    },
                )
                holder.nick.text = occupant.nickname
                holder.nick.setTextColor(NICK_OCCUPIED_COLOR)
                holder.mute.isVisible = seatState == VoiceRoomSeatState.AUDIO_MUTED
                if (!occupant.avatarUrl.isNullOrBlank()) {
                    ge.mo.lin.common.ui.CircularAvatar.load(
                        holder.avatar,
                        occupant.avatarUrl,
                        placeholder = R.drawable.bg_mine_avatar,
                        error = R.drawable.bg_mine_avatar,
                    )
                } else {
                    ge.mo.lin.common.ui.CircularAvatar.force(holder.avatar)
                    holder.avatar.setImageResource(R.drawable.bg_mine_avatar)
                }
                when (role) {
                    SeatRole.HOST -> {
                        holder.roleTag.text = getString(R.string.room_seat_host)
                        holder.roleTag.isVisible = true
                    }
                    SeatRole.BOSS -> {
                        holder.roleTag.text = getString(R.string.room_seat_boss_tag)
                        holder.roleTag.isVisible = true
                    }
                    SeatRole.NORMAL -> Unit
                }
            }
            seatState == VoiceRoomSeatState.CLOSED -> {
                holder.seatRing.isVisible = false
                holder.emptySeat.isVisible = false
                holder.avatar.isVisible = false
                holder.seatDecor.isVisible = false
                holder.mute.isVisible = false
                holder.heartRow.isVisible = false
                holder.nick.text = getString(R.string.room_seat_locked)
                holder.nick.setTextColor(LOCKED_SEAT_COLOR)
            }
            else -> {
                holder.emptySeat.isVisible = true
                holder.avatar.isVisible = false
                holder.seatDecor.isVisible = false
                holder.mute.isVisible = false
                holder.heartRow.isVisible = false
                holder.seatRing.isVisible = role == SeatRole.NORMAL
                when (role) {
                    SeatRole.BOSS -> {
                        holder.emptySeat.setImageResource(R.drawable.c_boss_zw)
                        holder.nick.text = getString(R.string.room_seat_boss)
                        // c_boss_zw 图内已含「老板」标，避免叠字
                        holder.roleTag.isVisible = false
                    }
                    SeatRole.HOST -> {
                        holder.emptySeat.setImageResource(R.drawable.c_show_zw)
                        holder.nick.text = ""
                        holder.roleTag.text = getString(R.string.room_seat_host)
                        holder.roleTag.isVisible = true
                    }
                    SeatRole.NORMAL -> {
                        holder.emptySeat.setImageResource(R.drawable.empty_seat_bg)
                        holder.nick.text = getString(R.string.room_seat_empty_fmt, item.seatNo)
                    }
                }
                holder.nick.setTextColor(EMPTY_SEAT_COLOR)
            }
        }
        holder.root.setOnClickListener { onSeatClicked(state, item.seatNo) }
    }

    /** 顶栏「更多」：右侧半屏网格（举报/最小化/退出/房间设置），对齐 CUCU VoiceRoomMoreDialog。 */
    private fun showHeaderMorePanel() {
        val state = viewModel.state.value as? VoiceRoomSessionUiState.Ready ?: return
        val isOwner = isRoomOwner(state)
        val dialog = android.app.Dialog(this, android.R.style.Theme_Translucent_NoTitleBar)
        val root = layoutInflater.inflate(R.layout.dialog_voice_room_more, null)
        dialog.setContentView(root)
        dialog.window?.let { win ->
            WindowCompat.setDecorFitsSystemWindows(win, false)
            win.setLayout(
                ViewGroup.LayoutParams.MATCH_PARENT,
                ViewGroup.LayoutParams.MATCH_PARENT,
            )
            @Suppress("DEPRECATION")
            win.addFlags(WindowManager.LayoutParams.FLAG_DRAWS_SYSTEM_BAR_BACKGROUNDS)
            @Suppress("DEPRECATION")
            win.clearFlags(
                WindowManager.LayoutParams.FLAG_TRANSLUCENT_STATUS or
                    WindowManager.LayoutParams.FLAG_TRANSLUCENT_NAVIGATION,
            )
            win.statusBarColor = Color.TRANSPARENT
            win.navigationBarColor = Color.TRANSPARENT
            if (android.os.Build.VERSION.SDK_INT >= android.os.Build.VERSION_CODES.P) {
                win.attributes = win.attributes.also {
                    it.layoutInDisplayCutoutMode =
                        WindowManager.LayoutParams.LAYOUT_IN_DISPLAY_CUTOUT_MODE_SHORT_EDGES
                }
            }
            if (android.os.Build.VERSION.SDK_INT >= android.os.Build.VERSION_CODES.Q) {
                win.isNavigationBarContrastEnforced = false
                win.isStatusBarContrastEnforced = false
            }
            WindowCompat.getInsetsController(win, win.decorView).apply {
                isAppearanceLightStatusBars = false
                isAppearanceLightNavigationBars = false
            }
        }
        val morePanel = root.findViewById<View>(R.id.morePanel)
        ViewCompat.setOnApplyWindowInsetsListener(root) { _, insets ->
            val bars = insets.getInsets(
                WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout(),
            )
            morePanel.updatePadding(
                top = bars.top + (12 * resources.displayMetrics.density).toInt(),
                bottom = bars.bottom + (12 * resources.displayMetrics.density).toInt(),
            )
            insets
        }
        ViewCompat.requestApplyInsets(root)
        root.findViewById<View>(R.id.moreDismissArea).setOnClickListener { dialog.dismiss() }
        val grid = root.findViewById<RecyclerView>(R.id.moreGrid)
        grid.layoutManager = GridLayoutManager(this, 3)
        data class MoreEntry(val icon: Int, val title: String, val action: () -> Unit)
        val entries = mutableListOf(
            MoreEntry(R.drawable.icon_report_room, getString(R.string.voice_room_more_report)) {
                dialog.dismiss()
                showReportRoomSheet()
            },
            MoreEntry(R.drawable.icon_mini_room, getString(R.string.voice_room_more_minimize)) {
                dialog.dismiss()
                minimizeRoom()
            },
            MoreEntry(
                R.drawable.icon_close_room,
                getString(if (isOwner) R.string.voice_room_more_close else R.string.voice_room_more_quit),
            ) {
                dialog.dismiss()
                if (isOwner) {
                    UgbDialog.Builder(this)
                        .setMessage(getString(R.string.voice_room_close_confirm))
                        .setNegativeButton(R.string.back)
                        .setPositiveButton(R.string.voice_room_more_close) { viewModel.closeRoom() }
                        .show()
                } else {
                    showQuitRoomConfirmDialog()
                }
            },
            MoreEntry(R.drawable.icon_room_more_setting, getString(R.string.voice_settings_entry)) {
                dialog.dismiss()
                openRoomSettingsIfOwner()
            },
        )
        if (isOwner && state.hands.isNotEmpty()) {
            entries.add(
                0,
                MoreEntry(R.drawable.icon_room_more_mannger, getString(R.string.voice_room_hands_prefix) + VoiceRoomSeatRender.handsSummary(state.hands)) {
                    dialog.dismiss()
                    showHandsApproval(state)
                },
            )
        }
        grid.adapter = object : RecyclerView.Adapter<RecyclerView.ViewHolder>() {
            override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): RecyclerView.ViewHolder {
                val view = LayoutInflater.from(parent.context).inflate(R.layout.item_voice_room_more, parent, false)
                return object : RecyclerView.ViewHolder(view) {}
            }

            override fun getItemCount(): Int = entries.size

            override fun onBindViewHolder(holder: RecyclerView.ViewHolder, position: Int) {
                val item = entries[position]
                holder.itemView.findViewById<ImageView>(R.id.moreItemIcon).setImageResource(item.icon)
                holder.itemView.findViewById<TextView>(R.id.moreItemName).text = item.title
                holder.itemView.setOnClickListener { item.action() }
            }
        }
        dialog.setOnShowListener {
            dialog.window?.let { win ->
                WindowCompat.setDecorFitsSystemWindows(win, false)
                win.statusBarColor = Color.TRANSPARENT
                win.navigationBarColor = Color.TRANSPARENT
                if (android.os.Build.VERSION.SDK_INT >= android.os.Build.VERSION_CODES.Q) {
                    win.isNavigationBarContrastEnforced = false
                    win.isStatusBarContrastEnforced = false
                }
                ViewCompat.requestApplyInsets(root)
            }
        }
        dialog.show()
    }

    /** 底栏设置钮：房间功能网格（已下线音乐/发红包/特效入口）。 */
    private fun showBottomToolsPanel() {
        val sheet = BottomSheetDialog(this, R.style.Theme_Ugb_BottomSheet)
        val panel = layoutInflater.inflate(R.layout.dialog_voice_room_tools, null)
        val grid = panel.findViewById<RecyclerView>(R.id.toolGrid)
        grid.layoutManager = GridLayoutManager(this, 4)
        data class Tool(val icon: Int, val title: String, val action: () -> Unit)
        val tools = listOf(
            Tool(R.drawable.icon_room_more_setting, getString(R.string.voice_settings_entry)) {
                sheet.dismiss()
                openRoomSettingsIfOwner()
            },
            Tool(R.drawable.icon_room_more_share, getString(R.string.voice_room_tool_share)) {
                sheet.dismiss()
                showShareRoomSheet()
            },
            Tool(R.drawable.icon_room_more_clear_message, getString(R.string.voice_room_tool_clear)) {
                sheet.dismiss()
                showClearScreenConfirmDialog()
            },
            Tool(R.drawable.icon_room_more_audio_off, getString(R.string.voice_room_tool_audio)) {
                sheet.dismiss()
                showRoomAudioSheet()
            },
        )
        grid.adapter = object : RecyclerView.Adapter<RecyclerView.ViewHolder>() {
            override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): RecyclerView.ViewHolder {
                val view = LayoutInflater.from(parent.context).inflate(R.layout.item_voice_room_more, parent, false)
                return object : RecyclerView.ViewHolder(view) {}
            }

            override fun getItemCount(): Int = tools.size

            override fun onBindViewHolder(holder: RecyclerView.ViewHolder, position: Int) {
                val item = tools[position]
                holder.itemView.findViewById<ImageView>(R.id.moreItemIcon).setImageResource(item.icon)
                holder.itemView.findViewById<TextView>(R.id.moreItemName).text = item.title
                holder.itemView.setOnClickListener { item.action() }
            }
        }
        sheet.setContentView(panel)
        sheet.behavior.skipCollapsed = true
        sheet.show()
    }

    private fun showClearScreenConfirmDialog() {
        UgbDialog.Builder(this)
            .setMessage(R.string.voice_room_clear_confirm)
            .setNegativeButton(R.string.common_cancel)
            .setPositiveButton(R.string.common_ok) { viewModel.clearPublicScreen() }
            .show()
    }

    private fun showQuitRoomConfirmDialog() {
        val ready = viewModel.state.value as? VoiceRoomSessionUiState.Ready
        val owner = ready != null && isRoomOwner(ready)
        // 左上角返回：最小化（保房/保会话）或关闭/退出，不再提供「取消」。
        if (owner) {
            // 房主 leave 会 409；最小化只收起页，OPEN 房留给「回到房间」。
            UgbDialog.Builder(this)
                .setMessage(R.string.voice_room_back_owner_message)
                .setNegativeButton(R.string.voice_room_more_minimize) { minimizeRoom() }
                .setPositiveButton(R.string.voice_room_more_close) { viewModel.closeRoom() }
                .show()
            return
        }
        // 「退出房间」= 真正退房：退房、断麦、销毁悬浮胶囊，不再提供「回到房间」。
        // 与「最小化」严格区分：最小化只收起页面、保留会话与悬浮条。
        UgbDialog.Builder(this)
            .setMessage(R.string.voice_room_back_guest_message)
            .setNegativeButton(R.string.voice_room_more_minimize) { minimizeRoom() }
            .setPositiveButton(R.string.voice_room_more_quit) { quitRoom() }
            .show()
    }

    /** 语聊房举报，对齐 CUCU ReportDialog（VoiceRoom）。 */
    private fun showReportRoomSheet() {
        val sheet = BottomSheetDialog(this, R.style.Theme_Ugb_BottomSheet)
        val panel = layoutInflater.inflate(R.layout.bottom_sheet_voice_room_report, null)
        val chips = listOf(
            panel.findViewById<TextView>(R.id.reportChipPorn),
            panel.findViewById<TextView>(R.id.reportChipAd),
            panel.findViewById<TextView>(R.id.reportChipAbuse),
            panel.findViewById<TextView>(R.id.reportChipOther),
        )
        var selected: TextView? = null
        chips.forEach { chip ->
            chip.setOnClickListener {
                selected?.isSelected = false
                chip.isSelected = true
                selected = chip
            }
        }
        panel.findViewById<View>(R.id.reportClose).setOnClickListener { sheet.dismiss() }
        panel.findViewById<View>(R.id.reportSubmit).setOnClickListener {
            if (selected == null) {
                UgbTip.show(this, R.string.voice_room_report_pick_reason)
                return@setOnClickListener
            }
            UgbTip.show(this, R.string.chat_report_done)
            sheet.dismiss()
        }
        sheet.setContentView(panel)
        sheet.show()
    }

    private fun showShareRoomSheet() {
        val sheet = BottomSheetDialog(this, R.style.Theme_Ugb_BottomSheet)
        val panel = layoutInflater.inflate(R.layout.bottom_sheet_voice_room_share, null)
        panel.findViewById<TextView>(R.id.shareRoomId).text =
            getString(R.string.voice_room_id, roomId)
        panel.findViewById<TextView>(R.id.shareRoomTitle)?.text =
            binding.roomTitle.text?.toString().orEmpty().ifBlank { getString(R.string.voice_room_share_title) }
        val link = getString(R.string.voice_room_share_link_fmt, roomId)
        panel.findViewById<TextView>(R.id.shareCopyButton).setOnClickListener {
            val cm = getSystemService(CLIPBOARD_SERVICE) as ClipboardManager
            cm.setPrimaryClip(ClipData.newPlainText("ugb_room", link))
            UgbTip.show(this, R.string.voice_room_share_link_copied)
            sheet.dismiss()
        }
        sheet.setContentView(panel)
        sheet.show()
    }

    private fun showRoomAudioSheet() {
        val sheet = BottomSheetDialog(this, R.style.Theme_Ugb_BottomSheet)
        val panel = layoutInflater.inflate(R.layout.bottom_sheet_voice_room_audio, null)
        val sfx = panel.findViewById<MaterialSwitch>(R.id.roomSfxSwitch)
        val mute = panel.findViewById<MaterialSwitch>(R.id.roomMuteSwitch)
        sfx.isChecked = VoiceRoomLocalPrefs.isRoomSfxEnabled(this)
        mute.isChecked = VoiceRoomLocalPrefs.isRoomMuted(this)
        sfx.setOnCheckedChangeListener { _, checked ->
            VoiceRoomLocalPrefs.setRoomSfxEnabled(this, checked)
        }
        mute.setOnCheckedChangeListener { _, checked ->
            VoiceRoomLocalPrefs.setRoomMuted(this, checked)
        }
        sheet.setContentView(panel)
        sheet.show()
    }

    private fun showHandsApproval(state: VoiceRoomSessionUiState.Ready) {
        val names = state.hands.map { it.nickname }.toTypedArray()
        UgbDialog.Builder(this)
            .setTitle(getString(R.string.voice_room_hands_prefix))
            .setItems(names) { which ->
                val hand = state.hands[which]
                UgbDialog.Builder(this)
                    .setTitle(hand.nickname)
                    .setItems(
                        arrayOf(
                            getString(R.string.voice_room_action_approve),
                            getString(R.string.voice_room_action_deny),
                        ),
                    ) { action ->
                        if (action == 0) {
                            showSeatPickerAndApprove(state, hand.memberId)
                        } else {
                            viewModel.denyHand(hand.memberId)
                        }
                    }
                    .show()
            }
            .show()
    }

    /** 公屏输入弹层：发送 barrage（真实审计流）。 */
    private fun showBarrageInput() {
        val state = viewModel.state.value as? VoiceRoomSessionUiState.Ready ?: return
        val sheet = BottomSheetDialog(this)
        val panel = layoutInflater.inflate(R.layout.view_room_barrage_input, null)
        val input = panel.findViewById<TextView>(R.id.barrageInput)
        val send = panel.findViewById<TextView>(R.id.barrageSend)
        send.setOnClickListener {
            val text = input.text?.toString()?.trim().orEmpty()
            if (text.isEmpty()) return@setOnClickListener
            sheet.dismiss()
            sendBarrageAndFollow(text)
        }
        sheet.setContentView(panel)
        sheet.show()
    }

    /** 发送公屏并标记：feed 回灌后滚到最新。 */
    private fun sendBarrageAndFollow(text: String) {
        val body = text.trim()
        if (body.isEmpty()) return
        pendingScrollChatToLatest = true
        scrollChatToLatest()
        viewModel.sendBarrage(body)
    }

    private fun bindChatMessages(messages: List<PartyRoomEvent>) {
        val prevCount = chatAdapter.itemCount
        val nearBottom = isChatNearBottom()
        chatAdapter.submit(messages)
        val grew = chatAdapter.itemCount > prevCount
        val firstPaint = prevCount == 0 && chatAdapter.itemCount > 0
        if (pendingScrollChatToLatest || (grew && nearBottom) || firstPaint) {
            scrollChatToLatest()
        }
        if (pendingScrollChatToLatest && grew) {
            pendingScrollChatToLatest = false
        }
    }

    private fun isChatNearBottom(): Boolean {
        val lm = binding.chatList.layoutManager as? LinearLayoutManager ?: return true
        val last = chatAdapter.itemCount - 1
        if (last < 0) return true
        return lm.findLastVisibleItemPosition() >= last - 1
    }

    private fun scrollChatToLatest() {
        val last = chatAdapter.itemCount - 1
        if (last < 0) return
        binding.chatList.post {
            val end = chatAdapter.itemCount - 1
            if (end >= 0) binding.chatList.scrollToPosition(end)
        }
    }

    private fun onSeatClicked(state: VoiceRoomSessionUiState.Ready, seatNo: Int) {
        val item = state.seats.firstOrNull { it.seatNo == seatNo }
            ?: PartySeatItem(id = "local-$seatNo", roomId = roomId, seatNo = seatNo)
        val seatState = VoiceRoomSeatRender.state(item)
        val isOwner = isRoomOwner(state)
        val ownSeat = VoiceRoomSeatRender.isOwnSeat(item, state.snapshot.memberId)
        when {
            ownSeat -> viewModel.leaveSeat(seatNo)
            item.occupant != null -> showRoomUserProfileSheet(item.occupant!!, isOwner, seatState, item)
            !isOwner && seatState == VoiceRoomSeatState.INIT -> viewModel.applySeat(seatNo)
            isOwner && seatState == VoiceRoomSeatState.INIT -> showOwnerEmptySeatDialog(item)
            // 听众点击空麦/锁定位：不做动作。
        }
    }

    /** 房内半屏资料卡：对照 CUCU 点麦位弹出层（私信/送礼物/完整主页）。 */
    private fun showRoomUserProfileSheet(
        occupant: ge.mo.lin.common.network.PartySeatOccupant,
        isOwner: Boolean,
        seatState: VoiceRoomSeatState,
        item: PartySeatItem,
    ) {
        val sheet = BottomSheetDialog(this)
        val panel = layoutInflater.inflate(R.layout.dialog_room_user_profile, null)
        val avatar = panel.findViewById<ImageView>(R.id.sheetAvatar)
        val name = panel.findViewById<TextView>(R.id.sheetName)
        val uid = panel.findViewById<TextView>(R.id.sheetUid)
        val bio = panel.findViewById<TextView>(R.id.sheetBio)
        val genderAge = panel.findViewById<TextView>(R.id.sheetGenderAge)
        name.text = occupant.nickname
        uid.text = "ID ${occupant.id}"
        bio.text = getString(R.string.mine_signature_empty)
        genderAge.isVisible = false
        avatar.clipToOutline = true
        ge.mo.lin.common.ui.CircularAvatar.load(avatar, occupant.avatarUrl)
        panel.findViewById<View>(R.id.sheetAt).setOnClickListener {
            sheet.dismiss()
            sendBarrageAndFollow("@${occupant.nickname}")
        }
        panel.findViewById<View>(R.id.sheetFollow).setOnClickListener {
            lifecycleScope.launch {
                runCatching { ge.mo.lin.common.network.NetworkModule.api.followUser(occupant.id) }
                    .onSuccess {
                        UgbTip.show(binding.root, R.string.profile_following)
                    }
                    .onFailure {
                        UgbTip.show(binding.root, ge.mo.lin.common.network.ApiErrorMapper.message(it))
                    }
            }
        }
        panel.findViewById<View>(R.id.sheetChat).setOnClickListener {
            sheet.dismiss()
            lifecycleScope.launch {
                runCatching {
                    ge.mo.lin.common.network.NetworkModule.api.directConversation(
                        ge.mo.lin.common.network.DirectConversationRequest(occupant.id),
                    )
                }.onSuccess { result ->
                    startActivity(
                        android.content.Intent(this@VoiceRoomSessionActivity, ge.mo.lin.feature.mine.ChatActivity::class.java)
                            .putExtra(ge.mo.lin.feature.mine.ChatActivity.EXTRA_CONVERSATION_ID, result.data.conversationId)
                            .putExtra(ge.mo.lin.feature.mine.ChatActivity.EXTRA_PEER_NAME, occupant.nickname)
                            .putExtra(ge.mo.lin.feature.mine.ChatActivity.EXTRA_PEER_ID, occupant.id),
                    )
                }.onFailure {
                    UgbTip.show(binding.root, ge.mo.lin.common.network.ApiErrorMapper.message(it))
                }
            }
        }
        panel.findViewById<View>(R.id.sheetGift).setOnClickListener {
            sheet.dismiss()
            binding.giftButton.performClick()
        }
        panel.findViewById<View>(R.id.sheetOpenProfile).setOnClickListener {
            sheet.dismiss()
            ge.mo.lin.feature.mine.UserProfileActivity.start(this, occupant.id)
        }
        if (isOwner) {
            name.setOnLongClickListener {
                sheet.dismiss()
                showOwnerOccupantDialog(item, seatState)
                true
            }
        }
        sheet.setContentView(panel)
        sheet.behavior.skipCollapsed = true
        sheet.show()
    }

    private fun showOwnerEmptySeatDialog(item: PartySeatItem) {
        val locked = item.status == "LOCKED"
        val options = mutableListOf(
            getString(R.string.voice_room_owner_take_seat) to { viewModel.applySeat(item.seatNo) },
            getString(if (locked) R.string.voice_room_action_unlock else R.string.voice_room_action_lock) to {
                viewModel.lockSeat(item.seatNo, !locked)
            },
        )
        UgbDialog.Builder(this)
            .setTitle(getString(R.string.room_seat_empty_fmt, item.seatNo))
            .setItems(options.map { it.first }.toTypedArray()) { which ->
                options[which].second()
            }
            .show()
    }

    private fun showOwnerOccupantDialog(item: PartySeatItem, seatState: VoiceRoomSeatState) {
        val occupant = item.occupant ?: return
        val muted = seatState == VoiceRoomSeatState.AUDIO_MUTED
        UgbDialog.Builder(this)
            .setTitle(occupant.nickname)
            .setItems(
                arrayOf(
                    getString(if (muted) R.string.voice_room_action_unmute else R.string.voice_room_action_mute),
                    getString(R.string.voice_room_action_kick),
                ),
            ) { which ->
                if (which == 0) {
                    viewModel.hostMuteSeat(item.seatNo, !muted)
                } else {
                    viewModel.kickSeat(item.seatNo)
                }
            }
            .show()
    }

    private fun bindSeatAction(state: VoiceRoomSessionUiState.Ready) {
        val (label, action) = seatAction(state)
        binding.seatActionButton.contentDescription = label
        // selector_seat_apply: selected=下麦图，默认=上麦图
        binding.seatActionTag.isSelected =
            label == getString(R.string.voice_room_action_leave) ||
                label == getString(R.string.voice_room_action_cancel_hand)
        binding.seatActionButton.setOnClickListener { action() }
    }

    private fun showSeatPickerAndApprove(state: VoiceRoomSessionUiState.Ready, memberId: String) {
        val openSeats = state.seats.filter { VoiceRoomSeatRender.state(it) == VoiceRoomSeatState.INIT }
        if (openSeats.isEmpty()) {
            UgbTip.show(binding.root, getString(R.string.voice_room_pick_seat) + "：无空麦位")
            return
        }
        val labels = openSeats.map { getString(R.string.voice_room_pick_seat) + " " + it.seatNo }.toTypedArray()
        UgbDialog.Builder(this)
            .setTitle(getString(R.string.voice_room_action_approve))
            .setItems(labels) { which ->
                viewModel.approveHand(memberId, openSeats[which].seatNo)
            }
            .show()
    }

    private fun seatAction(state: VoiceRoomSessionUiState.Ready): Pair<String, () -> Unit> {
        val myMemberId = state.snapshot.memberId
        val mySeat = state.seats.firstOrNull { VoiceRoomSeatRender.isOwnSeat(it, myMemberId) }
        val raised = state.hands.any { it.memberId == myMemberId }
        return when {
            mySeat != null -> getString(R.string.voice_room_action_leave) to { viewModel.leaveSeat(mySeat.seatNo) }
            raised -> getString(R.string.voice_room_action_cancel_hand) to { viewModel.cancelHand() }
            else -> getString(R.string.voice_room_action_raise) to { viewModel.raiseHand() }
        }
    }

    private fun onSeatActionButtonClicked() {
        val state = viewModel.state.value as? VoiceRoomSessionUiState.Ready ?: return
        seatAction(state).second.invoke()
    }

    /** 礼物面板：3x4 固定网格，送礼成功与公屏 GIFT_SENT 共用全屏 SVGA。 */
    private fun openGiftPanel() {
        viewModel.loadGifts()
        val ready = viewModel.state.value as? VoiceRoomSessionUiState.Ready
        val occupied = ready?.seats?.filter { it.occupant != null }.orEmpty()
        val balanceSink = kotlinx.coroutines.flow.MutableStateFlow(ready?.balance)
        giftBalanceCollectJob?.cancel()
        giftBalanceCollectJob = lifecycleScope.launch {
            viewModel.state.collect { st ->
                if (st is VoiceRoomSessionUiState.Ready) balanceSink.value = st.balance
            }
        }
        giftPanelController.open(
            GiftPanelController.Config(
                roomId = roomId,
                showSeatPicker = occupied.isNotEmpty(),
                seats = occupied.map { seat ->
                    object : GiftPanelController.SeatOccupant {
                        override fun memberId() = seat.occupantMemberId ?: seat.occupant?.id
                        override fun seatId() = seat.id
                        override fun seatNo() = seat.seatNo
                        override fun avatarUrl() = seat.occupant?.avatarUrl
                    }
                },
                countOptions = intArrayOf(1, 10, 66, 99, 520),
                giftsFlow = viewModel.gifts,
                balanceFlow = balanceSink,
                sendOverride = { gift, count, receivers ->
                    viewModel.sendGiftForPanel(gift, receivers, count)
                },
                // 动效由 ViewModel.emitGiftEffect → GiftEffect 事件统一播放，避免与 onSent 双通道
                onSent = { _, _ -> },
            ),
        )
    }

    private fun consumeGiftFeed(messages: List<PartyRoomEvent>) {
        val gifts = messages.filter { it.action == "GIFT_SENT" }
        if (!giftFeedSeeded) {
            // 进房首帧 messages 为空，随后第一次轮询会灌入历史公屏。
            // 在拿到首次快照前只记已见、绝不播放，避免「一进房播最后一次送礼」。
            gifts.forEach { seenGiftFeedIds.add(dedupeKey(it)) }
            val ready = viewModel.state.value as? VoiceRoomSessionUiState.Ready
            if (ready?.balance != null || messages.isNotEmpty()) {
                giftFeedSeeded = true
            }
            return
        }
        // 同帧可能积压多条：只播最新一条，旧的记已见即可（播放器也会打断）
        var latest: PartyRoomEvent? = null
        gifts.forEach { event ->
            val key = dedupeKey(event)
            if (!seenGiftFeedIds.add(key)) return@forEach
            while (seenGiftFeedIds.size > 64) {
                seenGiftFeedIds.remove(seenGiftFeedIds.first())
            }
            latest = event
        }
        val event = latest ?: return
        playRoomGiftEffect(
            giftCode = event.giftCode,
            animationUrl = event.animationUrl,
            giftName = event.giftName,
            recordNo = event.recordNo.ifBlank { dedupeKey(event) },
        )
    }

    private fun dedupeKey(event: PartyRoomEvent): String =
        event.recordNo.ifBlank { event.id }

    private fun playRoomGiftEffect(
        giftCode: String?,
        animationUrl: String?,
        giftName: String?,
        recordNo: String?,
    ) {
        if (!VoiceRoomLocalPrefs.isGiftEffectEnabled(this)) return
        giftEffectPlayer.play(
            giftCode = giftCode,
            animationUrl = animationUrl,
            giftName = giftName,
            recordNo = recordNo,
        )
    }

    private class SeatItemView(root: View) {
        val root: View = root
        val avatar: ImageView = root.findViewById(R.id.iv_avatar)
        val seatDecor: ImageView = root.findViewById(R.id.iv_seat_decor)
        val seatRing: View = root.findViewById(R.id.iv_seat_ring)
        val emptySeat: ImageView = root.findViewById(R.id.iv_empty_seat)
        val nick: TextView = root.findViewById(R.id.tv_nick)
        val mute: ImageView = root.findViewById(R.id.iv_mute_status)
        val roleTag: TextView = root.findViewById(R.id.roleTag)
        val heartRow: View = root.findViewById(R.id.heartRow)
        val heartCount: TextView = root.findViewById(R.id.heartCount)
    }

    /** 公屏消息流（系统消息；文本弹幕等 IM 实时态在凭据就绪后接入同一列表）。 */
    private class ChatAdapter : RecyclerView.Adapter<ChatAdapter.Holder>() {
        private val items = mutableListOf<PartyRoomEvent>()

        fun submit(messages: List<PartyRoomEvent>) {
            if (messages == items) return
            items.clear()
            items.addAll(messages)
            notifyDataSetChanged()
        }

        override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): Holder {
            val view = LayoutInflater.from(parent.context).inflate(R.layout.view_voice_room_chat_item, parent, false)
            return Holder(view)
        }

        override fun getItemCount(): Int = items.size

        override fun onBindViewHolder(holder: Holder, position: Int) {
            holder.text.text = items[position].text
        }

        class Holder(view: View) : RecyclerView.ViewHolder(view) {
            val text: TextView = view.findViewById(R.id.chatText)
        }
    }


    /** 房主判定：snapshot.role 或房间详情 ownerUserId（防止 join 快照 role 丢失）。 */
    private fun isRoomOwner(state: VoiceRoomSessionUiState.Ready): Boolean {
        if (state.snapshot.role.equals(OWNER_ROLE, ignoreCase = true)) return true
        val me = ge.mo.lin.common.network.NetworkModule.sessions.userId
        val owner = state.roomInfo?.ownerUserId.orEmpty()
        return me.isNotBlank() && owner.isNotBlank() && me == owner
    }

    companion object {
        const val EXTRA_ROOM_ID = "room_id"
        const val EXTRA_ROOM_TITLE = "room_title"
        const val EXTRA_ROOM_COVER = "room_cover"
        const val EXTRA_ROOM_CATEGORY = "room_category"
        private const val OWNER_ROLE = "OWNER"
        private const val SEAT_COUNT = 8
        private const val NORMAL_SEAT_COUNT = 6
        private val EMPTY_SEAT_COLOR = "#8CFFFFFF".toColorInt()
        private val LOCKED_SEAT_COLOR = "#33FFFFFF".toColorInt()
        private val NICK_OCCUPIED_COLOR = "#E6FFFFFF".toColorInt()

        /** adb input / 错误编码兜底：把 %E5%xx 还原成中文。 */
        fun decodeRoomLabel(raw: String): String {
            if (raw.isBlank() || !raw.contains('%')) return raw
            return runCatching {
                java.net.URLDecoder.decode(raw.replace("+", "%2B"), Charsets.UTF_8.name())
            }.getOrDefault(raw)
        }
    }
}
