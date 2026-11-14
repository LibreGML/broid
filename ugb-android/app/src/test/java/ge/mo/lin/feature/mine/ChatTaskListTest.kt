package ge.mo.lin.feature.mine

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class ChatTaskListTest {

    @Test
    fun parsesPureChecklist() {
        val raw = """
            - [x] Write the press release
            - [ ] Update the website
            - [ ] Contact the media
        """.trimIndent()
        val data = ChatTaskList.parsePure(raw)!!
        assertEquals(3, data.total)
        assertEquals(1, data.done)
        assertTrue(data.items[0].checked)
        assertFalse(data.items[1].checked)
        assertEquals("Update the website", data.items[1].text)
    }

    @Test
    fun rejectsMixedOrBlankLines() {
        assertNull(ChatTaskList.parsePure("hello\n- [ ] a"))
        assertNull(ChatTaskList.parsePure("- [ ] a\n\n- [ ] b"))
        assertNull(ChatTaskList.parsePure("just text"))
        assertFalse(ChatTaskList.looksLike("**bold** only"))
    }

    @Test
    fun toggleRewritesSource() {
        val raw = "- [ ] A\n- [x] B"
        val next = ChatTaskList.toggle(raw, 0)!!
        // 只翻第 0 项；B 原本已勾选，保持 [x]
        assertEquals("- [x] A\n- [x] B", next)
        val uncheckedB = ChatTaskList.toggle(next, 1)!!
        assertEquals("- [x] A\n- [ ] B", uncheckedB)
        assertNull(ChatTaskList.toggle(raw, 9))
    }

    @Test
    fun acceptsStarAndPlusMarkersAndNormalizesOnToggle() {
        assertNotNull(ChatTaskList.parsePure("* [ ] one\n* [x] two"))
        assertNotNull(ChatTaskList.parsePure("+ [ ] one\n+ [ ] two"))
        // 写出统一成 "- [ ]"
        assertEquals(
            "- [x] one\n- [x] two",
            ChatTaskList.toggle("* [ ] one\n* [x] two", 0),
        )
    }
}

