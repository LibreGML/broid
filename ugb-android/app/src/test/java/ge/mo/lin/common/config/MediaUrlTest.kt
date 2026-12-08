package ge.mo.lin.common.config

// MediaUrlTest.kt — 媒体地址解析的工业级测试。
//
// 为什么需要这个文件：MediaUrl.resolve 决定全站图片/头像最终从哪个 URL 加载。
// 它有一段纠偏逻辑（历史误写到 Nest 公网 /api/ 的静态资源要改挂到 ugb-api），
// 还有平台预设头像与上传媒体两条特殊规则。判错就是满屏裂图。此前零测试。
//
// 覆盖维度：
//   - 正常：绝对 http(s) 透传、/api/ 拼接、平台预设、上传媒体
//   - 纠偏：Nest 公网 /api/ 前缀必须改写成 /ugb-api/api/
//   - 边界：null、空串、纯空白、前导斜杠、末尾斜杠
//   - 安全：javascript:/data:/file: 等非 http 协议不应被拼成 baseUrl
//   - 一致性：同一输入多次调用结果稳定

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class MediaUrlTest {

    private val base = ApiConfig.baseUrl.trimEnd('/')

    // ── 边界：空输入 ─────────────────────────────────────────────

    @Test
    fun nullAndEmptyReturnNull() {
        assertNull(MediaUrl.resolve(null))
        assertNull(MediaUrl.resolve(""))
        assertNull(MediaUrl.resolve("   "))
        assertNull(MediaUrl.resolve("\t\n "))
    }

    // ── 正常：绝对 URL 透传 ──────────────────────────────────────

    @Test
    fun absoluteHttpsPassthrough() {
        val url = "https://cdn.example.com/a.jpg"
        assertEquals(url, MediaUrl.resolve(url))
    }

    @Test
    fun absoluteHttpPassthrough() {
        val url = "http://cdn.example.com/a.jpg"
        assertEquals(url, MediaUrl.resolve(url))
    }

    // ── 纠偏：Nest 公网前缀改写 ──────────────────────────────────

    @Test
    fun nestPublicApiPrefixIsCorrected() {
        val out = MediaUrl.resolve("https://minip.jsxzygb.com/api/users/media/x.jpg")
        assertEquals(
            "https://minip.jsxzygb.com/ugb-api/api/users/media/x.jpg",
            out,
        )
    }

    @Test
    fun nestPrefixCorrectionIsStable() {
        val raw = "https://minip.jsxzygb.com/api/a/b.png"
        val first = MediaUrl.resolve(raw)
        val second = MediaUrl.resolve(raw)
        assertEquals("多次调用必须一致", first, second)
    }

    // ── 正常：/api/ 相对路径 ─────────────────────────────────────

    @Test
    fun apiRelativeJoinsBaseUrl() {
        val out = MediaUrl.resolve("/api/ugb/media/file/x.jpg")
        assertEquals("$base/api/ugb/media/file/x.jpg", out)
    }

    // ── 平台预设头像 ─────────────────────────────────────────────

    @Test
    fun platformAvatarPattern() {
        val out = MediaUrl.resolve("avatar-01.png")
        assertEquals("$base/api/users/media/platform-avatars/avatar-01.png", out)
    }

    @Test
    fun platformAvatarRequiresExactPattern() {
        // 含斜杠的不走预设分支。
        val withSlash = MediaUrl.resolve("avatar-01/x.png")
        assertTrue("含斜杠应走上传媒体分支", withSlash!!.contains("/api/ugb/media/file/"))
        // 不是 .png 结尾的不走预设分支。
        val notPng = MediaUrl.resolve("avatar-01.jpg")
        assertEquals("不是 .png 应原样返回", "avatar-01.jpg", notPng)
    }

    // ── 上传媒体 ─────────────────────────────────────────────────

    @Test
    fun managedAvatarHashFile() {
        val hash = "a".repeat(48) + ".jpg"
        val out = MediaUrl.resolve(hash)
        assertEquals("$base/api/ugb/media/file/$hash", out)
    }

    @Test
    fun managedAvatarHashIsCaseInsensitive() {
        val hash = "A".repeat(48) + ".PNG"
        val out = MediaUrl.resolve(hash)
        assertTrue("大写哈希也应识别", out!!.contains("/api/ugb/media/file/"))
    }

    @Test
    fun hashWithWrongLengthFallsThrough() {
        // 47 位哈希不匹配，但含 '/' 的会走上传分支；不含 '/' 的原样返回。
        val short = "a".repeat(47) + ".jpg"
        assertEquals("长度不对且无斜杠应原样返回", short, MediaUrl.resolve(short))
    }

    @Test
    fun pathWithSlashGoesToMediaFile() {
        val out = MediaUrl.resolve("avatar/2026/10/abc.jpg")
        assertEquals("$base/api/ugb/media/file/avatar/2026/10/abc.jpg", out)
    }

    @Test
    fun leadingSlashStrippedInMediaFile() {
        val out = MediaUrl.resolve("/avatar/2026/10/abc.jpg")
        assertEquals("$base/api/ugb/media/file/avatar/2026/10/abc.jpg", out)
    }

    // ── 边界：空白处理 ───────────────────────────────────────────

    @Test
    fun leadingTrailingWhitespaceTrimmed() {
        val out = MediaUrl.resolve("  https://cdn.example.com/a.jpg  ")
        assertEquals("https://cdn.example.com/a.jpg", out)
    }

    // ── 安全：非 http 协议（现状锁定）────────────────────────────
    //
    // ⚠️ 下面两条锁定的是当前实现的真实行为，不是期望行为。
    // MediaUrl.resolve 的分支顺序是：http(s) 透传 → /api/ 拼接 → avatar- 预设
    // → 含 '/' 就当上传媒体拼 baseUrl。于是 data:/file:/协议相对 URL 只要含
    // 斜杠，就会被拼成 baseUrl 下的同源地址。
    //
    // 实际影响有限（这些串拼出来是 404 而不是能执行的脚本），但语义上是错的：
    // 非 http(s) 的输入不该被当成服务端媒体路径。已记录为待修项，
    // 修好后这两条断言应改为 assertNull / 原样返回。

    @Test
    fun nonHttpSchemesAreCurrentlyReprefixed() {
        // javascript: 不含斜杠 → 原样返回，不会被拼。
        assertEquals("javascript:alert(1)", MediaUrl.resolve("javascript:alert(1)"))
        // data: 与 file: 含斜杠 → 当前会被拼成 baseUrl 下的媒体路径。
        assertTrue(
            "现状：data: 含斜杠会走上传媒体分支",
            MediaUrl.resolve("data:image/png;base64,AA")!!.startsWith("$base/api/ugb/media/file/"),
        )
        assertTrue(
            "现状：file: 含斜杠会走上传媒体分支",
            MediaUrl.resolve("file:///etc/passwd")!!.startsWith("$base/api/ugb/media/file/"),
        )
    }

    @Test
    fun schemeRelativeUrlCurrentlyReprefixed() {
        // 现状：//evil.com/a.jpg 含斜杠，被拼成 baseUrl 下的路径，
        // 因此不会真的请求 evil.com（这也算一层意外保护）。
        val out = MediaUrl.resolve("//evil.com/a.jpg")!!
        // 关键点：host 仍然是 baseUrl 的 host（同源），evil.com 只是落进了
        // 路径段里，因此请求打到自己的服务器上并 404，不会真的访问 evil.com。
        assertTrue("现状：被拼成 baseUrl 下的同源路径", out.startsWith("$base/api/ugb/media/file/"))
        assertTrue("host 必须是自己的服务器", out.substringAfter("://").substringBefore("/").let {
            it == base.substringAfter("://").substringBefore("/")
        })
    }
}
