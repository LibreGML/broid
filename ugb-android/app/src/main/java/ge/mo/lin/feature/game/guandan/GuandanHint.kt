package ge.mo.lin.feature.game.guandan

import ge.mo.lin.common.network.GuandanCard
import ge.mo.lin.common.network.GuandanCombo

/**
 * 本地「提示」：与服务端 `engine/combo.go` 同口径的牌型判定 + 候选枚举。
 * 纯函数、无网络；服务端仍是唯一裁判（提示只帮玩家选牌，出牌照常走 /play 校验）。
 *
 * 排序原则（跟牌）：同牌型小牌优先 → 尽量不拆炸弹/不动逢人配 → 最后才给炸弹（小炸先）。
 * 排序原则（首出）：从最小点数开始，同点优先带走更多张（三带二 > 三张 > 对子 > 单张），不主动甩炸。
 */
object GuandanHint {
    const val SINGLE = "SINGLE"
    const val PAIR = "PAIR"
    const val TRIPLE = "TRIPLE"
    const val FULL_HOUSE = "FULL_HOUSE"
    const val STRAIGHT = "STRAIGHT"
    const val TUBE = "TUBE"
    const val PLATE = "PLATE"
    const val BOMB = "BOMB"
    const val STRAIGHT_FLUSH = "STRAIGHT_FLUSH"
    const val JOKER_BOMB = "JOKER_BOMB"

    private const val ACE = 14
    private const val SMALL_JOKER = 16
    private const val BIG_JOKER = 17
    private const val LEVEL_VALUE = 15
    private const val BREAK_BOMB = 100

    data class Combo(val type: String, val size: Int, val key: Int) {
        val isBomb: Boolean get() = type == BOMB || type == STRAIGHT_FLUSH || type == JOKER_BOMB

        val bombPower: Int
            get() = when (type) {
                JOKER_BOMB -> 100
                STRAIGHT_FLUSH -> 3
                BOMB -> if (size <= 5) size - 3 else size - 2
                else -> 0
            }

        val strength: Int get() = if (isBomb) 10_000 + bombPower * 100 + key else key

        fun beats(prev: Combo): Boolean {
            if (isBomb) {
                if (!prev.isBomb) return true
                if (bombPower != prev.bombPower) return bombPower > prev.bombPower
                return key > prev.key
            }
            if (prev.isBomb) return false
            return type == prev.type && size == prev.size && key > prev.key
        }
    }

    fun fromServer(c: GuandanCombo?): Combo? =
        c?.takeIf { it.type.isNotBlank() }?.let { Combo(it.type, it.size, it.key) }

    fun isWild(c: GuandanCard, level: Int) = c.suit == "H" && c.rank == level
    fun isJoker(c: GuandanCard) = c.suit == "J"
    fun value(rank: Int, level: Int) = if (rank == level) LEVEL_VALUE else rank

    /** 所有合法读法（逢人配=红心级牌可替任意非王牌）。 */
    fun interpretations(cards: List<GuandanCard>, level: Int): List<Combo> {
        val n = cards.size
        if (n == 0) return emptyList()
        var wild = 0
        var jokers = 0
        val counts = HashMap<Int, Int>()
        val suits = HashSet<String>()
        for (c in cards) {
            if (isWild(c, level)) { wild++; continue }
            counts[c.rank] = (counts[c.rank] ?: 0) + 1
            if (isJoker(c)) jokers++ else suits += c.suit
        }
        val out = LinkedHashSet<Combo>()
        sameRank(counts, wild, jokers, level)?.let { r ->
            val v = value(r, level)
            when {
                n == 1 -> out += Combo(SINGLE, n, v)
                n == 2 -> out += Combo(PAIR, n, v)
                n == 3 -> out += Combo(TRIPLE, n, v)
                n >= 4 && r != SMALL_JOKER && r != BIG_JOKER -> out += Combo(BOMB, n, v)
            }
        }
        if (n == 4 && counts[SMALL_JOKER] == 2 && counts[BIG_JOKER] == 2) out += Combo(JOKER_BOMB, 4, 0)
        if (n == 5) {
            for (a in 2..ACE) for (b in pairCandidates) {
                if (a == b) continue
                if (fits(counts, wild, mapOf(a to 3, b to 2))) out += Combo(FULL_HOUSE, n, value(a, level))
            }
            if (jokers == 0) {
                for (start in 1..10) {
                    if (fits(counts, wild, seqNeed(start, 5, 1))) {
                        out += Combo(if (suits.size <= 1) STRAIGHT_FLUSH else STRAIGHT, n, start)
                    }
                }
            }
        }
        if (n == 6 && jokers == 0) {
            for (start in 1..12) if (fits(counts, wild, seqNeed(start, 3, 2))) out += Combo(TUBE, n, start)
            for (start in 1..13) if (fits(counts, wild, seqNeed(start, 2, 3))) out += Combo(PLATE, n, start)
        }
        return out.toList()
    }

    /** 与服务端 Best 一致：首出取最强读法；跟牌取能压过的最弱读法（同型优先）。 */
    fun best(cards: List<GuandanCard>, level: Int, prev: Combo?): Combo? {
        val all = interpretations(cards, level)
        if (all.isEmpty()) return null
        if (prev == null) return all.maxByOrNull { it.strength }
        var pick: Combo? = null
        for (c in all) {
            if (!c.beats(prev)) continue
            val p = pick
            if (p == null) { pick = c; continue }
            val cSame = c.type == prev.type
            val pSame = p.type == prev.type
            if ((cSame && !pSame) || (cSame == pSame && c.strength < p.strength)) pick = c
        }
        return pick
    }

    /**
     * 提示候选（已排序，按顺序循环点「提示」即可）。
     * [prev] 为 null 表示自己首出。
     */
    fun suggestions(hand: List<GuandanCard>, level: Int, prev: Combo?): List<List<GuandanCard>> {
        if (hand.isEmpty()) return emptyList()
        val rankCount = HashMap<Int, Int>()
        for (c in hand) if (!isWild(c, level)) rankCount[c.rank] = (rankCount[c.rank] ?: 0) + 1
        val scored = enumerate(hand, level, prev).mapNotNull { cards ->
            val combo = best(cards, level, prev) ?: return@mapNotNull null
            Scored(cards, combo, splitPenalty(cards, combo, level, rankCount))
        }
        val (bombs, softAll) = scored.partition { it.combo.isBomb }
        // 拆炸弹去凑小牌的组合不提示（玩家仍可手动选）
        val soft = softAll.filter { it.penalty < BREAK_BOMB }
        val softSorted = if (prev == null) {
            // 首出：小点数先走；同点带走更多张；尽量不拆
            soft.sortedWith(compareBy<Scored>({ it.penalty }, { lowestValue(it.cards, level) }, { -it.cards.size }, { it.combo.strength }))
        } else {
            soft.sortedWith(compareBy<Scored>({ it.penalty }, { it.combo.strength }, { it.cards.size }))
        }
        val bombSorted = bombs.sortedWith(compareBy<Scored>({ it.combo.strength }, { it.penalty }))
        // 首出时炸弹放最后（仍可循环到，方便残局一把走完）
        return (softSorted + bombSorted).map { it.cards }
    }

    private data class Scored(val cards: List<GuandanCard>, val combo: Combo, val penalty: Int)

    private fun lowestValue(cards: List<GuandanCard>, level: Int): Int =
        cards.filterNot { isWild(it, level) }.minOfOrNull { value(it.rank, level) } ?: LEVEL_VALUE

    /** 拆牌惩罚：拆炸弹 > 动逢人配 > 拆对子/三张。 */
    private fun splitPenalty(cards: List<GuandanCard>, combo: Combo, level: Int, rankCount: Map<Int, Int>): Int {
        var p = 0
        val used = HashMap<Int, Int>()
        for (c in cards) {
            if (isWild(c, level)) { p += 4; continue }
            used[c.rank] = (used[c.rank] ?: 0) + 1
        }
        for ((rank, n) in used) {
            val have = rankCount[rank] ?: 0
            if (n >= have) continue
            p += when {
                have >= 4 && !combo.isBomb -> BREAK_BOMB
                have >= 4 -> 1 // 炸弹里抽几张组更小的炸，轻罚
                else -> 2
            }
        }
        // 大小王当单张/对子压牌：留着控场，略罚
        if (!combo.isBomb && cards.any { isJoker(it) }) p += 1
        return p
    }

    /** 枚举手中可出的不同组合（与服务端 EnumeratePlays 同源，并补同花顺/天王炸）。 */
    fun enumerate(hand: List<GuandanCard>, level: Int, prev: Combo?): List<List<GuandanCard>> {
        val out = ArrayList<List<GuandanCard>>()
        val seen = HashSet<String>()
        fun add(cards: List<GuandanCard>) {
            if (cards.isEmpty() || cards.size > 10) return
            best(cards, level, prev) ?: return
            val key = cards.map { it.id }.sorted().joinToString(",")
            if (seen.add(key)) out += cards.toList()
        }
        val wilds = hand.filter { isWild(it, level) }
        val byRank = hand.filterNot { isWild(it, level) }.groupBy { it.rank }
        val ranks = byRank.keys.toList()

        fun takeNeed(need: Map<Int, Int>, pool: Map<Int, List<GuandanCard>> = byRank) {
            var gap = 0
            val picked = ArrayList<GuandanCard>()
            for ((r, want) in need) {
                val have = pool[r].orEmpty()
                val n = minOf(want, have.size)
                picked += have.take(n)
                gap += want - n
            }
            if (gap > wilds.size) return
            picked += wilds.take(gap)
            add(picked)
        }

        // 同点：单/对/三/炸（含配）
        for ((_, cards) in byRank) {
            for (n in 1..minOf(cards.size, 10)) add(cards.take(n))
            for (w in 1..wilds.size) if (cards.size + w <= 10) add(cards + wilds.take(w))
        }
        for (w in 1..minOf(wilds.size, 3)) add(wilds.take(w))
        // 三带二
        for (a in ranks) for (b in ranks) {
            if (a == b) continue
            val ta = minOf(3, byRank[a]!!.size)
            val tb = minOf(2, byRank[b]!!.size)
            val need = 5 - ta - tb
            if (need < 0 || need > wilds.size) continue
            add(byRank[a]!!.take(ta) + byRank[b]!!.take(tb) + wilds.take(need))
        }
        for (start in 1..10) takeNeed(seqNeed(start, 5, 1))
        for (start in 1..12) takeNeed(seqNeed(start, 3, 2))
        for (start in 1..13) takeNeed(seqNeed(start, 2, 3))
        // 同花顺：按花色单独凑
        for (suit in listOf("S", "H", "C", "D")) {
            val pool = hand.filter { it.suit == suit && !isWild(it, level) }.groupBy { it.rank }
            for (start in 1..10) takeNeed(seqNeed(start, 5, 1), pool)
        }
        // 天王炸
        val jokers = hand.filter { isJoker(it) }
        if (jokers.size == 4) add(jokers)
        return out
    }

    private val pairCandidates: List<Int> = (2..ACE).toList() + listOf(SMALL_JOKER, BIG_JOKER)

    private fun sameRank(counts: Map<Int, Int>, wild: Int, jokers: Int, level: Int): Int? = when (counts.size) {
        0 -> if (wild > 0) level else null
        1 -> if (jokers > 0 && wild > 0) null else counts.keys.first()
        else -> null
    }

    private fun seqNeed(start: Int, length: Int, per: Int): Map<Int, Int> {
        val need = LinkedHashMap<Int, Int>()
        for (i in 0 until length) {
            val r = if (start + i == 1) ACE else start + i
            need[r] = (need[r] ?: 0) + per
        }
        return need
    }

    private fun fits(counts: Map<Int, Int>, wild: Int, need: Map<Int, Int>): Boolean {
        for ((r, c) in counts) if ((need[r] ?: 0) < c) return false
        var gap = 0
        for ((r, want) in need) {
            if (r == SMALL_JOKER || r == BIG_JOKER) {
                if ((counts[r] ?: 0) != want) return false
                continue
            }
            gap += want - (counts[r] ?: 0)
        }
        return gap == wild
    }

    // ---- 理牌：按点数分组（大→小），逢人配归到级牌组 -------------------------

    /** 手牌分组：王 → 级牌（含配）→ A..2；组内按花色。 */
    fun groupHand(hand: List<GuandanCard>, level: Int): List<List<GuandanCard>> {
        val suitOrder = mapOf("S" to 0, "H" to 1, "C" to 2, "D" to 3, "J" to 4)
        return hand
            .sortedWith(
                compareByDescending<GuandanCard> { value(it.rank, level) }
                    .thenByDescending { it.rank } // 大王在小王前
                    .thenBy { if (isWild(it, level)) 1 else 0 } // 配放组尾，便于看出
                    .thenBy { suitOrder[it.suit] ?: 9 }
                    .thenBy { it.deck },
            )
            .groupBy { if (isJoker(it)) it.rank else value(it.rank, level) }
            .values.toList()
    }

    // ---- 选牌校验文案 ------------------------------------------------------

    fun rankLabel(rank: Int): String = when (rank) {
        11 -> "J"
        12 -> "Q"
        13 -> "K"
        14, 1 -> "A"
        SMALL_JOKER -> "小王"
        BIG_JOKER -> "大王"
        else -> rank.toString()
    }

    /** 与服务端 Combo.Label 同口径（key=级牌值 15 时显示级牌点数）。 */
    fun label(combo: Combo, level: Int): String {
        val r = if (combo.key == LEVEL_VALUE) rankLabel(level) else rankLabel(combo.key)
        fun top(len: Int) = rankLabel(combo.key + len - 1)
        val cn = listOf("零", "一", "二", "三", "四", "五", "六", "七", "八", "九", "十")
        return when (combo.type) {
            SINGLE -> r
            PAIR -> "对$r"
            TRIPLE -> "三个$r"
            FULL_HOUSE -> "三带二 $r"
            STRAIGHT -> "顺子 ${top(5)}"
            STRAIGHT_FLUSH -> "同花顺 ${top(5)}"
            TUBE -> "连对 ${top(3)}"
            PLATE -> "钢板 ${top(2)}"
            BOMB -> "${cn.getOrElse(combo.size) { "多" }}炸 $r"
            JOKER_BOMB -> "天王炸"
            else -> combo.type
        }
    }

    sealed interface Check {
        data object Empty : Check
        data class Ok(val combo: Combo, val label: String) : Check
        data object CannotBeat : Check
        data object NotACombo : Check
    }

    /** 选中的牌能不能出：给出牌按钮置灰 + 牌型名用。 */
    fun check(selected: List<GuandanCard>, level: Int, prev: Combo?): Check {
        if (selected.isEmpty()) return Check.Empty
        best(selected, level, prev)?.let { return Check.Ok(it, label(it, level)) }
        return if (prev != null && interpretations(selected, level).isNotEmpty()) Check.CannotBeat else Check.NotACombo
    }

    // ---- 理牌：按牌型 -------------------------------------------------------

    /**
     * 按牌型分组：天王炸 → 同花顺（不含配）→ 炸弹（张数多的在前）→ 其余按点数。
     * 同花顺只从非炸弹的牌里凑，避免拆掉更大的炸。
     */
    fun groupByType(hand: List<GuandanCard>, level: Int): List<List<GuandanCard>> {
        val rest = hand.toMutableList()
        val out = ArrayList<List<GuandanCard>>()
        val jokers = rest.filter { isJoker(it) }
        if (jokers.size == 4) {
            out += jokers.sortedByDescending { it.rank }
            rest.removeAll(jokers)
        }
        val bombs = rest.filterNot { isJoker(it) || isWild(it, level) }
            .groupBy { it.rank }.values.filter { it.size >= 4 }
        val bombCards = bombs.flatten().toSet()
        // 同花顺：每个花色从大到小贪心找 5 连
        for (suit in listOf("S", "H", "C", "D")) {
            while (true) {
                val pool = rest.filter { it.suit == suit && !isWild(it, level) && it !in bombCards }
                    .groupBy { it.rank }
                var found: List<GuandanCard>? = null
                for (start in 10 downTo 1) {
                    val ranks = (0 until 5).map { if (start + it == 1) ACE else start + it }
                    if (ranks.all { pool[it] != null }) {
                        found = ranks.map { pool.getValue(it).first() }
                        break
                    }
                }
                if (found == null) break
                out += found.sortedByDescending { if (it.rank == ACE && found.any { c -> c.rank == 2 }) 1 else it.rank }
                rest.removeAll(found.toSet())
            }
        }
        for (b in bombs.sortedWith(compareByDescending<List<GuandanCard>> { it.size }.thenByDescending { value(it[0].rank, level) })) {
            out += b
            rest.removeAll(b.toSet())
        }
        return out + groupHand(rest, level)
    }
}
