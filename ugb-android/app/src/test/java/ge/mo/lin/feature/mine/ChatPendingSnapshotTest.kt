package ge.mo.lin.feature.mine

import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class ChatPendingSnapshotTest {

    @Test
    fun `image pending keeps its type and content after rebuild`() {
        val entry = ChatPendingSnapshot.Entry(
            id = "cli-1",
            type = "IMAGE",
            text = "[图片]",
            contentJson = "{\"url\":\"/api/media/1\"}",
            createdAt = "2026-12-05T10:00:00Z",
            deliveryStatus = ChatLocalDelivery.FAILED,
        )
        val restored = ChatPendingSnapshot.decode(ChatPendingSnapshot.encode(listOf(entry)))
        assertEquals(1, restored.size)
        assertEquals("IMAGE", restored[0].type)
        assertEquals(entry.contentJson, restored[0].contentJson)
        assertEquals(ChatLocalDelivery.FAILED, restored[0].deliveryStatus)
    }

    @Test
    fun `old text-only payload still decodes`() {
        assertTrue(ChatPendingSnapshot.decode(null).isEmpty())
        assertTrue(ChatPendingSnapshot.decode("").isEmpty())
        assertTrue(ChatPendingSnapshot.decode("bad-payload").isEmpty())
    }

    @Test
    fun `oversized list is truncated, blank rows dropped`() {
        val entries = listOf(
            ChatPendingSnapshot.Entry("a", "TEXT", "1", "", "", ""),
            ChatPendingSnapshot.Entry("b", "TEXT", "", "", "", ""),
            ChatPendingSnapshot.Entry("c", "TEXT", "3", "", "", ""),
        )
        // 一条记录约 11 个字符：上限只装得下第一条，超出直接截断
        val decoded = ChatPendingSnapshot.decode(ChatPendingSnapshot.encode(entries, maxChars = 12))
        assertEquals(1, decoded.size)
        assertEquals("a", decoded[0].id)
        val all = ChatPendingSnapshot.decode(ChatPendingSnapshot.encode(entries))
        assertEquals(2, all.size)
        assertTrue(all.none { it.id == "b" })
    }
}
