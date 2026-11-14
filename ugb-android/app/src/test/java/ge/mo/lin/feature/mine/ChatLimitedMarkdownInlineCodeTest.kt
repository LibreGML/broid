package ge.mo.lin.feature.mine

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

/** JVM 侧门禁：行内代码 looksLike（render/Span 在 androidTest）。 */
class ChatLimitedMarkdownInlineCodeTest {

    @Test
    fun looksLikeRequiresPairedBacktick() {
        assertTrue(ChatLimitedMarkdown.looksLike("用 `foo` 吧"))
        assertTrue(ChatLimitedMarkdown.looksLike("`a``b`"))
        assertFalse(ChatLimitedMarkdown.looksLike("只有一个`符号"))
        assertFalse(ChatLimitedMarkdown.looksLike("普通消息"))
        assertFalse(ChatLimitedMarkdown.looksLike(""))
    }

    @Test
    fun looksLikeStillSeesOtherMarkdown() {
        assertTrue(ChatLimitedMarkdown.looksLike("**粗**"))
        assertTrue(ChatLimitedMarkdown.looksLike("~~删~~"))
        assertTrue(ChatLimitedMarkdown.looksLike("||藏||"))
        assertTrue(ChatLimitedMarkdown.looksLike("```\nx\n```"))
    }

    @Test
    fun tableCellKeepsRawInlineCodeMarkersInTableBlocks() {
        val md = """
            | 键 | 值 |
            | --- | --- |
            | 命令 | `ls` |
        """.trimIndent()
        val blocks = ChatLimitedMarkdown.tableBlocks(md)
        assertTrue(blocks.isNotEmpty())
        assertEquals("`ls`", blocks[0].rawRows[0][1])
    }
}
