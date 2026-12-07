package ge.mo.lin.feature.mine

import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class ChatVoiceClipTest {

    @Test
    fun `tap-length recording is dropped`() {
        assertTrue(ChatVoiceClip.plan(1_000L, 1_200L) is ChatVoiceClip.Plan.TooShort)
        assertTrue(ChatVoiceClip.plan(0L, 5_000L) is ChatVoiceClip.Plan.TooShort)
        assertTrue(ChatVoiceClip.plan(1_000L, 1_799L) is ChatVoiceClip.Plan.TooShort)
    }

    @Test
    fun `real recording keeps ceil seconds`() {
        assertEquals(ChatVoiceClip.Plan.Send(1L), ChatVoiceClip.plan(1_000L, 1_800L))
        assertEquals(ChatVoiceClip.Plan.Send(2L), ChatVoiceClip.plan(1_000L, 2_600L))
        assertEquals(ChatVoiceClip.Plan.Send(30L), ChatVoiceClip.plan(0L + 1_000L, 30_500L))
    }
}
