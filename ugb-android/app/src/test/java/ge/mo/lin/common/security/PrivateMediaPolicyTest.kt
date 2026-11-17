package ge.mo.lin.common.security

import okhttp3.HttpUrl.Companion.toHttpUrl
import org.junit.Assert.*
import org.junit.Test

class PrivateMediaPolicyTest {
    private val policy = PrivateMediaPolicy("https://api.example.test/ugb-api/")
    @Test fun exactOriginPrivateKindsAndNamespace() {
        val url = "https://api.example.test/ugb-api/api/ugb/media/file/chat_image/2026/10/18/normal.png".toHttpUrl()
        val target = checkNotNull(policy.privateUrl(url))
        assertEquals("/ugb-api/api/ugb/media/private/chat_image/2026/10/18/normal.png", target.encodedPath)
        assertTrue(policy.isPrivateRoute(target))
        assertNotEquals(policy.cacheKey(url, "10", 1), policy.cacheKey(url, "20", 1))
        assertNotEquals(policy.cacheKey(url, "10", 1), policy.cacheKey(url, "10", 2))
    }
    @Test fun noCredentialForOtherOriginOrPublicAvatar() {
        for (url in listOf(
            "https://api.example.test.evil.test/ugb-api/api/ugb/media/file/chat_image/a.png",
            "https://api.example.test:444/ugb-api/api/ugb/media/file/chat_image/a.png",
            "http://api.example.test/ugb-api/api/ugb/media/file/chat_image/a.png",
            "https://api.example.test/ugb-api/api/ugb/media/file/avatar/a.png",
            "https://api.example.test/api/ugb/media/file/chat_image/a.png",
        )) assertNull(policy.privateUrl(url.toHttpUrl()))
    }
    @Test fun canonicalPrivateAddressOnly() {
        for (suffix in listOf("chat_image/a.png?token=anything", "chat_voice/a.m4a#fragment", "chat_image/a%2fb.png")) {
            assertNull(policy.privateUrl(("https://api.example.test/ugb-api/api/ugb/media/file/" + suffix).toHttpUrl()))
        }
    }
    @Test fun chatVideoStreamQueryAllowed() {
        val url = "https://api.example.test/ugb-api/api/ugb/media/file/chat_video/2026/10/22/a.mp4?ugb_stream=1".toHttpUrl()
        val target = checkNotNull(policy.privateUrl(url))
        assertEquals("/ugb-api/api/ugb/media/private/chat_video/2026/10/22/a.mp4", target.encodedPath)
        assertEquals("1", target.queryParameter("ugb_stream"))
    }

    @Test fun chatImagePreviewQueryAllowed() {
        val url = "https://api.example.test/ugb-api/api/ugb/media/file/chat_image/2026/10/22/a.jpg?ugb_preview=360".toHttpUrl()
        val target = checkNotNull(policy.privateUrl(url))
        assertEquals("/ugb-api/api/ugb/media/private/chat_image/2026/10/22/a.jpg", target.encodedPath)
        assertEquals("360", target.queryParameter("ugb_preview"))
        assertNull(
            policy.privateUrl(
                "https://api.example.test/ugb-api/api/ugb/media/file/chat_image/a.jpg?ugb_preview=96".toHttpUrl(),
            ),
        )
    }
}
