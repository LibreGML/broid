package ge.mo.lin.common.security

/**
 * Aho–Corasick matcher with evasion hardening:
 * - NFKC + fullwidth ASCII fold + lowercase
 * - skips noise (spaces / punctuation / zero-width) between significant chars
 * - ASCII words of length ≤ 3 require non-alnum boundaries (avoids "have"→"av")
 * - dictionary entries shorter than 2 significant chars are ignored
 */
class SensitiveWordEngine private constructor(
    private val root: Node,
) {
    fun contains(text: CharSequence): Boolean = firstMatch(text) != null

    fun mask(text: CharSequence, maskChar: Char = '*'): String {
        if (text.isEmpty()) return text.toString()
        val hits = findMatches(text)
        if (hits.isEmpty()) return text.toString()
        val chars = text.toString().toCharArray()
        for (range in hits) {
            for (i in range) {
                if (i in chars.indices) chars[i] = maskChar
            }
        }
        return String(chars)
    }

    fun findMatches(text: CharSequence): List<IntRange> {
        if (text.isEmpty()) return emptyList()
        val compressed = compress(text)
        if (compressed.chars.isEmpty()) return emptyList()
        val rawHits = ArrayList<IntRange>()
        var node = root
        for (i in compressed.chars.indices) {
            val ch = compressed.chars[i]
            while (node !== root && node.next[ch] == null) {
                node = node.fail ?: root
            }
            node = node.next[ch] ?: root
            var emit: Node? = node
            while (emit != null) {
                if (emit.wordLen > 0) {
                    val startSig = i - emit.wordLen + 1
                    if (startSig >= 0 && asciiBoundaryOk(text, compressed, startSig, i, emit.asciiShort)) {
                        val origStart = compressed.origin[startSig]
                        val origEnd = compressed.origin[i]
                        if (origStart in text.indices && origEnd in text.indices) {
                            rawHits.add(origStart..origEnd)
                        }
                    }
                }
                emit = emit.out
            }
        }
        return mergeRanges(rawHits)
    }

    fun firstMatch(text: CharSequence): IntRange? = findMatches(text).firstOrNull()

    private class Node {
        val next = HashMap<Char, Node>(4)
        var fail: Node? = null
        /** Emit chain for overlapping dictionary hits. */
        var out: Node? = null
        var wordLen: Int = 0
        var asciiShort: Boolean = false
    }

    private class Compressed(val chars: CharArray, val origin: IntArray)

    companion object {
        private val noiseClasses = listOf(
            Character.SPACE_SEPARATOR,
            Character.LINE_SEPARATOR,
            Character.PARAGRAPH_SEPARATOR,
            Character.CONTROL,
            Character.FORMAT,
            Character.CONNECTOR_PUNCTUATION,
            Character.DASH_PUNCTUATION,
            Character.START_PUNCTUATION,
            Character.END_PUNCTUATION,
            Character.INITIAL_QUOTE_PUNCTUATION,
            Character.FINAL_QUOTE_PUNCTUATION,
            Character.OTHER_PUNCTUATION,
            Character.MATH_SYMBOL,
            Character.CURRENCY_SYMBOL,
            Character.MODIFIER_SYMBOL,
            Character.OTHER_SYMBOL,
        ).map { it.toInt() }.toHashSet()

        fun build(words: Sequence<String>): SensitiveWordEngine {
            val root = Node()
            for (raw in words) {
                val normalized = normalizeWord(raw) ?: continue
                var node = root
                for (ch in normalized.chars) {
                    node = node.next.getOrPut(ch) { Node() }
                }
                if (normalized.chars.size > node.wordLen) {
                    node.wordLen = normalized.chars.size
                    node.asciiShort = normalized.asciiShort
                } else if (normalized.chars.size == node.wordLen) {
                    node.asciiShort = node.asciiShort || normalized.asciiShort
                }
            }
            buildFail(root)
            return SensitiveWordEngine(root)
        }

        fun build(words: Iterable<String>): SensitiveWordEngine = build(words.asSequence())

        private data class NormWord(val chars: CharArray, val asciiShort: Boolean)

        private fun normalizeWord(raw: String): NormWord? {
            val folded = fold(raw)
            val buf = ArrayList<Char>(folded.length)
            var i = 0
            while (i < folded.length) {
                val cp = Character.codePointAt(folded, i)
                i += Character.charCount(cp)
                if (cp <= 0xFFFF) {
                    val ch = cp.toChar()
                    if (!isNoise(ch)) buf.add(ch)
                }
            }
            if (buf.size < 2) return null
            val chars = buf.toCharArray()
            val asciiShort = chars.size <= 3 && chars.all { it.code < 128 && isAsciiAlnum(it) }
            return NormWord(chars, asciiShort)
        }

        private fun buildFail(root: Node) {
            val q = ArrayDeque<Node>()
            for (child in root.next.values) {
                child.fail = root
                q.add(child)
            }
            while (q.isNotEmpty()) {
                val current = q.removeFirst()
                for ((ch, next) in current.next) {
                    q.add(next)
                    var f = current.fail
                    while (f != null && f !== root && f.next[ch] == null) {
                        f = f.fail
                    }
                    next.fail = when {
                        f == null -> root
                        f === current -> root
                        else -> f.next[ch] ?: root
                    }
                    if (next.fail === next) next.fail = root
                    val fail = next.fail
                    next.out = when {
                        fail == null || fail === root -> null
                        fail.wordLen > 0 -> fail
                        else -> fail.out
                    }
                }
            }
        }

        fun fold(input: CharSequence): String {
            val nfkc = java.text.Normalizer.normalize(input, java.text.Normalizer.Form.NFKC)
            val sb = StringBuilder(nfkc.length)
            var i = 0
            while (i < nfkc.length) {
                val cp = Character.codePointAt(nfkc, i)
                i += Character.charCount(cp)
                val mapped = when {
                    cp in 0xFF01..0xFF5E -> cp - 0xFEE0
                    else -> cp
                }
                if (mapped <= 0xFFFF) {
                    var ch = mapped.toChar()
                    if (ch in 'A'..'Z') ch = ch.lowercaseChar()
                    sb.append(ch)
                }
            }
            return sb.toString()
        }

        fun isNoise(ch: Char): Boolean {
            if (ch.code == 0 || ch == '\u200B' || ch == '\u200C' || ch == '\u200D' ||
                ch == '\uFEFF' || ch == '\u00AD'
            ) {
                return true
            }
            val type = Character.getType(ch).toInt()
            return type in noiseClasses
        }

        private fun isAsciiAlnum(ch: Char): Boolean =
            ch in '0'..'9' || ch in 'a'..'z' || ch in 'A'..'Z'

        private fun compress(text: CharSequence): Compressed {
            val chars = ArrayList<Char>(text.length)
            val origin = ArrayList<Int>(text.length)
            var i = 0
            while (i < text.length) {
                val cp = Character.codePointAt(text, i)
                val start = i
                i += Character.charCount(cp)
                if (cp > 0xFFFF) continue
                var mapped = cp
                if (mapped in 0xFF01..0xFF5E) mapped -= 0xFEE0
                if (mapped > 0xFFFF) continue
                var ch = mapped.toChar()
                if (ch in 'A'..'Z') ch = ch.lowercaseChar()
                if (isNoise(ch)) continue
                chars.add(ch)
                origin.add(start)
            }
            return Compressed(chars.toCharArray(), origin.toIntArray())
        }

        private fun asciiBoundaryOk(
            text: CharSequence,
            compressed: Compressed,
            startSig: Int,
            endSig: Int,
            asciiShort: Boolean,
        ): Boolean {
            if (!asciiShort) return true
            val leftIdx = compressed.origin[startSig] - 1
            val rightIdx = compressed.origin[endSig] + Character.charCount(Character.codePointAt(text, compressed.origin[endSig]))
            val leftOk = leftIdx < 0 || !isAsciiAlnumNeighbor(text, leftIdx)
            val rightOk = rightIdx >= text.length || !isAsciiAlnumNeighbor(text, rightIdx)
            return leftOk && rightOk
        }

        private fun isAsciiAlnumNeighbor(text: CharSequence, index: Int): Boolean {
            if (index !in text.indices) return false
            val cp = Character.codePointAt(text, index)
            if (cp > 0x7F) return false
            val ch = cp.toChar()
            return isAsciiAlnum(ch)
        }

        private fun mergeRanges(ranges: List<IntRange>): List<IntRange> {
            if (ranges.isEmpty()) return emptyList()
            val sorted = ranges.sortedWith(compareBy<IntRange> { it.first }.thenByDescending { it.last })
            val out = ArrayList<IntRange>(sorted.size)
            var cur = sorted[0]
            for (i in 1 until sorted.size) {
                val next = sorted[i]
                cur = if (next.first <= cur.last + 1) {
                    cur.first..maxOf(cur.last, next.last)
                } else {
                    out.add(cur)
                    next
                }
            }
            out.add(cur)
            return out
        }
    }
}
