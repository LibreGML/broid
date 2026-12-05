package ge.mo.lin.feature.mine

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class AutoSilenceRestoreTest {

    @Test
    fun `failed unmute stays in the retry list`() {
        val ids = listOf("c1", "c2", "c3")
        val remaining = AutoSilenceRestore.remaining(ids, listOf("c1"))
        assertEquals(setOf("c2", "c3"), remaining)
        assertFalse(AutoSilenceRestore.isComplete(ids, listOf("c1")))
    }

    @Test
    fun `full success clears the list`() {
        val ids = listOf("c1", "c2")
        assertTrue(AutoSilenceRestore.isComplete(ids, ids))
        assertEquals(emptySet<String>(), AutoSilenceRestore.remaining(emptyList(), ids))
    }
}
