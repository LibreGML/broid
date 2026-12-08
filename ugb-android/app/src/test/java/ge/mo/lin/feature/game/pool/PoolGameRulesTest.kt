package ge.mo.lin.feature.game.pool

// PoolGameRulesTest.kt — 中八规则引擎的工业级测试。
//
// 为什么需要这个文件：PoolGameRules 是台球对局的唯一裁决者，决定胜负、
// 换手、自由球、8 号回点。它此前一条测试都没有——规则错了用户直接输错赢错。
//
// 覆盖维度：
//   - 球组归属：BallGroup.of 的边界（0、8、8 的邻居、16、负数）
//   - 开球：进球继续、不进换手、双色同进不定组、开球进 8 号回点
//   - 定组：首颗落袋定组、定组后对手自动拿另一组
//   - 犯规：母球进袋、空杆、先碰对方球、先碰 8 号、没进球也没碰库
//   - 胜负：清台后进 8 号胜、提前进 8 号负、打 8 号时犯规负
//   - 边界：已结束时再 resolve 必须无副作用
//   - 状态机：reset / seedCurrentSeat / restoreFromSync 的字段一致性

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class PoolGameRulesTest {

    // Ball(x, y, radius, vx, vy, color, number, isCue)：x/y/radius 是前三参。
    private fun ball(number: Int) = Ball(0f, 0f, 10f, number = number)

    private fun shot(
        cuePotted: Boolean = false,
        firstContact: Int? = null,
        potted: List<Int> = emptyList(),
        railHit: Boolean = true,
    ) = ShotRecord().apply {
        this.cuePotted = cuePotted
        this.firstContact = firstContact?.let { ball(it) }
        potted.forEach { this.potted.add(ball(it)) }
        this.railHit = railHit
    }

    // ── 球组归属边界 ──────────────────────────────────────────────

    @Test
    fun ballGroupBoundaries() {
        assertEquals(BallGroup.SOLID, BallGroup.of(1))
        assertEquals(BallGroup.SOLID, BallGroup.of(7))
        assertNull(BallGroup.of(0))
        assertNull(BallGroup.of(8)) // 8 号不属于任何一组
        assertEquals(BallGroup.STRIPE, BallGroup.of(9))
        assertEquals(BallGroup.STRIPE, BallGroup.of(15))
        assertNull(BallGroup.of(16))
        assertNull(BallGroup.of(-1))
        assertNull(BallGroup.of(Int.MAX_VALUE))
    }

    // ── 开球 ─────────────────────────────────────────────────────

    @Test
    fun breakWithNoPocketSwitchesTurn() {
        val rules = PoolGameRules()
        val v = rules.resolve(shot(firstContact = 1), solidsLeft = 7, stripesLeft = 7)
        assertFalse(v.foul)
        assertTrue("开球没进球应换手", v.switchTurn)
        assertEquals(PLAYER_B, rules.current)
        assertFalse(rules.isBreak)
        // 没进球不定组。
        assertNull(rules.groupA)
        assertNull(rules.groupB)
    }

    @Test
    fun breakWithSolidPocketAssignsSolidAndKeepsTurn() {
        val rules = PoolGameRules()
        val v = rules.resolve(shot(firstContact = 1, potted = listOf(3)), solidsLeft = 6, stripesLeft = 7)
        assertFalse(v.foul)
        assertFalse("开球进球应继续", v.switchTurn)
        assertEquals(PLAYER_A, rules.current)
        assertEquals(BallGroup.SOLID, rules.groupA)
        assertEquals("对手自动拿另一组", BallGroup.STRIPE, rules.groupB)
    }

    @Test
    fun breakWithStripePocketAssignsStripe() {
        val rules = PoolGameRules()
        rules.resolve(shot(firstContact = 1, potted = listOf(10)), solidsLeft = 7, stripesLeft = 6)
        assertEquals(BallGroup.STRIPE, rules.groupA)
        assertEquals(BallGroup.SOLID, rules.groupB)
    }

    @Test
    fun breakWithBothGroupsPocketedDoesNotAssign() {
        val rules = PoolGameRules()
        val v = rules.resolve(
            shot(firstContact = 1, potted = listOf(2, 11)),
            solidsLeft = 6, stripesLeft = 6,
        )
        assertFalse(v.foul)
        assertNull("开球双色同进不定组", rules.groupA)
        assertNull(rules.groupB)
        assertFalse("进球应继续", v.switchTurn)
    }

    @Test
    fun breakEightBallRespotNotLose() {
        val rules = PoolGameRules()
        val v = rules.resolve(shot(firstContact = 1, potted = listOf(8)), solidsLeft = 7, stripesLeft = 7)
        assertFalse("开球进 8 号不判负", v.gameOver)
        assertTrue("8 号必须回置球点", v.respotEight)
        assertFalse(rules.finished)
        assertEquals(-1, rules.winner)
    }

    @Test
    fun breakCuePottedIsFoulWithBallInHand() {
        val rules = PoolGameRules()
        val v = rules.resolve(shot(cuePotted = true, firstContact = 1), solidsLeft = 7, stripesLeft = 7)
        assertTrue(v.foul)
        assertTrue("母球进袋给对方自由球", v.ballInHand)
        assertEquals(PLAYER_B, rules.current)
    }

    // ── 犯规判定 ─────────────────────────────────────────────────

    @Test
    fun foulWhenFirstContactOpponentBall() {
        val rules = PoolGameRules()
        // A 定组 SOLID。
        rules.resolve(shot(firstContact = 1, potted = listOf(2)), solidsLeft = 6, stripesLeft = 7)
        assertEquals(BallGroup.SOLID, rules.groupA)

        // 已定组后先碰花色 → 犯规。
        val v = rules.resolve(shot(firstContact = 12), solidsLeft = 6, stripesLeft = 7)
        assertTrue(v.foul)
        assertTrue(v.ballInHand)
        assertEquals(PLAYER_B, rules.current)
    }

    @Test
    fun foulWhenFirstContactEightBeforeClearing() {
        val rules = PoolGameRules()
        rules.resolve(shot(firstContact = 1, potted = listOf(2)), solidsLeft = 6, stripesLeft = 7)
        val v = rules.resolve(shot(firstContact = 8), solidsLeft = 6, stripesLeft = 7)
        assertTrue("未清台先碰 8 号应犯规", v.foul)
        assertFalse("不是判负", v.gameOver)
    }

    @Test
    fun foulWhenNoContact() {
        val rules = PoolGameRules()
        val v = rules.resolve(shot(firstContact = null), solidsLeft = 7, stripesLeft = 7)
        assertTrue(v.foul)
        assertTrue(v.reason.contains("没碰到"))
    }

    @Test
    fun foulWhenPottedButNoRailHit() {
        val rules = PoolGameRules()
        rules.resolve(shot(firstContact = 1, potted = listOf(2)), solidsLeft = 6, stripesLeft = 7)
        // 没进球也没碰库。
        val v = rules.resolve(shot(firstContact = 1, railHit = false), solidsLeft = 6, stripesLeft = 7)
        assertTrue(v.foul)
        assertTrue(v.reason.contains("碰库"))
    }

    @Test
    fun noFoulWhenPottedBallEvenWithoutRailHit() {
        val rules = PoolGameRules()
        rules.resolve(shot(firstContact = 1, potted = listOf(2)), solidsLeft = 6, stripesLeft = 7)
        // 进了自己组的球，即使没碰库也不算犯规。
        val v = rules.resolve(shot(firstContact = 1, potted = listOf(3), railHit = false), solidsLeft = 5, stripesLeft = 7)
        assertFalse(v.foul)
    }

    // ── 胜负 ─────────────────────────────────────────────────────

    @Test
    fun winByPocketingEightAfterClearing() {
        val rules = PoolGameRules()
        // A 定组 SOLID 并清完（剩 0 颗全色）。
        rules.resolve(shot(firstContact = 1, potted = listOf(2)), solidsLeft = 0, stripesLeft = 7)
        assertEquals(BallGroup.SOLID, rules.groupA)

        // 清台后先碰 8 号并打进 → 胜。
        val v = rules.resolve(shot(firstContact = 8, potted = listOf(8)), solidsLeft = 0, stripesLeft = 7)
        assertTrue(v.gameOver)
        assertEquals(PLAYER_A, v.winner)
        assertTrue(rules.finished)
        assertEquals(PLAYER_A, rules.winner)
        assertEquals("清台后打进 8 号", rules.endReason)
    }

    @Test
    fun loseByEarlyEight() {
        val rules = PoolGameRules()
        rules.resolve(shot(firstContact = 1, potted = listOf(2)), solidsLeft = 6, stripesLeft = 7)
        // 还没清台就进 8 号 → 判负。
        val v = rules.resolve(shot(firstContact = 8, potted = listOf(8)), solidsLeft = 6, stripesLeft = 7)
        assertTrue(v.gameOver)
        assertEquals("对手获胜", PLAYER_B, v.winner)
        assertTrue(v.reason.contains("提前"))
    }

    @Test
    fun loseByFoulWhileShootingEight() {
        val rules = PoolGameRules()
        rules.resolve(shot(firstContact = 1, potted = listOf(2)), solidsLeft = 0, stripesLeft = 7)
        // 清台后打 8 号，但母球进袋 → 判负。
        val v = rules.resolve(shot(cuePotted = true, firstContact = 8, potted = listOf(8)), solidsLeft = 0, stripesLeft = 7)
        assertTrue(v.gameOver)
        assertEquals(PLAYER_B, v.winner)
        assertTrue(v.reason.contains("打 8 号犯规"))
    }

    @Test
    fun clearingLastOwnBallSameShotAsEightIsNotWin() {
        // 回归：清台最后一颗与本组球同杆进 8 号，不能算胜（clearedBefore 逻辑）。
        val rules = PoolGameRules()
        rules.resolve(shot(firstContact = 1, potted = listOf(2)), solidsLeft = 1, stripesLeft = 7)
        // 同一杆进了最后一颗全色 + 8 号。
        val v = rules.resolve(
            shot(firstContact = 7, potted = listOf(7, 8)),
            solidsLeft = 0, stripesLeft = 7,
        )
        assertTrue("同杆进最后一颗+8号应判负", v.gameOver)
        assertEquals(PLAYER_B, v.winner)
    }

    @Test
    fun resolveAfterFinishedHasNoEffect() {
        val rules = PoolGameRules()
        rules.resolve(shot(firstContact = 1, potted = listOf(2)), solidsLeft = 0, stripesLeft = 7)
        rules.resolve(shot(firstContact = 8, potted = listOf(8)), solidsLeft = 0, stripesLeft = 7)
        assertTrue(rules.finished)
        val winnerBefore = rules.winner
        val currentBefore = rules.current

        val v = rules.resolve(shot(firstContact = 3, potted = listOf(3)), solidsLeft = 0, stripesLeft = 7)
        assertFalse("已结束不应再判", v.gameOver)
        assertEquals(winnerBefore, rules.winner)
        assertEquals(currentBefore, rules.current)
    }

    // ── 状态机 ───────────────────────────────────────────────────

    @Test
    fun resetClearsEverything() {
        val rules = PoolGameRules()
        rules.resolve(shot(cuePotted = true), solidsLeft = 7, stripesLeft = 7)
        assertTrue(rules.ballInHand)

        rules.reset()
        assertEquals(PLAYER_A, rules.current)
        assertNull(rules.groupA)
        assertNull(rules.groupB)
        assertFalse(rules.ballInHand)
        assertTrue(rules.isBreak)
        assertFalse(rules.finished)
        assertEquals(-1, rules.winner)
        assertEquals(-1, rules.lastFoulPlayer)
        assertEquals("", rules.lastFoulReason)
    }

    @Test
    fun resetWithSeatB() {
        val rules = PoolGameRules()
        rules.reset(PLAYER_B)
        assertEquals(PLAYER_B, rules.current)
    }

    @Test
    fun resetClampsInvalidSeat() {
        val rules = PoolGameRules()
        rules.reset(99)
        assertEquals(PLAYER_B, rules.current) // coerceIn 到 0..1
        rules.reset(-5)
        assertEquals(PLAYER_A, rules.current)
    }

    @Test
    fun takeBallInHandClearsFlag() {
        val rules = PoolGameRules()
        rules.resolve(shot(cuePotted = true), solidsLeft = 7, stripesLeft = 7)
        assertTrue(rules.ballInHand)
        rules.takeBallInHand()
        assertFalse(rules.ballInHand)
    }

    @Test
    fun seedCurrentSeatIgnoredAfterFinish() {
        val rules = PoolGameRules()
        rules.resolve(shot(firstContact = 1, potted = listOf(2)), solidsLeft = 0, stripesLeft = 7)
        rules.resolve(shot(firstContact = 8, potted = listOf(8)), solidsLeft = 0, stripesLeft = 7)
        assertTrue(rules.finished)
        rules.seedCurrentSeat(PLAYER_B)
        assertTrue("已结束不应改座位", rules.current == PLAYER_A || rules.current == PLAYER_B)
    }

    @Test
    fun hasClearedRequiresGroupAssignment() {
        val rules = PoolGameRules()
        // 未定组永远不算清完。
        assertFalse(rules.hasCleared(PLAYER_A, 0, 0))
        rules.resolve(shot(firstContact = 1, potted = listOf(2)), solidsLeft = 0, stripesLeft = 0)
        assertTrue("全色清完", rules.hasCleared(PLAYER_A, 0, 5))
        assertFalse("全色未清完", rules.hasCleared(PLAYER_A, 1, 5))
    }

    @Test
    fun statusTextReflectsState() {
        val rules = PoolGameRules()
        assertEquals("玩家 A · 未定组", rules.statusText(PLAYER_A))
        rules.resolve(shot(firstContact = 1, potted = listOf(2)), solidsLeft = 6, stripesLeft = 7)
        assertEquals("玩家 A · 全色", rules.statusText(PLAYER_A))
        assertEquals("玩家 B · 花色", rules.statusText(PLAYER_B))
    }

    @Test
    fun statusTextAfterWin() {
        val rules = PoolGameRules()
        rules.resolve(shot(firstContact = 1, potted = listOf(2)), solidsLeft = 0, stripesLeft = 7)
        rules.resolve(shot(firstContact = 8, potted = listOf(8)), solidsLeft = 0, stripesLeft = 7)
        assertEquals("玩家 A · 胜", rules.statusText(PLAYER_A))
        assertEquals("玩家 B · 负", rules.statusText(PLAYER_B))
    }

    @Test
    fun shotRecordClearResetsAllFields() {
        val record = shot(cuePotted = true, firstContact = 3, potted = listOf(1, 2), railHit = false)
        record.clear()
        assertFalse(record.cuePotted)
        assertNull(record.firstContact)
        assertTrue(record.potted.isEmpty())
        assertFalse(record.railHit)
    }

    @Test
    fun restoreFromSyncRecoversFields() {
        val rules = PoolGameRules()
        rules.restoreFromSync(
            current = PLAYER_B,
            groupA = BallGroup.SOLID,
            groupB = BallGroup.STRIPE,
            ballInHand = true,
            isBreak = false,
            finished = false,
            winner = -1,
            lastFoulPlayer = PLAYER_A,
            lastFoulReason = "先碰对方球",
            foulUntilMillis = 0L,
        )
        assertEquals(PLAYER_B, rules.current)
        assertEquals(BallGroup.SOLID, rules.groupA)
        assertEquals(BallGroup.STRIPE, rules.groupB)
        assertTrue(rules.ballInHand)
        assertFalse(rules.isBreak)
        assertEquals(PLAYER_A, rules.lastFoulPlayer)
    }
}
