package ge.mo.lin.feature.mine

/**
 * GFM 任务列表（最简严门禁）。
 *
 * 仅当**整段消息**每一行都是 `- [ ] text` / `- [x] text` 时才识别。
 * 勾选只应由**发送方**触发并写回原文，避免双方并发改同一 revision。
 */
object ChatTaskList {

    data class Item(val checked: Boolean, val text: String)

    data class Data(val items: List<Item>) {
        val done: Int get() = items.count { it.checked }
        val total: Int get() = items.size
    }

    private val lineRe = Regex("""^\s*[-*+]\s+\[([ xX])\]\s+(\S.*)$""")

    fun looksLike(raw: String): Boolean = parsePure(raw) != null

    fun normalize(raw: String): String =
        raw.replace("\r\n", "\n").replace('\r', '\n').trim()

    fun parsePure(raw: String): Data? {
        val t = normalize(raw)
        if (t.isEmpty()) return null
        if (t.contains("```")) return null
        if (ChatQuoteFormat.parse(t) != null) return null
        val lines = t.split('\n')
        if (lines.isEmpty() || lines.size > MAX_ITEMS) return null
        val items = ArrayList<Item>(lines.size)
        for (line in lines) {
            if (line.isBlank()) return null
            val m = lineRe.matchEntire(line) ?: return null
            val checked = m.groupValues[1].equals("x", ignoreCase = true)
            val text = m.groupValues[2].trim()
            if (text.isEmpty() || text.length > MAX_TEXT) return null
            items.add(Item(checked, text))
        }
        return Data(items)
    }

    /** 切换第 [index] 项；非法则 null。写出统一 `- [ ]/[x] text`。 */
    fun toggle(raw: String, index: Int): String? {
        val data = parsePure(raw) ?: return null
        if (index !in data.items.indices) return null
        return data.items.mapIndexed { i, item ->
            val on = if (i == index) !item.checked else item.checked
            val box = if (on) "[x]" else "[ ]"
            "- $box ${item.text}"
        }.joinToString("\n")
    }

    private const val MAX_ITEMS = 20
    private const val MAX_TEXT = 200
}
