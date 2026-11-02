package ge.mo.lin.feature.mall

import org.junit.Assert.*
import org.junit.Test

class ShopImageSourcePolicyTest {
    private val base = "https://minip.jsxzygb.com/ugb-api/"

    @Test fun packagedAssetsAndHttpsShopImagesRemainAvailable() {
        val expected = "file:///android_asset/h5/img/shop/logo.webp"
        for (source in listOf("img/shop/logo.webp", "h5/img/shop/logo.webp", expected)) assertEquals(expected, ShopImageSourcePolicy.resolve(source, base))
        assertEquals("https://example.test/logo.png", ShopImageSourcePolicy.resolve("https://example.test/logo.png", base))
        assertEquals("https://minip.jsxzygb.com/ugb-api/api/ugb/media/file/logo.jpg", ShopImageSourcePolicy.resolve("/api/ugb/media/file/logo.jpg", base))
        assertEquals("https://minip.jsxzygb.com/ugb-api/api/ugb/media/file/logo.jpg", ShopImageSourcePolicy.resolve("https://minip.jsxzygb.com/api/ugb/media/file/logo.jpg", base))
    }

    @Test fun nativeImagesCannotReadPrivateFilesOrEscapedAssets() {
        for (source in listOf("file:///data/user/0/ge.mo.lin/cache/private.jpg", "file:///sdcard/DCIM/private.jpg", "content://media/image/1", "file:///android_asset/h5/privacy.html", "img/../private.jpg", "img/%2e%2e/private.jpg", "img/%252e%252e/private.jpg", "file://localhost/android_asset/h5/img/logo.jpg", "file:/android_asset/h5/img/logo.jpg", "img/logo.jpg?alias=1", "http://example.test/logo.jpg", "https://user@example.test/logo.jpg", "https://example.test:8080/logo.jpg")) {
            assertNull(source, ShopImageSourcePolicy.resolve(source, base))
        }
    }
}
