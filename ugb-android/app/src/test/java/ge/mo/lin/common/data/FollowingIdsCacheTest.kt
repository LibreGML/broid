package ge.mo.lin.common.data

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class FollowingIdsCacheTest {

    @Test
    fun `hits within ttl`() {
        var now = 1_000L
        val cache = FollowingIdsCache(ttlMs = 60_000L, clock = { now })
        cache.store(setOf("1", "2"))
        now += 30_000L
        assertEquals(setOf("1", "2"), cache.cached())
    }

    @Test
    fun `expires after ttl`() {
        var now = 1_000L
        val cache = FollowingIdsCache(ttlMs = 60_000L, clock = { now })
        cache.store(setOf("1"))
        now += 60_001L
        assertNull(cache.cached())
    }

    @Test
    fun `clear drops entry`() {
        val cache = FollowingIdsCache(ttlMs = 60_000L, clock = { 1L })
        cache.store(setOf("1"))
        cache.clear()
        assertNull(cache.cached())
    }
}
