package ge.mo.lin.feature.voiceroom

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class RoomJoinIdTest {
    @Test
    fun exactNumericSearchKeepsLargeIdsWithoutFloatingPointConversion() {
        assertEquals("9007199254740993", roomJoinId("9007199254740993"))
        assertEquals("9223372036854775807", roomJoinId("9223372036854775807"))
        assertEquals("123", roomJoinId(" 00123 "))
    }

    @Test
    fun nonIdsNeverOfferDirectJoin() {
        listOf("", "0", "000", "房间123", "123abc", "-1", "+1", "1.0", "1e3", "１２３", "9223372036854775808").forEach {
            assertNull("must reject $it", roomJoinId(it))
        }
    }
}
