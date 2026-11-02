package ge.mo.lin.feature.voiceroom

/** An exact server int64 room ID, kept as text so IDs above 2^53 stay intact. */
internal fun roomJoinId(keyword: String): String? {
    val raw = keyword.trim()
    if (raw.isEmpty() || raw.any { it !in '0'..'9' }) return null
    val id = raw.trimStart('0')
    if (id.isEmpty() || id.length > 19 || (id.length == 19 && id > "9223372036854775807")) return null
    return id
}
