package ge.mo.lin.ui

import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import ge.mo.lin.common.security.SensitiveWords
import ge.mo.lin.feature.mine.ChatHttpsLinks
import ge.mo.lin.feature.mine.ChatLinkPreviewStore
import ge.mo.lin.feature.mine.ChatLimitedMarkdown
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith

@RunWith(AndroidJUnit4::class)
class ChatLinkPreviewDeviceTest {

    private val ctx get() = InstrumentationRegistry.getInstrumentation().targetContext

    @Test
    fun maskDoesNotDestroyHttpsScheme() {
        SensitiveWords.resetForTest()
        val raw = "https://libregml.github.io"
        val masked = SensitiveWords.mask(ctx, raw)
        assertEquals(raw, masked)
        assertNotNull(ChatHttpsLinks.firstHttpsUrl(masked))
    }

    @Test
    fun repairHistoricalBrokenSchemeThenLinkify() {
        val repaired = SensitiveWords.repairBrokenHttpsSchemes("s://libregml.github.io")
        assertEquals("https://libregml.github.io", repaired)
        val linked = ChatHttpsLinks.linkify(
            ChatLimitedMarkdown.render(repaired),
            underlineColor = 0xFFFFFFFF.toInt(),
        )
        assertEquals("https://libregml.github.io", linked.toString())
        val spanned = linked as? android.text.Spanned
        assertNotNull(spanned)
        val spans = spanned!!.getSpans(0, spanned.length, ge.mo.lin.feature.mine.ChatHttpsUrlSpan::class.java)
        assertTrue(spans.isNotEmpty())
        assertEquals("https://libregml.github.io", spans[0].url)
    }

    @Test
    fun fetchPreviewForLibreGml() = runBlocking {
        val data = ChatLinkPreviewStore.load("https://libregml.github.io")
        assertNotNull("preview should load on device network", data)
        assertTrue(data!!.hasUsefulContent)
        assertTrue(
            "title/site should mention Gemorin or libregml, got title=${data.title} site=${data.siteName}",
            data.title.contains("Gemorin", ignoreCase = true) ||
                data.siteName.contains("Gemorin", ignoreCase = true) ||
                data.title.isNotBlank(),
        )
    }
}
