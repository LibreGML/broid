package ge.mo.lin.feature.message

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import ge.mo.lin.common.data.ConversationRepository
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.ConversationItem
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

class MessageTabViewModel : ViewModel() {
    private val repository = ConversationRepository()

    private val mutableState = MutableStateFlow(MessageTabUiState())
    val state = mutableState.asStateFlow()

    private var loadJob: Job? = null
    private var loadGeneration = 0
    private var lastSuccessAtMs = 0L
    var initialLoadFinished = false
        private set

    /** 会话列表必须可反复刷新；底栏切回 / onResume 都要拉最新。 */
    fun load(force: Boolean = true) {
        if (!force && mutableState.value.items.isNotEmpty()) return
        if (!force && loadJob?.isActive == true) return
        // Coalesce TIM / poll / resume bursts: skip forced reload within 400ms of success.
        if (force && loadJob?.isActive != true) {
            val elapsed = android.os.SystemClock.uptimeMillis() - lastSuccessAtMs
            if (lastSuccessAtMs > 0L && elapsed in 0 until 400L && mutableState.value.items.isNotEmpty()) {
                return
            }
        }
        val generation = ++loadGeneration
        if (loadJob?.isActive == true) {
            loadJob?.cancel()
        }
        mutableState.update { it.copy(loading = true, error = null) }
        loadJob = viewModelScope.launch {
            runCatching { repository.conversations() }
                .onSuccess { list ->
                    if (generation != loadGeneration) return@onSuccess
                    initialLoadFinished = true
                    lastSuccessAtMs = android.os.SystemClock.uptimeMillis()
                    mutableState.update {
                        it.copy(loading = false, items = sortConversations(list.items), error = null)
                    }
                }
                .onFailure { throwable ->
                    if (generation != loadGeneration || throwable is kotlinx.coroutines.CancellationException) return@onFailure
                    initialLoadFinished = true
                    mutableState.update {
                        it.copy(loading = false, error = ApiErrorMapper.message(throwable))
                    }
                }
        }
    }

    fun retry() {
        load(force = true)
    }

    /**
     * 一键已读：先乐观清零本地未读，再请求服务端；失败则回滚并抛错给 UI。
     * @return 清零前的未读总数（用于 Toast 文案）
     */
    suspend fun markAllRead(): Int {
        val before = mutableState.value.items.sumOf { it.unreadCount.coerceAtLeast(0) }
        val snapshot = mutableState.value.items
        if (before > 0) {
            mutableState.update {
                it.copy(items = it.items.map { item -> item.copy(unreadCount = 0) })
            }
        }
        runCatching { repository.markAllRead() }
            .onSuccess {
                load(force = true)
            }
            .onFailure { err ->
                mutableState.update { it.copy(items = snapshot) }
                throw err
            }
        return before
    }

    /** 置顶 / 取消置顶：乐观改本地排序，再落库。 */
    suspend fun togglePin(conversationId: String) {
        val snapshot = mutableState.value.items
        val target = snapshot.firstOrNull { it.conversationId == conversationId } ?: return
        val nextPinned = !target.pinned
        mutableState.update {
            it.copy(
                items = sortConversations(
                    it.items.map { item ->
                        if (item.conversationId == conversationId) item.copy(pinned = nextPinned) else item
                    },
                ),
            )
        }
        runCatching { repository.setPinned(conversationId, nextPinned) }
            .onFailure { err ->
                mutableState.update { it.copy(items = snapshot) }
                throw err
            }
    }

    /** 标为未读：本地立刻出红角标；进入聊天后由 ChatActivity 清零。 */
    suspend fun markUnread(conversationId: String) {
        val snapshot = mutableState.value.items
        mutableState.update {
            it.copy(
                items = it.items.map { item ->
                    if (item.conversationId == conversationId && item.unreadCount < 1) {
                        item.copy(unreadCount = 1)
                    } else {
                        item
                    }
                },
            )
        }
        runCatching { repository.markUnread(conversationId) }
            .onFailure { err ->
                mutableState.update { it.copy(items = snapshot) }
                throw err
            }
    }

    /** 消息免打扰：乐观更新 muted，再 PATCH settings。 */
    suspend fun setMuted(conversationId: String, muted: Boolean) {
        val snapshot = mutableState.value.items
        mutableState.update {
            it.copy(
                items = it.items.map { item ->
                    if (item.conversationId == conversationId) item.copy(muted = muted) else item
                },
            )
        }
        runCatching { repository.setMuted(conversationId, muted) }
            .onFailure { err ->
                mutableState.update { it.copy(items = snapshot) }
                throw err
            }
    }

    /** 从列表软删除（隐藏）；历史消息保留，重新发起聊天会再现。 */
    suspend fun hideConversation(conversationId: String) {
        val snapshot = mutableState.value.items
        mutableState.update {
            it.copy(items = it.items.filterNot { item -> item.conversationId == conversationId })
        }
        runCatching { repository.hide(conversationId) }
            .onFailure { err ->
                mutableState.update { it.copy(items = snapshot) }
                throw err
            }
    }
}

/** 置顶优先，其余保持服务端 lastMessageAt 顺序。 */
private fun sortConversations(items: List<ConversationItem>): List<ConversationItem> {
    val pinned = items.filter { it.pinned }
    val normal = items.filterNot { it.pinned }
    return pinned + normal
}

data class MessageTabUiState(
    val loading: Boolean = false,
    val items: List<ConversationItem> = emptyList(),
    val error: String? = null,
)
