package ge.mo.lin.feature.mine

import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class HighlightRangesTest {

    @Test
    fun `finds every case-insensitive occurrence`() {
        assertEquals(listOf(0 until 3, 4 until 7), HighlightRanges.findAll("ABC abc", "abc"))
        assertEquals(emptyList<IntRange>(), HighlightRanges.findAll("abc", " "))
        assertEquals(emptyList<IntRange>(), HighlightRanges.findAll("", "abc"))
    }

    @Test
    fun `ranges stay aligned with the original text`() {
        val text = "İstanbul 与 ISTANBUL"
        val ranges = HighlightRanges.findAll(text, "istanbul")
        // 区间必须落在原文上：切出来的子串忽略大小写恰好是查询词，不能错位成别的字符。
        assertTrue(ranges.isNotEmpty())
        ranges.forEach { range ->
            val slice = text.substring(range.first, range.last + 1)
            assertTrue(slice, slice.equals("istanbul", ignoreCase = true))
        }
    }
}
