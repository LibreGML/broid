package ge.mo.lin.feature.mine

/** 客服消息 content 编码：文本 / 图片 URL / 语音 URL+秒数。 */
object CsMediaContent {
    private const val IMAGE_PREFIX = "[cs:image]"
    private val voiceRegex = Regex("^\\[cs:voice:(\\d+)]\\n(.+)$", RegexOption.DOT_MATCHES_ALL)

    fun encodeImage(url: String): String = "$IMAGE_PREFIX\n$url"

    fun encodeVoice(url: String, sec: Long): String = "[cs:voice:${sec.coerceAtLeast(1)}]\n$url"

    fun parse(raw: String): Payload {
        val text = raw.trim()
        if (text.startsWith("$IMAGE_PREFIX\n")) {
            val url = text.removePrefix("$IMAGE_PREFIX\n").trim()
            if (url.isNotBlank()) return Payload.Image(url)
        }
        voiceRegex.matchEntire(text)?.let { m ->
            val sec = m.groupValues[1].toLongOrNull() ?: 1L
            val url = m.groupValues[2].trim()
            if (url.isNotBlank()) return Payload.Voice(url, sec)
        }
        return Payload.Text(raw)
    }

    sealed class Payload {
        data class Text(val text: String) : Payload()
        data class Image(val url: String) : Payload()
        data class Voice(val url: String, val sec: Long) : Payload()
    }
}
