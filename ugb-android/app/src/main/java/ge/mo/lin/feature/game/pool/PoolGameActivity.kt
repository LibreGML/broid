package ge.mo.lin.feature.game.pool

import ge.mo.lin.common.util.runCatchingCancellable
import android.content.Context
import android.content.Intent
import android.app.Dialog
import android.graphics.Color
import android.graphics.drawable.ColorDrawable
import android.graphics.drawable.GradientDrawable
import android.os.Bundle
import android.view.Gravity
import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import android.view.WindowManager
import android.widget.ImageView
import android.widget.LinearLayout
import android.widget.SeekBar
import android.widget.TextView
import androidx.activity.OnBackPressedCallback
import androidx.core.view.ViewCompat
import androidx.core.view.WindowCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.WindowInsetsControllerCompat
import androidx.core.view.isVisible
import androidx.lifecycle.lifecycleScope
import coil.load
import coil.transform.CircleCropTransformation
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.config.MediaUrl
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.network.PoolGame
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.databinding.ActivityPoolGameBinding
import ge.mo.lin.feature.game.dual.DualGameExit
import ge.mo.lin.feature.game.dual.DualGameExitPlan
import ge.mo.lin.feature.game.dual.DualGamePoller
import ge.mo.lin.feature.game.dual.DualGameSession
import ge.mo.lin.feature.game.dual.MiniGameType
import ge.mo.lin.feature.game.dual.dualGameEnded
import ge.mo.lin.feature.game.dual.dualOutcomeText
import ge.mo.lin.feature.mine.ChatActivity
import ge.mo.lin.ui.common.UgbDialog
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import kotlin.math.roundToInt

/**
 * 台球小游戏（横屏）：球桌居中铺满中间，顶部是记分板，底部一条控制栏。
 *
 * 有 [EXTRA_GAME_ID] 时走私聊 1v1 联机（[OnlinePoolGameRepository]）；否则本地单机。
 */
class PoolGameActivity : BaseActivity<ActivityPoolGameBinding>() {
    override val fitsSystemWindowInsets = false
    override val edgeToEdgeLightBars = false

    private val api = NetworkModule.api
    private val session = NetworkModule.sessions
    private val poller = DualGamePoller(lifecycleScope, intervalMs = 650L, opponentIntervalMs = 160L)

    private lateinit var gameRepository: PoolGameRepository
    private var onlineRepo: OnlinePoolGameRepository? = null
    private var online = false
    private var gameId = ""
    private var peerName = "对手"
    private var peerAvatar = ""
    private var myName = "我"
    private var myAvatar = ""
    private var remoteGame: PoolGame? = null
    private var mySeat = PLAYER_A

    override fun inflateBinding(inflater: LayoutInflater) = ActivityPoolGameBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        // 方向由 Manifest sensorLandscape 声明；此处再 set 会连带重建底下 Chat/Main
        super.onCreate(savedInstanceState)
        window.addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON)
        WindowCompat.setDecorFitsSystemWindows(window, false)
        WindowInsetsControllerCompat(window, binding.root).apply {
            hide(WindowInsetsCompat.Type.systemBars())
            systemBarsBehavior = WindowInsetsControllerCompat.BEHAVIOR_SHOW_TRANSIENT_BARS_BY_SWIPE
        }
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { view, insets ->
            val cut = insets.getInsets(WindowInsetsCompat.Type.displayCutout())
            view.setPadding(cut.left, cut.top, cut.right, cut.bottom)
            insets
        }

        gameId = intent.getStringExtra(EXTRA_GAME_ID).orEmpty()
        peerName = intent.getStringExtra(EXTRA_PEER_NAME).orEmpty().ifBlank { "对手" }
        peerAvatar = intent.getStringExtra(EXTRA_PEER_AVATAR).orEmpty()
        myName = session.nickname.takeIf { it.isNotBlank() } ?: getString(R.string.pool_player_a)
        online = gameId.isNotBlank()

        val gameView = binding.poolView
        // 进局即预解码桌布，避免 Surface 就绪后才异步出图 / 同步解码黑屏
        val dm = resources.displayMetrics
        val landW = maxOf(dm.widthPixels, dm.heightPixels)
        val landH = minOf(dm.widthPixels, dm.heightPixels)
        val chromePx = (56f * dm.density).toInt()
        gameView.preloadTableBitmap(landW, (landH - chromePx).coerceAtLeast(landH / 2))
        // 顶栏 + 左右侧栏：量完尺寸后让球桌布局避开它们，控件完整可见且不压球桌
        val applyChrome = Runnable {
            val rootW = binding.root.width - binding.root.paddingLeft - binding.root.paddingRight
            if (binding.hudBar.height <= 0 || rootW <= 0 || binding.powerCue.width <= 0) return@Runnable
            val top = binding.hudBar.height.toFloat() + 2f * dm.density
            val left = (binding.powerCue.right).toFloat() + 4f * dm.density - binding.root.paddingLeft
            val right = (rootW - (binding.rightColumn.left - binding.root.paddingLeft)).toFloat() + 4f * dm.density
            gameView.setChromeInsets(top, 4f * dm.density, left, right)
        }
        binding.root.addOnLayoutChangeListener { _, _, _, _, _, _, _, _, _ -> applyChrome.run() }
        if (online) {
            val repo = OnlinePoolGameRepository(
                view = gameView,
                api = api,
                scope = lifecycleScope,
                onRemoteGame = { g -> runOnUiThread { applyRemote(g) } },
                onError = { e ->
                    runOnUiThread {
                        UgbTip.show(binding.root, ApiErrorMapper.message(e))
                        if (DualGameSession.isClosedApiError(e)) {
                            DualGameSession.onClosed(this@PoolGameActivity, MiniGameType.POOL, gameId)
                            exitPool()
                        }
                    }
                },
            )
            repo.bindGameId(gameId)
            onlineRepo = repo
            gameRepository = repo
        } else {
            gameRepository = LocalPoolGameRepository(gameView)
        }
        // 静止时杆头贴近母球；拉力度杆时才往后拉（直接写 View，联机仓库在非本方回合会拦 setPower）
        gameView.setPower(0f)

        binding.backButton.setOnClickListener { exitPool() }
        onBackPressedDispatcher.addCallback(
            this,
            object : OnBackPressedCallback(true) {
                override fun handleOnBackPressed() = exitPool()
            },
        )

        binding.resetButton.setOnClickListener {
            if (online) {
                confirmResign()
            } else {
                gameRepository.resetIfStopped()
            }
        }
        if (online) {
            binding.resetButton.text = getString(R.string.dual_game_resign)
        }

        // 左手力度杆：下拉蓄力（球杆实时后拉），松手出杆
        binding.powerCue.onPowerChanged = { p -> gameRepository.setPowerPercent(p) }
        binding.powerCue.onRelease = release@{ p ->
            gameRepository.setPowerPercent(p)
            val shot = gameRepository.shoot()
            gameView.setPower(0f)
            if (!shot) gameRepository.setPowerPercent(0)
            refreshHud()
            shot
        }
        // 右手微调滚轮：在当前方向上精细转动
        binding.aimRoller.onRotate = { deg -> gameRepository.rotateAim(deg) }
        binding.spinButton.setOnClickListener { showSpinPad() }
        binding.rulesButton.setOnClickListener { showRules() }

        gameRepository.setOnAimChanged { _ -> }

        gameRepository.setOnStateChanged { runOnUiThread { refreshHud() } }
        refreshHud()

        binding.bannerText.setOnClickListener {
            if (online) {
                val st = remoteGame?.status.orEmpty()
                if (st == "FINISHED" || st == "DRAW") rematch()
            } else if (gameRepository.resetIfStopped()) {
                refreshHud()
            }
        }

        if (online) {
            lifecycleScope.launch {
                myAvatar = runCatching { api.currentUser().avatarUrl }
                    .getOrNull()
                    ?.takeIf { it.isNotBlank() }
                    ?.let { MediaUrl.resolve(it) ?: it }
                    .orEmpty()
                enterGame()
            }
            poller.fastMode = true
            poller.start { refreshRemote() }
        }
    }

    override fun onResume() {
        super.onResume()
        refreshHud()
    }

    /**
     * 横屏独立 task：结束前 REORDER_TO_FRONT 回 Chat，再清掉 pool task。
     * onDestroy 勿触 ::binding.isInitialized（拆 dex IllegalAccessError 会杀进程像重载）。
     */
    private fun exitPool() {
        // 先离房、后移除 task：反序会让请求随 Activity 一起被取消（对手一直等）。
        val steps = DualGameExitPlan.steps(online, gameId)
        val conversationId = intent.getStringExtra(EXTRA_CONVERSATION_ID).orEmpty()
        val peerId = intent.getStringExtra(EXTRA_PEER_ID).orEmpty()
        val peerName = intent.getStringExtra(EXTRA_PEER_NAME).orEmpty()
        val peerAvatar = intent.getStringExtra(EXTRA_PEER_AVATAR).orEmpty()
        val leaveGameId = gameId
        val leaveApi = api
        DualGameExit.scope.launch {
            if (steps.first() == DualGameExitPlan.Step.LEAVE) {
                runCatchingCancellable { DualGameSession.leave(leaveApi, MiniGameType.POOL, leaveGameId) }
            }
            withContext(Dispatchers.Main) {
                if (isFinishing || isDestroyed) return@withContext
                if (conversationId.isNotBlank()) {
                    val chat = Intent(this@PoolGameActivity, ChatActivity::class.java)
                        .putExtra(ChatActivity.EXTRA_CONVERSATION_ID, conversationId)
                        .putExtra(ChatActivity.EXTRA_PEER_ID, peerId)
                        .putExtra(ChatActivity.EXTRA_PEER_NAME, peerName)
                        .putExtra(ChatActivity.EXTRA_PEER_AVATAR, peerAvatar)
                        .addFlags(
                            Intent.FLAG_ACTIVITY_CLEAR_TOP or
                                Intent.FLAG_ACTIVITY_SINGLE_TOP or
                                Intent.FLAG_ACTIVITY_REORDER_TO_FRONT,
                        )
                    startActivity(chat)
                }
                finishAndRemoveTask()
            }
        }
    }

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        setIntent(intent)
        val nextId = intent.getStringExtra(EXTRA_GAME_ID).orEmpty()
        if (nextId.isBlank() || nextId == gameId) return
        poller.stop()
        onlineRepo?.release()
        gameId = nextId
        peerName = intent.getStringExtra(EXTRA_PEER_NAME).orEmpty().ifBlank { peerName }
        peerAvatar = intent.getStringExtra(EXTRA_PEER_AVATAR).orEmpty().ifBlank { peerAvatar }
        online = true
        remoteGame = null
        val gameView = binding.poolView
        val repo = OnlinePoolGameRepository(
            view = gameView,
            api = api,
            scope = lifecycleScope,
            onRemoteGame = { g -> runOnUiThread { applyRemote(g) } },
            onError = { e ->
                runOnUiThread {
                    UgbTip.show(binding.root, ApiErrorMapper.message(e))
                    if (DualGameSession.isClosedApiError(e)) {
                        DualGameSession.onClosed(this@PoolGameActivity, MiniGameType.POOL, gameId)
                        exitPool()
                    }
                }
            },
        )
        repo.bindGameId(gameId)
        onlineRepo = repo
        gameRepository = repo
        gameRepository.setOnAimChanged { _ -> }
        gameRepository.setOnStateChanged { runOnUiThread { refreshHud() } }
        lifecycleScope.launch { enterGame() }
        poller.fastMode = true
        poller.start { refreshRemote() }
    }

    override fun onDestroy() {
        poller.stop()
        onlineRepo?.release()
        // 勿用 ::binding.isInitialized：BaseActivity.binding private set 会在拆 dex 时
        // 触发 IllegalAccessError，整进程被杀 → 退出台球像 App 重载。
        runCatching {
            binding.root.removeCallbacks(foulRefresh)
            if (::gameRepository.isInitialized) {
                gameRepository.setOnStateChanged(null)
                gameRepository.setOnAimChanged(null)
            }
        }
        super.onDestroy()
    }

    private suspend fun enterGame() {
        runCatching { api.acceptPool(gameId) }
            .onSuccess { applyRemote(it.data) }
            .onFailure {
                runCatching { api.poolGame(gameId) }
                    .onSuccess { applyRemote(it.data) }
                    .onFailure { e ->
                        UgbTip.show(binding.root, ApiErrorMapper.message(e))
                        if (DualGameSession.isClosedApiError(e)) {
                            DualGameSession.noteClosed(this, MiniGameType.POOL, gameId)
                        }
                        exitPool()
                    }
            }
    }

    private suspend fun refreshRemote() {
        runCatching { api.poolGame(gameId) }
            .onSuccess { applyRemote(it.data) }
            .onFailure { e ->
                if (DualGameSession.isClosedApiError(e)) {
                    DualGameSession.noteClosed(this, MiniGameType.POOL, gameId)
                    UgbTip.show(binding.root, ApiErrorMapper.message(e))
                    exitPool()
                }
            }
    }

    private fun applyRemote(g: PoolGame) {
        if (DualGameSession.isClosedSession(g.status)) {
            poller.stop()
            DualGameSession.onClosed(this, MiniGameType.POOL, gameId)
            UgbTip.show(
                binding.root,
                if (g.status == "ABANDONED") R.string.dual_game_session_abandoned
                else R.string.dual_game_session_expired,
            )
            exitPool()
            return
        }
        if (DualGameSession.isEndedSession(g.status)) {
            DualGameSession.noteEnded(this, MiniGameType.POOL, gameId)
        }
        onlineRepo?.applyRemote(g)
        bindRemoteMeta(g)
        refreshHud()
    }

    private fun bindRemoteMeta(g: PoolGame) {
        remoteGame = g
        gameId = g.id.ifBlank { gameId }
        mySeat = g.mySeat.coerceIn(PLAYER_A, PLAYER_B)
        poller.myTurn = g.status == "PLAYING" && g.canShoot
        val ended = dualGameEnded(g.status)
        setControlsEnabled(g.canShoot && g.status == "PLAYING" && !ended)
        if (ended) {
            binding.resetButton.visibility = View.INVISIBLE
        } else {
            binding.resetButton.visibility = View.VISIBLE
        }
    }

    private fun setControlsEnabled(enabled: Boolean) {
        binding.powerCue.isEnabled = enabled
        binding.aimRoller.isEnabled = enabled
        binding.spinButton.isEnabled = enabled
    }

    private fun showRules() {
        UgbDialog.Builder(this)
            .setTitle(R.string.pool_rules_title)
            .setMessage(R.string.pool_rules_body)
            .setPositiveButton(R.string.pool_rules_ok, null)
            .show()
    }

    private fun confirmResign() {
        UgbDialog.Builder(this)
            .setTitle(R.string.dual_game_resign)
            .setMessage(R.string.dual_game_resign_confirm)
            .setNegativeButton(R.string.common_cancel, null)
            .setPositiveButton(R.string.dual_game_resign) {
                lifecycleScope.launch {
                    runCatchingCancellable {
                        api.poolResign(gameId, revision = remoteGame?.updatedAt?.takeIf { it.isNotBlank() })
                    }.onSuccess { applyRemote(it.data) }
                        .onFailure { UgbTip.show(binding.root, ApiErrorMapper.message(it)) }
                }
            }
            .show()
    }

    private fun rematch() {
        lifecycleScope.launch {
            runCatchingCancellable {
                api.poolRematch(gameId, revision = remoteGame?.updatedAt?.takeIf { it.isNotBlank() })
            }.onSuccess { applyRemote(it.data) }
                .onFailure { UgbTip.show(binding.root, ApiErrorMapper.message(it)) }
        }
    }

    private fun showSpinPad() {
        if (online && remoteGame?.canShoot != true) return
        val pad = SpinPadView(this)
        val spin = gameRepository.spin()
        pad.setInitialSpin(spin[0], spin[1])
        pad.onSpinChanged = { touchX, touchY, cx, cy, r ->
            gameRepository.setSpinFromDisc(touchX, touchY, cx, cy, r)
            syncSpinUi()
        }
        pad.onSpinReset = {
            gameRepository.clearSpin()
            syncSpinUi()
        }

        val hint = TextView(this).apply {
            text = getString(R.string.pool_spin_hint)
            setTextColor(0xFF9A8C70.toInt())
            textSize = 12f
            gravity = Gravity.CENTER
            setPadding(0, dp(10), 0, 0)
        }
        val container = LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            gravity = Gravity.CENTER_HORIZONTAL
            setPadding(dp(14), dp(14), dp(14), dp(10))
            background = GradientDrawable().apply {
                cornerRadius = dp(20).toFloat()
                setColor(0xF21A140D.toInt())
                setStroke(dp(1), 0xFF4A3D28.toInt())
            }
            addView(pad, LinearLayout.LayoutParams(dp(248), dp(248)))
            addView(
                hint,
                LinearLayout.LayoutParams(
                    ViewGroup.LayoutParams.MATCH_PARENT,
                    ViewGroup.LayoutParams.WRAP_CONTENT,
                ),
            )
        }

        val dialog = Dialog(this, android.R.style.Theme_Translucent_NoTitleBar)
        dialog.setContentView(container)
        dialog.setCanceledOnTouchOutside(true)
        dialog.window?.apply {
            setBackgroundDrawable(ColorDrawable(Color.TRANSPARENT))
            addFlags(WindowManager.LayoutParams.FLAG_DIM_BEHIND)
            setDimAmount(0.45f)
            setGravity(Gravity.CENTER)
            setLayout(dp(276), ViewGroup.LayoutParams.WRAP_CONTENT)
        }
        dialog.show()
    }

    private fun dp(value: Int): Int = (value * resources.displayMetrics.density).roundToInt()

    private fun syncSpinUi() {
        val spin = gameRepository.spin()
        binding.spinButton.setSpin(spin[0], spin[1])
    }

    private fun refreshHud() {
        syncSpinUi()
        val state = gameRepository.snapshot()
        val finished = state.finished || (online && dualGameEnded(remoteGame?.status.orEmpty()))

        binding.panelA.setBackgroundResource(panelBackground(state, PLAYER_A, finished))
        binding.panelB.setBackgroundResource(panelBackground(state, PLAYER_B, finished))

        val infoA = playerInfo(PLAYER_A, state.groupA)
        val infoB = playerInfo(PLAYER_B, state.groupB)
        bindPlayer(
            avatar = binding.avatarA,
            nickname = binding.nameA,
            groupIcon = binding.groupIconA,
            groupText = binding.groupA,
            tag = binding.tagA,
            info = infoA,
            showTag = !finished && state.ballInHand && state.current == PLAYER_A,
        )
        bindPlayer(
            avatar = binding.avatarB,
            nickname = binding.nameB,
            groupIcon = binding.groupIconB,
            groupText = binding.groupB,
            tag = binding.tagB,
            info = infoB,
            showTag = !finished && state.ballInHand && state.current == PLAYER_B,
        )
        binding.trayA.setBalls(state.numbersA, state.pottedA)
        binding.trayB.setBalls(state.numbersB, state.pottedB)

        val currentName = playerName(state.current)
        binding.turnArrow.text = getString(
            if (state.current == PLAYER_A) R.string.pool_turn_arrow_left
            else R.string.pool_turn_arrow_right
        )
        binding.gameMsg.text = when {
            online && remoteGame?.status == "WAITING" -> getString(R.string.dual_game_waiting_peer)
            finished && online -> dualOutcomeText(
                this,
                remoteGame?.status.orEmpty(),
                remoteGame?.winnerUserId,
                session.userId,
                R.string.dual_game_you_win,
                R.string.dual_game_you_lose,
                R.string.dual_game_draw,
            )
            finished -> ""
            state.ballInHand -> getString(R.string.pool_ball_in_hand, currentName)
            state.foulActive -> getString(R.string.pool_foul_msg, playerName(state.foulPlayer))
            state.isBreak -> getString(R.string.pool_break_ready)
            else -> getString(R.string.pool_turn_msg, currentName)
        }

        if (finished) {
            binding.bannerText.isVisible = true
            binding.bannerText.text = when {
                online -> dualOutcomeText(
                    this,
                    remoteGame?.status.orEmpty(),
                    remoteGame?.winnerUserId,
                    session.userId,
                    R.string.dual_game_you_win,
                    R.string.dual_game_you_lose,
                    R.string.dual_game_draw,
                )
                state.winner == PLAYER_A || state.winner == PLAYER_B ->
                    getString(R.string.pool_winner, playerName(state.winner))
                else -> getString(R.string.pool_game_over)
            }.let { base ->
                if (state.endReason.isNotBlank()) getString(R.string.pool_end_reason, base, state.endReason) else base
            }
        } else {
            binding.bannerText.isVisible = false
        }

        if (state.foulActive && !finished) {
            binding.root.removeCallbacks(foulRefresh)
            binding.root.postDelayed(foulRefresh, FOUL_HINT_MS)
        }
    }

    private val foulRefresh = Runnable { refreshHud() }

    private fun playerInfo(seat: Int, group: BallGroup?): PlayerInfo {
        if (!online) return PlayerInfoMock.forPlayer(seat, group)
        val iAmHost = mySeat == PLAYER_A
        return if (seat == PLAYER_A) {
            PlayerInfo(
                avatarUrl = if (iAmHost) myAvatar else peerAvatar,
                nickname = if (iAmHost) myName else peerName,
                ballGroup = group,
            )
        } else {
            PlayerInfo(
                avatarUrl = if (iAmHost) peerAvatar else myAvatar,
                nickname = if (iAmHost) peerName else myName,
                ballGroup = group,
            )
        }
    }

    private fun panelBackground(state: PoolGameUiState, player: Int, finished: Boolean): Int {
        val foul = state.foulActive && state.foulPlayer == player
        return when {
            foul -> R.drawable.bg_pool_panel_foul
            !finished && state.current == player -> R.drawable.bg_pool_panel_active
            else -> R.drawable.bg_pool_panel
        }
    }

    private fun bindPlayer(
        avatar: ImageView,
        nickname: TextView,
        groupIcon: ImageView,
        groupText: TextView,
        tag: TextView,
        info: PlayerInfo,
        showTag: Boolean,
    ) {
        val resolved = info.avatarUrl?.takeIf { it.isNotBlank() }?.let { MediaUrl.resolve(it) ?: it }
        if (resolved.isNullOrBlank()) {
            avatar.setImageResource(R.drawable.ic_pool_avatar_placeholder)
        } else {
            avatar.load(resolved) {
                transformations(CircleCropTransformation())
                placeholder(R.drawable.ic_pool_avatar_placeholder)
                error(R.drawable.ic_pool_avatar_placeholder)
                fallback(R.drawable.ic_pool_avatar_placeholder)
            }
        }
        nickname.text = info.nickname
        groupIcon.setImageResource(
            when (info.ballGroup) {
                BallGroup.SOLID -> R.drawable.ic_pool_group_solid
                BallGroup.STRIPE -> R.drawable.ic_pool_group_stripe
                null -> R.drawable.ic_pool_group_undecided
            }
        )
        groupText.text = groupLabel(info.ballGroup)
        tag.isVisible = showTag
    }

    private fun groupLabel(group: BallGroup?): String = when (group) {
        BallGroup.SOLID -> getString(R.string.pool_group_solid)
        BallGroup.STRIPE -> getString(R.string.pool_group_stripe)
        null -> getString(R.string.pool_group_undecided)
    }

    private fun playerName(player: Int): String {
        if (online) {
            val info = playerInfo(player, null)
            return info.nickname
        }
        return getString(if (player == PLAYER_A) R.string.pool_player_a else R.string.pool_player_b)
    }

    companion object {
        private const val FOUL_HINT_MS = 1600L

        const val EXTRA_GAME_ID = "game_id"
        const val EXTRA_CONVERSATION_ID = "conversation_id"
        const val EXTRA_PEER_ID = "peer_id"
        const val EXTRA_PEER_NAME = "peer_name"
        const val EXTRA_PEER_AVATAR = "peer_avatar"

        fun intent(context: Context): Intent = Intent(context, PoolGameActivity::class.java)

        fun intent(
            context: Context,
            gameId: String,
            conversationId: String,
            peerId: String,
            peerName: String,
            peerAvatar: String,
        ): Intent = Intent(context, PoolGameActivity::class.java)
            .putExtra(EXTRA_GAME_ID, gameId)
            .putExtra(EXTRA_CONVERSATION_ID, conversationId)
            .putExtra(EXTRA_PEER_ID, peerId)
            .putExtra(EXTRA_PEER_NAME, peerName)
            .putExtra(EXTRA_PEER_AVATAR, peerAvatar)
    }
}
