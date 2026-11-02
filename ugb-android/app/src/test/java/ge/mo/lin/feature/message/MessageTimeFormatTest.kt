package ge.mo.lin.feature.message

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Test
import java.text.SimpleDateFormat
import java.util.Calendar
import java.util.Date
import java.util.Locale
import java.util.TimeZone

class MessageTimeFormatTest {

    private fun calendarUtc(vararg parts: Int): Calendar = Calendar.getInstance(TimeZone.getTimeZone("UTC")).apply {
        clear()
        set(parts[0], parts[1] - 1, parts[2], parts[3], parts[4], parts[5])
    }

    @Test
    fun `parses Go RFC3339 with zone offset`() {
        val date = parseRfc3339("2026-09-17T10:30:00+08:00")
        assertNotNull(date)
        // UTC 时刻 = 02:30
        val utc = SimpleDateFormat("HH:mm:ss", Locale.US).apply { timeZone = TimeZone.getTimeZone("UTC") }
        assertEquals("02:30:00", utc.format(date!!))
    }

    @Test
    fun `parses fractional seconds and Z zone`() {
        val date = parseRfc3339("2026-09-17T02:30:05.123456789Z")
        assertNotNull(date)
        val utc = SimpleDateFormat("HH:mm:ss", Locale.US).apply { timeZone = TimeZone.getTimeZone("UTC") }
        assertEquals("02:30:05", utc.format(date!!))
    }

    @Test
    fun `rejects malformed input`() {
        assertNull(parseRfc3339(""))
        assertNull(parseRfc3339("not-a-time"))
        assertNull(parseRfc3339("2026-09-17 10:30:00"))
    }

    @Test
    fun `formats刚刚 for under a minute`() {
        val now = System.currentTimeMillis()
        val value = SimpleDateFormat("yyyy-MM-dd'T'HH:mm:ssXXX", Locale.US).format(Date(now - 10_000))
        assertEquals("刚刚", formatRelativeTime(value))
    }

    @Test
    fun `formats minutes ago`() {
        val now = System.currentTimeMillis()
        val value = SimpleDateFormat("yyyy-MM-dd'T'HH:mm:ssXXX", Locale.US).format(Date(now - 5 * 60_000))
        assertEquals("5分钟前", formatRelativeTime(value))
    }

    @Test
    fun `formats yesterday with time`() {
        val now = Calendar.getInstance().apply {
            add(Calendar.DAY_OF_YEAR, -1)
            set(Calendar.HOUR_OF_DAY, 11)
            set(Calendar.MINUTE, 45)
            set(Calendar.SECOND, 0)
        }
        val value = SimpleDateFormat("yyyy-MM-dd'T'HH:mm:ssXXX", Locale.US).format(now.time)
        assertEquals("昨天11:45", formatRelativeTime(value))
    }

    @Test
    fun `formats older dates as MM-dd`() {
        val then = calendarUtc(2026, 1, 5, 8, 0, 0).timeInMillis - 180L * 24 * 3600 * 1000
        val value = SimpleDateFormat("yyyy-MM-dd'T'HH:mm:ssXXX", Locale.US).format(Date(then))
        assertEquals("07-09", formatRelativeTime(value))
    }
}
