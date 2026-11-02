package ge.mo.lin.ui

import androidx.test.ext.junit.runners.AndroidJUnit4
import ge.mo.lin.common.network.ApiEnvelope
import ge.mo.lin.common.network.CardsInviteResult
import kotlinx.serialization.json.Json
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith

@RunWith(AndroidJUnit4::class)
class CardsInviteParseTest {
    private val json = Json { ignoreUnknownKeys = true; isLenient = true }

    @Test
    fun waitingInviteWithEmptyHandArrayParses() {
        val raw = """
            {"data":{"game":{"id":"1","conversationId":"17","hostUserId":"3","guestUserId":"33","turnUserId":"3","status":"WAITING","winnerUserId":null,"myHand":[],"myHandCount":0,"oppHandCount":0,"lastPlay":null,"updatedAt":"2026-10-13T23:23:42.437Z"},"inviteText":"掼蛋邀请"},"meta":{"requestId":"x","timestamp":"t"}}
        """.trimIndent()
        val envelope = json.decodeFromString(ApiEnvelope.serializer(CardsInviteResult.serializer()), raw)
        assertEquals("WAITING", envelope.data.game.status)
        assertTrue(envelope.data.game.handOrEmpty().isEmpty())
    }

    @Test
    fun legacyNullMyHandAlsoParsesAfterClientFix() {
        val raw = """
            {"data":{"game":{"id":"1","conversationId":"17","hostUserId":"3","guestUserId":"33","turnUserId":"3","status":"WAITING","winnerUserId":null,"myHand":null,"myHandCount":0,"oppHandCount":0,"lastPlay":null,"updatedAt":"2026-10-13T23:23:42.437Z"},"inviteText":"掼蛋邀请"},"meta":{"requestId":"x","timestamp":"t"}}
        """.trimIndent()
        val envelope = json.decodeFromString(ApiEnvelope.serializer(CardsInviteResult.serializer()), raw)
        assertEquals("WAITING", envelope.data.game.status)
        assertTrue(envelope.data.game.handOrEmpty().isEmpty())
    }
}
