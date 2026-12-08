package ge.mo.lin.feature.game.dual

// DualGameSessionTest.kt — 1v1 对局会话状态机的边界测试。
//
// 为什么需要这个文件：DualGameSession 决定一个对局「还能不能玩 / 是不是已经废了」，
// 判断错了会让用户卡在死局里反复请求，或者把已结束的局当成进行中继续操作。
// 这些函数是纯逻辑（不碰 Context 的那些），此前完全没有测试。
//
// 覆盖维度：所有状态字符串、未知状态、空串、大小写、空白。

import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class DualGameSessionTest {

    // ── isTerminal：终态 ─────────────────────────────────────────

    @Test
    fun terminalStatuses() {
        listOf("FINISHED", "DRAW", "EXPIRED", "ABANDONED", "SUPERSEDED").forEach {
            assertTrue("$it 应为终态", DualGameSession.isTerminal(it))
        }
    }

    @Test
    fun nonTerminalStatuses() {
        listOf("PLAYING", "WAITING", "PENDING", "CREATED").forEach {
            assertFalse("$it 不应为终态", DualGameSession.isTerminal(it))
        }
    }

    @Test
    fun terminalBoundaryInputs() {
        assertFalse("空串不应为终态", DualGameSession.isTerminal(""))
        assertFalse("空白不应为终态", DualGameSession.isTerminal("  "))
        assertFalse("小写不匹配（服务端全大写）", DualGameSession.isTerminal("finished"))
        assertFalse("前后空格不匹配", DualGameSession.isTerminal(" FINISHED "))
        assertFalse("未知状态", DualGameSession.isTerminal("WHATEVER"))
    }

    // ── isClosedSession：已关闭（可重新邀请）────────────────────

    @Test
    fun closedSessions() {
        listOf("EXPIRED", "ABANDONED", "SUPERSEDED").forEach {
            assertTrue("$it 应为已关闭", DualGameSession.isClosedSession(it))
        }
    }

    @Test
    fun closedSessionsExcludeFinished() {
        // FINISHED/DRAW 是正常结束，不算「已关闭」，否则会误提示重新邀请。
        assertFalse(DualGameSession.isClosedSession("FINISHED"))
        assertFalse(DualGameSession.isClosedSession("DRAW"))
        assertFalse(DualGameSession.isClosedSession("PLAYING"))
        assertFalse(DualGameSession.isClosedSession(""))
    }

    // ── isPlayable：可操作 ───────────────────────────────────────

    @Test
    fun playableOnlyPlayingAndWaiting() {
        assertTrue(DualGameSession.isPlayable("PLAYING"))
        assertTrue(DualGameSession.isPlayable("WAITING"))
        listOf("FINISHED", "DRAW", "EXPIRED", "ABANDONED", "SUPERSEDED", "", "play").forEach {
            assertFalse("$it 不应可玩", DualGameSession.isPlayable(it))
        }
    }

    // ── isEndedSession：正常结束 ─────────────────────────────────

    @Test
    fun endedSessions() {
        assertTrue(DualGameSession.isEndedSession("FINISHED"))
        assertTrue(DualGameSession.isEndedSession("DRAW"))
        listOf("EXPIRED", "ABANDONED", "SUPERSEDED", "PLAYING", "").forEach {
            assertFalse("$it 不应算正常结束", DualGameSession.isEndedSession(it))
        }
    }

    // ── 三个判定之间的互斥性 ─────────────────────────────────────

    @Test
    fun statusCategoriesAreMutuallyExclusive() {
        val all = listOf(
            "PLAYING", "WAITING", "FINISHED", "DRAW",
            "EXPIRED", "ABANDONED", "SUPERSEDED", "UNKNOWN", "",
        )
        all.forEach { status ->
            val playable = DualGameSession.isPlayable(status)
            val closed = DualGameSession.isClosedSession(status)
            val ended = DualGameSession.isEndedSession(status)
            val terminal = DualGameSession.isTerminal(status)

            // 可玩的绝不能同时是关闭/结束/终态。
            if (playable) {
                assertFalse("$status 可玩却算关闭", closed)
                assertFalse("$status 可玩却算结束", ended)
                assertFalse("$status 可玩却算终态", terminal)
            }
            // 关闭与结束互斥（关闭=异常终止，结束=正常打完）。
            assertFalse("$status 不能既关闭又结束", closed && ended)
            // 关闭/结束都属于终态。
            if (closed || ended) {
                assertTrue("$status 是关闭/结束，必须是终态", terminal)
            }
        }
    }
}
