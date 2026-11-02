package ge.mo.lin.feature.trend

import org.junit.Assert.*
import org.junit.Test

class GalleryMediaRulesTest {
    @Test fun imageMetadataNeverBecomesVideo() {
        assertNull(GalleryMediaRules.classify(true, "image/jpeg", 4000, 3))
        assertNull(GalleryMediaRules.classify(true, "video/mp4", 4000, 1))
        assertNull(GalleryMediaRules.classify(false, "video/mp4", 4000, 1))
        assertEquals(GalleryMediaRules.Kind.IMAGE, GalleryMediaRules.classify(false, "image/jpeg", 0, 1))
    }

    @Test fun videoDiscoveryDoesNotHideUnsupportedContainers() {
        for (mime in listOf("video/mp4", "video/quicktime", "video/3gpp", "video/x-matroska")) {
            assertEquals(GalleryMediaRules.Kind.VIDEO, GalleryMediaRules.classify(true, mime, 4000, 3))
        }
        assertNull(GalleryMediaRules.rejection(GalleryMediaRules.Kind.VIDEO, "video/mp4", 1024))
        assertNotNull(GalleryMediaRules.rejection(GalleryMediaRules.Kind.VIDEO, "video/quicktime", 1024))
    }

    @Test fun missingVideoMimeRequiresDurationAndCannotBePublishedAsMp4() {
        assertNull(GalleryMediaRules.classify(true, null, 0))
        assertEquals(GalleryMediaRules.Kind.VIDEO, GalleryMediaRules.classify(true, null, 3000))
        assertNotNull(GalleryMediaRules.rejection(GalleryMediaRules.Kind.VIDEO, null, 1000))
    }

    @Test fun videoAndImageSizeBoundariesRemainDistinct() {
        val cap = 64L * 1024 * 1024
        assertNull(GalleryMediaRules.rejection(GalleryMediaRules.Kind.VIDEO, "video/mp4", cap))
        assertNotNull(GalleryMediaRules.rejection(GalleryMediaRules.Kind.VIDEO, "video/mp4", cap + 1))
        assertNull(GalleryMediaRules.rejection(GalleryMediaRules.Kind.IMAGE, "image/png", 8L * 1024 * 1024))
        assertNotNull(GalleryMediaRules.rejection(GalleryMediaRules.Kind.IMAGE, "image/png", 8L * 1024 * 1024 + 1))
    }

    @Test fun metadataLabelsAndMimeNormalization() {
        assertEquals("1:05", GalleryMediaRules.durationLabel(65000))
        assertEquals("视频", GalleryMediaRules.durationLabel(0))
        assertEquals("video/mp4", GalleryMediaRules.normalizeMime(" VIDEO/MP4; codecs=avc1 "))
    }
}
