package ge.mo.lin.common.security

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class SecureBootTest {

    @Test
    fun `keystore success keeps encryption`() {
        val resolution = SecureBoot.resolve { "derived-key" }
        assertEquals("derived-key", resolution.cryptKey)
        assertTrue(resolution.encrypted)
    }

    @Test
    fun `keystore failure degrades instead of crashing`() {
        val resolution = SecureBoot.resolve { error("Keystore unavailable") }
        assertEquals("", resolution.cryptKey)
        assertFalse(resolution.encrypted)
    }

    @Test
    fun `blank key is treated as degraded`() {
        assertFalse(SecureBoot.resolve { "   " }.encrypted)
    }
}
