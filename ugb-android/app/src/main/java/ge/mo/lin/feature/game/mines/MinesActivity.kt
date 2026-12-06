package ge.mo.lin.feature.game.mines

import android.app.Dialog
import android.content.Context
import android.content.Intent
import android.graphics.Color
import android.graphics.drawable.ColorDrawable
import android.os.Bundle
import android.view.Gravity
import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import android.view.Window
import android.widget.TextView
import androidx.activity.OnBackPressedCallback
import androidx.core.view.isVisible
import androidx.lifecycle.lifecycleScope
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.GomokuMoveRequest
import ge.mo.lin.common.network.MinesGame
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.common.util.runCatchingCancellable
import ge.mo.lin.databinding.ActivityMinesBinding
import ge.mo.lin.feature.game.dual.DualGamePoller
import ge.mo.lin.feature.game.dual.DualGameSession
import ge.mo.lin.feature.game.dual.MiniGameType
import ge.mo.lin.feature.game.dual.applyDualGameInsets
import ge.mo.lin.feature.game.dual.dualGameEnded
import ge.mo.lin.feature.game.dual.dualOutcomeText
import ge.mo.lin.ui.common.UgbDialog
import kotlinx.coroutines.launch

class MinesActivity : BaseActivity<ActivityMinesBinding>(), MineBoardView.Listener {
    override val fitsSystemWindowInsets = false
    override val edgeToEdgeLightBars = true

    private val api = NetworkModule.api
    private val session = NetworkModule.sessions
    private val poller = DualGamePoller(lifecycleScope)
    private var gameId = ""
    private var game: MinesGame? = null
    private var gateUntil = 0L

    override fun inflateBinding(inflater: LayoutInflater) = ActivityMinesBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        gameId = intent.getStringExtra(EXTRA_GAME_ID).orEmpty()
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
        lifecycleScope.launch { enterGame() }
        poller.start { refresh() }
    }

    override fun onDestroy() {
        poller.stop()
        super.onDestroy()
    }

    override fun onCellTap(row: Int, col: Int) {
        if (gated()) return
        val g = game ?: return
        val me = session.userId
        if (g.status != "PLAYING" || g.turnUserId != me) {
            UgbTip.show(binding.root, R.string.dual_game_not_your_turn)
            return
        }
        val cell = g.grid.getOrNull(row * 9 + col) ?: return
        armGate()
        poller.acting = true
        lifecycleScope.launch {
            val rev = game?.updatedAt?.takeIf { it.isNotBlank() }
            val req = GomokuMoveRequest(row, col)
            try {
                // The request itself throws, so it has to be inside the guard: building the call
                // first let a network failure escape the page coroutine and crash.
                runCatchingCancellable {
                    if (cell.revealed && cell.adjMines > 0) {
                        api.minesChord(gameId, req, revision = rev)
                    } else {
                        api.minesReveal(gameId, req, revision = rev)
                    }
                }
                    .onSuccess { applyGame(it.data) }
                    .onFailure { UgbTip.show(binding.root, ApiErrorMapper.message(it)) }
            } finally {
                // Reset even when cancelled or failed, or the board stays locked for the session.
                poller.acting = false
            }
        }
    }

    override fun onCellLongPress(row: Int, col: Int) {
        if (gated()) return
        val g = game ?: return
        if (g.status != "PLAYING") {
            UgbTip.show(binding.root, R.string.mines_flag_blocked)
            return
        }
        val cell = g.grid.getOrNull(row * 9 + col) ?: return
        if (cell.revealed) return
        armGate()
        poller.acting = true
        lifecycleScope.launch {
            val rev = game?.updatedAt?.takeIf { it.isNotBlank() }
            try {
                runCatchingCancellable {
                    api.minesFlag(gameId, GomokuMoveRequest(row, col), revision = rev)
                }
                    .onSuccess {
                        applyGame(it.data)
                        val now = it.data.grid.getOrNull(row * 9 + col)
                        UgbTip.show(
                            binding.root,
                            if (now?.flagged == true) R.string.mines_flagged else R.string.mines_unflagged,
                        )
                    }
                    .onFailure { UgbTip.show(binding.root, ApiErrorMapper.message(it)) }
            } finally {
                poller.acting = false
            }
        }
    }

    private fun gated(): Boolean = System.currentTimeMillis() < gateUntil

    private fun armGate(ms: Long = 320L) {
        gateUntil = System.currentTimeMillis() + ms
    }

    private suspend fun enterGame() {
        runCatching { api.acceptMines(gameId) }
            .onSuccess { applyGame(it.data) }
            .onFailure {
                runCatching { api.minesGame(gameId) }
                    .onSuccess { applyGame(it.data) }
                    .onFailure { e ->
                        if (DualGameSession.isClosedApiError(e)) {
                            DualGameSession.onClosed(this@MinesActivity, MiniGameType.MINES, gameId)
                        }
                        UgbTip.show(binding.root, ApiErrorMapper.message(e))
                        finish()
                    }
            }
    }

    private suspend fun refresh() {
        runCatching { api.minesGame(gameId) }
            .onSuccess { applyGame(it.data) }
            .onFailure { err ->
                if (DualGameSession.isClosedApiError(err)) {
                    poller.stop()
                    DualGameSession.onClosed(this@MinesActivity, MiniGameType.MINES, gameId)
                    UgbTip.show(binding.root, ApiErrorMapper.message(err))
                    finish()
                }
            }
    }

    private fun leaveAndFinish() {
        lifecycleScope.launch {
            DualGameSession.leave(api, MiniGameType.MINES, gameId)
            finish()
        }
    }

    private fun applyGame(g: MinesGame) {
        game = g
        gameId = g.id
        if (DualGameSession.isClosedSession(g.status)) {
            poller.stop()
            DualGameSession.onClosed(this, MiniGameType.MINES, gameId)
            UgbTip.show(
                binding.root,
                if (g.status == "ABANDONED") R.string.dual_game_session_abandoned
                else R.string.dual_game_session_expired,
            )
            finish()
            return
        }
        if (DualGameSession.isEndedSession(g.status)) {
            DualGameSession.noteEnded(this, MiniGameType.MINES, gameId)
        }
        val me = session.userId
        val playing = g.status == "PLAYING"
        val myTurn = g.turnUserId == me && playing
        poller.myTurn = myTurn
        binding.boardView.setGrid(
            g.grid,
            canReveal = myTurn && !poller.acting,
            canFlag = playing && !poller.acting,
        )
        val ended = dualGameEnded(g.status)
        binding.statusText.text = when (g.status) {
            "WAITING" -> getString(R.string.dual_game_waiting_peer)
            "PLAYING" -> if (myTurn) {
                getString(R.string.mines_your_turn)
            } else {
                getString(R.string.mines_peer_turn)
            }
            else -> dualOutcomeText(
                this, g.status, g.winnerUserId, me,
                R.string.dual_game_you_win, R.string.dual_game_you_lose, R.string.dual_game_draw,
            )
        }
        binding.minesLeftText.text = getString(R.string.mines_left, g.minesLeft)
        binding.rematchButton.isVisible = g.status == "FINISHED" || g.status == "DRAW"
        binding.resignButton.visibility = if (ended) View.INVISIBLE else View.VISIBLE
    }

    private fun confirmResign() {
        if (gated()) return
        val dialog = Dialog(this)
        dialog.requestWindowFeature(Window.FEATURE_NO_TITLE)
        dialog.setContentView(R.layout.dialog_mines_confirm)
        dialog.setCancelable(true)
        dialog.window?.apply {
            setBackgroundDrawable(ColorDrawable(Color.TRANSPARENT))
            setLayout(UgbDialog.preferredWidthPx(this@MinesActivity), ViewGroup.LayoutParams.WRAP_CONTENT)
            setGravity(Gravity.CENTER)
            setDimAmount(0.45f)
        }
        dialog.findViewById<TextView>(R.id.dialogTitle).setText(R.string.dual_game_resign)
        dialog.findViewById<TextView>(R.id.dialogMessage).setText(R.string.dual_game_resign_confirm)
        dialog.findViewById<TextView>(R.id.dialogNegative).setOnClickListener { dialog.dismiss() }
        dialog.findViewById<TextView>(R.id.dialogPositive).setOnClickListener {
            dialog.dismiss()
            armGate()
            lifecycleScope.launch {
                poller.acting = true
                runCatching { api.minesResign(gameId, revision = game?.updatedAt?.takeIf { it.isNotBlank() }) }
                    .onSuccess { applyGame(it.data) }
                    .onFailure { UgbTip.show(binding.root, ApiErrorMapper.message(it)) }
                poller.acting = false
            }
        }
        dialog.show()
    }

    private fun rematch() {
        if (gated()) return
        armGate(900L)
        lifecycleScope.launch {
            poller.acting = true
            runCatching { api.minesRematch(gameId, revision = game?.updatedAt?.takeIf { it.isNotBlank() }) }
                .onSuccess { applyGame(it.data) }
                .onFailure { UgbTip.show(binding.root, ApiErrorMapper.message(it)) }
            poller.acting = false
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
        ): Intent = Intent(context, MinesActivity::class.java)
            .putExtra(EXTRA_GAME_ID, gameId)
            .putExtra(EXTRA_CONVERSATION_ID, conversationId)
            .putExtra(EXTRA_PEER_ID, peerId)
            .putExtra(EXTRA_PEER_NAME, peerName)
            .putExtra(EXTRA_PEER_AVATAR, peerAvatar)
    }
}
