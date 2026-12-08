package ge.mo.lin.feature.gift

// GiftAssetResolverTest.kt — 礼物资源解析的工业级测试。
//
// 为什么需要这个文件：GiftAssetResolver 决定「哪个礼物播放哪个 SVGA」，
// 并且带着一条安全边界——已下线的礼物资源不允许回放（防止服务端返回
// 已删除的路径时客户端崩在找不到文件上）。这条边界此前没有任何测试。
//
// 覆盖维度：
//   - 正常：按 code / 按 name / 按 animationUrl / 按 iconUrl 解析
//   - 边界：null、空串、空白、前后空格
//   - 安全：已下线 code/name 必须返回 null；非 catalog 的 svga 路径必须拒绝
//   - 路径归一化：file:///android_asset/、asset:///、assets/、前导斜杠、http(s) 必须拒绝
//   - 一致性：同一个礼物无论从哪个入口解析，结果必须相同

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Test

class GiftAssetResolverTest {

    // ── 正常路径 ─────────────────────────────────────────────────

    @Test
    fun resolveByCode() {
        val a = GiftAssetResolver.resolve(giftCode = "clover")
        assertNotNull("clover 应能解析", a)
        assertEquals("四叶草", a!!.displayName)
        assertEquals("svgassets/四叶草.svga", a.svgaAssetPath)
        assertEquals("svgassets/四叶草.png", a.iconAssetPath)
    }

    @Test
    fun resolveByName() {
        val a = GiftAssetResolver.resolve(giftName = "紫色玫瑰")
        assertNotNull(a)
        assertEquals("purple_rose", GiftAssetResolver.resolve(giftCode = "purple_rose")?.displayName?.let { "purple_rose" })
        assertEquals("svgassets/紫色玫瑰.svga", a!!.svgaAssetPath)
    }

    @Test
    fun resolveByAnimationUrl() {
        val a = GiftAssetResolver.resolve(animationUrl = "svgassets/钻石.svga")
        assertNotNull("按 SVGA 路径应能解析", a)
        assertEquals("钻石", a!!.displayName)
    }

    @Test
    fun resolveByIconUrl() {
        val a = GiftAssetResolver.resolve(iconUrl = "svgassets/旋转木马.png")
        assertNotNull("按图标路径应能解析", a)
        assertEquals("旋转木马", a!!.displayName)
    }

    @Test
    fun codeTakesPrecedenceOverName() {
        // code 与 name 同时给且指向不同礼物时，code 优先。
        val a = GiftAssetResolver.resolve(giftCode = "clover", giftName = "钻石")
        assertEquals("code 应优先", "四叶草", a!!.displayName)
    }

    // ── 边界：空输入 ─────────────────────────────────────────────

    @Test
    fun allNullReturnsNull() {
        assertNull(GiftAssetResolver.resolve())
    }

    @Test
    fun emptyStringsReturnNull() {
        assertNull(GiftAssetResolver.resolve(giftCode = "", animationUrl = "", iconUrl = "", giftName = ""))
        assertNull(GiftAssetResolver.resolve(giftCode = "   ", giftName = "\t\n"))
    }

    @Test
    fun unknownCodeReturnsNull() {
        assertNull(GiftAssetResolver.resolve(giftCode = "not_a_real_gift"))
        assertNull(GiftAssetResolver.resolve(giftName = "不存在的礼物"))
    }

    @Test
    fun whitespaceIsTrimmed() {
        val a = GiftAssetResolver.resolve(giftCode = "  clover  ")
        assertNotNull("前后空格应被 trim", a)
        assertEquals("四叶草", a!!.displayName)
    }

    // ── 安全：已下线资源必须拒绝 ─────────────────────────────────

    @Test
    fun retiredCodesRejected() {
        listOf("cupid", "pegasus", "dream_castle", "magpie_bridge", "meteor_shower", "crystal_shoe")
            .forEach { code ->
                assertNull("已下线礼物 $code 不应解析", GiftAssetResolver.resolve(giftCode = code))
            }
    }

    @Test
    fun retiredNamesRejected() {
        listOf("丘比特", "天马", "梦幻城堡", "鹊桥相会", "流星雨", "水晶鞋")
            .forEach { name ->
                assertNull("已下线礼物 $name 不应解析", GiftAssetResolver.resolve(giftName = name))
            }
    }

    @Test
    fun retiredCodeRejectedEvenWithValidAnimationUrl() {
        // 已下线 code + 合法 SVGA 路径：仍必须拒绝（code 判定在最前）。
        assertNull(
            GiftAssetResolver.resolve(
                giftCode = "cupid",
                animationUrl = "svgassets/四叶草.svga",
            ),
        )
    }

    @Test
    fun unknownSvgaPathRejected() {
        assertNull(
            "非 catalog 的 svga 路径必须拒绝",
            GiftAssetResolver.resolve(animationUrl = "svgassets/不存在的动画.svga"),
        )
    }

    @Test
    fun unknownIconPathRejected() {
        assertNull(
            "非 catalog 的图标路径必须拒绝",
            GiftAssetResolver.resolve(iconUrl = "svgassets/不存在的图标.png"),
        )
    }

    @Test
    fun remoteUrlRejected() {
        assertNull(
            "远程 URL 不应被当成资源路径",
            GiftAssetResolver.resolve(animationUrl = "https://evil.example.com/x.svga"),
        )
        assertNull(GiftAssetResolver.resolve(iconUrl = "http://evil.example.com/x.png"))
    }

    // ── 路径归一化 ───────────────────────────────────────────────

    @Test
    fun pathPrefixesNormalized() {
        val expected = "钻石"
        listOf(
            "svgassets/钻石.svga",
            "/svgassets/钻石.svga",
            "assets/svgassets/钻石.svga",
            "asset:///svgassets/钻石.svga",
            "file:///android_asset/svgassets/钻石.svga",
        ).forEach { path ->
            val a = GiftAssetResolver.resolve(animationUrl = path)
            assertNotNull("路径前缀 $path 应能归一化", a)
            assertEquals("路径 $path 应解析到钻石", expected, a!!.displayName)
        }
    }

    @Test
    fun trailingAndLeadingWhitespaceInPath() {
        val a = GiftAssetResolver.resolve(animationUrl = "  svgaassets  ".let { "  svgassets/钻石.svga  " })
        assertNotNull("路径前后空格应被 trim", a)
        assertEquals("钻石", a!!.displayName)
    }

    // ── iconAssetPath 便捷入口 ───────────────────────────────────

    @Test
    fun iconAssetPathByCodeOrName() {
        assertEquals("svgassets/四叶草.png", GiftAssetResolver.iconAssetPath("clover"))
        assertEquals("svgassets/四叶草.png", GiftAssetResolver.iconAssetPath("四叶草"))
        assertNull(GiftAssetResolver.iconAssetPath("cupid"))
        assertNull(GiftAssetResolver.iconAssetPath(""))
    }

    // ── 一致性：不同入口同一礼物结果相同 ─────────────────────────

    @Test
    fun allEntryPointsAgree() {
        val byCode = GiftAssetResolver.resolve(giftCode = "clover")!!
        val byName = GiftAssetResolver.resolve(giftName = "四叶草")!!
        val bySvga = GiftAssetResolver.resolve(animationUrl = "svgassets/四叶草.svga")!!
        val byIcon = GiftAssetResolver.resolve(iconUrl = "svgassets/四叶草.png")!!

        assertEquals(byCode.svgaAssetPath, byName.svgaAssetPath)
        assertEquals(byCode.svgaAssetPath, bySvga.svgaAssetPath)
        assertEquals(byCode.svgaAssetPath, byIcon.svgaAssetPath)
        assertEquals(byCode.iconAssetPath, byName.iconAssetPath)
        assertEquals(byCode.displayName, bySvga.displayName)
    }

    // ── scaleType 映射 ───────────────────────────────────────────

    @Test
    fun scaleTypeMatchesFit() {
        val contain = GiftAssetResolver.Assets("a", "b", "c", GiftAssetResolver.Fit.Contain)
        val cover = GiftAssetResolver.Assets("a", "b", "c", GiftAssetResolver.Fit.Cover)
        assertEquals(android.widget.ImageView.ScaleType.FIT_CENTER, contain.scaleType())
        assertEquals(android.widget.ImageView.ScaleType.CENTER_CROP, cover.scaleType())
    }

    @Test
    fun contentZoomDefaultsToOne() {
        val a = GiftAssetResolver.Assets("a", "b", "c")
        assertEquals(1f, a.contentZoom, 0.0001f)
        assertEquals(GiftAssetResolver.Fit.Contain, a.fit)
    }
}
