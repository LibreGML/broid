package ge.mo.lin.common.network

import kotlinx.serialization.json.Json
import org.junit.Assert.assertEquals
import org.junit.Test

class CurrentUserSerializationTest {
    @Test
    fun preservesSharedLegacyIdAsExactString() {
        val user = Json.decodeFromString<CurrentUser>(
            """{"id":"9007199254740993","nickname":"旅行者小游"}"""
        )

        assertEquals("9007199254740993", user.id)
        assertEquals("旅行者小游", user.nickname)
    }
}
