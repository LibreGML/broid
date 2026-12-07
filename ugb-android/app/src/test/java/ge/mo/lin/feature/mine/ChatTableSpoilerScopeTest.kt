package ge.mo.lin.feature.mine

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class ChatTableSpoilerScopeTest {

    @Test
    fun `two tables in one message never share a cell key`() {
        assertNotEquals(
            ChatTableSpoilerScope.cell(0, 0, 0),
            ChatTableSpoilerScope.cell(1, 0, 0),
        )
        assertNotEquals(
            ChatTableSpoilerScope.cell(0, 0, 0),
            ChatTableSpoilerScope.header(0, 0),
        )
        assertNotEquals(
            ChatTableSpoilerScope.cell(0, 1, 0),
            ChatTableSpoilerScope.cell(0, 0, 0),
        )
    }

    @Test
    fun `scope is stable for the same cell`() {
        assertEquals(ChatTableSpoilerScope.cell(2, 3, 1), ChatTableSpoilerScope.cell(2, 3, 1))
        assertTrue(ChatTableSpoilerScope.cell(2, 3, 1).contains("tbl2"))
    }
}
