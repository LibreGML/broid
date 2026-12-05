package ge.mo.lin.common.presence

import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class PresencePollGateTest {

    @Test
    fun `polls only while foreground and visible`() {
        val gate = PresencePollGate()
        assertFalse(gate.shouldPoll)
        gate.setForeground(true)
        assertFalse(gate.shouldPoll)
        gate.setHostVisible(true)
        assertTrue(gate.shouldPoll)
    }

    @Test
    fun `background stops polling`() {
        val gate = PresencePollGate()
        gate.setForeground(true)
        gate.setHostVisible(true)
        gate.setForeground(false)
        assertFalse(gate.shouldPoll)
    }

    @Test
    fun `leaving tab stops polling`() {
        val gate = PresencePollGate()
        gate.setForeground(true)
        gate.setHostVisible(true)
        gate.setHostVisible(false)
        assertFalse(gate.shouldPoll)
        gate.reset()
        assertFalse(gate.shouldPoll)
    }
}
