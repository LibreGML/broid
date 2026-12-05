package ge.mo.lin.feature.voiceroom

import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class VoiceRoomLeavePolicyTest {

    @Test
    fun `leaves only the room this page really joined`() {
        assertTrue(
            VoiceRoomLeavePolicy.shouldExitOnCleared(
                joinedOnce = true,
                minimizedHere = false,
                activeRoomId = "A",
                roomId = "A",
            ),
        )
        assertFalse(
            VoiceRoomLeavePolicy.shouldExitOnCleared(
                joinedOnce = false,
                minimizedHere = false,
                activeRoomId = "A",
                roomId = "B",
            ),
        )
    }

    @Test
    fun `failed entry with another minimized room keeps the session`() {
        // A 房最小化着，B 房密码错误没真正进过：退出 B 不能把 A 的会话 exit 掉。
        assertFalse(
            VoiceRoomLeavePolicy.shouldExitOnCleared(
                joinedOnce = false,
                minimizedHere = false,
                activeRoomId = "A",
                roomId = "B",
            ),
        )
    }

    @Test
    fun `minimized room survives cleared view model`() {
        assertFalse(
            VoiceRoomLeavePolicy.shouldExitOnCleared(
                joinedOnce = true,
                minimizedHere = true,
                activeRoomId = "A",
                roomId = "A",
            ),
        )
    }
}
