package ge.mo.lin.feature.mine

import android.content.Context
import android.graphics.Canvas
import android.graphics.Paint
import android.graphics.RectF
import android.media.MediaPlayer
import android.media.MediaRecorder
import android.os.Bundle
import android.text.SpannableStringBuilder
import android.text.Spanned
import android.text.style.ForegroundColorSpan
import android.text.style.ReplacementSpan
import android.view.LayoutInflater
import android.view.MotionEvent
import android.view.View
import android.view.ViewGroup
import android.view.inputmethod.EditorInfo
import android.view.inputmethod.InputMethodManager
import android.widget.ImageView
import android.widget.TextView
import androidx.activity.result.contract.ActivityResultContracts
import androidx.core.content.ContextCompat
import androidx.core.graphics.ColorUtils
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.isVisible
import androidx.core.view.updatePadding
import androidx.lifecycle.lifecycleScope
import androidx.recyclerview.widget.LinearLayoutManager
import androidx.recyclerview.widget.RecyclerView
import coil.load
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.config.MediaUrl
import ge.mo.lin.common.media.MediaAuditWait
import ge.mo.lin.common.media.MediaUploadPlan
import ge.mo.lin.common.media.MediaUploader
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.CsMessageItem
import ge.mo.lin.common.network.CsPersistAgentRequest
import ge.mo.lin.common.network.CsSendRequest
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.prefs.ChatPrefs
import ge.mo.lin.common.security.ExternalImageUrlPolicy
import ge.mo.lin.common.ui.CircularAvatar
import ge.mo.lin.common.ui.OutgoingBubbleDrawable
import ge.mo.lin.common.ui.OutgoingMessageLayout
import ge.mo.lin.common.ui.RoundedImages
import ge.mo.lin.common.ui.UgbMotion
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.common.ui.VoiceWaveView
import ge.mo.lin.common.widget.AcrylicBlurView
import ge.mo.lin.databinding.ActivityCustomerServiceBinding
import ge.mo.lin.feature.trend.ImageViewerActivity
import ge.mo.lin.ui.common.UgbDialog
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.NonCancellable
import kotlinx.coroutines.delay
import kotlinx.coroutines.isActive
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.MultipartBody
import okhttp3.RequestBody.Companion.asRequestBody
import okhttp3.RequestBody.Companion.toRequestBody
import java.io.File
import java.util.concurrent.atomic.AtomicBoolean
import java.util.concurrent.atomic.AtomicInteger
import java.util.concurrent.atomic.AtomicReference
import kotlin.math.ln

/**
 * 在线客服：私聊同构（亚克力顶/底栏、文本/图片/语音气泡与作曲栏），天蓝主题。
 * 无表情包/游戏/礼物；媒体经 upload 后以 content 编码落库。
 */
class CustomerServiceActivity : BaseActivity<ActivityCustomerServiceBinding>() {
    override val fitsSystemWindowInsets = false

    private val api get() = NetworkModule.api
    private val messages = mutableListOf<CsUiMessage>()
    private val renderedIds = linkedSetOf<String>()
    private var sending = false
    private var voiceMode = false
    private var voiceRecorder: MediaRecorder? = null
    private var voiceFile: File? = null
    private var voiceStartedAt = 0L
    private var voiceTouchStartY = 0f
    private var voiceCancelArmed = false
    private var voiceLevelPulse: Runnable? = null
    private var playingVoiceId: String? = null
    private var voicePlayer: MediaPlayer? = null

    /** 重叠点击时后一次请求胜出：旧请求返回后自删文件、不再建第二个播放器。 */
    private val playbackToken = ge.mo.lin.common.media.VoicePlaybackToken()
    private var aiStreamJob: Job? = null
    private var historySyncJob: Job? = null
    private var cursorVisible = true
    private var streamWaitTick = 0
    private var historyLoadGen = 0
    private var lastServerMessageId = 0L
    private var mediaBusy = false
    /** Same source as private chat / 我的 — resolved via MediaUrl inside CircularAvatar. */
    private var myAvatarUrl: String = ""

    private val skyPalette by lazy {
        OutgoingBubbleDrawable.Palette(
            mid = getColor(R.color.cs_outgoing_bubble),
            start = getColor(R.color.cs_bubble_start),
            end = getColor(R.color.cs_bubble_end),
        )
    }

    private val adapter = CsMessageAdapter(
        messages = messages,
        skyPalette = { skyPalette },
        myAvatarUrl = { myAvatarUrl },
        onImageClick = { url ->
            val safe = ExternalImageUrlPolicy.httpsUrl(url) ?: return@CsMessageAdapter
            ImageViewerActivity.start(this, listOf(safe), 0)
        },
        onVoiceClick = { msg, wave -> playVoice(msg, wave) },
        isPlaying = { playingVoiceId == it },
    )

    private val pickImage = registerForActivityResult(ActivityResultContracts.GetContent()) { uri ->
        if (uri != null) sendImage(uri)
    }

    private val requestMic = registerForActivityResult(
        ActivityResultContracts.RequestPermission(),
    ) { granted ->
        if (granted) {
            UgbTip.show(this, "麦克风已开启，请长按说话")
        } else {
            UgbTip.show(this, "需要麦克风权限才能发送语音")
        }
    }

    override fun inflateBinding(inflater: LayoutInflater) =
        ActivityCustomerServiceBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { _, insets ->
            val bars = insets.getInsets(
                WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout(),
            )
            val ime = insets.getInsets(WindowInsetsCompat.Type.ime()).bottom
            val titleH = (52 * resources.displayMetrics.density).toInt()
            val topChromeH = bars.top + titleH
            binding.statusBarSpace.layoutParams =
                binding.statusBarSpace.layoutParams.also { it.height = bars.top }
            binding.statusBarSpace.requestLayout()
            val topLp = binding.topChrome.layoutParams
            if (topLp.height != topChromeH) {
                topLp.height = topChromeH
                binding.topChrome.layoutParams = topLp
            }
            binding.navBarSpace.layoutParams = binding.navBarSpace.layoutParams.also {
                it.height = maxOf(bars.bottom, ime) + (8 * resources.displayMetrics.density).toInt()
            }
            binding.navBarSpace.requestLayout()
            binding.root.post { syncListPadding() }
            insets
        }
        ViewCompat.requestApplyInsets(binding.root)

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
        binding.noticeBlur.setupWith(
            target = binding.chatBlurCapture,
            overlay = AcrylicBlurView.CHROME_OVERLAY,
            radiusDp = 36f,
            downsample = 4f,
        )
        binding.bottomChrome.post { syncListPadding() }

        binding.messageList.layoutManager = LinearLayoutManager(this).apply { stackFromEnd = true }
        binding.messageList.adapter = adapter
        binding.messageList.itemAnimator = null
        binding.messageList.addOnScrollListener(object : RecyclerView.OnScrollListener() {
            override fun onScrolled(recyclerView: RecyclerView, dx: Int, dy: Int) {
                updateScrollFab()
            }
        })

        binding.backButton.setOnClickListener { finish() }
        binding.noticeClose.setOnClickListener {
            binding.noticeBar.isVisible = false
            syncListPadding()
        }
        binding.scrollToBottomButton.setOnClickListener { scrollToBottom(smooth = true) }
        binding.faqRecharge.setOnClickListener {
            sendEncoded("讲个简短好笑的冷笑话吧。")
        }
        binding.faqAccount.setOnClickListener {
            sendEncoded("随便聊聊，今天发生了什么有趣的事？")
        }
        binding.faqReport.setOnClickListener {
            sendEncoded("给我推荐一首适合晚上听的歌，并说说理由。")
        }
        binding.sendButton.setOnClickListener { trySendFromInput() }
        binding.messageInput.textDirection = View.TEXT_DIRECTION_LTR
        binding.messageInput.textAlignment = View.TEXT_ALIGNMENT_VIEW_START
        ViewCompat.setLayoutDirection(binding.messageInput, ViewCompat.LAYOUT_DIRECTION_LTR)
        binding.messageInput.setOnEditorActionListener { _, actionId, _ ->
            if (actionId == EditorInfo.IME_ACTION_SEND) {
                trySendFromInput()
                true
            } else {
                false
            }
        }
        binding.btnImg.setOnClickListener { pickImage.launch("image/*") }
        binding.btnAudio.setOnClickListener { toggleVoiceMode() }
        setupVoiceHold()
        applyOnline(true)
        binding.onlineStatus.setText(R.string.cs_ai_online)

        loadMyAvatar()
        loadHistory()
    }

    override fun onStart() {
        super.onStart()
        startHistorySync()
    }

    override fun onStop() {
        historySyncJob?.cancel()
        historySyncJob = null
        super.onStop()
    }

    override fun onResume() {
        super.onResume()
        // Profile may have changed while this page was paused.
        loadMyAvatar()
    }

    private fun startHistorySync() {
        if (historySyncJob?.isActive == true) return
        historySyncJob = lifecycleScope.launch {
            while (isActive) {
                delay(CS_AGENT_SYNC_INTERVAL_MS)
                if (sending) continue
                val generation = historyLoadGen
                runCatching {
                    // The same persisted thread is shared with the Web admin agent reply.
                    api.csMessages(
                        guestId = CsGuestIds.current(),
                        limit = 100,
                        afterId = lastServerMessageId.takeIf { it > 0L }?.toString(),
                    ).data
                }.onSuccess { list ->
                    if (isFinishing || isDestroyed || generation != historyLoadGen) return@onSuccess
                    applyOnline(list.online)
                    if (list.notice.isNotBlank()) {
                        binding.noticeText.text = list.notice
                        binding.noticeBar.isVisible = true
                    }
                    val unseen = list.items
                        .sortedWith(compareBy<CsMessageItem> { it.createdAt.orEmpty() }.thenBy { it.id })
                        .filter { it.id.isNotBlank() && it.id !in renderedIds }
                    if (unseen.isNotEmpty()) {
                        val wasAtBottom = isNearBottom()
                        unseen.forEach { appendRemote(it, animate = false) }
                        binding.quickFaqRow.isVisible = false
                        if (wasAtBottom) scrollToBottom(smooth = true) else updateScrollFab()
                    }
                }
            }
        }
    }

    private fun loadMyAvatar() {
        lifecycleScope.launch {
            runCatching { api.currentUser() }.onSuccess { me ->
                val next = me.avatarUrl?.trim().orEmpty()
                if (next == myAvatarUrl) return@onSuccess
                myAvatarUrl = next
                // Refresh mine-side rows so every bubble matches the profile avatar.
                adapter.notifyDataSetChanged()
            }
        }
    }

    override fun onDestroy() {
        historySyncJob?.cancel()
        historySyncJob = null
        CsAiChatClient.cancelActive()
        aiStreamJob?.cancel()
        stopVoicePlayback()
        cancelVoiceRecord()
        super.onDestroy()
    }

    private fun setupVoiceHold() {
        val accent = ContextCompat.getColor(this, R.color.cs_composer_accent)
        binding.voiceHoldButton.waveColor = ColorUtils.setAlphaComponent(accent, 0x40)
        binding.voiceHoldButton.waveCancelColor = 0x40D65A77
        binding.voiceHoldButton.setOnTouchListener { view, event ->
            when (event.actionMasked) {
                MotionEvent.ACTION_DOWN -> {
                    voiceTouchStartY = event.rawY
                    voiceCancelArmed = false
                    view.isPressed = true
                    startVoiceRecord()
                    true
                }
                MotionEvent.ACTION_MOVE -> {
                    if (voiceRecorder != null) {
                        val cancel = voiceTouchStartY - event.rawY > 72f * resources.displayMetrics.density
                        if (cancel != voiceCancelArmed) {
                            voiceCancelArmed = cancel
                            updateVoiceHoldWave(canceling = cancel)
                        }
                    }
                    true
                }
                MotionEvent.ACTION_UP -> {
                    view.isPressed = false
                    if (voiceCancelArmed) cancelVoiceRecord() else stopVoiceRecordAndSend()
                    true
                }
                MotionEvent.ACTION_CANCEL -> {
                    view.isPressed = false
                    cancelVoiceRecord()
                    true
                }
                else -> false
            }
        }
    }

    private fun syncListPadding() {
        val top = binding.topChrome.height +
            if (binding.noticeBar.isVisible) binding.noticeBar.height + dp(8) else 0
        val bottom = binding.bottomChrome.height
        binding.messageList.updatePadding(top = top, bottom = bottom)
        binding.scrollToBottomButton.translationY = -bottom.toFloat()
    }

    private fun loadHistory() {
        val gen = ++historyLoadGen
        lifecycleScope.launch {
            try {
                // Always pass guestId so OptionalAuth token misses still resolve identity.
                val list = api.csMessages(guestId = CsGuestIds.current()).data
                if (gen != historyLoadGen) return@launch
                // Never wipe an in-flight composer / stream with a late history apply.
                if (sending || aiStreamJob?.isActive == true) return@launch
                applyOnline(list.online)
                if (list.notice.isNotBlank()) {
                    binding.noticeText.text = list.notice
                    binding.noticeBar.isVisible = true
                }
                val sorted = list.items.sortedWith(
                    compareBy<CsMessageItem> { it.createdAt.orEmpty() }.thenBy { it.id },
                )
                messages.clear()
                renderedIds.clear()
                sorted.forEach { appendRemote(it, animate = false) }
                adapter.notifyDataSetChanged()
                binding.quickFaqRow.isVisible = sorted.isEmpty()
                binding.root.post {
                    syncListPadding()
                    scrollToBottom(smooth = false)
                }
            } catch (e: Exception) {
                if (gen == historyLoadGen && messages.isEmpty()) {
                    UgbTip.show(this@CustomerServiceActivity, R.string.cs_history_failed)
                }
            }
        }
    }

    private fun trySendFromInput() {
        if (voiceMode) return
        if (sending) {
            UgbTip.show(this, R.string.cs_sending_busy)
            return
        }
        val text = binding.messageInput.text?.toString().orEmpty().trim()
        if (text.isEmpty()) {
            UgbTip.show(this, R.string.cs_input_empty)
            return
        }
        if (text.length > MAX_INPUT_CHARS) {
            UgbTip.show(this, R.string.cs_input_too_long)
            return
        }
        binding.messageInput.setText("")
        sendEncoded(text)
    }

    private fun sendEncoded(content: String) {
        if (sending) {
            UgbTip.show(this, R.string.cs_sending_busy)
            return
        }
        sending = true
        binding.sendButton.alpha = 0.55f
        binding.quickFaqRow.isVisible = false
        val payload = CsMediaContent.parse(content)
        val local = CsUiMessage(
            id = "local_${System.currentTimeMillis()}",
            mine = true,
            content = content,
            payload = payload,
        )
        messages.add(local)
        adapter.notifyItemInserted(messages.lastIndex)
        scrollToBottom(smooth = true)

        val useAi = payload is CsMediaContent.Payload.Text
        lifecycleScope.launch {
            try {
                val result = api.csSend(
                    CsSendRequest(
                        content = content,
                        guestId = CsGuestIds.current(),
                        skipAgent = useAi,
                    ),
                ).data
                applyOnline(result.online)
                if (result.userMessage.id.isNotBlank()) {
                    renderedIds.add(result.userMessage.id)
                    result.userMessage.id.toLongOrNull()?.let { lastServerMessageId = maxOf(lastServerMessageId, it) }
                    val idx = messages.indexOfFirst { it.id == local.id }
                    if (idx >= 0) messages[idx] = local.copy(id = result.userMessage.id)
                }
                if (useAi) {
                    startAiStreamReply(persist = true)
                } else {
                    appendRemote(result.agentMessage, animate = true)
                    sending = false
                    binding.sendButton.alpha = 1f
                }
            } catch (e: Exception) {
                if (useAi) {
                    // Ticket sync failed: still chat locally, but do not persist orphan agent rows.
                    UgbTip.show(this@CustomerServiceActivity, R.string.cs_ticket_sync_failed)
                    startAiStreamReply(persist = false)
                } else {
                    appendAgentText(localFallbackReply(content), animate = true)
                    UgbTip.show(this@CustomerServiceActivity, ApiErrorMapper.message(e))
                    sending = false
                    binding.sendButton.alpha = 1f
                }
            }
        }
    }

    private fun startAiStreamReply(persist: Boolean) {
        CsAiChatClient.cancelActive()
        aiStreamJob?.cancel()
        val agentId = "ai_${System.currentTimeMillis()}"
        val placeholder = CsUiMessage(
            id = agentId,
            mine = false,
            content = "",
            payload = CsMediaContent.Payload.Text(""),
            streaming = true,
            displayText = buildStreamingDisplay("", cursorOn = true),
        )
        messages.add(placeholder)
        adapter.notifyItemInserted(messages.lastIndex)
        scrollToBottom(smooth = true)

        val typingLabel = getString(R.string.cs_ai_typing)
        val history = messages
            .asSequence()
            .filter { it.id != agentId }
            .mapNotNull { msg ->
                val body = msg.content.ifBlank {
                    (msg.payload as? CsMediaContent.Payload.Text)?.text.orEmpty()
                }
                when (val p = msg.payload) {
                    is CsMediaContent.Payload.Text ->
                        CsAiChatClient.Turn(
                            role = if (msg.mine) "user" else "assistant",
                            content = body.ifBlank { p.text },
                        )
                    is CsMediaContent.Payload.Image ->
                        CsAiChatClient.Turn(
                            role = if (msg.mine) "user" else "assistant",
                            content = if (msg.mine) "（用户发送了一张图片）" else "（图片）",
                        )
                    is CsMediaContent.Payload.Voice ->
                        CsAiChatClient.Turn(
                            role = if (msg.mine) "user" else "assistant",
                            content = if (msg.mine) "（用户发送了一段语音）" else "（语音）",
                        )
                }
            }
            .filter {
                it.content.isNotBlank() &&
                    it.content != typingLabel &&
                    !it.content.startsWith(typingLabel) &&
                    // Drop canned welcome loops so the model answers the latest question.
                    !(it.role == "assistant" && isCannedCsGreeting(it.content))
            }
            .toList()
            .takeLast(10)

        aiStreamJob = lifecycleScope.launch {
            val networkText = AtomicReference("")
            val networkDone = AtomicBoolean(false)
            val shownUnits = AtomicInteger(0)
            cursorVisible = true
            streamWaitTick = 0

            val revealJob = launch {
                while (isActive) {
                    val target = CsAiChatClient.sanitizeAssistantText(networkText.get())
                    val total = codePointCount(target)
                    var shown = shownUnits.get()
                    if (shown > total) {
                        shown = total
                        shownUnits.set(total)
                    }
                    if (shown < total) {
                        val lag = total - shown
                        val step = when {
                            lag > 64 -> 6
                            lag > 32 -> 4
                            lag > 14 -> 2
                            else -> 1
                        }
                        shown = (shown + step).coerceAtMost(total)
                        shownUnits.set(shown)
                        // Monotonic reveal — never shrink back to the waiting label.
                        publishStreamFrame(agentId, takeCodePoints(target, shown), streaming = true)
                        delay(if (step >= 4) 14L else if (step >= 2) 20L else 28L)
                    } else if (networkDone.get()) {
                        break
                    } else {
                        // Caught up with network: hold current text (or waiting dots if still empty).
                        // Do NOT republish empty content once tokens have started — that caused the shrink flicker.
                        if (shown == 0) {
                            publishStreamFrame(agentId, "", streaming = true)
                        }
                        delay(if (shown == 0) 280L else 90L)
                    }
                }
            }

            val blinkJob = launch {
                while (isActive && (!networkDone.get() || revealJob.isActive)) {
                    delay(430L)
                    cursorVisible = !cursorVisible
                    streamWaitTick++
                    val idx = messages.indexOfFirst { it.id == agentId }
                    if (idx < 0 || !messages[idx].streaming) break
                    // Only refresh caret / waiting dots; keep revealed body intact.
                    publishStreamFrame(agentId, messages[idx].content, streaming = true, force = true)
                    if (networkDone.get() && !revealJob.isActive) break
                }
            }

            var persistText: String? = null
            try {
                val streamed = CsAiChatClient.streamReply(
                    history = history,
                    guestId = CsGuestIds.current(),
                ) { delta ->
                    networkText.updateAndGet { prev -> prev + delta }
                }
                networkText.set(streamed)
                networkDone.set(true)
                revealJob.join()
                blinkJob.cancel()
                val finalText = streamed.ifBlank { getString(R.string.cs_ai_failed) }
                persistText = finalText.takeUnless { it == getString(R.string.cs_ai_failed) }
                withContext(Dispatchers.Main) {
                    finalizeAiBubble(agentId, finalText)
                }
            } catch (e: CancellationException) {
                blinkJob.cancel()
                revealJob.cancel()
                networkDone.set(true)
                val partial = CsAiChatClient.sanitizeAssistantText(networkText.get()).trim()
                withContext(NonCancellable + Dispatchers.Main) {
                    if (partial.isNotBlank()) {
                        persistText = partial
                        finalizeAiBubble(agentId, partial)
                    } else {
                        removeBubble(agentId)
                    }
                }
                throw e
            } catch (_: Exception) {
                blinkJob.cancel()
                revealJob.cancel()
                withContext(Dispatchers.Main) {
                    val fallback = getString(R.string.cs_ai_failed)
                    val idx = messages.indexOfFirst { it.id == agentId }
                    if (idx >= 0) {
                        messages[idx] = messages[idx].copy(
                            content = fallback,
                            payload = CsMediaContent.Payload.Text(fallback),
                            streaming = false,
                            displayText = null,
                        )
                        adapter.notifyItemChanged(idx)
                    } else {
                        appendAgentText(fallback, animate = true)
                    }
                }
            } finally {
                val toSave = persistText
                if (persist && !toSave.isNullOrBlank()) {
                    withContext(NonCancellable) {
                        persistAiReply(agentId, toSave)
                    }
                }
                withContext(Dispatchers.Main) {
                    sending = false
                    binding.sendButton.alpha = 1f
                }
            }
        }
    }

    private fun removeBubble(id: String) {
        val idx = messages.indexOfFirst { it.id == id }
        if (idx < 0) return
        messages.removeAt(idx)
        adapter.notifyItemRemoved(idx)
    }

    private fun finalizeAiBubble(agentId: String, finalText: String) {
        val idx = messages.indexOfFirst { it.id == agentId }
        if (idx < 0) return
        messages[idx] = messages[idx].copy(
            content = finalText,
            payload = CsMediaContent.Payload.Text(finalText),
            streaming = false,
            displayText = null,
        )
        adapter.notifyItemChanged(idx, PAYLOAD_STREAM)
        binding.messageList.findViewHolderForAdapterPosition(idx)
            ?.itemView?.findViewById<View>(R.id.outgoingBubble)
            ?.let { UgbMotion.enterChatBubble(it) }
        scrollToBottomIfNeeded(smooth = false)
    }

    private fun isCannedCsGreeting(text: String): Boolean {
        val t = text.trim()
        if (t.length > 220) return false
        val ask = t.contains("请问有什么可以帮") || t.contains("有什么可以帮您")
        val intro = t.contains("智能客服") || t.contains("小助手") || t.contains("游个伴")
        return ask && intro
    }

    /** Writes AI reply to ugb_cs_message so re-enter / cold start keeps the thread. */
    private suspend fun persistAiReply(agentId: String, text: String) {
        val cleaned = CsAiChatClient.sanitizeAssistantText(text).trim()
        if (cleaned.isBlank() || cleaned == getString(R.string.cs_ai_failed)) return
        // Already bound to a server id.
        val currentId = withContext(Dispatchers.Main) {
            messages.firstOrNull { it.id == agentId }?.id
        }
        if (currentId != null && currentId.toLongOrNull() != null) return
        var lastError: Throwable? = null
        repeat(2) { attempt ->
            val ok = runCatching {
                val saved = api.csPersistAgent(
                    CsPersistAgentRequest(content = cleaned, guestId = CsGuestIds.current()),
                ).data
                if (saved.id.isBlank()) error("empty id")
                withContext(Dispatchers.Main) {
                    saved.id.toLongOrNull()?.let { lastServerMessageId = maxOf(lastServerMessageId, it) }
                    renderedIds.add(saved.id)
                    val idx = messages.indexOfFirst { it.id == agentId || it.id == currentId }
                    if (idx >= 0) {
                        val updated = messages[idx].copy(
                            id = saved.id,
                            content = cleaned,
                            payload = CsMediaContent.Payload.Text(cleaned),
                            streaming = false,
                            displayText = null,
                        )
                        messages.removeAt(idx)
                        val persistedID = saved.id.toLongOrNull()
                        val insertAt = if (persistedID == null) messages.size else messages.indexOfFirst { existing ->
                            val existingID = existing.id.toLongOrNull()
                            existingID == null || existingID > persistedID
                        }.let { if (it < 0) messages.size else it }
                        messages.add(insertAt, updated)
                        adapter.notifyDataSetChanged()
                        scrollToBottomIfNeeded(smooth = false)
                    }
                }
            }
            if (ok.isSuccess) return
            lastError = ok.exceptionOrNull()
            if (attempt == 0) delay(450L)
        }
        if (lastError != null) {
            withContext(Dispatchers.Main) {
                UgbTip.show(this@CustomerServiceActivity, R.string.cs_persist_failed)
            }
        }
    }

    private fun publishStreamFrame(
        agentId: String,
        visible: String,
        streaming: Boolean,
        force: Boolean = false,
    ) {
        val idx = messages.indexOfFirst { it.id == agentId }
        if (idx < 0) return
        val cur = messages[idx]
        // Never let a blank frame overwrite already-revealed text (blink / wait races).
        val stableVisible = when {
            visible.isNotEmpty() -> visible
            cur.content.isNotEmpty() -> cur.content
            else -> ""
        }
        val display = buildStreamingDisplay(stableVisible, cursorOn = cursorVisible)
        if (!force && cur.content == stableVisible && cur.displayText?.toString() == display.toString()) {
            return
        }
        messages[idx] = cur.copy(
            content = stableVisible,
            // Keep payload as the real revealed body; waiting UI lives only in displayText.
            payload = CsMediaContent.Payload.Text(stableVisible),
            streaming = streaming,
            displayText = display,
        )
        adapter.notifyItemChanged(idx, PAYLOAD_STREAM)
        scrollToBottomIfNeeded(smooth = false)
    }

    private fun buildStreamingDisplay(visible: String, cursorOn: Boolean): CharSequence {
        val accent = ContextCompat.getColor(this, R.color.cs_editor_indicator)
        val density = resources.displayMetrics.density
        if (visible.isEmpty()) {
            // Compact waiting dots with fixed advance — never swap to a long "正在输入" label.
            val lit = streamWaitTick % 3
            val sb = SpannableStringBuilder("• • •")
            for (i in 0 until sb.length) {
                val ch = sb[i]
                if (ch != '•') continue
                val dotIndex = when (i) {
                    0 -> 0
                    2 -> 1
                    4 -> 2
                    else -> -1
                }
                if (dotIndex < 0) continue
                val alpha = if (dotIndex == lit) 0xE6 else 0x4D
                sb.setSpan(
                    ForegroundColorSpan(ColorUtils.setAlphaComponent(accent, alpha)),
                    i,
                    i + 1,
                    Spanned.SPAN_EXCLUSIVE_EXCLUSIVE,
                )
            }
            return sb
        }
        val sb = SpannableStringBuilder(visible)
        val caretAt = sb.length
        sb.append('\u200B')
        sb.setSpan(
            StreamCaretSpan(color = accent, lit = cursorOn, density = density),
            caretAt,
            sb.length,
            Spanned.SPAN_EXCLUSIVE_EXCLUSIVE,
        )
        return sb
    }

    private fun codePointCount(text: String): Int = text.codePointCount(0, text.length)

    private fun takeCodePoints(text: String, count: Int): String {
        if (count <= 0 || text.isEmpty()) return ""
        if (count >= codePointCount(text)) return text
        var i = 0
        var n = 0
        while (i < text.length && n < count) {
            i += Character.charCount(text.codePointAt(i))
            n++
        }
        return text.substring(0, i)
    }

    /** Hairline rounded caret — fixed advance so blink does not reflow the bubble. */
    private class StreamCaretSpan(
        private val color: Int,
        private val lit: Boolean,
        private val density: Float,
    ) : ReplacementSpan() {
        private val barWidth = (1.35f * density).coerceIn(2f, 3.5f)
        private val lead = (3f * density).coerceAtLeast(3f)
        private val trail = (1f * density).coerceAtLeast(1f)

        override fun getSize(
            paint: Paint,
            text: CharSequence?,
            start: Int,
            end: Int,
            fm: Paint.FontMetricsInt?,
        ): Int {
            if (fm != null) {
                val pfm = paint.fontMetricsInt
                fm.ascent = pfm.ascent
                fm.descent = pfm.descent
                fm.top = pfm.top
                fm.bottom = pfm.bottom
            }
            return (lead + barWidth + trail).toInt()
        }

        override fun draw(
            canvas: Canvas,
            text: CharSequence?,
            start: Int,
            end: Int,
            x: Float,
            top: Int,
            y: Int,
            bottom: Int,
            paint: Paint,
        ) {
            if (!lit) return
            val ascent = paint.ascent()
            val descent = paint.descent()
            // ~82% of glyph height, vertically centered in the line box.
            val full = (descent - ascent).coerceAtLeast(density * 10f)
            val h = full * 0.82f
            val mid = y + (ascent + descent) / 2f
            val caretTop = mid - h / 2f
            val caretBottom = mid + h / 2f
            val left = x + lead
            val rect = RectF(left, caretTop, left + barWidth, caretBottom)
            val bar = Paint(Paint.ANTI_ALIAS_FLAG).apply {
                this.color = color
                style = Paint.Style.FILL
                alpha = 230
            }
            val radius = barWidth / 2f
            canvas.drawRoundRect(rect, radius, radius, bar)
        }
    }

    private fun sendImage(uri: android.net.Uri) {
        if (sending || mediaBusy) {
            UgbTip.show(this, R.string.cs_sending_busy)
            return
        }
        mediaBusy = true
        lifecycleScope.launch {
            try {
                runCatching {
                    // #34 + #35：客服图片同样走统一上传管线（IO 压缩 ≤8MB），
                    // 并且必须等审核通过再发出 —— 之前上传后直接 send，违禁图会直接到客服。
                    val uploaded = MediaUploader.upload(
                        contentResolver,
                        cacheDir,
                        uri,
                        MediaUploadPlan.CHAT_IMAGE,
                        api,
                    )
                    val raw = when {
                        uploaded.auditStatus.equals("PASS", true) -> uploaded.url
                        uploaded.auditStatus.equals("BLOCK", true) ->
                            error(MediaAuditWait.blockMessage("chat_image", uploaded.auditReason))
                        else -> {
                            val audited = MediaAuditWait.await(api, uploaded.id)
                            when (audited.status) {
                                "PASS" -> audited.url
                                "BLOCK" -> error(MediaAuditWait.blockMessage("chat_image", audited.reason))
                                else -> error("审核较慢，请稍后再试")
                            }
                        }
                    }
                    val resolved = MediaUrl.resolve(raw) ?: raw.takeIf { it.isNotBlank() }
                    val url = ExternalImageUrlPolicy.httpsUrl(resolved.orEmpty())
                        ?: error(getString(R.string.cs_bad_image))
                    sendEncoded(CsMediaContent.encodeImage(url))
                }.onFailure {
                    UgbTip.show(this@CustomerServiceActivity, ApiErrorMapper.message(it))
                }
            } finally {
                mediaBusy = false
            }
        }
    }

    private fun toggleVoiceMode() {
        voiceMode = !voiceMode
        binding.messageInput.isVisible = !voiceMode
        binding.voiceHoldButton.isVisible = voiceMode
        binding.sendButton.isEnabled = !voiceMode
        binding.sendButton.alpha = if (voiceMode) 0.4f else 1f
        if (voiceMode) hideKeyboard()
        if (!voiceMode) cancelVoiceRecord()
    }

    private fun startVoiceRecord() {
        cancelVoiceRecord()
        if (checkSelfPermission(android.Manifest.permission.RECORD_AUDIO) !=
            android.content.pm.PackageManager.PERMISSION_GRANTED
        ) {
            requestMic.launch(android.Manifest.permission.RECORD_AUDIO)
            return
        }
        val file = File(cacheDir, "cs_voice_${System.currentTimeMillis()}.m4a")
        voiceFile = file
        voiceStartedAt = System.currentTimeMillis()
        runCatching {
            @Suppress("DEPRECATION")
            val recorder = if (android.os.Build.VERSION.SDK_INT >= 31) {
                MediaRecorder(this)
            } else {
                MediaRecorder()
            }
            recorder.apply {
                setAudioSource(MediaRecorder.AudioSource.MIC)
                setOutputFormat(MediaRecorder.OutputFormat.MPEG_4)
                setAudioEncoder(MediaRecorder.AudioEncoder.AAC)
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
                hold.level = (ln(1.0 + amp) / ln(32768.0)).toFloat().coerceIn(0.12f, 1f)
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
        if (ChatPrefs.confirmVoiceSend) {
            UgbDialog.builder(this)
                .setMessage(R.string.chat_voice_confirm_send)
                .setNegativeButton(R.string.common_cancel) { file.delete() }
                .setPositiveButton(R.string.common_ok) { uploadAndSendVoice(file, sec) }
                .show()
            return
        }
        uploadAndSendVoice(file, sec)
    }

    private fun uploadAndSendVoice(file: File, sec: Long) {
        if (sending || mediaBusy) {
            file.delete()
            UgbTip.show(this, R.string.cs_sending_busy)
            return
        }
        mediaBusy = true
        lifecycleScope.launch {
            try {
                val uploadedUrl = runCatching {
                    val body = file.asRequestBody("audio/mp4".toMediaType())
                    val part = MultipartBody.Part.createFormData("file", file.name, body)
                    val kind = "chat_voice".toRequestBody("text/plain".toMediaType())
                    val uploaded = api.uploadMedia(part, kind).data
                    val resolved = MediaUrl.resolve(uploaded.url) ?: uploaded.url.orEmpty()
                    ExternalImageUrlPolicy.httpsUrl(resolved)
                }.getOrNull()
                file.delete()
                if (uploadedUrl.isNullOrBlank()) {
                    UgbTip.show(binding.root, R.string.chat_voice_no_url)
                    return@launch
                }
                sendEncoded(CsMediaContent.encodeVoice(uploadedUrl, sec))
                UgbTip.show(binding.root, R.string.chat_voice_sent)
            } finally {
                mediaBusy = false
            }
        }
    }

    private fun appendRemote(item: CsMessageItem, animate: Boolean) {
        if (item.id.isNotBlank() && !renderedIds.add(item.id)) return
        item.id.toLongOrNull()?.let { lastServerMessageId = maxOf(lastServerMessageId, it) }
        val mine = item.role == "user"
        val ui = CsUiMessage(
            id = item.id.ifBlank { "${if (mine) "u" else "a"}_${messages.size}" },
            mine = mine,
            content = item.content,
            payload = CsMediaContent.parse(item.content),
        )
        messages.add(ui)
        val index = messages.lastIndex
        adapter.notifyItemInserted(index)
        binding.messageList.post {
            scrollToBottom(smooth = animate)
            if (animate && !mine) {
                binding.messageList.findViewHolderForAdapterPosition(index)
                    ?.itemView?.findViewById<View>(R.id.outgoingBubble)
                    ?.let { UgbMotion.enterChatBubble(it) }
            }
        }
    }

    private fun appendAgentText(text: String, animate: Boolean) {
        appendRemote(
            CsMessageItem(id = "local_a_${System.currentTimeMillis()}", role = "agent", content = text),
            animate,
        )
    }

    private fun applyOnline(online: Boolean) {
        // AI stream assistant is always the primary front-line; keep a live cue.
        binding.onlineStatus.setText(R.string.cs_ai_online)
        binding.onlineDot.setBackgroundResource(R.drawable.bg_cs_online_dot)
        binding.onlineStatus.alpha = if (online) 1f else 0.85f
    }

    private fun localFallbackReply(userText: String): String = when {
        userText.startsWith("[cs:image]") ->
            "已收到您的图片。当前网络异常，稍后会同步至客服。"
        userText.startsWith("[cs:voice:") ->
            "已收到您的语音。当前网络异常，稍后会同步至客服。"
        userText.contains("充值") || userText.contains("到账") || userText.contains("订单") ->
            "已收到您的充值反馈。网络恢复后会同步至客服工单。"
        userText.contains("账号") || userText.contains("登录") || userText.contains("换绑") ->
            "账号问题已记录。网络恢复后会同步至客服。"
        userText.contains("举报") || userText.contains("投诉") ->
            "举报信息已暂存。网络恢复后会提交工单。"
        else ->
            "已收到您的消息。当前网络异常，稍后会自动同步至客服队列。"
    }

    private fun isNearBottom(): Boolean {
        if (messages.isEmpty()) return true
        val lm = binding.messageList.layoutManager as? LinearLayoutManager ?: return true
        return lm.findLastVisibleItemPosition() >= messages.lastIndex - 1
    }

    private fun scrollToBottomIfNeeded(smooth: Boolean) {
        if (isNearBottom()) scrollToBottom(smooth) else updateScrollFab()
    }

    private fun scrollToBottom(smooth: Boolean) {
        if (messages.isEmpty()) return
        val last = messages.lastIndex
        if (smooth) binding.messageList.smoothScrollToPosition(last)
        else binding.messageList.scrollToPosition(last)
        binding.scrollToBottomButton.isVisible = false
    }

    private fun updateScrollFab() {
        val lm = binding.messageList.layoutManager as? LinearLayoutManager ?: return
        val lastVisible = lm.findLastVisibleItemPosition()
        binding.scrollToBottomButton.isVisible =
            messages.isNotEmpty() && lastVisible < messages.lastIndex - 1
    }

    private fun playVoice(msg: CsUiMessage, wave: VoiceWaveView) {
        val payload = msg.payload as? CsMediaContent.Payload.Voice ?: return
        if (playingVoiceId == msg.id) {
            stopVoicePlayback()
            adapter.notifyDataSetChanged()
            return
        }
        stopVoicePlayback()
        playingVoiceId = msg.id
        adapter.notifyDataSetChanged()
        val token = playbackToken.next()
        lifecycleScope.launch {
            runCatching {
                val file = ge.mo.lin.common.media.PrivateAudioDownload.fetch(
                    applicationContext,
                    payload.url,
                )
                if (!playbackToken.isCurrent(token) || playingVoiceId != msg.id) {
                    file.delete()
                    return@launch
                }
                // 上一次的播放器必须在这里释放：只靠 playVoice 开头的 stop 会漏掉并发的旧请求
                releaseVoicePlayer()
                voicePlayer = MediaPlayer().apply {
                    setDataSource(file.absolutePath)
                    setOnPreparedListener { start() }
                    setOnCompletionListener {
                        file.delete()
                        stopVoicePlayback()
                        adapter.notifyDataSetChanged()
                    }
                    setOnErrorListener { _, _, _ ->
                        file.delete()
                        stopVoicePlayback()
                        adapter.notifyDataSetChanged()
                        true
                    }
                    prepareAsync()
                }
            }.onFailure {
                stopVoicePlayback()
                adapter.notifyDataSetChanged()
                UgbTip.show(this@CustomerServiceActivity, R.string.chat_voice_play_fail)
            }
        }
    }

    private fun stopVoicePlayback() {
        playbackToken.invalidate()
        releaseVoicePlayer()
        playingVoiceId = null
    }

    /** 只释放播放器：不动作废在途请求（新请求自己在 fetch 返回后调用）。 */
    private fun releaseVoicePlayer() {
        runCatching { voicePlayer?.stop() }
        runCatching { voicePlayer?.release() }
        voicePlayer = null
    }

    private fun hideKeyboard() {
        val imm = getSystemService(INPUT_METHOD_SERVICE) as InputMethodManager
        imm.hideSoftInputFromWindow(binding.messageInput.windowToken, 0)
    }

    private fun copyUriToCache(uri: android.net.Uri, name: String): File {
        val out = File(cacheDir, name)
        contentResolver.openInputStream(uri)?.use { input ->
            out.outputStream().use { output -> input.copyTo(output) }
        } ?: error("无法读取图片")
        return out
    }

    private fun dp(value: Int): Int = (value * resources.displayMetrics.density).toInt()

    private class CsMessageAdapter(
        private val messages: List<CsUiMessage>,
        private val skyPalette: () -> OutgoingBubbleDrawable.Palette,
        private val myAvatarUrl: () -> String,
        private val onImageClick: (String) -> Unit,
        private val onVoiceClick: (CsUiMessage, VoiceWaveView) -> Unit,
        private val isPlaying: (String) -> Boolean,
    ) : RecyclerView.Adapter<CsMessageAdapter.Holder>() {

        override fun getItemViewType(position: Int) = if (messages[position].mine) 1 else 0

        override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): Holder {
            val layout = if (viewType == 1) R.layout.item_cs_chat_mine else R.layout.item_cs_chat_peer
            val view = LayoutInflater.from(parent.context).inflate(layout, parent, false)
            return Holder(
                view,
                mine = viewType == 1,
                skyPalette,
                myAvatarUrl,
                onImageClick,
                onVoiceClick,
                isPlaying,
            )
        }

        override fun onBindViewHolder(holder: Holder, position: Int) {
            holder.bind(messages[position])
        }

        override fun onBindViewHolder(holder: Holder, position: Int, payloads: MutableList<Any>) {
            if (payloads.contains(PAYLOAD_STREAM)) {
                holder.bindStreamText(messages[position])
            } else {
                super.onBindViewHolder(holder, position, payloads)
            }
        }

        override fun getItemCount() = messages.size

        class Holder(
            view: View,
            private val mine: Boolean,
            skyPalette: () -> OutgoingBubbleDrawable.Palette,
            private val myAvatarUrl: () -> String,
            private val onImageClick: (String) -> Unit,
            private val onVoiceClick: (CsUiMessage, VoiceWaveView) -> Unit,
            private val isPlaying: (String) -> Boolean,
        ) : RecyclerView.ViewHolder(view) {
            private val text: TextView = view.findViewById(R.id.messageText)
            private val image: ImageView = view.findViewById(R.id.messageImage)
            private val voiceBubble: View = view.findViewById(R.id.voiceBubble)
            private val voiceWave: VoiceWaveView = view.findViewById(R.id.voiceWave)
            private val voiceDuration: TextView = view.findViewById(R.id.voiceDuration)
            private val avatar: ImageView = view.findViewById(R.id.avatar)
            private val bubble: OutgoingMessageLayout = view.findViewById(R.id.outgoingBubble)
            private val bg = OutgoingBubbleDrawable(
                view.context,
                incoming = !mine,
                palette = if (mine) skyPalette() else null,
            )
            private var boundAvatarKey: String? = null

            init {
                bubble.background = bg
                text.textDirection = View.TEXT_DIRECTION_LTR
                text.textAlignment = View.TEXT_ALIGNMENT_VIEW_START
                voiceWave.setWaveColor(if (mine) 0xFFFFFFFF.toInt() else 0xFF0EA5E9.toInt())
                CircularAvatar.force(avatar)
                if (!mine) {
                    // Fixed CS preset portrait.
                    avatar.setImageResource(R.drawable.ugb_cs_agent_avatar)
                    boundAvatarKey = "cs_agent"
                }
                RoundedImages.clip(image, 12f)
            }

            private fun bindAvatar() {
                if (!mine) {
                    if (boundAvatarKey != "cs_agent") {
                        CircularAvatar.force(avatar)
                        avatar.setImageResource(R.drawable.ugb_cs_agent_avatar)
                        boundAvatarKey = "cs_agent"
                    }
                    return
                }
                val url = myAvatarUrl()
                if (boundAvatarKey == url && url.isNotBlank()) return
                boundAvatarKey = url
                CircularAvatar.load(avatar, url.ifBlank { null })
            }

            fun bindStreamText(item: CsUiMessage) {
                bindAvatar()
                image.isVisible = false
                voiceBubble.isVisible = false
                text.isVisible = true
                bubble.isVisible = true
                bubble.background = bg
                text.text = item.displayText
                    ?: (item.payload as? CsMediaContent.Payload.Text)?.text.orEmpty()
            }

            fun bind(item: CsUiMessage) {
                bindAvatar()
                when (val payload = item.payload) {
                    is CsMediaContent.Payload.Text -> {
                        image.isVisible = false
                        voiceBubble.isVisible = false
                        text.isVisible = true
                        text.text = item.displayText ?: payload.text
                        bubble.isVisible = true
                        bubble.background = bg
                    }
                    is CsMediaContent.Payload.Image -> {
                        voiceBubble.isVisible = false
                        text.isVisible = false
                        bubble.isVisible = false
                        image.isVisible = true
                        val safeUrl = ExternalImageUrlPolicy.httpsUrl(payload.url)
                        if (safeUrl == null) {
                            image.setImageResource(R.drawable.bg_chat_image_placeholder)
                            image.setOnClickListener(null)
                        } else {
                            image.load(safeUrl) {
                                crossfade(true)
                                placeholder(R.drawable.bg_chat_image_placeholder)
                                error(R.drawable.bg_chat_image_placeholder)
                            }
                            image.setOnClickListener { onImageClick(safeUrl) }
                        }
                    }
                    is CsMediaContent.Payload.Voice -> {
                        image.isVisible = false
                        text.isVisible = false
                        bubble.isVisible = true
                        bubble.background = bg
                        voiceBubble.isVisible = true
                        voiceDuration.text = "${payload.sec}″"
                        voiceWave.setPlaying(isPlaying(item.id))
                        voiceBubble.setOnClickListener { onVoiceClick(item, voiceWave) }
                    }
                }
            }
        }
    }

    private data class CsUiMessage(
        val id: String,
        val mine: Boolean,
        val content: String,
        val payload: CsMediaContent.Payload,
        val streaming: Boolean = false,
        val displayText: CharSequence? = null,
    )

    companion object {
        private const val PAYLOAD_STREAM = "cs_stream"
        private const val MAX_INPUT_CHARS = 1800
        private const val CS_AGENT_SYNC_INTERVAL_MS = 3_500L

        fun intent(context: Context) =
            android.content.Intent(context, CustomerServiceActivity::class.java)
    }
}
