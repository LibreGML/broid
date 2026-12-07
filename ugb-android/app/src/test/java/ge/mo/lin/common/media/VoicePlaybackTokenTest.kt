package ge.mo.lin.common.media

import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class VoicePlaybackTokenTest {

    @Test
    fun `latest request wins when two voices overlap`() {
        val tokens = VoicePlaybackToken()
        val first = tokens.next()
        val second = tokens.next()
        assertFalse(tokens.isCurrent(first))
        assertTrue(tokens.isCurrent(second))
    }

    @Test
    fun `stop invalidates the in-flight request`() {
        val tokens = VoicePlaybackToken()
        val running = tokens.next()
        tokens.invalidate()
        assertFalse(tokens.isCurrent(running))
        assertTrue(tokens.isCurrent(tokens.next()))
    }
}
