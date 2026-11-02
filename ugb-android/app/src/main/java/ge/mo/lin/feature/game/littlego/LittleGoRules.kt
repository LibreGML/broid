package ge.mo.lin.feature.game.littlego

/**
 * 九路吃子棋本地规则（与 ugb-server/internal/littlego/engine.go、verify.py 对齐）。
 * isLegalMove 与 placeStone 共用同一套试算逻辑。
 *
 * 边界：求块 B、数气 B、提子 C、判自杀 D、设劫点 E。
 */
object LittleGoRules {
    const val SIZE = 9
    const val EMPTY = 0
    const val BLACK = 1
    const val WHITE = 2
    const val CAPTURE_WIN = 3

    data class Point(val row: Int, val col: Int) {
        fun index(n: Int = SIZE): Int = row * n + col
    }

    data class PlaceResult(
        val ok: Boolean,
        val reason: String = "",
        val board: IntArray = intArrayOf(),
        val captured: Set<Int> = emptySet(),
        val koPoint: Int? = null,
        val koForbiddenColor: Int? = null,
    )

    fun opponent(c: Int): Int = 3 - c

    /** 仅 4 正交邻点，越界丢弃。对角线永不返回。边界 A1/A5 */
    fun neighbors(n: Int, i: Int): List<Int> {
        val r = i / n
        val c = i % n
        val out = ArrayList<Int>(4)
        if (r > 0) out.add(i - n)
        if (r < n - 1) out.add(i + n)
        if (c > 0) out.add(i - 1)
        if (c < n - 1) out.add(i + 1)
        return out
    }

    /** 迭代 BFS + visited；(块内棋子, 气)。气用 set 去重。边界 B7–B12 */
    fun getGroup(board: IntArray, n: Int, i: Int): Pair<Set<Int>, Set<Int>> {
        val color = board[i]
        if (color != BLACK && color != WHITE) return emptySet<Int>() to emptySet()
        val stones = LinkedHashSet<Int>()
        val libs = LinkedHashSet<Int>()
        val seen = HashSet<Int>()
        val stack = ArrayDeque<Int>()
        seen.add(i)
        stack.add(i)
        while (stack.isNotEmpty()) {
            val j = stack.removeLast()
            stones.add(j)
            for (k in neighbors(n, j)) {
                when (board[k]) {
                    EMPTY -> libs.add(k) // 共享空点只算 1 气。边界 B8
                    color -> if (seen.add(k)) stack.add(k)
                }
            }
        }
        return stones to libs
    }

    fun countLiberties(board: IntArray, n: Int, i: Int): Int = getGroup(board, n, i).second.size

    /** 落子后需提的对方棋子；只查 4 邻。边界 C13–C16 */
    fun findCaptured(board: IntArray, n: Int, i: Int, mover: Int): Set<Int> {
        val o = opponent(mover)
        val captured = LinkedHashSet<Int>()
        for (k in neighbors(n, i)) {
            if (board[k] != o) continue
            val (stones, libs) = getGroup(board, n, k)
            if (libs.isEmpty()) captured.addAll(stones) // 整块提；set 去重
        }
        return captured
    }

    /**
     * 纯函数试算。顺序：占点→劫禁→落下→提对方→判自杀→设劫。
     * 失败不改动调用方棋盘。
     */
    fun placeStone(
        board: IntArray,
        n: Int,
        i: Int,
        color: Int,
        koPoint: Int? = null,
        koForbiddenColor: Int? = null,
    ): PlaceResult {
        if (i < 0 || i >= n * n) return PlaceResult(ok = false, reason = "bounds")
        if (board[i] != EMPTY) return PlaceResult(ok = false, reason = "occupied")
        if (koPoint != null && i == koPoint && color == koForbiddenColor) {
            return PlaceResult(ok = false, reason = "ko")
        }

        val nb = board.copyOf()
        nb[i] = color // ① 先落下

        val captured = findCaptured(nb, n, i, color) // ②
        for (s in captured) nb[s] = EMPTY // ③ 先提对方。边界 D22

        val (me, myLibs) = getGroup(nb, n, i)
        if (captured.isEmpty() && myLibs.isEmpty()) { // ④ 后判自己。边界 D21–D23
            return PlaceResult(ok = false, reason = "suicide")
        }

        // ⑤ 打劫四条件。边界 E26–E28
        var ko: Int? = null
        var koColor: Int? = null
        if (captured.size == 1 && me.size == 1 && myLibs.size == 1) {
            val q = captured.first()
            if (myLibs.single() == q) {
                ko = q
                koColor = opponent(color)
            }
        }
        return PlaceResult(
            ok = true,
            board = nb,
            captured = captured,
            koPoint = ko,
            koForbiddenColor = koColor,
        )
    }

    fun isLegalMove(
        board: IntArray,
        n: Int,
        i: Int,
        color: Int,
        koPoint: Int? = null,
        koForbiddenColor: Int? = null,
    ): Boolean = placeStone(board, n, i, color, koPoint, koForbiddenColor).ok

    fun boardFromRows(rows: List<String>, n: Int = SIZE): IntArray {
        val out = IntArray(n * n) { EMPTY }
        for (r in 0 until n) {
            val line = rows.getOrNull(r).orEmpty()
            for (c in 0 until n) {
                out[r * n + c] = when (line.getOrNull(c)) {
                    '1', 'X', 'x' -> BLACK
                    '2', 'O', 'o' -> WHITE
                    else -> EMPTY
                }
            }
        }
        return out
    }

    fun reasonMessage(reason: String): String = when (reason) {
        "occupied" -> "该点已有棋子"
        "ko" -> "打劫禁着，请先在别处落子"
        "suicide" -> "禁着点（自杀），不能落子"
        else -> "不能落在这里"
    }
}
