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
 * **仅支持**：
 * 1. 粗体：`**文字**`
 * 2. 删除线：`~~文字~~`
 * 3. 剧透遮罩：`||文字||`（点按揭开）
 * 4. 行内代码：\`文字\`（成对、不跨行；内部不再解析其它标记）
 * 5. 代码块：\`\`\` … \`\`\`
 * 6. GFM 表格（严门禁，失败整块回退纯文本）
 *
 * 发送侧仍发原文；仅接收/展示端渲染。
 */
object ChatLimitedMarkdown {

    enum class Align { LEFT, CENTER, RIGHT }

    data class TableData(
        val headers: List<CharSequence>,
        val aligns: List<Align>,
        val rows: List<List<CharSequence>>,
    )

    sealed class Segment {
        data class Text(val content: CharSequence) : Segment()
        data class Table(val data: TableData) : Segment()
    }

    private val sepCellRegex = Regex("^:?-{3,}:?$")
    /** 疑似分隔行：含 | 与至少三段 --- */
    private val looksLikeSepLine = Regex("""\|[ \t]*:?-{3,}:?[ \t]*\|""")

    fun looksLike(raw: String): Boolean {
        if (raw.isEmpty()) return false
        return raw.contains("**") ||
            raw.contains("~~") ||
            raw.contains("||") ||
            raw.contains("```") ||
            hasPairedBacktick(raw) ||
            looksLikeSepLine.containsMatchIn(raw)
    }

    /** 至少两枚 ` 才进解析，单反引号不当 Markdown，避免误伤。 */
    private fun hasPairedBacktick(raw: String): Boolean {
        val first = raw.indexOf('`')
        if (first < 0) return false
        return raw.indexOf('`', first + 1) >= 0
    }

    fun hasTable(raw: String): Boolean =
        looksLikeSepLine.containsMatchIn(raw) && tableBlocks(raw).isNotEmpty()

    /**
     * 剥离代码围栏后严门禁扫表（无 Span，便于 JVM 单测）。
     */
    fun tableBlocks(raw: String): List<RawTable> {
        if (!looksLikeSepLine.containsMatchIn(raw)) return emptyList()
        val out = ArrayList<RawTable>()
        for (chunk in splitByFences(raw)) {
            if (chunk.isFence) continue
            val lines = chunk.content.replace("\r\n", "\n").replace('\r', '\n').split('\n')
            var i = 0
            while (i < lines.size) {
                val parsed = tryParseTable(lines, i)
                if (parsed != null) {
                    out.add(parsed.first)
                    i = parsed.second
                } else {
                    i++
                }
            }
        }
        return out
    }

    /**
     * 引用/搜索降级：表格压成一行摘要，避免嵌套滚动。
     */
    fun flattenForPreview(raw: String, outgoing: Boolean = false, density: Float = 3f): CharSequence {
        if (!looksLike(raw)) return raw
        if (!looksLikeSepLine.containsMatchIn(raw)) {
            return renderInlineAndCode(raw, outgoing, density)
        }
        val segs = segments(raw, outgoing, density)
        if (segs.none { it is Segment.Table }) {
            return renderInlineAndCode(raw, outgoing, density)
        }
        return flattenSegments(segs)
    }

    private fun flattenSegments(segs: List<Segment>): CharSequence {
        val out = SpannableStringBuilder()
        for (seg in segs) {
            when (seg) {
                is Segment.Text -> {
                    if (seg.content.isNotEmpty()) {
                        if (out.isNotEmpty()) out.append('\n')
                        out.append(seg.content)
                    }
                }
                is Segment.Table -> {
                    if (out.isNotEmpty()) out.append('\n')
                    val headers = seg.data.headers.joinToString(" · ") { it.toString().trim() }
                    val first = seg.data.rows.firstOrNull()
                        ?.joinToString(" · ") { it.toString().trim() }
                        .orEmpty()
                    out.append(headers)
                    if (first.isNotBlank()) {
                        out.append(" · ")
                        out.append(first)
                    }
                    if (seg.data.rows.size > 1) out.append("…")
                }
            }
        }
        return out
    }

    fun segments(
        raw: String,
        outgoing: Boolean = false,
        density: Float = 3f,
    ): List<Segment> {
        if (raw.isEmpty()) return listOf(Segment.Text(""))
        if (!looksLike(raw)) return listOf(Segment.Text(raw))

        // 先切成「代码块 / 非代码」块，再仅在非代码区扫表
        val chunks = splitByFences(raw)
        val result = ArrayList<Segment>()
        val textBuf = StringBuilder()

        fun flushText() {
            if (textBuf.isEmpty()) return
            val piece = textBuf.toString()
            textBuf.clear()
            // 非代码文本内再拆表
            result.addAll(splitTextWithTables(piece, outgoing, density))
        }

        for (chunk in chunks) {
            if (chunk.isFence) {
                flushText()
                val out = SpannableStringBuilder()
                appendCode(out, chunk.content, outgoing, density)
                // 保留围栏外的换行感：前后若需由调用方拼接；这里只放代码渲染
                result.add(Segment.Text(out))
            } else {
                textBuf.append(chunk.content)
            }
        }
        flushText()
        return mergeAdjacentText(result)
    }

    fun render(raw: String, outgoing: Boolean = false, density: Float = 3f): CharSequence {
        if (!looksLike(raw)) return raw
        // 无表：保持旧路径纯 Spannable；有表：flatten（调用方应优先 segments）
        if (!looksLikeSepLine.containsMatchIn(raw)) {
            return renderInlineAndCode(raw, outgoing, density)
        }
        val segs = segments(raw, outgoing, density)
        if (segs.none { it is Segment.Table }) {
            return renderInlineAndCode(raw, outgoing, density)
        }
        return flattenSegments(segs)
    }

    private data class FenceChunk(val content: String, val isFence: Boolean)

    private fun splitByFences(raw: String): List<FenceChunk> {
        val out = ArrayList<FenceChunk>()
        var i = 0
        val n = raw.length
        while (i < n) {
            val nextFence = raw.indexOf("```", i).let { if (it < 0) n else it }
            if (nextFence > i) {
                out.add(FenceChunk(raw.substring(i, nextFence), isFence = false))
                i = nextFence
                continue
            }
            if (i >= n) break
            val fence = parseFence(raw, i)
            if (fence != null) {
                out.add(FenceChunk(fence.content, isFence = true))
                i = fence.end
            } else {
                // 不成对 ```：吃掉三个反引号当普通文本
                out.add(FenceChunk("```", isFence = false))
                i += 3
            }
        }
        return out
    }

    private fun splitTextWithTables(
        text: String,
        outgoing: Boolean,
        density: Float,
    ): List<Segment> {
        if (text.isEmpty()) return emptyList()
        if (!looksLikeSepLine.containsMatchIn(text)) {
            return listOf(Segment.Text(renderInlineOnly(text, outgoing)))
        }
        val lines = text.replace("\r\n", "\n").replace('\r', '\n').split('\n')
        val segs = ArrayList<Segment>()
        val buf = ArrayList<String>()
        var i = 0
        while (i < lines.size) {
            val table = tryParseTable(lines, i)
            if (table != null) {
                if (buf.isNotEmpty()) {
                    segs.add(Segment.Text(renderInlineOnly(buf.joinToString("\n"), outgoing)))
                    buf.clear()
                }
                val (data, next) = table
                val headers = data.rawHeaders.map { renderInlineOnly(it, outgoing) }
                val rows = data.rawRows.map { row -> row.map { renderInlineOnly(it, outgoing) } }
                segs.add(
                    Segment.Table(
                        TableData(headers = headers, aligns = data.aligns, rows = rows),
                    ),
                )
                i = next
            } else {
                buf.add(lines[i])
                i++
            }
        }
        if (buf.isNotEmpty()) {
            segs.add(Segment.Text(renderInlineOnly(buf.joinToString("\n"), outgoing)))
        }
        return segs
    }

    /** 原始单元格字符串（未跑 inline）；单测门禁用。 */
    data class RawTable(
        val rawHeaders: List<String>,
        val aligns: List<Align>,
        val rawRows: List<List<String>>,
    )

    /**
     * 严门禁：失败返回 null（整块不当表）。
     * @return table + next line index（表结束后的第一行）
     */
    fun tryParseTable(lines: List<String>, start: Int = 0): Pair<RawTable, Int>? {
        if (start + 2 >= lines.size) return null
        val headerCells = parseRow(lines[start]) ?: return null
        val sepCells = parseRow(lines[start + 1]) ?: return null
        val cols = headerCells.size
        if (cols !in MIN_COLS..MAX_COLS) return null
        if (sepCells.size != cols) return null
        val aligns = ArrayList<Align>(cols)
        for (cell in sepCells) {
            val t = cell.trim()
            if (!sepCellRegex.matches(t)) return null
            aligns.add(
                when {
                    t.startsWith(":") && t.endsWith(":") -> Align.CENTER
                    t.endsWith(":") -> Align.RIGHT
                    else -> Align.LEFT
                },
            )
        }
        val rows = ArrayList<List<String>>()
        var i = start + 2
        while (i < lines.size) {
            val row = parseRow(lines[i]) ?: break
            if (row.size != cols) {
                // 列数不一致：整块拒绝（不半渲染）
                return null
            }
            if (rows.size >= MAX_DATA_ROWS) {
                // 超行：拒绝整块
                return null
            }
            rows.add(row)
            i++
        }
        if (rows.isEmpty()) return null
        return RawTable(headerCells, aligns, rows) to i
    }

    /** 要求 trim 后以 | 开头且以 | 结尾，至少 2 列。兼容 CRLF。 */
    private fun parseRow(line: String): List<String>? {
        val t = line.trim().trimEnd('\r')
        if (t.length < 3) return null
        if (!t.startsWith('|') || !t.endsWith('|')) return null
        val inner = t.substring(1, t.length - 1)
        // 先保护 ||遮罩||，避免单元格内双竖线被当成列分隔
        val held = ArrayList<String>()
        val masked = buildString {
            var i = 0
            while (i < inner.length) {
                if (inner.startsWith("||", i)) {
                    val close = inner.indexOf("||", i + 2)
                    if (close >= 0) {
                        val token = "\uE000${held.size}\uE001"
                        held.add(inner.substring(i, close + 2))
                        append(token)
                        i = close + 2
                        continue
                    }
                }
                append(inner[i])
                i++
            }
        }
        val parts = masked.split('|').map { cell ->
            var c = cell.trim().trimEnd('\r')
            held.forEachIndexed { idx, raw ->
                c = c.replace("\uE000${idx}\uE001", raw)
            }
            c
        }
        if (parts.size < MIN_COLS) return null
        return parts
    }

    private fun mergeAdjacentText(segs: List<Segment>): List<Segment> {
        if (segs.size <= 1) return segs
        val out = ArrayList<Segment>()
        val buf = SpannableStringBuilder()
        fun flush() {
            if (buf.isEmpty()) return
            out.add(Segment.Text(SpannableStringBuilder(buf)))
            buf.clear()
        }
        for (seg in segs) {
            when (seg) {
                is Segment.Text -> buf.append(seg.content)
                is Segment.Table -> {
                    flush()
                    out.add(seg)
                }
            }
        }
        flush()
        return out
    }

    private fun renderInlineAndCode(raw: String, outgoing: Boolean, density: Float): CharSequence {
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
            appendInline(out, raw, i, nextFence, outgoing)
            i = nextFence
        }
        return out
    }

    private fun renderInlineOnly(s: String, outgoing: Boolean): CharSequence {
        if (!s.contains("**") && !s.contains("~~") && !s.contains("||") && !hasPairedBacktick(s)) {
            return s
        }
        val out = SpannableStringBuilder()
        appendInline(out, s, 0, s.length, outgoing)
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
        appendPadLine(out, PAD_V_DP)
        out.append('\n')
        val bodyStart = out.length
        appendCodeBody(out, body, padH)
        val bodyEnd = out.length
        if (out.isNotEmpty() && out.last() != '\n') out.append('\n')
        appendPadLine(out, PAD_V_DP)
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

    /**
     * 尝试消费一行内代码 \`…\`。
     * @return 消费后的新下标；未识别则 null（含三反引号开头，留给字面量/` ``` ` 上层）
     */
    private fun tryAppendInlineCode(
        out: SpannableStringBuilder,
        s: String,
        i: Int,
        to: Int,
        outgoing: Boolean,
    ): Int? {
        if (i >= to || s[i] != '`') return null
        // 三反引号不是行内代码
        if (i + 2 < to && s[i + 1] == '`' && s[i + 2] == '`') return null
        val close = findInlineCodeClose(s, i + 1, to)
        return when {
            close >= 0 && hasInlineCodeContent(s, i + 1, close) -> {
                val start = out.length
                // 内部一律字面量，不再解析 ** / ~~ / ||
                out.append(s, i + 1, close)
                applyInlineCodeSpans(out, start, out.length, outgoing, s.substring(i + 1, close))
                close + 1
            }
            // 成对但无有效内容：整段当字面量，避免吞掉单个 ` 误配后面的 `
            close >= 0 -> {
                out.append(s, i, close + 1)
                close + 1
            }
            else -> null
        }
    }

    private fun findInlineCodeClose(s: String, openEnd: Int, to: Int): Int {
        var i = openEnd
        while (i < to) {
            when (s[i]) {
                '\n', '\r' -> return -1 // 不跨行
                '`' -> return i
            }
            i++
        }
        return -1
    }

    private fun hasInlineCodeContent(s: String, from: Int, to: Int): Boolean {
        if (to <= from) return false
        if (to - from > MAX_INLINE_CODE_CHARS) return false
        var any = false
        for (j in from until to) {
            val ch = s[j]
            if (ch == '\n' || ch == '\r') return false
            if (!ch.isWhitespace()) any = true
        }
        return any
    }

    private fun applyInlineCodeSpans(
        out: SpannableStringBuilder,
        start: Int,
        end: Int,
        outgoing: Boolean,
        code: String,
    ) {
        if (end <= start) return
        out.setSpan(
            ChatInlineCodeSpan(ChatInlineCodeSpan.backgroundColor(outgoing), code),
            start,
            end,
            Spannable.SPAN_EXCLUSIVE_EXCLUSIVE,
        )
    }

    private fun appendInline(
        out: SpannableStringBuilder,
        s: String,
        from: Int,
        to: Int,
        outgoing: Boolean,
    ) {
        var i = from
        while (i < to) {
            val afterCode = tryAppendInlineCode(out, s, i, to, outgoing)
            if (afterCode != null) {
                i = afterCode
                continue
            }
            when {
                s.startsWith("||", i) -> {
                    val close = findClose(s, i + 2, "||", to)
                    when {
                        close >= 0 && hasSpoilerContent(s, i + 2, close) -> {
                            val innerStart = out.length
                            // 遮罩内允许粗体/删除线/行内代码，不再嵌套遮罩
                            appendBoldAndStrike(out, s, i + 2, close, outgoing)
                            if (out.length > innerStart) {
                                val plain = out.subSequence(innerStart, out.length).toString()
                                out.setSpan(
                                    ChatSpoilerSpan(
                                        particleRgb = ChatSpoilerSpan.particleRgb(outgoing),
                                        plainText = plain,
                                    ),
                                    innerStart,
                                    out.length,
                                    Spannable.SPAN_EXCLUSIVE_EXCLUSIVE,
                                )
                            }
                            i = close + 2
                        }
                        // 成对但无有效内容（空/纯空白）：整段当字面量，避免只吞一个 | 误匹配后续 ||
                        close >= 0 -> {
                            out.append(s, i, close + 2)
                            i = close + 2
                        }
                        else -> {
                            out.append(s[i])
                            i++
                        }
                    }
                }
                s.startsWith("**", i) -> {
                    val close = findClose(s, i + 2, "**", to)
                    if (close >= 0) {
                        val innerStart = out.length
                        appendStrikeAndSpoiler(out, s, i + 2, close, outgoing)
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
                        appendBoldAndSpoiler(out, s, i + 2, close, outgoing)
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
                    // 未配对的单个 ` 走这里当字面量
                    out.append(s[i])
                    i++
                }
            }
        }
    }

    private fun findClose(s: String, openEnd: Int, marker: String, to: Int): Int {
        // openEnd 起即可闭合（|||| → 空内容对），勿要求 c > openEnd 否则会吞到更后面的 ||
        var from = openEnd
        while (from < to) {
            val c = s.indexOf(marker, from)
            if (c < 0 || c >= to) return -1
            if (c >= openEnd) return c
            from = c + 1
        }
        return -1
    }

    /** 遮罩内容至少 1 个非空白字符，且同段内（不含换行）。 */
    private fun hasSpoilerContent(s: String, from: Int, to: Int): Boolean {
        if (to <= from) return false
        if (to - from > MAX_SPOILER_CHARS) return false
        var any = false
        for (i in from until to) {
            val ch = s[i]
            if (ch == '\n' || ch == '\r') return false
            if (!ch.isWhitespace()) any = true
        }
        return any
    }

    private fun appendBoldAndStrike(
        out: SpannableStringBuilder,
        s: String,
        from: Int,
        to: Int,
        outgoing: Boolean,
    ) {
        var i = from
        while (i < to) {
            val afterCode = tryAppendInlineCode(out, s, i, to, outgoing)
            if (afterCode != null) {
                i = afterCode
                continue
            }
            when {
                s.startsWith("**", i) -> {
                    val close = findClose(s, i + 2, "**", to)
                    if (close >= 0) {
                        val start = out.length
                        appendStrikeOnly(out, s, i + 2, close, outgoing)
                        if (out.length > start) {
                            out.setSpan(
                                StyleSpan(Typeface.BOLD),
                                start,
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
                        val start = out.length
                        appendBoldOnly(out, s, i + 2, close, outgoing)
                        if (out.length > start) {
                            out.setSpan(
                                StrikethroughSpan(),
                                start,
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

    private fun appendBoldAndSpoiler(
        out: SpannableStringBuilder,
        s: String,
        from: Int,
        to: Int,
        outgoing: Boolean,
    ) {
        var i = from
        while (i < to) {
            val afterCode = tryAppendInlineCode(out, s, i, to, outgoing)
            if (afterCode != null) {
                i = afterCode
                continue
            }
            when {
                s.startsWith("||", i) -> {
                    val close = findClose(s, i + 2, "||", to)
                    when {
                        close >= 0 && hasSpoilerContent(s, i + 2, close) -> {
                            val start = out.length
                            appendBoldOnly(out, s, i + 2, close, outgoing)
                            if (out.length > start) {
                                val plain = out.subSequence(start, out.length).toString()
                                out.setSpan(
                                    ChatSpoilerSpan(
                                        particleRgb = ChatSpoilerSpan.particleRgb(outgoing),
                                        plainText = plain,
                                    ),
                                    start,
                                    out.length,
                                    Spannable.SPAN_EXCLUSIVE_EXCLUSIVE,
                                )
                            }
                            i = close + 2
                        }
                        close >= 0 -> {
                            out.append(s, i, close + 2)
                            i = close + 2
                        }
                        else -> {
                            out.append(s[i])
                            i++
                        }
                    }
                }
                s.startsWith("**", i) -> {
                    val close = findClose(s, i + 2, "**", to)
                    if (close >= 0) {
                        val start = out.length
                        tryAppendInlineCodeRange(out, s, i + 2, close, outgoing)
                        if (out.length > start) {
                            out.setSpan(
                                StyleSpan(Typeface.BOLD),
                                start,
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

    private fun appendStrikeAndSpoiler(
        out: SpannableStringBuilder,
        s: String,
        from: Int,
        to: Int,
        outgoing: Boolean,
    ) {
        var i = from
        while (i < to) {
            val afterCode = tryAppendInlineCode(out, s, i, to, outgoing)
            if (afterCode != null) {
                i = afterCode
                continue
            }
            when {
                s.startsWith("||", i) -> {
                    val close = findClose(s, i + 2, "||", to)
                    when {
                        close >= 0 && hasSpoilerContent(s, i + 2, close) -> {
                            val start = out.length
                            appendStrikeOnly(out, s, i + 2, close, outgoing)
                            if (out.length > start) {
                                val plain = out.subSequence(start, out.length).toString()
                                out.setSpan(
                                    ChatSpoilerSpan(
                                        particleRgb = ChatSpoilerSpan.particleRgb(outgoing),
                                        plainText = plain,
                                    ),
                                    start,
                                    out.length,
                                    Spannable.SPAN_EXCLUSIVE_EXCLUSIVE,
                                )
                            }
                            i = close + 2
                        }
                        close >= 0 -> {
                            out.append(s, i, close + 2)
                            i = close + 2
                        }
                        else -> {
                            out.append(s[i])
                            i++
                        }
                    }
                }
                s.startsWith("~~", i) -> {
                    val close = findClose(s, i + 2, "~~", to)
                    if (close >= 0) {
                        val start = out.length
                        tryAppendInlineCodeRange(out, s, i + 2, close, outgoing)
                        if (out.length > start) {
                            out.setSpan(
                                StrikethroughSpan(),
                                start,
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

    /** 仅解析行内代码，其余字面量（用于粗体/删除线叶节点）。 */
    private fun tryAppendInlineCodeRange(
        out: SpannableStringBuilder,
        s: String,
        from: Int,
        to: Int,
        outgoing: Boolean,
    ) {
        var i = from
        while (i < to) {
            val afterCode = tryAppendInlineCode(out, s, i, to, outgoing)
            if (afterCode != null) {
                i = afterCode
                continue
            }
            out.append(s[i])
            i++
        }
    }

    private fun appendBoldOnly(
        out: SpannableStringBuilder,
        s: String,
        from: Int,
        to: Int,
        outgoing: Boolean,
    ) {
        var i = from
        while (i < to) {
            val afterCode = tryAppendInlineCode(out, s, i, to, outgoing)
            if (afterCode != null) {
                i = afterCode
                continue
            }
            if (s.startsWith("**", i)) {
                val close = findClose(s, i + 2, "**", to)
                if (close >= 0) {
                    val start = out.length
                    tryAppendInlineCodeRange(out, s, i + 2, close, outgoing)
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

    private fun appendStrikeOnly(
        out: SpannableStringBuilder,
        s: String,
        from: Int,
        to: Int,
        outgoing: Boolean,
    ) {
        var i = from
        while (i < to) {
            val afterCode = tryAppendInlineCode(out, s, i, to, outgoing)
            if (afterCode != null) {
                i = afterCode
                continue
            }
            if (s.startsWith("~~", i)) {
                val close = findClose(s, i + 2, "~~", to)
                if (close >= 0) {
                    val start = out.length
                    tryAppendInlineCodeRange(out, s, i + 2, close, outgoing)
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

    private const val MIN_COLS = 2
    private const val MAX_COLS = 6
    private const val MAX_DATA_ROWS = 20
    private const val MAX_SPOILER_CHARS = 200
    private const val MAX_INLINE_CODE_CHARS = 200
    private const val RADIUS_DP = 8f
    private const val PAD_H_DP = 12f
    private const val PAD_V_DP = 16f
}
