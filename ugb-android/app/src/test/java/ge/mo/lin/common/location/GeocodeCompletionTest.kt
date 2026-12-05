package ge.mo.lin.common.location

import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class GeocodeCompletionTest {

    @Test
    fun `first completion wins`() {
        val completion = GeocodeCompletion()
        assertTrue(completion.complete())
        assertFalse(completion.complete())
        assertFalse(completion.complete())
    }

    @Test
    fun `error after timeout is ignored`() {
        val completion = GeocodeCompletion()
        // 模拟：超时先结束协程，GeocodeListener.onError 迟到
        assertTrue(completion.complete())
        assertFalse(completion.complete())
        assertTrue(completion.isCompleted)
    }
}
