package ge.mo.lin.common.media

import org.junit.Assert.*
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder
import java.io.File

class ShareableMediaCacheTest {
    @get:Rule val temporary = TemporaryFolder()

    @Test fun cameraAndDownloadedMediaStayUnderTheOnlyProviderRoot() {
        val cache = temporary.newFolder("cache")
        val camera = ShareableMediaCache.create(cache, "camera", ".jpg")
        val image = ShareableMediaCache.create(cache, "clip_img", ".png")
        assertEquals(File(cache, "ugb_media").canonicalFile, camera.canonicalFile.parentFile)
        assertEquals(camera.parentFile, image.parentFile)
        assertTrue(camera.isFile)
        assertTrue(image.isFile)
        assertNotEquals(camera, image)
    }

    @Test fun invalidNamesAndUnavailableDirectoryDoNotFallBackToWiderCache() {
        val cache = temporary.newFolder("invalid")
        assertThrows(IllegalArgumentException::class.java) { ShareableMediaCache.create(cache, "../secret") }
        assertThrows(IllegalArgumentException::class.java) { ShareableMediaCache.create(cache, "camera", "/secret") }
        File(cache, "ugb_media").writeText("occupied")
        assertThrows(IllegalStateException::class.java) { ShareableMediaCache.create(cache, "camera", ".jpg") }
        assertEquals(listOf("ugb_media"), cache.listFiles().orEmpty().map { it.name })
    }
}
