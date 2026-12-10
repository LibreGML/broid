package ge.mo.lin.common.presence

import androidx.annotation.MainThread
import ge.mo.lin.common.config.ApiConfig
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.network.SessionEvents
import ge.mo.lin.common.network.TokenSnapshot
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.channelFlow
import kotlinx.coroutines.launch
import kotlinx.serialization.json.Json
import okhttp3.Request
import okhttp3.Response
import okhttp3.WebSocket
import okhttp3.WebSocketListener
import kotlin.random.Random

/** One foreground connection for the signed-in account and all visible presence surfaces. */
object PresenceClient {
    private const val MAX_WATCH_IDS = 64
    private const val WATCH_COALESCE_MS = 175L
    private const val SNAPSHOT_TIMEOUT_MS = 8_000L
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.Main.immediate)
    private val statuses = MutableStateFlow<Map<String, Boolean>>(emptyMap())
    private val watches = mutableMapOf<Any, Set<String>>()
    private var desired = emptySet<String>()
    private var subscription = PresenceSubscription()
    private var socket: WebSocket? = null
    private var open = false
    private var foreground = false
    private var generation: Long? = null
    private var signedOutGeneration: Long? = null
    private var retry: Job? = null
    private var nextRetryMs = 500L
    private var queuedWatch: Job? = null
    private var snapshotTimeout: Job? = null

    init {
        scope.launch { SessionEvents.expired.collect { onSessionChanged() } }
    }

    @MainThread
    fun setForeground(value: Boolean) {
        foreground = value
        onSessionChanged()
    }

    @MainThread
    fun onSessionChanged() {
        val current = NetworkModule.sessions.snapshot().generation
        val next = current.takeIf { foreground && it != signedOutGeneration && NetworkModule.sessions.hasSession }
        if (next == generation) return
        stopConnection()
        generation = next
        nextRetryMs = 500L
        if (next != null) connect(next)
    }

    @MainThread
    fun leaveNow() {
        signedOutGeneration = NetworkModule.sessions.snapshot().generation
        onSessionChanged()
    }

    fun observe(ids: Flow<Set<String>>): Flow<Map<String, Boolean>> = channelFlow {
        val key = Any()
        launch(Dispatchers.Main.immediate) {
            try {
                ids.collect { updateWatch(key, it) }
            } finally {
                updateWatch(key, emptySet())
            }
        }
        statuses.collect { send(it) }
    }

    private fun updateWatch(key: Any, ids: Set<String>) {
        if (ids.isEmpty()) watches.remove(key) else watches[key] = ids
        val next = watches.values.asSequence().flatten().filter(String::isNotBlank)
            .distinct().take(MAX_WATCH_IDS).toSet()
        if (desired == next) return
        desired = next
        subscription.retain(next + NetworkModule.sessions.userId)
        statuses.value = subscription.statuses
        if (open && queuedWatch?.isActive != true) {
            queuedWatch = scope.launch {
                delay(WATCH_COALESCE_MS)
                sendWatch()
            }
        }
    }

    private fun connect(expected: Long) {
        val session = NetworkModule.sessions.snapshot()
        if (!NetworkModule.sessions.hasSession || session.generation != expected) {
            onSessionChanged()
            return
        }
        val request = Request.Builder()
            .url(ApiConfig.baseUrl + "api/ugb/presence/stream")
            .tag(TokenSnapshot::class.java, session)
            .build()
        socket = NetworkModule.presenceHttp.newWebSocket(request, object : WebSocketListener() {
            override fun onOpen(webSocket: WebSocket, response: Response) {
                scope.launch {
                    if (!isCurrent(webSocket)) return@launch
                    open = true
                    sendWatch()
                }
            }

            override fun onMessage(webSocket: WebSocket, text: String) {
                val update = runCatching { Json.decodeFromString<PresenceUpdate>(text) }.getOrNull()
                scope.launch {
                    if (!isCurrent(webSocket)) return@launch
                    if (update == null) {
                        disconnected(webSocket)
                        return@launch
                    }
                    if (subscription.apply(update)) {
                        if (update.snapshot) {
                            snapshotTimeout?.cancel()
                            nextRetryMs = 500L
                        }
                        statuses.value = subscription.statuses
                    }
                }
            }

            override fun onClosing(webSocket: WebSocket, code: Int, reason: String) {
                scope.launch { disconnected(webSocket) }
            }

            override fun onFailure(webSocket: WebSocket, t: Throwable, response: Response?) {
                response?.body?.close()
                scope.launch { disconnected(webSocket) }
            }
        })
    }

    private fun isCurrent(candidate: WebSocket): Boolean {
        onSessionChanged()
        return socket === candidate
    }

    private fun sendWatch() {
        val current = socket ?: return
        if (!isCurrent(current) || !open) return
        val request = subscription.watch(desired, NetworkModule.sessions.userId)
        if (!current.send(Json.encodeToString(request))) {
            disconnected(current)
            return
        }
        snapshotTimeout?.cancel()
        snapshotTimeout = scope.launch {
            delay(SNAPSHOT_TIMEOUT_MS)
            disconnected(current)
        }
    }

    private fun disconnected(candidate: WebSocket) {
        if (!isCurrent(candidate)) return
        val expected = generation ?: return
        stopConnection(gracefully = false)
        val waitMs = nextRetryMs + Random.nextLong(nextRetryMs / 3 + 1)
        nextRetryMs = (nextRetryMs * 2).coerceAtMost(10_000L)
        retry = scope.launch {
            delay(waitMs)
            if (generation == expected) connect(expected)
        }
    }

    private fun stopConnection(gracefully: Boolean = true) {
        retry?.cancel()
        queuedWatch?.cancel()
        snapshotTimeout?.cancel()
        val previous = socket
        socket = null
        open = false
        subscription = PresenceSubscription()
        statuses.value = emptyMap()
        if (previous != null) {
            if (gracefully && previous.close(1000, null)) {
                scope.launch {
                    delay(1_000L)
                    previous.cancel()
                }
            } else {
                previous.cancel()
            }
        }
    }
}
