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
import ge.mo.lin.feature.gift.GiftIcons
import ge.mo.lin.ui.common.UgbDialog
import kotlinx.coroutines.cancel
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.launch
import kotlinx.coroutines.withTimeoutOrNull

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
    @Suppress("unused") // 进房透传分类标签，后续顶栏角标可复用
    private val roomCategory: String by lazy { intent.getStringExtra(EXTRA_ROOM_CATEGORY).orEmpty() }
    private val seatViews = mutableListOf<SeatItemView>()
    private var hostSeatView: SeatItemView? = null
    private var bossSeatView: SeatItemView? = null
    private val chatAdapter = ChatAdapter()
    private var appliedRoomBackgroundKey: String? = null
    private var enterBannerPlayed = false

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
        var favorited = false
        binding.favoriteButton.setOnClickListener {
            lifecycleScope.launch {
                val next = !favorited
                runCatching {
                    if (next) PartyRoomRepository().addFavorite(roomId)
                    else PartyRoomRepository().removeFavorite(roomId)
                }.onSuccess {
                    favorited = next
                    UgbTip.show(
                        binding.root,
                        if (favorited) R.string.room_favorite_on else R.string.room_favorite_off,
                    )
                }.onFailure { err ->
                    UgbTip.show(binding.root, ApiErrorMapper.message(err))
                }
            }
        }
        lifecycleScope.launch {
            runCatching { PartyRoomRepository().isFavorite(roomId) }
                .onSuccess { favorited = it }
        }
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
        binding.chatList.layoutManager = LinearLayoutManager(this)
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
                        }
                    }
                }
            }
        }
        viewModel.start(roomId, roomTitle)
    }

    /**
     * 自己进房时播左侧进场条（对齐 CUCU LeftWelcomeEnterRoomPopup）。
     * 背景用 XML 渐变条；另播本地 SVGA（cucu_res 全量 asset）。
     */
    private fun playSelfEnterBannerOnce(state: VoiceRoomSessionUiState.Ready) {
        if (enterBannerPlayed) return
        enterBannerPlayed = true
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
        playLocalEnterSvga()
    }

    /** 进场 SVGA：assets/gift_enter_combo_update_bg.svga（cucu_res 全量）。 */
    private fun playLocalEnterSvga() {
        val view = binding.enterRoomSvga
        view.isVisible = true
        try {
            val parser = com.opensource.svgaplayer.SVGAParser(this)
            parser.decodeFromAssets(
                "gift_enter_combo_update_bg.svga",
                object : com.opensource.svgaplayer.SVGAParser.ParseCompletion {
                    override fun onComplete(videoItem: com.opensource.svgaplayer.SVGAVideoEntity) {
                        view.setVideoItem(videoItem)
                        view.startAnimation()
                        view.callback = object : com.opensource.svgaplayer.SVGACallback {
                            override fun onPause() = Unit
                            override fun onFinished() {
                                view.isVisible = false
                                view.clear()
                            }
                            override fun onRepeat() = Unit
                            override fun onStep(frame: Int, percentage: Double) = Unit
                        }
                    }

                    override fun onError() {
                        view.isVisible = false
                    }
                },
            )
        } catch (_: Throwable) {
            view.isVisible = false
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
            binding.roomBackground.load(ge.mo.lin.common.config.MediaUrl.resolve(key)) {
                crossfade(true)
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
                setOnClickListener { viewModel.sendBarrage(phrase) }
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
                chatAdapter.submit(state.messages)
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
        super.onDestroy()
    }

    /** 公告区；房主资料走标题点击，不再使用经典中心房主区。 */
    private fun bindRoomInfo(state: VoiceRoomSessionUiState.Ready) {
        val info = state.roomInfo
        val coverFromState = info?.coverUrl?.takeIf(String::isNotBlank)
        applyRoomBackground(coverFromState ?: roomCover)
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
                moveTaskToBack(true)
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
                startActivity(
                    android.content.Intent(this, VoiceRoomSettingsActivity::class.java)
                        .putExtra(VoiceRoomSettingsActivity.EXTRA_ROOM_ID, roomId)
                )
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

    /** 底栏设置钮：底部功能网格（房间设置/音乐/分享/清屏/…），对齐 CUCU VoiceRoomSetDialog 视觉。 */
    private fun showBottomToolsPanel() {
        val sheet = BottomSheetDialog(this, R.style.Theme_Ugb_BottomSheet)
        val panel = layoutInflater.inflate(R.layout.dialog_voice_room_tools, null)
        val grid = panel.findViewById<RecyclerView>(R.id.toolGrid)
        grid.layoutManager = GridLayoutManager(this, 4)
        data class Tool(val icon: Int, val title: String, val action: () -> Unit)
        val tools = listOf(
            Tool(R.drawable.icon_room_more_setting, getString(R.string.voice_settings_entry)) {
                sheet.dismiss()
                startActivity(
                    android.content.Intent(this, VoiceRoomSettingsActivity::class.java)
                        .putExtra(VoiceRoomSettingsActivity.EXTRA_ROOM_ID, roomId)
                )
            },
            Tool(R.drawable.icon_room_more_music, getString(R.string.voice_room_tool_music)) {
                sheet.dismiss()
                showMusicPickerSheet()
            },
            Tool(R.drawable.icon_room_more_share, getString(R.string.voice_room_tool_share)) {
                sheet.dismiss()
                showShareRoomSheet()
            },
            Tool(R.drawable.icon_room_more_clear_message, getString(R.string.voice_room_tool_clear)) {
                sheet.dismiss()
                showClearScreenConfirmDialog()
            },
            Tool(R.drawable.icon_room_more_send_red, getString(R.string.voice_room_tool_red)) {
                sheet.dismiss()
                showRedPacketSheet()
            },
            Tool(R.drawable.icon_room_more_effect_audio_off, getString(R.string.voice_room_tool_effect)) {
                sheet.dismiss()
                showGiftEffectSheet()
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
                .setNegativeButton(R.string.voice_room_more_minimize) { finish() }
                .setPositiveButton(R.string.voice_room_more_close) { viewModel.closeRoom() }
                .show()
            return
        }
        UgbDialog.Builder(this)
            .setMessage(R.string.voice_room_back_guest_message)
            .setNegativeButton(R.string.voice_room_more_minimize) { moveTaskToBack(true) }
            .setPositiveButton(R.string.voice_room_more_quit) { finish() }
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

    private fun showGiftEffectSheet() {
        val sheet = BottomSheetDialog(this, R.style.Theme_Ugb_BottomSheet)
        val panel = layoutInflater.inflate(R.layout.bottom_sheet_voice_room_effect, null)
        val effect = panel.findViewById<MaterialSwitch>(R.id.giftEffectSwitch)
        effect.isChecked = VoiceRoomLocalPrefs.isGiftEffectEnabled(this)
        effect.setOnCheckedChangeListener { _, checked ->
            VoiceRoomLocalPrefs.setGiftEffectEnabled(this, checked)
        }
        sheet.setContentView(panel)
        sheet.show()
    }

    private fun showRedPacketSheet() {
        val amounts = intArrayOf(10, 50, 100, 200, 500)
        val sheet = BottomSheetDialog(this, R.style.Theme_Ugb_BottomSheet)
        val panel = layoutInflater.inflate(R.layout.bottom_sheet_voice_room_red_packet, null)
        val row = panel.findViewById<LinearLayout>(R.id.redAmountRow)
        val density = resources.displayMetrics.density
        val chipMargin = (8 * density).toInt()
        val chipPadH = (14 * density).toInt()
        val chipPadV = (8 * density).toInt()
        var selectedChip: TextView? = null
        var selectedAmount = amounts.first()
        amounts.forEachIndexed { index, amount ->
            val chip = TextView(this).apply {
                text = getString(R.string.voice_room_red_diamond_fmt, amount)
                textSize = 13f
                setTextColor(0xFFB7B7BF.toInt())
                gravity = android.view.Gravity.CENTER
                setBackgroundResource(R.drawable.selector_red_packet_chip)
                setPadding(chipPadH, chipPadV, chipPadH, chipPadV)
                isSelected = index == 0
                layoutParams = LinearLayout.LayoutParams(
                    ViewGroup.LayoutParams.WRAP_CONTENT,
                    ViewGroup.LayoutParams.WRAP_CONTENT,
                ).apply {
                    if (index > 0) marginStart = chipMargin
                }
                setOnClickListener {
                    selectedChip?.isSelected = false
                    isSelected = true
                    selectedChip = this
                    selectedAmount = amount
                }
            }
            if (index == 0) selectedChip = chip
            row.addView(chip)
        }
        panel.findViewById<TextView>(R.id.redSendButton).setOnClickListener {
            sheet.dismiss()
            UgbTip.show(this, getString(R.string.voice_room_red_sent_toast) + " (${selectedAmount}钻)")
        }
        sheet.setContentView(panel)
        sheet.show()
    }

    private fun showMusicEmptyDialog() {
        showMusicPickerSheet()
    }

    private fun showMusicPickerSheet() {
        data class Track(val title: String, val meta: String, val cover: Int)
        val tracks = listOf(
            Track("夜色温柔", "氛围 · 3:24", R.drawable.ugb_msg_header_bg),
            Track("星河慢摇", "流行 · 2:58", R.drawable.home_hot_song),
            Track("雨声白噪", "助眠 · 4:10", R.drawable.ugb_gift_wall_1),
            Track("霓虹街角", "电子 · 3:05", R.drawable.ugb_mount_soul_bike),
            Track("晚风吉他", "原声 · 3:41", R.drawable.ugb_gift_wall_1),
        )
        val sheet = BottomSheetDialog(this, R.style.Theme_Ugb_BottomSheet)
        val panel = layoutInflater.inflate(R.layout.bottom_sheet_voice_room_music, null)
        val list = panel.findViewById<RecyclerView>(R.id.musicList)
        list.layoutManager = LinearLayoutManager(this)
        list.adapter = object : RecyclerView.Adapter<RecyclerView.ViewHolder>() {
            private var playing = -1
            override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): RecyclerView.ViewHolder {
                val view = LayoutInflater.from(parent.context).inflate(R.layout.item_voice_room_music, parent, false)
                return object : RecyclerView.ViewHolder(view) {}
            }

            override fun getItemCount(): Int = tracks.size

            override fun onBindViewHolder(holder: RecyclerView.ViewHolder, position: Int) {
                val track = tracks[position]
                holder.itemView.findViewById<ImageView>(R.id.musicCover).setImageResource(track.cover)
                holder.itemView.findViewById<TextView>(R.id.musicTitle).text = track.title
                holder.itemView.findViewById<TextView>(R.id.musicMeta).text = track.meta
                val action = holder.itemView.findViewById<TextView>(R.id.musicAction)
                val on = position == playing
                action.text = getString(if (on) R.string.voice_room_music_playing else R.string.voice_room_music_play)
                action.alpha = if (on) 0.7f else 1f
                val play = View.OnClickListener {
                    val currentPosition = holder.bindingAdapterPosition
                    if (currentPosition == RecyclerView.NO_POSITION) return@OnClickListener
                    val currentTrack = tracks.getOrNull(currentPosition) ?: return@OnClickListener
                    playing = currentPosition
                    notifyDataSetChanged()
                    UgbTip.show(this@VoiceRoomSessionActivity, getString(R.string.voice_room_music_switched, currentTrack.title))
                }
                action.setOnClickListener(play)
                holder.itemView.setOnClickListener(play)
            }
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
            viewModel.sendBarrage(text)
        }
        sheet.setContentView(panel)
        sheet.show()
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
            viewModel.sendBarrage("@${occupant.nickname}")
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

    /** 礼物面板：先定高再弹出，亚克力铺满手势条。 */
    private fun openGiftPanel() {
        viewModel.loadGifts()
        lifecycleScope.launch {
            val gifts = kotlinx.coroutines.withTimeoutOrNull(1200) {
                viewModel.gifts.first()
            } ?: viewModel.gifts.value
            val sheet = BottomSheetDialog(this@VoiceRoomSessionActivity, R.style.Theme_Ugb_GiftSheet)
            val sheetScope = kotlinx.coroutines.CoroutineScope(
                kotlinx.coroutines.Job() + kotlinx.coroutines.Dispatchers.Main,
            )
            val panel = layoutInflater.inflate(R.layout.view_gift_panel, null)
            panel.clipToOutline = true
            val density = resources.displayMetrics.density
            val topRadius = 24f * density
            panel.outlineProvider = object : android.view.ViewOutlineProvider() {
                override fun getOutline(view: View, outline: android.graphics.Outline) {
                    outline.setRoundRect(0, 0, view.width, view.height + topRadius.toInt(), topRadius)
                }
            }
            val balanceText = panel.findViewById<TextView>(R.id.giftBalanceText)
            val emptyHint = panel.findViewById<TextView>(R.id.giftEmptyHint)
            val contentHost = panel.findViewById<View>(R.id.giftContentHost)
            val contentColumn = panel.findViewById<View>(R.id.giftPanelContent)
            val chargeText = panel.findViewById<TextView>(R.id.giftChargeText)
            val sendButton = panel.findViewById<TextView>(R.id.giftSendButton)
            val seatRow = panel.findViewById<View>(R.id.giftSeatRow)
            val seatCancel = panel.findViewById<TextView>(R.id.giftSeatCancel)
            val seatList = panel.findViewById<RecyclerView>(R.id.giftSeatList)
            val grid = panel.findViewById<RecyclerView>(R.id.giftGrid)
            grid.layoutManager = ge.mo.lin.feature.mine.GiftPanelLayout.fixedGrid(this@VoiceRoomSessionActivity, 4)
            ge.mo.lin.feature.mine.GiftPanelLayout.lockRecycler(grid)
            val giftAdapter = GiftPanelAdapter()
            grid.adapter = giftAdapter
            seatList.layoutManager = LinearLayoutManager(this@VoiceRoomSessionActivity, LinearLayoutManager.HORIZONTAL, false)
            val seatAdapter = GiftSeatAdapter()
            seatList.adapter = seatAdapter
            seatCancel.setOnClickListener { seatAdapter.clearSelection() }
            val countText = panel.findViewById<TextView>(R.id.giftSendCount)
            val countOptions = intArrayOf(1, 10, 66, 99, 520)
            var countIndex = 0
            fun bumpCount() {
                countIndex = (countIndex + 1) % countOptions.size
                countText.text = countOptions[countIndex].toString()
            }
            countText.setOnClickListener { bumpCount() }
            chargeText.setOnClickListener {
                sheet.dismiss()
                startActivity(android.content.Intent(this@VoiceRoomSessionActivity, ge.mo.lin.feature.mine.RechargeActivity::class.java))
            }
            sendButton.protectSensitiveTouch()
            sendButton.setOnClickListener {
                val gift = giftAdapter.selected()
                if (gift == null) {
                    UgbTip.show(panel, R.string.gift_pick_required)
                    return@setOnClickListener
                }
                val receivers = seatAdapter.selectedMemberIds()
                if (seatRow.isVisible && receivers.isEmpty()) {
                    UgbTip.show(panel, "请选择送礼对象")
                    return@setOnClickListener
                }
                viewModel.sendGift(gift, receivers, count = countOptions[countIndex])
                sheet.dismiss()
            }
            giftAdapter.submit(gifts)
            emptyHint.isVisible = gifts.isEmpty()
            emptyHint.text = getString(R.string.gift_empty)
            grid.isVisible = gifts.isNotEmpty()
            ge.mo.lin.feature.mine.GiftPanelLayout.sizeGrid(contentHost, gifts.size)
            ge.mo.lin.feature.mine.GiftPanelLayout.applyContentNavPadding(
                contentColumn,
                ge.mo.lin.feature.mine.GiftPanelLayout.navInset(this@VoiceRoomSessionActivity),
            )
            (viewModel.state.value as? VoiceRoomSessionUiState.Ready)?.let { state ->
                balanceText.text = (state.balance ?: 0L).toString()
                val occupied = state.seats.filter { it.occupant != null }
                seatRow.isVisible = occupied.isNotEmpty()
                seatAdapter.submit(occupied)
            }
            sheetScope.launch {
                viewModel.gifts.collect { latest ->
                    giftAdapter.submit(latest)
                    emptyHint.isVisible = latest.isEmpty()
                    grid.isVisible = latest.isNotEmpty()
                    // 弹出后只刷新数据，不再改 Sheet 高度（避免跳变）
                    if (latest.size != gifts.size) {
                        ge.mo.lin.feature.mine.GiftPanelLayout.sizeGrid(contentHost, latest.size)
                    }
                }
            }
            sheetScope.launch {
                viewModel.state.collect { state ->
                    if (state is VoiceRoomSessionUiState.Ready) {
                        balanceText.text = (state.balance ?: 0L).toString()
                        val occupied = state.seats.filter { it.occupant != null }
                        seatRow.isVisible = occupied.isNotEmpty()
                        seatAdapter.submit(occupied)
                    }
                }
            }
            ge.mo.lin.feature.mine.GiftPanelLayout.attach(sheet, panel, this@VoiceRoomSessionActivity)
            sheet.setOnDismissListener { sheetScope.cancel() }
            sheet.show()
        }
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


    private class GiftSeatAdapter : RecyclerView.Adapter<GiftSeatAdapter.SeatHolder>() {
        private val items = mutableListOf<PartySeatItem>()
        private val selected = linkedSetOf<String>()

        fun submit(seats: List<PartySeatItem>) {
            items.clear()
            items.addAll(seats)
            if (selected.isEmpty()) {
                seats.mapNotNull { it.id }.forEach { selected.add(it) }
            } else {
                selected.retainAll(seats.map { it.id }.toSet())
            }
            notifyDataSetChanged()
        }

        fun clearSelection() {
            selected.clear()
            notifyDataSetChanged()
        }

        /** 已勾选麦位对应的成员 ID（送礼目标）。 */
        fun selectedMemberIds(): List<String> =
            items.mapNotNull { seat ->
                val mid = seat.occupantMemberId ?: seat.occupant?.id
                if (mid != null && selected.contains(seat.id)) mid else null
            }

        override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): SeatHolder {
            val view = LayoutInflater.from(parent.context).inflate(R.layout.view_gift_seat_item, parent, false)
            return SeatHolder(view)
        }

        override fun getItemCount(): Int = items.size

        override fun onBindViewHolder(holder: SeatHolder, position: Int) {
            val seat = items[position]
            holder.bind(seat, selected.contains(seat.id)) {
                if (selected.contains(seat.id)) selected.remove(seat.id) else selected.add(seat.id)
                notifyItemChanged(position)
            }
        }

        class SeatHolder(view: View) : RecyclerView.ViewHolder(view) {
            private val ring: View = view.findViewById(R.id.giftSeatSelectRing)
            private val avatar: ImageView = view.findViewById(R.id.giftSeatAvatar)
            private val seatNo: TextView = view.findViewById(R.id.giftSeatNo)

            fun bind(seat: PartySeatItem, selected: Boolean, onClick: () -> Unit) {
                ring.visibility = if (selected) View.VISIBLE else View.INVISIBLE
                seatNo.text = seat.seatNo.toString()
                ge.mo.lin.common.ui.CircularAvatar.load(
                    avatar,
                    seat.occupant?.avatarUrl,
                    placeholder = R.drawable.gift_icon_holder,
                )
                itemView.setOnClickListener { onClick() }
            }
        }
    }

    private class GiftPanelAdapter : RecyclerView.Adapter<GiftPanelAdapter.GiftHolder>() {
        private val items = mutableListOf<GiftItem>()
        private var selectedId: String? = null

        fun submit(gifts: List<GiftItem>) {
            items.clear()
            items.addAll(gifts)
            if (selectedId == null || items.none { it.id == selectedId }) {
                selectedId = items.firstOrNull()?.id
            }
            notifyDataSetChanged()
        }

        fun selected(): GiftItem? = items.firstOrNull { it.id == selectedId }

        override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): GiftHolder {
            val view = LayoutInflater.from(parent.context).inflate(R.layout.view_gift_item, parent, false)
            return GiftHolder(view)
        }

        override fun getItemCount(): Int = items.size

        override fun onBindViewHolder(holder: GiftHolder, position: Int) {
            val gift = items[position]
            holder.bind(gift, gift.id == selectedId) {
                val old = selectedId
                selectedId = gift.id
                val oldIndex = items.indexOfFirst { it.id == old }
                if (oldIndex >= 0) notifyItemChanged(oldIndex)
                notifyItemChanged(position)
            }
        }

        class GiftHolder(view: View) : RecyclerView.ViewHolder(view) {
            private val icon: ImageView = view.findViewById(R.id.giftIcon)
            private val name: TextView = view.findViewById(R.id.giftName)
            private val price: TextView = view.findViewById(R.id.giftPrice)

            fun bind(gift: GiftItem, selected: Boolean, onClick: () -> Unit) {
                itemView.isSelected = selected
                name.text = gift.name
                price.text = itemView.context.getString(R.string.gift_price_format, gift.priceDiamond)
                val localIcon = GiftIcons.localRes(gift)
                icon.setBackgroundColor(Color.TRANSPARENT)
                if (GiftIcons.preferLocal(gift)) {
                    icon.setImageResource(localIcon)
                } else {
                    val remote = ge.mo.lin.common.config.MediaUrl.resolve(gift.iconUrl)
                    if (!remote.isNullOrBlank()) {
                        icon.load(remote) {
                            placeholder(localIcon)
                            error(localIcon)
                        }
                    } else {
                        icon.setImageResource(localIcon)
                    }
                }
                itemView.setOnClickListener { onClick() }
            }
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
