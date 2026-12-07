package ge.mo.lin.common.util

import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class RequestEpochTest {

    @Test
    fun `only the latest response is accepted`() {
        val epoch = RequestEpoch()
        val first = epoch.next()
        val second = epoch.next()
        assertFalse(epoch.isCurrent(first))
        assertTrue(epoch.isCurrent(second))
    }

    @Test
    fun `stale response after tab switch is dropped`() {
        val epoch = RequestEpoch()
        val hot = epoch.next()
        // 用户切到「最新」：旧的热点请求代次失效
        epoch.next()
        assertFalse(epoch.isCurrent(hot))
    }
}
