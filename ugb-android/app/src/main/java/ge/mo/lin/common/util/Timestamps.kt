package ge.mo.lin.common.util

import java.text.ParsePosition
import java.text.SimpleDateFormat
import java.util.Locale

/** Strict RFC3339 parsing on API 24+, including Go's fractional seconds and numeric offsets. */
internal fun parseTimestampMillis(raw: String?): Long? {
    if (raw.isNullOrBlank()) return null
    raw.toLongOrNull()?.let { return it.takeIf { value -> value >= 0 } }
    val normalized = raw.replace(Regex("\\.([0-9]{1,9})(?=Z|[+-][0-9]{2}:[0-9]{2}$)")) { match ->
        "." + match.groupValues[1].take(3).padEnd(3, '0')
    }
    for (pattern in listOf("yyyy-MM-dd'T'HH:mm:ss.SSSXXX", "yyyy-MM-dd'T'HH:mm:ssXXX")) {
        val formatter = SimpleDateFormat(pattern, Locale.US).apply { isLenient = false }
        val position = ParsePosition(0)
        val parsed = formatter.parse(normalized, position)
        if (parsed != null && position.index == normalized.length) return parsed.time
    }
    return null
}
