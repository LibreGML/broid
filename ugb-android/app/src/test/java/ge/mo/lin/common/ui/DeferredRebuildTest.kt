package ge.mo.lin.common.ui

import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class DeferredRebuildTest {

    @Test
    fun `requests run immediately when idle`() {
        val deferred = DeferredRebuild()
        assertTrue(deferred.request())
    }

    @Test
    fun `animation queues requests and advances once`() {
        val deferred = DeferredRebuild()
        deferred.beginAnimation()
        assertFalse(deferred.request())
        assertFalse(deferred.request())
        assertTrue(deferred.endAnimation())
        // 动画结束后只推进一次
        assertFalse(deferred.endAnimation())
        assertTrue(deferred.request())
    }
}
