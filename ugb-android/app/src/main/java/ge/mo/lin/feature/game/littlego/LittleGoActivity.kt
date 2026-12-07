package ge.mo.lin.feature.game.littlego

import ge.mo.lin.common.util.runCatchingCancellable
import android.content.Context
import android.content.Intent
import android.os.Bundle
import android.view.LayoutInflater
import android.view.View
import androidx.activity.OnBackPressedCallback
import androidx.core.view.isVisible
import androidx.lifecycle.lifecycleScope
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.GomokuMoveRequest
import ge.mo.lin.common.network.LittleGoGame
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.databinding.ActivityLittlegoBinding
import ge.mo.lin.feature.game.dual.DualGamePoller
import ge.mo.lin.feature.game.dual.DualGameSession
import ge.mo.lin.feature.game.dual.MiniGameType
import ge.mo.lin.feature.game.dual.applyDualGameInsets
import ge.mo.lin.feature.game.dual.dualGameEnded
import ge.mo.lin.feature.game.dual.dualOutcomeText
import ge.mo.lin.ui.common.UgbDialog
import kotlinx.coroutines.launch

class LittleGoActivity : BaseActivity<ActivityLittlegoBinding>(), LittleGoBoardView.Listener {
    override val fitsSystemWindowInsets = false
    override val edgeToEdgeLightBars = true

    private val api = NetworkModule.api
    private val session = NetworkModule.sessions
    private val poller = DualGamePoller(lifecycleScope)
    private var gameId = ""
    private var peerName = "对方"
    private var game: LittleGoGame? = null

    override fun inflateBinding(inflater: LayoutInflater) = ActivityLittlegoBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        gameId = intent.getStringExtra(EXTRA_GAME_ID).orEmpty()
        peerName = intent.getStringExtra(EXTRA_PEER_NAME).orEmpty().ifBlank { "对方" }
        if (gameId.isBlank()) {
            UgbTip.show(binding.root, R.string.dual_game_invalid)
            finish()
            return
        }
        binding.root.applyDualGameInsets(binding.statusBarSpace, binding.bottomBar)
        binding.backButton.setOnClickListener { leaveAndFinish() }
        onBackPressedDispatcher.addCallback(
            this,
            object : OnBackPressedCallback(true) {
                override fun handleOnBackPressed() = leaveAndFinish()
            },
        )
        binding.boardView.listener = this
        binding.resignButton.setOnClickListener { confirmResign() }
        binding.rematchButton.setOnClickListener { rematch() }
        binding.tutorialButton.setOnClickListener {
            startActivity(LittleGoTutorialActivity.intent(this))
        }
        lifecycleScope.launch { enterGame() }
        poller.start { refresh() }
    }

    override fun onDestroy() {
        poller.stop()
        super.onDestroy()
    }

    override fun onCellTap(row: Int, col: Int) {
        val g = game ?: return
        val me = session.userId
        if (g.turnUserId != me || !DualGameSession.isPlayable(g.status)) {
            UgbTip.show(binding.root, R.string.dual_game_not_your_turn)
            return
        }
        if (poller.acting) return
        val color = when {
            g.myColor == "BLACK" || g.blackUserId == me -> LittleGoRules.BLACK
            else -> LittleGoRules.WHITE
        }
        val board = LittleGoRules.boardFromRows(g.board)
        val idx = row * LittleGoRules.SIZE + col
        val koPoint = if (g.koRow in 0 until LittleGoRules.SIZE && g.koCol in 0 until LittleGoRules.SIZE) {
            g.koRow * LittleGoRules.SIZE + g.koCol
        } else {
            null
        }
        // 预检与服务端 placeStone 共用同一规则；非法给文字提示，禁止静默无响应。
        val preview = LittleGoRules.placeStone(
            board = board,
            n = LittleGoRules.SIZE,
            i = idx,
            color = color,
            koPoint = koPoint,
            koForbiddenColor = if (koPoint != null) color else null,
        )
        if (!preview.ok) {
            UgbTip.show(binding.root, LittleGoRules.reasonMessage(preview.reason))
            return
        }
        poller.acting = true
        lifecycleScope.launch {
            runCatchingCancellable {
                api.littleGoMove(
                    gameId,
                    GomokuMoveRequest(row, col),
                    revision = game?.updatedAt?.takeIf { it.isNotBlank() },
                )
            }
                .onSuccess { applyGame(it.data) }
                .onFailure { UgbTip.show(binding.root, ApiErrorMapper.message(it)) }
            poller.acting = false
        }
    }

    private suspend fun enterGame() {
        runCatching { api.acceptLittleGo(gameId) }
            .onSuccess { applyGame(it.data) }
            .onFailure {
                runCatching { api.littleGoGame(gameId) }
                    .onSuccess { env -> applyGame(env.data) }
                    .onFailure { err ->
                        if (DualGameSession.isClosedApiError(err)) {
                            DualGameSession.onClosed(this@LittleGoActivity, MiniGameType.LITTLEGO, gameId)
                        }
                        UgbTip.show(binding.root, ApiErrorMapper.message(err))
                        finish()
                    }
            }
    }

    private suspend fun refresh() {
        runCatching { api.littleGoGame(gameId) }
            .onSuccess { applyGame(it.data) }
            .onFailure { err ->
                if (DualGameSession.isClosedApiError(err)) {
                    poller.stop()
                    DualGameSession.onClosed(this@LittleGoActivity, MiniGameType.LITTLEGO, gameId)
                    UgbTip.show(binding.root, ApiErrorMapper.message(err))
                    finish()
                }
            }
    }

    private fun leaveAndFinish() {
        lifecycleScope.launch {
            DualGameSession.leave(api, MiniGameType.LITTLEGO, gameId)
            finish()
        }
    }

    private fun applyGame(g: LittleGoGame) {
        game = g
        gameId = g.id
        if (DualGameSession.isClosedSession(g.status)) {
            poller.stop()
            DualGameSession.onClosed(this, MiniGameType.LITTLEGO, gameId)
            UgbTip.show(
                binding.root,
                if (g.status == "ABANDONED") R.string.dual_game_session_abandoned
                else R.string.dual_game_session_expired,
            )
            finish()
            return
        }
        if (DualGameSession.isEndedSession(g.status)) {
            DualGameSession.noteEnded(this, MiniGameType.LITTLEGO, gameId)
        }
        val me = session.userId
        val iAmBlack = g.myColor == "BLACK" || g.blackUserId == me
        binding.sideText.text = if (iAmBlack) {
            getString(R.string.littlego_side_me_black, peerName)
        } else {
            getString(R.string.littlego_side_me_white, peerName)
        }
        binding.captureScoreText.text = getString(
            R.string.littlego_capture_score,
            g.blackCaptures,
            g.whiteCaptures,
        )
        val myTurn = g.turnUserId == me && DualGameSession.isPlayable(g.status)
        poller.myTurn = myTurn
        binding.boardView.setBoard(g.board, g.lastRow, g.lastCol, canPlay = myTurn && !poller.acting)
        val ended = dualGameEnded(g.status)
        binding.statusText.text = when (g.status) {
            "WAITING" -> if (g.blackUserId == me) {
                getString(R.string.dual_game_waiting_peer)
            } else {
                getString(R.string.dual_game_your_turn_join)
            }
            "PLAYING" -> if (myTurn) getString(R.string.dual_game_your_turn) else getString(R.string.dual_game_peer_turn)
            else -> dualOutcomeText(
                this, g.status, g.winnerUserId, me,
                R.string.dual_game_you_win, R.string.dual_game_you_lose, R.string.dual_game_draw,
            )
        }
        binding.rematchButton.isVisible = g.status == "FINISHED" || g.status == "DRAW"
        binding.resignButton.visibility = if (ended) View.INVISIBLE else View.VISIBLE
    }

    private fun confirmResign() {
        UgbDialog.Builder(this)
            .setTitle(R.string.dual_game_resign)
            .setMessage(R.string.dual_game_resign_confirm)
            .setNegativeButton(R.string.common_cancel, null)
            .setPositiveButton(R.string.dual_game_resign) {
                lifecycleScope.launch {
                    runCatching { api.littleGoResign(gameId, revision = game?.updatedAt?.takeIf { it.isNotBlank() }) }
                        .onSuccess { applyGame(it.data) }
                        .onFailure { UgbTip.show(binding.root, ApiErrorMapper.message(it)) }
                }
            }
            .show()
    }

    private fun rematch() {
        lifecycleScope.launch {
            runCatching { api.littleGoRematch(gameId, revision = game?.updatedAt?.takeIf { it.isNotBlank() }) }
                .onSuccess { applyGame(it.data) }
                .onFailure { UgbTip.show(binding.root, ApiErrorMapper.message(it)) }
        }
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
        ): Intent = Intent(context, LittleGoActivity::class.java)
            .putExtra(EXTRA_GAME_ID, gameId)
            .putExtra(EXTRA_CONVERSATION_ID, conversationId)
            .putExtra(EXTRA_PEER_ID, peerId)
            .putExtra(EXTRA_PEER_NAME, peerName)
            .putExtra(EXTRA_PEER_AVATAR, peerAvatar)
    }
}
