package ge.mo.lin.feature.game.dual

import android.content.Context
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.ApiService

/** 私聊 1v1 会话生命周期（与服务端 ADR 0008 对齐）。 */
object DualGameSession {
    fun isTerminal(status: String): Boolean = when (status) {
        "FINISHED", "DRAW", "EXPIRED", "ABANDONED", "SUPERSEDED" -> true
        else -> false
    }

    fun isClosedSession(status: String): Boolean = when (status) {
        "EXPIRED", "ABANDONED", "SUPERSEDED" -> true
        else -> false
    }

    fun isPlayable(status: String): Boolean = status == "PLAYING" || status == "WAITING"

    fun isClosedApiError(error: Throwable): Boolean = when (ApiErrorMapper.reason(error)) {
        "GAME_EXPIRED", "GAME_ABANDONED", "GAME_SUPERSEDED", "GAME_REMOVED", "GAME_MIGRATED" -> true
        else -> false
    }

    fun noteClosed(context: Context, type: MiniGameType, gameId: String) {
        DualGameInviteCache.markExpired(context, type, gameId)
    }

    fun noteEnded(context: Context, type: MiniGameType, gameId: String) {
        DualGameInviteCache.markEnded(context, type, gameId)
    }

    fun isEndedSession(status: String): Boolean =
        status == "FINISHED" || status == "DRAW"

    /** 会话已关闭：写缓存；tipRes 非 0 时由调用方自行 UgbTip。 */
    fun onClosed(context: Context, type: MiniGameType, gameId: String) {
        noteClosed(context, type, gameId)
    }

    /** 仅拉状态，不 accept；用于聊天进房预检。 */
    suspend fun fetchStatus(api: ApiService, type: MiniGameType, gameId: String): Result<String> {
        if (gameId.isBlank()) return Result.failure(IllegalArgumentException("blank gameId"))
        return runCatching {
            when (type) {
                MiniGameType.GOMOKU -> api.gomokuGame(gameId).data.status
                MiniGameType.LITTLEGO -> api.littleGoGame(gameId).data.status
                MiniGameType.MINES -> api.minesGame(gameId).data.status
                MiniGameType.FIGHT -> api.fightGame(gameId).data.status
                MiniGameType.POOL -> api.poolGame(gameId).data.status
                MiniGameType.DRAWGUESS -> api.drawGuessGame(gameId).data.status
                MiniGameType.CARDS, MiniGameType.GUANDAN, MiniGameType.GUANDAN_PARTY ->
                    error("guandan invite has no dual session status")
            }
        }
    }

    suspend fun leave(api: ApiService, type: MiniGameType, gameId: String) {
        if (gameId.isBlank()) return
        runCatching {
            when (type) {
                MiniGameType.GOMOKU -> api.gomokuLeave(gameId)
                MiniGameType.LITTLEGO -> api.littleGoLeave(gameId)
                MiniGameType.MINES -> api.minesLeave(gameId)
                MiniGameType.FIGHT -> api.fightLeave(gameId)
                MiniGameType.POOL -> api.poolLeave(gameId)
                MiniGameType.DRAWGUESS -> api.drawGuessLeave(gameId)
                MiniGameType.CARDS, MiniGameType.GUANDAN, MiniGameType.GUANDAN_PARTY -> Unit
            }
        }
    }
}
