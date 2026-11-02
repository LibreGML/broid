package ge.mo.lin.common.storage

import ge.mo.lin.common.network.TokenPair
import ge.mo.lin.common.network.TokenSnapshot
import kotlinx.serialization.Serializable

@Serializable
internal data class SessionRecord(
    val accessToken: String = "",
    val refreshToken: String = "",
    val userId: String = "",
    val nickname: String = "",
    val onboardingCompleted: Boolean = false,
    val generation: Long = 0,
    val refreshRequestId: String = "",
    val refreshRequestedAt: Long = 0,
) {
    fun snapshot() = TokenSnapshot(accessToken, refreshToken, generation)
}

/** Single record read/write and compare-and-replace share one lock across SessionStore instances. */
internal class AtomicSessionRecord(
    private val lock: Any,
    private val read: () -> SessionRecord,
    private val write: (SessionRecord) -> Unit,
) {
    fun get(): SessionRecord = synchronized(lock) { read() }

    fun update(transform: (SessionRecord) -> SessionRecord) = synchronized(lock) {
        write(transform(read()))
    }

    fun replace(expected: TokenSnapshot, pair: TokenPair): Boolean = synchronized(lock) {
        val current = read()
        if (current.snapshot() != expected) return false
        write(current.copy(accessToken = pair.accessToken, refreshToken = pair.refreshToken, refreshRequestId = "", refreshRequestedAt = 0))
        true
    }

    fun requestId(expected: TokenSnapshot, nowMs: Long, create: () -> String): String? = synchronized(lock) {
        val current = read()
        if (current.snapshot() != expected) return null
        if (current.refreshRequestId.isNotBlank() && nowMs - current.refreshRequestedAt in 0 until 60_000L) {
            return current.refreshRequestId
        }
        val id = create()
        write(current.copy(refreshRequestId = id, refreshRequestedAt = nowMs))
        id
    }

    fun clear(expected: TokenSnapshot? = null): Boolean = synchronized(lock) {
        val current = read()
        if (expected != null && current.snapshot() != expected) return false
        write(SessionRecord(generation = current.generation + 1))
        true
    }
}
