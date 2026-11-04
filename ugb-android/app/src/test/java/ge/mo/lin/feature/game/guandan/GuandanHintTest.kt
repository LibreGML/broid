package ge.mo.lin.feature.game.guandan

import ge.mo.lin.common.network.GuandanCard
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class GuandanHintTest {
    private fun c(suit: String, rank: Int, deck: Int = 0) = GuandanCard(id = "$suit$rank-$deck", suit = suit, rank = rank, deck = deck)

    private val level = 2

    @Test
    fun interpretsCoreShapesLikeServer() {
        assertEquals(GuandanHint.PAIR, GuandanHint.best(listOf(c("S", 9), c("C", 9)), level, null)?.type)
        assertEquals(
            GuandanHint.STRAIGHT,
            GuandanHint.best(listOf(c("S", 3), c("C", 4), c("D", 5), c("S", 6), c("S", 7)), level, null)?.type,
        )
        assertEquals(
            GuandanHint.STRAIGHT_FLUSH,
            GuandanHint.best(listOf(c("S", 3), c("S", 4), c("S", 5), c("S", 6), c("S", 7)), level, null)?.type,
        )
        // 逢人配（红心级牌）补成对子
        assertEquals(GuandanHint.PAIR, GuandanHint.best(listOf(c("S", 9), c("H", 2)), level, null)?.type)
        assertEquals(
            GuandanHint.JOKER_BOMB,
            GuandanHint.best(listOf(c("J", 16), c("J", 16, 1), c("J", 17), c("J", 17, 1)), level, null)?.type,
        )
        assertNull(GuandanHint.best(listOf(c("S", 9), c("C", 10)), level, null))
    }

    @Test
    fun followSuggestsSmallestSameShapeFirst() {
        val hand = listOf(c("S", 13), c("C", 13), c("S", 8), c("D", 8), c("S", 5), c("C", 5), c("D", 4))
        val prev = GuandanHint.Combo(GuandanHint.PAIR, 2, 6)
        val hints = GuandanHint.suggestions(hand, level, prev)
        assertTrue(hints.isNotEmpty())
        assertEquals(setOf(8), hints.first().map { it.rank }.toSet())
        assertEquals(setOf(13), hints[1].map { it.rank }.toSet())
    }

    @Test
    fun bombsComeAfterSoftMovesAndDoNotGetSplit() {
        val hand = listOf(c("S", 7), c("C", 7), c("D", 7), c("H", 7), c("S", 14), c("D", 3))
        val prev = GuandanHint.Combo(GuandanHint.SINGLE, 1, 10)
        val hints = GuandanHint.suggestions(hand, level, prev)
        assertEquals(listOf(14), hints.first().map { it.rank })
        val firstBomb = hints.indexOfFirst { it.size == 4 }
        assertTrue(firstBomb > 0)
        // 不拆 7 炸当单张压 10
        assertTrue(hints.none { it.size == 1 && it[0].rank == 7 })
    }

    @Test
    fun noHintWhenNothingBeats() {
        val hand = listOf(c("S", 3), c("D", 4))
        val prev = GuandanHint.Combo(GuandanHint.PAIR, 2, 14)
        assertTrue(GuandanHint.suggestions(hand, level, prev).isEmpty())
    }

    @Test
    fun leadStartsFromSmallestCards() {
        val hand = listOf(c("S", 13), c("S", 3), c("C", 3), c("D", 9))
        val first = GuandanHint.suggestions(hand, level, null).first()
        assertEquals(listOf(3, 3), first.map { it.rank })
    }

    @Test
    fun groupHandPutsJokersLevelThenHighToLow() {
        val hand = listOf(c("S", 3), c("H", 2), c("J", 16), c("S", 14), c("C", 2), c("J", 17), c("D", 3))
        val groups = GuandanHint.groupHand(hand, level)
        assertEquals(listOf(listOf(17), listOf(16), listOf(2, 2), listOf(14), listOf(3, 3)), groups.map { g -> g.map { it.rank } })
        // 配（红心级牌）排在级牌组末尾
        assertNotNull(groups[2].last().takeIf { it.suit == "H" })
    }

    @Test
    fun checkGivesLabelOrReason() {
        val prev = GuandanHint.Combo(GuandanHint.PAIR, 2, 9)
        val ok = GuandanHint.check(listOf(c("S", 12), c("D", 12)), level, prev)
        assertEquals("对Q", (ok as GuandanHint.Check.Ok).label)
        assertEquals(GuandanHint.Check.CannotBeat, GuandanHint.check(listOf(c("S", 5), c("D", 5)), level, prev))
        assertEquals(GuandanHint.Check.NotACombo, GuandanHint.check(listOf(c("S", 5), c("D", 6)), level, prev))
        assertEquals(GuandanHint.Check.Empty, GuandanHint.check(emptyList(), level, prev))
        // 级牌显示级牌点数，炸弹带张数
        val lv = 7
        val bomb = GuandanHint.check(listOf(c("S", 7), c("C", 7), c("D", 7), c("S", 7, 1)), lv, null)
        assertEquals("四炸 7", (bomb as GuandanHint.Check.Ok).label)
        val straight = GuandanHint.check(listOf(c("S", 10), c("C", 11), c("D", 12), c("S", 13), c("S", 14)), level, null)
        assertEquals("顺子 A", (straight as GuandanHint.Check.Ok).label)
    }

    @Test
    fun groupByTypeSeparatesBombsAndStraightFlush() {
        val hand = listOf(
            c("S", 9), c("C", 9), c("D", 9), c("S", 9, 1), // 四炸 9
            c("H", 3), c("H", 4), c("H", 5), c("H", 6), c("H", 7), // 红心同花顺
            c("S", 13), c("D", 13), c("C", 4),
        )
        val groups = GuandanHint.groupByType(hand, level)
        assertEquals(listOf(7, 6, 5, 4, 3), groups[0].map { it.rank })
        assertTrue(groups[0].all { it.suit == "H" })
        assertEquals(listOf(9, 9, 9, 9), groups[1].map { it.rank })
        assertEquals(hand.size, groups.sumOf { it.size })
        assertEquals(listOf(listOf(13, 13), listOf(4)), groups.drop(2).map { g -> g.map { it.rank } })
    }
}
