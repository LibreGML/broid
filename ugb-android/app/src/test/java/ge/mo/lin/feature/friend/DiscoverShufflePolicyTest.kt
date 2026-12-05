package ge.mo.lin.feature.friend

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class DiscoverShufflePolicyTest {

    @Test
    fun `single full page has nothing to shuffle`() {
        // 首页已容下全部结果：不能跳第 2 页（否则清空列表）
        assertFalse(DiscoverShufflePolicy.canShuffle(page = 1, hasMore = false, total = 20, pageSize = 20))
        assertNull(DiscoverShufflePolicy.nextPage(page = 1, hasMore = false, total = 20, pageSize = 20))
    }

    @Test
    fun `multi page advances to next page`() {
        assertEquals(2, DiscoverShufflePolicy.nextPage(page = 1, hasMore = true, total = 45, pageSize = 20))
        assertEquals(3, DiscoverShufflePolicy.nextPage(page = 2, hasMore = true, total = 45, pageSize = 20))
        assertTrue(DiscoverShufflePolicy.canShuffle(page = 1, hasMore = true, total = 45, pageSize = 20))
    }

    @Test
    fun `last page wraps back to first page`() {
        assertEquals(1, DiscoverShufflePolicy.nextPage(page = 2, hasMore = false, total = 45, pageSize = 20))
    }

    @Test
    fun `uninitialized still requests page two`() {
        assertEquals(2, DiscoverShufflePolicy.nextPage(page = 0, hasMore = true, total = 45, pageSize = 20))
    }

    @Test
    fun `invalid page size never requests`() {
        assertNull(DiscoverShufflePolicy.nextPage(page = 1, hasMore = true, total = 45, pageSize = 0))
    }
}
