package ge.mo.lin.feature.mine

/**
 * Wire format for quoted chat text (compatible with older 「引用：…」 messages).
 * New: 「引用·昵称：摘要」\n正文
 */
object ChatQuoteFormat {
    data class Parsed(val author: String?, val quote: String, val body: String)

    private val patterned = Regex(
        "^「引用(?:·([^：」]{1,32}))?：([^」]*)」\\r?\\n([\\s\\S]*)$",
    )

    fun encode(author: String, quote: String, body: String): String {
        val a = author.trim().ifBlank { "对方" }.take(32)
        val q = quote.trim().replace('」', ' ').take(120)
        return "「引用·$a：$q」\n${body.trim()}"
    }

    fun parse(raw: String): Parsed? {
        val m = patterned.matchEntire(raw.trim()) ?: return null
        val author = m.groupValues[1].ifBlank { null }
        return Parsed(
            author = author,
            quote = m.groupValues[2].trim(),
            body = m.groupValues[3].trim(),
        )
    }

    /** For previews / re-quoting: drop outer quote wrapper if present. */
    fun plainBody(raw: String): String {
        parse(raw)?.body?.takeIf { it.isNotBlank() }?.let { return it }
        // 服务端列表可能只给第一行外壳，或正文粘在同行：仍剥掉「引用…」
        val loose = Regex("^「引用(?:·[^：」]{1,32})?：[^」]*」\\s*([\\s\\S]*)$")
        val m = loose.matchEntire(raw.trim()) ?: return raw.trim()
        return m.groupValues[1].trim().ifBlank { "" }
    }
}
