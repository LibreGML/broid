package ge.mo.lin.common.util

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class LeaseCounterTest {

    @Test
    fun `second instance must not release the shared resource`() {
        val lease = LeaseCounter()
        lease.acquire()
        lease.acquire()
        assertFalse(lease.release())
        assertTrue(lease.active)
        assertTrue(lease.release())
        assertFalse(lease.active)
    }

    @Test
    fun `unbalanced release never goes negative`() {
        val lease = LeaseCounter()
        assertTrue(lease.release())
        assertEquals(0, lease.holders)
        lease.acquire()
        assertTrue(lease.release())
    }
}
