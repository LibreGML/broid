package ge.mo.lin.common.security

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class SensitiveWordEngineTest {
    private val engine = SensitiveWordEngine.build(
        listOf("毛泽东", "江泽民", "下台", "AV", "法轮功", "习近评"),
    )

    @Test fun detectsPlainHit() {
        assertTrue(engine.contains("今天说毛泽东如何"))
        assertFalse(engine.contains("今天天气不错"))
    }

    @Test fun detectsNoiseEvasion() {
        assertTrue(engine.contains("毛 泽 东"))
        assertTrue(engine.contains("毛.泽.东"))
        assertTrue(engine.contains("毛\u200B泽\u200B东"))
    }

    @Test fun masksWithStarsKeepingLength() {
        assertEquals("今天说***如何", engine.mask("今天说毛泽东如何"))
        // Noise between significant chars is included in the masked original span (5 code units).
        assertEquals("*****", engine.mask("毛.泽.东"))
    }

    @Test fun asciiShortNeedsBoundary() {
        assertTrue(engine.contains("看AV盘"))
        assertTrue(engine.contains("AV"))
        assertFalse(engine.contains("have"))
        assertFalse(engine.contains("HAVE"))
        assertEquals("看**盘", engine.mask("看AV盘"))
    }

    @Test fun fullwidthFold() {
        assertTrue(engine.contains("ＡＶ种子")) // fullwidth A V with boundary via CJK
    }

    @Test fun skipsSingleCharDictionaryNoise() {
        val soft = SensitiveWordEngine.build(listOf("买", "卖", "党", "下台"))
        assertFalse(soft.contains("我去买菜"))
        assertTrue(soft.contains("领导班子下台"))
    }
}
