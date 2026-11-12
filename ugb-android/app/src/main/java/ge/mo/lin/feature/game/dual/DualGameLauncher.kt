package ge.mo.lin.feature.game.dual

import android.content.Context
import android.content.Intent
import ge.mo.lin.feature.game.GomokuActivity
import ge.mo.lin.feature.game.drawguess.DrawGuessActivity
import ge.mo.lin.feature.game.fight.FightActivity
import ge.mo.lin.feature.game.guandan.GuandanLobbyActivity
import ge.mo.lin.feature.game.littlego.LittleGoActivity
import ge.mo.lin.feature.game.mines.MinesActivity
import ge.mo.lin.feature.game.pool.PoolGameActivity

object DualGameLauncher {
    fun intent(
        context: Context,
        type: MiniGameType,
        gameId: String,
        conversationId: String,
        peerId: String,
        peerName: String,
        peerAvatar: String,
    ): Intent {
        val base = when (type) {
            MiniGameType.GOMOKU -> GomokuActivity.intent(
                context, gameId, conversationId, peerId, peerName, peerAvatar,
            )
            MiniGameType.CARDS -> GuandanLobbyActivity.intent(
                context, conversationId = conversationId, peerId = peerId, migrated = true,
            )
            MiniGameType.GUANDAN -> GuandanLobbyActivity.intent(
                context, conversationId = conversationId, peerId = peerId, joinCode = gameId,
            )
            MiniGameType.GUANDAN_PARTY -> GuandanLobbyActivity.intent(
                context, conversationId = conversationId, peerId = peerId, partyId = gameId,
            )
            // 标枪已下线：保留 stub Intent 供深层链接；FightActivity.onCreate 立即 finish。
            MiniGameType.FIGHT -> FightActivity.intent(
                context, gameId, conversationId, peerId, peerName, peerAvatar,
            )
            MiniGameType.POOL -> PoolGameActivity.intent(
                context, gameId, conversationId, peerId, peerName, peerAvatar,
            )
            MiniGameType.DRAWGUESS -> DrawGuessActivity.intent(
                context, gameId, conversationId, peerId, peerName, peerAvatar,
            )
            MiniGameType.MINES -> MinesActivity.intent(
                context, gameId, conversationId, peerId, peerName, peerAvatar,
            )
            MiniGameType.LITTLEGO -> LittleGoActivity.intent(
                context, gameId, conversationId, peerId, peerName, peerAvatar,
            )
        }
        return base
    }

    const val EXTRA_GAME_ID = "game_id"
    const val EXTRA_CONVERSATION_ID = "conversation_id"
    const val EXTRA_PEER_ID = "peer_id"
    const val EXTRA_PEER_NAME = "peer_name"
    const val EXTRA_PEER_AVATAR = "peer_avatar"
}
