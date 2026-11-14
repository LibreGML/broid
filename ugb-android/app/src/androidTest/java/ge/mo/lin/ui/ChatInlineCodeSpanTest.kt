package ge.mo.lin.ui

import android.text.Spanned
import androidx.test.ext.junit.runners.AndroidJUnit4
import ge.mo.lin.feature.mine.ChatInlineCodeSpan
import ge.mo.lin.feature.mine.ChatLimitedMarkdown
import ge.mo.lin.feature.mine.ChatSpoilerSpan
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith

@RunWith(AndroidJUnit4::class)
class ChatInlineCodeSpanTest {

    @Test
    fun inlineCodeAppliesRoundedReplacementSpan() {
        val cs = ChatLimitedMarkdown.render("用 `foo` 吧", outgoing = false)
        assertEquals("用 foo 吧", cs.toString())
        require(cs is Spanned)
        val start = cs.toString().indexOf("foo")
        val end = start + 3
        val spans = cs.getSpans(start, end, ChatInlineCodeSpan::class.java)
        assertTrue(spans.isNotEmpty())
        assertEquals("foo", spans[0].code)
    }

    @Test
    fun outgoingUsesDarkerCodeBackground() {
        val inc = ChatLimitedMarkdown.render("`x`", outgoing = false) as Spanned
        val out = ChatLimitedMarkdown.render("`x`", outgoing = true) as Spanned
        val bgIn = ChatInlineCodeSpan.backgroundColor(false)
        val bgOut = ChatInlineCodeSpan.backgroundColor(true)
        assertEquals(bgIn, inc.getSpans(0, 1, ChatInlineCodeSpan::class.java).first().let {
            ChatInlineCodeSpan.backgroundColor(false)
        })
        val aIn = (bgIn ushr 24) and 0xff
        val aOut = (bgOut ushr 24) and 0xff
        assertTrue("outgoing bg should be stronger, in=$aIn out=$aOut", aOut > aIn)
        assertTrue(inc.getSpans(0, 1, ChatInlineCodeSpan::class.java).isNotEmpty())
        assertTrue(out.getSpans(0, 1, ChatInlineCodeSpan::class.java).isNotEmpty())
    }

    @Test
    fun renderStripsPairedBackticks() {
        assertEquals("命令 ls -la 结束", ChatLimitedMarkdown.render("命令 `ls -la` 结束").toString())
    }

    @Test
    fun renderKeepsUnpairedBacktickLiteral() {
        assertEquals("只有一个`符号", ChatLimitedMarkdown.render("只有一个`符号").toString())
    }

    @Test
    fun renderDoesNotCrossLine() {
        assertEquals("`a\nb`", ChatLimitedMarkdown.render("`a\nb`").toString())
    }

    @Test
    fun renderEmptyOrBlankPairStaysLiteral() {
        assertEquals("``", ChatLimitedMarkdown.render("``").toString())
        assertEquals("` `", ChatLimitedMarkdown.render("` `").toString())
    }

    @Test
    fun renderCodeDoesNotParseNestedMarkdown() {
        assertEquals(
            "x **a**||b||~~c~~ y",
            ChatLimitedMarkdown.render("x `**a**||b||~~c~~` y").toString(),
        )
    }

    @Test
    fun renderCodeBesideSpoilerAndBold() {
        assertEquals(
            "粗 与 code 与 藏",
            ChatLimitedMarkdown.render("**粗** 与 `code` 与 ||藏||").toString(),
        )
    }

    @Test
    fun renderCodeInsideBold() {
        assertEquals("前 内 后", ChatLimitedMarkdown.render("前 **`内`** 后").toString())
    }

    @Test
    fun renderCodeInsideSpoilerStripsMarkers() {
        val cs = ChatLimitedMarkdown.render("||用 `x` 吧||") as Spanned
        assertEquals("用 x 吧", cs.toString())
        val spoilers = cs.getSpans(0, cs.length, ChatSpoilerSpan::class.java)
        assertEquals(1, spoilers.size)
        assertEquals("用 x 吧", spoilers[0].plainText)
    }

    @Test
    fun spoilerWrapsInnerCodePlain() {
        val cs = ChatLimitedMarkdown.render("||`secret`||", outgoing = false) as Spanned
        assertEquals("secret", cs.toString())
        val spoilers = cs.getSpans(0, cs.length, ChatSpoilerSpan::class.java)
        assertEquals(1, spoilers.size)
        assertEquals("secret", spoilers[0].plainText)
    }

    @Test
    fun renderFenceStillWorksWithInlineNearby() {
        val md = "前置 `inline`\n```\nblock\n```\n后置"
        val out = ChatLimitedMarkdown.render(md).toString()
        assertTrue(out.contains("inline"))
        assertTrue(out.contains("block"))
        assertFalse(out.contains("`inline`"))
    }
}
