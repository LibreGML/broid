package ge.mo.lin.feature.mine

import android.graphics.Color
import android.graphics.Typeface
import android.text.Spannable
import android.text.SpannableStringBuilder
import android.text.style.AbsoluteSizeSpan
import android.text.style.LeadingMarginSpan
import android.text.style.RelativeSizeSpan
import android.text.style.StrikethroughSpan
import android.text.style.StyleSpan
import android.text.style.TypefaceSpan

/**
 * 私聊气泡有限 Markdown（Telegram 风格子集）。
 *
 * **仅支持**三种语法，其它一律当纯文本：
 * 1. 粗体：`**文字**`（内容非空）
 * 2. 删除线：`~~文字~~`（内容非空）
 * 3. 代码块：\`\`\` … \`\`\`（整块小圆角底，与正文留白）
 *
 * 发送侧仍发原文；仅接收/展示端渲染。
 */
object ChatLimitedMarkdown {

    fun looksLike(raw: String): Boolean {
        if (raw.isEmpty()) return false
        return raw.contains("**") || raw.contains("~~") || raw.contains("```")
    }

    fun render(raw: String, outgoing: Boolean = false, density: Float = 3f): CharSequence {
        if (!looksLike(raw)) return raw
        val out = SpannableStringBuilder()
        var i = 0
        val n = raw.length
        while (i < n) {
            if (raw.startsWith("```", i)) {
                val fence = parseFence(raw, i)
                if (fence != null) {
                    appendCode(out, fence.content, outgoing, density)
                    i = fence.end
                    continue
                }
                out.append("```")
                i += 3
                continue
            }
            val nextFence = raw.indexOf("```", i).let { if (it < 0) n else it }
            appendInline(out, raw, i, nextFence)
            i = nextFence
        }
        return out
    }

    private data class Fence(val content: String, val end: Int)

    private fun parseFence(s: String, start: Int): Fence? {
        if (!s.startsWith("```", start)) return null
        val afterOpen = start + 3
        val close = s.indexOf("```", afterOpen)
        if (close < 0) return null
        val region = s.substring(afterOpen, close)
        val nl = region.indexOf('\n')
        val content = if (nl < 0) {
            region
        } else {
            var body = region.substring(nl + 1)
            if (body.endsWith("\n")) body = body.dropLast(1)
            body
        }
        return Fence(content, close + 3)
    }

    /**
     * 块内居中：上=下、左=右。
     * 左用 LeadingMargin，右用等宽占位；复制图标画在上垫行区域内。
     */
    private fun appendCode(
        out: SpannableStringBuilder,
        code: String,
        outgoing: Boolean,
        density: Float,
    ) {
        val dens = density.coerceAtLeast(1f)
        if (out.isNotEmpty() && out.last() != '\n') out.append('\n')

        val padH = (PAD_H_DP * dens).toInt().coerceAtLeast(1)
        val body = code.trim('\n').ifEmpty { " " }
        val start = out.length
        appendPadLine(out, PAD_V_DP) // 上
        out.append('\n')
        val bodyStart = out.length
        appendCodeBody(out, body, padH)
        val bodyEnd = out.length
        if (out.isNotEmpty() && out.last() != '\n') out.append('\n')
        appendPadLine(out, PAD_V_DP) // 下（独立一行，与上同高）
        val end = out.length

        val radius = RADIUS_DP * dens
        val bg = if (outgoing) Color.argb(64, 0, 0, 0) else Color.argb(22, 0, 0, 0)
        val iconTint = if (outgoing) Color.argb(220, 255, 255, 255) else Color.argb(180, 40, 40, 40)

        if (bodyEnd > bodyStart) {
            out.setSpan(TypefaceSpan("monospace"), bodyStart, bodyEnd, Spannable.SPAN_EXCLUSIVE_EXCLUSIVE)
            out.setSpan(RelativeSizeSpan(0.92f), bodyStart, bodyEnd, Spannable.SPAN_EXCLUSIVE_EXCLUSIVE)
            out.setSpan(
                LeadingMarginSpan.Standard(padH, padH),
                bodyStart,
                bodyEnd,
                Spannable.SPAN_EXCLUSIVE_EXCLUSIVE,
            )
        }
        out.setSpan(
            ChatCodeBlockSpan(
                backgroundColor = bg,
                radiusPx = radius,
                padVPx = 0f,
                code = body,
                iconTint = iconTint,
            ),
            start,
            end,
            Spannable.SPAN_EXCLUSIVE_EXCLUSIVE,
        )
    }

    private fun appendCodeBody(out: SpannableStringBuilder, body: String, padPx: Int) {
        val lines = body.split('\n')
        for (index in lines.indices) {
            out.append(lines[index])
            // 右侧与左侧 LeadingMargin 等宽
            val s = out.length
            out.append(' ')
            out.setSpan(ChatCodeRightPadSpan(padPx), s, s + 1, Spannable.SPAN_EXCLUSIVE_EXCLUSIVE)
            if (index < lines.lastIndex) out.append('\n')
        }
    }

    private fun appendPadLine(out: SpannableStringBuilder, dp: Float) {
        val s = out.length
        out.append('\u00A0')
        out.setSpan(
            AbsoluteSizeSpan(dp.toInt().coerceAtLeast(4), true),
            s,
            s + 1,
            Spannable.SPAN_EXCLUSIVE_EXCLUSIVE,
        )
    }

    private fun appendInline(out: SpannableStringBuilder, s: String, from: Int, to: Int) {
        var i = from
        while (i < to) {
            when {
                s.startsWith("**", i) -> {
                    val close = findClose(s, i + 2, "**", to)
                    if (close >= 0) {
                        val innerStart = out.length
                        appendStrikeOnly(out, s, i + 2, close)
                        if (out.length > innerStart) {
                            out.setSpan(
                                StyleSpan(Typeface.BOLD),
                                innerStart,
                                out.length,
                                Spannable.SPAN_EXCLUSIVE_EXCLUSIVE,
                            )
                        }
                        i = close + 2
                    } else {
                        out.append(s[i])
                        i++
                    }
                }
                s.startsWith("~~", i) -> {
                    val close = findClose(s, i + 2, "~~", to)
                    if (close >= 0) {
                        val innerStart = out.length
                        appendBoldOnly(out, s, i + 2, close)
                        if (out.length > innerStart) {
                            out.setSpan(
                                StrikethroughSpan(),
                                innerStart,
                                out.length,
                                Spannable.SPAN_EXCLUSIVE_EXCLUSIVE,
                            )
                        }
                        i = close + 2
                    } else {
                        out.append(s[i])
                        i++
                    }
                }
                else -> {
                    out.append(s[i])
                    i++
                }
            }
        }
    }

    private fun findClose(s: String, openEnd: Int, marker: String, to: Int): Int {
        var from = openEnd
        while (from < to) {
            val c = s.indexOf(marker, from)
            if (c < 0 || c >= to) return -1
            if (c > openEnd) return c
            from = c + 1
        }
        return -1
    }

    private fun appendBoldOnly(out: SpannableStringBuilder, s: String, from: Int, to: Int) {
        var i = from
        while (i < to) {
            if (s.startsWith("**", i)) {
                val close = findClose(s, i + 2, "**", to)
                if (close >= 0) {
                    val start = out.length
                    out.append(s, i + 2, close)
                    if (out.length > start) {
                        out.setSpan(
                            StyleSpan(Typeface.BOLD),
                            start,
                            out.length,
                            Spannable.SPAN_EXCLUSIVE_EXCLUSIVE,
                        )
                    }
                    i = close + 2
                    continue
                }
            }
            out.append(s[i])
            i++
        }
    }

    private fun appendStrikeOnly(out: SpannableStringBuilder, s: String, from: Int, to: Int) {
        var i = from
        while (i < to) {
            if (s.startsWith("~~", i)) {
                val close = findClose(s, i + 2, "~~", to)
                if (close >= 0) {
                    val start = out.length
                    out.append(s, i + 2, close)
                    if (out.length > start) {
                        out.setSpan(
                            StrikethroughSpan(),
                            start,
                            out.length,
                            Spannable.SPAN_EXCLUSIVE_EXCLUSIVE,
                        )
                    }
                    i = close + 2
                    continue
                }
            }
            out.append(s[i])
            i++
        }
    }

    private const val RADIUS_DP = 8f
    private const val PAD_H_DP = 12f
    /** 上=下；略高于图标，复制键落在上垫行内不压字 */
    private const val PAD_V_DP = 16f
}
