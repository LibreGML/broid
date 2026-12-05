package ge.mo.lin.common.util

import java.text.SimpleDateFormat
import java.util.Date
import java.util.Locale
import java.util.TimeZone

/**
 * 时间解析与文案（纯函数，便于单测）。
 *
 * 仓里原先用 `java.time.Instant/LocalDateTime`，但 minSdk 是 24 且没开 core library desugaring：
 * java.time 只有 API 26+ 才在系统里，24/25 的真机会直接 NoClassDefFoundError。
 * 这里统一改用 `SimpleDateFormat`，把「服务端裸串按哪个时区解释」显式写成参数。
 */
object UgbDateParse {
    private const val ISO_UTC_WITH_MILLIS = "yyyy-MM-dd'T'HH:mm:ss.SSSXXX"
    private const val ISO_UTC = "yyyy-MM-dd'T'HH:mm:ssXXX"
    private const val LOCAL_SECONDS = "yyyy-MM-dd'T'HH:mm:ss"

    /**
     * @param defaultZone 裸串（没有 Z / ±hh:mm 偏移）按哪个时区解释；
     *        业务约定不同：掼蛋倒计时与聊天历史按 UTC，动态卡片按本地。
     */
    fun parseEpochMs(raw: String?, defaultZone: TimeZone = TimeZone.getTimeZone("UTC")): Long? {
        val value = raw?.trim().orEmpty()
        if (value.isEmpty()) return null
        // RFC3339 带偏移：按原偏移解析，不能当本地时间。
        parse(value, ISO_UTC_WITH_MILLIS)?.let { return it }
        parse(value, ISO_UTC)?.let { return it }
        val naive = value.replace(' ', 'T').take(19)
        return parse(naive, LOCAL_SECONDS, defaultZone)
    }

    private fun parse(value: String, pattern: String, zone: TimeZone = TimeZone.getTimeZone("UTC")): Long? {
        val format = SimpleDateFormat(pattern, Locale.US).apply { isLenient = false; timeZone = zone }
        return runCatching {
            val parsed = format.parse(value) ?: return null
            // 严格模式：不接受 "2020-13-45" 这类越界值被静默纠正。
            format.parse(format.format(parsed))?.time
        }.getOrNull()
    }

    fun format(epochMs: Long, pattern: String, zone: TimeZone = TimeZone.getDefault()): String =
        SimpleDateFormat(pattern, Locale.getDefault()).apply { timeZone = zone }.format(Date(epochMs))

    /** 剩余秒数（≥0）；解析失败返回 0。 */
    fun secondsFrom(epochMs: Long?, nowMs: Long): Int {
        if (epochMs == null) return 0
        return ((epochMs - nowMs) / 1000L).toInt().coerceAtLeast(0)
    }

    /** 相对时间文案；超过一周显示 yyyy-MM-dd。 */
    fun relativeLabel(epochMs: Long, nowMs: Long, zone: TimeZone = TimeZone.getDefault()): String {
        val minutes = (nowMs - epochMs) / 60_000L
        return when {
            minutes < 1 -> "刚刚"
            minutes < 60 -> "${minutes}分钟前"
            minutes < 60 * 24 -> "${minutes / 60}小时前"
            minutes < 60 * 24 * 7 -> "${minutes / (60 * 24)}天前"
            else -> format(epochMs, "yyyy-MM-dd", zone)
        }
    }

    /** 是否是「昨天」：按目标时区的日历日比较（DST 日不能直接减 24h）。 */
    fun isYesterday(epochMs: Long, nowMs: Long, zone: TimeZone = TimeZone.getDefault()): Boolean {
        val calendar = java.util.Calendar.getInstance(zone).apply { timeInMillis = nowMs }
        calendar.add(java.util.Calendar.DAY_OF_MONTH, -1)
        return dateParts(epochMs, zone) == dateParts(calendar.timeInMillis, zone)
    }

    /** 日历日（year, monthOfYear 从 1 开始, dayOfMonth），用于「今天 / 昨天 / 同年」判断。 */
    fun dateParts(epochMs: Long, zone: TimeZone = TimeZone.getDefault()): Triple<Int, Int, Int> {
        val calendar = java.util.Calendar.getInstance(zone).apply { timeInMillis = epochMs }
        return Triple(
            calendar.get(java.util.Calendar.YEAR),
            calendar.get(java.util.Calendar.MONTH) + 1,
            calendar.get(java.util.Calendar.DAY_OF_MONTH),
        )
    }
}
