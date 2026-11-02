package ge.mo.lin.common.media

import java.io.File
import org.junit.Assert.*
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder

class MediaCacheHygieneTest {
    @get:Rule val temporary = TemporaryFolder()
    @Test fun retiresOnlyOldImageCacheAndPreviousProcessAudio() {
        val cache = temporary.newFolder("cache")
        val legacy = File(cache, "coil_media").apply { mkdirs() }
        File(legacy, "old-private-image").writeText("ordinary image fixture")
        val draft = File(cache, "ugb_media").apply { mkdirs() }
        File(draft, "pending-upload.jpg").writeText("draft")
        val current = File(cache, MediaCacheHygiene.PUBLIC_CACHE).apply { mkdirs() }
        File(current, "public-avatar").writeText("avatar")
        val oldVoice = MediaCacheHygiene.createVoice(cache).apply { writeText("old voice"); setLastModified(1000) }
        val activeVoice = MediaCacheHygiene.createVoice(cache).apply { writeText("current voice"); setLastModified(10000) }
        MediaCacheHygiene.retirePreviousProcessCache(cache, 5000)
        assertFalse(legacy.exists()); assertFalse(oldVoice.exists()); assertTrue(activeVoice.isFile)
        assertTrue(File(draft, "pending-upload.jpg").isFile); assertTrue(File(current, "public-avatar").isFile)
        assertNotEquals(draft, activeVoice.parentFile)
    }
}
