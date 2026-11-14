package ge.mo.lin.feature.mine

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class ChatHttpsLinksTest {

    @Test
    fun findsHttpsAndTrimsTrailingPunctuation() {
        val matches = ChatHttpsLinks.findAll("看这个 https://libregml.github.io。谢谢")
        assertEquals(1, matches.size)
        assertEquals("https://libregml.github.io", matches[0].url)
    }

    @Test
    fun rejectsHttpAndLocalhost() {
        assertNull(ChatHttpsLinks.firstHttpsUrl("http://example.com"))
        assertNull(ChatHttpsLinks.firstHttpsUrl("https://localhost/x"))
        assertNull(ChatHttpsLinks.firstHttpsUrl("https://127.0.0.1/x"))
        assertNull(ChatHttpsLinks.firstHttpsUrl("https://192.168.1.1/x"))
    }

    @Test
    fun parseHtmlReadsOpenGraph() {
        val html = """
            <html><head>
            <meta property="og:title" content="Gemorin 小屋" />
            <meta property="og:site_name" content="Gemorin" />
            <meta property="og:description" content="技术学习与个人成长的知识库" />
            <title>ignored</title>
            </head></html>
        """.trimIndent()
        val data = ChatLinkPreviewStore.parseHtml("https://libregml.github.io/", html)!!
        assertEquals("Gemorin 小屋", data.title)
        assertEquals("Gemorin", data.siteName)
        assertTrue(data.description.contains("知识库"))
        assertTrue(data.hasUsefulContent)
    }

    @Test
    fun parseHtmlFallsBackToTitle() {
        val html = "<html><head><title>Only Title &amp; More</title></head></html>"
        val data = ChatLinkPreviewStore.parseHtml("https://example.com", html)!!
        assertEquals("Only Title & More", data.title)
        assertFalse(data.description.isNotBlank() && data.title.isBlank())
    }
}
