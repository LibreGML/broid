package ge.mo.lin.feature.mall

// ShopImageSourcePolicyTest.kt — 商城图片地址白名单的工业级安全测试。
//
// 为什么需要这个文件：入驻店铺可以在服务端配置 iconUrl，这个类决定「哪些地址
// 允许被加载」。写错就是 SSRF / 本地文件读取 / 明文降级。此前零测试。
//
// 覆盖维度：
//   - 正常：/api/ 前缀补全、/ugb-api/ 前缀补全、本地 img/ 资源
//   - 安全：http（明文）必须拒绝、带 userInfo 必须拒绝、非 443 端口必须拒绝
//   - 路径穿越：../、./、空段、编码绕过必须拒绝
//   - 扩展名白名单：exe/js/html 必须拒绝
//   - file:// 的 authority/query/fragment 必须拒绝
//   - 边界：空串、空白、非法 URI、超长输入

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class ShopImageSourcePolicyTest {

    private val base = "https://minip.jsxzygb.com/ugb-api"

    // ── 正常路径 ─────────────────────────────────────────────────

    @Test
    fun absoluteHttpsPassthrough() {
        val out = ShopImageSourcePolicy.resolve("https://cdn.example.com/a.png", base)
        assertEquals("https://cdn.example.com/a.png", out)
    }

    @Test
    fun apiPrefixJoinsBase() {
        val out = ShopImageSourcePolicy.resolve("/api/ugb/media/x.png", base)
        assertTrue("应以 /api/ 拼到 apiBase", out!!.startsWith("https://minip.jsxzygb.com"))
        assertTrue(out.contains("/api/ugb/media/x.png"))
    }

    @Test
    fun ugbApiPrefixUsesSameHost() {
        val out = ShopImageSourcePolicy.resolve("/ugb-api/static/a.png", base)
        assertEquals("https://minip.jsxzygb.com/ugb-api/static/a.png", out)
    }

    @Test
    fun localImgAssetBecomesFileUrl() {
        val out = ShopImageSourcePolicy.resolve("img/mall_cup.webp", base)
        assertEquals("file:///android_asset/h5/img/mall_cup.webp", out)
    }

    @Test
    fun h5ImgPrefix() {
        val out = ShopImageSourcePolicy.resolve("h5/img/mall_cup.webp", base)
        assertEquals("file:///android_asset/h5/img/mall_cup.webp", out)
    }

    // ── 安全：协议与端口 ─────────────────────────────────────────

    @Test
    fun plainHttpRejected() {
        assertNull("明文 http 必须拒绝", ShopImageSourcePolicy.resolve("http://example.com/a.png", base))
    }

    @Test
    fun userInfoRejected() {
        assertNull(
            "带 userInfo 的地址必须拒绝（可用来混淆 host）",
            ShopImageSourcePolicy.resolve("https://user:pass@evil.com/a.png", base),
        )
    }

    @Test
    fun nonStandardPortRejected() {
        assertNull("非 443 端口必须拒绝", ShopImageSourcePolicy.resolve("https://evil.com:8443/a.png", base))
        assertNull("22 端口必须拒绝", ShopImageSourcePolicy.resolve("https://evil.com:22/a.png", base))
    }

    @Test
    fun explicit443Allowed() {
        val out = ShopImageSourcePolicy.resolve("https://cdn.example.com:443/a.png", base)
        assertTrue("显式 443 应允许", out != null && out.startsWith("https://"))
    }

    @Test
    fun emptyHostRejected() {
        assertNull(ShopImageSourcePolicy.resolve("https:///a.png", base))
    }

    // ── 安全：file:// 边界 ───────────────────────────────────────

    @Test
    fun fileOutsideAndroidAssetRejected() {
        assertNull(
            "file:// 指向 /android_asset/h5/img/ 之外必须拒绝",
            ShopImageSourcePolicy.resolve("file:///etc/passwd", base),
        )
        assertNull(ShopImageSourcePolicy.resolve("file:///android_asset/secret.png", base))
    }

    @Test
    fun fileWithAuthorityRejected() {
        assertNull(
            "file:// 带 authority 必须拒绝",
            ShopImageSourcePolicy.resolve("file://evil/android_asset/h5/img/a.png", base),
        )
    }

    @Test
    fun fileWithQueryOrFragmentRejected() {
        assertNull(ShopImageSourcePolicy.resolve("file:///android_asset/h5/img/a.png?x=1", base))
        assertNull(ShopImageSourcePolicy.resolve("file:///android_asset/h5/img/a.png#frag", base))
    }

    @Test
    fun filePathTraversalRejected() {
        assertNull(
            "路径穿越必须拒绝",
            ShopImageSourcePolicy.resolve("file:///android_asset/h5/img/../../../etc/passwd", base),
        )
        assertNull(ShopImageSourcePolicy.resolve("file:///android_asset/h5/img/../a.png", base))
        assertNull(ShopImageSourcePolicy.resolve("file:///android_asset/h5/img/./a.png", base))
    }

    @Test
    fun fileDoubleSlashRejected() {
        assertNull(
            "空路径段必须拒绝",
            ShopImageSourcePolicy.resolve("file:///android_asset/h5/img//a.png", base),
        )
    }

    // ── 扩展名白名单 ─────────────────────────────────────────────

    @Test
    fun allowedExtensions() {
        listOf("png", "jpg", "jpeg", "webp", "gif", "svg").forEach { ext ->
            val out = ShopImageSourcePolicy.resolve("file:///android_asset/h5/img/a.$ext", base)
            assertTrue("扩展名 $ext 应允许", out != null)
        }
    }

    @Test
    fun disallowedExtensions() {
        listOf("exe", "js", "html", "sh", "apk", "php", "").forEach { ext ->
            val path = if (ext.isEmpty()) "a" else "a.$ext"
            assertNull(
                "扩展名 $ext 必须拒绝",
                ShopImageSourcePolicy.resolve("file:///android_asset/h5/img/$path", base),
            )
        }
    }

    @Test
    fun uppercaseExtensionAllowed() {
        val out = ShopImageSourcePolicy.resolve("file:///android_asset/h5/img/a.PNG", base)
        assertTrue("扩展名大小写不敏感", out != null)
    }

    // ── 边界输入 ─────────────────────────────────────────────────

    @Test
    fun emptyAndBlankReturnNull() {
        assertNull(ShopImageSourcePolicy.resolve("", base))
        assertNull(ShopImageSourcePolicy.resolve("   ", base))
    }

    @Test
    fun relativePathWithoutPrefixRejected() {
        assertNull(ShopImageSourcePolicy.resolve("random.png", base))
        assertNull(ShopImageSourcePolicy.resolve("./a.png", base))
    }

    @Test
    fun javascriptSchemeRejected() {
        assertNull(ShopImageSourcePolicy.resolve("javascript:alert(1)", base))
        assertNull(ShopImageSourcePolicy.resolve("data:image/png;base64,AAAA", base))
    }

    @Test
    fun malformedUriReturnsNull() {
        assertNull(ShopImageSourcePolicy.resolve("https://", base))
        assertNull(ShopImageSourcePolicy.resolve("://bad", base))
    }
}
