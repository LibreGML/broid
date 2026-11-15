package ge.mo.lin.common.presence

import android.os.SystemClock
import ge.mo.lin.common.network.NetworkModule
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.NonCancellable
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.delay
import kotlinx.coroutines.isActive
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import java.util.concurrent.atomic.AtomicBoolean
import java.util.concurrent.atomic.AtomicInteger

/**
 * **仅前台 = 在线**：有 Activity RESUMED 才心跳；一切非前台（回桌面 / 切走 / 划掉但仍被
 * OEM 保活在后台）立刻 leave。进程是否存活与在线无关。
 *
 * 心跳/TTL 对齐主流 IM：约 30s 心跳、服务端 TTL 约 90s。
 * 用 [foreground]+[epoch] 消除 leave 与在途心跳竞态。
 */
object PresenceReporter {
    /** 须明显小于服务端 presence.TTL（90s）；约 30s 为 WhatsApp/Telegram 类常见保活节奏。 */
    private const val INTERVAL_MS = 30_000L
    private const val MIN_BEAT_GAP_MS = 8_000L

    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.IO)
    private val epoch = AtomicInteger(0)
    private val foreground = AtomicBoolean(false)

    private var loopJob: Job? = null
    private var lastBeatElapsed = 0L

    /** 是否处于「对他人可见的在线」会话（本地视角，未含 VIP 隐身）。 */
    fun isForegroundOnline(): Boolean = foreground.get()

    @Synchronized
    fun onForeground() {
        if (!NetworkModule.sessions.hasSession) return
        val becameFg = foreground.compareAndSet(false, true)
        if (becameFg) {
            val gen = epoch.incrementAndGet()
            lastBeatElapsed = 0L
            beat(gen, force = true)
            ensureLoop()
        } else {
            // 已在前台：补一次心跳（多路生命周期回调可能重复进入）
            beat(epoch.get(), force = true)
            ensureLoop()
        }
    }

    @Synchronized
    fun onBackground() {
        val wasFg = foreground.compareAndSet(true, false)
        if (wasFg) {
            epoch.incrementAndGet()
            loopJob?.cancel()
            loopJob = null
        }
        // 即使本地已判定后台，仍再发 leave：OEM 保活时防止漏清 Redis
        fireLeave(restoreIfForegroundAgain = wasFg)
    }

    /** 登出前主动离线（清 session 前调用）。 */
    fun leaveNow() {
        foreground.set(false)
        epoch.incrementAndGet()
        loopJob?.cancel()
        loopJob = null
        fireLeave(restoreIfForegroundAgain = false)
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

    private fun fireLeave(restoreIfForegroundAgain: Boolean) {
        if (!NetworkModule.sessions.hasSession) return
        val leaveGen = epoch.get()
        scope.launch {
            withContext(NonCancellable) {
                runCatching { NetworkModule.api.presenceLeave() }
                if (restoreIfForegroundAgain &&
                    foreground.get() &&
                    epoch.get() != leaveGen &&
                    NetworkModule.sessions.hasSession
                ) {
                    runCatching { NetworkModule.api.presenceHeartbeat() }
                }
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
                    runCatching { NetworkModule.api.presenceLeave() }
                }
            } catch (e: CancellationException) {
                throw e
            } catch (_: Exception) {
            }
        }
    }
}
