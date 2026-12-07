package ge.mo.lin.feature.game

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class GomokuStonePaintsTest {

    @Test
    fun `same radius and colour share one shader`() {
        assertEquals(
            GomokuStonePaints.key(32f, 0xFF1C1428.toInt()),
            GomokuStonePaints.key(32f, 0xFF1C1428.toInt()),
        )
        assertNotEquals(
            GomokuStonePaints.key(32f, 0xFF1C1428.toInt()),
            GomokuStonePaints.key(40f, 0xFF1C1428.toInt()),
        )
        assertNotEquals(
            GomokuStonePaints.key(32f, 0xFF1C1428.toInt()),
            GomokuStonePaints.key(32f, 0xFFE6E0F2.toInt()),
        )
    }

    @Test
    fun `highlight sits up-left of the stone centre`() {
        assertTrue(GomokuStonePaints.shaderOffset(40f) < 0f)
        assertEquals(-14f, GomokuStonePaints.shaderOffset(40f), 0.001f)
    }
}
