package ge.mo.lin.feature.game

/**
 * 五子棋轮询开关。
 *
 * 终局时 [GomokuActivity.applyGame] 会 cancel 轮询，重赛把状态推回 PLAYING 后没有重启，
 * 于是两边都停在「新棋局第一手」直到手动退出重进。这里把「该停 / 该重启」抽成纯逻辑。
 */
object GomokuPollPlan {
    /** 终局（含平局、过期、被顶替、弃局）之后不必再轮询。 */
    fun isTerminal(status: String?): Boolean = when (status) {
        "FINISHED", "DRAW", "EXPIRED", "SUPERSEDED", "ABANDONED" -> true
        else -> false
    }

    fun shouldPoll(status: String?): Boolean = !isTerminal(status)

    /** 曾被终局停掉、现在状态又回到进行中：调用方需要重启轮询。 */
    fun shouldRestart(stoppedByTerminal: Boolean, status: String?): Boolean =
        stoppedByTerminal && shouldPoll(status)
}
