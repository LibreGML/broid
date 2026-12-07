package ge.mo.lin.feature.trend

import org.junit.Assert.assertEquals
import org.junit.Test

class VoiceSecondsTest {

    @Test
    fun `rounds up to whole seconds`() {
        assertEquals(1, VoiceSeconds.fromMetadataMs("800"))
        assertEquals(2, VoiceSeconds.fromMetadataMs("1500"))
        assertEquals(30, VoiceSeconds.fromMetadataMs("29500"))
    }

    @Test
    fun `missing or broken metadata falls back to one second`() {
        assertEquals(1, VoiceSeconds.fromMetadataMs(null))
        assertEquals(1, VoiceSeconds.fromMetadataMs(""))
        assertEquals(1, VoiceSeconds.fromMetadataMs("not-a-number"))
        assertEquals(1, VoiceSeconds.fromMetadataMs("0"))
        assertEquals(1, VoiceSeconds.fromMetadataMs("-500"))
    }

    @Test
    fun `bubble never exceeds sixty seconds`() {
        assertEquals(60, VoiceSeconds.fromMetadataMs("120000"))
        assertEquals(60, VoiceSeconds.fromMetadataMs("999999"))
    }
}
