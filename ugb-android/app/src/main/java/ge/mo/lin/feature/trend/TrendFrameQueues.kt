package ge.mo.lin.feature.trend

import kotlinx.coroutines.sync.Semaphore
import kotlinx.coroutines.sync.withPermit

/** Native remote reads can block; they must never hold local poster permits. */
internal class TrendFrameQueues {
    private val local = Semaphore(2)
    private val remote = Semaphore(2)

    suspend fun <T> decode(localSelection: Boolean, block: suspend () -> T): T =
        (if (localSelection) local else remote).withPermit { block() }
}
