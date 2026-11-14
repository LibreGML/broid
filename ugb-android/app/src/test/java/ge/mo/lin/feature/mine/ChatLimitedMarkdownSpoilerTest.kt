package ge.mo.lin.feature.mine

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

/** JVM 侧门禁：不依赖 Span 渲染（渲染在 androidTest 真机全量 QA）。 */
class ChatLimitedMarkdownSpoilerTest {

    @Test
    fun looksLikeDetectsSpoilers() {
        assertTrue(ChatLimitedMarkdown.looksLike("答案是 ||42||"))
        assertTrue(ChatLimitedMarkdown.looksLike("||秘密||"))
        assertTrue(ChatLimitedMarkdown.looksLike("头 ||A|| 中 ||B||"))
        assertFalse(ChatLimitedMarkdown.looksLike("进度 3|5"))
        assertFalse(ChatLimitedMarkdown.looksLike("普通消息没有标记"))
    }

    @Test
    fun tableWithSpoilerCellStillParses() {
        val md = """
            | 键 | 值 |
            | --- | --- |
            | 答案 | ||赛博|| |
        """.trimIndent()
        val blocks = ChatLimitedMarkdown.tableBlocks(md)
        assertTrue(blocks.isNotEmpty())
        assertEquals(2, blocks[0].rawHeaders.size)
        assertEquals("||赛博||", blocks[0].rawRows[0][1])
    }

    @Test
    fun tableRowSplitIgnoresSpoilerPipes() {
        val lines = listOf(
            "| 键 | 值 |",
            "| --- | --- |",
            "| 答案 | 前 ||内|| 后 |",
        )
        val t = ChatLimitedMarkdown.tryParseTable(lines)
        assertTrue(t != null)
        assertEquals(listOf("答案", "前 ||内|| 后"), t!!.first.rawRows[0])
    }

    @Test
    fun emptySpoilerDoesNotStealLaterClose() {
        // 旧逻辑：|| || 无内容时只吞一个 |，会把后面「未闭合||裸」误收成遮罩
        assertTrue(ChatLimitedMarkdown.looksLike("空白|| || 未闭合||裸尾"))
    }
}
