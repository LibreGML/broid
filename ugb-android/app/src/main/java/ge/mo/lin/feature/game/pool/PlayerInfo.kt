package ge.mo.lin.feature.game.pool

/**
 * 顶部记分板展示的玩家数据。
 *
 * 目前由 [PlayerInfoMock] 提供 Mock；等接入用户系统后，把 [PlayerInfoMock] 换成
 * 真实的用户资料源即可，记分板 UI 不用再改。
 */
data class PlayerInfo(
    /**
     * 头像地址；null 或空串时显示本地占位头像。
     * Mock 阶段没有真实 URL，统一走占位图。
     */
    val avatarUrl: String?,
    /** 昵称，例如"玩家 A"。 */
    val nickname: String,
    /** 当前球组；null = 未定组（还没开球或未分出球组）。 */
    val ballGroup: BallGroup?,
)

/**
 * 玩家数据 Mock：先撑起记分板 UI，等人接用户系统。
 * 球组由规则实时决定，所以这里只提供头像/昵称，调用方再把当前球组合进来。
 */
object PlayerInfoMock {
    private val players: Map<Int, PlayerInfo> = mapOf(
        PLAYER_A to PlayerInfo(avatarUrl = null, nickname = "玩家 A", ballGroup = null),
        PLAYER_B to PlayerInfo(avatarUrl = null, nickname = "玩家 B", ballGroup = null),
    )

    /** 取某个座位的玩家信息，并把规则层当前的球组合进去。 */
    fun forPlayer(player: Int, group: BallGroup?): PlayerInfo =
        (players[player] ?: players.getValue(PLAYER_A)).copy(ballGroup = group)
}
