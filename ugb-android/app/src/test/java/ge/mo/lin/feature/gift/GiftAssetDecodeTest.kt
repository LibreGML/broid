package ge.mo.lin.feature.gift

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotEquals
import org.junit.Test

class GiftAssetDecodeTest {

    @Test
    fun `samples down to the view size`() {
        assertEquals(1, GiftAssetDecode.sampleSize(64, 64, 96, 96))
        assertEquals(4, GiftAssetDecode.sampleSize(512, 512, 128, 128))
        assertEquals(8, GiftAssetDecode.sampleSize(512, 512, 64, 64))
        assertEquals(16, GiftAssetDecode.sampleSize(1024, 1024, 64, 64))
    }

    @Test
    fun `keeps at least one pixel larger than the view`() {
        // 512/8=64 ≥ 目标 64、512/16=32 < 64，因此停在 8
        assertEquals(8, GiftAssetDecode.sampleSize(512, 512, 64, 64))
        assertEquals(1, GiftAssetDecode.sampleSize(0, 512, 64, 64))
    }

    @Test
    fun `cache key separates sample sizes`() {
        assertNotEquals(
            GiftAssetDecode.cacheKey("gift/castle.png", 1),
            GiftAssetDecode.cacheKey("gift/castle.png", 2),
        )
        assertEquals(
            GiftAssetDecode.cacheKey("gift/castle.png", 2),
            GiftAssetDecode.cacheKey("gift/castle.png", 2),
        )
    }
}
