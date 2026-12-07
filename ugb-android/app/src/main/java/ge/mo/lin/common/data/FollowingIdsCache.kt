package ge.mo.lin.common.data

/**
 * 会话列表每次刷新都会触发「非关注自动静音」，历史实现在回调里每次都拉 myFollowing()。
 * 这里做 TTL 缓存：同一批回调在有效期内复用结果，避免一次刷新打一串 /following。
 */
class FollowingIdsCache(
    private val ttlMs: Long = 60_000L,
    private val clock: () -> Long = System::currentTimeMillis,
) {
    private var ids: Set<String>? = null
    private var fetchedAt = 0L

    /** @return 未过期时返回缓存；否则 null（调用方需要重新拉取）。 */
    fun cached(): Set<String>? {
        val current = ids ?: return null
        if (clock() - fetchedAt > ttlMs) return null
        return current
    }

    fun store(value: Set<String>) {
        ids = value
        fetchedAt = clock()
    }

    fun clear() {
        ids = null
        fetchedAt = 0L
    }
}
