package ge.mo.lin.common.util

import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class CancellationSafeTest {
    @Test
    fun successIsReturned() = runBlocking {
        assertEquals(7, runCatchingCancellable { 7 }.getOrThrow())
    }

    @Test
    fun failureBecomesResultInsteadOfThrowing() = runBlocking {
        val result = runCatchingCancellable<Int> { error("网络断了") }
        assertEquals("网络断了", result.exceptionOrNull()?.message)
    }

    @Test
    fun cancellationKeepsPropagating() {
        val result = runCatching {
            runBlocking { runCatchingCancellable<Int> { throw CancellationException("页面已销毁") } }
        }
        assertTrue(result.exceptionOrNull() is CancellationException)
    }
}
