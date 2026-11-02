package ge.mo.lin.feature.trend

import org.junit.Assert.*
import org.junit.Test

class TrendMediaTest {
    @Test fun legacyVideoWorksWithoutPoster() {
        val attachment = TrendMedia.video(TrendMedia.parseUrls("[\"/api/ugb/media/file/trend/clip.mp4\"]"))
        assertEquals("/api/ugb/media/file/trend/clip.mp4", attachment?.videoUrl)
        assertNull(attachment?.posterUrl)
    }
    @Test fun posterOnlyPairsImmediatelyAfterLeadingVideo() {
        val attachment = TrendMedia.video(listOf("https://example.test/a.MP4?x=1", "https://example.test/b.jpg"))
        assertEquals("https://example.test/b.jpg", attachment?.posterUrl)
        assertNull(TrendMedia.video(listOf("a.jpg", "b.mp4")))
        assertNull(TrendMedia.video(listOf("a.mp4", "b.mp4", "c.jpg"))?.posterUrl)
        assertNull(TrendMedia.video(listOf("a.mp4", "not-an-image"))?.posterUrl)
    }
    @Test fun imageArraysAreUnchangedAndNeverVideoPairs() {
        val images = TrendMedia.parseUrls("[\"a.jpg\",\"b.webp\"]")
        assertEquals(listOf("a.jpg", "b.webp"), images)
        assertNull(TrendMedia.video(images))
    }
    @Test fun malformedAndOldObjectDataFailClosed() {
        assertTrue(TrendMedia.parseUrls("garbage").isEmpty())
        assertTrue(TrendMedia.parseUrls("{\"url\":\"a.mp4\"}").isEmpty())
        assertTrue(TrendMedia.parseUrls("").isEmpty())
    }
}
