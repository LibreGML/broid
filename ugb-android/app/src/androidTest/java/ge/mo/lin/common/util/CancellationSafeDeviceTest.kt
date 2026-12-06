package ge.mo.lin.common.util

import androidx.test.ext.junit.runners.AndroidJUnit4
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import java.io.IOException

/** 真机运行时验证 runCatchingCancellable：网络失败留在 Result 里，取消继续向上抛。 */
@RunWith(AndroidJUnit4::class)
class CancellationSafeDeviceTest {
    @Test
    fun networkFailureIsCapturedOnDevice() = runBlocking {
        val result = runCatchingCancellable<Int> { throw IOException("connection reset") }
        assertEquals("connection reset", result.exceptionOrNull()?.message)
    }

    @Test
    fun cancellationKeepsPropagatingOnDevice() {
        val escaped = runCatching {
            runBlocking { runCatchingCancellable<Int> { throw CancellationException("detached") } }
        }
        assertTrue(escaped.exceptionOrNull() is CancellationException)
    }
}
