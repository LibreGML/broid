package ge.mo.lin.feature.game.dual

import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.isActive
import kotlinx.coroutines.launch

/** 双人局轮询：对方回合更快；己方操作中跳过。 */
class DualGamePoller(
    private val scope: CoroutineScope,
    private val intervalMs: Long = 1000L,
    private val opponentIntervalMs: Long = 600L,
) {
    private var job: Job? = null
    @Volatile var acting: Boolean = false
    @Volatile var myTurn: Boolean = false
    @Volatile var fastMode: Boolean = false

    fun start(block: suspend () -> Unit) {
        job?.cancel()
        job = scope.launch {
            while (isActive) {
                val wait = when {
                    fastMode -> 350L
                    myTurn -> intervalMs
                    else -> opponentIntervalMs
                }
                delay(wait)
                if (acting) continue
                runCatching { block() }
            }
        }
    }

    fun stop() {
        job?.cancel()
        job = null
    }
}
