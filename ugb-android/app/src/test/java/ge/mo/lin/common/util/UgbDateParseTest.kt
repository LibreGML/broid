package ge.mo.lin.common.util

import java.util.TimeZone
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class UgbDateParseTest {
    private val utc = TimeZone.getTimeZone("UTC")
    private val shanghai = TimeZone.getTimeZone("Asia/Shanghai")

    @Test
    fun `parses rfc3339 with offset`() {
        assertEquals(1577836800000L, UgbDateParse.parseEpochMs("2020-01-01T00:00:00Z", utc))
        assertEquals(1577836800000L, UgbDateParse.parseEpochMs("2020-01-01T08:00:00+08:00", utc))
        assertEquals(1577836800000L, UgbDateParse.parseEpochMs("2020-01-01T00:00:00.000Z", utc))
    }

    @Test
    fun `bare timestamps follow the caller zone`() {
        // 裸串按 UTC：与带 Z 等价
        assertEquals(1577836800000L, UgbDateParse.parseEpochMs("2020-01-01T00:00:00", utc))
        assertEquals(1577836800000L, UgbDateParse.parseEpochMs("2020-01-01 00:00:00", utc))
        // 裸串按上海：同一串早 8 小时
        assertEquals(
            1577836800000L - 8 * 3600_000L,
            UgbDateParse.parseEpochMs("2020-01-01T00:00:00", shanghai),
        )
    }

    @Test
    fun `invalid input never crashes`() {
        assertNull(UgbDateParse.parseEpochMs(null))
        assertNull(UgbDateParse.parseEpochMs("  "))
        assertNull(UgbDateParse.parseEpochMs("not-a-date"))
        assertEquals(0, UgbDateParse.secondsFrom(null, 1_000L))
    }

    @Test
    fun `relative labels and countdown`() {
        val now = 1_700_000_000_000L
        assertEquals("刚刚", UgbDateParse.relativeLabel(now - 30_000L, now, utc))
        assertEquals("5分钟前", UgbDateParse.relativeLabel(now - 5 * 60_000L, now, utc))
        assertEquals("2小时前", UgbDateParse.relativeLabel(now - 2 * 3600_000L, now, utc))
        assertEquals("3天前", UgbDateParse.relativeLabel(now - 3 * 86400_000L, now, utc))
        assertEquals(30, UgbDateParse.secondsFrom(now + 30_000L, now))
        assertEquals(0, UgbDateParse.secondsFrom(now - 30_000L, now))
    }

    @Test
    fun `yesterday follows the calendar day`() {
        val now = 1_700_000_000_000L
        assertTrue(UgbDateParse.isYesterday(now - 86_400_000L, now, utc))
        assertFalse(UgbDateParse.isYesterday(now, now, utc))
        assertFalse(UgbDateParse.isYesterday(now - 2 * 86_400_000L, now, utc))
    }

    @Test
    fun `date parts split by calendar day`() {
        assertEquals(Triple(2020, 1, 1), UgbDateParse.dateParts(1577836800000L, utc))
        // UTC 2020-01-01T00:00Z 在上海已是 08:00，同一天
        assertEquals(Triple(2020, 1, 1), UgbDateParse.dateParts(1577836800000L, shanghai))
    }
}
