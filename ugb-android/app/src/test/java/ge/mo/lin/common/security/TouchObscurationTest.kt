package ge.mo.lin.common.security

import org.junit.Assert.*
import org.junit.Test

class TouchObscurationTest {
    @Test fun ordinaryTouchesAndNonSensitivePartialOverlaysKeepWorking() {
        assertFalse(TouchObscuration.blocked(0, true))
        assertFalse(TouchObscuration.blocked(2, false))
        assertFalse(TouchObscuration.blocked(4, true))
    }
    @Test fun sensitiveControlsRejectFullAndPartialObscuration() {
        assertTrue(TouchObscuration.blocked(1, false))
        assertTrue(TouchObscuration.blocked(2, true))
        assertTrue(TouchObscuration.blocked(3, true))
    }
}
