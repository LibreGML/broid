package ge.mo.lin.feature.game.dual

/**
 * 联机小游戏「退出」的步骤顺序。
 *
 * 台球原先在 lifecycleScope 里发 leave，紧接着就 finishAndRemoveTask：
 * Activity 一销毁协程被取消，服务端从没收到离房，对手一直等一个已经走了的人。
 * 这里把「先离房、后移除 task」的顺序固定下来，由调用方按步骤执行。
 */
object DualGameExitPlan {
    enum class Step { LEAVE, FINISH }

    /** 有游戏 id 且在线时才需要先离房；单机局面直接结束。 */
    fun steps(online: Boolean, gameId: String): List<Step> =
        if (online && gameId.isNotBlank()) listOf(Step.LEAVE, Step.FINISH)
        else listOf(Step.FINISH)

    /** 离房是第一步：任何人都不该跳过它直接 finish。 */
    fun requiresLeave(online: Boolean, gameId: String): Boolean =
        steps(online, gameId).first() == Step.LEAVE
}
