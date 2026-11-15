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
 * App 前台心跳 → 服务端 Redis 在线；退后台立刻 leave。
 *
 * 间隔须小于服务端 TTL（当前 30s）。进程被杀无法保证 leave 送达时，
 * 最多 TTL 后自然过期；正常退后台 / 划掉前的 ON_STOP 会尽量同步 leave。
 *
 * 用 [foreground] + [epoch] 消除「leave 与在途 heartbeat」竞态，避免退后台后
 * 迟到的心跳又把在线状态写回去。
 */
object PresenceReporter {
    /** 须明显小于服务端 presence.TTL（30s）。 */
    private const val INTERVAL_MS = 10_000L
    private const val MIN_BEAT_GAP_MS = 2_500L

    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.IO)
    private val epoch = AtomicInteger(0)
    private val foreground = AtomicBoolean(false)

    private var loopJob: Job? = null
    private var lastBeatElapsed = 0L

    @Synchronized
    fun onForeground() {
        if (!NetworkModule.sessions.hasSession) return
        foreground.set(true)
        val gen = epoch.incrementAndGet()
        lastBeatElapsed = 0L // 进前台必须立刻心跳，去掉节流
        beat(gen, force = true)
        if (loopJob?.isActive == true) return
        loopJob = scope.launch {
            while (isActive) {
                delay(INTERVAL_MS)
                if (!NetworkModule.sessions.hasSession || !foreground.get()) break
                beat(gen = epoch.get(), force = false)
            }
        }
    }

    @Synchronized
    fun onBackground() {
        foreground.set(false)
        val leaveGen = epoch.incrementAndGet()
        loopJob?.cancel()
        loopJob = null
        if (!NetworkModule.sessions.hasSession) return
        scope.launch {
            withContext(NonCancellable) {
                runCatching { NetworkModule.api.presenceLeave() }
                // 退后台期间若已重新进前台：leave 可能抹掉新心跳，立刻补回
                if (foreground.get() && epoch.get() != leaveGen && NetworkModule.sessions.hasSession) {
                    runCatching { NetworkModule.api.presenceHeartbeat() }
                }
            }
        }
    }

    /** 登出前主动离线（清 session 前调用）。 */
    fun leaveNow() {
        foreground.set(false)
        epoch.incrementAndGet()
        loopJob?.cancel()
        loopJob = null
        if (!NetworkModule.sessions.hasSession) return
        scope.launch {
            withContext(NonCancellable) {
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
                // 心跳在途时已退后台：撤销这次上线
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
