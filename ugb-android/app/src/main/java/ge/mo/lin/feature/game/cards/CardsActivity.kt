package ge.mo.lin.feature.game.cards

import android.app.Activity
import android.content.Context
import android.content.Intent
import android.os.Bundle
import ge.mo.lin.feature.game.guandan.GuandanLobbyActivity

/**
 * 旧 1v1 伪掼蛋入口（冻结，ADR 0007）：任何旧 intent / `ugb_cards:` 邀请都重定向到
 * 掼蛋 2v2 匹配大厅并给出迁移提示，避免旧入口崩溃。
 */
class CardsActivity : Activity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        startActivity(
            GuandanLobbyActivity.intent(
                this,
                conversationId = intent.getStringExtra(EXTRA_CONVERSATION_ID).orEmpty(),
                peerId = intent.getStringExtra(EXTRA_PEER_ID).orEmpty(),
                migrated = true,
            ),
        )
        finish()
    }

    companion object {
        const val EXTRA_GAME_ID = "game_id"
        const val EXTRA_CONVERSATION_ID = "conversation_id"
        const val EXTRA_PEER_ID = "peer_id"
        const val EXTRA_PEER_NAME = "peer_name"
        const val EXTRA_PEER_AVATAR = "peer_avatar"

        fun intent(
            context: Context,
            gameId: String,
            conversationId: String,
            peerId: String,
            peerName: String,
            peerAvatar: String,
        ): Intent = Intent(context, CardsActivity::class.java)
            .putExtra(EXTRA_GAME_ID, gameId)
            .putExtra(EXTRA_CONVERSATION_ID, conversationId)
            .putExtra(EXTRA_PEER_ID, peerId)
            .putExtra(EXTRA_PEER_NAME, peerName)
            .putExtra(EXTRA_PEER_AVATAR, peerAvatar)
    }
}
