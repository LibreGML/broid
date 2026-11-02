package ge.mo.lin.feature.mine

import android.app.Activity
import android.content.Intent
import android.graphics.Color
import android.os.Bundle
import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import android.view.inputmethod.EditorInfo
import android.widget.TextView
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
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.databinding.ActivityChatHistorySearchBinding
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import org.json.JSONObject

/** 搜索会话聊天记录；点击结果回传 messageId，由聊天页定位到对应气泡。 */
class ChatHistorySearchActivity : BaseActivity<ActivityChatHistorySearchBinding>() {
    override val fitsSystemWindowInsets = false

    private val api = NetworkModule.api
    private val conversationId: String by lazy {
        intent.getStringExtra(EXTRA_CONVERSATION_ID).orEmpty()
    }
    private val all = mutableListOf<ChatMessage>()
    private val adapter = ResultAdapter { message -> openMessage(message) }
    private var searchJob: Job? = null

    override fun inflateBinding(inflater: LayoutInflater) = ActivityChatHistorySearchBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        window.navigationBarColor = Color.TRANSPARENT
        window.statusBarColor = Color.TRANSPARENT
        if (android.os.Build.VERSION.SDK_INT >= android.os.Build.VERSION_CODES.Q) {
            window.isNavigationBarContrastEnforced = false
            window.isStatusBarContrastEnforced = false
        }
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { _, insets ->
            val bars = insets.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout())
            val ime = insets.getInsets(WindowInsetsCompat.Type.ime())
            binding.statusBarSpace.layoutParams = binding.statusBarSpace.layoutParams.also { it.height = bars.top }
            binding.statusBarSpace.requestLayout()
            val bottom = maxOf(bars.bottom, ime.bottom)
            binding.resultList.setPadding(
                binding.resultList.paddingLeft,
                binding.resultList.paddingTop,
                binding.resultList.paddingRight,
                bottom + (12 * resources.displayMetrics.density).toInt(),
            )
            binding.resultList.clipToPadding = false
            insets
        }
        ViewCompat.requestApplyInsets(binding.root)
        binding.backButton.setOnClickListener { finish() }
        binding.resultList.layoutManager = LinearLayoutManager(this)
        binding.resultList.adapter = adapter
        binding.searchInput.setOnEditorActionListener { _, actionId, _ ->
            if (actionId == EditorInfo.IME_ACTION_SEARCH) {
                applyFilter(binding.searchInput.text?.toString().orEmpty())
                true
            } else {
                false
            }
        }
        binding.searchInput.doAfterTextChanged { text ->
            searchJob?.cancel()
            searchJob = lifecycleScope.launch {
                delay(220)
                applyFilter(text?.toString().orEmpty())
            }
        }
        binding.searchInput.post {
            binding.searchInput.requestFocus()
            val imm = getSystemService(android.content.Context.INPUT_METHOD_SERVICE)
                as? android.view.inputmethod.InputMethodManager
            imm?.showSoftInput(binding.searchInput, android.view.inputmethod.InputMethodManager.SHOW_IMPLICIT)
        }
        loadMessages()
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
            binding.emptyText.visibility = View.GONE
            return
        }
        val matched = all
            .filter { isSearchableTextMessage(it) }
            .filter { searchableText(it).contains(q, ignoreCase = true) }
            .distinctBy { it.id.ifBlank { "${it.createdAt}|${it.content}|${it.senderId}" } }
            .sortedByDescending { it.createdAt.orEmpty() }
        adapter.submit(matched)
        binding.emptyText.visibility = if (matched.isEmpty()) View.VISIBLE else View.GONE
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

    private fun searchableText(msg: ChatMessage): String {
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
                .putExtra(EXTRA_CONVERSATION_ID, conversationId),
        )
        finish()
    }

    private class ResultAdapter(
        private val onClick: (ChatMessage) -> Unit,
    ) : RecyclerView.Adapter<ResultAdapter.Holder>() {
        private val items = mutableListOf<ChatMessage>()

        class Holder(view: View) : RecyclerView.ViewHolder(view) {
            val sender: TextView = view.findViewById(R.id.senderName)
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
            val meta = listOfNotNull(
                msg.senderId.takeIf { it.isNotBlank() }?.let { "用户$it" },
                msg.createdAt?.take(16)?.replace('T', ' '),
            ).joinToString(" · ")
            holder.sender.text = meta.ifBlank { "消息" }
            holder.content.text = searchablePreview(msg)
            holder.itemView.setOnClickListener { onClick(msg) }
        }

        override fun getItemCount(): Int = items.size

        private fun searchablePreview(msg: ChatMessage): String {
            val content = msg.content.trim()
            if (content.isNotBlank() && !content.contains("://")) return content
            return runCatching {
                JSONObject(msg.contentJson).optString("text").trim()
            }.getOrDefault("").ifBlank { "[消息]" }
        }
    }

    companion object {
        const val EXTRA_CONVERSATION_ID = "conversation_id"
        const val EXTRA_TITLE = "title"
        const val EXTRA_MESSAGE_ID = "message_id"

        private val EXCLUDED_SEARCH_TYPES = setOf(
            "IMAGE", "AUDIO", "VOICE", "SOUND", "VIDEO", "FILE",
        )
    }
}
