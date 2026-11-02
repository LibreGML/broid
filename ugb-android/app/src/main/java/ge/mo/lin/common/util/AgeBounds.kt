package ge.mo.lin.common.util

import java.util.Calendar
import java.util.TimeZone

/** 产品年龄闭区间：≥18 且 ≤65。 */
object AgeBounds {
    const val MIN = 18
    const val MAX = 65

    fun contains(age: Int): Boolean = age in MIN..MAX

    /** ISO `yyyy-MM-dd` 是否落在闭区间年龄内；解析失败视为否。 */
    fun containsIso(iso: String?, now: Calendar = Calendar.getInstance()): Boolean {
        if (iso.isNullOrBlank()) return false
        val age = ageYearsFromIso(iso, now) ?: return false
        return contains(age)
    }

    /** 以本地日切计算周岁。 */
    fun ageYears(birthYear: Int, birthMonth: Int, birthDay: Int, now: Calendar = Calendar.getInstance()): Int {
        var age = now.get(Calendar.YEAR) - birthYear
        val month = now.get(Calendar.MONTH) + 1
        val day = now.get(Calendar.DAY_OF_MONTH)
        if (month < birthMonth || (month == birthMonth && day < birthDay)) {
            age -= 1
        }
        return age
    }

    fun ageYearsFromIso(iso: String, now: Calendar = Calendar.getInstance()): Int? {
        val parts = iso.split("-")
        if (parts.size < 3) return null
        return runCatching {
            ageYears(parts[0].toInt(), parts[1].toInt(), parts[2].toInt(), now)
        }.getOrNull()
    }

    fun ageYearsFromMillis(utcMillis: Long, zone: TimeZone = TimeZone.getTimeZone("UTC")): Int {
        val birth = Calendar.getInstance(zone).apply { timeInMillis = utcMillis }
        val now = Calendar.getInstance(zone)
        return ageYears(
            birth.get(Calendar.YEAR),
            birth.get(Calendar.MONTH) + 1,
            birth.get(Calendar.DAY_OF_MONTH),
            now,
        )
    }

    /** 可选生日下界：仍满足年龄 ≤65 的最早一天（UTC 日切）。 */
    fun earliestBirthdayMillis(utc: TimeZone = TimeZone.getTimeZone("UTC")): Long {
        val c = dayStart(utc)
        // today-(MAX+1)y+1d：更早则周岁 > MAX
        c.add(Calendar.YEAR, -(MAX + 1))
        c.add(Calendar.DAY_OF_MONTH, 1)
        return c.timeInMillis
    }

    /** 可选生日上界：刚好满 MIN 岁（UTC 日切）。 */
    fun latestBirthdayMillis(utc: TimeZone = TimeZone.getTimeZone("UTC")): Long {
        val c = dayStart(utc)
        c.add(Calendar.YEAR, -MIN)
        return c.timeInMillis
    }

    private fun dayStart(utc: TimeZone): Calendar =
        Calendar.getInstance(utc).apply {
            set(Calendar.HOUR_OF_DAY, 0)
            set(Calendar.MINUTE, 0)
            set(Calendar.SECOND, 0)
            set(Calendar.MILLISECOND, 0)
        }
}
