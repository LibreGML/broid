package ge.mo.lin.common.presence

import android.os.SystemClock
import ge.mo.lin.common.config.ApiConfig
import ge.mo.lin.common.network.NetworkModule
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.delay
import kotlinx.coroutines.isActive
import kotlinx.coroutines.launch
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import java.util.concurrent.ExecutorService
import java.util.concurrent.Executors
import java.util.concurrent.RejectedExecutionException
import java.util.concurrent.TimeUnit
import java.util.concurrent.atomic.AtomicBoolean
import java.util.concurrent.atomic.AtomicInteger

/**
 * **仅前台 = 在线**：有 Activity RESUMED / ProcessLifecycle ON_RESUME 才心跳；
 * 退后台立刻 leave（OkHttp 直发，不依赖可被冻结的协程调度）。
 *
 * 心跳约 20s；服务端 TTL 约 45s（杀进程兜底）。观察端聊天页约 3s 轮询。
 */
object PresenceReporter {
    private const val INTERVAL_MS = 20_000L
    private const val MIN_BEAT_GAP_MS = 8_000L
    private val EMPTY_JSON = "{}".toRequestBody("application/json; charset=utf-8".toMediaType())

    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.IO)
    private val epoch = AtomicInteger(0)
    private val foreground = AtomicBoolean(false)

    private var loopJob: Job? = null
    private var lastBeatElapsed = 0L

    /** 独立线程发 leave，避免退后台后协程来不及跑、Redis 只能等 TTL。 */
    private val leaveExecutor: ExecutorService = Executors.newSingleThreadExecutor { r ->
        Thread(r, "ugb-presence-leave").apply { isDaemon = true }
    }

    fun isForegroundOnline(): Boolean = foreground.get()

    @Synchronized
    fun onForeground() {
        if (!NetworkModule.sessions.hasSession) return
        val becameFg = foreground.compareAndSet(false, true)
        if (!becameFg) {
            // 已在前台：只保证心跳循环，不强制狂打 heartbeat（避免页间跳转刷屏）
            ensureLoop()
            return
        }
        val gen = epoch.incrementAndGet()
        lastBeatElapsed = 0L
        beat(gen, force = true)
        ensureLoop()
    }

    @Synchronized
    fun onBackground() {
        val wasFg = foreground.compareAndSet(true, false)
        if (wasFg) {
            epoch.incrementAndGet()
            loopJob?.cancel()
            loopJob = null
        }
        // 无论本地是否已判定后台，都再发 leave：防止漏清 / 在途心跳又写回 Redis
        fireLeave()
    }

    /** 登出前主动离线（清 session 前调用）。 */
    fun leaveNow() {
        foreground.set(false)
        epoch.incrementAndGet()
        loopJob?.cancel()
        loopJob = null
        fireLeave()
    }

    private fun ensureLoop() {
        if (loopJob?.isActive == true) return
        loopJob = scope.launch {
            while (isActive) {
                delay(INTERVAL_MS)
                if (!NetworkModule.sessions.hasSession || !foreground.get()) break
                beat(gen = epoch.get(), force = false)
            }
        }
    }

    private fun fireLeave() {
        if (!NetworkModule.sessions.hasSession) return
        val token = NetworkModule.sessions.snapshot().accessToken
        if (token.isBlank()) return
        val url = ApiConfig.baseUrl.trimEnd('/') + "/api/ugb/presence/leave"
        try {
            leaveExecutor.execute {
                // 退后台后进程可能很快被挂起：用短超时 OkHttp 同步发出
                runCatching {
                    val client = NetworkModule.authorizedHttp.newBuilder()
                        .connectTimeout(2, TimeUnit.SECONDS)
                        .readTimeout(2, TimeUnit.SECONDS)
                        .writeTimeout(2, TimeUnit.SECONDS)
                        .callTimeout(3, TimeUnit.SECONDS)
                        .build()
                    val req = Request.Builder()
                        .url(url)
                        .post(EMPTY_JSON)
                        .header("Authorization", "Bearer $token")
                        .build()
                    client.newCall(req).execute().close()
                }
                // leave 期间若已回到前台：由新一代 onForeground 负责心跳，此处绝不 restore
            }
        } catch (_: RejectedExecutionException) {
            // executor 已关：尽量走协程兜底
            scope.launch {
                runCatching { NetworkModule.api.presenceLeave() }
            }
        }
    }

    private fun beat(gen: Int, force: Boolean) {
        if (!foreground.get() || gen != epoch.get()) return
        if (!NetworkModule.sessions.hasSession) return
        val now = SystemClock.elapsedRealtime()
        if (!force && lastBeatElapsed != 0L && now - lastBeatElapsed < MIN_BEAT_GAP_MS) return
        lastBeatElapsed = now
        val beatGen = gen
        scope.launch {
            try {
                if (!foreground.get() || beatGen != epoch.get()) return@launch
                NetworkModule.api.presenceHeartbeat()
                // 心跳在途时已离开前台：撤销这次上线
                if (!foreground.get() || beatGen != epoch.get()) {
                    fireLeave()
                }
            } catch (e: CancellationException) {
                throw e
            } catch (_: Exception) {
            }
        }
    }
}
