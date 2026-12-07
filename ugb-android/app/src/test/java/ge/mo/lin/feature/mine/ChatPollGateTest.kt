package ge.mo.lin.feature.mine

import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class ChatPollGateTest {

    @Test
    fun `polls only between started and stopped`() {
        val gate = ChatPollGate()
        assertFalse(gate.shouldRun)
        gate.onStart()
        assertTrue(gate.shouldRun)
        gate.onStop()
        assertFalse(gate.shouldRun)
    }

    @Test
    fun `unbalanced stop never goes negative`() {
        val gate = ChatPollGate()
        gate.onStop()
        gate.onStop()
        assertFalse(gate.shouldRun)
        gate.onStart()
        assertTrue(gate.shouldRun)
    }

    @Test
    fun `nested starts keep polling until the last stop`() {
        val gate = ChatPollGate()
        gate.onStart()
        gate.onStart()
        gate.onStop()
        assertTrue(gate.shouldRun)
        gate.onStop()
        assertFalse(gate.shouldRun)
        gate.reset()
        assertFalse(gate.shouldRun)
    }
}
