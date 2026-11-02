package ge.mo.lin.feature.trend

import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.CoroutineStart
import kotlinx.coroutines.cancelAndJoin
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.joinAll
import kotlinx.coroutines.launch
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.withTimeout
import org.junit.Assert.assertEquals
import org.junit.Test

class TrendFrameQueuesTest {
    @Test fun twoStalledRemoteReadersCannotStarveLocalPosters() = runBlocking {
        val queues = TrendFrameQueues()
        val entered = Channel<Unit>(2)
        val unblock = CompletableDeferred<Unit>()
        val remote = List(2) { launch { queues.decode(false) { entered.send(Unit); unblock.await() } } }
        try {
            withTimeout(5000) { repeat(2) { entered.receive() } }
            assertEquals("poster", withTimeout(5000) { queues.decode(true) { "poster" } })
        } finally { unblock.complete(Unit); remote.joinAll(); entered.close() }
    }

    @Test fun cancelledLocalWaiterDoesNotConsumeFuturePosterPermits() = runBlocking {
        val queues = TrendFrameQueues()
        val entered = Channel<Unit>(2)
        val unblock = CompletableDeferred<Unit>()
        val active = List(2) { launch { queues.decode(true) { entered.send(Unit); unblock.await() } } }
        try {
            withTimeout(5000) { repeat(2) { entered.receive() } }
            val waiting = launch(start = CoroutineStart.UNDISPATCHED) { queues.decode(true) { error("cancelled waiter ran") } }
            waiting.cancelAndJoin()
        } finally { unblock.complete(Unit); active.joinAll(); entered.close() }
        assertEquals("next", withTimeout(5000) { queues.decode(true) { "next" } })
    }
}
