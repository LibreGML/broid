package ge.mo.lin.feature.game.littlego

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

/** 对齐 verify.py 阶段 C 的 12 个手工用例。 */
class LittleGoRulesTest {

    private fun parse(rows: List<String>): Pair<IntArray, Int> {
        val n = rows.size
        val board = IntArray(n * n)
        var i = 0
        for (row in rows) {
            for (ch in row) {
                board[i++] = when (ch) {
                    'X' -> LittleGoRules.BLACK
                    'O' -> LittleGoRules.WHITE
                    else -> LittleGoRules.EMPTY
                }
            }
        }
        return board to n
    }

    private fun place(rows: List<String>, r: Int, c: Int, color: Int) =
        parse(rows).let { (b, n) -> LittleGoRules.placeStone(b, n, r * n + c, color) }

    @Test fun case01_cornerSuicide() {
        val res = place(listOf(".O.", "O..", "..."), 0, 0, LittleGoRules.BLACK)
        assertFalse(res.ok)
        assertEquals("suicide", res.reason)
    }

    @Test fun case02_edgeSuicide() {
        val res = place(listOf("O.O", ".O.", "..."), 0, 1, LittleGoRules.BLACK)
        assertFalse(res.ok)
        assertEquals("suicide", res.reason)
    }

    @Test fun case03_captureFourWhileZeroLib() {
        val res = place(listOf("XOX", "O.O", "XOX"), 1, 1, LittleGoRules.BLACK)
        assertTrue(res.ok)
        assertEquals(4, res.captured.size)
        assertNull(res.koPoint)
    }

    @Test fun case04_oneBlockEight() {
        val res = place(listOf("OOO", "O.O", "OOO"), 1, 1, LittleGoRules.BLACK)
        assertTrue(res.ok)
        assertEquals(8, res.captured.size)
    }

    @Test fun case05_sharedEye() {
        val res = place(listOf("XXX", "X.X", "XXX"), 1, 1, LittleGoRules.WHITE)
        assertTrue(res.ok)
        assertEquals(8, res.captured.size)
        val n = 3
        val libs = LittleGoRules.getGroup(res.board, n, 1 * n + 1).second
        assertEquals(4, libs.size)
        assertNull(res.koPoint)
    }

    @Test fun case06_fillOwnEye() {
        val res = place(listOf("OOO", "O.O", "OOO"), 1, 1, LittleGoRules.WHITE)
        assertFalse(res.ok)
        assertEquals("suicide", res.reason)
    }

    @Test fun case07_snapbackNotKo() {
        val res = place(listOf(".X.", "XOX", "..."), 2, 1, LittleGoRules.BLACK)
        assertTrue(res.ok)
        assertEquals(1, res.captured.size)
        assertNull(res.koPoint)
    }

    @Test fun case08_atariNoCapture() {
        val res = place(listOf(".X.", ".O.", ".X."), 1, 2, LittleGoRules.BLACK)
        assertTrue(res.ok)
        assertEquals(0, res.captured.size)
    }

    @Test fun case09_cornerTwoLibs() {
        val res = place(listOf("...", "...", "..."), 0, 0, LittleGoRules.BLACK)
        assertTrue(res.ok)
        assertEquals(2, LittleGoRules.countLiberties(res.board, 3, 0))
    }

    @Test fun case10_trueKo() {
        val res = place(listOf(".XO.", "X.XO", ".XO.", "...."), 0, 3, LittleGoRules.BLACK)
        assertTrue(res.ok)
        assertEquals(1, res.captured.size)
        assertEquals(0 * 4 + 2, res.koPoint)
        val (me, libs) = LittleGoRules.getGroup(res.board, 4, 0 * 4 + 3)
        assertEquals(1, me.size)
        assertEquals(1, libs.size)
    }

    @Test fun case11_multiStoneNotKo() {
        val res = place(
            listOf(".....", ".XO..", "XO.O.", "OXXO.", ".OO.."),
            2, 2, LittleGoRules.BLACK,
        )
        assertTrue(res.ok)
        assertEquals(1, res.captured.size)
        val (me, libs) = LittleGoRules.getGroup(res.board, 5, 2 * 5 + 2)
        assertEquals(3, me.size)
        assertEquals(1, libs.size)
        assertNull(res.koPoint)
    }

    @Test fun case12_koSequence() {
        val (b0, n) = parse(listOf(".XO.", "X.XO", ".XO.", "...."))
        val r1 = LittleGoRules.placeStone(b0, n, 0 * n + 3, LittleGoRules.BLACK)
        assertTrue(r1.ok && r1.captured.size == 1 && r1.koPoint == 2)

        val r2 = LittleGoRules.placeStone(
            r1.board, n, 2, LittleGoRules.WHITE, r1.koPoint, r1.koForbiddenColor,
        )
        assertFalse(r2.ok)
        assertEquals("ko", r2.reason)

        val r3 = LittleGoRules.placeStone(
            r1.board, n, 3 * n + 3, LittleGoRules.WHITE, r1.koPoint, r1.koForbiddenColor,
        )
        assertTrue(r3.ok)
        assertNull(r3.koPoint)

        val r4 = LittleGoRules.placeStone(
            r3.board, n, 3 * n + 0, LittleGoRules.BLACK, r3.koPoint, r3.koForbiddenColor,
        )
        assertTrue(r4.ok)

        val r5 = LittleGoRules.placeStone(
            r4.board, n, 2, LittleGoRules.WHITE, r4.koPoint, r4.koForbiddenColor,
        )
        assertTrue(r5.ok)
        assertEquals(1, r5.captured.size)
    }

    @Test fun isLegalMatchesPlaceStone() {
        val (b, n) = parse(listOf(".XO.", "X.XO", ".XO.", "...."))
        for (i in 0 until n * n) {
            val legal = LittleGoRules.isLegalMove(b, n, i, LittleGoRules.BLACK)
            val ok = LittleGoRules.placeStone(b, n, i, LittleGoRules.BLACK).ok
            assertEquals("idx=$i", legal, ok)
        }
    }
}
