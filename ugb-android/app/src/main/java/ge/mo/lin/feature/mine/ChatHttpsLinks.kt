package ge.mo.lin.feature.mine

import android.text.Spannable
import android.text.SpannableStringBuilder
import android.text.TextPaint
import android.text.style.ClickableSpan
import android.view.View
import ge.mo.lin.common.security.ExternalImageUrlPolicy

/** 私聊正文 HTTPS 链接识别（仅 https，可点开）。 */
object ChatHttpsLinks {

    // 排除常见尾随标点；路径内允许常见 URL 字符
    private val httpsRegex = Regex(
        """https://[A-Za-z0-9\-._~:/?#\[\]@!$&'()*+,;=%]+""",
        RegexOption.IGNORE_CASE,
    )
    private val trailTrim = Regex("""[),.，。！？、；：》」』】>]+$""")

    data class Match(val url: String, val start: Int, val end: Int)

    fun findAll(raw: CharSequence): List<Match> {
        if (raw.isEmpty()) return emptyList()
        val out = ArrayList<Match>(2)
        for (m in httpsRegex.findAll(raw)) {
            var end = m.range.last + 1
            var slice = raw.subSequence(m.range.first, end).toString()
            slice = trailTrim.replace(slice, "")
            end = m.range.first + slice.length
            val safe = ExternalImageUrlPolicy.httpsUrl(slice) ?: continue
            if (isBlockedHost(safe)) continue
            out.add(Match(safe, m.range.first, end))
        }
        return out
    }

    fun firstHttpsUrl(raw: CharSequence): String? = findAll(raw).firstOrNull()?.url

    /** 在已有 Span 上叠加可点链接（不破坏 Markdown / 剧透）。 */
    fun linkify(source: CharSequence, underlineColor: Int? = null): CharSequence {
        val matches = findAll(source)
        if (matches.isEmpty()) return source
        val out = source as? SpannableStringBuilder ?: SpannableStringBuilder(source)
        for (m in matches) {
            if (m.start < 0 || m.end > out.length || m.end <= m.start) continue
            // 避免与已有 ChatHttpsUrlSpan 重叠重复
            val existing = out.getSpans(m.start, m.end, ChatHttpsUrlSpan::class.java)
            if (existing.isNotEmpty()) continue
            out.setSpan(
                ChatHttpsUrlSpan(m.url, underlineColor),
                m.start,
                m.end,
                Spannable.SPAN_EXCLUSIVE_EXCLUSIVE,
            )
        }
        return out
    }

    private fun isBlockedHost(url: String): Boolean {
        val host = runCatching { java.net.URI(url).host?.lowercase() }.getOrNull() ?: return true
        if (host == "localhost" || host.endsWith(".localhost") || host.endsWith(".local")) return true
        if (host == "0.0.0.0" || host == "::1") return true
        // 字面量私网 / 链路本地
        val ipv4 = Regex("""^(\d{1,3})\.(\d{1,3})\.(\d{1,3})\.(\d{1,3})$""").matchEntire(host)
        if (ipv4 != null) {
            val a = ipv4.groupValues[1].toInt()
            val b = ipv4.groupValues[2].toInt()
            if (a == 10 || a == 127 || a == 0) return true
            if (a == 192 && b == 168) return true
            if (a == 172 && b in 16..31) return true
            if (a == 169 && b == 254) return true
        }
        return false
    }
}

/** 点击由气泡手势统一处理，避免与剧透/复制抢 Touch。 */
class ChatHttpsUrlSpan(
    val url: String,
    private val underlineColor: Int? = null,
) : ClickableSpan() {
    override fun onClick(widget: View) = Unit

    override fun updateDrawState(ds: TextPaint) {
        ds.isUnderlineText = true
        if (underlineColor != null) {
            ds.color = underlineColor
        }
    }
}
