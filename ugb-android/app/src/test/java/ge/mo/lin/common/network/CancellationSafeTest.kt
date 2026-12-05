package ge.mo.lin.common.network

import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class CancellationSafeTest {
    @Test
    fun successIsReturned() = runBlocking {
        assertEquals(7, CancellationSafe.call { 7 }.getOrThrow())
    }

    @Test
    fun failureBecomesResultInsteadOfThrowing() = runBlocking {
        val result = CancellationSafe.call<Int> { error("网络断了") }
        assertEquals("网络断了", result.exceptionOrNull()?.message)
    }

    @Test
    fun cancellationKeepsPropagating() {
        val result = runCatching {
            runBlocking { CancellationSafe.call<Int> { throw CancellationException("页面已销毁") } }
        }
        assertTrue(result.exceptionOrNull() is CancellationException)
    }
}
