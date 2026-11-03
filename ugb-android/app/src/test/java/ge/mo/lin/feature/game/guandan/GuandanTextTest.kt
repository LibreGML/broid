package ge.mo.lin.feature.game.guandan

import ge.mo.lin.common.network.GuandanCard
import ge.mo.lin.common.network.GuandanCombo
import ge.mo.lin.common.network.GuandanPlay
import ge.mo.lin.feature.game.dual.MiniGameType
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class GuandanTextTest {
    @Test
    fun formatsCardsAndJokers() {
        assertEquals("♥A", GuandanText.card(GuandanCard(id = "H14-0", suit = "H", rank = 14)))
        assertEquals("大王", GuandanText.card(GuandanCard(id = "J17-1", suit = "J", rank = 17)))
        assertTrue(GuandanText.isRed(GuandanCard(suit = "D", rank = 3)))
    }

    @Test
    fun formatsPlaysAndPasses() {
        val play = GuandanPlay(
            seat = 1,
            cards = listOf(GuandanCard(suit = "S", rank = 9), GuandanCard(suit = "C", rank = 9)),
            combo = GuandanCombo(type = "PAIR", size = 2, key = 9, label = "对9"),
        )
        assertEquals("♠9 ♣9\n对9", GuandanText.play(play, "不出"))
        assertEquals("不出", GuandanText.play(GuandanPlay(seat = 2, pass = true), "不出"))
    }

    @Test
    fun countdownNeverNegative() {
        assertEquals(0, GuandanText.secondsLeft("2020-01-01T00:00:00Z"))
        assertEquals(0, GuandanText.secondsLeft("not-a-date"))
        assertEquals(30, GuandanText.secondsLeft("1970-01-01T00:00:40Z", nowMs = 10_000L))
    }

    @Test
    fun parsesGuandanInviteMarkers() {
        val room = MiniGameType.parse("掼蛋房间邀请 · 房号 012345\nugb_guandan:012345\n点开入座")
        assertEquals(MiniGameType.GUANDAN, room?.type)
        assertEquals("012345", room?.gameId)
        val party = MiniGameType.parse("掼蛋组队邀请\nugb_guandanparty:77\n点开加入")
        assertEquals(MiniGameType.GUANDAN_PARTY, party?.type)
        assertEquals("[掼蛋组队邀请]", MiniGameType.previewOf("掼蛋组队邀请\nugb_guandanparty:77"))
        assertTrue(MiniGameType.CARDS.isGuandan)
    }
}
