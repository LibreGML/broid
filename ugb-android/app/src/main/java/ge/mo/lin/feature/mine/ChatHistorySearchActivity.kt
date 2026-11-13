package ge.mo.lin.feature.mine

import android.app.Activity
import android.content.Intent
import android.graphics.Color
import android.graphics.Typeface
import android.graphics.drawable.GradientDrawable
import android.os.Bundle
import android.text.SpannableString
import android.text.Spanned
import android.text.style.BackgroundColorSpan
import android.text.style.ForegroundColorSpan
import android.text.style.StyleSpan
import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import android.view.inputmethod.EditorInfo
import android.widget.ImageView
import android.widget.LinearLayout
import android.widget.TextView
import androidx.core.graphics.ColorUtils
import androidx.core.graphics.drawable.DrawableCompat
import androidx.core.view.isVisible
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.widget.doAfterTextChanged
import androidx.lifecycle.lifecycleScope
import androidx.recyclerview.widget.LinearLayoutManager
import androidx.recyclerview.widget.RecyclerView
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.ChatMessage
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.prefs.ChatThemePalette
import ge.mo.lin.common.prefs.ChatThemeUi
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.databinding.ActivityChatHistorySearchBinding
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import org.json.JSONObject
import java.time.Instant
import java.time.LocalDate
import java.time.ZoneId
import java.time.format.DateTimeFormatter
import java.util.Locale

/**
 * 会话内聊天记录搜索（MD3）。
 * 点击结果回传 messageId，由 [ChatActivity.focusMessage] 翻历史并滚到气泡高亮——对齐微信/QQ/Telegram。
 */
class ChatHistorySearchActivity : BaseActivity<ActivityChatHistorySearchBinding>() {
    override val fitsSystemWindowInsets = false

    private val api = NetworkModule.api
    private val conversationId: String by lazy {
        intent.getStringExtra(EXTRA_CONVERSATION_ID).orEmpty()
    }
    private val peerId: String by lazy { intent.getStringExtra(EXTRA_PEER_ID).orEmpty() }
    private val peerName: String by lazy {
        intent.getStringExtra(EXTRA_TITLE)?.trim().orEmpty()
    }
    private val myUserId: String by lazy { NetworkModule.sessions.userId.trim() }
    private val theme: ChatThemePalette get() = ChatThemePalette.current()

    private val all = mutableListOf<ChatMessage>()
    private val adapter = ResultAdapter(
        queryProvider = { binding.searchInput.text?.toString().orEmpty() },
        nameResolver = ::displayNameFor,
        themeProvider = { theme },
        onClick = ::openMessage,
    )
    private var searchJob: Job? = null

    override fun inflateBinding(inflater: LayoutInflater) =
        ActivityChatHistorySearchBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        window.navigationBarColor = Color.TRANSPARENT
        window.statusBarColor = Color.TRANSPARENT
        if (android.os.Build.VERSION.SDK_INT >= android.os.Build.VERSION_CODES.Q) {
            window.isNavigationBarContrastEnforced = false
            window.isStatusBarContrastEnforced = false
        }
        applyThemeChrome()
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { _, insets ->
            val bars = insets.getInsets(
                WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout(),
            )
            val ime = insets.getInsets(WindowInsetsCompat.Type.ime())
            binding.statusBarSpace.layoutParams =
                binding.statusBarSpace.layoutParams.also { it.height = bars.top }
            binding.statusBarSpace.requestLayout()
            val bottom = maxOf(bars.bottom, ime.bottom)
            binding.resultList.setPadding(
                binding.resultList.paddingLeft,
                binding.resultList.paddingTop,
                binding.resultList.paddingRight,
                bottom + (16 * resources.displayMetrics.density).toInt(),
            )
            binding.resultList.clipToPadding = false
            insets
        }
        ViewCompat.requestApplyInsets(binding.root)

        binding.backButton.setOnClickListener { finish() }
        binding.clearButton.setOnClickListener {
            binding.searchInput.setText("")
            binding.searchInput.requestFocus()
        }
        binding.resultList.layoutManager = LinearLayoutManager(this)
        binding.resultList.adapter = adapter
        binding.searchInput.setOnEditorActionListener { _, actionId, _ ->
            if (actionId == EditorInfo.IME_ACTION_SEARCH) {
                applyFilter(binding.searchInput.text?.toString().orEmpty())
                hideIme()
                true
            } else {
                false
            }
        }
        binding.searchInput.doAfterTextChanged { text ->
            val value = text?.toString().orEmpty()
            binding.clearButton.isVisible = value.isNotBlank()
            searchJob?.cancel()
            searchJob = lifecycleScope.launch {
                delay(220)
                applyFilter(value)
            }
        }
        showIdleState()
        binding.searchInput.post {
            binding.searchInput.requestFocus()
            val imm = getSystemService(android.content.Context.INPUT_METHOD_SERVICE)
                as? android.view.inputmethod.InputMethodManager
            imm?.showSoftInput(binding.searchInput, android.view.inputmethod.InputMethodManager.SHOW_IMPLICIT)
            ChatThemeUi.applyEditorChrome(binding.searchInput, theme)
        }
        loadMessages()
    }

    override fun onResume() {
        super.onResume()
        applyThemeChrome()
        ChatThemeUi.applyEditorChrome(binding.searchInput, theme)
    }

    private fun applyThemeChrome() {
        val t = theme
        binding.searchRoot.setBackgroundColor(t.pageBg)
        binding.headerBlock.setBackgroundColor(t.pageBg)
        binding.searchField.background = GradientDrawable().apply {
            setColor(ColorUtils.blendARGB(t.soft, Color.WHITE, 0.35f))
            cornerRadius = 28f * resources.displayMetrics.density
        }
        binding.searchInput.setTextColor(t.ink)
        binding.searchInput.setHintTextColor(ColorUtils.setAlphaComponent(t.ink, 0x66))
        binding.resultMeta.setTextColor(ColorUtils.setAlphaComponent(t.ink, 0x99))
        binding.emptyTitle.setTextColor(t.ink)
        binding.emptyText.setTextColor(ColorUtils.setAlphaComponent(t.ink, 0x99))
        tintImage(binding.searchIcon, ColorUtils.setAlphaComponent(t.accent, 0xCC))
        tintImage(binding.clearButton, ColorUtils.setAlphaComponent(t.ink, 0x88))
        tintImage(binding.emptyIcon, ColorUtils.setAlphaComponent(t.accent, 0x88))
        binding.backButton.imageTintList =
            android.content.res.ColorStateList.valueOf(t.ink)
    }

    private fun tintImage(view: ImageView, color: Int) {
        val src = view.drawable?.mutate() ?: return
        DrawableCompat.setTint(src, color)
        view.setImageDrawable(src)
    }

    private fun hideIme() {
        val imm = getSystemService(android.content.Context.INPUT_METHOD_SERVICE)
            as? android.view.inputmethod.InputMethodManager
        imm?.hideSoftInputFromWindow(binding.searchInput.windowToken, 0)
    }

    private fun loadMessages() {
        if (conversationId.isBlank()) return
        lifecycleScope.launch {
            runCatching {
                val collected = LinkedHashMap<String, ChatMessage>()
                var before: String? = null
                var pages = 0
                while (pages < 20) {
                    pages++
                    val page = api.chatMessages(conversationId, beforeId = before, limit = 50).data
                    if (page.items.isEmpty()) break
                    var added = 0
                    for (msg in page.items) {
                        val key = msg.id.ifBlank { msg.clientMessageId }.ifBlank {
                            "${msg.senderId}|${msg.createdAt}|${msg.content}"
                        }
                        if (collected.putIfAbsent(key, msg) == null) added++
                    }
                    val oldestId = page.items.minByOrNull { it.id.toLongOrNull() ?: Long.MAX_VALUE }?.id
                    if (!page.hasMore || oldestId.isNullOrBlank() || oldestId == before || added == 0) break
                    before = oldestId
                }
                collected.values.toList()
            }.onSuccess { list ->
                all.clear()
                all.addAll(list)
                applyFilter(binding.searchInput.text?.toString().orEmpty())
            }.onFailure {
                UgbTip.error(this@ChatHistorySearchActivity, ApiErrorMapper.message(it))
            }
        }
    }

    private fun applyFilter(raw: String) {
        val q = raw.trim()
        if (q.isEmpty()) {
            adapter.submit(emptyList())
            binding.resultMeta.isVisible = false
            showIdleState()
            return
        }
        val matched = all
            .filter { isSearchableTextMessage(it) }
            .filter { searchableText(it).contains(q, ignoreCase = true) }
            .distinctBy { it.id.ifBlank { "${it.createdAt}|${it.content}|${it.senderId}" } }
            .sortedByDescending { it.createdAt.orEmpty() }
        adapter.submit(matched)
        if (matched.isEmpty()) {
            binding.resultMeta.isVisible = false
            showEmptyState()
        } else {
            binding.emptyState.isVisible = false
            binding.resultMeta.isVisible = true
            binding.resultMeta.text = getString(R.string.chat_search_result_count, matched.size)
        }
    }

    private fun showIdleState() {
        binding.emptyState.isVisible = true
        binding.emptyTitle.setText(R.string.chat_search_idle_title)
        binding.emptyText.setText(R.string.chat_search_idle_hint)
    }

    private fun showEmptyState() {
        binding.emptyState.isVisible = true
        binding.emptyTitle.setText(R.string.chat_search_empty_title)
        binding.emptyText.setText(R.string.chat_search_empty_hint)
    }

    private fun displayNameFor(msg: ChatMessage): String {
        val sender = msg.senderId.trim()
        return when {
            sender.isNotBlank() && myUserId.isNotBlank() && sender == myUserId ->
                getString(R.string.chat_search_sender_me)
            peerId.isNotBlank() && sender == peerId && peerName.isNotBlank() -> peerName
            peerId.isNotBlank() && sender == peerId -> getString(R.string.chat_search_sender_peer)
            sender.isNotBlank() -> getString(R.string.chat_search_sender_user, sender)
            else -> getString(R.string.chat_search_sender_peer)
        }
    }

    private fun isSearchableTextMessage(msg: ChatMessage): Boolean {
        val type = msg.type.trim().uppercase()
        if (type in EXCLUDED_SEARCH_TYPES) return false
        val raw = msg.content.trim()
        if (raw.startsWith("[图片]") || raw.startsWith("[语音]") || raw.startsWith("[视频]")) return false
        if (raw.contains("chat_image/", ignoreCase = true) ||
            raw.contains("chat_video/", ignoreCase = true) ||
            raw.contains("chat_voice/", ignoreCase = true)
        ) {
            return false
        }
        return searchableText(msg).isNotBlank()
    }

    private fun openMessage(message: ChatMessage) {
        val messageId = message.id.trim()
        if (messageId.isBlank()) {
            UgbTip.error(this, getString(R.string.chat_search_jump_missing))
            return
        }
        setResult(
            Activity.RESULT_OK,
            Intent()
                .putExtra(EXTRA_MESSAGE_ID, messageId)
                .putExtra(EXTRA_CONVERSATION_ID, conversationId)
                .putExtra(EXTRA_QUERY, binding.searchInput.text?.toString()?.trim().orEmpty()),
        )
        finish()
    }

    private class ResultAdapter(
        private val queryProvider: () -> String,
        private val nameResolver: (ChatMessage) -> String,
        private val themeProvider: () -> ChatThemePalette,
        private val onClick: (ChatMessage) -> Unit,
    ) : RecyclerView.Adapter<ResultAdapter.Holder>() {
        private val items = mutableListOf<ChatMessage>()

        class Holder(view: View) : RecyclerView.ViewHolder(view) {
            val card: LinearLayout = view.findViewById(R.id.resultCard)
            val avatar: TextView = view.findViewById(R.id.avatarBadge)
            val sender: TextView = view.findViewById(R.id.senderName)
            val time: TextView = view.findViewById(R.id.timeText)
            val content: TextView = view.findViewById(R.id.contentText)
        }

        fun submit(list: List<ChatMessage>) {
            items.clear()
            items.addAll(list)
            notifyDataSetChanged()
        }

        override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): Holder {
            val view = LayoutInflater.from(parent.context)
                .inflate(R.layout.item_chat_history_search, parent, false)
            return Holder(view)
        }

        override fun onBindViewHolder(holder: Holder, position: Int) {
            val msg = items[position]
            val theme = themeProvider()
            val density = holder.itemView.resources.displayMetrics.density
            val name = nameResolver(msg)
            holder.sender.text = name
            holder.sender.setTextColor(theme.ink)
            holder.time.text = formatSearchTime(holder.itemView, msg.createdAt)
            holder.time.setTextColor(ColorUtils.setAlphaComponent(theme.ink, 0x99))
            holder.content.setTextColor(ColorUtils.blendARGB(theme.ink, Color.WHITE, 0.08f))
            holder.content.text = highlightQuery(
                text = searchablePreview(msg),
                query = queryProvider(),
                accent = theme.accent,
            )
            holder.avatar.text = name.firstOrNull()?.toString() ?: "·"
            holder.avatar.background = GradientDrawable().apply {
                shape = GradientDrawable.OVAL
                setColor(theme.accent)
            }
            holder.avatar.setTextColor(Color.WHITE)
            val cardBg = GradientDrawable().apply {
                setColor(Color.WHITE)
                cornerRadius = 16f * density
                setStroke(
                    (1f * density).toInt().coerceAtLeast(1),
                    ColorUtils.setAlphaComponent(theme.border, 0xAA),
                )
            }
            holder.card.background = android.graphics.drawable.RippleDrawable(
                android.content.res.ColorStateList.valueOf(
                    ColorUtils.setAlphaComponent(theme.accent, 0x33),
                ),
                cardBg,
                GradientDrawable().apply {
                    setColor(Color.WHITE)
                    cornerRadius = 16f * density
                },
            )
            holder.itemView.setOnClickListener { onClick(msg) }
        }

        override fun getItemCount(): Int = items.size
    }

    companion object {
        const val EXTRA_CONVERSATION_ID = "conversation_id"
        const val EXTRA_TITLE = "title"
        const val EXTRA_PEER_ID = "peer_id"
        const val EXTRA_MESSAGE_ID = "message_id"
        const val EXTRA_QUERY = "query"

        private val EXCLUDED_SEARCH_TYPES = setOf(
            "IMAGE", "AUDIO", "VOICE", "SOUND", "VIDEO", "FILE",
        )

        private val TIME_HM: DateTimeFormatter = DateTimeFormatter.ofPattern("HH:mm")
        private val TIME_MD_HM: DateTimeFormatter = DateTimeFormatter.ofPattern("M月d日 HH:mm")
        private val TIME_YMD_HM: DateTimeFormatter = DateTimeFormatter.ofPattern("yyyy-MM-dd HH:mm")

        fun searchableText(msg: ChatMessage): String {
            val content = msg.content.trim()
            if (content.isNotBlank() &&
                !content.startsWith("[图片]") &&
                !content.startsWith("[语音]") &&
                !content.contains("://")
            ) {
                return content
            }
            val json = msg.contentJson.trim()
            if (json.isBlank()) return ""
            return runCatching {
                val obj = JSONObject(json)
                sequenceOf("text", "content", "desc")
                    .mapNotNull { key -> obj.optString(key).trim().takeIf { it.isNotBlank() } }
                    .firstOrNull()
                    .orEmpty()
            }.getOrDefault("")
                .let { text ->
                    when {
                        text.startsWith("[图片]") || text.startsWith("[语音]") -> ""
                        text.contains("://") -> ""
                        else -> text
                    }
                }
        }

        fun searchablePreview(msg: ChatMessage): String {
            val text = searchableText(msg)
            val raw = text.ifBlank {
                val content = msg.content.trim()
                if (content.isNotBlank() && !content.contains("://")) content else "[消息]"
            }
            // 表格降级为一行摘要，避免搜索列表高度爆炸
            return if (ChatLimitedMarkdown.looksLike(raw) &&
                ChatLimitedMarkdown.tableBlocks(raw).isNotEmpty()
            ) {
                ChatLimitedMarkdown.flattenForPreview(raw).toString()
            } else {
                raw
            }
        }

        fun highlightQuery(text: String, query: String, accent: Int): CharSequence {
            val q = query.trim()
            if (q.isEmpty() || text.isEmpty()) return text
            val spanned = SpannableString(text)
            val lower = text.lowercase(Locale.getDefault())
            val needle = q.lowercase(Locale.getDefault())
            var start = 0
            val bg = ColorUtils.setAlphaComponent(accent, 0x33)
            while (true) {
                val index = lower.indexOf(needle, start)
                if (index < 0) break
                val end = index + needle.length
                spanned.setSpan(BackgroundColorSpan(bg), index, end, Spanned.SPAN_EXCLUSIVE_EXCLUSIVE)
                spanned.setSpan(ForegroundColorSpan(accent), index, end, Spanned.SPAN_EXCLUSIVE_EXCLUSIVE)
                spanned.setSpan(StyleSpan(Typeface.BOLD), index, end, Spanned.SPAN_EXCLUSIVE_EXCLUSIVE)
                start = end
            }
            return spanned
        }

        fun formatSearchTime(view: View, raw: String?): String {
            val value = raw?.trim().orEmpty()
            if (value.isBlank()) return ""
            val zone = ZoneId.systemDefault()
            val instant = parseInstant(value) ?: return value.take(16).replace('T', ' ')
            val date = instant.atZone(zone).toLocalDate()
            val time = instant.atZone(zone)
            val today = LocalDate.now(zone)
            val ctx = view.context
            return when (date) {
                today -> ctx.getString(R.string.chat_search_time_today, time.format(TIME_HM))
                today.minusDays(1) -> ctx.getString(R.string.chat_search_time_yesterday, time.format(TIME_HM))
                else -> {
                    if (date.year == today.year) time.format(TIME_MD_HM) else time.format(TIME_YMD_HM)
                }
            }
        }

        private fun parseInstant(raw: String): Instant? {
            runCatching { return Instant.parse(raw) }
            // 兼容 "2026-11-12 08:32:00" / "2026-11-12T08:32:00"
            val normalized = raw.trim().replace(' ', 'T')
            val withZone = when {
                normalized.endsWith("Z") -> normalized
                normalized.contains('+') || normalized.count { it == '-' } > 2 -> normalized
                else -> normalized + "Z"
            }
            return runCatching { Instant.parse(withZone) }.getOrNull()
                ?: runCatching {
                    val local = java.time.LocalDateTime.parse(
                        normalized.take(19),
                        DateTimeFormatter.ofPattern("yyyy-MM-dd'T'HH:mm:ss"),
                    )
                    local.atZone(ZoneId.systemDefault()).toInstant()
                }.getOrNull()
        }
    }
}
