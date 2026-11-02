package ge.mo.lin.common.network

/**
 * Minimal token source used by the auth interceptor and the 401 refresh
 * authenticator. SessionStore (MMKV) is the production implementation; unit
 * tests provide in-memory fakes.
 */
interface TokenStore {
    var accessToken: String
    var refreshToken: String

    fun clear()

    fun snapshot(): TokenSnapshot = synchronized(this) {
        TokenSnapshot(accessToken, refreshToken)
    }

    fun replaceIfCurrent(expected: TokenSnapshot, tokens: TokenPair): Boolean = synchronized(this) {
        if (snapshot() != expected) return false
        accessToken = tokens.accessToken
        refreshToken = tokens.refreshToken
        true
    }

    fun clearIfCurrent(expected: TokenSnapshot): Boolean = synchronized(this) {
        if (snapshot() != expected) return false
        clear()
        true
    }

    /** Production persists this with the tokens so an ambiguous refresh survives process restart. */
    fun refreshRequestId(expected: TokenSnapshot, nowMs: Long, create: () -> String): String? =
        synchronized(this) { if (snapshot() == expected) create() else null }
}

/** Generation changes on login/logout, never on an access-token rotation. */
data class TokenSnapshot(val accessToken: String, val refreshToken: String, val generation: Long = 0) {
    override fun toString() = "TokenSnapshot(generation=$generation)"
}
