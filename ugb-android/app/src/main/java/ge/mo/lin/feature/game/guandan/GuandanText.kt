package ge.mo.lin.feature.game.guandan

import ge.mo.lin.common.network.GuandanCard
import ge.mo.lin.common.network.GuandanPlay
import java.time.Instant

/** 掼蛋文案与格式化（纯函数，便于单测）。 */
object GuandanText {
    fun rank(rank: Int): String = when (rank) {
        11 -> "J"
        12 -> "Q"
        13 -> "K"
        14 -> "A"
        16 -> "小王"
        17 -> "大王"
        else -> rank.toString()
    }

    fun suit(suit: String): String = when (suit) {
        "S" -> "♠"
        "H" -> "♥"
        "C" -> "♣"
        "D" -> "♦"
        else -> "★"
    }

    fun isRed(card: GuandanCard): Boolean =
        card.suit == "H" || card.suit == "D" || (card.suit == "J" && card.rank == 17)

    fun card(card: GuandanCard): String =
        if (card.suit == "J") rank(card.rank) else suit(card.suit) + rank(card.rank)

    fun play(play: GuandanPlay?, passLabel: String): String {
        if (play == null) return ""
        if (play.pass) return passLabel
        val cards = play.cards.orEmpty().joinToString(" ") { card(it) }
        val label = play.combo?.label.orEmpty()
        return if (label.isBlank()) cards else "$cards\n$label"
    }

    /** 服务端 RFC3339 截止时间 → 剩余秒数（≥0）；解析失败返回 0。 */
    fun secondsLeft(deadlineAt: String?, nowMs: Long = System.currentTimeMillis()): Int {
        if (deadlineAt.isNullOrBlank()) return 0
        val ms = runCatching { Instant.parse(deadlineAt).toEpochMilli() }.getOrNull() ?: return 0
        return ((ms - nowMs) / 1000L).toInt().coerceAtLeast(0)
    }

    /** 级牌名：2..A。 */
    fun level(level: Int): String = rank(level)

    fun seatLabel(seat: Int): String = listOf("A1", "B1", "A2", "B2").getOrElse(seat) { "?" }
}
