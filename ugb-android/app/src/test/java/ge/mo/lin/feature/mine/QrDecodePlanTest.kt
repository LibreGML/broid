package ge.mo.lin.feature.mine

import org.junit.Assert.assertEquals
import org.junit.Test

class QrDecodePlanTest {

    @Test
    fun `small images decode at full size`() {
        assertEquals(1, QrDecodePlan.sampleSize(512, 512))
        assertEquals(1, QrDecodePlan.sampleSize(2048, 2048))
        assertEquals(1, QrDecodePlan.sampleSize(0, 512))
    }

    @Test
    fun `large images are scaled to about 2048`() {
        assertEquals(2, QrDecodePlan.sampleSize(4096, 4096))
        assertEquals(2, QrDecodePlan.sampleSize(4097, 4000))
        assertEquals(4, QrDecodePlan.sampleSize(8192, 2048))
    }

    @Test
    fun `cap is at most 2048 pixels per side`() {
        val sample = QrDecodePlan.sampleSize(10000, 10000)
        assertEquals(true, 10000 / sample <= QrDecodePlan.MAX_SIDE)
    }
}
