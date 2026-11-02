package ge.mo.lin.common.security

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class ExternalImageUrlPolicyTest {
    @Test fun preservesRealCdnImagesAndSignedQueries() {
        val url = "https://cdn.example.com/photos/avatar?signature=a%2Fb%3D&expires=123"
        assertEquals(url, ExternalImageUrlPolicy.httpsUrl(url))
        assertEquals("https://cdn.example.com:8443/image.webp", ExternalImageUrlPolicy.httpsUrl(" HTTPS://cdn.example.com:8443/image.webp "))
        assertEquals("https://[2001:db8::1]/image", ExternalImageUrlPolicy.httpsUrl("https://[2001:db8::1]/image"))
    }

    @Test fun rejectsAndroidNavigationSchemesAndPlaintext() {
        listOf(
            "intent://image#Intent;scheme=https;end",
            "ugb://recharge", "ugb-game://invite-cards",
            "javascript:alert(1)", "file:///data/user/0/ge.mo.lin/files/session",
            "content://ge.mo.lin.fileprovider/private", "data:image/png;base64,AAAA",
            "http://cdn.example.com/image.jpg", "//cdn.example.com/image.jpg", "/api/image.jpg",
        ).forEach { assertNull(it, ExternalImageUrlPolicy.httpsUrl(it)) }
    }

    @Test fun rejectsMalformedOrMisleadingAuthority() {
        listOf(
            "", "https:image.jpg", "https:///image.jpg", "https://",
            "https://trusted.example@other.example/image.jpg",
            "https://user:password@cdn.example.com/image.jpg",
            "https://cdn.example.com:0/image.jpg", "https://cdn.example.com:65536/image.jpg",
            "https://cdn.example.com:invalid/image.jpg",
            "https://cdn.example.com\\@other.example/image.jpg",
            "https://cdn.example.com/line\nbreak.jpg", "https://cdn.example.com/%broken",
        ).forEach { assertNull(it, ExternalImageUrlPolicy.httpsUrl(it)) }
    }
}
