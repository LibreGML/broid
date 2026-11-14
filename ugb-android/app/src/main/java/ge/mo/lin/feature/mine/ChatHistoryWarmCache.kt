package ge.mo.lin.feature.mine

import ge.mo.lin.common.network.ChatMessage
import ge.mo.lin.common.network.NetworkModule
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.launch
import kotlinx.coroutines.withTimeoutOrNull

/**
 * Process-scoped warm cache for chat history so ChatActivity can paint immediately
 * after the user taps a conversation. Stale entries still paint; ChatActivity refreshes.
 */
object ChatHistoryWarmCache {
    private const val TTL_MS = 25_000L
    private const val MAX_ENTRIES = 24

    data class Entry(
        val conversationId: String,
        val items: List<ChatMessage>,
        val fetchedAt: Long,
    ) {
        fun isFresh(now: Long = System.currentTimeMillis()): Boolean = now - fetchedAt <= TTL_MS
    }

    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.IO)
    private val lock = Any()
    private val entries = LinkedHashMap<String, Entry>(16, 0.75f, true)
    private val inFlight = HashMap<String, Job>()

    fun prefetch(conversationId: String) {
        if (conversationId.isBlank()) return
        synchronized(lock) {
            val existing = entries[conversationId]
            if (existing != null && existing.isFresh()) return
            if (inFlight[conversationId]?.isActive == true) return
            inFlight[conversationId] = scope.launch {
                try {
                    val page = NetworkModule.api.chatMessages(conversationId).data
                    put(conversationId, page.items)
                } catch (_: Exception) {
                    // Warm miss is fine; ChatActivity loads normally.
                } finally {
                    synchronized(lock) { inFlight.remove(conversationId) }
                }
            }
        }
    }

    /** Non-destructive read for first paint. */
    fun peek(conversationId: String): Entry? {
        if (conversationId.isBlank()) return null
        synchronized(lock) { return entries[conversationId] }
    }

    /**
     * 点击会话时常与 prefetch 竞速：先 peek，若仍在飞则短暂等待，尽量首屏不空白。
     */
    suspend fun awaitWarm(conversationId: String, timeoutMs: Long = 480L): Entry? {
        if (conversationId.isBlank()) return null
        peek(conversationId)?.takeIf { it.items.isNotEmpty() }?.let { return it }
        val job = synchronized(lock) { inFlight[conversationId] } ?: return peek(conversationId)
        withTimeoutOrNull(timeoutMs) { job.join() }
        return peek(conversationId)
    }

    fun put(conversationId: String, items: List<ChatMessage>) {
        if (conversationId.isBlank()) return
        synchronized(lock) {
            entries[conversationId] = Entry(conversationId, items.toList(), System.currentTimeMillis())
            while (entries.size > MAX_ENTRIES) {
                val oldest = entries.keys.firstOrNull() ?: break
                entries.remove(oldest)
            }
        }
    }
}
