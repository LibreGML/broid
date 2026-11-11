package ge.mo.lin.feature.game.dual

import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.isActive
import kotlinx.coroutines.launch

/** 双人局轮询：对方回合更快；己方操作中跳过；可短暂停住以便画出对手回合。 */
class DualGamePoller(
    private val scope: CoroutineScope,
    private val intervalMs: Long = 1000L,
    private val opponentIntervalMs: Long = 600L,
) {
    private var job: Job? = null
    @Volatile var acting: Boolean = false
    @Volatile var myTurn: Boolean = false
    @Volatile var fastMode: Boolean = false
    @Volatile private var holdUntilElapsedNs: Long = 0L

    /** 暂停轮询至少 [ms]，避免刚轮到下家就被下一次 Get 推走。 */
    fun holdFor(ms: Long) {
        if (ms <= 0L) return
        val until = System.nanoTime() + ms * 1_000_000L
        if (until > holdUntilElapsedNs) holdUntilElapsedNs = until
    }

    fun start(block: suspend () -> Unit) {
        job?.cancel()
        job = scope.launch {
            while (isActive) {
                val wait = when {
                    // 台球等需要跟瞄准/出杆：fastMode 压到 ~50ms
                    fastMode -> 50L
                    myTurn -> intervalMs
                    else -> opponentIntervalMs
                }
                delay(wait)
                if (acting) continue
                val holdLeftMs = (holdUntilElapsedNs - System.nanoTime()) / 1_000_000L
                if (holdLeftMs > 0L) {
                    delay(holdLeftMs)
                    if (acting) continue
                }
                runCatching { block() }
            }
        }
    }

    fun stop() {
        job?.cancel()
        job = null
    }
}
