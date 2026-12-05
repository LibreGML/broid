package ge.mo.lin.feature.mine

import org.junit.Assert.assertEquals
import org.junit.Test

class MineIdSpacingTest {

    @Test
    fun `uid keeps gap only when ip is visible`() {
        assertEquals(6, MineIdSpacing.marginStartDp(ipVisible = true))
        assertEquals(0, MineIdSpacing.marginStartDp(ipVisible = false))
    }
}
