package ge.mo.lin.feature.game.dual

import ge.mo.lin.R

/** 聊天双人小游戏邀请：解析 / 展示 / 进房路由的单一真相。 */
object MiniGameInvite {
    fun parse(content: String): MiniGameType.Parsed? = MiniGameType.parse(content)
    fun previewOf(content: String): String? = MiniGameType.previewOf(content)
}

enum class MiniGameType(
    val id: String,
    val marker: String,
    val titleRes: Int,
    val subtitleRes: Int,
    val iconRes: Int,
    val previewLabel: String,
) {
    GOMOKU(
        id = "gomoku",
        marker = "ugb_gomoku:",
        titleRes = R.string.chat_game_gomoku,
        subtitleRes = R.string.chat_game_gomoku_hint,
        iconRes = R.drawable.ic_game_gomoku,
        previewLabel = "[五子棋邀请]",
    ),
    /** 旧 1v1 伪掼蛋邀请（废弃期）：点开只引导到新匹配大厅。 */
    CARDS(
        id = "cards",
        marker = "ugb_cards:",
        titleRes = R.string.chat_game_cards,
        subtitleRes = R.string.chat_game_cards_hint,
        iconRes = R.drawable.ic_game_cards,
        previewLabel = "[掼蛋邀请]",
    ),
    FIGHT(
        id = "fight",
        marker = "ugb_fight:",
        titleRes = R.string.chat_game_fight,
        subtitleRes = R.string.chat_game_fight_hint,
        iconRes = R.drawable.ic_game_fight,
        previewLabel = "[标枪对决邀请]",
    ),
    /** 私聊一起玩：台球 1v1（替换面板上的标枪槽位；旧 ugb_fight 邀请仍可解析）。 */
    POOL(
        id = "pool",
        marker = "ugb_pool:",
        titleRes = R.string.chat_game_pool,
        subtitleRes = R.string.chat_game_pool_hint,
        iconRes = R.drawable.ic_game_pool,
        previewLabel = "[台球邀请]",
    ),
    DRAWGUESS(
        id = "drawguess",
        marker = "ugb_drawguess:",
        titleRes = R.string.chat_game_drawguess,
        subtitleRes = R.string.chat_game_drawguess_hint,
        iconRes = R.drawable.ic_game_drawguess,
        previewLabel = "[你画我猜邀请]",
    ),
    MINES(
        id = "mines",
        marker = "ugb_mines:",
        titleRes = R.string.chat_game_mines,
        subtitleRes = R.string.chat_game_mines_hint,
        iconRes = R.drawable.ic_game_mines,
        previewLabel = "[双人扫雷邀请]",
    ),
    LITTLEGO(
        id = "littlego",
        marker = "ugb_littlego:",
        titleRes = R.string.chat_game_littlego,
        subtitleRes = R.string.chat_game_littlego_hint,
        iconRes = R.drawable.ic_game_littlego,
        previewLabel = "[小围棋邀请]",
    ),
    /** 掼蛋 2v2 私人房分享：marker 后为 6 位房号（不是对局 ID）。 */
    GUANDAN(
        id = "guandan",
        marker = "ugb_guandan:",
        titleRes = R.string.chat_game_cards,
        subtitleRes = R.string.chat_game_cards_hint,
        iconRes = R.drawable.ic_game_cards,
        previewLabel = "[掼蛋房间邀请]",
    ),
    /** 掼蛋 2v2 组队邀请：marker 后为 partyId。 */
    GUANDAN_PARTY(
        id = "guandanparty",
        marker = "ugb_guandanparty:",
        titleRes = R.string.chat_game_cards,
        subtitleRes = R.string.chat_game_cards_hint,
        iconRes = R.drawable.ic_game_cards,
        previewLabel = "[掼蛋组队邀请]",
    );

    /** 掼蛋系邀请都进入匹配大厅，而不是双人对局页。 */
    val isGuandan: Boolean get() = this == CARDS || this == GUANDAN || this == GUANDAN_PARTY

    companion object {
        fun fromId(id: String): MiniGameType? = entries.firstOrNull { it.id == id }

        fun parse(content: String): Parsed? {
            content.lineSequence().forEach { line ->
                val t = line.trim()
                for (type in entries) {
                    if (t.startsWith(type.marker)) {
                        val gameId = t.removePrefix(type.marker).trim()
                        if (gameId.isNotEmpty()) return Parsed(type, gameId)
                    }
                }
            }
            return null
        }

        fun previewOf(content: String): String? {
            val t = content.trim()
            if (t.isEmpty()) return null
            parse(t)?.let { return it.type.previewLabel }
            for (type in entries) {
                val names = when (type) {
                    GOMOKU -> listOf("五子棋邀请")
                    CARDS -> listOf("掼蛋邀请", "打牌邀请")
                    FIGHT -> listOf("标枪对决邀请", "双人格斗邀请")
                    POOL -> listOf("台球邀请")
                    DRAWGUESS -> listOf("你画我猜邀请")
                    MINES -> listOf("双人扫雷邀请")
                    LITTLEGO -> listOf("小围棋邀请")
                    GUANDAN -> listOf("掼蛋房间邀请")
                    GUANDAN_PARTY -> listOf("掼蛋组队邀请")
                }
                if (t.contains(type.marker) || t == type.previewLabel || names.any { n -> t.contains(n) }) {
                    return type.previewLabel
                }
            }
            return null
        }
    }

    data class Parsed(val type: MiniGameType, val gameId: String)
}
