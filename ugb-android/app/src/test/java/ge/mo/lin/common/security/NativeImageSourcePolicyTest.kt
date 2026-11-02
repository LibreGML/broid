package ge.mo.lin.common.security

import java.io.File
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class NativeImageSourcePolicyTest {
    @Test fun remoteFieldsCannotReadLocalFilesOrProviders() {
        listOf("/data/user/0/ge.mo.lin/files/avatar.png", "file:///data/user/0/ge.mo.lin/files/avatar.png",
            "content://ge.mo.lin.fileprovider/avatar", "android.resource://ge.mo.lin/123",
            "data:image/png;base64,AAAA", "http://cdn.example/avatar.png").forEach {
            assertFalse(it, NativeImageSourcePolicy.allows(it))
        }
    }

    @Test fun preservesSignedHttpsTypedSelectionsAndPackagedMallImages() {
        assertTrue(NativeImageSourcePolicy.allows("https://cdn.example/avatar.png?signature=a%2Fb%3D"))
        assertTrue(NativeImageSourcePolicy.allows(File("selected-picture.png")))
        assertTrue(NativeImageSourcePolicy.allows(123))
        assertTrue(NativeImageSourcePolicy.allows("file:///android_asset/h5/img/brands/logo.webp"))
    }

    @Test fun packagedAssetExceptionCannotEscapeItsRoot() {
        listOf("file:///android_asset/h5/img/../../private.png", "file:///android_asset/h5/img/%2e%2e/private.png",
            "file://host/android_asset/h5/img/logo.png", "file:///android_asset/h5/img/logo.png?x=1",
            "file:///android_asset/h5/img//logo.png", "file:///android_asset/h5/img/page.html",
            "file:///android_asset/h5/img/./logo.png").forEach {
            assertFalse(it, NativeImageSourcePolicy.allows(it))
        }
    }
}
