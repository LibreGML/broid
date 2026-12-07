package ge.mo.lin.common.media

import org.junit.Assert.*
import org.junit.Test

class MediaUploadPlanTest {
    private val eightMb = 8L * 1024 * 1024
    private val sixtyFourMb = 64L * 1024 * 1024

    @Test fun heicMustTranscodeEvenWhenMimeIsMissing() {
        val byMime = MediaUploadPlan.decide(MediaUploadPlan.AVATAR, "image/heic", "IMG_0001.HEIC", 3_000_000)
        assertEquals(MediaUploadPlan.Action.TRANSCODE, byMime.action)
        assertEquals("image/jpeg", byMime.mime)
        // 选择器常给 application/octet-stream 或空，只能靠扩展名认 HEIC。
        val byExt = MediaUploadPlan.decide(MediaUploadPlan.AVATAR, "application/octet-stream", "IMG_0002.heic", -1)
        assertEquals(MediaUploadPlan.Action.TRANSCODE, byExt.action)
        assertEquals("image/jpeg", byExt.mime)
    }

    @Test fun animatedImagesKeepOriginalBytes() {
        val gif = MediaUploadPlan.decide(MediaUploadPlan.CHAT_IMAGE, "image/gif", "a.gif", 900_000)
        assertEquals(MediaUploadPlan.Action.COPY, gif.action)
        assertEquals("image/gif", gif.mime)
        val webp = MediaUploadPlan.decide(MediaUploadPlan.CHAT_IMAGE, "image/webp", "a.webp", 900_000)
        assertEquals(MediaUploadPlan.Action.COPY, webp.action)
        assertEquals("image/webp", webp.mime)
    }

    @Test fun oversizedGifIsRejectedRatherThanSilentlyFlattened() {
        val decision = MediaUploadPlan.decide(MediaUploadPlan.PHOTO, "image/gif", "a.gif", eightMb + 1)
        assertEquals(MediaUploadPlan.Action.REJECT, decision.action)
        assertTrue(decision.message.contains("GIF"))
        // 超限 WebP 允许压成 JPEG，和质量无关的是「能不能发出去」。
        val webp = MediaUploadPlan.decide(MediaUploadPlan.PHOTO, "image/webp", "a.webp", eightMb + 1)
        assertEquals(MediaUploadPlan.Action.TRANSCODE, webp.action)
    }

    @Test fun largeVideoIsRejectedBeforeCopying() {
        val decision = MediaUploadPlan.decide(MediaUploadPlan.CHAT_VIDEO, "video/mp4", "v.mp4", 1_000_000_000)
        assertEquals(MediaUploadPlan.Action.REJECT, decision.action)
        assertTrue(decision.message.contains("64MB"))
        val ok = MediaUploadPlan.decide(MediaUploadPlan.CHAT_VIDEO, "video/mp4", "v.mp4", sixtyFourMb)
        assertEquals(MediaUploadPlan.Action.COPY, ok.action)
        assertEquals("video/mp4", ok.mime)
    }

    @Test fun unknownSizeStillCopiesAndOtherContentIsRejected() {
        val unknown = MediaUploadPlan.decide(MediaUploadPlan.CHAT_VIDEO, "video/mp4", "v.mp4", -1)
        assertEquals(MediaUploadPlan.Action.COPY, unknown.action)
        val audio = MediaUploadPlan.decide(MediaUploadPlan.CHAT_IMAGE, "audio/mpeg", "v.mp3", 1024)
        assertEquals(MediaUploadPlan.Action.REJECT, audio.action)
    }

    @Test fun sampleSizeNeverExceedsTargetEdge() {
        // 50MP 原图（8160×6120）在 2560 上限下先按 2 倍采样。
        assertEquals(2, MediaUploadPlan.sampleSize(8160, 6120, 2560))
        assertEquals(1, MediaUploadPlan.sampleSize(800, 600, 2560))
        assertEquals(2560, MediaUploadPlan.scaledEdge(8160, 6120, 2560))
        // 小于上限时保持原最长边，不放大。
        assertEquals(800, MediaUploadPlan.scaledEdge(800, 600, 2560))
    }

    @Test fun kindTableMatchesServerWireNames() {
        assertEquals("avatar", MediaUploadPlan.forKind("avatar")?.wire)
        assertEquals("chat_image", MediaUploadPlan.forKind("chat_image")?.wire)
        assertNull(MediaUploadPlan.forKind("unknown_kind"))
    }
}
