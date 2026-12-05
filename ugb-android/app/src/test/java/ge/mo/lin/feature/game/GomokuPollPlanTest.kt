package ge.mo.lin.feature.game

import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class GomokuPollPlanTest {

    @Test
    fun `terminal statuses stop polling`() {
        listOf("FINISHED", "DRAW", "EXPIRED", "SUPERSEDED", "ABANDONED").forEach {
            assertTrue(it, GomokuPollPlan.isTerminal(it))
            assertFalse(it, GomokuPollPlan.shouldPoll(it))
        }
    }

    @Test
    fun `rematch restarts polling`() {
        assertTrue(GomokuPollPlan.shouldRestart(stoppedByTerminal = true, status = "PLAYING"))
        assertTrue(GomokuPollPlan.shouldRestart(stoppedByTerminal = true, status = "WAITING"))
    }

    @Test
    fun `running poll is not restarted again`() {
        assertFalse(GomokuPollPlan.shouldRestart(stoppedByTerminal = false, status = "PLAYING"))
        assertFalse(GomokuPollPlan.shouldRestart(stoppedByTerminal = true, status = "FINISHED"))
        // 状态未知不算终局：仍应恢复轮询，否则重赛后一直停在第一手
        assertTrue(GomokuPollPlan.shouldRestart(stoppedByTerminal = true, status = null))
    }
}
