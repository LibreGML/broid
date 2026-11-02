package ge.mo.lin.common.realtime

import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.delay
import kotlinx.coroutines.withTimeout
import kotlinx.coroutines.TimeoutCancellationException
import org.junit.Assert.*
import org.junit.Test

class TimCredentialRecoveryTest {
    @Test fun expiredKeyFetchesFreshCredentialAndRetriesOnce() = runBlocking {
        var sends = 0
        var refreshes = 0
        val result = sendWithCredentialRecovery(
            send = { if (++sends == 1) throw TimSendException(-10001, "key is expired"); "sent" },
            refresh = { refreshes++ },
        )
        assertEquals("sent", result)
        assertEquals(2, sends)
        assertEquals(1, refreshes)
    }

    @Test fun repeatedNotLoggedInPropagatesAfterSingleRetry() = runBlocking {
        var sends = 0
        var refreshes = 0
        val result = runCatching {
            sendWithCredentialRecovery(
                send = { sends++; throw TimSendException(6014, "not login") },
                refresh = { refreshes++ },
            )
        }
        assertTrue(result.exceptionOrNull() is TimSendException)
        assertEquals(2, sends)
        assertEquals(1, refreshes)
    }

    @Test fun nonCredentialFailureNeverRetriesOrRefreshes() = runBlocking {
        var sends = 0
        var refreshes = 0
        val failure = TimSendException(-10001, "network unavailable")
        val result = runCatching {
            sendWithCredentialRecovery(send = { sends++; throw failure }, refresh = { refreshes++ })
        }
        assertSame(failure, result.exceptionOrNull())
        assertEquals(1, sends)
        assertEquals(0, refreshes)
    }

    @Test fun failedCredentialRefreshDoesNotRetryTheMessage() = runBlocking {
        var sends = 0
        val failure = IllegalStateException("UserSig endpoint unavailable")
        val result = runCatching {
            sendWithCredentialRecovery(
                send = { sends++; throw TimSendException(-10001, "key is expired") },
                refresh = { throw failure },
            )
        }
        assertSame(failure, result.exceptionOrNull())
        assertEquals(1, sends)
    }

    @Test fun loginCallbackTimeoutPropagatesWithoutRetryingOrLooping() = runBlocking {
        var sends = 0
        var refreshes = 0
        val result = runCatching {
            sendWithCredentialRecovery(
                send = { sends++; throw TimSendException(-10001, "key is expired") },
                refresh = { refreshes++; withTimeout(25) { delay(10_000) } },
            )
        }
        assertTrue(result.exceptionOrNull() is TimeoutCancellationException)
        assertEquals(1, sends)
        assertEquals(1, refreshes)
    }
}
