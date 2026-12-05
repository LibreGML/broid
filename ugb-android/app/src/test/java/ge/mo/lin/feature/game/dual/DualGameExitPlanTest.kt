package ge.mo.lin.feature.game.dual

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class DualGameExitPlanTest {

    @Test
    fun `online game leaves before finishing`() {
        assertEquals(
            listOf(DualGameExitPlan.Step.LEAVE, DualGameExitPlan.Step.FINISH),
            DualGameExitPlan.steps(online = true, gameId = "pool-1"),
        )
        assertTrue(DualGameExitPlan.requiresLeave(online = true, gameId = "pool-1"))
    }

    @Test
    fun `offline game finishes directly`() {
        assertEquals(
            listOf(DualGameExitPlan.Step.FINISH),
            DualGameExitPlan.steps(online = false, gameId = "pool-1"),
        )
        assertEquals(
            listOf(DualGameExitPlan.Step.FINISH),
            DualGameExitPlan.steps(online = true, gameId = "  "),
        )
        assertFalse(DualGameExitPlan.requiresLeave(online = true, gameId = ""))
    }
}
