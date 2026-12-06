package ge.mo.lin.feature.mine

import ge.mo.lin.common.util.runCatchingCancellable
import ge.mo.lin.common.security.FlashViewLedger
import android.animation.ValueAnimator
import android.content.Intent
import android.content.res.Configuration
import android.graphics.drawable.ColorDrawable
import ge.mo.lin.common.security.protectSensitiveTouch
import android.os.Bundle
import android.text.Editable
import android.text.TextWatcher
import android.view.GestureDetector
import android.view.Gravity
import android.view.LayoutInflater
import android.view.MotionEvent
import android.view.View
import android.view.ViewGroup
import android.view.WindowManager
import android.view.animation.PathInterpolator
import ge.mo.lin.common.prefs.ChatPrefs
import ge.mo.lin.common.prefs.ChatThemePalette
import android.widget.ImageView
import android.widget.LinearLayout
import android.widget.TextView
import androidx.activity.result.PickVisualMediaRequest
import androidx.activity.result.contract.ActivityResultContracts
import androidx.activity.viewModels
import androidx.core.content.ContextCompat
import androidx.core.graphics.ColorUtils
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.isVisible
import androidx.core.view.doOnNextLayout
import androidx.core.view.updatePadding
import androidx.lifecycle.lifecycleScope
import androidx.recyclerview.widget.DiffUtil
import androidx.recyclerview.widget.LinearLayoutManager
import androidx.recyclerview.widget.ListAdapter
import androidx.recyclerview.widget.RecyclerView
import coil.load
import coil.transform.CircleCropTransformation
import coil.transform.RoundedCornersTransformation
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.widget.AcrylicBlurView
import ge.mo.lin.feature.gift.GiftEffectPlayer
import ge.mo.lin.feature.gift.GiftIcons
import ge.mo.lin.feature.gift.GiftPanelController
import ge.mo.lin.common.media.BuiltinStickerCache
import ge.mo.lin.common.media.MediaAuditWait
import ge.mo.lin.common.media.MediaUploadPlan
import ge.mo.lin.common.media.MediaUploader
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.ChatDeliveredRequest
import ge.mo.lin.common.network.ChatMessage
import ge.mo.lin.common.network.ChatOutboundRequest
import ge.mo.lin.common.network.ConversationItem
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.network.PublicProfile
import ge.mo.lin.common.network.TrendItem
import ge.mo.lin.common.realtime.TimCallClient
import ge.mo.lin.common.realtime.TimChatClient
import ge.mo.lin.databinding.ActivityChatBinding
import ge.mo.lin.feature.trend.UploadProgressView
import ge.mo.lin.feature.trend.UploadState
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.async
import kotlinx.coroutines.delay
import kotlinx.coroutines.isActive
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.MultipartBody
import okhttp3.RequestBody.Companion.asRequestBody
import okhttp3.RequestBody.Companion.toRequestBody
import java.text.SimpleDateFormat
import java.util.Calendar
import java.util.Date
import java.util.Locale
import java.util.TimeZone
import java.util.UUID
import kotlin.math.max
import ge.mo.lin.common.ui.CircularAvatar
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.common.ui.VoiceWaveView
import ge.mo.lin.feature.web.WebViewActivity
import ge.mo.lin.ui.common.UgbDialog

/** 单聊页（page015）：CUCU SingleChatEx 视觉壳；收发走腾讯 IM，落库走 ugb-server. */
class ChatActivity : BaseActivity<ActivityChatBinding>() {
    private val api = NetworkModule.api
    private val sessions = NetworkModule.sessions
    private val conversationId: String by lazy { intent.getStringExtra(EXTRA_CONVERSATION_ID).orEmpty() }
    private var peerId: String = ""
    private var peerImUserId: String = ""
    private var convType: String = ""
    private var refreshJob: Job? = null
    /** 对方真实前台在线（资料/presence 批量），禁止用「最近消息时间」冒充。 */
    private var peerOnline: Boolean = false
    private var presencePollJob: Job? = null
    /** 对端「正在输入」气泡（列表尾部 ChatRow.Typing）。 */
    private var peerTypingVisible: Boolean = false
    private var peerTypingHideJob: Job? = null
    private val typingEmitter by lazy {
        ge.mo.lin.common.realtime.ChatTypingEmitter(lifecycleScope) { state ->
            if (!canEmitTyping()) return@ChatTypingEmitter
            TimChatClient.sendTypingC2C(peerImUserId, conversationId, state)
        }
    }
    /** True when the list is pinned near the latest message. */
    private var atBottom: Boolean = true
    /** Main-thread source of truth; ListAdapter.currentList can lag behind queued diffs. */
    private var latestChatRows: List<ChatRow> = emptyList()
    private var chatRowsVersion = 0L
    /** Own-send intent survives superseded DiffUtil commits and composer/IME relayout. */
    private var followOwnTail = false
    private var tailScrollGeneration = 0L
    private var deletionTailGapPx = 0
    private var deletionGapDragPx = 0
    private data class ViewportAnchor(val key: String, val offset: Int)
    private val giftEffectPlayer by lazy { GiftEffectPlayer(this) }
    private val giftPanelController by lazy {
        GiftPanelController(this, this, blurTarget = binding.chatBlurCapture)
    }
    private val seenGiftRecordNos = LinkedHashSet<String>()
    /** Unread-at-bottom count while the user is reading history. */
    private var pendingNewCount: Int = 0
    private var userStickers: List<ge.mo.lin.common.network.ChatStickerItem> = emptyList()
    private val openChatSettings = registerForActivityResult(
        ActivityResultContracts.StartActivityForResult(),
    ) { result ->
        applyChatBackground()
        applyChatTheme(force = true)
        if (result.resultCode == RESULT_OK) {
            loadPeerAndHistory()
        }
    }

    /** 掼蛋大厅回传邀请文本（房号 / 组队）：由私聊代发后重新打开大厅。 */
    private val openGuandanLobby = registerForActivityResult(
        ActivityResultContracts.StartActivityForResult(),
    ) { result ->
        val text = result.data
            ?.getStringExtra(ge.mo.lin.feature.game.guandan.GuandanLobbyActivity.EXTRA_SHARE_TEXT)
            .orEmpty()
        if (result.resultCode != RESULT_OK || text.isBlank()) return@registerForActivityResult
        lifecycleScope.launch {
            val sent = sendViaTim(
                ChatOutboundRequest(
                    type = "TEXT",
                    text = text,
                    clientMsgId = newClientMsgId(),
                    targetUserId = peerId,
                ),
            )
            UgbTip.show(
                binding.root,
                if (sent) R.string.guandan_invite_sent else R.string.chat_game_invite_send_failed,
            )
            launchGuandanLobby()
        }
    }

    private fun launchGuandanLobby(joinCode: String = "", partyId: String = "", migrated: Boolean = false) {
        openGuandanLobby.launch(
            ge.mo.lin.feature.game.guandan.GuandanLobbyActivity.intent(
                this,
                conversationId = conversationId,
                peerId = peerId,
                joinCode = joinCode,
                partyId = partyId,
                migrated = migrated,
            ),
        )
    }

    private val openChatSearch = registerForActivityResult(
        ActivityResultContracts.StartActivityForResult(),
    ) { result ->
        if (result.resultCode != RESULT_OK) return@registerForActivityResult
        val messageId = result.data
            ?.getStringExtra(ChatHistorySearchActivity.EXTRA_MESSAGE_ID)
            ?.trim()
            .orEmpty()
        if (messageId.isNotBlank()) {
            focusMessage(messageId)
        }
    }

    /** 图片+视频混合多选，系统相册上限 10。 */
    private val pickMedia = registerForActivityResult(
        ActivityResultContracts.PickMultipleVisualMedia(MAX_CHAT_MEDIA_PICK),
    ) { uris ->
        if (uris.isNotEmpty()) handlePickedMedia(uris)
    }
    private val openFlashImage = registerForActivityResult(
        ActivityResultContracts.StartActivityForResult(),
    ) {
        lifecycleScope.launch { refreshMessagesFromServer(scroll = false) }
    }
    /** QQ-style：从相册添加图片到「我的表情」. */
    private val pickSticker = registerForActivityResult(ActivityResultContracts.GetContent()) { uri ->
        if (uri != null) collectImageAsSticker(uri)
    }
    /** 批量发图/视频进行中，避免连点叠发。 */
    private var mediaSendJob: Job? = null
    private var voiceRecorder: android.media.MediaRecorder? = null
    private var voiceFile: java.io.File? = null
    private var voiceStartedAt = 0L
    private var voiceLevelPulse: Runnable? = null
    private var voiceTouchStartY = 0f
    private var voiceCancelArmed = false
    private val adapter = ChatListAdapter(
        playbackScope = lifecycleScope,
        myUserId = sessions.userId,
        onPeerAvatarClick = { openPeerProfile() },
        onPeerCardClick = { openPeerProfile() },
        onMessageLongPress = { message, anchor, imageUrl ->
            showMessageActionPopup(message, anchor, imageUrl)
        },
        onMessageDoubleTap = { message -> handleMessageDoubleTap(message) },
        isMultiSelect = { multiSelectMode },
        isMessageSelected = { id -> selectedMessageIds.contains(id) },
        onMessageClickInMulti = { id -> toggleMessageSelection(id) },
        onGomokuInvite = { message -> openMiniGameFromMessage(message.content) },
        isDualInviteExpired = { type, gameId ->
            ge.mo.lin.feature.game.dual.DualGameInviteCache.isExpired(this, type, gameId)
        },
        onDualInviteVisible = { type, gameId -> probeDualInviteIfNeeded(type, gameId) },
        onFlashImage = { message -> openFlashImage(message) },
        isFlashViewedLocally = { message ->
            message.senderId != sessions.userId && FlashViewLedger.isViewed(conversationId, message.id)
        },
        onNormalImage = { url -> openNormalImage(url) },
        onVideoClick = { url, poster -> openChatVideo(url, poster) },
        onRetry = { id -> retryOptimisticMessage(id) },
        onReactionToggle = { message, emoji -> toggleMessageReaction(message, emoji) },
        onTaskToggle = { message, index -> toggleTaskListItem(message, index) },
    )
    /** 任务清单勾选进行中，防连点重复提交。 */
    private val taskToggleBusy = HashSet<String>()
    /** 首屏是否已用暖缓存/网络画出消息（避免重复闪骨架）。 */
    private var historyInitialPaintDone = false
    private var historySkeletonPulse: ValueAnimator? = null
    /** 进房预检进行中：防止连点叠多个对局 Activity 导致 chat↔game 闪烁。 */
    private var openingDualInvite = false
    private var peerAvatarUrl: String = ""
    private var myAvatarUrl: String = ""
    private var multiSelectMode = false
    private val selectedMessageIds = linkedSetOf<String>()
    private var quoteDraft: String = ""
    private var quoteAuthorDraft: String = ""
    private var editingMessage: ChatMessage? = null
    private var preEditDraft = ""
    private var preEditQuote = ""
    private var preEditQuoteAuthor = ""
    private var editSubmitting = false
    private val chatMotionState: ChatMotionViewModel by viewModels()
    private var expandedComposer = false
    private var compactInputParent: ViewGroup? = null
    private var compactInputParams: ViewGroup.LayoutParams? = null
    private val deletingMessages = linkedSetOf<String>()
    private val sandEffects = mutableSetOf<ChatSandView>()
    private var actionPopup: ChatMessageActionPopup? = null
    private var lastMessageActionAnchor: View? = null
    /** 上一帧 IME 是否可见，用于弹出时把列表顶到底。 */
    private var imeVisible: Boolean = false
    /** 软刷新轮询只在 started 时跑：页面被 B 盖住后不能继续后台拉会话。 */
    private val pollGate = ChatPollGate()

    /** 当前已应用到 UI 的主题 id；偏好变更后 onResume 对比刷新。 */
    private var appliedThemeId: String? = null
    /** 对方开启「禁止分享」：禁转发 + FLAG_SECURE。 */
    private var peerBlockShare: Boolean = false

    /** 自行处理 inset：顶栏吃状态栏，底栏吃手势导航/IME，内容区可沉浸。 */
    override val fitsSystemWindowInsets = false

    override fun inflateBinding(inflater: LayoutInflater) = ActivityChatBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        sharedLease.acquire()
        if (chatMotionState.pending.isEmpty() && savedInstanceState?.getString("chat.actor") == sessions.userId &&
            savedInstanceState?.getLong("chat.generation", -1L) == sessions.snapshot().generation) {
            // 类型与内容 JSON 必须一起恢复：只存 text 会把图片/语音/闪照重建调用成纯文本。
            for (item in ChatPendingSnapshot.decode(savedInstanceState.getString("chat.pending"))) {
                val type = item.type.ifBlank { "TEXT" }
                val url = runCatching { org.json.JSONObject(item.contentJson).optString("url") }
                    .getOrDefault("")
                val request = ChatOutboundRequest(
                    type = type,
                    text = item.text,
                    url = url,
                    clientMsgId = item.id,
                    targetUserId = intent.getStringExtra(EXTRA_PEER_ID).orEmpty(),
                )
                chatMotionState.pending[item.id] = ChatMotionViewModel.Pending(
                    request,
                    ChatMessage(
                        id = "local:${item.id}",
                        senderId = sessions.userId,
                        type = type,
                        content = item.text,
                        contentJson = item.contentJson,
                        clientMessageId = item.id,
                        createdAt = item.createdAt,
                        deliveryStatus = ChatLocalDelivery.failedForRetry(item.deliveryStatus),
                    ),
                    sessions.snapshot(),
                )
            }
        }
        peerId = intent.getStringExtra(EXTRA_PEER_ID).orEmpty()
        peerAvatarUrl = intent.getStringExtra(EXTRA_PEER_AVATAR).orEmpty()
        convType = intent.getStringExtra(EXTRA_CONV_TYPE).orEmpty()
        // 圈子（FAMILY）已彻底下线：旧入口/深链直接关闭
        if (convType.equals("FAMILY", ignoreCase = true) ||
            !intent.getStringExtra("family_id").isNullOrBlank() ||
            !intent.getStringExtra("im_group_id").isNullOrBlank()
        ) {
            UgbTip.show(binding.root, "圈子功能已下线")
            finish()
            return
        }
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { _, insets ->
            val bars = insets.getInsets(
                WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout(),
            )
            val imeBottom = insets.getInsets(WindowInsetsCompat.Type.ime()).bottom
            val imeOpening = imeBottom > 0 && !imeVisible
            val keepBottom = imeOpening && isNearBottom()
            imeVisible = imeBottom > 0
            // 顶栏：statusBarSpace 撑开，亚克力 match_parent 铺进状态栏
            binding.statusBarSpace.layoutParams = binding.statusBarSpace.layoutParams.also {
                it.height = bars.top
            }
            binding.statusBarSpace.requestLayout()
            // 底栏：禁止用 padding 顶开模糊层（会露出透明手势条）。
            // 亚克力铺满底栏含导航区；navBarSpace 只抬输入内容；IME 用 margin 整体上移。
            binding.bottomChrome.updatePadding(bottom = 0)
            val lp = binding.bottomChrome.layoutParams as android.view.ViewGroup.MarginLayoutParams
            val marginBottom = imeBottom
            if (lp.bottomMargin != marginBottom) {
                lp.bottomMargin = marginBottom
                binding.bottomChrome.layoutParams = lp
            }
            val navH = if (imeBottom > 0) 0 else bars.bottom
            binding.navBarSpace.layoutParams = binding.navBarSpace.layoutParams.also {
                it.height = navH
            }
            binding.navBarSpace.requestLayout()
            window.navigationBarColor = android.graphics.Color.TRANSPARENT
            window.statusBarColor = android.graphics.Color.TRANSPARENT
            if (android.os.Build.VERSION.SDK_INT >= android.os.Build.VERSION_CODES.Q) {
                window.isNavigationBarContrastEnforced = false
                window.isStatusBarContrastEnforced = false
            }
            // 列表底 padding = 底栏高度 + IME 抬升，消息随键盘顶上去（对齐 QQ）
            binding.root.post {
                syncExpandedEditorHeight()
                syncMessageListChromePadding()
                if (keepBottom) scrollToBottom(force = true)
            }
            insets
        }
        ViewCompat.requestApplyInsets(binding.root)
        // Clip the entire acrylic composer (including extension panels), with
        // the lower corners outside its bounds so only the top corners round.
        val composerRadius = 32f * resources.displayMetrics.density
        binding.bottomChrome.outlineProvider = object : android.view.ViewOutlineProvider() {
            override fun getOutline(view: View, outline: android.graphics.Outline) {
                outline.setRoundRect(0, 0, view.width, view.height + composerRadius.toInt(), composerRadius)
            }
        }
        binding.bottomChrome.clipToOutline = true
        // 与 MainActivity 底栏一致：采样消息层 + 白雾亚克力
        binding.topChromeBlur.setupWith(
            target = binding.chatBlurCapture,
            overlay = AcrylicBlurView.CHROME_OVERLAY,
            radiusDp = 52f,
            downsample = 4f,
        )
        binding.bottomChromeBlur.setupWith(
            target = binding.chatBlurCapture,
            overlay = AcrylicBlurView.CHROME_OVERLAY,
            radiusDp = 52f,
            downsample = 4f,
        )
        binding.backButton.setOnClickListener { finish() }
        binding.peerEntry.setOnClickListener { openPeerProfile() }
        binding.moreButton.setOnClickListener {
            openChatSettings.launch(
                android.content.Intent(this, ChatSettingActivity::class.java).apply {
                    putExtra(ChatSettingActivity.EXTRA_PEER_NAME, binding.peerName.text?.toString())
                    putExtra(ChatSettingActivity.EXTRA_PEER_ID, peerId)
                    putExtra(ChatSettingActivity.EXTRA_PEER_AVATAR, peerAvatarUrl)
                    putExtra(ChatSettingActivity.EXTRA_CONV_TYPE, convType)
                    putExtra(ChatSettingActivity.EXTRA_PEER_IM_USER_ID, peerImUserId)
                    putExtra(ChatSettingActivity.EXTRA_CONVERSATION_ID, conversationId)
                },
            )
        }
        binding.voiceCallButton.setOnClickListener { requestTimCall(TimCallClient.Media.Audio) }
        binding.videoCallButton.setOnClickListener { requestTimCall(TimCallClient.Media.Video) }
        binding.searchButton.setOnClickListener { openChatSearch() }
        binding.peerName.text = intent.getStringExtra(EXTRA_PEER_NAME)
            .orEmpty().ifBlank { getString(R.string.chat_title) }
        binding.chatHeaderBar.addOnLayoutChangeListener { _, _, _, _, _, _, _, _, _ ->
            constrainPeerTitleWidth()
        }
        binding.chatHeaderActions.addOnLayoutChangeListener { _, _, _, _, _, _, _, _, _ ->
            constrainPeerTitleWidth()
        }

        binding.messageList.layoutManager = LinearLayoutManager(this).apply { stackFromEnd = true }
        binding.messageList.adapter = adapter
        (binding.messageList.itemAnimator as? androidx.recyclerview.widget.SimpleItemAnimator)?.supportsChangeAnimations = false
        binding.messageList.itemAnimator?.apply { removeDuration = 0; moveDuration = 300; addDuration = 0 }
        binding.bottomChrome.addOnLayoutChangeListener { _, _, top, _, bottom, _, oldTop, _, oldBottom ->
            if (top != oldTop || bottom != oldBottom) {
                syncExpandedEditorHeight()
                syncMessageListChromePadding()
                if (followOwnTail) scrollToBottom(force = true)
            }
        }
        binding.topChrome.addOnLayoutChangeListener { _, _, _, _, bottom, _, _, _, oldBottom ->
            if (bottom != oldBottom) syncMessageListChromePadding()
        }
        binding.root.post { syncMessageListChromePadding() }
        setupScrollToBottom()

        setupInputBar()
        if (savedInstanceState?.getBoolean("chat.expanded") == true) setComposerExpanded(true)
        quoteDraft = savedInstanceState?.getString("chat.quote").orEmpty()
        quoteAuthorDraft = savedInstanceState?.getString("chat.quoteAuthor").orEmpty()
        if (quoteDraft.isNotBlank()) renderQuoteComposer()
        savedInstanceState?.takeIf { it.getString("chat.actor") == sessions.userId && it.getLong("chat.generation", -1L) == sessions.snapshot().generation }?.getString("chat.edit.id")?.let { id ->
            editingMessage = ChatMessage(id = id, senderId = sessions.userId,
                content = savedInstanceState.getString("chat.edit.content").orEmpty(),
                contentJson = savedInstanceState.getString("chat.edit.json").orEmpty(), deliveryStatus = "SENT")
            preEditDraft = savedInstanceState.getString("chat.edit.originalDraft").orEmpty()
            preEditQuote = savedInstanceState.getString("chat.edit.originalQuote").orEmpty()
            preEditQuoteAuthor = savedInstanceState.getString("chat.edit.originalQuoteAuthor").orEmpty()
            syncEditUi()
        }
        setupMessageActionsUi()
        applyChatBackground()
        applyChatTheme(force = true)
        // 进页立刻：有暖缓存先画，否则马上出骨架，避免「空白等网络」
        prepareInitialHistoryPaint()
        loadPeerAndHistory()
        bindTimSession()
        loadUserStickers()
        consumeFocusMessageExtra(intent)
    }

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        setIntent(intent)
        consumeFocusMessageExtra(intent)
    }

    override fun onConfigurationChanged(newConfig: Configuration) {
        super.onConfigurationChanged(newConfig)
    }

    override fun onStart() {
        super.onStart()
        pollGate.onStart()
    }

    override fun onStop() {
        pollGate.onStop()
        super.onStop()
    }

    override fun onResume() {
        super.onResume()
        retryPendingFlashBurns()
        applyChatBackground()
        applyChatTheme()
        startPresencePolling()
        refreshPeerBlockShare()
    }

    override fun onPause() {
        presencePollJob?.cancel()
        presencePollJob = null
        typingEmitter.stop()
        super.onPause()
    }

    /** 从 ChatPrefs 读取主题 id 并刷新 chrome / 气泡 / 已读回执 / 菜单色。 */
    private fun applyChatTheme(force: Boolean = false) {
        val id = ChatPrefs.themeId
        if (!force && id == appliedThemeId) return
        appliedThemeId = id
        val palette = ChatThemePalette.byId(id)
        ChatThemeApplier.apply(binding, palette)
        adapter.chatTheme = palette
        // 已读双勾等绑定在 ViewHolder，必须刷列表才能跟主题
        adapter.notifyDataSetChanged()
    }

    private fun activeTheme(): ChatThemePalette =
        appliedThemeId?.let { ChatThemePalette.byId(it) } ?: ChatThemePalette.current()

    private fun openChatSearch() {
        if (conversationId.isBlank()) {
            UgbTip.show(binding.root, R.string.chat_search_jump_missing)
            return
        }
        openChatSearch.launch(
            Intent(this, ChatHistorySearchActivity::class.java)
                .putExtra(ChatHistorySearchActivity.EXTRA_CONVERSATION_ID, conversationId)
                .putExtra(ChatHistorySearchActivity.EXTRA_PEER_ID, peerId)
                .putExtra(
                    ChatHistorySearchActivity.EXTRA_TITLE,
                    binding.peerName.text?.toString().orEmpty(),
                ),
        )
    }

    /**
     * 顶栏昵称仍相对整栏居中（§5.6），但 maxWidth 夹在左右控件内侧，
     * 超长以省略号收尾，避免盖住通话/搜索图标。
     */
    private fun constrainPeerTitleWidth() {
        val bar = binding.chatHeaderBar
        val actions = binding.chatHeaderActions
        if (bar.width <= 0) return
        val leftOcc = binding.backButton.right.coerceAtLeast(binding.backButton.width)
        val rightOcc = if (actions.width > 0 && actions.left > 0) {
            (bar.width - actions.left).coerceAtLeast(actions.width)
        } else {
            actions.width.coerceAtLeast((40 * resources.displayMetrics.density).toInt())
        }
        val side = maxOf(leftOcc, rightOcc)
        val gap = (8 * resources.displayMetrics.density).toInt()
        val minW = (72 * resources.displayMetrics.density).toInt()
        val max = (bar.width - 2 * side - gap).coerceAtLeast(minW)
        if (binding.peerName.maxWidth == max) return
        // 只约束 TextView：超长省略；父级仍 wrap + gravity center，标题相对整栏居中。
        binding.peerName.maxWidth = max
        binding.onlineStatus.maxWidth = max
        binding.peerName.requestLayout()
    }

    private fun consumeFocusMessageExtra(source: Intent?) {
        val messageId = source?.getStringExtra(EXTRA_FOCUS_MESSAGE_ID)?.trim().orEmpty()
        if (messageId.isBlank()) return
        source?.removeExtra(EXTRA_FOCUS_MESSAGE_ID)
        focusMessage(messageId)
    }

    /** 搜索结果回跳：必要时翻历史页，再滚到目标气泡并高亮。 */
    private fun focusMessage(messageId: String) {
        followOwnTail = false
        val targetId = messageId.trim()
        if (targetId.isBlank()) return
        lifecycleScope.launch {
            var index = indexOfMessageRow(targetId)
            if (index < 0) {
                val loaded = ensureMessageInList(targetId)
                if (!loaded) {
                    UgbTip.show(binding.root, R.string.chat_search_jump_missing)
                    return@launch
                }
                index = indexOfMessageRow(targetId)
            }
            if (index < 0) {
                UgbTip.show(binding.root, R.string.chat_search_jump_missing)
                return@launch
            }
            atBottom = false
            binding.messageList.stopScroll()
            binding.messageList.scrollToPosition(index)
            binding.messageList.post {
                val lm = binding.messageList.layoutManager as? LinearLayoutManager
                lm?.scrollToPositionWithOffset(index, (binding.messageList.height * 0.35f).toInt())
                binding.messageList.postDelayed({
                    val holder = binding.messageList.findViewHolderForAdapterPosition(index)
                    flashMessageHighlight(holder?.itemView)
                }, 80L)
            }
        }
    }

    private fun indexOfMessageRow(messageId: String): Int {
        return adapter.currentList.indexOfFirst {
            it is ChatRow.Message && it.message.id == messageId
        }
    }

    private suspend fun ensureMessageInList(messageId: String): Boolean {
        if (conversationId.isBlank()) return false
        val collected = LinkedHashMap<String, ChatMessage>()
        latestChatRows.filterIsInstance<ChatRow.Message>().forEach { row ->
            val key = row.message.id.ifBlank { row.message.clientMessageId }
            if (key.isNotBlank()) collected[key] = row.message
        }
        if (collected.containsKey(messageId)) return true
        var before: String? = collected.values
            .mapNotNull { it.id.toLongOrNull() }
            .minOrNull()
            ?.toString()
        var pages = 0
        while (pages < 30 && !collected.containsKey(messageId)) {
            pages++
            val page = runCatchingCancellable {
                api.chatMessages(conversationId, beforeId = before, limit = 50).data
            }.getOrNull() ?: break
            if (page.items.isEmpty()) break
            var added = 0
            for (msg in page.items) {
                val key = msg.id.ifBlank { msg.clientMessageId }
                if (key.isNotBlank() && collected.putIfAbsent(key, msg) == null) added++
            }
            val oldestId = page.items.minByOrNull { it.id.toLongOrNull() ?: Long.MAX_VALUE }?.id
            if (!page.hasMore || oldestId.isNullOrBlank() || oldestId == before || added == 0) break
            before = oldestId
        }
        if (!collected.containsKey(messageId)) return false
        val ordered = collected.values.sortedBy { it.id.toLongOrNull() ?: 0L }
        val card = latestChatRows.filterIsInstance<ChatRow.PeerCard>().firstOrNull()
        renderList(
            profile = card?.profile,
            trends = card?.trends.orEmpty(),
            messages = ordered,
        )
        // wait for submitList commit
        delay(40L)
        return indexOfMessageRow(messageId) >= 0
    }

    private fun flashMessageHighlight(target: View?) {
        val view = target ?: return
        // ViewOverlay 盖在复杂气泡（邀请卡等）之上，主题色闪一下对齐微信/Telegram
        val accent = androidx.core.graphics.ColorUtils.setAlphaComponent(activeTheme().accent, 0x66)
        fun paint() {
            if (view.width <= 0 || view.height <= 0) {
                view.post { paint() }
                return
            }
            val drawable = ColorDrawable(accent).apply {
                setBounds(0, 0, view.width, view.height)
            }
            view.overlay.clear()
            view.overlay.add(drawable)
            view.postDelayed({
                view.overlay.remove(drawable)
            }, 1200L)
        }
        paint()
    }

    /** 消息可滚入顶/底亚克力下方；IME 抬升计入底 padding，避免键盘遮挡末条。 */
    private fun syncMessageListChromePadding() {
        val top = binding.topChrome.height.coerceAtLeast(0)
        val chromeH = binding.bottomChrome.height.coerceAtLeast(0)
        val imeLift = (binding.bottomChrome.layoutParams as? android.view.ViewGroup.MarginLayoutParams)
            ?.bottomMargin?.coerceAtLeast(0) ?: 0
        // Deletion may leave a bounded gap below the last bubble so lower rows can
        // move upward instead of RecyclerView pulling older history down to fill it.
        val composerGap = (5 * resources.displayMetrics.density + .5f).toInt()
        val capacity = (binding.messageList.height - top - chromeH - imeLift - composerGap -
            (48 * resources.displayMetrics.density).toInt()).coerceAtLeast(0)
        deletionTailGapPx = deletionTailGapPx.coerceIn(0, capacity)
        val bottom = chromeH + imeLift + composerGap + deletionTailGapPx
        if (binding.messageList.paddingTop == top && binding.messageList.paddingBottom == bottom) {
            syncScrollToBottomButtonMargin(bottom)
            return
        }
        binding.messageList.setPadding(
            binding.messageList.paddingLeft,
            top,
            binding.messageList.paddingRight,
            bottom,
        )
        binding.messageList.clipToPadding = false
        syncScrollToBottomButtonMargin(bottom)
    }

    private fun syncScrollToBottomButtonMargin(listBottomPadding: Int) {
        val lp = binding.scrollToBottomButton.layoutParams as? android.widget.FrameLayout.LayoutParams
            ?: return
        // 贴在底栏上方，而不是贴屏幕底（否则键盘弹出后会被挡住）
        val margin = (listBottomPadding + 8 * resources.displayMetrics.density).toInt()
        if (lp.bottomMargin == margin) return
        lp.bottomMargin = margin
        binding.scrollToBottomButton.layoutParams = lp
    }

    /** 按会话加载本地聊天背景；会员专属，过期后不展示自定义图。 */
    private fun applyChatBackground() {
        val path = ge.mo.lin.common.prefs.ChatBackgroundStore.path(conversationId)
        if (path.isNullOrBlank()) {
            binding.chatBackground.setImageDrawable(null)
            binding.chatBackground.visibility = View.GONE
            return
        }
        lifecycleScope.launch {
            val active = ge.mo.lin.common.ui.VipGate.isActive()
            if (!active) {
                binding.chatBackground.setImageDrawable(null)
                binding.chatBackground.visibility = View.GONE
                return@launch
            }
            binding.chatBackground.visibility = View.VISIBLE
            binding.chatBackground.load(java.io.File(path)) {
                crossfade(true)
                placeholder(android.R.color.transparent)
                error(android.R.color.transparent)
            }
        }
    }

    private fun setupMessageActionsUi() {
        binding.quoteClose.setOnClickListener { clearQuote() }
        binding.multiSelectCancel.setOnClickListener { exitMultiSelect() }
        binding.multiSelectForward.setOnClickListener { forwardSelectedMessages() }
        binding.multiSelectDelete.setOnClickListener { deleteSelectedMessages() }
    }

    private fun requestTimCall(media: TimCallClient.Media) {
        lifecycleScope.launch {
            if (media == TimCallClient.Media.Video) {
                val (allowed, hint) = ge.mo.lin.common.ui.VipGate.videoAllowed(peerId)
                if (!allowed) {
                    val message = hint.ifBlank { getString(R.string.vip_gate_video) }
                    ge.mo.lin.ui.common.UgbDialog.confirm(
                        context = this@ChatActivity,
                        title = getString(R.string.vip_gate_title),
                        message = message,
                        positiveText = getString(R.string.vip_gate_cta),
                        onPositive = { _ -> ge.mo.lin.common.ui.VipGate.openVip(this@ChatActivity) },
                    )
                    return@launch
                }
            }
            if (!ChatPrefs.askBeforeCall) {
                startTimCall(media)
                return@launch
            }
            val msg = if (media == TimCallClient.Media.Video) {
                R.string.chat_call_confirm_video
            } else {
                R.string.chat_call_confirm_audio
            }
            UgbDialog.Builder(this@ChatActivity)
                .setMessage(msg)
                .setNegativeButton(R.string.common_cancel)
                .setPositiveButton(R.string.common_ok) { startTimCall(media) }
                .show()
        }
    }

    private fun startTimCall(media: TimCallClient.Media) {
        if (peerId.isBlank() && peerImUserId.isBlank()) {
            UgbTip.show(binding.root, R.string.chat_call_peer_missing)
            return
        }
        lifecycleScope.launch {
            runCatching {
                TimChatClient.ensureLoggedIn(this@ChatActivity)
                if (peerId.isNotBlank()) {
                    runCatchingCancellable {
                        api.ensureImAccounts(
                            ge.mo.lin.common.network.ImEnsureAccountsRequest(listOf(peerId)),
                        )
                    }
                }
                var wire = peerImUserId
                if (wire.isBlank()) {
                    val me = api.imCredential()
                    wire = TimChatClient.peerWireUserId(me.userId, peerId)
                    peerImUserId = wire
                }
                TimCallClient.startCall(this@ChatActivity, listOf(wire), media)
            }.onFailure {
                UgbTip.show(binding.root, ApiErrorMapper.message(it))
            }
        }
    }

    private fun handleMessageDoubleTap(message: ChatMessage) {
        when (ChatPrefs.doubleTapAction) {
            ChatPrefs.DoubleTapAction.NONE -> Unit
            ChatPrefs.DoubleTapAction.REPLY -> quoteMessage(message, null)
            ChatPrefs.DoubleTapAction.REPEAT -> repeatOrFillMessage(message)
        }
    }

    private fun repeatOrFillMessage(message: ChatMessage) {
        if (message.senderId == sessions.userId) {
            resendOwnMessage(message)
            return
        }
        val body = ChatQuoteFormat.plainBody(message.content).trim()
        if (body.isBlank()) return
        binding.messageInput.setText(body)
        binding.messageInput.setSelection(binding.messageInput.text?.length ?: 0)
        binding.messageInput.requestFocus()
    }

    private fun resendOwnMessage(message: ChatMessage) {
        val type = message.type.orEmpty()
        when {
            type.equals("AUDIO", true) || type.equals("VOICE", true) ||
                message.content.contains("[语音]") -> {
                val url = Regex("""https?://\S+|/?api/\S+""")
                    .find(message.content.substringAfter("[语音]", message.content))
                    ?.value
                    ?: return
                val resolved = ge.mo.lin.common.security.OutboundUrlPolicy.httpUrl(
                    ge.mo.lin.common.config.MediaUrl.resolve(url) ?: url,
                ) ?: return
                val sec = Regex("""(\d+)″""").find(message.content)?.groupValues?.getOrNull(1)?.toIntOrNull() ?: 1
                lifecycleScope.launch {
                    sendViaTim(
                        ChatOutboundRequest(
                            type = "AUDIO",
                            text = "[语音] ${sec}″",
                            url = resolved,
                            durationMs = sec * 1000,
                            clientMsgId = newClientMsgId(),
                            targetUserId = peerId,
                        ),
                    )
                }
            }
            type.equals("IMAGE", true) -> {
                val url = Regex("""https?://\S+|/?api/\S+""").find(message.content)?.value
                    ?: runCatching {
                        org.json.JSONObject(message.contentJson).optString("url")
                    }.getOrNull()?.takeIf { it.isNotBlank() }
                    ?: return
                val resolved = ge.mo.lin.common.security.OutboundUrlPolicy.httpUrl(
                    ge.mo.lin.common.config.MediaUrl.resolve(url) ?: url,
                ) ?: return
                lifecycleScope.launch {
                    sendViaTim(
                        ChatOutboundRequest(
                            type = "IMAGE",
                            text = "[图片] $resolved",
                            url = resolved,
                            clientMsgId = newClientMsgId(),
                            targetUserId = peerId,
                        ),
                    )
                }
            }
            else -> {
                val text = ChatQuoteFormat.plainBody(message.content).ifBlank { message.content }.trim()
                if (text.isBlank()) return
                binding.messageInput.setText(text)
                binding.messageInput.setSelection(text.length)
                send()
            }
        }
    }

    private fun showMessageActionPopup(message: ChatMessage, anchor: View, imageUrl: String?) {
        if (multiSelectMode) {
            toggleMessageSelection(message.id)
            return
        }
        lastMessageActionAnchor = anchor
        actionPopup?.dismiss()
        actionPopup = ChatMessageActionPopup(
            context = this,
            hasImage = !imageUrl.isNullOrBlank(),
            hasLocalMedia = false,
            canEdit = canEditMessage(message),
            canForward = !peerBlockShare && canForwardMessage(message),
            allowExternalShare = !peerBlockShare,
            onAction = { action -> handleMessageAction(action, message, imageUrl) },
        ).also { it.showAbove(anchor) }
    }

    private fun refreshPeerBlockShare() {
        val target = peerId.trim()
        if (target.isBlank() || target == sessions.userId) {
            applyPeerBlockShare(false)
            return
        }
        lifecycleScope.launch {
            val result = runCatching { api.vipPeerPrivacy(target).data.blockShare }
            val blocked = result.getOrDefault(false)
            android.util.Log.i(
                "UgbBlockShare",
                "peer=$target blocked=$blocked ok=${result.isSuccess} err=${result.exceptionOrNull()?.message}",
            )
            applyPeerBlockShare(blocked)
        }
    }

    private fun applyPeerBlockShare(blocked: Boolean) {
        peerBlockShare = blocked
        if (blocked) {
            window.addFlags(WindowManager.LayoutParams.FLAG_SECURE)
        } else {
            window.clearFlags(WindowManager.LayoutParams.FLAG_SECURE)
        }
        android.util.Log.i(
            "UgbBlockShare",
            "applied blocked=$blocked flags=${window.attributes.flags and WindowManager.LayoutParams.FLAG_SECURE}",
        )
        if (multiSelectMode) {
            updateMultiSelectBar()
        }
    }

    private fun showReactionPicker(message: ChatMessage) {
        if (message.id.isBlank() || message.id.startsWith("local:") || conversationId.isBlank()) {
            UgbTip.show(binding.root, R.string.chat_action_react_fail)
            return
        }
        val anchor = lastMessageActionAnchor?.takeIf { it.isAttachedToWindow } ?: binding.messageList
        ChatReactionPicker(this) { emoji ->
            toggleMessageReaction(message, emoji)
        }.showNear(anchor)
    }

    private fun toggleMessageReaction(message: ChatMessage, emoji: String) {
        if (message.id.isBlank() || message.id.startsWith("local:") || conversationId.isBlank()) {
            UgbTip.show(binding.root, R.string.chat_action_react_fail)
            return
        }
        lifecycleScope.launch {
            runCatching {
                val envelope = api.toggleChatReaction(
                    conversationId,
                    message.id,
                    ge.mo.lin.common.network.ChatReactionRequest(emoji),
                )
                envelope.data.reactions
            }.onSuccess { reactions ->
                applyLocalReactions(message.id, reactions)
            }.onFailure { err ->
                android.util.Log.e(
                    "UgbReaction",
                    "toggle fail conv=$conversationId msg=${message.id} emoji=$emoji",
                    err,
                )
                val detail = ApiErrorMapper.message(err)
                UgbTip.show(
                    binding.root,
                    if (detail.isNotBlank() && detail != getString(R.string.chat_action_react_fail)) {
                        detail
                    } else {
                        getString(R.string.chat_action_react_fail)
                    },
                )
            }
        }
    }

    private fun applyLocalReactions(
        messageId: String,
        reactions: List<ge.mo.lin.common.network.ChatReactionItem>,
    ) {
        val updated = latestChatRows.map { row ->
            if (row is ChatRow.Message && row.message.id == messageId) {
                row.copy(message = row.message.copy(reactions = reactions))
            } else {
                row
            }
        }
        latestChatRows = updated
        chatRowsVersion++
        adapter.submitList(updated.toList())
    }

    /** 闪照/语音只能转成占位文案，禁止转发。 */
    private fun canForwardMessage(message: ChatMessage): Boolean {
        val type = message.type.trim().uppercase()
        if (type == "FLASH" || type == "FLASH_IMAGE" || type == "AUDIO" || type == "VOICE") return false
        if (type == "IMAGE") {
            val flash = runCatching {
                org.json.JSONObject(message.contentJson).optBoolean("flash")
            }.getOrDefault(false)
            if (flash) return false
        }
        val raw = message.content
        if (raw.contains("[闪照]") || raw.contains("[语音]") || raw.contains("[语音消息]")) return false
        return true
    }

    private fun handleMessageAction(
        action: ChatMessageActionPopup.Action,
        message: ChatMessage,
        imageUrl: String?,
    ) {
        when (action) {
            ChatMessageActionPopup.Action.COPY -> copyMessage(message, imageUrl)
            ChatMessageActionPopup.Action.FORWARD -> forwardMessage(message, imageUrl)
            ChatMessageActionPopup.Action.DELETE -> deleteOneMessage(message)
            ChatMessageActionPopup.Action.MULTI -> enterMultiSelect(message.id)
            ChatMessageActionPopup.Action.QUOTE -> quoteMessage(message, imageUrl)
            ChatMessageActionPopup.Action.REACT -> showReactionPicker(message)
            ChatMessageActionPopup.Action.COLLECT -> {
                if (!imageUrl.isNullOrBlank()) confirmCollectSticker(imageUrl)
            }
            ChatMessageActionPopup.Action.REPEAT -> plusOneMessage(message, imageUrl)
            ChatMessageActionPopup.Action.COPY_PHOTO -> copyMessage(message, imageUrl)
            ChatMessageActionPopup.Action.OPEN_EXTERNAL -> {
                if (peerBlockShare) {
                    UgbTip.show(binding.root, R.string.chat_peer_block_share)
                    return
                }
                if (!imageUrl.isNullOrBlank()) {
                    val safeUrl = ge.mo.lin.common.security.ExternalImageUrlPolicy.httpsUrl(imageUrl)
                    if (safeUrl == null) {
                        UgbTip.show(binding.root, "图片链接不安全，仅支持 HTTPS 安全链接")
                        return
                    }
                    runCatching {
                        startActivity(
                            android.content.Intent(
                                android.content.Intent.ACTION_VIEW,
                                android.net.Uri.parse(safeUrl),
                            ),
                        )
                    }.onFailure {
                        UgbTip.show(binding.root, "暂时无法打开图片，请检查是否有可用的查看应用")
                    }
                }
            }
            ChatMessageActionPopup.Action.EDIT -> beginEditMessage(message)
            ChatMessageActionPopup.Action.SCAN_QR -> scanMessageQr(imageUrl)
            ChatMessageActionPopup.Action.CLEAR_LOCAL -> {
                if (!imageUrl.isNullOrBlank()) {
                    lifecycleScope.launch {
                        ChatMediaActions.clearCoilDiskForUrl(this@ChatActivity, imageUrl)
                        UgbTip.show(binding.root, R.string.chat_action_local_cleared)
                    }
                }
            }
        }
    }

    private fun canEditMessage(message: ChatMessage): Boolean =
        ChatTextEditPolicy.canEdit(message, sessions.userId)

    private fun beginEditMessage(message: ChatMessage) {
        if (!canEditMessage(message) || editSubmitting) return
        if (editingMessage == null) {
            preEditDraft = binding.messageInput.text?.toString().orEmpty()
            preEditQuote = quoteDraft
            preEditQuoteAuthor = quoteAuthorDraft
        }
        if (voiceMode) toggleVoiceMode()
        editingMessage = message
        quoteDraft = ""
        quoteAuthorDraft = ""
        binding.messageInput.setText(message.content)
        binding.messageInput.setSelection(binding.messageInput.length())
        syncEditUi()
        binding.messageInput.requestFocus()
        binding.messageInput.post {
            (getSystemService(INPUT_METHOD_SERVICE) as? android.view.inputmethod.InputMethodManager)
                ?.showSoftInput(binding.messageInput, android.view.inputmethod.InputMethodManager.SHOW_IMPLICIT)
        }
    }

    private fun syncEditUi() {
        val editing = editingMessage != null
        binding.sendButton.text = if (editing) "保存" else "发送"
        binding.sendButton.isEnabled = !editSubmitting && !binding.messageInput.text.isNullOrBlank()
        binding.quoteClose.isEnabled = !editSubmitting
        binding.messageInput.isEnabled = !editSubmitting
        binding.btnEmoji.isEnabled = !editSubmitting
        listOf(binding.btnAudio, binding.btnImg, binding.btnGame, binding.btnGift).forEach { it.isEnabled = !editing }
        val density = resources.displayMetrics.density
        binding.quoteBar.setBackgroundColor(android.graphics.Color.TRANSPARENT)
        binding.quoteBar.setPadding(
            (12 * density).toInt(),
            ((if (editing) 4 else 6) * density).toInt(),
            (12 * density).toInt(),
            ((if (editing) 0 else 2) * density).toInt(),
        )
        val theme = activeTheme()
        if (editing) {
            binding.quoteCard.setBackgroundResource(android.R.color.transparent)
            binding.quoteIndicator.isVisible = false
            binding.quoteAuthor.isVisible = false
            binding.quoteBar.isVisible = true
            binding.quotePreview.maxLines = 1
            binding.quotePreview.setTextColor(theme.accent)
            binding.quotePreview.text = if (editSubmitting) "保存中…" else "编辑消息"
            binding.quoteClose.contentDescription = "取消编辑"
        } else {
            binding.quoteCard.setBackgroundResource(R.drawable.bg_chat_quote_composer)
            ChatThemeApplier.tintQuoteCard(binding.quoteCard, theme)
            binding.quotePreview.maxLines = 2
            binding.quotePreview.setTextColor(theme.onButton)
            binding.quoteClose.contentDescription = getString(R.string.chat_action_multi_exit)
            renderQuoteComposer()
        }
    }

    private fun cancelEditMessage() {
        if (editingMessage == null || editSubmitting) return
        editingMessage = null
        quoteDraft = preEditQuote
        quoteAuthorDraft = preEditQuoteAuthor
        binding.messageInput.setText(preEditDraft)
        binding.messageInput.setSelection(binding.messageInput.length())
        binding.quoteClose.contentDescription = getString(R.string.chat_action_multi_exit)
        preEditDraft = ""
        preEditQuote = ""
        preEditQuoteAuthor = ""
        syncEditUi()
    }

    private fun renderQuoteComposer() {
        if (editingMessage != null) return
        val show = quoteDraft.isNotBlank()
        binding.quoteBar.isVisible = show
        if (!show) return
        val theme = activeTheme()
        binding.quoteCard.setBackgroundResource(R.drawable.bg_chat_quote_composer)
        ChatThemeApplier.tintQuoteCard(binding.quoteCard, theme)
        binding.quoteIndicator.isVisible = true
        binding.quoteAuthor.isVisible = quoteAuthorDraft.isNotBlank()
        binding.quoteAuthor.text = quoteAuthorDraft
        binding.quoteAuthor.setTextColor(theme.accent)
        binding.quotePreview.text = quoteDraft
        binding.quotePreview.setTextColor(theme.onButton)
    }

    private fun saveEditedMessage() {
        val target = editingMessage ?: return
        val text = ge.mo.lin.common.security.SensitiveWords.mask(
            this,
            binding.messageInput.text?.toString().orEmpty().trim(),
        )
        if (editSubmitting || text.isEmpty()) return
        if (text.codePointCount(0, text.length) > 4000 || text.toByteArray(Charsets.UTF_8).size > 12000) {
            UgbTip.show(binding.root, "消息最多4000字，内容过长请缩短后保存")
            return
        }
        val revision = runCatching { org.json.JSONObject(target.contentJson).optLong("editedRevision", 0) }.getOrDefault(0)
        val origin = sessions.snapshot()
        editSubmitting = true
        chatRowsVersion++ // An older in-flight history response must not undo this edit.
        syncEditUi()
        lifecycleScope.launch {
            try {
                val updated = ge.mo.lin.common.network.SessionIntent.run(origin) {
                    api.editChatText(conversationId, target.id,
                        ge.mo.lin.common.network.ChatEditRequest(text, revision)).data
                }
                if (sessions.snapshot().generation != origin.generation || isDestroyed) return@launch
                val card = latestChatRows.filterIsInstance<ChatRow.PeerCard>().firstOrNull()
                val rows = latestChatRows.filterIsInstance<ChatRow.Message>().map { if (it.message.id == updated.id) updated else it.message }
                renderList(card?.profile, card?.trends.orEmpty(), rows)
                editSubmitting = false
                cancelEditMessage()
                // 编辑接口不推 TIM：唤醒对方立刻拉最新正文（含任务清单勾选）
                notifyPeerMessageRefresh(updated.id)
            } catch (cancelled: kotlinx.coroutines.CancellationException) {
                throw cancelled
            } catch (error: Exception) {
                if (sessions.snapshot().generation == origin.generation && !isDestroyed) {
                    UgbTip.show(binding.root, ApiErrorMapper.message(error))
                }
            } finally {
                editSubmitting = false
                if (!isDestroyed) syncEditUi()
            }
        }
    }

    /**
     * 任务清单勾选：仅发送方可点。
     * - 本地先乐观更新勾选（busy 期间禁止软刷新回滚）
     * - edit 成功后以服务端为准，并 TIM 轻量唤醒对方立刻拉历史
     * - 失败则强制拉历史恢复
     */
    private fun toggleTaskListItem(message: ChatMessage, index: Int) {
        if (conversationId.isBlank() || isDestroyed) return
        if (message.senderId != sessions.userId) return
        if (message.id.isBlank() || message.id.startsWith("local:")) return
        if (message.deliveryStatus.startsWith("LOCAL_")) return
        if (index < 0) return
        if (!taskToggleBusy.add(message.id)) return
        val source = ChatTaskList.normalize(message.content)
        if (ChatTaskList.parsePure(source) == null) {
            taskToggleBusy.remove(message.id)
            return
        }
        val toggled = ChatTaskList.toggle(source, index)
        if (toggled == null) {
            taskToggleBusy.remove(message.id)
            return
        }
        // 与编辑消息一致：先本地脱敏，且脱敏后仍须是合法清单
        val masked = ge.mo.lin.common.security.SensitiveWords.mask(this, toggled)
        val next = when {
            ChatTaskList.parsePure(masked) != null -> ChatTaskList.normalize(masked)
            else -> toggled
        }
        if (next == source) {
            taskToggleBusy.remove(message.id)
            return
        }
        val revision = runCatching {
            org.json.JSONObject(message.contentJson).optLong("editedRevision", 0)
        }.getOrDefault(0L).coerceAtLeast(0L)
        val origin = sessions.snapshot()
        // 乐观更新：发送方立刻看到勾选
        applyLocalTaskListContent(message.id, next, provisionalRevision = revision + 1)
        chatRowsVersion++
        lifecycleScope.launch {
            try {
                val updated = ge.mo.lin.common.network.SessionIntent.run(origin) {
                    api.editChatText(
                        conversationId,
                        message.id,
                        ge.mo.lin.common.network.ChatEditRequest(next, revision),
                    ).data
                }
                if (sessions.snapshot().generation != origin.generation || isDestroyed) return@launch
                val card = latestChatRows.filterIsInstance<ChatRow.PeerCard>().firstOrNull()
                val rows = latestChatRows.filterIsInstance<ChatRow.Message>()
                    .map { if (it.message.id == updated.id) updated else it.message }
                renderList(card?.profile, card?.trends.orEmpty(), rows)
                // 唤醒对方会话立刻 refresh（编辑接口本身不推 TIM）
                notifyPeerMessageRefresh(updated.id)
            } catch (cancelled: kotlinx.coroutines.CancellationException) {
                throw cancelled
            } catch (error: Exception) {
                // 先解锁，否则 refresh 会被 busy 短路，乐观态无法回滚
                taskToggleBusy.remove(message.id)
                if (sessions.snapshot().generation == origin.generation && !isDestroyed) {
                    UgbTip.show(binding.root, ApiErrorMapper.message(error))
                    refreshMessagesFromServer(scroll = false)
                }
            } finally {
                taskToggleBusy.remove(message.id)
            }
        }
    }

    private fun applyLocalTaskListContent(
        messageId: String,
        text: String,
        provisionalRevision: Long,
    ) {
        val updated = latestChatRows.map { row ->
            if (row !is ChatRow.Message || row.message.id != messageId) return@map row
            val json = runCatching {
                org.json.JSONObject(row.message.contentJson.ifBlank { "{}" }).apply {
                    put("text", text)
                    put("editedRevision", provisionalRevision.coerceAtLeast(1L))
                    put(
                        "editedAt",
                        java.text.SimpleDateFormat("yyyy-MM-dd'T'HH:mm:ss.SSS'Z'", Locale.US)
                            .apply { timeZone = TimeZone.getTimeZone("UTC") }
                            .format(Date()),
                    )
                }.toString()
            }.getOrDefault(row.message.contentJson)
            row.copy(message = row.message.copy(content = text, contentJson = json))
        }
        latestChatRows = updated
        adapter.submitList(updated.toList())
    }

    /** 轻量自定义消息：只为触发对方 onRecv → 拉历史；不落库气泡。仅单聊 C2C。 */
    private suspend fun notifyPeerMessageRefresh(messageId: String) {
        if (messageId.isBlank() || peerImUserId.isBlank()) return
        val payload = org.json.JSONObject()
            .put("type", "ugb_chat_refresh")
            .put("messageId", messageId)
            .toString()
            .toByteArray(Charsets.UTF_8)
        runCatching {
            TimChatClient.sendCustomC2C(
                peerImUserId,
                payload,
                "ugb_chat_refresh",
                "",
            )
        }
    }

    /** 在当前会话再次发送同样内容（+1），不弹转发选人。 */
    private fun plusOneMessage(message: ChatMessage, imageUrl: String?) {
        if (conversationId.isBlank()) {
            UgbTip.show(binding.root, R.string.chat_action_repeat_fail)
            return
        }
        lifecycleScope.launch {
            val req = when {
                !imageUrl.isNullOrBlank() -> ChatOutboundRequest(
                    type = "IMAGE",
                    text = "[图片]",
                    url = imageUrl,
                    clientMsgId = newClientMsgId(),
                    targetUserId = peerId,
                )
                message.type.equals("AUDIO", true) || message.type.equals("VOICE", true) ||
                    message.content.contains("[语音]") -> {
                    val url = ChatMediaActions.extractMediaUrl(message.content)
                    if (url.isBlank()) {
                        UgbTip.show(binding.root, R.string.chat_action_repeat_fail)
                        return@launch
                    }
                    val duration = Regex("""(\d+)″""")
                        .find(message.content)?.groupValues?.getOrNull(1)?.toIntOrNull()
                        ?.times(1000) ?: 1000
                    ChatOutboundRequest(
                        type = "AUDIO",
                        text = "[语音]",
                        url = url,
                        durationMs = duration.coerceAtLeast(1000),
                        clientMsgId = newClientMsgId(),
                        targetUserId = peerId,
                    )
                }
                else -> {
                    val text = sanitizePreview(message.content).ifBlank { message.content }.trim()
                    if (text.isBlank()) {
                        UgbTip.show(binding.root, R.string.chat_action_repeat_fail)
                        return@launch
                    }
                    ChatOutboundRequest(
                        type = "TEXT",
                        text = text,
                        clientMsgId = newClientMsgId(),
                        targetUserId = peerId,
                    )
                }
            }
            if (sendViaTim(req)) {
                UgbTip.show(binding.root, R.string.chat_action_repeat_ok)
            }
        }
    }

    private fun scanMessageQr(imageUrl: String?) {
        if (imageUrl.isNullOrBlank()) {
            UgbTip.show(binding.root, R.string.chat_action_scan_qr_empty)
            return
        }
        lifecycleScope.launch {
            val text = ChatMediaActions.decodeQr(this@ChatActivity, imageUrl)
            if (text.isNullOrBlank()) {
                UgbTip.show(binding.root, R.string.chat_action_scan_qr_empty)
                return@launch
            }
            val isUrl = text.startsWith("http://", ignoreCase = true) ||
                text.startsWith("https://", ignoreCase = true)
            val builder = UgbDialog.Builder(this@ChatActivity)
                .setTitle(getString(R.string.chat_action_scan_qr_title))
                .setMessage(text)
                .setNegativeButton(android.R.string.cancel)
            if (isUrl) {
                builder.setPositiveButton(getString(R.string.chat_action_scan_qr_open)) {
                    runCatching {
                        startActivity(Intent(Intent.ACTION_VIEW, android.net.Uri.parse(text)))
                    }.onFailure {
                        WebViewActivity.start(this@ChatActivity, text, getString(R.string.chat_action_scan_qr_title))
                    }
                }
                builder.setNeutralButton(getString(R.string.chat_action_scan_qr_copy)) {
                    val cm = getSystemService(CLIPBOARD_SERVICE) as android.content.ClipboardManager
                    cm.setPrimaryClip(android.content.ClipData.newPlainText("qr", text))
                    UgbTip.show(binding.root, R.string.chat_action_copied)
                }
            } else {
                builder.setPositiveButton(getString(R.string.chat_action_scan_qr_copy)) {
                    val cm = getSystemService(CLIPBOARD_SERVICE) as android.content.ClipboardManager
                    cm.setPrimaryClip(android.content.ClipData.newPlainText("qr", text))
                    UgbTip.show(binding.root, R.string.chat_action_copied)
                }
            }
            builder.show()
        }
    }

    private fun copyMessage(message: ChatMessage, imageUrl: String?) {
        val text = when {
            !imageUrl.isNullOrBlank() -> getString(R.string.chat_preview_image)
            message.content.contains("[语音]") || message.type.equals("AUDIO", true) ||
                message.type.equals("VOICE", true) -> getString(R.string.chat_preview_voice)
            else -> sanitizePreview(message.content).ifBlank { message.content }
        }
        val cm = getSystemService(CLIPBOARD_SERVICE) as android.content.ClipboardManager
        cm.setPrimaryClip(android.content.ClipData.newPlainText("chat", text))
        UgbTip.show(binding.root, R.string.chat_action_copied)
    }

    private fun sanitizePreview(raw: String): String {
        val t = raw.trim()
        if (t.contains("chat_kit")) {
            return if (t.contains("ok_api")) "收到啦" else "你好呀～"
        }
        return t
    }

    private fun forwardMessage(message: ChatMessage, imageUrl: String?) {
        if (peerBlockShare) {
            UgbTip.show(binding.root, R.string.chat_peer_block_share)
            return
        }
        if (!canForwardMessage(message)) {
            UgbTip.show(binding.root, R.string.chat_action_forward_unsupported)
            return
        }
        lifecycleScope.launch {
            val peers = runCatching { api.conversations().data.items }
                .getOrDefault(emptyList())
                .filter { it.conversationId != conversationId && it.type.equals("DIRECT", true) }
            if (peers.isEmpty()) {
                UgbTip.show(binding.root, "暂无其他会话可转发")
                return@launch
            }
            val labels = peers.map {
                it.otherNickname.ifBlank { it.title }.ifBlank { it.otherUserId }
            }.toTypedArray()
            val checked = BooleanArray(peers.size)
            ge.mo.lin.ui.common.UgbDialog.Builder(this@ChatActivity)
                .setTitle(getString(R.string.chat_action_forward_pick))
                .setMultiChoiceItems(labels, checked) { _, _ -> }
                .setNegativeButton(android.R.string.cancel)
                .setDismissOnButton(positive = false)
                .useThemeSoftButtons()
                .setPositiveButton(R.string.chat_action_forward_confirm) { dialog ->
                    val targets = peers.filterIndexed { i, _ -> checked.getOrElse(i) { false } }
                    if (targets.isEmpty()) {
                        UgbTip.show(binding.root, R.string.chat_action_forward_need_peer)
                        return@setPositiveButton
                    }
                    dialog.dismiss()
                    lifecycleScope.launch {
                        forwardMessageToPeers(message, imageUrl, targets)
                    }
                }
                .show()
        }
    }

    private suspend fun forwardMessageToPeers(
        message: ChatMessage,
        imageUrl: String?,
        targets: List<ConversationItem>,
    ) {
        var ok = 0
        var lastErr: Exception? = null
        for (target in targets) {
            runCatching {
                forwardOneToPeer(message, imageUrl, target)
            }.onSuccess {
                ok++
            }.onFailure { err ->
                lastErr = err as? Exception ?: Exception(err)
            }
        }
        when {
            ok > 0 -> UgbTip.show(
                binding.root,
                if (ok == 1) getString(R.string.chat_action_forward_ok)
                else getString(R.string.chat_action_forward_ok_n, ok),
            )
            lastErr != null -> UgbTip.show(binding.root, ApiErrorMapper.message(lastErr!!))
            else -> UgbTip.show(binding.root, R.string.chat_action_forward_need_peer)
        }
    }

    private suspend fun forwardOneToPeer(
        message: ChatMessage,
        imageUrl: String?,
        target: ConversationItem,
    ) {
        if (!canForwardMessage(message)) {
            error("unsupported forward: ${message.type}")
        }
        val req = when {
            !imageUrl.isNullOrBlank() -> ChatOutboundRequest(
                type = "IMAGE",
                text = "[图片]",
                url = imageUrl,
                clientMsgId = newClientMsgId(),
                targetUserId = target.otherUserId,
            )
            else -> {
                val body = ChatQuoteFormat.plainBody(message.content)
                ChatOutboundRequest(
                    type = "TEXT",
                    text = sanitizePreview(body).ifBlank { body },
                    clientMsgId = newClientMsgId(),
                    targetUserId = target.otherUserId,
                )
            }
        }
        val prepared = api.chatOutbound(target.conversationId, req).data
        val envelope = prepared.envelopeJson
        if (envelope.isNotBlank()) {
            val display = when (req.type) {
                "IMAGE" -> "[图片] ${req.url}"
                "AUDIO", "VOICE" -> req.text
                else -> req.text
            }
            // 产品仅单聊：忽略服务端遗留 groupId，一律 C2C
            check(prepared.peerImUserId.isNotBlank()) { "缺少腾讯 IM 对端账号" }
            TimChatClient.sendTextC2C(prepared.peerImUserId, display, envelope)
            runCatchingCancellable {
                api.chatDelivered(
                    target.conversationId,
                    prepared.message.id,
                    ChatDeliveredRequest(
                        clientMsgId = prepared.message.clientMessageId,
                        externalMessageId = "",
                    ),
                )
            }
        }
    }

    private fun deleteOneMessage(message: ChatMessage) {
        if (message.id.startsWith("local:")) {
            if (chatMotionState.inFlight.contains(message.clientMessageId)) {
                UgbTip.show(binding.root, "正在发送的消息暂不能删除")
                return
            }
            chatMotionState.pending.remove(message.clientMessageId)
            if (!deletingMessages.add(message.id)) return
            animateMessageDeletion(message.id)
            return
        }
        if (conversationId.isBlank() || message.id.isBlank() || !deletingMessages.add(message.id)) return
        // 先抽帧播沙粒并摘列表，再打服务端；若等 API 回来再播，气泡常已被刷新摘掉 → 看起来像「直接消失」
        animateMessageDeletion(message.id)
        lifecycleScope.launch {
            try {
                api.deleteChatMessage(conversationId, message.id)
            } catch (cancelled: kotlinx.coroutines.CancellationException) {
                throw cancelled
            } catch (err: Exception) {
                UgbTip.show(binding.root, ApiErrorMapper.message(err))
                deletingMessages.remove(message.id)
                refreshMessagesFromServer(scroll = false)
            }
        }
    }

    private fun animateMessageDeletion(id: String) {
        val index = indexOfMessageRow(id)
        val holder = binding.messageList.findViewHolderForAdapterPosition(index) as? ChatListAdapter.MsgHolder
        var bubble = holder?.visibleBubble()
        android.util.Log.i(
            "UgbSand",
            "animate id=$id index=$index holder=${holder != null} bubble=${bubble?.javaClass?.simpleName}:${bubble?.width}x${bubble?.height}",
        )
        if (bubble == null && holder != null) {
            // 偶发：列表刚提交完尚未完成 layout，下一帧再抽
            holder.itemView.post {
                val again = holder.visibleBubble()
                android.util.Log.i(
                    "UgbSand",
                    "retry bubble=${again?.javaClass?.simpleName}:${again?.width}x${again?.height}",
                )
                if (again == null) {
                    deletingMessages.remove(id)
                    removeMessagesFromList(setOf(id))
                } else {
                    startSandDeletion(id, again)
                }
            }
            return
        }
        if (bubble == null) {
            deletingMessages.remove(id)
            removeMessagesFromList(setOf(id))
            return
        }
        startSandDeletion(id, bubble)
    }

    private fun startSandDeletion(id: String, bubble: View) {
        val host = findViewById<ViewGroup>(android.R.id.content) ?: (window.decorView as ViewGroup)
        val effect = ChatSandView.create(host, bubble) ?: run {
            android.util.Log.w("UgbSand", "create null → hard remove")
            deletingMessages.remove(id)
            removeMessagesFromList(setOf(id))
            return
        }
        sandEffects += effect
        removeMessagesFromList(setOf(id))
        effect.start(
            onSweepFinished = {},
            onFinished = {
                sandEffects.remove(effect)
                deletingMessages.remove(id)
            },
        )
    }

    private fun enterMultiSelect(seedId: String) {
        multiSelectMode = true
        selectedMessageIds.clear()
        if (seedId.isNotBlank()) selectedMessageIds += seedId
        binding.emojiPanel.isVisible = false
        binding.quoteBar.isVisible = false
        // 用圆角多选卡替换输入区，避免直角条压在圆角输入上
        binding.composerSurface.isVisible = false
        binding.multiSelectBar.isVisible = true
        updateMultiSelectBar()
        adapter.notifyDataSetChanged()
    }

    private fun exitMultiSelect() {
        multiSelectMode = false
        selectedMessageIds.clear()
        binding.multiSelectBar.isVisible = false
        binding.composerSurface.isVisible = true
        adapter.notifyDataSetChanged()
    }

    private fun toggleMessageSelection(id: String) {
        if (id.isBlank()) return
        if (!selectedMessageIds.add(id)) selectedMessageIds.remove(id)
        updateMultiSelectBar()
        adapter.notifyDataSetChanged()
    }

    private fun updateMultiSelectBar() {
        binding.multiSelectCount.text = getString(
            R.string.chat_action_multi_count_short,
            selectedMessageIds.size,
        )
        val enabled = selectedMessageIds.isNotEmpty()
        val hasForwardable = !peerBlockShare && enabled &&
            latestChatRows.filterIsInstance<ChatRow.Message>()
                .any { it.message.id in selectedMessageIds && canForwardMessage(it.message) }
        binding.multiSelectForward.isEnabled = hasForwardable
        binding.multiSelectForward.alpha = if (hasForwardable) 1f else 0.45f
        binding.multiSelectForward.isVisible = !peerBlockShare
        binding.multiSelectDelete.isEnabled = enabled
        binding.multiSelectDelete.alpha = if (enabled) 1f else 0.45f
    }

    private fun forwardSelectedMessages() {
        if (peerBlockShare) {
            UgbTip.show(binding.root, R.string.chat_peer_block_share)
            return
        }
        if (selectedMessageIds.isEmpty()) return
        val selected = latestChatRows.filterIsInstance<ChatRow.Message>()
            .map { it.message }
            .filter { it.id in selectedMessageIds }
            .sortedBy { it.createdAt }
        val messages = selected.filter { canForwardMessage(it) }
        val skipped = selected.size - messages.size
        if (messages.isEmpty()) {
            UgbTip.show(binding.root, R.string.chat_action_forward_unsupported)
            return
        }
        lifecycleScope.launch {
            val peers = runCatching { api.conversations().data.items }
                .getOrDefault(emptyList())
                .filter { it.conversationId != conversationId && it.type.equals("DIRECT", true) }
            if (peers.isEmpty()) {
                UgbTip.show(binding.root, "暂无其他会话可转发")
                return@launch
            }
            val labels = peers.map {
                it.otherNickname.ifBlank { it.title }.ifBlank { it.otherUserId }
            }.toTypedArray()
            val checked = BooleanArray(peers.size)
            UgbDialog.Builder(this@ChatActivity)
                .setTitle(getString(R.string.chat_action_forward_pick))
                .setMultiChoiceItems(labels, checked) { _, _ -> }
                .setNegativeButton(android.R.string.cancel)
                .setDismissOnButton(positive = false)
                .useThemeSoftButtons()
                .setPositiveButton(R.string.chat_action_forward_confirm) { dialog ->
                    val targets = peers.filterIndexed { i, _ -> checked.getOrElse(i) { false } }
                    if (targets.isEmpty()) {
                        UgbTip.show(binding.root, R.string.chat_action_forward_need_peer)
                        return@setPositiveButton
                    }
                    dialog.dismiss()
                    lifecycleScope.launch {
                        var okPeers = 0
                        var lastErr: Exception? = null
                        for (target in targets) {
                            var peerOk = true
                            for (message in messages) {
                                val imageUrl = extractImageUrlForForward(message)
                                runCatching {
                                    forwardOneToPeer(message, imageUrl, target)
                                }.onFailure { err ->
                                    peerOk = false
                                    lastErr = err as? Exception ?: Exception(err)
                                }
                            }
                            if (peerOk) okPeers++
                        }
                        exitMultiSelect()
                        when {
                            okPeers > 0 && skipped > 0 ->
                                UgbTip.show(binding.root, R.string.chat_action_forward_skipped)
                            okPeers > 0 -> UgbTip.show(
                                binding.root,
                                if (okPeers == 1) getString(R.string.chat_action_forward_ok)
                                else getString(R.string.chat_action_forward_ok_n, okPeers),
                            )
                            lastErr != null -> UgbTip.show(binding.root, ApiErrorMapper.message(lastErr!!))
                            else -> UgbTip.show(binding.root, R.string.chat_action_forward_need_peer)
                        }
                    }
                }
                .show()
        }
    }

    private fun extractImageUrlForForward(message: ChatMessage): String? {
        val raw = message.content
        if (raw.contains("[图片]") || message.type.equals("IMAGE", true)) {
            return Regex("""https?://\S+|/?api/\S+""").find(raw)?.value
                ?: Regex("""/chat_image/\S+""").find(raw)?.value
        }
        return null
    }

    private fun deleteSelectedMessages() {
        if (selectedMessageIds.isEmpty() || conversationId.isBlank()) {
            exitMultiSelect()
            return
        }
        val ids = selectedMessageIds.toSet()
        ge.mo.lin.ui.common.UgbDialog.confirm(
            this,
            title = getString(R.string.chat_action_multi_delete),
            message = getString(R.string.chat_action_multi_delete_confirm, ids.size),
            positiveText = getString(R.string.chat_action_delete),
            onPositive = {
                lifecycleScope.launch {
                    val selected = latestChatRows.filterIsInstance<ChatRow.Message>()
                        .map { it.message }.filter { it.id in ids }
                    val local = selected.filter { it.id.startsWith("local:") &&
                        !chatMotionState.inFlight.contains(it.clientMessageId) }
                    val remote = selected.filterNot { it.id.startsWith("local:") }.map { it.id }
                    try {
                        if (remote.isNotEmpty()) api.deleteChatMessages(conversationId,
                            ge.mo.lin.common.network.ChatDeleteMessagesRequest(remote))
                        // A failed server batch leaves both groups intact. An in-flight local
                        // message cannot be withdrawn while the transport still owns it.
                        val safeLocal = local.filterNot { chatMotionState.inFlight.contains(it.clientMessageId) }
                        safeLocal.forEach { chatMotionState.pending.remove(it.clientMessageId) }
                        removeMessagesFromList((remote + safeLocal.map { it.id }).toSet())
                        exitMultiSelect()
                        if (selected.any { it.id.startsWith("local:") && it !in safeLocal }) {
                            UgbTip.show(binding.root, "正在发送的消息暂不能删除")
                        }
                    } catch (cancelled: kotlinx.coroutines.CancellationException) {
                        throw cancelled
                    } catch (err: Exception) {
                        UgbTip.show(binding.root, ApiErrorMapper.message(err))
                    }
                }
            },
        )
    }

    private fun submitChatRows(rows: List<ChatRow>, onCommitted: (() -> Unit)? = null) {
        latestChatRows = withTypingRow(rows)
        chatRowsVersion++
        prefetchChatImageRows(latestChatRows)
        adapter.submitList(latestChatRows) {
            onCommitted?.invoke()
            // submitList can replace an earlier send's commit callback. Every current
            // commit honours the outstanding own-send intent, including failed retries.
            if (followOwnTail) scrollToBottom(force = true)
        }
    }

    /** 历史气泡图预热进磁盘，重进会话/回滑不必再等网络。 */
    private fun prefetchChatImageRows(rows: List<ChatRow>) {
        val urls = rows.asSequence()
            .filterIsInstance<ChatRow.Message>()
            .map { it.message }
            .filter { it.type.equals("IMAGE", true) }
            .mapNotNull { msg ->
                runCatching {
                    org.json.JSONObject(msg.contentJson).optString("url").takeIf { it.isNotBlank() }
                }.getOrNull()
            }
            .toList()
        if (urls.isNotEmpty()) {
            ge.mo.lin.common.media.ImageWarmup.prefetch(this, *urls.toTypedArray())
        }
    }

    private fun withTypingRow(rows: List<ChatRow>): List<ChatRow> {
        val base = rows.filterNot { it is ChatRow.Typing }
        return if (peerTypingVisible) base + ChatRow.Typing else base
    }

    private fun canEmitTyping(): Boolean {
        if (conversationId.isBlank() || peerImUserId.isBlank()) return false
        if (convType.equals("FAMILY", ignoreCase = true) ||
            convType.equals("GROUP", ignoreCase = true)
        ) {
            return false
        }
        if (editingMessage != null) return false
        return true
    }

    private fun setPeerTyping(visible: Boolean) {
        if (visible) {
            peerTypingHideJob?.cancel()
            peerTypingHideJob = lifecycleScope.launch {
                delay(ge.mo.lin.common.realtime.ChatTypingEmitter.PEER_HIDE_MS)
                setPeerTyping(false)
            }
        } else {
            peerTypingHideJob?.cancel()
            peerTypingHideJob = null
        }
        if (peerTypingVisible == visible) return
        peerTypingVisible = visible
        val nearBottom = isNearBottom()
        submitChatRows(latestChatRows.filterNot { it is ChatRow.Typing }) {
            if (visible && nearBottom) {
                scrollToBottom(force = true)
                hideScrollToBottomButton()
            }
        }
        if (visible) {
            // 进场动画在 TypingHolder.bind 里触发一次
        }
    }

    private fun chatRowKey(row: ChatRow): String = when (row) {
        is ChatRow.Message -> "message:${row.message.id}"
        is ChatRow.Time -> "time:${row.label}"
        is ChatRow.PeerCard -> "peer-card"
        ChatRow.SafetyTip -> "safety-tip"
        ChatRow.Typing -> "typing"
    }

    private fun captureViewportAnchor(excluded: Set<String> = emptySet(), removedHeights: Map<Int, Int> = emptyMap()): ViewportAnchor? {
        val layout = binding.messageList.layoutManager as? LinearLayoutManager ?: return null
        val first = layout.findFirstVisibleItemPosition().coerceAtLeast(0)
        for (position in first until adapter.itemCount) {
            val view = layout.findViewByPosition(position) ?: break
            val row = adapter.currentList.getOrNull(position) ?: continue
            val key = chatRowKey(row)
            if (key in excluded) continue
            val removedAbove = removedHeights.filterKeys { it < position }.values.sum()
            return ViewportAnchor(key, layout.getDecoratedTop(view) - binding.messageList.paddingTop - removedAbove)
        }
        return null
    }

    private fun restoreViewportAnchor(anchor: ViewportAnchor?) {
        if (anchor == null) return
        val position = latestChatRows.indexOfFirst { chatRowKey(it) == anchor.key }
        if (position >= 0) (binding.messageList.layoutManager as? LinearLayoutManager)
            ?.scrollToPositionWithOffset(position, anchor.offset)
    }

    private fun clearDeletionTailGap(preserveViewport: Boolean) {
        if (deletionTailGapPx == 0) return
        val anchor = if (preserveViewport) captureViewportAnchor() else null
        deletionTailGapPx = 0
        deletionGapDragPx = 0
        tailScrollGeneration++
        syncMessageListChromePadding()
        restoreViewportAnchor(anchor)
    }

    private fun removeMessagesFromList(ids: Set<String>) {
        if (ids.isEmpty()) return
        followOwnTail = false
        tailScrollGeneration++ // invalidate queued own-send scroll/layout callbacks
        val next = mutableListOf<ChatRow>()
        next += latestChatRows.filter { it is ChatRow.PeerCard || it is ChatRow.SafetyTip }
        var bucket: String? = null
        latestChatRows.filterIsInstance<ChatRow.Message>().filterNot { it.message.id in ids }.forEach { row ->
            val nextBucket = timeBucket(row.message.createdAt)
            if (nextBucket != null && nextBucket != bucket) { next += ChatRow.Time(nextBucket); bucket = nextBucket }
            next += row
        }
        val remaining = next.map(::chatRowKey).toSet()
        val removed = adapter.currentList.map(::chatRowKey).filterNot { it in remaining }.toSet()
        // 删完立刻收起空白：不再用底部假 padding 占位；贴底则滚到底，否则锚定可见行
        val nearBottom = isNearBottom()
        val anchor = if (!nearBottom) captureViewportAnchor(removed) else null
        submitChatRows(next) {
            deletionTailGapPx = 0
            deletionGapDragPx = 0
            syncMessageListChromePadding()
            if (nearBottom) scrollToBottom(force = true)
            else restoreViewportAnchor(anchor)
        }
    }

    private fun quoteMessage(message: ChatMessage, imageUrl: String?) {
        if (editSubmitting) return
        cancelEditMessage()
        val preview = when {
            !imageUrl.isNullOrBlank() -> getString(R.string.chat_preview_image)
            message.content.contains("[语音]") || message.type.equals("AUDIO", true) ||
                message.type.equals("VOICE", true) -> getString(R.string.chat_preview_voice)
            else -> {
                val core = ChatQuoteFormat.plainBody(message.content)
                val cleaned = sanitizePreview(core).ifBlank { core }
                ChatLimitedMarkdown.flattenForPreview(cleaned).toString()
            }
        }
        quoteAuthorDraft = when {
            message.senderId == sessions.userId -> getString(R.string.chat_quote_me)
            else -> binding.peerName.text?.toString().orEmpty()
                .ifBlank { getString(R.string.chat_quote_peer_fallback) }
        }
        quoteDraft = preview
        renderQuoteComposer()
    }

    private fun clearQuote() {
        if (editingMessage != null) { cancelEditMessage(); return }
        quoteDraft = ""
        quoteAuthorDraft = ""
        binding.quoteBar.isVisible = false
        binding.quotePreview.text = ""
        binding.quoteAuthor.text = ""
        binding.quoteAuthor.isVisible = false
    }

    override fun onSaveInstanceState(outState: Bundle) {
        outState.putString("chat.actor", sessions.userId)
        outState.putLong("chat.generation", sessions.snapshot().generation)
        outState.putBoolean("chat.expanded", expandedComposer)
        outState.putString("chat.quote", quoteDraft)
        outState.putString("chat.quoteAuthor", quoteAuthorDraft)
        editingMessage?.let {
            outState.putString("chat.edit.id", it.id)
            outState.putString("chat.edit.content", it.content)
            outState.putString("chat.edit.json", it.contentJson)
            outState.putString("chat.edit.originalDraft", preEditDraft)
            outState.putString("chat.edit.originalQuote", preEditQuote)
            outState.putString("chat.edit.originalQuoteAuthor", preEditQuoteAuthor)
        }
        // Pending content is ordinary conversation data, never a credential; avoid Binder overflow.
        // 同时保存 type / contentJson：否则重建后图片气泡会变成一段 "[图片]" 文本。
        outState.putString(
            "chat.pending",
            ChatPendingSnapshot.encode(
                chatMotionState.pending.values.map { value ->
                    ChatPendingSnapshot.Entry(
                        id = value.request.clientMsgId,
                        type = value.request.type,
                        text = value.request.text,
                        contentJson = value.message.contentJson,
                        createdAt = value.message.createdAt.orEmpty(),
                        deliveryStatus = ChatLocalDelivery.FAILED,
                    )
                },
            ),
        )
        super.onSaveInstanceState(outState)
    }

    override fun onDestroy() {
        refreshJob?.cancel()
        peerTypingHideJob?.cancel()
        peerTypingHideJob = null
        typingEmitter.release()
        stopHistorySkeletonPulse()
        sandEffects.toList().forEach { it.dispose() }
        sandEffects.clear()
        giftEffectPlayer.release()
        // TIM 监听器与语音播放器是进程级共享的：第二个聊天页销毁时不能把
        // 第一个还开着的页面的监听/播放状态一起清掉，只有最后一个实例才清。
        if (sharedLease.release()) {
            TimChatClient.clearListener()
            ChatListAdapter.releasePlayer()
        }
        stopVoiceHoldWave()
        runCatching { voiceRecorder?.release() }
        voiceRecorder = null
        super.onDestroy()
    }

    private fun setupInputBar() {
        binding.composerSurface.clipToOutline = false
        fun syncSendVisibility() {
            val hasText = !binding.messageInput.text.isNullOrBlank()
            binding.sendButton.isVisible = true
            binding.sendButton.isEnabled = hasText && !editSubmitting
            // Explicit lavender states keep the empty composer clear instead of washing it grey.
            binding.sendButton.alpha = 1f
            binding.btnImg.isVisible = true
            val text = binding.messageInput.text
            binding.composerCount.text = getString(R.string.chat_composer_count, Character.codePointCount(text, 0, text.length))
        }
        binding.messageInput.addTextChangedListener(object : TextWatcher {
            override fun beforeTextChanged(s: CharSequence?, start: Int, count: Int, after: Int) = Unit
            override fun onTextChanged(s: CharSequence?, start: Int, before: Int, count: Int) = Unit
            override fun afterTextChanged(s: Editable?) {
                syncSendVisibility()
                val draftKey = chatDraftKey()
                if (draftKey.isNotBlank() && editingMessage == null) {
                    ChatPrefs.setDraft(draftKey, s?.toString().orEmpty())
                }
                if (editingMessage == null) {
                    typingEmitter.onUserText(!s.isNullOrBlank())
                }
            }
        })
        val draftKey = chatDraftKey()
        if (draftKey.isNotBlank()) {
            val draft = ChatPrefs.getDraft(draftKey)
            if (draft.isNotBlank() && binding.messageInput.text.isNullOrEmpty()) {
                binding.messageInput.setText(draft)
                binding.messageInput.setSelection(draft.length)
            }
        }
        syncSendVisibility()
        binding.sendButton.setOnClickListener { send() }
        binding.expandComposer.setOnClickListener {
            if (voiceMode) toggleVoiceMode()
            setComposerExpanded(!expandedComposer)
        }
        binding.collapseComposer.setOnClickListener { setComposerExpanded(false) }
        binding.root.addOnLayoutChangeListener { _, l, t, r, b, ol, ot, or, ob ->
            if (r - l != or - ol || b - t != ob - ot) syncExpandedEditorHeight()
        }
        onBackPressedDispatcher.addCallback(this, object : androidx.activity.OnBackPressedCallback(true) {
            override fun handleOnBackPressed() {
                if (editSubmitting) return
                if (binding.emojiPanel.isVisible) {
                    dismissEmojiPanelForKeyboard()
                    return
                }
                if (editingMessage != null) cancelEditMessage()
                else if (expandedComposer) setComposerExpanded(false)
                else { isEnabled = false; onBackPressedDispatcher.onBackPressed() }
            }
        })
        binding.btnEmoji.setOnClickListener { toggleEmojiPanel() }
        // 点输入框拉起键盘时，必须先收起表情面板（二者互斥）
        binding.messageInput.setOnFocusChangeListener { _, hasFocus ->
            if (hasFocus) dismissEmojiPanelForKeyboard()
        }
        binding.messageInput.setOnClickListener {
            dismissEmojiPanelForKeyboard()
        }
        binding.btnAudio.setOnClickListener { toggleVoiceMode() }
        binding.btnGame.setOnClickListener {
            runAfterChatKeyboardHidden { openGamePanel() }
        }
        binding.btnGame.setOnLongClickListener {
            runAfterChatKeyboardHidden { openGamePanel() }
            true
        }
        binding.btnGift.setOnClickListener {
            runAfterChatKeyboardHidden { openGiftPanel() }
        }
        binding.btnImg.setOnClickListener { openMediaPickMenu() }
        // 与当前主题气泡同色系波浪（动态详情评论仍用默认青蓝）
        val accent = activeTheme().accent
        binding.voiceHoldButton.waveColor = ColorUtils.setAlphaComponent(accent, 0x40)
        binding.voiceHoldButton.waveCancelColor = 0x40D65A77
        binding.voiceHoldButton.setOnTouchListener { view, event ->
            when (event.actionMasked) {
                android.view.MotionEvent.ACTION_DOWN -> {
                    voiceTouchStartY = event.rawY
                    voiceCancelArmed = false
                    view.isPressed = true
                    startVoiceRecord()
                    true
                }
                android.view.MotionEvent.ACTION_MOVE -> {
                    if (voiceRecorder != null) {
                        val cancel = voiceTouchStartY - event.rawY > 72f * resources.displayMetrics.density
                        if (cancel != voiceCancelArmed) {
                            voiceCancelArmed = cancel
                            updateVoiceHoldWave(canceling = cancel)
                        }
                    }
                    true
                }
                android.view.MotionEvent.ACTION_UP -> {
                    view.isPressed = false
                    if (voiceCancelArmed) cancelVoiceRecord() else stopVoiceRecordAndSend()
                    true
                }
                android.view.MotionEvent.ACTION_CANCEL -> {
                    view.isPressed = false
                    cancelVoiceRecord()
                    true
                }
                else -> false
            }
        }
        setupEmojiPanel()
    }

    private fun startVoiceRecord() {
        cancelVoiceRecord()
        if (checkSelfPermission(android.Manifest.permission.RECORD_AUDIO) !=
            android.content.pm.PackageManager.PERMISSION_GRANTED
        ) {
            requestPermissions(arrayOf(android.Manifest.permission.RECORD_AUDIO), 4401)
            UgbTip.show(binding.root, "请先允许麦克风权限")
            return
        }
        val file = java.io.File(cacheDir, "voice_${System.currentTimeMillis()}.m4a")
        voiceFile = file
        voiceStartedAt = System.currentTimeMillis()
        runCatching {
            @Suppress("DEPRECATION")
            val recorder = if (android.os.Build.VERSION.SDK_INT >= 31) {
                android.media.MediaRecorder(this)
            } else {
                android.media.MediaRecorder()
            }
            recorder.apply {
                setAudioSource(android.media.MediaRecorder.AudioSource.MIC)
                setOutputFormat(android.media.MediaRecorder.OutputFormat.MPEG_4)
                setAudioEncoder(android.media.MediaRecorder.AudioEncoder.AAC)
                setOutputFile(file.absolutePath)
                prepare()
                start()
            }
            voiceRecorder = recorder
            startVoiceHoldWave()
        }.onFailure {
            voiceRecorder = null
            voiceFile = null
            stopVoiceHoldWave()
            UgbTip.show(binding.root, "无法录音，请检查麦克风权限")
        }
    }

    private fun startVoiceHoldWave() {
        stopVoiceHoldWave()
        voiceCancelArmed = false
        val hold = binding.voiceHoldButton
        hold.recording = true
        hold.canceling = false
        hold.level = 0.12f
        hold.text = getString(R.string.chat_voice_release_send)
        val pulse = object : Runnable {
            override fun run() {
                val rec = voiceRecorder ?: return
                val amp = runCatching { rec.maxAmplitude }.getOrDefault(0)
                // 与动态详情评论录音同一套对数映射
                hold.level = (kotlin.math.ln(1.0 + amp) / kotlin.math.ln(32768.0))
                    .toFloat()
                    .coerceIn(0.12f, 1f)
                hold.postDelayed(this, 100L)
            }
        }
        voiceLevelPulse = pulse
        hold.post(pulse)
    }

    private fun updateVoiceHoldWave(canceling: Boolean) {
        val hold = binding.voiceHoldButton
        hold.canceling = canceling
        hold.text = getString(
            if (canceling) R.string.chat_voice_release_cancel
            else R.string.chat_voice_release_send,
        )
    }

    private fun stopVoiceHoldWave() {
        voiceLevelPulse?.let { binding.voiceHoldButton.removeCallbacks(it) }
        voiceLevelPulse = null
        binding.voiceHoldButton.recording = false
        binding.voiceHoldButton.canceling = false
        binding.voiceHoldButton.level = 0.12f
        binding.voiceHoldButton.text = getString(R.string.chat_hold_to_talk)
        voiceCancelArmed = false
    }

    private fun cancelVoiceRecord() {
        stopVoiceHoldWave()
        runCatching { voiceRecorder?.stop() }
        runCatching { voiceRecorder?.release() }
        voiceRecorder = null
        voiceFile?.delete()
        voiceFile = null
        voiceStartedAt = 0L
    }

    private fun stopVoiceRecordAndSend() {
        val file = voiceFile
        val started = voiceStartedAt
        stopVoiceHoldWave()
        runCatching { voiceRecorder?.stop() }
        runCatching { voiceRecorder?.release() }
        voiceRecorder = null
        voiceFile = null
        voiceStartedAt = 0L
        if (file == null || !file.exists()) return
        val sec = ((System.currentTimeMillis() - started) / 1000L).coerceAtLeast(1)
        if (sec < 1) {
            file.delete()
            return
        }
        if (ChatPrefs.confirmVoiceSend) {
            UgbDialog.Builder(this)
                .setMessage(R.string.chat_voice_confirm_send)
                .setNegativeButton(R.string.common_cancel) {
                    file.delete()
                }
                .setPositiveButton(R.string.common_ok) {
                    uploadAndSendVoice(file, sec)
                }
                .show()
            return
        }
        uploadAndSendVoice(file, sec)
    }

    private fun uploadAndSendVoice(file: java.io.File, sec: Long) {
        lifecycleScope.launch {
            val uploadedUrl = runCatching {
                val body = file.asRequestBody("audio/mp4".toMediaType())
                val part = MultipartBody.Part.createFormData("file", file.name, body)
                val kind = "chat_voice".toRequestBody("text/plain".toMediaType())
                val uploaded = api.uploadMedia(part, kind).data
                ge.mo.lin.common.config.MediaUrl.resolve(uploaded.url)
                    ?: uploaded.url?.takeIf { it.startsWith("http") }
            }.getOrNull()
            file.delete()
            if (uploadedUrl.isNullOrBlank()) {
                UgbTip.show(binding.root, R.string.chat_voice_no_url)
                return@launch
            }
            sendViaTim(
                ChatOutboundRequest(
                    type = "AUDIO",
                    text = "[语音] ${sec}″",
                    url = uploadedUrl,
                    durationMs = (sec * 1000).toInt(),
                    clientMsgId = newClientMsgId(),
                    targetUserId = peerId,
                ),
            )
            UgbTip.show(binding.root, R.string.chat_voice_sent)
        }
    }

    private fun showImageSendSheet(uri: android.net.Uri) {
        val sheet = com.google.android.material.bottomsheet.BottomSheetDialog(
            this,
            R.style.Theme_Ugb_BottomSheet,
        )
        val panel = layoutInflater.inflate(R.layout.sheet_chat_image_send, null, false)
        val preview = panel.findViewById<android.widget.ImageView>(R.id.previewImage)
        val flashRow = panel.findViewById<View>(R.id.flashRow)
        val flashCheck = panel.findViewById<android.widget.ImageView>(R.id.flashCheck)
        val sendBtn = panel.findViewById<TextView>(R.id.sendButton)
        val cancelBtn = panel.findViewById<TextView>(R.id.cancelButton)
        ge.mo.lin.common.ui.RoundedImages.clip(preview, 16f)
        preview.load(uri) {
            crossfade(true)
            placeholder(R.drawable.bg_chat_image_placeholder)
            error(R.drawable.bg_chat_image_placeholder)
        }
        val theme = ChatThemePalette.current()
        val density = resources.displayMetrics.density
        sendBtn.background = ge.mo.lin.common.prefs.ChatThemeUi.pillSolidButton(theme, density)
        sendBtn.setTextColor(android.graphics.Color.WHITE)
        cancelBtn.setTextColor(theme.hint)
        var flash = false
        fun syncFlash() {
            // 选中态主题色圆底 + 白色对勾；禁止整图 tint（会把勾染成同色看不见）
            ge.mo.lin.common.prefs.ChatThemeUi.bindMessageSelectCheck(flashCheck, flash, theme)
        }
        syncFlash()
        flashRow.setOnClickListener {
            lifecycleScope.launch {
                if (!flash && !ge.mo.lin.common.ui.VipGate.requireActive(
                        this@ChatActivity,
                        R.string.vip_gate_flash,
                    )
                ) {
                    return@launch
                }
                flash = !flash
                syncFlash()
            }
        }
        cancelBtn.setOnClickListener { sheet.dismiss() }
        sendBtn.setOnClickListener {
            lifecycleScope.launch {
                if (flash && !ge.mo.lin.common.ui.VipGate.requireActive(
                        this@ChatActivity,
                        R.string.vip_gate_flash,
                    )
                ) {
                    return@launch
                }
                sheet.dismiss()
                sendImageMessage(uri, flash = flash)
            }
        }
        sheet.setContentView(panel)
        sheet.show()
    }

    private fun sendImageMessage(uri: android.net.Uri, flash: Boolean = false) {
        lifecycleScope.launch {
            runCatching { sendImageMessageSuspend(uri, flash) }
                .onFailure {
                    if (it !is MediaAuditWait.FailedException) {
                        UgbTip.error(this@ChatActivity, ApiErrorMapper.message(it))
                    }
                }
        }
    }

    private fun chatImageContentJson(
        preview: String,
        flash: Boolean,
        auditStatus: String,
        auditReason: String = "",
    ): String = org.json.JSONObject().apply {
        put("url", preview)
        put("localPreview", preview)
        put("flash", flash)
        put("auditStatus", auditStatus)
        if (auditReason.isNotBlank()) put("auditReason", auditReason)
        if (flash) put("flashStatus", "PENDING")
    }.toString()

    private fun utcNowIso(): String =
        java.text.SimpleDateFormat("yyyy-MM-dd'T'HH:mm:ss'Z'", java.util.Locale.US)
            .apply { timeZone = java.util.TimeZone.getTimeZone("UTC") }
            .format(java.util.Date())

    private suspend fun sendImageMessageSuspend(uri: android.net.Uri, flash: Boolean = false) {
        val clientId = newClientMsgId()
        val preview = uri.toString()
        val draftRequest = ChatOutboundRequest(
            type = if (flash) "FLASH_IMAGE" else "IMAGE",
            text = if (flash) "[闪照]" else "[图片]",
            url = preview,
            clientMsgId = clientId,
            targetUserId = peerId,
            flash = flash,
        )
        val localMessage = ChatMessage(
            id = "local:$clientId",
            senderId = sessions.userId,
            type = draftRequest.type,
            content = draftRequest.text,
            contentJson = chatImageContentJson(preview, flash, "REVIEW"),
            clientMessageId = clientId,
            createdAt = utcNowIso(),
            deliveryStatus = "LOCAL_SENDING",
        )
        chatMotionState.pending[clientId] = ChatMotionViewModel.Pending(
            draftRequest,
            localMessage,
            sessions.snapshot(),
        )
        adapter.animateNext(clientId)
        appendMessage(localMessage)

        try {
            // #34：图片统一走 MediaUploader（IO 转码 + ≤8MB），不再主线程整拷、不再把 Content-Type 写死。
            val uploaded = MediaUploader.upload(
                contentResolver,
                cacheDir,
                uri,
                MediaUploadPlan.CHAT_IMAGE,
                api,
            )
            val previewUrl = ge.mo.lin.common.config.MediaUrl.resolve(uploaded.url)
                ?: uploaded.url.takeIf { it.isNotBlank() }
                ?: preview
            updatePendingImageAudit(clientId, previewUrl, flash, "REVIEW")

            val passUrl = when {
                uploaded.auditStatus.equals("PASS", true) -> previewUrl
                uploaded.auditStatus.equals("BLOCK", true) -> {
                    failPendingImageAudit(
                        clientId,
                        previewUrl,
                        flash,
                        MediaAuditWait.blockMessage("chat_image", uploaded.auditReason, flash),
                    )
                    return
                }
                else -> {
                    val audited = MediaAuditWait.await(api, uploaded.id)
                    when (audited.status) {
                        "PASS" -> ge.mo.lin.common.config.MediaUrl.resolve(audited.url)
                            ?: audited.url.takeIf { it.isNotBlank() }
                            ?: previewUrl
                        "BLOCK" -> {
                            failPendingImageAudit(
                                clientId,
                                previewUrl,
                                flash,
                                MediaAuditWait.blockMessage("chat_image", audited.reason, flash),
                            )
                            return
                        }
                        else -> {
                            failPendingImageAudit(
                                clientId,
                                previewUrl,
                                flash,
                                "审核较慢，请稍后在消息中查看结果后再试",
                            )
                            return
                        }
                    }
                }
            }

            val finalRequest = draftRequest.copy(url = passUrl)
            val pending = chatMotionState.pending[clientId] ?: return
            pending.request = finalRequest
            pending.message = pending.message.copy(
                contentJson = chatImageContentJson(passUrl, flash, "PASS"),
                deliveryStatus = "LOCAL_SENDING",
            )
            refreshOptimisticRows()
            val ok = sendViaTim(finalRequest, optimistic = true)
            if (!ok && chatMotionState.pending.containsKey(clientId)) {
                failPendingImageAudit(clientId, passUrl, flash, "发送失败，请点击重试")
            }
        } catch (t: Throwable) {
            failPendingImageAudit(
                clientId,
                preview,
                flash,
                if (t is MediaAuditWait.FailedException) {
                    t.message.orEmpty()
                } else {
                    ApiErrorMapper.message(t)
                },
            )
        }
    }

    private fun updatePendingImageAudit(
        clientId: String,
        previewUrl: String,
        flash: Boolean,
        auditStatus: String,
    ) {
        val pending = chatMotionState.pending[clientId] ?: return
        pending.message = pending.message.copy(
            contentJson = chatImageContentJson(previewUrl, flash, auditStatus),
            deliveryStatus = "LOCAL_SENDING",
        )
        refreshOptimisticRows()
    }

    private fun failPendingImageAudit(
        clientId: String,
        previewUrl: String,
        flash: Boolean,
        tip: String,
    ) {
        val pending = chatMotionState.pending[clientId] ?: return
        pending.message = pending.message.copy(
            contentJson = chatImageContentJson(previewUrl, flash, "BLOCK", tip),
            deliveryStatus = "LOCAL_FAILED",
        )
        refreshOptimisticRows()
        if (tip.isNotBlank()) {
            UgbTip.error(this, tip)
        }
    }

    private fun openFlashImage(message: ChatMessage) {
        val status = flashStatusOf(message)
        if (status == "DESTROYED") {
            UgbTip.show(binding.root, R.string.chat_flash_destroyed)
            retryPendingFlashBurns()
            return
        }
        val url = flashUrlOf(message) ?: run {
            UgbTip.show(binding.root, R.string.chat_flash_invalid)
            return
        }
        val mine = message.senderId == sessions.userId
        openFlashImage.launch(
            FlashImageActivity.intent(
                this,
                conversationId = conversationId,
                messageId = message.id,
                imageUrl = url,
                // 发送方可预览且不销毁；对方查看关闭后 burn，此后双方都不可再看。
                burnOnClose = !mine,
            ),
        )
    }

    private fun openNormalImage(url: String) {
        ge.mo.lin.feature.trend.ImageViewerActivity.start(this, listOf(url), 0)
    }

    private fun openChatVideo(url: String, poster: String?) {
        // 默认流畅流（ugb_stream），不默认原画
        ge.mo.lin.feature.trend.TrendVideoPlayerActivity.start(this, url, poster)
    }

    private fun openMediaPickMenu() {
        if (mediaSendJob?.isActive == true) {
            UgbTip.show(binding.root, R.string.chat_media_batch_busy)
            return
        }
        pickMedia.launch(
            PickVisualMediaRequest(ActivityResultContracts.PickVisualMedia.ImageAndVideo),
        )
    }

    /** 系统多选回调：单图走闪照预览；其余按 MIME 顺序逐条上传发送。 */
    private fun handlePickedMedia(uris: List<android.net.Uri>) {
        if (uris.size > MAX_CHAT_MEDIA_PICK) {
            UgbTip.show(binding.root, getString(R.string.chat_media_pick_limit, MAX_CHAT_MEDIA_PICK))
        }
        val selected = uris.take(MAX_CHAT_MEDIA_PICK)
        if (selected.isEmpty()) return
        if (selected.size == 1) {
            val uri = selected[0]
            if (isChatVideoUri(uri)) sendVideoMessage(uri) else showImageSendSheet(uri)
            return
        }
        sendMediaBatch(selected)
    }

    private fun isChatVideoUri(uri: android.net.Uri): Boolean {
        val mime = contentResolver.getType(uri).orEmpty().substringBefore(';').trim().lowercase()
        if (mime.startsWith("video/")) return true
        if (mime.startsWith("image/")) return false
        val name = uri.lastPathSegment.orEmpty().lowercase()
        return name.endsWith(".mp4") || name.endsWith(".mov") || name.endsWith(".3gp") ||
            name.endsWith(".mkv") || name.endsWith(".webm") || name.endsWith(".m4v")
    }

    private fun sendMediaBatch(uris: List<android.net.Uri>) {
        if (mediaSendJob?.isActive == true) {
            UgbTip.show(binding.root, R.string.chat_media_batch_busy)
            return
        }
        mediaSendJob = lifecycleScope.launch {
            val total = uris.size
            var ok = 0
            var fail = 0
            UgbTip.show(binding.root, getString(R.string.chat_media_batch_sending, total))
            for (uri in uris) {
                val result = runCatching {
                    if (isChatVideoUri(uri)) {
                        sendVideoMessageSuspend(uri)
                    } else {
                        sendImageMessageSuspend(uri, flash = false)
                    }
                }
                if (result.isSuccess) {
                    ok++
                } else {
                    fail++
                    UgbTip.show(binding.root, ApiErrorMapper.message(result.exceptionOrNull()!!))
                }
            }
            when {
                fail == 0 -> UgbTip.show(binding.root, getString(R.string.chat_media_batch_done, ok))
                ok > 0 -> UgbTip.show(binding.root, getString(R.string.chat_media_batch_partial, ok, fail))
            }
        }
    }

    private fun sendVideoMessage(uri: android.net.Uri) {
        lifecycleScope.launch {
            UgbTip.show(binding.root, R.string.chat_video_uploading)
            runCatching { sendVideoMessageSuspend(uri) }
                .onFailure { UgbTip.show(binding.root, ApiErrorMapper.message(it)) }
        }
    }

    private suspend fun sendVideoMessageSuspend(uri: android.net.Uri) {
        val mime = contentResolver.getType(uri).orEmpty()
        if (mime.isNotBlank() && !mime.startsWith("video/")) {
            error(getString(R.string.chat_video_invalid))
        }
        var thumbFile: java.io.File? = null
        try {
            // 元数据与首帧封面都是尽力而为（#32）：部分机型的 HEVC/HDR 视频会让
            // MediaMetadataRetriever 抛异常，不能因此中断一条本可正常发送的视频；
            // 解码放到 IO 线程，避免大视频首帧解码卡主线程（#34 ANR）。
            val meta = withContext(Dispatchers.IO) { readVideoMetaBestEffort(uri) }
            thumbFile = meta.thumb
            val durationMs = meta.durationMs
            val width = meta.width
            val height = meta.height
            // #34：视频在 IO 线程流式拷贝，边拷边判 64MB；不再先整拷 1GB 再拒绝。
            val uploadedVideo = MediaUploader.upload(
                contentResolver,
                cacheDir,
                uri,
                MediaUploadPlan.CHAT_VIDEO,
                api,
            )
            val videoUrl = ge.mo.lin.common.config.MediaUrl.resolve(uploadedVideo.url)
                ?: uploadedVideo.url.takeIf { it.isNotBlank() }
                ?: error("视频地址为空")
            var thumbUrl = ""
            val localThumb = thumbFile
            if (localThumb != null && localThumb.exists()) {
                // 封面是可选字段：上传失败（网络/格式）不拦视频发送，只有审核明确驳回才拦。
                val thumbUploaded = runCatchingCancellable {
                    MediaUploader.uploadFile(localThumb, MediaUploadPlan.CHAT_IMAGE, api)
                }.getOrNull()
                thumbUrl = when {
                    thumbUploaded == null -> ""
                    thumbUploaded.auditStatus.equals("PASS", true) ->
                        ge.mo.lin.common.config.MediaUrl.resolve(thumbUploaded.url)
                            ?: thumbUploaded.url
                    thumbUploaded.auditStatus.equals("BLOCK", true) -> {
                        UgbTip.error(
                            this@ChatActivity,
                            MediaAuditWait.blockMessage("chat_image", thumbUploaded.auditReason),
                        )
                        error(MediaAuditWait.blockMessage("chat_image", thumbUploaded.auditReason))
                    }
                    else -> {
                        val audited = MediaAuditWait.await(api, thumbUploaded.id)
                        when (audited.status) {
                            "PASS" -> ge.mo.lin.common.config.MediaUrl.resolve(audited.url)
                                ?: audited.url
                            "BLOCK" -> {
                                val msg = MediaAuditWait.blockMessage("chat_image", audited.reason)
                                UgbTip.error(this@ChatActivity, msg)
                                error(msg)
                            }
                            // 审核较慢：不带封面直接发，接收端会用视频首帧兜底（与 #33 一致）。
                            else -> ""
                        }
                    }
                }
            }
            sendViaTim(
                ChatOutboundRequest(
                    type = "VIDEO",
                    text = "[视频]",
                    url = videoUrl,
                    thumbUrl = thumbUrl,
                    durationMs = durationMs,
                    width = width,
                    height = height,
                    sizeBytes = uploadedVideo.bytes,
                    clientMsgId = newClientMsgId(),
                    targetUserId = peerId,
                ),
            )
        } finally {
            thumbFile?.delete()
        }
    }

    private class VideoMeta(val durationMs: Int, val width: Int, val height: Int, val thumb: java.io.File?)

    /** 读取时长/宽高并抽首帧封面；任何一步失败都退回 0 / 无封面，绝不抛出。 */
    private fun readVideoMetaBestEffort(uri: android.net.Uri): VideoMeta {
        val retriever = android.media.MediaMetadataRetriever()
        try {
            if (runCatching { retriever.setDataSource(this, uri) }.isFailure) {
                return VideoMeta(0, 0, 0, null)
            }
            fun meta(key: Int): Int =
                runCatching { retriever.extractMetadata(key) }.getOrNull()
                    ?.toIntOrNull()?.coerceAtLeast(0) ?: 0
            val thumb = runCatching {
                val frame = retriever.getFrameAtTime(0L, android.media.MediaMetadataRetriever.OPTION_CLOSEST_SYNC)
                    ?: return@runCatching null
                // 封面限制最长边 720：4K 首帧原样上传既慢又浪费审核配额。
                val scaled = scaleFrameWithin(frame, 720)
                if (scaled !== frame) frame.recycle()
                try {
                    val out = java.io.File(cacheDir, "chat_vid_thumb_${System.currentTimeMillis()}.jpg")
                    out.outputStream().use { stream ->
                        scaled.compress(android.graphics.Bitmap.CompressFormat.JPEG, 82, stream)
                    }
                    out
                } finally {
                    scaled.recycle()
                }
            }.getOrNull()
            return VideoMeta(
                durationMs = meta(android.media.MediaMetadataRetriever.METADATA_KEY_DURATION),
                width = meta(android.media.MediaMetadataRetriever.METADATA_KEY_VIDEO_WIDTH),
                height = meta(android.media.MediaMetadataRetriever.METADATA_KEY_VIDEO_HEIGHT),
                thumb = thumb,
            )
        } finally {
            runCatching { retriever.release() }
        }
    }

    private fun scaleFrameWithin(frame: android.graphics.Bitmap, maxEdge: Int): android.graphics.Bitmap {
        val longest = maxOf(frame.width, frame.height)
        if (longest <= maxEdge) return frame
        val ratio = maxEdge.toDouble() / longest
        return android.graphics.Bitmap.createScaledBitmap(
            frame,
            (frame.width * ratio).toInt().coerceAtLeast(1),
            (frame.height * ratio).toInt().coerceAtLeast(1),
            true,
        )
    }

    private fun flashStatusOf(message: ChatMessage): String =
        rawFlashStatusOf(message).let { status ->
            // 接收方本机已看过但服务端 burn 尚未成功：本地一律按已销毁处理（#11）。
            if (status.isNotEmpty() && status != "DESTROYED" &&
                message.senderId != sessions.userId &&
                FlashViewLedger.isViewed(conversationId, message.id)
            ) "DESTROYED" else status
        }

    /** 补偿：把本机已查看、服务端未确认销毁的闪照重新 burn。 */
    private fun retryPendingFlashBurns() {
        val conv = conversationId
        if (conv.isBlank()) return
        val pending = FlashViewLedger.pendingBurns(conv)
        if (pending.isEmpty()) return
        lifecycleScope.launch {
            var changed = false
            for (messageId in pending) {
                val ok = runCatching { NetworkModule.api.burnFlashImage(conv, messageId) }
                    .onFailure { if (it is kotlinx.coroutines.CancellationException) throw it }
                    .isSuccess
                if (ok) {
                    FlashViewLedger.markBurned(conv, messageId)
                    changed = true
                }
            }
            if (changed) refreshMessagesFromServer(scroll = false)
        }
    }

    private fun rawFlashStatusOf(message: ChatMessage): String {
        if (!message.type.equals("FLASH_IMAGE", true) && !message.type.equals("FLASH", true)) {
            val json = runCatching { org.json.JSONObject(message.contentJson) }.getOrNull()
            if (json?.optBoolean("flash") != true) return ""
            return json.optString("flashStatus").ifBlank { "PENDING" }.uppercase()
        }
        val json = runCatching { org.json.JSONObject(message.contentJson) }.getOrNull()
        return json?.optString("flashStatus")?.ifBlank { "PENDING" }?.uppercase()
            ?: if (message.content.contains("已销毁")) "DESTROYED" else "PENDING"
    }

    private fun flashUrlOf(message: ChatMessage): String? {
        val fromJson = runCatching {
            org.json.JSONObject(message.contentJson).optString("url").takeIf { it.isNotBlank() }
        }.getOrNull()
        return ge.mo.lin.common.config.MediaUrl.resolve(fromJson) ?: fromJson
    }

    private fun sendDrawableSticker(@androidx.annotation.DrawableRes resId: Int) {
        lifecycleScope.launch {
            runCatching {
                // #35：内置表情只上传一次，之后复用同一条已审核通过的 chat_image。
                // 否则每发一次都产生新存储 + 新审核，并因 AUDITING 被服务端拒绝（发送失败）。
                val url = BuiltinStickerCache.url(sessions.userId, resId) ?: uploadBuiltinSticker(resId)
                sendViaTim(
                    ChatOutboundRequest(
                        type = "IMAGE",
                        text = "[图片]",
                        url = url,
                        clientMsgId = newClientMsgId(),
                        targetUserId = peerId,
                    ),
                )
            }.onFailure {
                UgbTip.show(binding.root, ApiErrorMapper.message(it))
            }
        }
    }

    /** 内置表情首次发送：上传一次 → 等审核通过 → 把地址缓存到当前账号名下。 */
    private suspend fun uploadBuiltinSticker(@androidx.annotation.DrawableRes resId: Int): String =
        withContext(Dispatchers.IO) {
            val file = java.io.File(cacheDir, "builtin_" + resId + "_" + System.currentTimeMillis() + ".jpg")
            try {
                resources.openRawResource(resId).use { input ->
                    file.outputStream().use { output -> input.copyTo(output) }
                }
                val uploaded = MediaUploader.uploadFile(file, MediaUploadPlan.CHAT_IMAGE, api)
                val url = when {
                    uploaded.auditStatus.equals("PASS", true) ->
                        ge.mo.lin.common.config.MediaUrl.resolve(uploaded.url) ?: uploaded.url
                    uploaded.auditStatus.equals("BLOCK", true) ->
                        error(MediaAuditWait.blockMessage("chat_image", uploaded.auditReason))
                    else -> {
                        val audited = MediaAuditWait.await(api, uploaded.id)
                        when (audited.status) {
                            "PASS" -> ge.mo.lin.common.config.MediaUrl.resolve(audited.url) ?: audited.url
                            "BLOCK" -> error(MediaAuditWait.blockMessage("chat_image", audited.reason))
                            else -> error("表情审核较慢，请稍后再试")
                        }
                    }
                }
                if (url.isBlank()) error("表情地址为空")
                BuiltinStickerCache.put(sessions.userId, resId, url)
                url
            } finally {
                file.delete()
            }
        }

    private fun copyUriToCache(uri: android.net.Uri, name: String): java.io.File {
        val out = java.io.File(cacheDir, name)
        contentResolver.openInputStream(uri)?.use { input ->
            out.outputStream().use { output -> input.copyTo(output) }
        } ?: error("无法读取图片")
        return out
    }

    // openRawResource explicitly supports file-backed drawables (Resources API reference).
    // Callers here copy the built-in hello1..6 JPEG bytes; no XML/vector or color resources.
    // https://developer.android.com/reference/android/content/res/Resources#openRawResource(int)
    @android.annotation.SuppressLint("ResourceType")
    private fun copyDrawableToCache(@androidx.annotation.DrawableRes resId: Int, name: String): java.io.File {
        val out = java.io.File(cacheDir, name)
        resources.openRawResource(resId).use { input ->
            out.outputStream().use { output -> input.copyTo(output) }
        }
        return out
    }

    private fun sendRawText(text: String) {
        if (text.isBlank() || conversationId.isBlank()) return
        lifecycleScope.launch {
            sendViaTim(
                ChatOutboundRequest(
                    type = "TEXT",
                    text = text,
                    clientMsgId = newClientMsgId(),
                    targetUserId = peerId,
                ),
            )
        }
    }

    private fun newClientMsgId(): String = "cli-${sessions.userId}-${UUID.randomUUID()}"

    /** Prepare on ugb-server → TIM send with envelope → UI append from server MessageItem. */
    private suspend fun sendViaTim(request: ChatOutboundRequest, optimistic: Boolean = false): Boolean {
        if (conversationId.isBlank()) return false
        if (editingMessage != null && !optimistic) {
            UgbTip.show(binding.root, "请先保存或取消当前编辑")
            return false
        }
        return runCatching {
            val prepared = api.chatOutbound(conversationId, request).data
            if (prepared.peerImUserId.isNotBlank()) peerImUserId = prepared.peerImUserId
            // A previous SDK delivery/receipt may have succeeded although its response was lost.
            // Reuse the server's authoritative SENT row without sending a second TIM message.
            if (prepared.message.deliveryStatus.equals("SENT", true) ||
                prepared.message.deliveryStatus.equals("DELIVERED", true) || !prepared.message.readAt.isNullOrBlank()) {
                appendMessage(prepared.message)
                return@runCatching
            }
            TimChatClient.ensureLoggedIn(this@ChatActivity)
            val envelope = prepared.envelopeJson
            check(envelope.isNotBlank()) { "IM 信封缺失" }
            val displayText = when (request.type.uppercase()) {
                "FLASH_IMAGE", "FLASH" -> "[闪照]"
                "IMAGE" -> if (request.flash) {
                    "[闪照]"
                } else if (request.url.isNotBlank()) {
                    "[图片] ${request.url}"
                } else {
                    prepared.message.content
                }
                "VIDEO" -> if (request.url.isNotBlank()) "[视频] ${request.url}" else prepared.message.content
                "AUDIO", "VOICE" -> {
                    val sec = (request.durationMs / 1000).coerceAtLeast(1)
                    "[语音] ${sec}″ ${request.url}"
                }
                else -> request.text.ifBlank { prepared.message.content }
            }
            check(prepared.peerImUserId.isNotBlank()) { "缺少腾讯 IM 对端账号" }
            val timMsgId = TimChatClient.sendTextC2C(prepared.peerImUserId, displayText, envelope)
            runCatchingCancellable {
                api.chatDelivered(
                    conversationId,
                    prepared.message.id,
                    ChatDeliveredRequest(
                        clientMsgId = prepared.message.clientMessageId.ifBlank { request.clientMsgId },
                        externalMessageId = timMsgId,
                    ),
                )
            }
            appendMessage(
                prepared.message.copy(
                    content = displayText.ifBlank { prepared.message.content },
                    deliveryStatus = "SENT",
                    externalMessageId = timMsgId,
                ),
            )
        }.onFailure {
            if (it is kotlinx.coroutines.CancellationException) throw it
            if (!optimistic) UgbTip.show(binding.root, ApiErrorMapper.message(it))
        }.isSuccess
    }

    private fun appendMessage(message: ChatMessage) {
        val knownIntent = message.clientMessageId.isNotBlank() && latestChatRows.any {
            it is ChatRow.Message && it.message.clientMessageId == message.clientMessageId
        }
        if (message.senderId == sessions.userId && (message.id.startsWith("local:") || !knownIntent)) {
            clearDeletionTailGap(preserveViewport = false)
            followOwnTail = true
        }
        if (!message.id.startsWith("local:")) chatMotionState.pending.remove(message.clientMessageId)
        val messages = latestChatRows.filterIsInstance<ChatRow.Message>().map { it.message }.toMutableList()
        val matches: (ChatMessage) -> Boolean = { current ->
            current.id == message.id || (message.clientMessageId.isNotBlank() &&
                current.clientMessageId == message.clientMessageId)
        }
        val originalIndex = messages.indexOfFirst(matches)
        if (originalIndex >= 0) {
            // Confirmation replaces the pending row where it already was; another
            // send completing first must not move this intent to the conversation tail.
            messages[originalIndex] = message
            for (i in messages.lastIndex downTo originalIndex + 1) {
                if (matches(messages[i])) messages.removeAt(i)
            }
        } else {
            messages += message
        }
        // Time rows are derived from the remaining ordered messages. Removing only
        // the old pending message leaves its orphan separator and duplicates the next.
        val existing = latestChatRows.filter { it is ChatRow.PeerCard || it is ChatRow.SafetyTip }.toMutableList()
        var lastBucket: String? = null
        messages.forEach { current ->
            val bucket = timeBucket(current.createdAt)
            if (bucket != null && bucket != lastBucket) {
                existing += ChatRow.Time(bucket)
                lastBucket = bucket
            }
            existing += ChatRow.Message(current)
        }
        submitChatRows(existing) {
            pendingNewCount = 0
            atBottom = true
            scrollToBottom(force = true)
            hideScrollToBottomButton()
        }
    }

    private fun bindTimSession() {
        TimChatClient.ensureListener(
            onIncoming = { incoming ->
                // 仅单聊：忽略一切群消息推送
                val relevant = when {
                    incoming.isGroup -> false
                    peerImUserId.isNotBlank() &&
                        (incoming.peerImUserId == peerImUserId || incoming.peerImUserId.isBlank()) -> true
                    peerImUserId.isBlank() -> true
                    else -> false
                }
                if (!relevant) return@ensureListener
                if (incoming.msgType.equals(TimChatClient.TYPE_TYPING, ignoreCase = true)) {
                    val stop = incoming.text.equals("stop", ignoreCase = true)
                    runOnUiThread {
                        if (stop) setPeerTyping(false) else setPeerTyping(true)
                    }
                    return@ensureListener
                }
                val isRefreshPing = incoming.msgType.equals("ugb_chat_refresh", ignoreCase = true)
                runOnUiThread {
                    if (!isRefreshPing) setPeerTyping(false)
                    lifecycleScope.launch {
                        // 刷新信令不是聊天内容，不记已读；短延迟后拉两次，吃掉落库时序差
                        if (!isRefreshPing) markLocalRead()
                        if (isRefreshPing) delay(120)
                        refreshMessagesFromServer(scroll = false)
                        if (isRefreshPing) {
                            delay(700)
                            refreshMessagesFromServer(scroll = false)
                        }
                    }
                }
            },
            onReceipt = { user, _ ->
                if (peerImUserId.isNotBlank() && user != peerImUserId) return@ensureListener
                runOnUiThread {
                    lifecycleScope.launch { refreshMessagesFromServer(scroll = false) }
                }
            },
            onRevoked = {
                runOnUiThread {
                    lifecycleScope.launch { refreshMessagesFromServer(scroll = false) }
                }
            },
        )
        lifecycleScope.launch {
            runCatching { TimChatClient.ensureLoggedIn(this@ChatActivity) }
            markLocalRead()
            startSoftRefresh()
        }
    }

    private suspend fun markLocalRead() {
        if (conversationId.isBlank()) return
        // 会员「悄悄看消息」：清服务端未读，但不向对方发已读（含 TIM）。
        // 仅当服务端明确 quietReadApplied=false 时才 markC2CRead；
        // 接口失败则不调 TIM，避免会员状态抖动时 TIM 侧泄漏已读（DB 闸门仍兜底）。
        val quietApplied = runCatchingCancellable {
            api.markConversationRead(conversationId).data.quietReadApplied
        }.getOrNull()
        if (quietApplied == false && peerImUserId.isNotBlank()) {
            runCatching { TimChatClient.markC2CRead(peerImUserId) }
        }
    }

    private fun startSoftRefresh() {
        refreshJob?.cancel()
        refreshJob = lifecycleScope.launch {
            while (coroutineContext.isActive) {
                // 略加快：编辑/清单勾选依赖拉历史，5s 体感偏慢
                delay(2_500)
                // 被下一个页面盖住（stopped）后不再后台拉会话，回到前台再继续
                if (!pollGate.shouldRun) continue
                adapter.refreshPendingDeliveryLabels()
                refreshMessagesFromServer(scroll = false)
            }
        }
    }

    private var giftHistorySeeded = false

    private suspend fun refreshMessagesFromServer(scroll: Boolean) {
        if (conversationId.isBlank() || deletingMessages.isNotEmpty()) return
        // 勾选/编辑提交中禁止软刷新覆盖本地态，避免「点了又弹回」
        if (taskToggleBusy.isNotEmpty() || editSubmitting) return
        val requestedAtVersion = chatRowsVersion
        runCatching { api.chatMessages(conversationId) }
            .onSuccess { page ->
                if (deletingMessages.isNotEmpty() || requestedAtVersion != chatRowsVersion) return@onSuccess
                if (taskToggleBusy.isNotEmpty() || editSubmitting) return@onSuccess
                val msgs = page.data.items
                val currentMsgs = latestChatRows.filterIsInstance<ChatRow.Message>().map { it.message }
                val knownIds = currentMsgs.map { it.id }.toHashSet()
                if (!giftHistorySeeded) {
                    msgs.forEach { seedGiftRecord(it) }
                    giftHistorySeeded = true
                } else {
                    msgs.filter { it.id !in knownIds }.forEach { maybePlayGiftFromMessage(it) }
                }
                val sameIds = msgs.map { it.id } == currentMsgs.map { it.id }
                val sameRead = msgs.map { it.readAt } == currentMsgs.map { it.readAt }
                val grew = msgs.size > currentMsgs.size ||
                    (msgs.isNotEmpty() && currentMsgs.isNotEmpty() && msgs.last().id != currentMsgs.last().id)
                val sameDelivery = msgs.map { it.deliveryStatus } == currentMsgs.map { it.deliveryStatus }
                val sameContent = msgs.map { it.contentJson } == currentMsgs.map { it.contentJson }
                val sameBody = msgs.map { it.content } == currentMsgs.map { it.content }
                val sameReactions = msgs.map { it.reactions } == currentMsgs.map { it.reactions }
                if (!sameIds || !sameRead || !sameDelivery || !sameContent || !sameBody || !sameReactions) {
                    val card = latestChatRows.filterIsInstance<ChatRow.PeerCard>().firstOrNull()
                    val plan = ChatSoftRefreshPlan.plan(
                        currentIds = currentMsgs.map { it.id },
                        incomingIds = msgs.map { it.id },
                        atBottom = atBottom,
                    )
                    if (!plan.rerender) {
                        // 用户在翻历史（如从搜索结果跳到旧消息）：只累计新消息，不整页覆盖视图
                        if (plan.appended > 0) {
                            pendingNewCount += plan.appended
                            showScrollToBottomButton()
                        }
                        return@onSuccess
                    }
                    renderList(card?.profile, card?.trends.orEmpty(), msgs) {
                        when {
                            scroll -> {
                                atBottom = true
                                pendingNewCount = 0
                                scrollToBottom(force = true)
                                hideScrollToBottomButton()
                            }
                            plan.appended > 0 || grew -> onIncomingOrListGrew(plan.appended)
                            else -> Unit
                        }
                    }
                }
            }
    }

    private fun seedGiftRecord(message: ChatMessage) {
        val isGift = message.type.equals("GIFT", ignoreCase = true) ||
            message.type.equals("ugb_gift", ignoreCase = true)
        if (!isGift) return
        val json = runCatching { org.json.JSONObject(message.contentJson) }.getOrNull()
        val recordNo = json?.optString("recordNo").orEmpty()
            .ifBlank { message.clientMessageId.removePrefix("gift-") }
        if (recordNo.isNotBlank()) seenGiftRecordNos.add(recordNo)
    }

    private var voiceMode = false

    private fun toggleVoiceMode() {
        if (expandedComposer) setComposerExpanded(false)
        voiceMode = !voiceMode
        binding.messageInput.isVisible = !voiceMode
        binding.voiceHoldButton.isVisible = voiceMode
        binding.btnEmoji.isVisible = !voiceMode
        binding.expandComposer.isVisible = !voiceMode
        binding.emojiPanel.isVisible = false
        if (voiceMode) {
            val imm = getSystemService(android.content.Context.INPUT_METHOD_SERVICE) as? android.view.inputmethod.InputMethodManager
            imm?.hideSoftInputFromWindow(binding.messageInput.windowToken, 0)
        }
    }

    private fun openGamePanel() {
        val sheet = com.google.android.material.bottomsheet.BottomSheetDialog(
            this,
            R.style.Theme_Ugb_GiftSheet,
        )
        val panel = layoutInflater.inflate(R.layout.view_chat_game_panel, null)
        val density = resources.displayMetrics.density
        val topRadius = 24f * density
        panel.outlineProvider = object : android.view.ViewOutlineProvider() {
            override fun getOutline(view: View, outline: android.graphics.Outline) {
                outline.setRoundRect(0, 0, view.width, view.height + topRadius.toInt(), topRadius)
            }
        }
        panel.clipToOutline = true
        panel.findViewById<AcrylicBlurView>(R.id.gamePanelBlur)?.setupWith(
            target = binding.chatBlurCapture,
            overlay = AcrylicBlurView.DEFAULT_OVERLAY,
            radiusDp = 52f,
            downsample = 4f,
        )
        val contentColumn = panel.findViewById<View>(R.id.gamePanelContent)
        val contentHost = panel.findViewById<View>(R.id.gameContentHost)
        val grid = panel.findViewById<RecyclerView>(R.id.gameGrid)
        val sub = panel.findViewById<TextView>(R.id.gamePanelSub)
        val web = panel.findViewById<android.webkit.WebView>(R.id.gameWeb)
        GiftPanelLayout.applyContentNavPadding(contentColumn, GiftPanelLayout.navInset(this))
        val games = listOf(
            GameEntry("gomoku", R.drawable.ic_game_gomoku, getString(R.string.chat_game_gomoku), getString(R.string.chat_game_gomoku_hint)),
            GameEntry("cards", R.drawable.ic_game_cards, getString(R.string.chat_game_cards), getString(R.string.chat_game_cards_hint)),
            GameEntry("pool", R.drawable.ic_game_pool, getString(R.string.chat_game_pool), getString(R.string.chat_game_pool_hint)),
            // 「你画我猜」入口换成本地「随心涂鸦」：不走邀请/对局链路，画完作为图片消息发送
            GameEntry(DOODLE_ENTRY_ID, R.drawable.ic_game_doodle, getString(R.string.chat_game_doodle), getString(R.string.chat_game_doodle_hint)),
            GameEntry("mines", R.drawable.ic_game_mines, getString(R.string.chat_game_mines), getString(R.string.chat_game_mines_hint)),
            GameEntry("littlego", R.drawable.ic_game_littlego, getString(R.string.chat_game_littlego), getString(R.string.chat_game_littlego_hint)),
        )
        GiftPanelLayout.sizeGameGrid(contentHost, games.size)
        grid.layoutManager = GiftPanelLayout.fixedGrid(this, 3)
        GiftPanelLayout.applyGameGridGaps(grid)
        GiftPanelLayout.lockRecycler(grid)
        fun showHome() {
            grid.isVisible = true
            sub.isVisible = true
            web.isVisible = false
            web.loadUrl("about:blank")
        }
        grid.adapter = GameGridAdapter(games) { entry ->
            if (entry.id == DOODLE_ENTRY_ID) {
                openDoodle(sheet)
                return@GameGridAdapter
            }
            val type = ge.mo.lin.feature.game.dual.MiniGameType.fromId(entry.id)
            if (type != null) {
                launchMiniGameInvite(type, sheet)
            } else {
                UgbTip.show(binding.root, R.string.chat_game_coming_soon)
            }
        }
        web.setBackgroundColor(android.graphics.Color.TRANSPARENT)
        ge.mo.lin.common.security.WebUrlPolicy.configure(web.settings)
        web.settings.javaScriptEnabled = true
        web.settings.domStorageEnabled = false
        GiftPanelLayout.lockWebView(web)
        val gameGrant = java.util.concurrent.atomic.AtomicReference<ge.mo.lin.common.security.WebCapabilityGrant?>()
        web.webViewClient = object : android.webkit.WebViewClient() {
            override fun onPageStarted(view: android.webkit.WebView?, url: String?, favicon: android.graphics.Bitmap?) {
                val page = ge.mo.lin.common.security.WebUrlPolicy.page(url.orEmpty())
                if (page?.asset != "h5/im_game.html") {
                    gameGrant.getAndSet(null)?.revoke()
                    web.removeJavascriptInterface("UgbGame")
                    if (url != "about:blank") web.stopLoading()
                    return
                }
                if (gameGrant.get()?.page?.url != page.url) {
                    gameGrant.getAndSet(null)?.revoke()
                    web.removeJavascriptInterface("UgbGame")
                    val grant = ge.mo.lin.common.security.WebUrlPolicy.grant(page)
                    gameGrant.set(grant)
                    web.addJavascriptInterface(GameJsBridge(sheet, ::showHome) {
                        gameGrant.get() === grant && grant.permits(ge.mo.lin.common.security.WebCapability.GAME)
                    }, "UgbGame")
                    web.stopLoading()
                    web.loadUrl(page.url)
                }
            }

            override fun shouldInterceptRequest(view: android.webkit.WebView?, request: android.webkit.WebResourceRequest?): android.webkit.WebResourceResponse? {
                val page = gameGrant.get()?.page ?: return ge.mo.lin.common.security.WebUrlPolicy.blockedResponse()
                return ge.mo.lin.common.security.WebUrlPolicy.intercept(this@ChatActivity, page, request?.url?.toString().orEmpty(), request?.isForMainFrame == true)
            }

            override fun shouldOverrideUrlLoading(view: android.webkit.WebView?, request: android.webkit.WebResourceRequest?): Boolean {
                if (request?.isForMainFrame != true) return true
                val u = request.url.toString()
                if (gameGrant.get()?.permits(ge.mo.lin.common.security.WebCapability.GAME) == true) handleGameDeepLink(u, sheet, ::showHome)
                return true
            }

            @Deprecated("Deprecated in Java")
            override fun shouldOverrideUrlLoading(view: android.webkit.WebView?, url: String?): Boolean {
                if (gameGrant.get()?.permits(ge.mo.lin.common.security.WebCapability.GAME) == true) handleGameDeepLink(url.orEmpty(), sheet, ::showHome)
                return true
            }
        }
        sheet.setOnDismissListener {
            gameGrant.getAndSet(null)?.revoke()
            web.removeJavascriptInterface("UgbGame")
            web.destroy()
        }
        GiftPanelLayout.attach(
            sheet,
            panel,
            this,
            sheetBgRes = R.drawable.bg_chat_game_panel_sheet,
            sheetFill = GiftPanelLayout.GAME_SHEET_FILL,
        )
        sheet.show()
    }

    private data class GameEntry(
        val id: String,
        val iconRes: Int,
        val name: String,
        val hint: String,
    )

    private class GameGridAdapter(
        private val items: List<GameEntry>,
        private val onClick: (GameEntry) -> Unit,
    ) : RecyclerView.Adapter<GameGridAdapter.Holder>() {

        override fun onCreateViewHolder(parent: android.view.ViewGroup, viewType: Int): Holder {
            val v = android.view.LayoutInflater.from(parent.context)
                .inflate(R.layout.view_chat_game_item, parent, false)
            return Holder(v)
        }

        override fun getItemCount() = items.size

        override fun onBindViewHolder(holder: Holder, position: Int) {
            val item = items[position]
            holder.icon.setImageResource(item.iconRes)
            holder.name.text = item.name
            holder.hint.text = item.hint
            holder.itemView.setOnClickListener { onClick(item) }
        }

        class Holder(view: View) : RecyclerView.ViewHolder(view) {
            val icon: ImageView = view.findViewById(R.id.gameItemIcon)
            val name: TextView = view.findViewById(R.id.gameItemName)
            val hint: TextView = view.findViewById(R.id.gameItemHint)
        }
    }

    private inner class GameJsBridge(
        private val sheet: com.google.android.material.bottomsheet.BottomSheetDialog,
        private val onHome: () -> Unit,
        private val isTrusted: () -> Boolean,
    ) {
        @android.webkit.JavascriptInterface
        fun sendResult(text: String) {
            runOnUiThread {
                if (!isTrusted()) return@runOnUiThread
                if (text.isNotBlank()) {
                    sendRawText(text.trim())
                    UgbTip.show(binding.root, R.string.chat_game_sent)
                }
                sheet.dismiss()
            }
        }

        @android.webkit.JavascriptInterface
        fun inviteGomoku() {
            runOnUiThread { if (isTrusted()) launchMiniGameInvite(ge.mo.lin.feature.game.dual.MiniGameType.GOMOKU, sheet) }
        }

        @android.webkit.JavascriptInterface
        fun inviteCards() {
            runOnUiThread { if (isTrusted()) launchMiniGameInvite(ge.mo.lin.feature.game.dual.MiniGameType.CARDS, sheet) }
        }

        @android.webkit.JavascriptInterface
        fun inviteFight() {
            // 兼容旧 H5：一起玩标枪槽已换成台球
            runOnUiThread { if (isTrusted()) launchMiniGameInvite(ge.mo.lin.feature.game.dual.MiniGameType.POOL, sheet) }
        }

        @android.webkit.JavascriptInterface
        fun invitePool() {
            runOnUiThread { if (isTrusted()) launchMiniGameInvite(ge.mo.lin.feature.game.dual.MiniGameType.POOL, sheet) }
        }

        @android.webkit.JavascriptInterface
        fun openDoodle() {
            runOnUiThread { if (isTrusted()) openDoodle(sheet) }
        }

        @android.webkit.JavascriptInterface
        fun inviteMines() {
            runOnUiThread { if (isTrusted()) launchMiniGameInvite(ge.mo.lin.feature.game.dual.MiniGameType.MINES, sheet) }
        }

        @android.webkit.JavascriptInterface
        fun inviteLittleGo() {
            runOnUiThread { if (isTrusted()) launchMiniGameInvite(ge.mo.lin.feature.game.dual.MiniGameType.LITTLEGO, sheet) }
        }

        @android.webkit.JavascriptInterface
        fun backHome() {
            runOnUiThread { if (isTrusted()) onHome() }
        }
    }

    private fun handleGameDeepLink(
        u: String,
        sheet: com.google.android.material.bottomsheet.BottomSheetDialog,
        showHome: () -> Unit,
    ): Boolean {
        when (ge.mo.lin.common.security.WebUrlPolicy.action(u, game = true)) {
            "invite-gomoku" -> {
                launchMiniGameInvite(ge.mo.lin.feature.game.dual.MiniGameType.GOMOKU, sheet)
                return true
            }
            "invite-cards" -> {
                launchMiniGameInvite(ge.mo.lin.feature.game.dual.MiniGameType.CARDS, sheet)
                return true
            }
            "invite-fight" -> {
                launchMiniGameInvite(ge.mo.lin.feature.game.dual.MiniGameType.POOL, sheet)
                return true
            }
            "invite-pool" -> {
                launchMiniGameInvite(ge.mo.lin.feature.game.dual.MiniGameType.POOL, sheet)
                return true
            }
            "invite-doodle" -> {
                openDoodle(sheet)
                return true
            }
            "invite-mines" -> {
                launchMiniGameInvite(ge.mo.lin.feature.game.dual.MiniGameType.MINES, sheet)
                return true
            }
            "invite-littlego" -> {
                launchMiniGameInvite(ge.mo.lin.feature.game.dual.MiniGameType.LITTLEGO, sheet)
                return true
            }
            "home" -> {
                showHome()
                return true
            }
        }
        return false
    }

    /** 一起玩 →「随心涂鸦」：关掉面板后弹半屏画板，发送走私聊图片消息。 */
    private fun openDoodle(sheet: com.google.android.material.bottomsheet.BottomSheetDialog?) {
        sheet?.dismiss()
        ge.mo.lin.feature.message.doodle.DoodleSheet.show(this, lifecycleScope) { uri ->
            sendImageMessage(uri)
        }
    }

    private fun launchGomokuInvite(
        sheet: com.google.android.material.bottomsheet.BottomSheetDialog?,
    ) {
        launchMiniGameInvite(ge.mo.lin.feature.game.dual.MiniGameType.GOMOKU, sheet)
    }

    private fun launchMiniGameInvite(
        type: ge.mo.lin.feature.game.dual.MiniGameType,
        sheet: com.google.android.material.bottomsheet.BottomSheetDialog?,
    ) {
        if (type.isGuandan) {
            // 掼蛋 2v2：不再私聊 1v1 邀约，统一进匹配大厅（spec guandan-2v2 §7）
            sheet?.dismiss()
            launchGuandanLobby()
            return
        }
        if (peerId.isBlank() || conversationId.isBlank()) {
            UgbTip.show(binding.root, R.string.gomoku_need_peer)
            return
        }
        if (openingDualInvite) return
        openingDualInvite = true
        UgbTip.show(
            binding.root,
            getString(R.string.chat_game_invite_sending, getString(type.titleRes)),
        )
        lifecycleScope.launch {
            try {
                val inviteReq = ge.mo.lin.common.network.GomokuInviteRequest(
                    peerUserId = peerId,
                    conversationId = conversationId,
                )
                val invited = runCatching {
                    when (type) {
                        ge.mo.lin.feature.game.dual.MiniGameType.GOMOKU -> {
                            val env = api.inviteGomoku(inviteReq)
                            env.data.game.id to env.data.inviteText
                        }
                        ge.mo.lin.feature.game.dual.MiniGameType.FIGHT -> {
                            error(getString(R.string.chat_game_fight_removed))
                        }
                        ge.mo.lin.feature.game.dual.MiniGameType.POOL -> {
                            val env = api.invitePool(inviteReq)
                            env.data.game.id to env.data.inviteText
                        }
                        ge.mo.lin.feature.game.dual.MiniGameType.DRAWGUESS -> {
                            val env = api.inviteDrawGuess(inviteReq)
                            env.data.game.id to env.data.inviteText
                        }
                        ge.mo.lin.feature.game.dual.MiniGameType.MINES -> {
                            val env = api.inviteMines(inviteReq)
                            env.data.game.id to env.data.inviteText
                        }
                        ge.mo.lin.feature.game.dual.MiniGameType.LITTLEGO -> {
                            val env = api.inviteLittleGo(inviteReq)
                            env.data.game.id to env.data.inviteText
                        }
                        ge.mo.lin.feature.game.dual.MiniGameType.CARDS,
                        ge.mo.lin.feature.game.dual.MiniGameType.GUANDAN,
                        ge.mo.lin.feature.game.dual.MiniGameType.GUANDAN_PARTY,
                        -> error("掼蛋走匹配大厅")
                    }
                }.getOrElse {
                    UgbTip.show(binding.root, ApiErrorMapper.message(it))
                    return@launch
                }
                val (gameId, inviteText) = invited
                // 服务端已 SUPERSEDE 同对旧局：立刻把聊天里其它同玩法卡标失效，无需再点一次
                val supersedeChanged = ge.mo.lin.feature.game.dual.DualGameInviteCache.markOthersOfTypeExpired(
                    this@ChatActivity,
                    type,
                    keepGameId = gameId,
                    contents = latestChatRows.asSequence()
                        .filterIsInstance<ChatRow.Message>()
                        .map { it.message.content },
                )
                if (supersedeChanged) {
                    adapter.notifyDataSetChanged()
                }
                val text = inviteText.ifBlank {
                    "${getString(type.titleRes)}邀请\n${type.marker}$gameId\n点开即可进入对局"
                }
                val sent = sendViaTim(
                    ChatOutboundRequest(
                        type = "TEXT",
                        text = text,
                        clientMsgId = newClientMsgId(),
                        targetUserId = peerId,
                    ),
                )
                if (sent) {
                    UgbTip.show(binding.root, R.string.chat_game_invite_sent)
                } else {
                    // 对局已创建：即便邀请消息发送失败也进房，避免「点了没反应」
                    UgbTip.show(binding.root, R.string.chat_game_invite_send_failed)
                }
                sheet?.dismiss()
                startDualGameActivity(type, gameId)
            } finally {
                openingDualInvite = false
            }
        }
    }

    private fun openMiniGameFromMessage(content: String) {
        val parsed = ge.mo.lin.feature.game.dual.MiniGameInvite.parse(content) ?: return
        when (parsed.type) {
            ge.mo.lin.feature.game.dual.MiniGameType.CARDS -> {
                UgbTip.show(binding.root, R.string.chat_game_cards_migrated)
                adapter.notifyDataSetChanged()
                return launchGuandanLobby(migrated = true)
            }
            ge.mo.lin.feature.game.dual.MiniGameType.FIGHT -> {
                ge.mo.lin.feature.game.dual.DualGameSession.noteClosed(this, parsed.type, parsed.gameId)
                UgbTip.show(binding.root, R.string.chat_game_fight_removed)
                adapter.notifyDataSetChanged()
                return
            }
            ge.mo.lin.feature.game.dual.MiniGameType.GUANDAN -> return launchGuandanLobby(joinCode = parsed.gameId)
            ge.mo.lin.feature.game.dual.MiniGameType.GUANDAN_PARTY -> return launchGuandanLobby(partyId = parsed.gameId)
            else -> Unit
        }
        if (ge.mo.lin.feature.game.dual.DualGameInviteCache.isExpired(this, parsed.type, parsed.gameId)) {
            UgbTip.show(binding.root, R.string.dual_game_session_expired)
            return
        }
        if (openingDualInvite) return
        openingDualInvite = true
        lifecycleScope.launch {
            try {
                val statusResult = ge.mo.lin.feature.game.dual.DualGameSession.fetchStatus(
                    api,
                    parsed.type,
                    parsed.gameId,
                )
                statusResult
                    .onSuccess { status ->
                        if (ge.mo.lin.feature.game.dual.DualGameSession.isClosedSession(status)) {
                            markDualInviteExpired(parsed.type, parsed.gameId, status)
                            return@onSuccess
                        }
                        if (ge.mo.lin.feature.game.dual.DualGameSession.isEndedSession(status)) {
                            ge.mo.lin.feature.game.dual.DualGameSession.noteEnded(
                                this@ChatActivity,
                                parsed.type,
                                parsed.gameId,
                            )
                            adapter.notifyDataSetChanged()
                        } else {
                            ge.mo.lin.feature.game.dual.DualGameInviteCache.markLive(parsed.type, parsed.gameId)
                        }
                        startDualGameActivity(parsed.type, parsed.gameId)
                    }
                    .onFailure { err ->
                        if (ge.mo.lin.feature.game.dual.DualGameSession.isClosedApiError(err)) {
                            markDualInviteExpired(parsed.type, parsed.gameId, reason = ApiErrorMapper.reason(err))
                        } else {
                            UgbTip.show(binding.root, ApiErrorMapper.message(err))
                        }
                    }
            } finally {
                openingDualInvite = false
            }
        }
    }

    private fun markDualInviteExpired(
        type: ge.mo.lin.feature.game.dual.MiniGameType,
        gameId: String,
        status: String? = null,
        reason: String? = null,
    ) {
        ge.mo.lin.feature.game.dual.DualGameSession.noteClosed(this, type, gameId)
        val tip = when {
            status == "ABANDONED" || reason == "GAME_ABANDONED" -> R.string.dual_game_session_abandoned
            else -> R.string.dual_game_session_expired
        }
        UgbTip.show(binding.root, tip)
        adapter.notifyDataSetChanged()
    }

    private fun probeDualInviteIfNeeded(
        type: ge.mo.lin.feature.game.dual.MiniGameType,
        gameId: String,
    ) {
        val cache = ge.mo.lin.feature.game.dual.DualGameInviteCache
        if (!cache.needsProbe(this, type, gameId)) return
        if (!cache.beginProbe(type, gameId)) return
        lifecycleScope.launch {
            try {
                ge.mo.lin.feature.game.dual.DualGameSession.fetchStatus(api, type, gameId)
                    .onSuccess { status ->
                        when {
                            ge.mo.lin.feature.game.dual.DualGameSession.isClosedSession(status) -> {
                                ge.mo.lin.feature.game.dual.DualGameSession.noteClosed(this@ChatActivity, type, gameId)
                                adapter.notifyDataSetChanged()
                            }
                            ge.mo.lin.feature.game.dual.DualGameSession.isEndedSession(status) -> {
                                ge.mo.lin.feature.game.dual.DualGameSession.noteEnded(this@ChatActivity, type, gameId)
                                adapter.notifyDataSetChanged()
                            }
                            else -> cache.markLive(type, gameId)
                        }
                    }
                    .onFailure { err ->
                        if (ge.mo.lin.feature.game.dual.DualGameSession.isClosedApiError(err)) {
                            ge.mo.lin.feature.game.dual.DualGameSession.noteClosed(this@ChatActivity, type, gameId)
                            adapter.notifyDataSetChanged()
                        } else {
                            // 网络抖动：短时视为 live，避免列表滚动反复打状态接口
                            cache.markLive(type, gameId)
                        }
                    }
            } finally {
                cache.endProbe(type, gameId)
            }
        }
    }

    /**
     * 台球等横屏局：独立 task 启动，Chat 留在原竖屏任务栈，
     * 避免系统因方向切换拆掉聊天页；退出由对局页 REORDER_TO_FRONT 回 Chat。
     */
    private fun startDualGameActivity(type: ge.mo.lin.feature.game.dual.MiniGameType, gameId: String) {
        if (type == ge.mo.lin.feature.game.dual.MiniGameType.FIGHT) {
            UgbTip.show(binding.root, R.string.chat_game_fight_removed)
            return
        }
        val intent = ge.mo.lin.feature.game.dual.DualGameLauncher.intent(
            this,
            type = type,
            gameId = gameId,
            conversationId = conversationId,
            peerId = peerId,
            peerName = binding.peerName.text?.toString().orEmpty(),
            peerAvatar = peerAvatarUrl,
        )
        if (type == ge.mo.lin.feature.game.dual.MiniGameType.POOL) {
            intent.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
        }
        startActivity(intent)
    }

    private fun openGomokuFromMessage(content: String) = openMiniGameFromMessage(content)

    private fun openGiftPanel() {
        giftPanelController.open(
            GiftPanelController.Config(
                roomId = "0",
                receiverUserId = peerId.takeIf { it.isNotBlank() },
                onSent = { gift, result ->
                    playGiftEffect(
                        giftCode = result.giftCode.ifBlank { gift.giftCode },
                        animationUrl = result.animationUrl.ifBlank { gift.animationUrl },
                        giftName = result.giftName.ifBlank { gift.name },
                        recordNo = result.recordNo,
                    )
                    lifecycleScope.launch {
                        // 服务端 PersistGiftCard + TIM 回环；短延迟后拉历史出卡片，避免假插双份。
                        delay(400)
                        refreshMessagesFromServer(scroll = true)
                        delay(1_200)
                        val hasGift = latestChatRows
                            .filterIsInstance<ChatRow.Message>()
                            .any { row ->
                                val type = row.message.type
                                val isGiftType = type.equals("GIFT", true) ||
                                    type.equals("ugb_gift", true)
                                isGiftType && (
                                    row.message.clientMessageId == "gift-${result.recordNo}" ||
                                        row.message.contentJson.contains(result.recordNo)
                                    )
                            }
                        if (!hasGift && peerImUserId.isNotBlank()) {
                            val payload = org.json.JSONObject()
                                .put("type", "ugb_gift")
                                .put("giftId", gift.id)
                                .put("giftCode", gift.giftCode)
                                .put("giftName", result.giftName.ifBlank { gift.name })
                                .put("giftCount", result.giftCount.coerceAtLeast(1))
                                .put("totalU", result.totalSpent())
                                .put("totalDiamond", result.totalSpent())
                                .put("creditedU", result.credited())
                                .put("recordNo", result.recordNo)
                                .put("iconKey", gift.giftCode.ifBlank { gift.name })
                                .put("animationUrl", result.animationUrl.ifBlank { gift.animationUrl.orEmpty() })
                            runCatching {
                                TimChatClient.sendCustomC2C(
                                    peerImUserId,
                                    payload.toString().toByteArray(Charsets.UTF_8),
                                    result.recordNo,
                                    "",
                                )
                            }
                            delay(500)
                            refreshMessagesFromServer(scroll = true)
                        }
                    }
                },
            ),
        )
    }

    private fun playGiftEffect(
        giftCode: String?,
        animationUrl: String?,
        giftName: String?,
        recordNo: String?,
    ) {
        val key = recordNo?.trim().orEmpty()
        if (key.isNotEmpty()) {
            if (!seenGiftRecordNos.add(key)) return
            while (seenGiftRecordNos.size > 64) {
                seenGiftRecordNos.remove(seenGiftRecordNos.first())
            }
        }
        giftEffectPlayer.play(
            giftCode = giftCode,
            animationUrl = animationUrl,
            giftName = giftName,
            recordNo = recordNo,
        )
    }

    private fun maybePlayGiftFromMessage(message: ChatMessage) {
        val isGift = message.type.equals("GIFT", ignoreCase = true) ||
            message.type.equals("ugb_gift", ignoreCase = true)
        if (!isGift) return
        val json = runCatching { org.json.JSONObject(message.contentJson) }.getOrNull()
        val recordNo = json?.optString("recordNo").orEmpty()
            .ifBlank { message.clientMessageId.removePrefix("gift-") }
        playGiftEffect(
            giftCode = json?.optString("giftCode"),
            animationUrl = json?.optString("animationUrl"),
            giftName = json?.optString("giftName"),
            recordNo = recordNo,
        )
    }

    private fun setupEmojiPanel() {
        val emojis = listOf(
            // 笑脸 / 情绪
            "😀", "😃", "😄", "😁", "😆", "😅", "🤣", "😂",
            "🙂", "😉", "😊", "😇", "🥰", "😍", "🤩", "😘",
            "😗", "😚", "😙", "🥲", "😋", "😛", "😜", "🤪",
            "😝", "🤑", "🤗", "🤭", "🤫", "🤔", "🤐", "🤨",
            "😐", "😑", "😶", "😏", "😒", "🙄", "😬", "😮‍💨",
            "🤥", "😌", "😔", "😪", "🤤", "😴", "😷", "🤒",
            "🤕", "🤢", "🤮", "🤧", "🥵", "🥶", "🥴", "😵",
            "🤯", "🤠", "🥳", "🥸", "😎", "🤓", "🧐", "😕",
            "😟", "🙁", "☹️", "😮", "😯", "😲", "😳", "🥺",
            "😦", "😧", "😨", "😰", "😥", "😢", "😭", "😱",
            "😖", "😣", "😞", "😓", "😩", "😫", "🥱", "😤",
            "😡", "😠", "🤬", "😈", "👿", "💀", "☠️", "💩",
            "🤡", "👹", "👺", "👻", "👽", "👾", "🤖", "😺",
            "😸", "😹", "😻", "😼", "😽", "🙀", "😿", "😾",
            // 手势
            "👋", "🤚", "🖐️", "✋", "🖖", "👌", "🤌", "🤏",
            "✌️", "🤞", "🤟", "🤘", "🤙", "👈", "👉", "👆",
            "🖕", "👇", "☝️", "👍", "👎", "✊", "👊", "🤛",
            "🤜", "👏", "🙌", "👐", "🤲", "🤝", "🙏", "✍️",
            "💅", "🤳", "💪", "🦾", "🦿", "🦵", "🦶", "👂",
            "🦻", "👃", "🧠", "🫀", "🫁", "🦷", "🦴", "👀",
            "👁️", "👅", "👄", "💋", "🩸",
            // 人物 / 心
            "👶", "👧", "🧒", "👦", "👩", "🧑", "👨", "🧔",
            "👩‍🦰", "👨‍🦰", "👩‍🦱", "👨‍🦱", "👩‍🦳", "👨‍🦳", "👩‍🦲", "👨‍🦲",
            "👱‍♀️", "👱‍♂️", "🧓", "👴", "👵", "🙍‍♀️", "🙍‍♂️", "🙎‍♀️",
            "🙅", "🙆", "💁", "🙋", "🧏", "🙇", "🤦", "🤷",
            "❤️", "🧡", "💛", "💚", "💙", "💜", "🖤", "🤍",
            "🤎", "💔", "❣️", "💕", "💞", "💓", "💗", "💖",
            "💘", "💝", "💟", "☮️", "✝️", "☪️", "🕉️", "☸️",
            // 动物
            "🐶", "🐱", "🐭", "🐹", "🐰", "🦊", "🐻", "🐼",
            "🐻‍❄️", "🐨", "🐯", "🦁", "🐮", "🐷", "🐽", "🐸",
            "🐵", "🙈", "🙉", "🙊", "🐒", "🐔", "🐧", "🐦",
            "🐤", "🐣", "🐥", "🦆", "🦅", "🦉", "🦇", "🐺",
            "🐗", "🐴", "🦄", "🐝", "🪱", "🐛", "🦋", "🐌",
            "🐞", "🐜", "🪰", "🪲", "🪳", "🦟", "🦗", "🕷️",
            "🐢", "🐍", "🦎", "🦖", "🦕", "🐙", "🦑", "🦐",
            "🦞", "🦀", "🐡", "🐠", "🐟", "🐬", "🐳", "🐋",
            // 食物
            "🍇", "🍈", "🍉", "🍊", "🍋", "🍌", "🍍", "🥭",
            "🍎", "🍏", "🍐", "🍑", "🍒", "🍓", "🫐", "🥝",
            "🍅", "🫒", "🥥", "🥑", "🍆", "🥔", "🥕", "🌽",
            "🌶️", "🫑", "🥒", "🥬", "🥦", "🧄", "🧅", "🍄",
            "🍞", "🥐", "🥖", "🫓", "🥨", "🥯", "🥞", "🧇",
            "🧀", "🍖", "🍗", "🥩", "🥓", "🍔", "🍟", "🍕",
            "🌭", "🥪", "🌮", "🌯", "🫔", "🥙", "🧆", "🥚",
            "🍳", "🥘", "🍲", "🫕", "🥣", "🥗", "🍿", "🧈",
            "🍦", "🍧", "🍨", "🍩", "🍪", "🎂", "🍰", "🧁",
            "🥧", "🍫", "🍬", "🍭", "🍮", "🍯", "🍼", "🥛",
            "☕", "🫖", "🍵", "🧃", "🥤", "🧋", "🍶", "🍺",
            "🍻", "🥂", "🍷", "🥃", "🍸", "🍹", "🧉", "🍾",
            // 活动 / 物品
            "⚽", "🏀", "🏈", "⚾", "🥎", "🎾", "🏐", "🏉",
            "🥏", "🎱", "🪀", "🏓", "🏸", "🏒", "🏑", "🥍",
            "🎮", "🕹️", "🎲", "🧩", "♟️", "🎭", "🎨", "🧵",
            "🧶", "🎼", "🎤", "🎧", "🎷", "🪗", "🎸", "🎹",
            "🎺", "🎻", "🥁", "🎬", "🏹", "🎣", "🤿", "🎽",
            "🎿", "🛷", "⛸️", "🥌", "🎯", "🎱", "🔮", "🪄",
            "🧿", "🎮", "🧸", "🪅", "🪆", "🖼️", "🎨", "🧵",
            // 旅行 / 自然
            "🚗", "🚕", "🚙", "🚌", "🚎", "🏎️", "🚓", "🚑",
            "🚒", "🚐", "🛻", "🚚", "🚛", "🚜", "🏍️", "🛵",
            "🚲", "🛴", "🛹", "🛼", "🚁", "✈️", "🛩️", "🛫",
            "🛬", "🪂", "💺", "🚀", "🛸", "🚉", "🚊", "🚝",
            "🏔️", "⛰️", "🌋", "🗻", "🏕️", "🏖️", "🏜️", "🏝️",
            "🏞️", "🏟️", "🏛️", "🏗️", "🧱", "🏘️", "🏚️", "🏠",
            "🏡", "🏢", "🏣", "🏤", "🏥", "🏦", "🏨", "🏩",
            "🏪", "🏫", "🏬", "🏭", "🏯", "🏰", "💒", "🗼",
            "🗽", "⛪", "🕌", "🛕", "🕍", "⛩️", "🕋", "⛲",
            "⛺", "🌁", "🌃", "🏙️", "🌄", "🌅", "🌆", "🌇",
            "🌉", "♨️", "🎠", "🎡", "🎢", "💈", "🎪",
            // 自然 / 天气
            "🌍", "🌎", "🌏", "🌐", "🗺️", "🗾", "🧭", "🌑",
            "🌒", "🌓", "🌔", "🌕", "🌖", "🌗", "🌘", "🌙",
            "🌚", "🌛", "🌜", "🌝", "🌞", "🪐", "⭐", "🌟",
            "✨", "⚡", "☄️", "💥", "🔥", "🌪️", "🌈", "☀️",
            "🌤️", "⛅", "🌥️", "☁️", "🌦️", "🌧️", "⛈️", "🌩️",
            "🌨️", "❄️", "☃️", "⛄", "🌬️", "💨", "💧", "💦",
            "☔", "☂️", "🌊", "🌫️",
            // 符号 / 庆祝
            "🎉", "🎊", "🎈", "🎁", "🎀", "🎗️", "🎟️", "🎫",
            "🏆", "🏅", "🥇", "🥈", "🥉", "⚽", "🎖️", "🏵️",
            "🎗️", "🎫", "🎪", "🎭", "🎨", "🎬", "🎤", "🎧",
            "💯", "💢", "💬", "👁️‍🗨️", "🗨️", "🗯️", "💭", "💤",
            "💮", "♨️", "💈", "🛑", "🕛", "🕐", "🕑", "🕒",
            "🚩", "✅", "☑️", "✔️", "❌", "❎", "➕", "➖",
            "➗", "✖️", "♾️", "‼️", "⁉️", "❓", "❔", "❕",
            "❗", "〰️", "💱", "💲", "⚕️", "♻️", "⚜️", "🔱",
            "📛", "🔰", "⭕", "✅", "☑️", "✔️", "✖️", "❌",
            "🔴", "🟠", "🟡", "🟢", "🔵", "🟣", "⚫", "⚪",
            "🟤", "🔺", "🔻", "💠", "🔷", "🔶", "🔹", "🔸",
        ).distinct()
        val density = resources.displayMetrics.density
        val cell = (resources.displayMetrics.widthPixels - (16 * density).toInt()) / 8
        binding.emojiGrid.removeAllViews()
        emojis.forEach { emoji ->
            val tv = TextView(this).apply {
                text = emoji
                textSize = 24f
                gravity = Gravity.CENTER
                includeFontPadding = false
                layoutParams = android.widget.GridLayout.LayoutParams().apply {
                    width = cell
                    height = (44 * density).toInt()
                    setGravity(Gravity.CENTER)
                }
                setOnClickListener {
                    val input = binding.messageInput
                    val editable = input.text ?: return@setOnClickListener
                    val length = editable.length
                    val anchor = input.selectionStart.takeIf { it >= 0 }?.coerceAtMost(length) ?: length
                    val cursor = input.selectionEnd.takeIf { it >= 0 }?.coerceAtMost(length) ?: anchor
                    val start = minOf(anchor, cursor)
                    val end = maxOf(anchor, cursor)
                    editable.replace(start, end, emoji)
                    // Respect input filters and keep the picker open for composing several emoji.
                    val inserted = editable.length - (length - (end - start))
                    input.setSelection((start + inserted).coerceIn(0, editable.length))
                }
            }
            binding.emojiGrid.addView(tv)
        }
        binding.emojiDelete.setOnClickListener {
            val editable = binding.messageInput.text ?: return@setOnClickListener
            val end = binding.messageInput.selectionEnd.coerceAtLeast(0)
            if (end <= 0) return@setOnClickListener
            val text = editable.toString()
            val start = Character.offsetByCodePoints(text, 0, text.codePointCount(0, end) - 1)
                .coerceAtLeast(0)
            editable.delete(start, end)
        }

        fun selectEmojiTab(sticker: Boolean) {
            binding.emojiScroll.isVisible = !sticker
            binding.stickerScroll.isVisible = sticker
            val theme = activeTheme()
            binding.emojiTabEmoji.setTextColor(if (sticker) theme.hint else theme.accent)
            binding.emojiTabSticker.setTextColor(if (sticker) theme.accent else theme.hint)
            binding.emojiTabEmoji.paint.isFakeBoldText = !sticker
            binding.emojiTabSticker.paint.isFakeBoldText = sticker
            binding.emojiDelete.isVisible = !sticker
            if (sticker) renderStickerGrid()
        }
        binding.emojiTabEmoji.setOnClickListener { selectEmojiTab(false) }
        binding.emojiTabSticker.setOnClickListener { selectEmojiTab(true) }
        binding.emojiCollapse.setOnClickListener {
            if (binding.emojiPanel.isVisible) toggleEmojiPanel()
        }
        selectEmojiTab(false)
        renderStickerGrid()
    }

    private fun renderStickerGrid() {
        val grid = binding.stickerGrid
        // 等 Grid 量到真实宽度再排布，保证一行 4 个完整露在屏内（含 padding/margin）。
        if (grid.width <= 0) {
            grid.post { renderStickerGrid() }
            return
        }
        val density = resources.displayMetrics.density
        val cellGap = (3 * density).toInt()
        val available = (grid.width - grid.paddingLeft - grid.paddingRight)
            .coerceAtLeast((56 * density).toInt() * 4)
        val stickerCell = ((available - cellGap * 2 * 4) / 4)
            .coerceAtLeast((52 * density).toInt())
        grid.removeAllViews()

        // QQ「+」：从相册添加表情到我的收藏.
        val addCell = ImageView(this).apply {
            layoutParams = android.widget.GridLayout.LayoutParams().apply {
                width = stickerCell
                height = stickerCell
                setMargins(cellGap, cellGap, cellGap, cellGap)
            }
            scaleType = ImageView.ScaleType.CENTER_INSIDE
            setBackgroundResource(R.drawable.bg_sticker_add_cell)
            clipToOutline = true
            outlineProvider = object : android.view.ViewOutlineProvider() {
                override fun getOutline(view: View, outline: android.graphics.Outline) {
                    val r = (12 * density)
                    outline.setRoundRect(0, 0, view.width, view.height, r)
                }
            }
            setPadding(
                (stickerCell * 0.28f).toInt(),
                (stickerCell * 0.28f).toInt(),
                (stickerCell * 0.28f).toInt(),
                (stickerCell * 0.28f).toInt(),
            )
            setImageResource(R.drawable.ic_sticker_add)
            val theme = activeTheme()
            imageTintList = android.content.res.ColorStateList.valueOf(theme.accent)
            contentDescription = getString(R.string.chat_sticker_add)
            setOnClickListener { pickSticker.launch("image/*") }
        }
        binding.stickerGrid.addView(addCell)

        if (userStickers.isEmpty()) {
            val theme = activeTheme()
            val hint = TextView(this).apply {
                layoutParams = android.widget.GridLayout.LayoutParams().apply {
                    width = stickerCell * 3
                    height = stickerCell
                    columnSpec = android.widget.GridLayout.spec(1, 3)
                    setMargins(cellGap, cellGap, cellGap, cellGap)
                }
                gravity = Gravity.CENTER_VERTICAL
                text = getString(R.string.chat_sticker_empty_hint)
                textSize = 12f
                setTextColor(theme.hint)
            }
            binding.stickerGrid.addView(hint)
        }

        // User-collected stickers first (QQ-style「我的表情」).
        userStickers.forEach { sticker ->
            val iv = ImageView(this).apply {
                layoutParams = android.widget.GridLayout.LayoutParams().apply {
                    width = stickerCell
                    height = stickerCell
                    setMargins(cellGap, cellGap, cellGap, cellGap)
                }
                scaleType = ImageView.ScaleType.FIT_CENTER
                ge.mo.lin.common.ui.RoundedImages.clip(this, 10f)
                load(ge.mo.lin.common.config.MediaUrl.resolve(sticker.url) ?: sticker.url) {
                    crossfade(true)
                    placeholder(R.drawable.bg_chat_image_placeholder)
                    error(R.drawable.bg_chat_image_placeholder)
                    fallback(R.drawable.bg_chat_image_placeholder)
                }
                setOnClickListener {
                    sendCollectedSticker(sticker.url)
                    binding.emojiPanel.isVisible = false
                }
                setOnLongClickListener {
                    confirmDeleteSticker(sticker)
                    true
                }
            }
            binding.stickerGrid.addView(iv)
        }
        // Built-in hello stickers remain available.
        val defaults = listOf(
            R.drawable.hello1, R.drawable.hello2, R.drawable.hello3,
            R.drawable.hello4, R.drawable.hello5, R.drawable.hello6,
        )
        defaults.forEach { resId ->
            val iv = ImageView(this).apply {
                layoutParams = android.widget.GridLayout.LayoutParams().apply {
                    width = stickerCell
                    height = stickerCell
                    setMargins(cellGap, cellGap, cellGap, cellGap)
                }
                scaleType = ImageView.ScaleType.FIT_CENTER
                ge.mo.lin.common.ui.RoundedImages.clip(this, 10f)
                load(resId) {
                    crossfade(true)
                    placeholder(R.drawable.bg_chat_image_placeholder)
                }
                setOnClickListener {
                    sendDrawableSticker(resId)
                    binding.emojiPanel.isVisible = false
                }
                setOnLongClickListener {
                    // 内置表情也可收藏到「我的表情」
                    collectDrawableAsSticker(resId)
                    true
                }
            }
            binding.stickerGrid.addView(iv)
        }
    }

    private fun sendCollectedSticker(url: String) {
        if (url.isBlank() || conversationId.isBlank()) return
        lifecycleScope.launch {
            sendViaTim(
                ChatOutboundRequest(
                    type = "IMAGE",
                    text = "[图片]",
                    url = url,
                    clientMsgId = newClientMsgId(),
                    targetUserId = peerId,
                ),
            )
        }
    }

    private fun confirmDeleteSticker(sticker: ge.mo.lin.common.network.ChatStickerItem) {
        if (sticker.id.isBlank()) return
        ge.mo.lin.ui.common.UgbDialog.confirm(
            this,
            title = getString(R.string.chat_sticker_delete),
            message = getString(R.string.chat_sticker_delete_msg),
            positiveText = getString(R.string.chat_sticker_delete),
            onPositive = {
                lifecycleScope.launch {
                    runCatching { api.deleteChatSticker(sticker.id) }
                        .onSuccess {
                            UgbTip.show(binding.root, R.string.chat_sticker_deleted)
                            loadUserStickers()
                        }
                        .onFailure { err ->
                            UgbTip.show(binding.root, ApiErrorMapper.message(err))
                        }
                }
            },
        )
    }

    /** 表情面板与输入法互斥：弹出表情时强制收键盘。 */
    private fun hideChatKeyboard() {
        binding.messageInput.clearFocus()
        // 让焦点离开输入框，否则部分 ROM 会立刻又把 IME 拉起来
        binding.root.isFocusableInTouchMode = true
        binding.root.requestFocus()
        val imm = getSystemService(android.content.Context.INPUT_METHOD_SERVICE)
            as? android.view.inputmethod.InputMethodManager
        val token = binding.messageInput.windowToken ?: window.decorView.windowToken
        imm?.hideSoftInputFromWindow(token, 0)
        imm?.hideSoftInputFromWindow(window.decorView.windowToken, 0)
    }

    /** 一起玩/礼物：等输入法收起后再弹面板，避免 BottomSheet 被 IME 顶高。 */
    private fun runAfterChatKeyboardHidden(block: () -> Unit) {
        hideChatKeyboard()
        if (binding.emojiPanel.isVisible) {
            binding.emojiPanel.isVisible = false
            binding.root.post { syncMessageListChromePadding() }
        }
        if (!imeVisible) {
            block()
            return
        }
        val deadline = android.os.SystemClock.uptimeMillis() + 320L
        fun poll() {
            hideChatKeyboard()
            if (!imeVisible || android.os.SystemClock.uptimeMillis() >= deadline) {
                block()
            } else {
                binding.root.postDelayed({ poll() }, 40L)
            }
        }
        binding.root.post { poll() }
    }

    /** 用户点输入框要打字 / 点输入栏外区域：收起表情面板。 */
    private fun dismissEmojiPanelForKeyboard() {
        if (!binding.emojiPanel.isVisible) return
        binding.emojiPanel.isVisible = false
        binding.root.post { syncMessageListChromePadding() }
    }

    /**
     * 表情面板展开时，点「底部输入栏（含表情面板）」以外的区域即收起，
     * 不抢滚动：仅在 DOWN 时判断并关面板，后续事件仍交给列表。
     */
    override fun dispatchTouchEvent(ev: android.view.MotionEvent): Boolean {
        if (ev.actionMasked == android.view.MotionEvent.ACTION_DOWN && binding.emojiPanel.isVisible) {
            if (!isRawTouchInside(binding.bottomChrome, ev)) {
                dismissEmojiPanelForKeyboard()
            }
        }
        return super.dispatchTouchEvent(ev)
    }

    private fun isRawTouchInside(view: View, ev: android.view.MotionEvent): Boolean {
        if (!view.isShown) return false
        val loc = IntArray(2)
        view.getLocationOnScreen(loc)
        val x = ev.rawX
        val y = ev.rawY
        return x >= loc[0] && x < loc[0] + view.width &&
            y >= loc[1] && y < loc[1] + view.height
    }

    private fun toggleEmojiPanel() {
        val show = binding.emojiPanel.visibility != View.VISIBLE
        if (show) {
            // 先收键盘，再展面板——禁止表情与输入法同时出现
            hideChatKeyboard()
            binding.emojiPanel.isVisible = true
            // 键盘收起有动画，再补一次隐藏，避免 adjustResize 回弹后 IME 残留
            binding.root.post {
                hideChatKeyboard()
                syncMessageListChromePadding()
            }
            binding.root.postDelayed({
                if (binding.emojiPanel.isVisible) hideChatKeyboard()
            }, 120)
        } else {
            binding.emojiPanel.isVisible = false
            binding.root.post { syncMessageListChromePadding() }
        }
    }

    /** 顶栏在线：仅真实 presence；离线显示「离线」。 */
    private fun applyHeaderOnlineStatus(online: Boolean = peerOnline) {
        peerOnline = online
        binding.onlineDot.isVisible = online
        binding.onlineStatus.text = getString(
            if (online) R.string.chat_online else R.string.chat_offline,
        )
    }

    private fun startPresencePolling() {
        presencePollJob?.cancel()
        if (peerId.isBlank()) return
        presencePollJob = lifecycleScope.launch {
            while (isActive) {
                refreshPeerPresence()
                // 开聊页加快轮询：对方进出前台约 3s 内反映（无推送时的折中）
                delay(3_000L)
            }
        }
    }

    private suspend fun refreshPeerPresence() {
        if (peerId.isBlank()) return
        val online = runCatchingCancellable {
            api.presenceBatch(peerId).data.items.firstOrNull { it.id == peerId }?.online
        }.getOrNull()
        if (online != null) {
            applyHeaderOnlineStatus(online)
        }
    }

    private fun collectImageAsSticker(uri: android.net.Uri) {
        lifecycleScope.launch {
            runCatching {
                // #35：收藏必须先审核通过；违规图不能进「我的表情」，也不能存外部 URL。
                val uploaded = MediaUploader.upload(
                    contentResolver,
                    cacheDir,
                    uri,
                    MediaUploadPlan.CHAT_IMAGE,
                    api,
                )
                val url = auditedChatImageUrl(uploaded.id, uploaded.auditStatus, uploaded.auditReason, uploaded.url)
                api.addChatSticker(ge.mo.lin.common.network.ChatStickerAddRequest(url))
            }.onSuccess {
                UgbTip.show(binding.root, R.string.chat_sticker_collected)
                loadUserStickers()
            }.onFailure { err ->
                UgbTip.show(binding.root, ApiErrorMapper.message(err))
            }
        }
    }

    /** 图片审核结论 → 可引用地址：PASS 才返回，BLOCK/超时直接抛。 */
    private suspend fun auditedChatImageUrl(
        mediaId: String,
        auditStatus: String,
        auditReason: String,
        uploadedUrl: String,
    ): String {
        val raw = when {
            auditStatus.equals("PASS", true) -> uploadedUrl
            auditStatus.equals("BLOCK", true) ->
                error(MediaAuditWait.blockMessage("chat_image", auditReason))
            else -> {
                val audited = MediaAuditWait.await(api, mediaId)
                when (audited.status) {
                    "PASS" -> audited.url
                    "BLOCK" -> error(MediaAuditWait.blockMessage("chat_image", audited.reason))
                    else -> error("审核较慢，请稍后再试")
                }
            }
        }
        val resolved = ge.mo.lin.common.config.MediaUrl.resolve(raw) ?: raw.takeIf { it.isNotBlank() }
        return resolved ?: error("图片地址为空")
    }

    private fun collectDrawableAsSticker(@androidx.annotation.DrawableRes resId: Int) {
        lifecycleScope.launch {
            runCatching {
                // 内置表情收藏复用同一条已审核媒体，不再重复上传（否则每收藏一次就多一条存储）。
                val url = BuiltinStickerCache.url(sessions.userId, resId) ?: uploadBuiltinSticker(resId)
                api.addChatSticker(ge.mo.lin.common.network.ChatStickerAddRequest(url))
            }.onSuccess {
                UgbTip.show(binding.root, R.string.chat_sticker_collected)
                loadUserStickers()
            }.onFailure { err ->
                UgbTip.show(binding.root, ApiErrorMapper.message(err))
            }
        }
    }

    private fun historySignature(messages: List<ChatMessage>): String =
        messages.joinToString("|") { "${it.id}:${it.deliveryStatus}:${it.content}:${it.readAt.orEmpty()}" }

    private fun resolvePeerIdFrom(messages: List<ChatMessage>) {
        if (peerId.isNotBlank()) return
        val me = sessions.userId
        peerId = messages.asReversed()
            .firstOrNull { it.senderId.isNotBlank() && it.senderId != me }
            ?.senderId
            .orEmpty()
    }

    /** First paint / refresh: hide skeleton and scroll only after DiffUtil commit. */
    private fun paintHistory(
        messages: List<ChatMessage>,
        profile: PublicProfile?,
        trends: List<TrendItem>,
        scrollToTail: Boolean,
    ) {
        historyInitialPaintDone = messages.isNotEmpty() || historyInitialPaintDone
        renderList(profile, trends, messages) {
            hideHistorySkeleton()
            if (scrollToTail) scrollToBottom(force = true)
        }
    }

    /** 同步首屏：暖缓存立刻出消息；否则立刻出骨架，绝不干等网络。 */
    private fun prepareInitialHistoryPaint() {
        binding.peerHeaderAvatar.visibility = View.GONE
        val cached = ChatHistoryWarmCache.peek(conversationId)?.items
        if (!cached.isNullOrEmpty()) {
            resolvePeerIdFrom(cached)
            paintHistory(
                messages = cached,
                profile = null,
                trends = emptyList(),
                scrollToTail = true,
            )
        } else {
            showHistorySkeleton()
        }
    }

    private fun showHistorySkeleton() {
        if (isDestroyed) return
        val sk = binding.historySkeleton.root
        sk.animate().cancel()
        sk.alpha = 1f
        sk.isVisible = true
        startHistorySkeletonPulse()
        binding.root.post { syncMessageListChromePadding() }
    }

    private fun hideHistorySkeleton() {
        val sk = binding.historySkeleton.root
        if (!sk.isVisible) {
            stopHistorySkeletonPulse()
            return
        }
        stopHistorySkeletonPulse()
        sk.animate().cancel()
        sk.animate()
            .alpha(0f)
            .setDuration(160L)
            .setInterpolator(PathInterpolator(0.2f, 0f, 0f, 1f))
            .withEndAction {
                sk.isVisible = false
                sk.alpha = 1f
            }
            .start()
    }

    private fun startHistorySkeletonPulse() {
        stopHistorySkeletonPulse()
        val sk = binding.historySkeleton.root
        historySkeletonPulse = ValueAnimator.ofFloat(0.55f, 1f).apply {
            duration = 900L
            repeatMode = ValueAnimator.REVERSE
            repeatCount = ValueAnimator.INFINITE
            interpolator = PathInterpolator(0.4f, 0f, 0.2f, 1f)
            addUpdateListener { sk.alpha = it.animatedValue as Float }
            start()
        }
    }

    private fun stopHistorySkeletonPulse() {
        historySkeletonPulse?.cancel()
        historySkeletonPulse = null
    }

    private fun loadPeerAndHistory() {
        lifecycleScope.launch {
            binding.peerHeaderAvatar.visibility = View.GONE

            // 与消息页 prefetch 竞速：短暂等暖缓存，能则先画再拉全量
            if (!historyInitialPaintDone) {
                val warm = ChatHistoryWarmCache.awaitWarm(conversationId)
                val warmItems = warm?.items
                if (!warmItems.isNullOrEmpty()) {
                    resolvePeerIdFrom(warmItems)
                    paintHistory(
                        messages = warmItems,
                        profile = null,
                        trends = emptyList(),
                        scrollToTail = true,
                    )
                } else {
                    showHistorySkeleton()
                }
            }

            val requestedAtVersion = chatRowsVersion
            val cachedItems = ChatHistoryWarmCache.peek(conversationId)?.items
            val paintedFromCache = historyInitialPaintDone && !cachedItems.isNullOrEmpty()

            // 历史与 /me 并行，骨架不再被 currentUser 挡住
            val historyDeferred = async { runCatching { api.chatMessages(conversationId) } }
            val meDeferred = async { runCatching { api.currentUser() } }
            meDeferred.await().onSuccess { me ->
                myAvatarUrl = me.avatarUrl.orEmpty()
            }

            val historyResult = historyDeferred.await()
            historyResult.onFailure {
                if (!historyInitialPaintDone) hideHistorySkeleton()
                UgbTip.show(binding.root, ApiErrorMapper.message(it))
            }
            val networkHistory = historyResult.getOrNull()?.data?.items
            if (networkHistory != null) {
                ChatHistoryWarmCache.put(conversationId, networkHistory)
            }

            val visibleHistory = when {
                requestedAtVersion != chatRowsVersion ->
                    latestChatRows.filterIsInstance<ChatRow.Message>().map { it.message }
                networkHistory != null -> networkHistory
                else -> cachedItems.orEmpty()
            }

            if (networkHistory != null) {
                resolvePeerIdFrom(networkHistory)
                val cacheSig = historySignature(cachedItems.orEmpty())
                val netSig = historySignature(visibleHistory)
                if (!paintedFromCache || cacheSig != netSig) {
                    paintHistory(
                        messages = visibleHistory,
                        profile = null,
                        trends = emptyList(),
                        scrollToTail = true,
                    )
                } else {
                    hideHistorySkeleton()
                }
            } else if (!historyInitialPaintDone) {
                hideHistorySkeleton()
            }

            // Profile / trends must not block the first message paint.
            val profile = if (peerId.isNotBlank()) {
                runCatching { api.userProfile(peerId) }.getOrNull()
            } else null
            if (profile != null) {
                if (profile.nickname.isNotBlank()) binding.peerName.text = profile.nickname
                peerAvatarUrl = profile.avatarUrl.orEmpty().ifBlank { peerAvatarUrl }
                applyHeaderOnlineStatus(profile.online)
            } else {
                refreshPeerPresence()
            }
            val trends = if (peerId.isNotBlank()) {
                runCatching { api.trends(limit = 30) }.getOrNull()
                    ?.data?.items.orEmpty()
                    .filter { it.userId == peerId }
                    .take(3)
            } else emptyList()
            startPresencePolling()
            val cardMessages = latestChatRows.filterIsInstance<ChatRow.Message>().map { it.message }
                .ifEmpty { visibleHistory }
            paintHistory(
                messages = cardMessages,
                profile = profile,
                trends = trends,
                scrollToTail = false,
            )
        }
    }

    /** CUCU 顶栏副标题：刚刚 / N分钟前 / N小时前 / 昨天 / MM-dd */
    private fun formatChatHeaderTime(rfc3339: String): String {
        val parsed = parseChatTime(rfc3339) ?: return ""
        val now = System.currentTimeMillis()
        val diffMin = ((now - parsed.time) / 60000L).coerceAtLeast(0)
        return when {
            diffMin < 1 -> "刚刚"
            diffMin < 60 -> "${diffMin}分钟前"
            diffMin < 60 * 24 -> "${diffMin / 60}小时前"
            diffMin < 60 * 48 -> "昨天"
            else -> SimpleDateFormat("MM-dd", Locale.getDefault()).format(parsed)
        }
    }

    private fun parseChatTime(value: String): Date? {
        val match = Regex("""^(\d{4})-(\d{2})-(\d{2})T(\d{2}):(\d{2}):(\d{2})""")
            .find(value) ?: return null
        val (y, m, d, h, mi, s) = match.destructured
        return Calendar.getInstance(TimeZone.getTimeZone("UTC")).apply {
            clear()
            set(y.toInt(), m.toInt() - 1, d.toInt(), h.toInt(), mi.toInt(), s.toInt())
        }.time
    }

    private fun renderList(
        profile: PublicProfile?,
        trends: List<TrendItem>,
        messages: List<ChatMessage>,
        afterCommit: (() -> Unit)? = null,
    ) {
        val rows = mutableListOf<ChatRow>()
        rows += ChatRow.PeerCard(
            profile = profile,
            avatarUrl = peerAvatarUrl,
            trends = trends,
        )
        rows += ChatRow.SafetyTip
        var lastBucket: String? = null
        messages.forEach { confirmed ->
            if (confirmed.senderId == sessions.userId && confirmed.clientMessageId.isNotBlank() &&
                !confirmed.id.startsWith("local:") &&
                (confirmed.deliveryStatus.equals("SENT", true) ||
                    confirmed.deliveryStatus.equals("DELIVERED", true) || !confirmed.readAt.isNullOrBlank())) {
                chatMotionState.pending.remove(confirmed.clientMessageId)
            }
        }
        val merged = messages.filterNot { msg ->
            (chatMotionState.pending.containsKey(msg.clientMessageId) && !msg.id.startsWith("local:"))
        }.filterNot { it.id.startsWith("local:") } + chatMotionState.pending.values.map { it.message }
        merged.forEach { msg ->
            val bucket = timeBucket(msg.createdAt)
            if (bucket != null && bucket != lastBucket) {
                rows += ChatRow.Time(bucket)
                lastBucket = bucket
            }
            rows += ChatRow.Message(msg)
        }
        adapter.peerAvatarUrl = peerAvatarUrl
        adapter.myAvatarUrl = myAvatarUrl
        submitChatRows(rows) {
            afterCommit?.invoke()
        }
    }

    private fun setComposerExpanded(expanded: Boolean) {
        if (expandedComposer == expanded) return
        expandedComposer = expanded
        binding.composerSurface.setBackgroundResource(if(expanded) R.drawable.bg_composer_surface else android.R.color.transparent)
        binding.composerSurface.clipToOutline = expanded
        binding.composerDivider.isVisible = expanded
        val input = binding.messageInput
        val start = input.selectionStart.coerceAtLeast(0)
        val end = input.selectionEnd.coerceAtLeast(start)
        if (compactInputParent == null) {
            compactInputParent = input.parent as? ViewGroup
            compactInputParams = input.layoutParams
        }
        // Reparent the same editor rather than copying its text: spans, draft and selection survive.
        (input.parent as? ViewGroup)?.removeView(input)
        if (expanded) {
            binding.composerHeader.isVisible = true
            binding.compactEditor.isVisible = false
            binding.expandedEditor.isVisible = true
            binding.expandedEditor.addView(input, android.widget.FrameLayout.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT))
            input.maxHeight = Int.MAX_VALUE
            input.minHeight = 0
            input.setPadding((18 * resources.displayMetrics.density).toInt(), (8 * resources.displayMetrics.density).toInt(),
                (18 * resources.displayMetrics.density).toInt(), (16 * resources.displayMetrics.density).toInt())
        } else {
            binding.composerHeader.isVisible = false
            binding.compactEditor.isVisible = true
            binding.expandedEditor.isVisible = false
            compactInputParent?.addView(input, 0, compactInputParams)
            input.maxHeight = (90 * resources.displayMetrics.density).toInt()
            input.minHeight = (54 * resources.displayMetrics.density).toInt()
            input.setPadding((18 * resources.displayMetrics.density).toInt(), (14 * resources.displayMetrics.density).toInt(),
                (56 * resources.displayMetrics.density).toInt(), (12 * resources.displayMetrics.density).toInt())
        }
        syncExpandedEditorHeight()
        input.gravity = Gravity.TOP or Gravity.START
        binding.expandComposer.contentDescription = getString(if (expanded) R.string.chat_composer_collapse else R.string.chat_composer_expand)
        binding.expandComposer.isSelected = expanded
        binding.composerSurface.animate().cancel()
        binding.composerSurface.scaleX = .985f
        binding.composerSurface.scaleY = .985f
        binding.composerSurface.animate().scaleX(1f).scaleY(1f).setDuration(230)
            .setInterpolator(android.view.animation.OvershootInterpolator(.65f)).start()
        input.setSelection(start.coerceAtMost(input.length()), end.coerceAtMost(input.length()))
        input.requestFocus()
        input.post {
            if (!voiceMode && !isDestroyed) (getSystemService(INPUT_METHOD_SERVICE) as? android.view.inputmethod.InputMethodManager)
                ?.showSoftInput(input, android.view.inputmethod.InputMethodManager.SHOW_IMPLICIT)
        }
    }

    private fun syncExpandedEditorHeight() {
        if (!expandedComposer || binding.root.height == 0) return
        val density = resources.displayMetrics.density
        val ime = ViewCompat.getRootWindowInsets(binding.root)?.getInsets(WindowInsetsCompat.Type.ime())?.bottom ?: 0
        val emoji = if (binding.emojiPanel.isVisible) (240 * density).toInt() else 0
        // IME and emoji are mutually exclusive; during the handover reserve the larger one.
        val available = binding.root.height - binding.topChrome.height - maxOf(ime, emoji) - (180 * density).toInt()
        val height = (available * .65f).toInt().coerceIn((80 * density).toInt(), (180 * density).toInt())
        if (binding.expandedEditor.layoutParams.height != height) {
            binding.expandedEditor.layoutParams = binding.expandedEditor.layoutParams.apply { this.height = height }
        }
    }

    private fun send() {
        if (editingMessage != null) { saveEditedMessage(); return }
        val typedRaw = binding.messageInput.text?.toString().orEmpty().trim()
        if (typedRaw.isEmpty() || conversationId.isBlank()) return
        val typed = ge.mo.lin.common.security.SensitiveWords.mask(this, typedRaw)
        val text = if (quoteDraft.isNotBlank()) {
            ChatQuoteFormat.encode(
                author = quoteAuthorDraft.ifBlank { getString(R.string.chat_quote_peer_fallback) },
                quote = ge.mo.lin.common.security.SensitiveWords.mask(this, quoteDraft),
                body = typed,
            )
        } else typed
        val request = ChatOutboundRequest(type = "TEXT", text = text,
            clientMsgId = newClientMsgId(), targetUserId = peerId)
        val message = ChatMessage(id = "local:${request.clientMsgId}", senderId = sessions.userId,
            content = text, clientMessageId = request.clientMsgId,
            createdAt = SimpleDateFormat("yyyy-MM-dd'T'HH:mm:ss'Z'", Locale.US).apply { timeZone = TimeZone.getTimeZone("UTC") }.format(Date()), deliveryStatus = "LOCAL_SENDING")
        chatMotionState.pending[request.clientMsgId] = ChatMotionViewModel.Pending(request, message, sessions.snapshot())
        adapter.animateNext(request.clientMsgId)
        appendMessage(message)
        binding.messageInput.text?.clear()
        typingEmitter.stop()
        chatDraftKey().takeIf { it.isNotBlank() }?.let { ChatPrefs.clearDraft(it) }
        clearQuote()
        retryOptimisticMessage(request.clientMsgId)
    }

    private fun chatDraftKey(): String =
        peerId.ifBlank { conversationId }

    private fun retryOptimisticMessage(clientId: String) {
        val pending = chatMotionState.pending[clientId] ?: return
        if (pending.origin.generation != sessions.snapshot().generation || pending.message.senderId != sessions.userId) return
        if (!chatMotionState.inFlight.add(clientId)) return
        clearDeletionTailGap(preserveViewport = false)
        followOwnTail = true
        pending.message = pending.message.copy(deliveryStatus = "LOCAL_SENDING")
        refreshOptimisticRows()
        lifecycleScope.launch {
            try {
                val ok = ge.mo.lin.common.network.SessionIntent.run(pending.origin) {
                    sendViaTim(pending.request, optimistic = true)
                }
                if (!ok) pending.message = pending.message.copy(deliveryStatus = "LOCAL_FAILED")
            } finally {
                chatMotionState.inFlight.remove(clientId)
                if (chatMotionState.pending.containsKey(clientId)) {
                    pending.message = pending.message.copy(deliveryStatus = "LOCAL_FAILED")
                    if (!isDestroyed) refreshOptimisticRows()
                }
            }
        }
    }

    private fun refreshOptimisticRows() {
        val rows = latestChatRows.filterIsInstance<ChatRow.Message>()
            .map { it.message }.filterNot { it.id.startsWith("local:") }
        val card = latestChatRows.filterIsInstance<ChatRow.PeerCard>().firstOrNull()
        renderList(card?.profile, card?.trends.orEmpty(), rows)
    }

    private fun setupScrollToBottom() {
        binding.scrollToBottomButton.setOnClickListener {
            clearDeletionTailGap(preserveViewport = false)
            followOwnTail = true
            pendingNewCount = 0
            scrollToBottom(force = true)
            hideScrollToBottomButton()
        }
        binding.messageList.addOnScrollListener(object : RecyclerView.OnScrollListener() {
            override fun onScrollStateChanged(recyclerView: RecyclerView, newState: Int) {
                if (newState == RecyclerView.SCROLL_STATE_DRAGGING) {
                    followOwnTail = false
                    if (ChatPrefs.hideKeyboardOnScroll) hideChatKeyboard()
                }
            }
            override fun onScrolled(recyclerView: RecyclerView, dx: Int, dy: Int) {
                if (dy < 0 && recyclerView.scrollState != RecyclerView.SCROLL_STATE_IDLE) followOwnTail = false
                if (deletionTailGapPx > 0 && recyclerView.scrollState != RecyclerView.SCROLL_STATE_IDLE) {
                    deletionGapDragPx = (deletionGapDragPx - dy).coerceIn(0, deletionTailGapPx)
                    // Retire it only after enough genuine upward travel: removing it
                    // earlier would make end-gap repair jump the reader's viewport.
                    if (deletionGapDragPx >= deletionTailGapPx) clearDeletionTailGap(preserveViewport = true)
                }
                val nearBottom = isNearBottom()
                atBottom = nearBottom
                if (nearBottom) {
                    pendingNewCount = 0
                    hideScrollToBottomButton()
                }
            }
        })
    }

    private fun isNearBottom(): Boolean {
        // Only trust edge scrollability — lastVisible>=N-1 is too loose when the
        // last row is merely peeking and the user is still reading history.
        return !binding.messageList.canScrollVertically(1)
    }

    private fun showScrollToBottomButton() {
        binding.scrollToBottomButton.bringToFront()
        if (binding.scrollToBottomButton.isVisible) return
        binding.scrollToBottomButton.isVisible = true
        binding.scrollToBottomButton.alpha = 0f
        binding.scrollToBottomButton.animate().alpha(1f).setDuration(160).start()
    }

    private fun hideScrollToBottomButton() {
        if (!binding.scrollToBottomButton.isVisible) return
        binding.scrollToBottomButton.animate().alpha(0f).setDuration(120).withEndAction {
            binding.scrollToBottomButton.isVisible = false
            binding.scrollToBottomButton.alpha = 1f
        }.start()
    }

    private fun onIncomingOrListGrew(newCount: Int) {
        if (newCount <= 0) return
        // Wait one frame after DiffUtil commit so canScrollVertically is accurate.
        binding.messageList.post {
            val glued = isNearBottom()
            atBottom = glued
            if (glued) {
                pendingNewCount = 0
                scrollToBottom(force = true)
                hideScrollToBottomButton()
            } else {
                // 检测到新消息且当前不在最底部 → 自动出现右下角跳转按钮.
                pendingNewCount += newCount
                showScrollToBottomButton()
            }
        }
    }

    private fun confirmCollectSticker(imageUrl: String) {
        if (imageUrl.isBlank()) return
        ge.mo.lin.ui.common.UgbDialog.confirm(
            this,
            title = getString(R.string.chat_sticker_collect),
            message = getString(R.string.chat_sticker_collect_msg),
            positiveText = getString(R.string.chat_sticker_collect),
            onPositive = {
                lifecycleScope.launch {
                    runCatchingCancellable {
                        api.addChatSticker(
                            ge.mo.lin.common.network.ChatStickerAddRequest(imageUrl),
                        )
                    }.onSuccess {
                        UgbTip.show(binding.root, R.string.chat_sticker_collected)
                        loadUserStickers()
                    }.onFailure { err ->
                        UgbTip.show(binding.root, ApiErrorMapper.message(err))
                    }
                }
            },
        )
    }

    private fun loadUserStickers() {
        lifecycleScope.launch {
            userStickers = runCatching { api.chatStickers().data.items }.getOrDefault(emptyList())
            renderStickerGrid()
        }
    }

    private fun openPeerProfile() {
        if (peerId.isBlank()) return
        UserProfileActivity.start(this, peerId)
    }

    private fun scrollToBottom(force: Boolean = false) {
        val list = binding.messageList
        val generation = tailScrollGeneration
        list.post {
            if (isDestroyed || adapter.itemCount == 0 || generation != tailScrollGeneration) return@post
            // Composer height can change after clearing text or after the keyboard's
            // last inset frame. Re-measure its occlusion before positioning the tail.
            syncMessageListChromePadding()
            val last = adapter.itemCount - 1
            list.doOnNextLayout alignTail@{
                if (isDestroyed || generation != tailScrollGeneration || list.scrollState == RecyclerView.SCROLL_STATE_DRAGGING) return@alignTail
                val layout = list.layoutManager as? LinearLayoutManager
                val tail = layout?.findViewByPosition(adapter.itemCount - 1)
                if (layout != null && tail != null) {
                    val visibleBottom = list.height - list.paddingBottom
                    val overlap = layout.getDecoratedBottom(tail) - visibleBottom
                    if (overlap > 0) list.scrollBy(0, overlap)
                }
                if (force) {
                    atBottom = true
                    pendingNewCount = 0
                    hideScrollToBottomButton()
                }
            }
            list.scrollToPosition(last)
        }
    }

    private sealed class ChatRow {
        data class PeerCard(
            val profile: PublicProfile?,
            val avatarUrl: String,
            val trends: List<TrendItem>,
        ) : ChatRow()

        data object SafetyTip : ChatRow()
        data class Time(val label: String) : ChatRow()
        data class Message(val message: ChatMessage) : ChatRow()
        /** 对端正在输入：列表尾部气泡三点，不落库。 */
        data object Typing : ChatRow()
    }

    private class ChatListAdapter(
        private val playbackScope: kotlinx.coroutines.CoroutineScope,
        private val myUserId: String,
        private val onPeerAvatarClick: () -> Unit,
        private val onPeerCardClick: () -> Unit,
        private val onMessageLongPress: (ChatMessage, View, String?) -> Unit,
        private val onMessageDoubleTap: (ChatMessage) -> Unit,
        private val isMultiSelect: () -> Boolean,
        private val isMessageSelected: (String) -> Boolean,
        private val onMessageClickInMulti: (String) -> Unit,
        private val onGomokuInvite: (ChatMessage) -> Unit,
        private val isDualInviteExpired: (ge.mo.lin.feature.game.dual.MiniGameType, String) -> Boolean,
        private val onDualInviteVisible: (ge.mo.lin.feature.game.dual.MiniGameType, String) -> Unit,
        private val onFlashImage: (ChatMessage) -> Unit,
        private val isFlashViewedLocally: (ChatMessage) -> Boolean,
        private val onNormalImage: (String) -> Unit,
        private val onVideoClick: (String, String?) -> Unit,
        private val onRetry: (String) -> Unit,
        private val onReactionToggle: (ChatMessage, String) -> Unit,
        private val onTaskToggle: (ChatMessage, Int) -> Unit,
    ) : ListAdapter<ChatRow, RecyclerView.ViewHolder>(DIFF) {
        var peerAvatarUrl: String = ""
        var myAvatarUrl: String = ""
        var chatTheme: ChatThemePalette = ChatThemePalette.current()
            set(value) {
                if (field.id == value.id &&
                    field.accent == value.accent &&
                    field.bubbleStart == value.bubbleStart &&
                    field.bubbleEnd == value.bubbleEnd
                ) {
                    field = value
                    return
                }
                field = value
                notifyDataSetChanged()
            }
        private val animateIds = linkedSetOf<String>()
        fun animateNext(id: String) { animateIds += id }

        /** 气泡列表用 360 预览 + 磁盘缓存键；同 URL 不重绑。 */
        fun bindChatBubbleImage(image: ImageView, rawUrl: String) {
            val resolved = ge.mo.lin.common.config.MediaUrl.resolve(rawUrl) ?: rawUrl
            val requestUrl = ge.mo.lin.common.ui.ProgressiveFeedImages.feedUrl(resolved)
            if (image.getTag(R.id.ugb_coil_bound_url) == requestUrl && image.drawable != null) return
            image.setTag(R.id.ugb_coil_bound_url, requestUrl)
            val density = image.resources.displayMetrics.density
            val w = image.width.coerceAtLeast(image.layoutParams?.width ?: 0).coerceAtLeast(1)
            val h = image.height.coerceAtLeast(image.layoutParams?.height ?: 0).coerceAtLeast(1)
            val target = (220 * density).toInt()
            val sideW = w.coerceAtLeast(160).coerceAtMost(target * 2)
            val sideH = h.coerceAtLeast(160).coerceAtMost(target * 2)
            image.load(requestUrl) {
                size(sideW, sideH)
                memoryCacheKey("chat-bubble:$requestUrl:${sideW}x$sideH")
                diskCacheKey("chat-bubble:$requestUrl:${sideW}x$sideH")
                crossfade(image.drawable == null)
                // 删除动效在软件画布采样，需关闭 hardware bitmap。
                allowHardware(false)
                placeholder(R.drawable.bg_chat_image_placeholder)
                error(R.drawable.bg_chat_image_placeholder)
                fallback(R.drawable.bg_chat_image_placeholder)
            }
        }

        init {
            playStateHost = this
        }

        fun notifyVoicePlayingChanged(oldId: String?, newId: String?) {
            if (oldId == null && newId == null) return
            for (i in 0 until itemCount) {
                val row = getItem(i)
                if (row is ChatRow.Message &&
                    (row.message.id == oldId || row.message.id == newId)
                ) {
                    notifyItemChanged(i, PAYLOAD_VOICE_PLAY)
                }
            }
        }

        fun refreshPendingDeliveryLabels() {
            currentList.forEachIndexed { index, row ->
                if (row is ChatRow.Message && row.message.senderId == myUserId &&
                    row.message.deliveryStatus.equals("PENDING", true)) {
                    notifyItemChanged(index, PAYLOAD_DELIVERY_AGE)
                }
            }
        }

        override fun getItemViewType(position: Int): Int = when (getItem(position)) {
            is ChatRow.PeerCard -> TYPE_CARD
            is ChatRow.SafetyTip -> TYPE_TIP
            is ChatRow.Time -> TYPE_TIME
            is ChatRow.Typing -> TYPE_TYPING
            is ChatRow.Message -> {
                val msg = (getItem(position) as ChatRow.Message).message
                if (msg.senderId == myUserId) TYPE_MINE else TYPE_PEER
            }
        }

        override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): RecyclerView.ViewHolder {
            val inflater = LayoutInflater.from(parent.context)
            return when (viewType) {
                TYPE_CARD -> PeerCardHolder(inflater.inflate(R.layout.item_chat_peer_card, parent, false))
                TYPE_TIP -> TipHolder(inflater.inflate(R.layout.item_chat_tip, parent, false))
                TYPE_TIME -> TimeHolder(inflater.inflate(R.layout.item_chat_time, parent, false))
                TYPE_TYPING -> TypingHolder(inflater.inflate(R.layout.item_chat_typing, parent, false))
                TYPE_MINE -> MsgHolder(inflater.inflate(R.layout.item_chat_message_mine, parent, false), mine = true)
                else -> MsgHolder(inflater.inflate(R.layout.item_chat_message_peer, parent, false), mine = false)
            }
        }

        override fun onBindViewHolder(holder: RecyclerView.ViewHolder, position: Int) {
            onBindViewHolder(holder, position, mutableListOf())
        }

        override fun onBindViewHolder(
            holder: RecyclerView.ViewHolder,
            position: Int,
            payloads: MutableList<Any>,
        ) {
            val row = getItem(position)
            if (holder is MsgHolder && row is ChatRow.Message &&
                (payloads.contains(PAYLOAD_DELIVERY_AGE) || payloads.contains(PAYLOAD_VOICE_PLAY))) {
                if (payloads.contains(PAYLOAD_DELIVERY_AGE)) holder.bindDeliveryStatus(row.message)
                if (payloads.contains(PAYLOAD_VOICE_PLAY)) holder.bindVoicePlaying(row.message.id == playingMessageId)
                return
            }
            when (row) {
                is ChatRow.PeerCard -> (holder as PeerCardHolder).bind(row, onPeerCardClick)
                is ChatRow.SafetyTip -> Unit
                is ChatRow.Time -> (holder as TimeHolder).bind(row.label)
                is ChatRow.Typing -> (holder as TypingHolder).bind(peerAvatarUrl, chatTheme)
                is ChatRow.Message -> (holder as MsgHolder).bind(
                    row.message,
                    if (holder.mine) myAvatarUrl else peerAvatarUrl,
                    if (!holder.mine) onPeerAvatarClick else null,
                    onMessageLongPress,
                    onMessageDoubleTap,
                    isMultiSelect(),
                    isMessageSelected(row.message.id),
                    onMessageClickInMulti,
                    onGomokuInvite,
                    isDualInviteExpired,
                    onDualInviteVisible,
                    onFlashImage,
                    onNormalImage,
                    onVideoClick,
                    onRetry,
                    onReactionToggle,
                ).also {
                    if (animateIds.remove(row.message.clientMessageId)) {
                        ge.mo.lin.common.ui.UgbMotion.enterChatBubble((holder as MsgHolder).entranceContent())
                    }
                }
            }
        }

        override fun onViewRecycled(holder: RecyclerView.ViewHolder) {
            holder.itemView.animate().cancel()
            holder.itemView.alpha = 1f
            holder.itemView.translationY = 0f
            if (holder is MsgHolder) { holder.resetBubbleMotion(); holder.bindVoicePlaying(false) }
            if (holder is TypingHolder) holder.resetMotion()
            super.onViewRecycled(holder)
        }

        class TypingHolder(view: View) : RecyclerView.ViewHolder(view) {
            private val avatar: ImageView = view.findViewById(R.id.avatar)
            private val bubble: ge.mo.lin.common.ui.OutgoingMessageLayout = view.findViewById(R.id.outgoingBubble)
            private val dots: ge.mo.lin.common.ui.TypingDotsView = view.findViewById(R.id.typingDots)
            private var entered = false

            fun bind(avatarUrl: String, theme: ChatThemePalette) {
                ge.mo.lin.common.ui.CircularAvatar.load(avatar, avatarUrl)
                bubble.background = ge.mo.lin.common.ui.OutgoingBubbleDrawable(
                    bubble.context,
                    incoming = true,
                )
                dots.setDotColor(theme.accent)
                if (!entered) {
                    entered = true
                    ge.mo.lin.common.ui.UgbMotion.enterChatBubble(bubble)
                }
            }

            fun resetMotion() {
                entered = false
                bubble.animate().cancel()
                bubble.alpha = 1f
                bubble.translationY = 0f
            }
        }

        class PeerCardHolder(view: View) : RecyclerView.ViewHolder(view) {
            private val avatar: ImageView = view.findViewById(R.id.peerAvatar)
            private val ageGender: TextView = view.findViewById(R.id.peerAgeGender)
            private val constellation: TextView = view.findViewById(R.id.peerConstellation)
            private val signature: TextView = view.findViewById(R.id.peerSignature)
            private val tagsScroll: View = view.findViewById(R.id.peerTagsScroll)
            private val tags: LinearLayout = view.findViewById(R.id.peerTags)
            private val trendRow: LinearLayout = view.findViewById(R.id.peerTrendRow)

            fun bind(row: ChatRow.PeerCard, onClick: () -> Unit) {
                itemView.setOnClickListener { onClick() }
                CircularAvatar.load(avatar, row.avatarUrl.ifBlank { null })
                val profile = row.profile
                val age = ageOf(profile?.birthYear)
                val female = profile?.gender.equals("FEMALE", true) ||
                    profile?.gender.equals("F", true) ||
                    profile?.gender == "2"
                ageGender.text = if (female) "♀ $age" else "♂ $age"
                ageGender.setBackgroundResource(
                    if (female) R.drawable.shape_chat_user_gender_girl_bg
                    else R.drawable.shape_chat_user_gender_boy_bg,
                )
                ageGender.setTextColor(if (female) 0xFFFF4EA1.toInt() else 0xFF4D9BF5.toInt())
                val zodiac = zodiacOf(profile?.birthday)
                if (zodiac.isNullOrBlank()) {
                    constellation.isVisible = false
                } else {
                    constellation.isVisible = true
                    constellation.text = zodiac
                }

                val bio = profile?.bio?.trim().orEmpty()
                signature.text = if (bio.isBlank()) {
                    itemView.context.getString(R.string.chat_signature_empty)
                } else {
                    itemView.context.getString(R.string.chat_signature_fmt, bio)
                }

                tags.removeAllViews()
                val interests = profile?.interests.orEmpty().filter { it.isNotBlank() }.take(6)
                tagsScroll.isVisible = interests.isNotEmpty()
                interests.forEach { tag ->
                    val tv = TextView(itemView.context).apply {
                        text = tag
                        setTextColor(0xE6181818.toInt())
                        textSize = 11f
                        setBackgroundResource(R.drawable.bg_chat_interest_tag)
                        setPadding(dp(12), dp(5), dp(12), dp(5))
                        includeFontPadding = false
                    }
                    val lp = LinearLayout.LayoutParams(
                        ViewGroup.LayoutParams.WRAP_CONTENT,
                        ViewGroup.LayoutParams.WRAP_CONTENT,
                    ).apply { marginEnd = dp(8) }
                    tags.addView(tv, lp)
                }

                trendRow.removeAllViews()
                val density = itemView.resources.displayMetrics.density
                val size = (56 * density).toInt()
                val gap = (8 * density).toInt()
                val urls = row.trends.mapNotNull { mediaFirstUrl(it.mediaJson) }
                    .ifEmpty {
                        if (row.avatarUrl.isNotBlank()) listOf(row.avatarUrl, row.avatarUrl, row.avatarUrl) else emptyList()
                    }
                    .take(3)
                urls.forEach { url ->
                    val iv = ImageView(itemView.context).apply {
                        layoutParams = LinearLayout.LayoutParams(size, size).apply { marginEnd = gap }
                        scaleType = ImageView.ScaleType.CENTER_CROP
                        load(url) {
                            transformations(RoundedCornersTransformation(8 * density))
                        }
                    }
                    trendRow.addView(iv)
                }
                val more = TextView(itemView.context).apply {
                    layoutParams = LinearLayout.LayoutParams(size, size)
                    gravity = Gravity.CENTER
                    text = "⌃⌃\n查看更多"
                    textSize = 10f
                    setTextColor(0xFF666666.toInt())
                    setBackgroundResource(R.drawable.bg_chat_trend_more)
                    setOnClickListener { onClick() }
                }
                trendRow.addView(more)
            }

            private fun dp(v: Int): Int =
                (v * itemView.resources.displayMetrics.density).toInt()
        }

        class TipHolder(view: View) : RecyclerView.ViewHolder(view)
        class TimeHolder(view: View) : RecyclerView.ViewHolder(view) {
            private val timeText: TextView = view.findViewById(R.id.timeText)
            fun bind(label: String) {
                timeText.text = label
            }
        }

        inner class MsgHolder(view: View, val mine: Boolean) : RecyclerView.ViewHolder(view) {
            private val mdExtraTextTag = "chat_md_extra_text"
            private val messageColumn: View? = view.findViewById(R.id.messageColumn)
            private val messageText: TextView = view.findViewById(R.id.messageText)
            private val quoteBlock: View? = view.findViewById(R.id.quoteBlock)
            private val quoteAccent: View? = view.findViewById(R.id.quoteAccent)
            private val quoteAuthor: TextView? = view.findViewById(R.id.quoteAuthor)
            private val quoteBody: TextView? = view.findViewById(R.id.quoteBody)
            private val messageMediaFrame: View? = view.findViewById(R.id.messageMediaFrame)
            private val messageImage: ImageView? = view.findViewById(R.id.messageImage)
            private val videoThumbLoading: View? = view.findViewById(R.id.videoThumbLoading)
            private val videoPlayBadge: View? = view.findViewById(R.id.videoPlayBadge)
            private val mediaAuditOverlay: UploadProgressView? = view.findViewById(R.id.mediaAuditOverlay)
            private val gomokuInviteCard: View? = view.findViewById(R.id.gomokuInviteCard)
            private val flashInviteCard: View? = view.findViewById(R.id.flashInviteCard)
            private val giftCard: View? = view.findViewById(R.id.giftCard)
            private val voiceBubble: View? = view.findViewById(R.id.voiceBubble)
            private val voiceWave: VoiceWaveView? = view.findViewById(R.id.voiceWave)
            private val voiceDuration: TextView? = view.findViewById(R.id.voiceDuration)
            private val readStatus: TextView? = view.findViewById(R.id.readStatus)
            private val reactionStrip: ViewGroup? = view.findViewById(R.id.reactionStrip)
            private val outgoingBubble: ge.mo.lin.common.ui.OutgoingMessageLayout? = view.findViewById(R.id.outgoingBubble)
            private val linkPreview: ChatLinkPreviewView? = view.findViewById(R.id.linkPreview)
            private val avatar: ImageView = view.findViewById(R.id.avatar)
            private val selectCheck: ImageView? = view.findViewById(R.id.selectCheck)
            private var boundMessageKey: String? = null
            private var linkPreviewGeneration: Int = 0
            private val outgoingTextBackground = ge.mo.lin.common.ui.OutgoingBubbleDrawable(
                view.context,
                incoming = !mine,
                palette = if (mine) chatTheme.toBubblePalette() else null,
            )

            init {
                outgoingBubble?.background = outgoingTextBackground
            }

            private fun syncBubbleTheme() {
                if (!mine) return
                outgoingTextBackground.applyPalette(chatTheme.toBubblePalette())
            }

            private fun resetTextBackground() {
                messageText.background = null
            }

            /** 普通文本气泡：恢复主题气泡底 + 内边距。 */
            private fun applyNormalBubbleChrome() {
                outgoingBubble?.bareContent = false
                outgoingBubble?.background = outgoingTextBackground
                syncBubbleTheme()
            }

            /** MD 表格消息：去掉外层大气泡，只保留表格自身卡片。 */
            private fun applyTableBareChrome() {
                outgoingBubble?.bareContent = true
                outgoingBubble?.background = null
            }

            private fun hideTextColumn() {
                clearMarkdownSegmentViews()
                quoteBlock?.visibility = View.GONE
                linkPreview?.visibility = View.GONE
                linkPreviewGeneration++
                messageText.visibility = View.GONE
                messageText.setOnClickListener(null)
                messageText.setOnLongClickListener(null)
                messageColumn?.setOnClickListener(null)
                messageColumn?.setOnLongClickListener(null)
                messageColumn?.visibility = View.GONE
                // 图片/语音等非文本：恢复默认气泡度量，避免复用脏状态
                outgoingBubble?.bareContent = false
            }

            private fun openHttpsUrl(url: String) {
                val safe = ge.mo.lin.common.security.ExternalImageUrlPolicy.httpsUrl(url) ?: return
                runCatching {
                    itemView.context.startActivity(
                        Intent(Intent.ACTION_VIEW, android.net.Uri.parse(safe)),
                    )
                }
            }

            private fun applyHttpsLinks(cs: CharSequence): CharSequence {
                val underline = if (mine) 0xFFFFFFFF.toInt() else chatTheme.accent
                return ChatHttpsLinks.linkify(cs, underlineColor = underline)
            }

            private fun bindLinkPreviewCard(
                display: String,
                message: ChatMessage,
                multiSelect: Boolean,
                onMessageClickInMulti: (String) -> Unit,
            ) {
                val card = linkPreview ?: return
                val url = ChatHttpsLinks.firstHttpsUrl(display)
                if (url == null) {
                    card.visibility = View.GONE
                    linkPreviewGeneration++
                    return
                }
                val messageKey = message.clientMessageId.ifBlank { message.id }
                val gen = ++linkPreviewGeneration
                val cached = ChatLinkPreviewStore.peek(url)
                if (cached != null && cached.hasUsefulContent) {
                    card.bind(cached, outgoing = mine, accent = chatTheme.accent)
                    card.visibility = View.VISIBLE
                } else {
                    card.visibility = View.GONE
                }
                card.setOnClickListener {
                    if (multiSelect) onMessageClickInMulti(message.id)
                    else openHttpsUrl(card.previewUrl.ifBlank { url })
                }
                card.setOnLongClickListener {
                    onMessageLongPress(message, card, null)
                    true
                }
                playbackScope.launch {
                    val result = ChatLinkPreviewStore.load(url)
                    if (gen != linkPreviewGeneration) return@launch
                    if (boundMessageKey != messageKey) return@launch
                    if (result != null && result.hasUsefulContent) {
                        card.bind(result, outgoing = mine, accent = chatTheme.accent)
                        card.visibility = View.VISIBLE
                    } else if (cached == null) {
                        card.visibility = View.GONE
                    }
                }
            }

            private fun clearMarkdownSegmentViews() {
                val col = messageColumn as? ViewGroup ?: return
                var i = col.childCount - 1
                while (i >= 0) {
                    val child = col.getChildAt(i)
                    val tag = child.tag
                    if (tag == ChatMarkdownTableView.VIEW_TAG ||
                        tag == mdExtraTextTag ||
                        tag == ChatTaskListView.VIEW_TAG
                    ) {
                        col.removeViewAt(i)
                    }
                    i--
                }
            }

            private fun bindTaskListCard(
                data: ChatTaskList.Data,
                message: ChatMessage,
                longPress: (View) -> Boolean,
                multiSelect: Boolean,
                onMessageClickInMulti: (String) -> Unit,
            ) {
                linkPreview?.visibility = View.GONE
                linkPreviewGeneration++
                applyTableBareChrome()
                messageText.visibility = View.GONE
                messageText.text = ""
                messageText.setOnClickListener(null)
                messageText.setOnLongClickListener(null)
                val col = messageColumn as? LinearLayout ?: return
                col.visibility = View.VISIBLE
                // 清掉表格/markdown 附加，保留已有任务卡以便原地 rebind（减少闪烁）
                var existingCard: ChatTaskListView? = null
                var i = col.childCount - 1
                while (i >= 0) {
                    val child = col.getChildAt(i)
                    when (child.tag) {
                        ChatTaskListView.VIEW_TAG ->
                            existingCard = child as? ChatTaskListView
                        ChatMarkdownTableView.VIEW_TAG, mdExtraTextTag ->
                            col.removeViewAt(i)
                    }
                    i--
                }
                val maxW = (280f * itemView.resources.displayMetrics.density).toInt()
                // 仅发送方且消息已落库时可点；接收方只读，杜绝双边并发
                val canToggle = mine &&
                    !multiSelect &&
                    message.senderId == myUserId &&
                    !message.id.startsWith("local:") &&
                    !message.deliveryStatus.startsWith("LOCAL_")
                // 展示用：对每项文案单独脱敏，不破坏 checkbox 结构
                val displayData = ChatTaskList.Data(
                    items = data.items.map { item ->
                        val masked = sanitizeChatText(item.text).ifBlank { item.text }
                        item.copy(text = masked)
                    },
                )
                val card = existingCard ?: ChatTaskListView(itemView.context).also { col.addView(it) }
                card.layoutParams = LinearLayout.LayoutParams(maxW, LinearLayout.LayoutParams.WRAP_CONTENT)
                card.bind(
                    data = displayData,
                    accentColor = chatTheme.accent,
                    interactive = canToggle,
                    onToggle = { index ->
                        when {
                            multiSelect -> onMessageClickInMulti(message.id)
                            canToggle -> onTaskToggle(message, index)
                        }
                    },
                    onLong = { longPress(card) },
                )
                col.isClickable = true
                col.isLongClickable = true
                col.setOnLongClickListener { longPress(col) }
                col.setOnClickListener { if (multiSelect) onMessageClickInMulti(message.id) }
            }

            private fun bindMarkdownSegments(
                display: String,
                longPress: (View) -> Boolean,
                multiClick: (View) -> Unit,
                multiSelect: Boolean,
                message: ChatMessage,
                onMessageClickInMulti: (String) -> Unit,
                onMessageDoubleTap: (ChatMessage) -> Unit,
            ) {
                clearMarkdownSegmentViews()
                val density = itemView.resources.displayMetrics.density
                val col = messageColumn as? LinearLayout
                val segs = ChatLimitedMarkdown.segments(display, outgoing = mine, density = density)
                val hasTable = segs.any { it is ChatLimitedMarkdown.Segment.Table }
                if (!hasTable || col == null) {
                    applyNormalBubbleChrome()
                    col?.setOnClickListener(null)
                    col?.setOnLongClickListener(null)
                    messageText.visibility = View.VISIBLE
                    (messageText as? ChatMessageTextView)?.spoilerOwnerMessage = message
                    messageText.text = applyHttpsLinks(
                        ChatLimitedMarkdown.render(
                            display,
                            outgoing = mine,
                            density = density,
                        ).withSpoilerPersistState(message),
                    )
                    bindLinkPreviewCard(display, message, multiSelect, onMessageClickInMulti)
                    bindTapGestures(
                        messageText,
                        multiSelect,
                        message,
                        onMessageClickInMulti,
                        onMessageDoubleTap,
                        onLong = { longPress(messageText) },
                    ) { }
                    return
                }
                // 含 GFM 表：不套彩色大气泡，表格自带白底主题表头
                applyTableBareChrome()
                linkPreview?.visibility = View.GONE
                linkPreviewGeneration++
                messageText.visibility = View.GONE
                messageText.text = ""
                messageText.setOnClickListener(null)
                messageText.setOnLongClickListener(null)
                val maxW = (280f * density).toInt()
                // 无外层气泡后，旁白文字统一用深色字（表身也是白底风格）
                val textColor = chatTheme.ink
                var added = 0
                var tableIndex = 0
                for (seg in segs) {
                    when (seg) {
                        is ChatLimitedMarkdown.Segment.Text -> {
                            if (seg.content.isBlank()) continue
                            val tv = ChatMessageTextView(itemView.context).apply {
                                tag = mdExtraTextTag
                                layoutParams = LinearLayout.LayoutParams(
                                    LinearLayout.LayoutParams.WRAP_CONTENT,
                                    LinearLayout.LayoutParams.WRAP_CONTENT,
                                )
                                maxWidth = maxW
                                setTextColor(textColor)
                                textSize = 16f
                                setLineSpacing(3f * density, 1f)
                                setBackgroundColor(android.graphics.Color.TRANSPARENT)
                                spoilerOwnerMessage = message
                                text = applyHttpsLinks(
                                    seg.content.withSpoilerPersistState(message, "seg$added"),
                                )
                            }
                            col.addView(tv)
                            added++
                            bindTapGestures(
                                tv,
                                multiSelect,
                                message,
                                onMessageClickInMulti,
                                onMessageDoubleTap,
                                onLong = { longPress(tv) },
                            ) { }
                        }
                        is ChatLimitedMarkdown.Segment.Table -> {
                            if (seg.data.headers.isEmpty() || seg.data.rows.isEmpty()) continue
                            val scroll = ChatMarkdownTableView.wrap(
                                context = itemView.context,
                                data = seg.data,
                                outgoing = mine,
                                theme = chatTheme,
                                maxWidthPx = maxW,
                                message = message,
                                tableIndex = tableIndex++,
                            )
                            col.addView(scroll)
                            added++
                            scroll.setOnLongClickListener { longPress(scroll) }
                            scroll.setOnClickListener { multiClick(it) }
                            scroll.getChildAt(0)?.let { table ->
                                table.isLongClickable = true
                                table.setOnLongClickListener { longPress(scroll) }
                            }
                        }
                    }
                }
                if (added == 0) {
                    clearMarkdownSegmentViews()
                    applyNormalBubbleChrome()
                    messageText.visibility = View.VISIBLE
                    messageText.text = applyHttpsLinks(display)
                    bindLinkPreviewCard(display, message, multiSelect, onMessageClickInMulti)
                    bindTapGestures(
                        messageText,
                        multiSelect,
                        message,
                        onMessageClickInMulti,
                        onMessageDoubleTap,
                        onLong = { longPress(messageText) },
                    ) { }
                    return
                }
                col.isClickable = true
                col.isLongClickable = true
                col.setOnLongClickListener { longPress(col) }
                col.setOnClickListener { multiClick(it) }
            }

            private fun textAnchor(): View {
                if (messageText.isVisible) return messageText
                val col = messageColumn as? ViewGroup
                if (col != null) {
                    for (i in 0 until col.childCount) {
                        val c = col.getChildAt(i)
                        if (c.isVisible && (
                                c.tag == ChatMarkdownTableView.VIEW_TAG ||
                                    c.tag == mdExtraTextTag ||
                                    c.tag == ChatTaskListView.VIEW_TAG
                                )
                        ) {
                            return c
                        }
                    }
                    if (col.isVisible) return col
                }
                return messageText
            }

            private fun bindQuoteCard(
                parsed: ChatQuoteFormat.Parsed?,
                longPress: (View) -> Boolean,
                multiClick: (View) -> Unit,
            ) {
                val block = quoteBlock
                if (parsed == null || block == null) {
                    quoteBlock?.visibility = View.GONE
                    return
                }
                block.visibility = View.VISIBLE
                block.setBackgroundResource(
                    if (mine) R.drawable.bg_chat_quote_mine else R.drawable.bg_chat_quote_peer,
                )
                quoteAccent?.setBackgroundResource(
                    if (mine) R.drawable.bg_chat_quote_accent_mine else R.drawable.bg_chat_quote_accent,
                )
                quoteAuthor?.setTextColor(if (mine) 0xE6FFFFFF.toInt() else chatTheme.onButton)
                quoteBody?.setTextColor(if (mine) 0xCCFFFFFF.toInt() else chatTheme.hint)
                if (!mine) {
                    quoteAccent?.background = android.graphics.drawable.GradientDrawable().apply {
                        setColor(chatTheme.accent)
                        cornerRadius = 1.5f * itemView.resources.displayMetrics.density
                    }
                }
                quoteAuthor?.text = parsed.author
                    ?.ifBlank { null }
                    ?: itemView.context.getString(R.string.chat_quote_peer_fallback)
                quoteBody?.text = ChatLimitedMarkdown.flattenForPreview(
                    sanitizeChatText(parsed.quote).ifBlank { "…" },
                    outgoing = mine,
                    density = itemView.resources.displayMetrics.density,
                )
                block.setOnLongClickListener { longPress(block) }
                block.setOnClickListener { multiClick(it) }
            }

            /**
             * Single / double / long-press on one surface.
             * Must route long-press here: a consuming [OnTouchListener] would otherwise
             * starve [View.setOnLongClickListener] and kill the message action menu.
             */
            private fun bindTapGestures(
                view: View,
                multiSelect: Boolean,
                message: ChatMessage,
                onMessageClickInMulti: (String) -> Unit,
                onMessageDoubleTap: (ChatMessage) -> Unit,
                onLong: () -> Boolean,
                onSingle: () -> Unit,
            ) {
                val detector = GestureDetector(
                    view.context,
                    object : GestureDetector.SimpleOnGestureListener() {
                        override fun onDown(e: MotionEvent): Boolean = true
                        override fun onSingleTapConfirmed(e: MotionEvent): Boolean {
                            if (multiSelect) {
                                onMessageClickInMulti(message.id)
                                return true
                            }
                            if (view is ChatMessageTextView) {
                                val url = view.httpsUrlAt(e.x, e.y)
                                if (!url.isNullOrBlank()) {
                                    openHttpsUrl(url)
                                    return true
                                }
                            }
                            onSingle()
                            return true
                        }
                        override fun onDoubleTap(e: MotionEvent): Boolean {
                            if (!multiSelect && ChatPrefs.doubleTapAction != ChatPrefs.DoubleTapAction.NONE) {
                                onMessageDoubleTap(message)
                            }
                            return true
                        }
                        override fun onLongPress(e: MotionEvent) {
                            view.parent?.requestDisallowInterceptTouchEvent(true)
                            if (multiSelect) onMessageClickInMulti(message.id) else onLong()
                        }
                    },
                )
                view.isClickable = true
                view.isLongClickable = true
                view.setOnClickListener(null)
                view.setOnLongClickListener(null)
                view.setOnTouchListener { v, event ->
                    // 遮罩揭开必须优先于气泡单击/双击手势，否则看起来像「瞬间打开、没有过渡」
                    if (v is ChatMessageTextView && v.onSpoilerTouch(event)) {
                        return@setOnTouchListener true
                    }
                    detector.onTouchEvent(event)
                }
            }

            fun bind(
                message: ChatMessage,
                avatarUrl: String,
                onAvatarClick: (() -> Unit)?,
                onMessageLongPress: (ChatMessage, View, String?) -> Unit,
                onMessageDoubleTap: (ChatMessage) -> Unit,
                multiSelect: Boolean,
                selected: Boolean,
                onMessageClickInMulti: (String) -> Unit,
                onGomokuInvite: (ChatMessage) -> Unit,
                isDualInviteExpired: (ge.mo.lin.feature.game.dual.MiniGameType, String) -> Boolean,
                onDualInviteVisible: (ge.mo.lin.feature.game.dual.MiniGameType, String) -> Unit,
                onFlashImage: (ChatMessage) -> Unit,
                onNormalImage: (String) -> Unit,
                onVideoClick: (String, String?) -> Unit,
                onRetry: (String) -> Unit,
                onReactionToggle: (ChatMessage, String) -> Unit,
            ) {
                val messageKey = message.clientMessageId.ifBlank { message.id }
                if (boundMessageKey != messageKey) {
                    itemView.animate().cancel()
                    itemView.translationY = 0f
                    itemView.alpha = 1f
                }
                boundMessageKey = messageKey
                syncBubbleTheme()
                outgoingBubble?.background = outgoingTextBackground
                listOfNotNull<View>(messageText, messageColumn, quoteBlock, messageMediaFrame, messageImage, giftCard, gomokuInviteCard,
                    flashInviteCard, voiceBubble).forEach { it.animate().cancel(); it.alpha = 1f; it.translationY = 0f }
                val raw = message.content
                val isGift =
                    message.type.equals("GIFT", ignoreCase = true) ||
                        message.type.equals("ugb_gift", ignoreCase = true)
                val isFlash = !isGift && isFlashMessage(message)
                val miniInvite = if (!isGift && !isFlash) {
                    ge.mo.lin.feature.game.dual.MiniGameInvite.parse(raw)
                } else {
                    null
                }
                val isGomoku = miniInvite != null
                val flashStatus = if (isFlash) flashStatus(message) else ""
                val parsedQuote = if (!isGift && !isFlash && !isGomoku) {
                    ChatQuoteFormat.parse(raw)
                } else {
                    null
                }
                val contentCore = parsedQuote?.body ?: raw
                val display = when {
                    isGift -> raw.trim().ifBlank { "[礼物]" }
                    isFlash && flashStatus == "DESTROYED" ->
                        itemView.context.getString(R.string.chat_flash_destroyed)
                    isFlash && mine ->
                        itemView.context.getString(R.string.chat_flash_pending_mine)
                    isFlash ->
                        itemView.context.getString(R.string.chat_flash_pending_peer)
                    isGomoku -> miniInvite!!.type.previewLabel
                    else -> sanitizeChatText(contentCore)
                }
                val videoUrl = if (isFlash || isGift) null else extractVideoUrl(message)
                val videoThumbUrl = if (videoUrl != null) extractVideoThumbUrl(message) else null
                val imageUrl = if (isFlash || isGift || videoUrl != null) null else extractImageUrl(message)
                val voiceUrl = extractVoiceUrl(raw)
                val isVoice = !isGift && !isFlash && videoUrl == null && display.startsWith("[语音]")
                selectCheck?.isVisible = multiSelect
                if (selectCheck != null) {
                    ge.mo.lin.common.prefs.ChatThemeUi.bindMessageSelectCheck(
                        selectCheck,
                        selected,
                        chatTheme,
                    )
                }
                val longPress: (View) -> Boolean = { anchor ->
                    val inMarkdownExtras = (messageColumn as? ViewGroup)?.let { col ->
                        (0 until col.childCount).any { idx ->
                            val c = col.getChildAt(idx)
                            c === anchor && (
                                c.tag == ChatMarkdownTableView.VIEW_TAG ||
                                    c.tag == mdExtraTextTag ||
                                    c.tag == ChatTaskListView.VIEW_TAG
                                )
                        }
                    } == true
                    val surface = outgoingBubble?.takeIf {
                        anchor === messageText || anchor === voiceBubble ||
                            anchor === quoteBlock || anchor === messageColumn ||
                            inMarkdownExtras
                    }
                    onMessageLongPress(message, surface ?: anchor, imageUrl)
                    true
                }
                val multiClick: (View) -> Unit = {
                    if (multiSelect) onMessageClickInMulti(message.id)
                }
                selectCheck?.setOnClickListener { multiClick(it) }
                fun hideMediaFrame() {
                    messageMediaFrame?.visibility = View.GONE
                    messageImage?.setOnLongClickListener(null)
                    messageImage?.setOnClickListener(null)
                    messageImage?.setOnTouchListener(null)
                    videoThumbLoading?.visibility = View.GONE
                    videoPlayBadge?.visibility = View.GONE
                    mediaAuditOverlay?.visibility = View.GONE
                }

                fun bindMediaAuditOverlay(msg: ChatMessage) {
                    val overlay = mediaAuditOverlay ?: return
                    val audit = runCatching {
                        org.json.JSONObject(msg.contentJson).optString("auditStatus")
                    }.getOrDefault("").uppercase()
                    val localSending = msg.deliveryStatus == "LOCAL_SENDING"
                    val localFailed = msg.deliveryStatus == "LOCAL_FAILED"
                    when {
                        localFailed && (audit == "BLOCK" || audit == "TIMEOUT" || audit == "REVIEW") -> {
                            overlay.visibility = View.VISIBLE
                            overlay.bind(1f, UploadState.AUDIT_FAILED)
                        }
                        localSending && (audit == "REVIEW" || audit.isBlank()) -> {
                            overlay.visibility = View.VISIBLE
                            overlay.bind(1f, UploadState.AUDITING)
                        }
                        localSending -> {
                            overlay.visibility = View.VISIBLE
                            overlay.bind(0.85f, UploadState.UPLOADING)
                        }
                        else -> overlay.visibility = View.GONE
                    }
                }
                if (isGift && giftCard != null) {
                    gomokuInviteCard?.visibility = View.GONE
                    flashInviteCard?.visibility = View.GONE
                    hideMediaFrame()
                    voiceBubble?.visibility = View.GONE
                    voiceWave?.setPlaying(false)
                    hideTextColumn()
                    giftCard.visibility = View.VISIBLE
                    bindGiftCard(giftCard, message, mine, longPress, multiSelect, multiClick)
                } else if (isGomoku && gomokuInviteCard != null && miniInvite != null) {
                    giftCard?.visibility = View.GONE
                    flashInviteCard?.visibility = View.GONE
                    hideMediaFrame()
                    messageImage?.visibility = View.GONE
                    messageImage?.setOnLongClickListener(null)
                    voiceBubble?.visibility = View.GONE
                    voiceWave?.setPlaying(false)
                    hideTextColumn()
                    gomokuInviteCard.visibility = View.VISIBLE
                    flattenCard(gomokuInviteCard)
                    fitInviteCardWidth(gomokuInviteCard)
                    val expired = isDualInviteExpired(miniInvite.type, miniInvite.gameId)
                    val ended = !expired &&
                        ge.mo.lin.feature.game.dual.DualGameInviteCache.isEnded(
                            itemView.context,
                            miniInvite.type,
                            miniInvite.gameId,
                        )
                    bindDualInviteCard(gomokuInviteCard, miniInvite.type, expired, ended)
                    if (!expired) {
                        onDualInviteVisible(miniInvite.type, miniInvite.gameId)
                    }
                    val openInvite: (View) -> Unit = {
                        if (multiSelect) {
                            onMessageClickInMulti(message.id)
                        } else {
                            onGomokuInvite(message)
                        }
                    }
                    gomokuInviteCard.setOnClickListener(openInvite)
                    gomokuInviteCard.setOnLongClickListener { longPress(gomokuInviteCard) }
                    gomokuInviteCard.findViewById<View>(R.id.gomokuInviteAction)?.also { action ->
                        flattenCard(action)
                        action.setOnClickListener(openInvite)
                    }
                } else if (isFlash && flashInviteCard != null) {
                    giftCard?.visibility = View.GONE
                    gomokuInviteCard?.visibility = View.GONE
                    hideMediaFrame()
                    voiceBubble?.visibility = View.GONE
                    voiceWave?.setPlaying(false)
                    hideTextColumn()
                    flashInviteCard.visibility = View.VISIBLE
                    bindFlashInviteCard(
                        flashInviteCard,
                        destroyed = flashStatus == "DESTROYED",
                        mine = mine,
                        multiSelect = multiSelect,
                        messageId = message.id,
                        clientMessageId = message.clientMessageId,
                        onMessageClickInMulti = onMessageClickInMulti,
                        onFlashImage = { onFlashImage(message) },
                        onLongPress = longPress,
                        deliveryStatus = message.deliveryStatus,
                        auditStatus = runCatching {
                            org.json.JSONObject(message.contentJson).optString("auditStatus")
                        }.getOrDefault(""),
                    )
                } else if (videoUrl != null && messageMediaFrame != null && messageImage != null) {
                    giftCard?.visibility = View.GONE
                    gomokuInviteCard?.visibility = View.GONE
                    flashInviteCard?.visibility = View.GONE
                    hideTextColumn()
                    resetTextBackground()
                    voiceBubble?.visibility = View.GONE
                    voiceWave?.setPlaying(false)
                    mediaAuditOverlay?.visibility = View.GONE
                    messageMediaFrame.visibility = View.VISIBLE
                    messageImage.contentDescription = "chat_video"
                    messageImage.setImageDrawable(null)
                    ge.mo.lin.common.ui.RoundedImages.clip(messageMediaFrame, 12f)
                    videoThumbLoading?.visibility = View.VISIBLE
                    videoPlayBadge?.visibility = View.GONE
                    val poster = videoThumbUrl
                    if (!poster.isNullOrBlank()) {
                        messageImage.load(poster) {
                            crossfade(true)
                            allowHardware(false)
                            placeholder(R.drawable.bg_chat_image_placeholder)
                            error(R.drawable.bg_chat_image_placeholder)
                            fallback(R.drawable.bg_chat_image_placeholder)
                            listener(
                                onSuccess = { _, _ ->
                                    videoThumbLoading?.visibility = View.GONE
                                    videoPlayBadge?.visibility = View.VISIBLE
                                },
                                onError = { _, _ ->
                                    videoThumbLoading?.visibility = View.GONE
                                    videoPlayBadge?.visibility = View.VISIBLE
                                },
                            )
                        }
                    } else {
                        // 无缩略图：保持加载态，点开仍可播；并尝试远程抽帧
                        messageImage.setImageResource(R.drawable.bg_chat_image_placeholder)
                        videoThumbLoading?.visibility = View.VISIBLE
                        videoPlayBadge?.visibility = View.VISIBLE
                        ge.mo.lin.feature.trend.TrendVideoFrames.bind(
                            messageImage,
                            videoUrl,
                            onLoaded = { videoThumbLoading?.visibility = View.GONE },
                            onFailure = { videoThumbLoading?.visibility = View.GONE },
                        )
                    }
                    bindTapGestures(
                        messageMediaFrame,
                        multiSelect,
                        message,
                        onMessageClickInMulti,
                        onMessageDoubleTap,
                        onLong = { longPress(messageMediaFrame) },
                    ) { onVideoClick(videoUrl, poster) }
                } else if (imageUrl != null && messageMediaFrame != null && messageImage != null) {
                    giftCard?.visibility = View.GONE
                    gomokuInviteCard?.visibility = View.GONE
                    flashInviteCard?.visibility = View.GONE
                    hideTextColumn()
                    resetTextBackground()
                    messageText.setTextColor(if (mine) 0xFFFFFFFF.toInt() else 0xFF181818.toInt())
                    voiceBubble?.visibility = View.GONE
                    voiceWave?.setPlaying(false)
                    messageMediaFrame.visibility = View.VISIBLE
                    videoThumbLoading?.visibility = View.GONE
                    videoPlayBadge?.visibility = View.GONE
                    messageImage.contentDescription = "chat_image"
                    messageImage.setBackgroundColor(0x00000000)
                    ge.mo.lin.common.ui.RoundedImages.clip(messageMediaFrame, 12f)
                    bindChatBubbleImage(messageImage, imageUrl)
                    bindMediaAuditOverlay(message)
                    bindTapGestures(
                        messageMediaFrame,
                        multiSelect,
                        message,
                        onMessageClickInMulti,
                        onMessageDoubleTap,
                        onLong = { longPress(messageMediaFrame) },
                    ) {
                        if (message.deliveryStatus.startsWith("LOCAL_")) {
                            if (message.deliveryStatus == "LOCAL_FAILED") onRetry(message.clientMessageId)
                        } else {
                            onNormalImage(imageUrl)
                        }
                    }
                } else if (isVoice && voiceBubble != null && voiceDuration != null) {
                    giftCard?.visibility = View.GONE
                    gomokuInviteCard?.visibility = View.GONE
                    flashInviteCard?.visibility = View.GONE
                    hideMediaFrame()
                    hideTextColumn()
                    voiceBubble.visibility = View.VISIBLE
                    voiceDuration.text = extractVoiceDuration(display)
                    val voiceInk = if (mine) 0xFFFFFFFF.toInt() else chatTheme.accent
                    voiceWave?.setWaveColor(voiceInk)
                    voiceDuration.setTextColor(if (mine) voiceInk else chatTheme.onButton)
                    voiceWave?.setPlaying(message.id == playingMessageId)
                    bindTapGestures(
                        voiceBubble,
                        multiSelect,
                        message,
                        onMessageClickInMulti,
                        onMessageDoubleTap,
                        onLong = { longPress(voiceBubble) },
                    ) {
                        if (voiceUrl != null) playVoiceUrl(message.id, voiceUrl)
                        else UgbTip.show(itemView, R.string.chat_voice_no_url)
                    }
                } else {
                    giftCard?.visibility = View.GONE
                    gomokuInviteCard?.visibility = View.GONE
                    flashInviteCard?.visibility = View.GONE
                    hideMediaFrame()
                    voiceBubble?.visibility = View.GONE
                    voiceWave?.setPlaying(false)
                    messageColumn?.visibility = View.VISIBLE
                    bindQuoteCard(parsedQuote, longPress, multiClick)
                    resetTextBackground()
                    messageText.setTextColor(if (mine) 0xFFFFFFFF.toInt() else 0xFF181818.toInt())
                    // 纯任务列表：按原文结构识别（避免脱敏改字导致与 toggle 不一致）
                    val taskData = if (parsedQuote == null) {
                        ChatTaskList.parsePure(contentCore)
                    } else {
                        null
                    }
                    if (taskData != null) {
                        bindTaskListCard(
                            data = taskData,
                            message = message,
                            longPress = longPress,
                            multiSelect = multiSelect,
                            onMessageClickInMulti = onMessageClickInMulti,
                        )
                    } else {
                        bindMarkdownSegments(
                            display = display,
                            longPress = longPress,
                            multiClick = multiClick,
                            multiSelect = multiSelect,
                            message = message,
                            onMessageClickInMulti = onMessageClickInMulti,
                            onMessageDoubleTap = onMessageDoubleTap,
                        )
                    }
                }
                if (mine && message.deliveryStatus == "LOCAL_FAILED") {
                    val failedBubble = android.graphics.drawable.GradientDrawable().apply {
                        cornerRadius = 14f * itemView.resources.displayMetrics.density
                        setColor(0xFFFFE7EA.toInt())
                    }
                    if (outgoingBubble != null) outgoingBubble.background = failedBubble
                    else messageText.background = failedBubble
                    messageText.setTextColor(0xFF9D3346.toInt())
                    val retry = View.OnClickListener {
                        if (multiSelect) onMessageClickInMulti(message.id) else onRetry(message.clientMessageId)
                    }
                    messageText.setOnClickListener(retry)
                    if (!messageText.isVisible) {
                        messageColumn?.setOnClickListener(retry)
                        (messageColumn as? ViewGroup)?.let { col ->
                            for (i in 0 until col.childCount) {
                                val c = col.getChildAt(i)
                                if (c.tag == ChatMarkdownTableView.VIEW_TAG ||
                                    c.tag == mdExtraTextTag ||
                                    c.tag == ChatTaskListView.VIEW_TAG
                                ) {
                                    c.setOnClickListener(retry)
                                }
                            }
                        }
                    }
                }
                readStatus?.setOnClickListener {
                    if (multiSelect) onMessageClickInMulti(message.id)
                    else if (message.deliveryStatus == "LOCAL_FAILED") onRetry(message.clientMessageId)
                }
                itemView.setOnLongClickListener {
                    val anchor = giftCard?.takeIf { it.isVisible }
                        ?: gomokuInviteCard?.takeIf { it.isVisible }
                        ?: flashInviteCard?.takeIf { it.isVisible }
                        ?: messageImage?.takeIf { it.isVisible }
                        ?: voiceBubble?.takeIf { it.isVisible }
                        ?: textAnchor()
                    longPress(anchor)
                }
                itemView.setOnClickListener {
                    when {
                        multiSelect -> onMessageClickInMulti(message.id)
                        isFlash -> onFlashImage(message)
                        isGomoku -> onGomokuInvite(message)
                    }
                }
                if (outgoingBubble?.hasMessageContent == false) outgoingBubble.background = null
                bindDeliveryStatus(message)
                bindReactions(message, multiSelect, onMessageClickInMulti, onReactionToggle)
                CircularAvatar.load(avatar, avatarUrl.ifBlank { null })
                avatar.setOnClickListener { onAvatarClick?.invoke() }
            }

            private fun bindReactions(
                message: ChatMessage,
                multiSelect: Boolean,
                onMessageClickInMulti: (String) -> Unit,
                onReactionToggle: (ChatMessage, String) -> Unit,
            ) {
                val strip = reactionStrip ?: return
                val reactions = message.reactions
                    .filter { it.emoji.isNotBlank() && it.count > 0 }
                    .take(10)
                if (reactions.isEmpty() || message.id.startsWith("local:")) {
                    strip.visibility = View.GONE
                    strip.removeAllViews()
                    return
                }
                strip.visibility = View.VISIBLE
                strip.removeAllViews()
                val density = itemView.resources.displayMetrics.density
                val gap = (6 * density).toInt()
                reactions.forEach { item ->
                    val chip = TextView(itemView.context).apply {
                        text = if (item.count > 1) "${item.emoji} ${item.count}" else item.emoji
                        textSize = 13f
                        includeFontPadding = false
                        setTextColor(0xFF4A4A4A.toInt())
                        background = ge.mo.lin.common.prefs.ChatThemeUi.reactionChipBackground(
                            chatTheme,
                            reactedByMe = item.reactedByMe,
                            density = density,
                        )
                        setPadding(
                            (8 * density).toInt(),
                            (3 * density).toInt(),
                            (8 * density).toInt(),
                            (3 * density).toInt(),
                        )
                        setOnClickListener {
                            if (multiSelect) onMessageClickInMulti(message.id)
                            else onReactionToggle(message, item.emoji)
                        }
                    }
                    val lp = ViewGroup.MarginLayoutParams(
                        ViewGroup.LayoutParams.WRAP_CONTENT,
                        ViewGroup.LayoutParams.WRAP_CONTENT,
                    ).apply {
                        marginEnd = gap
                        bottomMargin = (4 * density).toInt()
                    }
                    strip.addView(chip, lp)
                }
            }

            fun bindDeliveryStatus(message: ChatMessage) {
                val edited = runCatching { org.json.JSONObject(message.contentJson).optLong("editedRevision", 0) > 0 }.getOrDefault(false)
                if (readStatus == null) return
                if (!mine) {
                    readStatus.visibility = if (edited) View.VISIBLE else View.GONE
                    readStatus.text = if (edited) "已编辑" else ""
                    readStatus.setCompoundDrawablesRelativeWithIntrinsicBounds(0, 0, 0, 0)
                    readStatus.setTextColor(0xFF9AA4B0.toInt())
                    readStatus.contentDescription = if (edited) "已编辑" else ""
                    return
                }
                readStatus.visibility = View.VISIBLE
                readStatus.setCompoundDrawablesRelativeWithIntrinsicBounds(0, 0, 0, 0)
                readStatus.compoundDrawablePadding = 0
                val statusColor = 0xFF9AA4B0.toInt()
                if (message.deliveryStatus.startsWith("LOCAL_")) {
                    readStatus.text = if (message.deliveryStatus == "LOCAL_FAILED") "⊕ 点击重试" else ""
                    if (message.deliveryStatus != "LOCAL_FAILED") {
                        readStatus.setCompoundDrawablesRelativeWithIntrinsicBounds(0, 0, R.drawable.ic_chat_sending_clock, 0)
                    }
                    readStatus.setTextColor(if (message.deliveryStatus == "LOCAL_FAILED") 0xFFD84960.toInt() else statusColor)
                    readStatus.compoundDrawablePadding = (3 * itemView.resources.displayMetrics.density).toInt()
                    readStatus.contentDescription = if (message.deliveryStatus == "LOCAL_FAILED") "发送失败，点击重试" else "正在发送"
                    return
                }
                readStatus.setTextColor(statusColor)
                val label = when (chatDeliveryStatus(message.deliveryStatus, message.readAt, message.createdAt)) {
                    ChatDeliveryStatus.READ -> R.string.chat_delivery_read
                    ChatDeliveryStatus.DELIVERED -> R.string.chat_delivery_delivered
                    ChatDeliveryStatus.SENDING -> R.string.chat_delivery_sending
                    ChatDeliveryStatus.UNCONFIRMED -> R.string.chat_delivery_unconfirmed
                    ChatDeliveryStatus.SENT -> R.string.chat_delivery_sent
                }
                readStatus.contentDescription = itemView.context.getString(label)
                readStatus.text = when (label) {
                    R.string.chat_delivery_sending -> {
                        readStatus.setCompoundDrawablesRelativeWithIntrinsicBounds(0, 0, R.drawable.ic_chat_sending_clock, 0)
                        ""
                    }
                    R.string.chat_delivery_read -> {
                        showDeliveryChecks(isRead = true)
                        readStatus.compoundDrawablePadding = (3 * itemView.resources.displayMetrics.density).toInt()
                        ""
                    }
                    R.string.chat_delivery_sent, R.string.chat_delivery_delivered -> {
                        showDeliveryChecks(isRead = false)
                        ""
                    }
                    else -> itemView.context.getString(label)
                }
                if (edited) {
                    readStatus.text = if (readStatus.text.isNullOrBlank()) "已编辑" else "已编辑 · ${readStatus.text}"
                    readStatus.contentDescription = "已编辑，${readStatus.contentDescription}"
                }
                readStatus.compoundDrawablePadding = (3 * itemView.resources.displayMetrics.density).toInt()
            }

            private fun showDeliveryChecks(isRead: Boolean) {
                // 已读：主题 accent（严格跟「聊天设置」主题）；未读：中性灰
                val color = if (isRead) chatTheme.accent else 0xFF9AA4B0.toInt()
                val checks = ge.mo.lin.common.prefs.ChatThemeUi.deliveryChecksDrawable(
                    itemView.context,
                    color,
                )
                readStatus?.setCompoundDrawablesRelativeWithIntrinsicBounds(null, null, checks, null)
                readStatus?.setTextColor(color)
            }

            fun resetBubbleMotion() {
                listOfNotNull<View>(messageText, messageImage, giftCard, gomokuInviteCard,
                    flashInviteCard, voiceBubble).forEach { it.animate().cancel(); it.alpha = 1f; it.translationY = 0f }
            }

            fun visibleBubble(): View? {
                // 必须宽高>0：VISIBLE 但未测到的空壳（如 mediaFrame）会导致沙粒 create 被跳过
                val ranked = listOfNotNull(
                    giftCard,
                    gomokuInviteCard,
                    flashInviteCard,
                    messageMediaFrame,
                    messageImage,
                    outgoingBubble?.takeIf { it.hasMessageContent },
                    voiceBubble,
                    messageText,
                ).filter { it.isVisible && it.isAttachedToWindow && it.width > 0 && it.height > 0 }
                return ranked.firstOrNull()
            }

            fun entranceContent(): View = if (outgoingBubble?.hasMessageContent == true) {
                voiceBubble?.takeIf { it.isVisible } ?: messageText
            } else visibleBubble() ?: messageText

            private fun sanitizeChatText(raw: String): String {
                val t = raw.trim()
                if (t.isEmpty()) return t
                if (t.contains("chat_kit")) {
                    return when {
                        t.contains("ok_api") -> "收到啦"
                        else -> "你好呀～"
                    }
                }
                val masked = ge.mo.lin.common.security.SensitiveWords.mask(itemView.context, t)
                // 历史气泡：敏感词曾把 https:// 削成 s://，展示前还原以便链接/摘要
                return ge.mo.lin.common.security.SensitiveWords.repairBrokenHttpsSchemes(masked)
            }

            private fun fitInviteCardWidth(card: View) {
                val maxPx = (220 * card.resources.displayMetrics.density).toInt()
                val lp = card.layoutParams ?: return
                if (lp.width != maxPx) {
                    lp.width = maxPx
                    card.layoutParams = lp
                }
                card.post {
                    val parentW = (card.parent as? View)?.width ?: return@post
                    if (parentW <= 0) return@post
                    val w = minOf(maxPx, parentW)
                    val cur = card.layoutParams ?: return@post
                    if (cur.width != w) {
                        cur.width = w
                        card.layoutParams = cur
                    }
                }
            }

            private fun bindGiftCard(
                card: View,
                message: ChatMessage,
                mine: Boolean,
                onLongPress: (View) -> Boolean,
                multiSelect: Boolean,
                multiClick: (View) -> Unit,
            ) {
                flattenCard(card)
                fitInviteCardWidth(card)
                val json = runCatching { org.json.JSONObject(message.contentJson) }.getOrNull()
                val name = json?.optString("giftName").orEmpty()
                    .ifBlank { message.content.removePrefix("[礼物]").trim().substringBefore('×').trim() }
                    .ifBlank { "礼物" }
                val count = json?.optInt("giftCount", 1)?.coerceAtLeast(1) ?: 1
                val totalU = json?.optLong("totalU", 0L)?.takeIf { it > 0 }
                    ?: json?.optLong("totalDiamond", 0L) ?: 0L
                val creditedU = json?.optLong("creditedU", 0L)?.takeIf { it > 0 }
                    ?: json?.optLong("creditedSilver", totalU) ?: totalU
                val iconKey = json?.optString("iconKey").orEmpty()
                    .ifBlank { json?.optString("giftCode").orEmpty() }
                    .ifBlank { name }
                card.findViewById<ImageView>(R.id.giftCardIcon)?.let { icon ->
                    GiftIcons.bind(icon, iconKey)
                }
                card.findViewById<TextView>(R.id.giftCardTitle)?.text =
                    itemView.context.getString(
                        if (mine) R.string.chat_gift_card_title_mine else R.string.chat_gift_card_title_peer,
                    )
                card.findViewById<TextView>(R.id.giftCardSubtitle)?.text = "$name ×$count"
                card.findViewById<TextView>(R.id.giftCardFoot)?.text =
                    if (mine) {
                        itemView.context.getString(
                            R.string.chat_gift_card_foot_mine,
                            totalU.coerceAtLeast(1),
                        )
                    } else {
                        itemView.context.getString(
                            R.string.chat_gift_card_foot_peer,
                            creditedU.coerceAtLeast(1),
                        )
                    }
                card.setOnLongClickListener { onLongPress(card) }
                card.setOnClickListener { if (multiSelect) multiClick(it) }
            }

            private fun flattenCard(view: View) {
                view.elevation = 0f
                view.translationZ = 0f
                view.stateListAnimator = null
                if (android.os.Build.VERSION.SDK_INT >= android.os.Build.VERSION_CODES.P) {
                    view.outlineAmbientShadowColor = android.graphics.Color.TRANSPARENT
                    view.outlineSpotShadowColor = android.graphics.Color.TRANSPARENT
                }
            }

            private fun bindDualInviteCard(
                card: View,
                type: ge.mo.lin.feature.game.dual.MiniGameType,
                expired: Boolean,
                ended: Boolean = false,
            ) {
                val icon = card.findViewById<ImageView>(R.id.gomokuInviteIcon)
                val title = card.findViewById<TextView>(R.id.gomokuInviteTitle)
                val subtitle = card.findViewById<TextView>(R.id.gomokuInviteSubtitle)
                val action = card.findViewById<TextView>(R.id.gomokuInviteAction)
                val divider = card.findViewById<View>(R.id.gomokuInviteDivider)
                icon?.setImageResource(type.iconRes)
                title?.setText(type.titleRes)
                when {
                    expired -> {
                        card.setBackgroundResource(R.drawable.bg_gomoku_invite_card_expired)
                        icon?.setBackgroundResource(R.drawable.bg_gomoku_invite_icon_expired)
                        icon?.alpha = 0.55f
                        title?.setTextColor(0xFFA88896.toInt())
                        subtitle?.setText(
                            when (type) {
                                ge.mo.lin.feature.game.dual.MiniGameType.FIGHT ->
                                    R.string.chat_game_fight_removed_subtitle
                                ge.mo.lin.feature.game.dual.MiniGameType.CARDS ->
                                    R.string.chat_game_cards_migrated_subtitle
                                else -> R.string.chat_game_invite_expired_subtitle
                            },
                        )
                        subtitle?.setTextColor(0xFFB89AA8.toInt())
                        action?.setText(
                            when (type) {
                                ge.mo.lin.feature.game.dual.MiniGameType.FIGHT ->
                                    R.string.chat_game_fight_removed_action
                                ge.mo.lin.feature.game.dual.MiniGameType.CARDS ->
                                    R.string.chat_game_cards_migrated_action
                                else -> R.string.chat_game_invite_expired_action
                            },
                        )
                        action?.setTextColor(0xFFB89AA8.toInt())
                        action?.setBackgroundResource(R.drawable.bg_gomoku_invite_cta_expired)
                        action?.alpha = 0.85f
                        divider?.setBackgroundColor(0x33D8C4CC)
                        card.alpha = 0.92f
                    }
                    ended -> {
                        card.setBackgroundResource(R.drawable.bg_gomoku_invite_card_expired)
                        icon?.setBackgroundResource(R.drawable.bg_gomoku_invite_icon_expired)
                        icon?.alpha = 0.75f
                        title?.setTextColor(0xFF8A4A6A.toInt())
                        subtitle?.setText(R.string.chat_game_invite_ended_subtitle)
                        subtitle?.setTextColor(0xFFB89AA8.toInt())
                        action?.setText(R.string.chat_game_invite_ended_action)
                        action?.setTextColor(0xFF8A4A6A.toInt())
                        action?.setBackgroundResource(R.drawable.bg_gomoku_invite_cta)
                        action?.alpha = 0.9f
                        divider?.setBackgroundColor(0x33D8C4CC)
                        card.alpha = 0.96f
                    }
                    else -> {
                        card.setBackgroundResource(R.drawable.bg_gomoku_invite_card)
                        icon?.setBackgroundResource(R.drawable.bg_gomoku_invite_icon)
                        icon?.alpha = 1f
                        title?.setTextColor(0xFF8A4A6A.toInt())
                        subtitle?.setText(type.subtitleRes)
                        subtitle?.setTextColor(0xFFC48AA3.toInt())
                        action?.setText(R.string.chat_game_invite_action)
                        action?.setTextColor(0xFF8A4A6A.toInt())
                        action?.setBackgroundResource(R.drawable.bg_gomoku_invite_cta)
                        action?.alpha = 1f
                        divider?.setBackgroundColor(0x33FFD6E8)
                        card.alpha = 1f
                    }
                }
            }

            private fun bindFlashInviteCard(
                card: View,
                destroyed: Boolean,
                mine: Boolean,
                multiSelect: Boolean,
                messageId: String,
                clientMessageId: String = "",
                onMessageClickInMulti: (String) -> Unit,
                onFlashImage: () -> Unit,
                onLongPress: (View) -> Boolean,
                deliveryStatus: String = "",
                auditStatus: String = "",
            ) {
                flattenCard(card)
                fitInviteCardWidth(card)
                val iconBg = card.findViewById<View>(R.id.flashInviteIconBg)
                val icon = card.findViewById<TextView>(R.id.flashInviteIcon)
                val title = card.findViewById<TextView>(R.id.flashInviteTitle)
                val badge = card.findViewById<TextView>(R.id.flashInviteBadge)
                val subtitle = card.findViewById<TextView>(R.id.flashInviteSubtitle)
                val action = card.findViewById<TextView>(R.id.flashInviteAction)
                val divider = card.findViewById<View>(R.id.flashInviteDivider)
                title?.text = itemView.context.getString(R.string.chat_flash_card_title)
                badge?.text = itemView.context.getString(R.string.chat_flash_card_badge)
                action?.let { flattenCard(it) }
                val audit = auditStatus.uppercase()
                val auditing = deliveryStatus == "LOCAL_SENDING" &&
                    (audit == "REVIEW" || audit.isBlank())
                val auditFailed = deliveryStatus == "LOCAL_FAILED" &&
                    (audit == "BLOCK" || audit == "TIMEOUT" || audit == "REVIEW")
                when {
                    auditFailed -> {
                        card.setBackgroundResource(R.drawable.bg_flash_invite_card_destroyed)
                        iconBg?.setBackgroundResource(R.drawable.bg_flash_invite_icon_destroyed)
                        icon?.text = "⛔"
                        badge?.setBackgroundResource(R.drawable.bg_flash_invite_badge_destroyed)
                        badge?.setTextColor(0xFFB89AA8.toInt())
                        subtitle?.text = itemView.context.getString(R.string.chat_flash_card_subtitle_audit_failed)
                        subtitle?.setTextColor(0xFFB89AA8.toInt())
                        title?.setTextColor(0xFFA88896.toInt())
                        action?.visibility = View.VISIBLE
                        action?.text = itemView.context.getString(R.string.chat_image_audit_failed)
                        action?.setTextColor(0xFFB89AA8.toInt())
                        action?.setBackgroundResource(R.drawable.bg_flash_invite_cta)
                        action?.alpha = 0.72f
                        divider?.setBackgroundColor(0x33D8C4CC)
                    }
                    auditing -> {
                        card.setBackgroundResource(R.drawable.bg_flash_invite_card)
                        iconBg?.setBackgroundResource(R.drawable.bg_flash_invite_icon)
                        icon?.text = "⏳"
                        badge?.setBackgroundResource(R.drawable.bg_flash_invite_badge)
                        badge?.setTextColor(0xFF8A4A6A.toInt())
                        subtitle?.text = itemView.context.getString(R.string.chat_flash_card_subtitle_auditing)
                        subtitle?.setTextColor(0xFFC48AA3.toInt())
                        title?.setTextColor(0xFF8A4A6A.toInt())
                        action?.visibility = View.VISIBLE
                        action?.text = itemView.context.getString(R.string.chat_image_auditing)
                        action?.setTextColor(0xFF8A4A6A.toInt())
                        action?.setBackgroundResource(R.drawable.bg_flash_invite_cta)
                        action?.alpha = 0.9f
                        divider?.setBackgroundColor(0x40FFB8D4)
                    }
                    destroyed -> {
                        card.setBackgroundResource(R.drawable.bg_flash_invite_card_destroyed)
                        iconBg?.setBackgroundResource(R.drawable.bg_flash_invite_icon_destroyed)
                        icon?.text = "💨"
                        badge?.setBackgroundResource(R.drawable.bg_flash_invite_badge_destroyed)
                        badge?.setTextColor(0xFFB89AA8.toInt())
                        subtitle?.text = itemView.context.getString(R.string.chat_flash_card_subtitle_destroyed)
                        subtitle?.setTextColor(0xFFB89AA8.toInt())
                        title?.setTextColor(0xFFA88896.toInt())
                        action?.visibility = View.VISIBLE
                        action?.text = itemView.context.getString(R.string.chat_flash_card_action_destroyed)
                        action?.setTextColor(0xFFB89AA8.toInt())
                        action?.setBackgroundResource(R.drawable.bg_flash_invite_cta)
                        action?.alpha = 0.72f
                        divider?.setBackgroundColor(0x33D8C4CC)
                    }
                    mine -> {
                        card.setBackgroundResource(R.drawable.bg_flash_invite_card)
                        iconBg?.setBackgroundResource(R.drawable.bg_flash_invite_icon)
                        icon?.text = "⚡"
                        badge?.setBackgroundResource(R.drawable.bg_flash_invite_badge)
                        badge?.setTextColor(0xFF8A4A6A.toInt())
                        subtitle?.text = itemView.context.getString(R.string.chat_flash_card_subtitle_mine)
                        subtitle?.setTextColor(0xFFC48AA3.toInt())
                        title?.setTextColor(0xFF8A4A6A.toInt())
                        action?.visibility = View.VISIBLE
                        action?.text = itemView.context.getString(R.string.chat_flash_card_action_mine)
                        action?.setTextColor(0xFF8A4A6A.toInt())
                        action?.setBackgroundResource(R.drawable.bg_flash_invite_cta)
                        action?.alpha = 1f
                        divider?.setBackgroundColor(0x40FFB8D4)
                    }
                    else -> {
                        card.setBackgroundResource(R.drawable.bg_flash_invite_card)
                        iconBg?.setBackgroundResource(R.drawable.bg_flash_invite_icon)
                        icon?.text = "⚡"
                        badge?.setBackgroundResource(R.drawable.bg_flash_invite_badge)
                        badge?.setTextColor(0xFF8A4A6A.toInt())
                        subtitle?.text = itemView.context.getString(R.string.chat_flash_card_subtitle_peer)
                        subtitle?.setTextColor(0xFFC48AA3.toInt())
                        title?.setTextColor(0xFF8A4A6A.toInt())
                        action?.visibility = View.VISIBLE
                        action?.text = itemView.context.getString(R.string.chat_flash_card_action)
                        action?.setTextColor(0xFF8A4A6A.toInt())
                        action?.setBackgroundResource(R.drawable.bg_flash_invite_cta)
                        action?.alpha = 1f
                        divider?.setBackgroundColor(0x40FFB8D4)
                    }
                }
                val openFlash: (View) -> Unit = {
                    if (multiSelect) {
                        onMessageClickInMulti(messageId)
                    } else if (!destroyed && !auditing && !auditFailed) {
                        onFlashImage()
                    } else if (auditFailed && clientMessageId.isNotBlank()) {
                        onRetry(clientMessageId)
                    }
                }
                card.setOnClickListener(openFlash)
                card.setOnLongClickListener { onLongPress(card) }
                action?.setOnClickListener(openFlash)
            }

            private fun isFlashMessage(message: ChatMessage): Boolean {
                if (message.type.equals("FLASH_IMAGE", true) || message.type.equals("FLASH", true)) {
                    return true
                }
                if (message.type.equals("IMAGE", true)) {
                    return runCatching {
                        org.json.JSONObject(message.contentJson).optBoolean("flash")
                    }.getOrDefault(false)
                }
                return message.content.contains("[闪照]")
            }

            private fun flashStatus(message: ChatMessage): String {
                val json = runCatching { org.json.JSONObject(message.contentJson) }.getOrNull()
                val status = json?.optString("flashStatus").orEmpty().uppercase()
                    .ifBlank { if (message.content.contains("已销毁")) "DESTROYED" else "PENDING" }
                // 接收方本机已看过但服务端 burn 未成功：气泡也按已销毁显示（#11）。
                return if (status != "DESTROYED" && isFlashViewedLocally(message)) "DESTROYED" else status
            }

            private fun extractVideoUrl(message: ChatMessage): String? {
                if (!message.type.equals("VIDEO", true) &&
                    !message.content.contains("[视频]") &&
                    !message.content.contains("chat_video/")
                ) {
                    return null
                }
                val fromJson = runCatching {
                    org.json.JSONObject(message.contentJson).optString("url").takeIf { it.isNotBlank() }
                }.getOrNull()
                if (!fromJson.isNullOrBlank()) {
                    return ge.mo.lin.common.config.MediaUrl.resolve(fromJson) ?: fromJson
                }
                val raw = Regex("""https?://\S+|/?api/\S+""").find(message.content)?.value
                return ge.mo.lin.common.config.MediaUrl.resolve(raw) ?: raw
            }

            private fun extractVideoThumbUrl(message: ChatMessage): String? {
                val fromJson = runCatching {
                    org.json.JSONObject(message.contentJson).optString("thumbUrl").takeIf { it.isNotBlank() }
                }.getOrNull()
                return ge.mo.lin.common.config.MediaUrl.resolve(fromJson) ?: fromJson
            }

            private fun extractImageUrl(message: ChatMessage): String? {
                if (message.type.equals("FLASH_IMAGE", true) || message.type.equals("FLASH", true)) {
                    return null
                }
                if (message.type.equals("VIDEO", true)) return null
                if (message.type.equals("IMAGE", ignoreCase = true)) {
                    val json = runCatching { org.json.JSONObject(message.contentJson) }.getOrNull()
                    if (json?.optBoolean("flash") == true) return null
                    val localPreview = json?.optString("localPreview").orEmpty()
                    if (localPreview.startsWith("content:") || localPreview.startsWith("file:")) {
                        return localPreview
                    }
                    val fromJson = urlFromContentJson(message.contentJson)
                    if (!fromJson.isNullOrBlank()) {
                        if (fromJson.startsWith("content:") || fromJson.startsWith("file:")) return fromJson
                        return ge.mo.lin.common.config.MediaUrl.resolve(fromJson) ?: fromJson
                    }
                }
                val t = message.content.trim()
                val marker = "[\u56FE\u7247]"
                if (!t.startsWith(marker) && !t.contains(marker)) {
                    // Some payloads put a bare URL as content for IMAGE.
                    if (message.type.equals("IMAGE", ignoreCase = true)) {
                        val bare = Regex("""https?://\S+|/?api/\S+""").find(t)?.value
                        return ge.mo.lin.common.config.MediaUrl.resolve(bare) ?: bare
                    }
                    return null
                }
                val after = t.substringAfter(marker).trim()
                val raw = Regex("""https?://\S+|/?api/\S+""").find(after)?.value
                    ?: after.takeIf { it.startsWith("http") || it.startsWith("/api/") }
                return ge.mo.lin.common.config.MediaUrl.resolve(raw) ?: raw
            }

            private fun urlFromContentJson(json: String): String? {
                if (json.isBlank()) return null
                return runCatching {
                    val obj = org.json.JSONObject(json)
                    obj.optString("url").takeIf { it.isNotBlank() }
                        ?: obj.optString("thumbUrl").takeIf { it.isNotBlank() }
                }.getOrNull()
            }

            private fun extractVoiceUrl(content: String): String? {
                if (!content.contains("[语音]")) return null
                val after = content.substringAfter("[语音]").trim()
                val raw = Regex("""https?://\S+|/?api/\S+""").find(after)?.value
                    ?: after.split(Regex("""\s+""")).lastOrNull()
                        ?.takeIf { it.startsWith("http") || it.startsWith("/api/") }
                return ge.mo.lin.common.config.MediaUrl.resolve(raw) ?: raw
            }

            private fun extractVoiceDuration(display: String): String {
                val m = Regex("""(\d+)\s*[″"]""").find(display)
                return if (m != null) "${m.groupValues[1]}″" else "1″"
            }

            fun bindVoicePlaying(playing: Boolean) {
                voiceWave?.setPlaying(playing)
            }

            private fun playVoiceUrl(messageId: String, url: String) {
                val host = playStateHost ?: return
                if (playingMessageId == messageId && (companionPlayer != null || companionDownload?.isActive == true)) {
                    stopVoicePlayback()
                    return
                }
                val previousId = playingMessageId
                stopVoicePlayback()
                playingMessageId = messageId
                host.notifyVoicePlayingChanged(previousId, messageId)
                companionDownload = host.playbackScope.launch {
                    var pendingFile: java.io.File? = null
                    try {
                        pendingFile = ge.mo.lin.common.media.PrivateAudioDownload.fetch(itemView.context.applicationContext, url)
                        if (playingMessageId != messageId || playStateHost !== host) return@launch
                        companionFile = pendingFile
                        pendingFile = null
                        companionPlayer = android.media.MediaPlayer().apply {
                            setAudioAttributes(android.media.AudioAttributes.Builder()
                                .setUsage(android.media.AudioAttributes.USAGE_MEDIA)
                                .setContentType(android.media.AudioAttributes.CONTENT_TYPE_SPEECH).build())
                            setDataSource(checkNotNull(companionFile).absolutePath)
                            setOnPreparedListener { if (companionPlayer === it) it.start() }
                            setOnCompletionListener { if (companionPlayer === it) stopVoicePlayback() }
                            setOnErrorListener { mp, _, _ ->
                                if (companionPlayer === mp) {
                                    stopVoicePlayback()
                                    UgbTip.show(itemView, R.string.chat_voice_play_fail)
                                }
                                true
                            }
                            prepareAsync()
                        }
                    } catch (cancelled: kotlinx.coroutines.CancellationException) {
                        throw cancelled
                    } catch (_: Exception) {
                        if (playingMessageId == messageId) {
                            stopVoicePlayback()
                            UgbTip.show(itemView, R.string.chat_voice_play_fail)
                        }
                    } finally {
                        pendingFile?.delete()
                    }
                }
            }
        }

        companion object {
            private var companionPlayer: android.media.MediaPlayer? = null
            private var companionDownload: Job? = null
            private var companionFile: java.io.File? = null
            private var playingMessageId: String? = null
            private var playStateHost: ChatListAdapter? = null
            const val TYPE_CARD = 1
            const val TYPE_TIP = 2
            const val TYPE_TIME = 3
            const val TYPE_PEER = 4
            const val TYPE_MINE = 5
            const val TYPE_TYPING = 6
            private const val PAYLOAD_VOICE_PLAY = "voice_play"
            private const val PAYLOAD_DELIVERY_AGE = "delivery_age"

            fun releasePlayer() {
                companionDownload?.cancel()
                companionDownload = null
                companionFile?.delete()
                companionFile = null
                companionPlayer?.runCatching {
                    stop()
                    release()
                }
                companionPlayer = null
                val doneId = playingMessageId
                playingMessageId = null
                playStateHost?.notifyVoicePlayingChanged(doneId, null)
                playStateHost = null
            }

            private fun stopVoicePlayback() {
                companionDownload?.cancel()
                companionDownload = null
                companionFile?.delete()
                companionFile = null
                companionPlayer?.runCatching {
                    stop()
                    release()
                }
                companionPlayer = null
                val doneId = playingMessageId
                playingMessageId = null
                playStateHost?.notifyVoicePlayingChanged(doneId, null)
            }

            val DIFF = object : DiffUtil.ItemCallback<ChatRow>() {
                override fun areItemsTheSame(oldItem: ChatRow, newItem: ChatRow): Boolean = when {
                    oldItem is ChatRow.PeerCard && newItem is ChatRow.PeerCard -> true
                    oldItem is ChatRow.SafetyTip && newItem is ChatRow.SafetyTip -> true
                    oldItem is ChatRow.Typing && newItem is ChatRow.Typing -> true
                    oldItem is ChatRow.Time && newItem is ChatRow.Time -> oldItem.label == newItem.label
                    oldItem is ChatRow.Message && newItem is ChatRow.Message ->
                        oldItem.message.id == newItem.message.id ||
                            (oldItem.message.clientMessageId.isNotBlank() &&
                                oldItem.message.clientMessageId == newItem.message.clientMessageId)
                    else -> false
                }

                override fun areContentsTheSame(oldItem: ChatRow, newItem: ChatRow): Boolean =
                    oldItem == newItem
            }
        }
    }

    companion object {
        /** 聊天页实例计数：进程级 TIM 监听器 / 语音播放器由所有实例共享。 */
        private val sharedLease = ge.mo.lin.common.util.LeaseCounter()

        private const val DOODLE_ENTRY_ID = "doodle"
        const val EXTRA_CONVERSATION_ID = "conversation_id"
        const val EXTRA_PEER_NAME = "peer_name"
        const val EXTRA_PEER_ID = "peer_id"
        const val EXTRA_PEER_AVATAR = "peer_avatar"
        const val EXTRA_CONV_TYPE = "conv_type"
        const val EXTRA_CONVERSATION_MUTED = "conversation_muted"
        const val EXTRA_FOCUS_MESSAGE_ID = "focus_message_id"
        /** 私聊一次可选图片+视频总数上限。 */
        private const val MAX_CHAT_MEDIA_PICK = 10

        private fun ageOf(birthYear: Int?): Int {
            val year = birthYear ?: return 18
            return max(1, Calendar.getInstance().get(Calendar.YEAR) - year)
        }

        private fun zodiacOf(birthday: String?): String? {
            if (birthday.isNullOrBlank()) return null
            val parts = birthday.split("-", ".", "/")
            val month = parts.getOrNull(1)?.toIntOrNull() ?: return null
            val day = parts.getOrNull(2)?.toIntOrNull() ?: return null
            return when (month) {
                1 -> if (day < 20) "摩羯座" else "水瓶座"
                2 -> if (day < 19) "水瓶座" else "双鱼座"
                3 -> if (day < 21) "双鱼座" else "白羊座"
                4 -> if (day < 20) "白羊座" else "金牛座"
                5 -> if (day < 21) "金牛座" else "双子座"
                6 -> if (day < 22) "双子座" else "巨蟹座"
                7 -> if (day < 23) "巨蟹座" else "狮子座"
                8 -> if (day < 23) "狮子座" else "处女座"
                9 -> if (day < 23) "处女座" else "天秤座"
                10 -> if (day < 24) "天秤座" else "天蝎座"
                11 -> if (day < 23) "天蝎座" else "射手座"
                12 -> if (day < 22) "射手座" else "摩羯座"
                else -> null
            }
        }

        private fun mediaFirstUrl(mediaJson: String): String? {
            if (mediaJson.isBlank()) return null
            // mediaJson 常见为 ["url"] 或 {"url":"..."}；粗提取首个 http 链接。
            val match = Regex("""https?://[^"\s\]]+""").find(mediaJson)
            return match?.value
        }

        private fun timeBucket(createdAt: String?): String? {
            if (createdAt.isNullOrBlank()) return null
            val parsed = parseTime(createdAt) ?: return null
            val then = Calendar.getInstance().apply { time = parsed }
            val now = Calendar.getInstance()
            val pattern = if (ChatPrefs.timeWithSeconds) "HH:mm:ss" else "HH:mm"
            val timeFmt = SimpleDateFormat(pattern, Locale.getDefault())
            return when {
                sameDay(now, then) -> "今天 ${timeFmt.format(parsed)}"
                isYesterday(now, then) -> "昨天 ${timeFmt.format(parsed)}"
                else -> SimpleDateFormat(
                    if (ChatPrefs.timeWithSeconds) "MM-dd HH:mm:ss" else "MM-dd HH:mm",
                    Locale.getDefault(),
                ).format(parsed)
            }
        }

        private fun parseTime(raw: String): Date? {
            val patterns = listOf(
                "yyyy-MM-dd'T'HH:mm:ss.SSSXXX",
                "yyyy-MM-dd'T'HH:mm:ssXXX",
                "yyyy-MM-dd'T'HH:mm:ss'Z'",
                "yyyy-MM-dd HH:mm:ss",
            )
            for (p in patterns) {
                runCatching {
                    val sdf = SimpleDateFormat(p, Locale.US)
                    if (p.contains("'Z'")) sdf.timeZone = TimeZone.getTimeZone("UTC")
                    return sdf.parse(raw)
                }
            }
            // epoch millis
            return raw.toLongOrNull()?.let { Date(it) }
        }

        private fun sameDay(a: Calendar, b: Calendar): Boolean =
            a.get(Calendar.YEAR) == b.get(Calendar.YEAR) &&
                a.get(Calendar.DAY_OF_YEAR) == b.get(Calendar.DAY_OF_YEAR)

        private fun isYesterday(now: Calendar, then: Calendar): Boolean {
            val y = now.clone() as Calendar
            y.add(Calendar.DAY_OF_YEAR, -1)
            return sameDay(y, then)
        }
    }
}
