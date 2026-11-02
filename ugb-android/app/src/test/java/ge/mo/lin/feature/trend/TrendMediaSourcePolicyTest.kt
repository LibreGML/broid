package ge.mo.lin.feature.trend

import org.junit.Assert.*
import org.junit.Test

class TrendMediaSourcePolicyTest {
    private val base = "https://minip.jsxzygb.com/ugb-api/"

    @Test fun streamOptimizationIsRestrictedToOurPublicTrendVideos() {
        assertEquals("https://minip.jsxzygb.com/ugb-api/api/ugb/media/file/trend/2026/a.mp4?x=1&ugb_stream=1",
            TrendMediaSourcePolicy.stream("/api/ugb/media/file/trend/2026/a.mp4?x=1&ugb_stream=0", base))
        for (url in listOf("https://example.test/a.mp4", "https://minip.jsxzygb.com/ugb-api/api/ugb/media/private/chat/a.mp4",
            "https://minip.jsxzygb.com/ugb-api/api/ugb/media/file/trend/a.jpg")) {
            assertEquals(url, TrendMediaSourcePolicy.stream(url, base))
        }
        assertNull(TrendMediaSourcePolicy.stream("content://media/video/1.mp4", base))
        assertEquals("https://minip.jsxzygb.com/ugb-api/api/ugb/media/file/trend/a.mp4?x=1",
            TrendMediaSourcePolicy.original("/api/ugb/media/file/trend/a.mp4?ugb_stream=1&x=1", base))
        assertEquals("https://example.test/a.mp4?ugb_stream=1", TrendMediaSourcePolicy.original("https://example.test/a.mp4?ugb_stream=1", base))
    }

    @Test fun remoteSourcesCannotAcquireLocalReadCapabilities() {
        for (source in listOf("file:///data/user/0/ge.mo.lin/cache/private.jpg", "content://media/video/12.mp4", "data:image/jpeg,abc", "javascript:alert(1)", "http://example.test/a.jpg", "//example.test/a.jpg")) {
            assertNull(source, TrendMediaSourcePolicy.remote(source, base))
        }
    }

    @Test fun onlyValidHttpsAndExistingApiRelativeUrlsRemainRemote() {
        assertEquals("https://example.test/a.mp4?x=1", TrendMediaSourcePolicy.remote("https://example.test/a.mp4?x=1", base))
        assertEquals("https://minip.jsxzygb.com/ugb-api/api/ugb/media/file/a.mp4", TrendMediaSourcePolicy.remote("/api/ugb/media/file/a.mp4", base))
        assertEquals("https://minip.jsxzygb.com/ugb-api/api/ugb/media/file/a.jpg", TrendMediaSourcePolicy.remote("https://minip.jsxzygb.com/api/ugb/media/file/a.jpg", base))
        assertEquals("https://minip.jsxzygb.com/ugb-api/api/ugb/media/file/a.jpg", TrendMediaSourcePolicy.remote("/ugb-api/api/ugb/media/file/a.jpg", base))
        for (source in listOf("https://user:password@example.test/a.mp4", "https://example.test:8443/a.mp4", "https:///a.mp4", "https://example.test/invalid path.mp4", "https://example.test\\other/a.mp4")) {
            assertNull(source, TrendMediaSourcePolicy.remote(source, base))
        }
    }

    @Test fun explicitSelectionsAllowRealPhotoPickerAuthoritiesWithoutAllowingFiles() {
        for (source in listOf("content://media/picker/0/video/12", "content://com.android.providers.media.photopicker/media/12", "content://com.miui.gallery.open/raw/video.mp4", "content://10@media/video/12")) {
            assertEquals(source, TrendMediaSourcePolicy.selectedContent(source))
            assertNull(TrendMediaSourcePolicy.remote(source, base))
        }
        assertNull(TrendMediaSourcePolicy.selectedContent("file:///sdcard/a.mp4"))
        assertNull(TrendMediaSourcePolicy.selectedContent("content:///a.mp4"))
        assertNull(TrendMediaSourcePolicy.selectedContent("https://example.test/a.mp4"))
    }

    @Test fun rejectedVideoNeverFallsBackToItsPosterAsAnImage() {
        val rejected = "[\"content://media/video/private.mp4\",\"file:///data/user/0/ge.mo.lin/cache/private.jpg\",\"https://example.test/poster.jpg\"]"
        assertTrue(TrendMedia.remoteUrls(rejected, base).isEmpty())
        val rejectedPoster = "[\"https://example.test/video.mp4\",\"file:///private.jpg\",\"https://example.test/other.jpg\"]"
        assertEquals(listOf("https://example.test/video.mp4"), TrendMedia.remoteUrls(rejectedPoster, base))
        val images = "[\"file:///private.jpg\",\"content://media/image/1.jpg\",\"https://example.test/image.jpg\"]"
        assertEquals(listOf("https://example.test/image.jpg"), TrendMedia.remoteUrls(images, base))
    }
}
