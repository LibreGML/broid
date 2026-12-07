package ge.mo.lin.feature.mine

/**
 * 进程重建后恢复「待发送」气泡。
 *
 * 原先只存 id / text / at，恢复时把类型写死成 TEXT：图片、语音、闪照的待发气泡
 * 重建后变成一段 "[图片]" 文本，点重试发出去的也是文本。类型和内容 JSON 必须一起存。
 * 用自定义分隔符而不是 org.json：单测里 org.json 是 stub，且这些只是本地缓存。
 */
object ChatPendingSnapshot {
    private const val FIELD = '\u0001'
    private const val ENTRY = '\u0002'

    data class Entry(
        val id: String,
        val type: String,
        val text: String,
        val contentJson: String,
        val createdAt: String,
        val deliveryStatus: String,
    )

    fun encode(entries: List<Entry>, maxChars: Int = 96_000): String {
        val out = StringBuilder()
        var chars = 0
        for (entry in entries) {
            if (entry.id.isBlank() || entry.text.isBlank()) continue
            val line = listOf(
                entry.id,
                entry.type,
                entry.text,
                entry.contentJson,
                entry.createdAt,
                entry.deliveryStatus,
            ).joinToString(FIELD.toString()) { sanitize(it) }
            if (chars + line.length > maxChars) break
            if (out.isNotEmpty()) out.append(ENTRY)
            out.append(line)
            chars += line.length
        }
        return out.toString()
    }

    fun decode(raw: String?): List<Entry> {
        val value = raw.orEmpty()
        if (value.isBlank()) return emptyList()
        return value.split(ENTRY).mapNotNull { line ->
            val parts = line.split(FIELD)
            if (parts.size < 6) return@mapNotNull null
            val id = parts[0]
            val text = parts[2]
            if (id.isBlank() || text.isBlank()) return@mapNotNull null
            Entry(
                id = id,
                type = parts[1].ifBlank { "TEXT" },
                text = text,
                contentJson = parts[3],
                createdAt = parts[4],
                deliveryStatus = parts[5].ifBlank { ChatLocalDelivery.FAILED },
            )
        }
    }

    /** 分隔符不能出现在字段里，否则重建时整条错位。 */
    private fun sanitize(value: String): String =
        value.replace(FIELD, ' ').replace(ENTRY, ' ')
}
