package ge.mo.lin.common.prefs

import java.util.Locale
import kotlin.math.abs

/** Count formatting respecting [ChatPrefs.disableNumberRounding]. */
object NumberDisplay {
    fun format(value: Long): String {
        if (ChatPrefs.disableNumberRounding) {
            return String.format(Locale.US, "%,d", value)
        }
        val abs = abs(value)
        return when {
            abs >= 100_000_000L -> String.format(Locale.CHINA, "%.1f亿", value / 100_000_000.0)
            abs >= 10_000L -> String.format(Locale.CHINA, "%.1f万", value / 10_000.0)
            else -> value.toString()
        }
    }

    fun format(value: Int): String = format(value.toLong())
}
