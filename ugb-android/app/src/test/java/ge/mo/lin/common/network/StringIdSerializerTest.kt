package ge.mo.lin.common.network

import kotlinx.serialization.json.Json
import org.junit.Assert.assertEquals
import org.junit.Test

class StringIdSerializerTest {
    private val json = Json { ignoreUnknownKeys = true; explicitNulls = false }

    @Test
    fun `numeric server id decodes to string`() {
        val item = json.decodeFromString<FollowUserItem>("""{"id":9007199254740993,"nickname":"小七"}""")
        assertEquals("9007199254740993", item.id)
    }

    @Test
    fun `string server id stays as is`() {
        val item = json.decodeFromString<FollowUserItem>("""{"id":"1024","nickname":"小八"}""")
        assertEquals("1024", item.id)
    }

    @Test
    fun `block item and cards last play share the same rule`() {
        val block = json.decodeFromString<BlockUserItem>("""{"id":42}""")
        assertEquals("42", block.id)
        val play = json.decodeFromString<CardsLastPlay>("""{"userId":7}""")
        assertEquals("7", play.userId)
    }
}
