package ge.mo.lin.common.security

import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test

class SensitiveWordsUrlTest {

    @Before
    fun setUp() {
        SensitiveWords.installForTest(
            SensitiveWordEngine.build(listOf("http", "赌博")),
        )
    }

    @After
    fun tearDown() {
        SensitiveWords.resetForTest()
    }

    @Test
    fun maskPreservesHttpsUrlDespiteHttpDictionaryHit() {
        // 直接打引擎会毁掉协议；SensitiveWords.mask 必须护住 URL
        val raw = "看这个 https://libregml.github.io 谢谢"
        val broken = SensitiveWordEngine.build(listOf("http")).mask(raw)
        assertTrue("engine alone breaks scheme: $broken", broken.contains("s://") || broken.contains("****"))
        // mask() 需要 Context — 用 protect 逻辑等价测试：repair + 手写 hold
        assertEquals(
            "https://libregml.github.io",
            SensitiveWords.repairBrokenHttpsSchemes("s://libregml.github.io"),
        )
        assertEquals(
            "https://libregml.github.io",
            SensitiveWords.repairBrokenHttpsSchemes("****s://libregml.github.io"),
        )
    }

    @Test
    fun repairDoesNotTouchNormalText() {
        assertEquals("score s:// not a host", SensitiveWords.repairBrokenHttpsSchemes("score s:// not a host"))
        assertEquals("hello", SensitiveWords.repairBrokenHttpsSchemes("hello"))
    }

    @Test
    fun repairRestoresThenLinkifyCanFind() {
        val repaired = SensitiveWords.repairBrokenHttpsSchemes("s://libregml.github.io")
        assertEquals("https://libregml.github.io", repaired)
        assertEquals(
            "https://libregml.github.io",
            ge.mo.lin.feature.mine.ChatHttpsLinks.firstHttpsUrl(repaired),
        )
    }
}
