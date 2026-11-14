package ge.mo.lin.feature.mine

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class ChatLimitedMarkdownTableTest {

    @Test
    fun minimalValidTable() {
        val lines = listOf(
            "| A | B |",
            "| --- | --- |",
            "| 1 | 2 |",
        )
        val parsed = ChatLimitedMarkdown.tryParseTable(lines)!!
        assertEquals(listOf("A", "B"), parsed.first.rawHeaders)
        assertEquals(listOf(listOf("1", "2")), parsed.first.rawRows)
        assertEquals(3, parsed.second)
    }

    @Test
    fun alignmentColons() {
        val lines = listOf(
            "| L | C | R |",
            "| :--- | :---: | ---: |",
            "| a | b | c |",
        )
        val t = ChatLimitedMarkdown.tryParseTable(lines)!!.first
        assertEquals(
            listOf(
                ChatLimitedMarkdown.Align.LEFT,
                ChatLimitedMarkdown.Align.CENTER,
                ChatLimitedMarkdown.Align.RIGHT,
            ),
            t.aligns,
        )
    }

    @Test
    fun tableWithSurroundingText() {
        val raw = """
            前言 **粗体**
            | 名 | 值 |
            | --- | --- |
            | x | ~~y~~ |
            结尾
        """.trimIndent()
        val blocks = ChatLimitedMarkdown.tableBlocks(raw)
        assertEquals(1, blocks.size)
        assertEquals(listOf("名", "值"), blocks[0].rawHeaders)
        assertEquals("x", blocks[0].rawRows[0][0])
        assertEquals("~~y~~", blocks[0].rawRows[0][1])
        assertTrue(ChatLimitedMarkdown.looksLike(raw))
        assertTrue(ChatLimitedMarkdown.hasTable(raw))
    }

    @Test
    fun falsePositivesStayPlain() {
        assertNull(ChatLimitedMarkdown.tryParseTable(listOf("a|b")))
        assertNull(ChatLimitedMarkdown.tryParseTable(listOf("进度 3|5")))
        assertNull(ChatLimitedMarkdown.tryParseTable(listOf("|x|")))
        assertNull(
            ChatLimitedMarkdown.tryParseTable(
                listOf("| A | B |", "| 1 | 2 |"), // 无分隔行
            ),
        )
        assertTrue(ChatLimitedMarkdown.tableBlocks("进度 3|5").isEmpty())
        assertTrue(ChatLimitedMarkdown.tableBlocks("a|b").isEmpty())
        assertFalse(ChatLimitedMarkdown.looksLike("进度 3|5"))
        assertFalse(ChatLimitedMarkdown.looksLike("|x|"))
    }

    @Test
    fun columnMismatchRejected() {
        val lines = listOf(
            "| A | B |",
            "| --- | --- |",
            "| 1 | 2 | 3 |",
        )
        assertNull(ChatLimitedMarkdown.tryParseTable(lines))
    }

    @Test
    fun fenceNeverBecomesTable() {
        val raw = """
            ```
            | A | B |
            | --- | --- |
            | 1 | 2 |
            ```
        """.trimIndent()
        assertTrue(ChatLimitedMarkdown.looksLike(raw)) // ``` 触发
        assertTrue(ChatLimitedMarkdown.tableBlocks(raw).isEmpty())
        assertFalse(ChatLimitedMarkdown.hasTable(raw))
    }

    @Test
    fun tooManyColumnsRejected() {
        val header = (1..7).joinToString("|", prefix = "|", postfix = "|") { "C$it" }
        val sep = (1..7).joinToString("|", prefix = "|", postfix = "|") { "---" }
        val row = (1..7).joinToString("|", prefix = "|", postfix = "|") { "$it" }
        assertNull(ChatLimitedMarkdown.tryParseTable(listOf(header, sep, row)))
    }

    @Test
    fun tooManyDataRowsRejected() {
        val lines = ArrayList<String>()
        lines += "| A | B |"
        lines += "| --- | --- |"
        repeat(21) { lines += "| $it | x |" }
        assertNull(ChatLimitedMarkdown.tryParseTable(lines))
    }

    @Test
    fun twentyDataRowsAccepted() {
        val lines = ArrayList<String>()
        lines += "| A | B |"
        lines += "| --- | --- |"
        repeat(20) { lines += "| $it | x |" }
        val parsed = ChatLimitedMarkdown.tryParseTable(lines)
        assertNotNull(parsed)
        assertEquals(20, parsed!!.first.rawRows.size)
    }

    @Test
    fun singleColumnRejected() {
        assertNull(
            ChatLimitedMarkdown.tryParseTable(
                listOf("| A |", "| --- |", "| 1 |"),
            ),
        )
    }

    @Test
    fun looksLikeRequiresSeparatorPattern() {
        assertFalse(ChatLimitedMarkdown.looksLike("| a | b |\n| 1 | 2 |"))
        assertTrue(ChatLimitedMarkdown.looksLike("| a | b |\n| --- | --- |\n| 1 | 2 |"))
    }

    @Test
    fun crlfLinesParse() {
        val raw = "| A | B |\r\n| --- | --- |\r\n| 1 | 2 |\r\n"
        val blocks = ChatLimitedMarkdown.tableBlocks(raw)
        assertEquals(1, blocks.size)
        assertEquals(listOf("1", "2"), blocks[0].rawRows[0])
    }

    @Test
    fun emptyCellsAllowed() {
        val lines = listOf(
            "| A | B |",
            "| --- | --- |",
            "|  | x |",
        )
        val t = ChatLimitedMarkdown.tryParseTable(lines)!!.first
        assertEquals("", t.rawRows[0][0])
        assertEquals("x", t.rawRows[0][1])
    }

    @Test
    fun proseWithSepPatternIsNotTable() {
        val raw = "文档里写 `| --- | --- |` 只是说明，不是表"
        assertTrue(ChatLimitedMarkdown.looksLike(raw))
        assertTrue(ChatLimitedMarkdown.tableBlocks(raw).isEmpty())
        assertFalse(ChatLimitedMarkdown.hasTable(raw))
    }

    @Test
    fun headerAndSepWithoutDataRejected() {
        assertNull(
            ChatLimitedMarkdown.tryParseTable(
                listOf("| A | B |", "| --- | --- |"),
            ),
        )
    }

    @Test
    fun twoTablesInOneMessage() {
        val raw = """
            | A | B |
            | --- | --- |
            | 1 | 2 |

            | X | Y |
            | --- | --- |
            | 3 | 4 |
        """.trimIndent()
        assertEquals(2, ChatLimitedMarkdown.tableBlocks(raw).size)
    }

    @Test
    fun midTableColumnMismatchRejectsWholeBlock() {
        val lines = listOf(
            "| A | B |",
            "| --- | --- |",
            "| 1 | 2 |",
            "| 3 | 4 | 5 |",
        )
        assertNull(ChatLimitedMarkdown.tryParseTable(lines))
    }

    @Test
    fun fenceThenTableOutsideStillWorks() {
        val raw = """
            ```
            | A | B |
            | --- | --- |
            | 1 | 2 |
            ```
            | C | D |
            | --- | --- |
            | 3 | 4 |
        """.trimIndent()
        val blocks = ChatLimitedMarkdown.tableBlocks(raw)
        assertEquals(1, blocks.size)
        assertEquals(listOf("C", "D"), blocks[0].rawHeaders)
    }

    @Test
    fun compactPipesNoSpaces() {
        val lines = listOf("|A|B|", "|---|---|", "|1|2|")
        val t = ChatLimitedMarkdown.tryParseTable(lines)
        assertNotNull(t)
        assertEquals(listOf("A", "B"), t!!.first.rawHeaders)
    }

    @Test
    fun spoilerLooksLikeGate() {
        assertTrue(ChatLimitedMarkdown.looksLike("答案是 ||42||"))
        assertTrue(ChatLimitedMarkdown.looksLike("||秘密||"))
        // 单个 | 不成遮罩入口
        assertFalse(ChatLimitedMarkdown.looksLike("进度 3|5"))
        assertFalse(ChatLimitedMarkdown.looksLike("普通消息没有标记"))
    }
}
