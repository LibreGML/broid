package ge.mo.lin.common.ui

import org.junit.Assert.*
import org.junit.Test

class ProgressiveFeedImagesTest {
    private val base = "https://minip.jsxzygb.com/ugb-api/"

    @Test
    fun previewsOnlyRegisteredPublicMediaNamespacesOnExactOrigin() {
        for (namespace in listOf("trend", "avatar", "photo", "background", "room_cover", "chat_image")) {
            val raw = base + "api/ugb/media/file/$namespace/a.jpg?x=1"
            assertEquals(raw + "&ugb_preview=48", ProgressiveFeedImages.previewUrl(raw, base))
            assertEquals(
                base + "api/ugb/media/file/$namespace/a.jpg?x=1&ugb_preview=360",
                ProgressiveFeedImages.feedUrl(raw, base),
            )
        }
        for (raw in listOf(
            base + "api/ugb/media/file/chat_voice/a.aac",
            base + "api/ugb/media/file/mall/a.jpg",
            base + "api/ugb/media/file/platform-avatars/a.jpg",
            "https://minip.jsxzygb.com.evil.test/ugb-api/api/ugb/media/file/trend/a.jpg",
            "http://minip.jsxzygb.com/ugb-api/api/ugb/media/file/trend/a.jpg",
            "https://minip.jsxzygb.com:444/ugb-api/api/ugb/media/file/trend/a.jpg",
            "content://media/1",
            "file:///private/a.jpg",
        )) {
            assertEquals(raw, ProgressiveFeedImages.previewUrl(raw, base))
            assertEquals(raw, ProgressiveFeedImages.feedUrl(raw, base))
        }
    }

    @Test
    fun replacesExistingPreviewParameterWithoutDroppingOtherQueryValues() {
        assertEquals(
            base + "api/ugb/media/file/trend/a.jpg?x=1&ugb_preview=48",
            ProgressiveFeedImages.previewUrl(base + "api/ugb/media/file/trend/a.jpg?x=1&ugb_preview=999", base),
        )
        assertEquals(
            base + "api/ugb/media/file/trend/a.jpg?x=1&ugb_preview=360",
            ProgressiveFeedImages.feedUrl(base + "api/ugb/media/file/trend/a.jpg?x=1&ugb_preview=999", base),
        )
    }
}
