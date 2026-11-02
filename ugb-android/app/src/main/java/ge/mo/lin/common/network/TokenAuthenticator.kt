package ge.mo.lin.common.network

import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.runBlocking
import okhttp3.Authenticator
import okhttp3.Request
import okhttp3.Response
import okhttp3.Route
import retrofit2.HttpException
import java.util.UUID

class TokenAuthenticator(
    private val sessionStore: TokenStore,
    private val refreshToken: suspend (String) -> TokenPair?,
    private val onSessionExpired: (clearedGeneration: Long) -> Unit,
    private val refreshWithRequestId: (suspend (RefreshRequest) -> TokenPair?)? = null,
    private val nowMs: () -> Long = System::currentTimeMillis,
    private val createRequestId: () -> String = { UUID.randomUUID().toString() },
) : Authenticator {
    private val refreshLock = Any()
    private data class Pending(val snapshot: TokenSnapshot, val id: String, var retryAfter: Long = 0)
    private var pending: Pending? = null

    override fun authenticate(route: Route?, response: Response): Request? {
        if (responseCount(response) >= 2) return null
        synchronized(refreshLock) {
            val current = sessionStore.snapshot()
            val original = response.request.tag(TokenSnapshot::class.java)
            // A response from an old login must never clear or retry as a newer account.
            if (original != null && original.generation != current.generation) return null
            val failedToken = response.request.header("Authorization")?.removePrefix("Bearer ")
            if (current.accessToken.isNotBlank() && current.accessToken != failedToken) {
                return retry(response, current)
            }
            if (current.refreshToken.isBlank()) {
                if ((current.accessToken.isNotBlank() || failedToken != null) && sessionStore.clearIfCurrent(current)) {
                    onSessionExpired(current.generation + 1)
                }
                return null
            }
            val now = nowMs()
            // The persisted original timestamp owns the 60-second window, including after restart.
            val requestId = sessionStore.refreshRequestId(current, now, createRequestId) ?: return null
            val attempt = pending?.takeIf { it.snapshot == current && it.id == requestId }
                ?: Pending(current, requestId).also { pending = it }
            // Concurrent weak-network 401s share the transient outcome instead of hammering refresh.
            if (now < attempt.retryAfter) return null
            val refreshed = try {
                // Bound refresh to a single IO lane so OkHttp dispatcher threads are not starved.
                runBlocking(Dispatchers.IO.limitedParallelism(1)) {
                    refreshWithRequestId?.invoke(RefreshRequest(current.refreshToken, attempt.id))
                        ?: if (refreshWithRequestId == null) refreshToken(current.refreshToken) else null
                }
            } catch (error: Exception) {
                val invalid = error is HttpException && error.code() == 401
                if (invalid) {
                    pending = null
                    if (sessionStore.clearIfCurrent(current)) onSessionExpired(current.generation + 1)
                } else {
                    // Includes timeouts, IO failures, server outages and malformed responses.
                    // Preserve both tokens and the request ID to recover an ambiguous rotation.
                    attempt.retryAfter = nowMs() + 1_000L
                }
                return null
            }
            if (refreshed == null || refreshed.accessToken.isBlank() || refreshed.refreshToken.isBlank()) {
                attempt.retryAfter = nowMs() + 1_000L
                return null
            }
            if (!sessionStore.replaceIfCurrent(current, refreshed)) return null
            pending = null
            return retry(response, current.copy(accessToken = refreshed.accessToken, refreshToken = refreshed.refreshToken))
        }
    }

    private fun retry(response: Response, snapshot: TokenSnapshot): Request = response.request.newBuilder()
        .header("Authorization", "Bearer ${snapshot.accessToken}")
        .tag(TokenSnapshot::class.java, snapshot)
        .build()

    private fun responseCount(response: Response): Int = generateSequence(response) { it.priorResponse }.count()
}
