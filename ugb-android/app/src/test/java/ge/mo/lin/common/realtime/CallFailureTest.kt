package ge.mo.lin.common.realtime

import org.junit.Assert.*
import org.junit.Test

class CallFailureTest {
    @Test fun roomEntryFailureDoesNotAssertServiceActivation() {
        assertEquals("room_entry", callFailureCategory(-3301, "Failed to enter room"))
        assertFalse(callFailureMessage(-3301, "Failed to enter room").contains("开通"))
    }

    @Test fun specificVendorReasonOverridesGenericEntryFailure() {
        assertEquals("region", callFailureCategory(-3301, "Services are not available in your region"))
        assertEquals("activation", callFailureCategory(-3301, "Please activate TRTC"))
        assertEquals("signature", callFailureCategory(-3320, "Invalid ticket"))
    }

    @Test fun unknownDescriptionIsNeverExposed() {
        val secret = "private-userSig-value"
        assertFalse(callFailureMessage(-999, "request=$secret").contains(secret))
        assertFalse(callFailureCategory(-999, secret).contains(secret))
        assertTrue(callFailureMessage(-999, "private details").contains("-999"))
    }
}
