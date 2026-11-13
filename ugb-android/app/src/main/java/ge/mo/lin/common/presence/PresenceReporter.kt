package ge.mo.lin.common.presence

import android.os.SystemClock
import ge.mo.lin.common.network.NetworkModule
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.delay
import kotlinx.coroutines.isActive
import kotlinx.coroutines.launch

/**
 * App 前台心跳 → 服务端 Redis 在线；退后台立刻 leave。
 * 间隔须小于服务端 TTL（90s）。
 */
object PresenceReporter {
    private const val INTERVAL_MS = 45_000L
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.IO)
    private var loopJob: Job? = null
    private var lastBeat = 0L

    @Synchronized
    fun onForeground() {
        if (!NetworkModule.sessions.hasSession) return
        beatNow()
        if (loopJob?.isActive == true) return
        loopJob = scope.launch {
            while (isActive) {
                delay(INTERVAL_MS)
                if (!NetworkModule.sessions.hasSession) break
                beatNow()
            }
        }
    }

    @Synchronized
    fun onBackground() {
        loopJob?.cancel()
        loopJob = null
        if (!NetworkModule.sessions.hasSession) return
        scope.launch {
            try {
                NetworkModule.api.presenceLeave()
            } catch (e: CancellationException) {
                throw e
            } catch (_: Exception) {
            }
        }
    }

    private fun beatNow() {
        val now = SystemClock.elapsedRealtime()
        if (lastBeat != 0L && now - lastBeat < 8_000L) return
        lastBeat = now
        scope.launch {
            try {
                NetworkModule.api.presenceHeartbeat()
            } catch (e: CancellationException) {
                throw e
            } catch (_: Exception) {
            }
        }
    }
}
