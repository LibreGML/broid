package ge.mo.lin.feature.game

import android.content.Context
import android.content.Intent
import android.os.Bundle
import android.view.LayoutInflater
import android.view.View
import android.widget.ImageView
import androidx.activity.OnBackPressedCallback
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.isVisible
import androidx.lifecycle.lifecycleScope
import coil.load
import coil.transform.CircleCropTransformation
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.config.MediaUrl
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.GomokuGame
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.databinding.ActivityGomokuBinding
import ge.mo.lin.feature.game.dual.DualGameSession
import ge.mo.lin.feature.game.dual.MiniGameType
import ge.mo.lin.ui.common.UgbDialog
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.isActive
import kotlinx.coroutines.launch

/** 聊天双人五子棋对局页：轮询同步落子。 */
class GomokuActivity : BaseActivity<ActivityGomokuBinding>(), GomokuBoardView.Listener {
    override val fitsSystemWindowInsets = false
    override val edgeToEdgeLightBars = true

    private val api = NetworkModule.api
    private val session = NetworkModule.sessions
    private var gameId: String = ""
    private var conversationId: String = ""
    private var peerId: String = ""
    private var peerName: String = ""
    private var peerAvatar: String = ""
    private var myAvatar: String = ""
    private var pollJob: Job? = null
    private var game: GomokuGame? = null
    private var moving = false

    /** 终局时轮询被 cancel；重赛成功后必须重启，否则只能退出重进。 */
    private var pollStoppedByTerminal = false

    override fun inflateBinding(inflater: LayoutInflater) = ActivityGomokuBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        gameId = intent.getStringExtra(EXTRA_GAME_ID).orEmpty()
        conversationId = intent.getStringExtra(EXTRA_CONVERSATION_ID).orEmpty()
        peerId = intent.getStringExtra(EXTRA_PEER_ID).orEmpty()
        peerName = intent.getStringExtra(EXTRA_PEER_NAME).orEmpty().ifBlank { "对方" }
        peerAvatar = intent.getStringExtra(EXTRA_PEER_AVATAR).orEmpty()
        if (gameId.isBlank()) {
            UgbTip.show(binding.root, R.string.gomoku_invalid)
            finish()
            return
        }
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { _, insets ->
            val bars = insets.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout())
            binding.statusBarSpace.layoutParams = binding.statusBarSpace.layoutParams.also { it.height = bars.top }
            binding.statusBarSpace.requestLayout()
            binding.bottomBar.setPadding(
                binding.bottomBar.paddingLeft,
                binding.bottomBar.paddingTop,
                binding.bottomBar.paddingRight,
                bars.bottom + (10 * resources.displayMetrics.density).toInt(),
            )
            insets
        }
        ViewCompat.requestApplyInsets(binding.root)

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

        loadAvatar(binding.blackAvatar, null)
        loadAvatar(binding.whiteAvatar, peerAvatar)

        lifecycleScope.launch {
            myAvatar = runCatching { api.currentUser().avatarUrl }
                .getOrNull()
                ?.takeIf { it.isNotBlank() }
                ?.let { MediaUrl.resolve(it) ?: it }
                .orEmpty()
            runCatching { api.acceptGomoku(gameId) }
                .onSuccess { env -> applyGame(env.data) }
                .onFailure {
                    runCatching { api.gomokuGame(gameId) }
                        .onSuccess { env -> applyGame(env.data) }
                        .onFailure { err ->
                            if (DualGameSession.isClosedApiError(err)) {
                                DualGameSession.noteClosed(this@GomokuActivity, MiniGameType.GOMOKU, gameId)
                            }
                            UgbTip.show(binding.root, ApiErrorMapper.message(err))
                            finish()
                        }
                }
        }
        startPolling()
    }

    override fun onDestroy() {
        pollJob?.cancel()
        super.onDestroy()
    }

    override fun onCellTap(row: Int, col: Int) {
        if (moving) return
        val g = game ?: return
        val me = session.userId
        if (g.status != "PLAYING" && g.status != "WAITING") return
        if (g.turnUserId != me) {
            UgbTip.show(binding.root, R.string.gomoku_not_your_turn)
            return
        }
        moving = true
        lifecycleScope.launch {
            runCatching { api.gomokuMove(gameId, ge.mo.lin.common.network.GomokuMoveRequest(row, col), revision = game?.updatedAt?.takeIf { it.isNotBlank() }) }
                .onSuccess { env -> applyGame(env.data) }
                .onFailure { UgbTip.show(binding.root, ApiErrorMapper.message(it)) }
            moving = false
        }
    }

    private fun startPolling() {
        pollJob?.cancel()
        pollStoppedByTerminal = false
        pollJob = lifecycleScope.launch {
            while (isActive) {
                delay(1000)
                if (moving) continue
                runCatching { api.gomokuGame(gameId) }
                    .onSuccess { env -> applyGame(env.data) }
                    .onFailure { err ->
                        if (DualGameSession.isClosedApiError(err)) {
                            DualGameSession.onClosed(this@GomokuActivity, MiniGameType.GOMOKU, gameId)
                            UgbTip.show(binding.root, ApiErrorMapper.message(err))
                            finish()
                        }
                    }
            }
        }
    }

    private fun leaveAndFinish() {
        lifecycleScope.launch {
            DualGameSession.leave(api, MiniGameType.GOMOKU, gameId)
            finish()
        }
    }

    private fun applyGame(g: GomokuGame) {
        game = g
        gameId = g.id
        if (DualGameSession.isClosedSession(g.status)) {
            pollJob?.cancel()
            DualGameSession.onClosed(this, MiniGameType.GOMOKU, gameId)
            UgbTip.show(
                binding.root,
                if (g.status == "ABANDONED") R.string.dual_game_session_abandoned
                else R.string.dual_game_session_expired,
            )
            finish()
            return
        }
        if (DualGameSession.isEndedSession(g.status)) {
            DualGameSession.noteEnded(this, MiniGameType.GOMOKU, gameId)
            pollJob?.cancel()
            pollStoppedByTerminal = true
        } else if (GomokuPollPlan.shouldRestart(pollStoppedByTerminal, g.status)) {
            // 重赛把状态推回 PLAYING/WAITING：不重启轮询会一直停在第一手
            pollStoppedByTerminal = false
            startPolling()
        }
        val me = session.userId
        val iAmBlack = g.myColor == "BLACK" || g.blackUserId == me
        if (iAmBlack) {
            binding.blackName.text = getString(R.string.gomoku_me_black)
            binding.whiteName.text = getString(R.string.gomoku_peer_white, peerName)
            loadAvatar(binding.blackAvatar, myAvatar)
            loadAvatar(binding.whiteAvatar, peerAvatar)
        } else {
            binding.blackName.text = getString(R.string.gomoku_peer_black, peerName)
            binding.whiteName.text = getString(R.string.gomoku_me_white)
            loadAvatar(binding.blackAvatar, peerAvatar)
            loadAvatar(binding.whiteAvatar, myAvatar)
        }

        val myTurn = g.turnUserId == me && DualGameSession.isPlayable(g.status)
        val blackTurn = g.turnUserId == g.blackUserId && DualGameSession.isPlayable(g.status)
        val whiteTurn = g.turnUserId == g.whiteUserId && DualGameSession.isPlayable(g.status)
        binding.blackAvatarRing.setBackgroundResource(
            if (blackTurn) R.drawable.bg_gomoku_avatar_ring_active else R.drawable.bg_gomoku_avatar_ring,
        )
        binding.whiteAvatarRing.setBackgroundResource(
            if (whiteTurn) R.drawable.bg_gomoku_avatar_ring_active else R.drawable.bg_gomoku_avatar_ring,
        )
        binding.blackSide.alpha = if (g.status == "PLAYING" && !blackTurn) 0.72f else 1f
        binding.whiteSide.alpha = if (g.status == "PLAYING" && !whiteTurn) 0.72f else 1f

        binding.boardView.setBoard(g.board, g.lastRow, g.lastCol, canPlay = myTurn && !moving)

        val ended = DualGameSession.isTerminal(g.status)
        binding.statusText.text = when (g.status) {
            "WAITING" -> if (iAmBlack) {
                getString(R.string.gomoku_waiting_peer)
            } else {
                getString(R.string.gomoku_your_turn_join)
            }
            "PLAYING" -> if (myTurn) {
                getString(R.string.gomoku_your_turn)
            } else {
                getString(R.string.gomoku_peer_turn)
            }
            "DRAW" -> getString(R.string.gomoku_draw)
            "FINISHED" -> when (g.winnerUserId) {
                me -> getString(R.string.gomoku_you_win)
                null -> getString(R.string.gomoku_draw)
                else -> getString(R.string.gomoku_you_lose)
            }
            "EXPIRED", "SUPERSEDED" -> getString(R.string.dual_game_session_expired)
            "ABANDONED" -> getString(R.string.dual_game_session_abandoned)
            else -> g.status
        }
        binding.statusText.setBackgroundResource(
            if (ended) R.drawable.bg_gomoku_status_chip_win else R.drawable.bg_gomoku_status_chip,
        )

        val canRematch = g.status == "FINISHED" || g.status == "DRAW"
        binding.rematchButton.isVisible = canRematch
        // 用 invisible 保留右侧占位，标题始终相对屏幕水平居中
        binding.resignButton.visibility = if (ended) View.INVISIBLE else View.VISIBLE
        binding.shareInviteButton.isVisible = false
    }

    private fun loadAvatar(view: ImageView, url: String?) {
        val resolved = url?.takeIf { it.isNotBlank() }?.let { MediaUrl.resolve(it) ?: it }
        view.load(resolved) {
            transformations(CircleCropTransformation())
            placeholder(R.drawable.bg_mine_avatar)
            error(R.drawable.bg_mine_avatar)
            fallback(R.drawable.bg_mine_avatar)
        }
    }

    private fun confirmResign() {
        UgbDialog.Builder(this)
            .setTitle(R.string.gomoku_resign)
            .setMessage(R.string.gomoku_resign_confirm)
            .setNegativeButton(R.string.common_cancel, null)
            .setPositiveButton(R.string.gomoku_resign) {
                lifecycleScope.launch {
                    runCatching { api.gomokuResign(gameId, revision = game?.updatedAt?.takeIf { it.isNotBlank() }) }
                        .onSuccess { applyGame(it.data) }
                        .onFailure { UgbTip.show(binding.root, ApiErrorMapper.message(it)) }
                }
            }
            .show()
    }

    private fun rematch() {
        lifecycleScope.launch {
            runCatching { api.gomokuRematch(gameId, revision = game?.updatedAt?.takeIf { it.isNotBlank() }) }
                .onSuccess { env -> applyGame(env.data) }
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
        ): Intent = Intent(context, GomokuActivity::class.java)
            .putExtra(EXTRA_GAME_ID, gameId)
            .putExtra(EXTRA_CONVERSATION_ID, conversationId)
            .putExtra(EXTRA_PEER_ID, peerId)
            .putExtra(EXTRA_PEER_NAME, peerName)
            .putExtra(EXTRA_PEER_AVATAR, peerAvatar)

        fun parseGameId(content: String): String? {
            val parsed = ge.mo.lin.feature.game.dual.MiniGameInvite.parse(content)
            return if (parsed?.type == ge.mo.lin.feature.game.dual.MiniGameType.GOMOKU) {
                parsed.gameId
            } else {
                null
            }
        }
    }
}
