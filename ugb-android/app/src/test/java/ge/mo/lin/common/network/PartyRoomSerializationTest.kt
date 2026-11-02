package ge.mo.lin.common.network

import kotlinx.serialization.json.Json
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Test

class PartyRoomSerializationTest {
    @Test
    fun preservesEverySharedBigIntIdentifierAsString() {
        val envelope = Json.decodeFromString<ApiEnvelope<PartyRoomList>>(
            """
            {
              "data": {
                "items": [{
                  "id": "9007199254740993",
                  "ownerUserId": "9007199254740994",
                  "conversationId": "9007199254740995",
                  "title": "测试房间",
                  "category": "MUSIC",
                  "owner": {
                    "id": "9007199254740994",
                    "nickname": "房主",
                    "avatarId": "9007199254740996"
                  }
                }],
                "total": 1,
                "page": 1,
                "pageSize": 20,
                "nextCursor": null,
                "hasMore": false
              },
              "meta": {
                "requestId": "req-test",
                "timestamp": "2026-09-16T08:00:00Z",
                "pagination": { "nextCursor": null, "hasMore": false }
              }
            }
            """.trimIndent()
        )
        val room = envelope.data.items.single()

        assertEquals("9007199254740993", room.id)
        assertEquals("9007199254740994", room.ownerUserId)
        assertEquals("9007199254740995", room.conversationId)
        assertEquals("9007199254740996", room.owner.avatarId)
        assertNull(room.coverUrl)
        assertEquals("req-test", envelope.meta.requestId)
        assertFalse(envelope.meta.pagination?.hasMore ?: true)
    }

    @Test
    fun decodesCategoryListInsideEnvelope() {
        val envelope = Json.decodeFromString<ApiEnvelope<PartyCategoryList>>(
            """
            {
              "data": {
                "items": [{
                  "id": "MUSIC",
                  "label": "点唱",
                  "sortOrder": 10,
                  "openRoomCount": 2,
                  "activeMemberCount": 7
                }],
                "totals": { "openRoomCount": 2, "activeMemberCount": 7 },
                "version": "2026-09-16T08:00:00.000Z"
              },
              "meta": { "requestId": "req-cat", "timestamp": "2026-09-16T08:00:00Z" }
            }
            """.trimIndent()
        )

        val category = envelope.data.items.single()
        assertEquals("MUSIC", category.id)
        assertEquals("点唱", category.label)
        assertEquals(2, category.openRoomCount)
        assertEquals("req-cat", envelope.meta.requestId)
        assertNull(envelope.meta.pagination)
    }
}
