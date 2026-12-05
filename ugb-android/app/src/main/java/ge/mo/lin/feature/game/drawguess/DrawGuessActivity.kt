package ge.mo.lin.feature.game.drawguess

import ge.mo.lin.common.util.runCatchingCancellable
import android.app.Dialog
import android.content.Context
import android.content.Intent
import android.graphics.Color
import android.graphics.Outline
import android.graphics.drawable.ColorDrawable
import android.graphics.drawable.GradientDrawable
import android.os.Bundle
import android.os.SystemClock
import android.view.Gravity
import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import android.view.ViewOutlineProvider
import android.view.Window
import android.view.inputmethod.EditorInfo
import android.view.inputmethod.InputMethodManager
import android.widget.TextView
import androidx.core.content.ContextCompat
import androidx.core.view.isVisible
import androidx.lifecycle.lifecycleScope
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.DrawGuessGame
import ge.mo.lin.common.network.DrawGuessGuessRequest
import ge.mo.lin.common.network.DrawGuessJudgeRequest
import ge.mo.lin.common.network.DrawGuessStroke
import ge.mo.lin.common.network.DrawGuessStrokesRequest
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.databinding.ActivityDrawguessBinding
import ge.mo.lin.feature.game.dual.DualGamePoller
import ge.mo.lin.feature.game.dual.DualGameSession
import ge.mo.lin.feature.game.dual.MiniGameType
import ge.mo.lin.feature.game.dual.applyDualGameInsets
import ge.mo.lin.feature.game.dual.dualGameEnded
import ge.mo.lin.feature.game.dual.dualOutcomeText
import ge.mo.lin.ui.common.UgbDialog
import kotlinx.coroutines.Job
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.delay
import kotlinx.coroutines.isActive
import kotlinx.coroutines.launch

class DrawGuessActivity : BaseActivity<ActivityDrawguessBinding>(), SketchCanvasView.Listener {
    override val fitsSystemWindowInsets = false
    override val edgeToEdgeLightBars = true

    private val api = NetworkModule.api
    private val session = NetworkModule.sessions
    private val poller = DualGamePoller(lifecycleScope, opponentIntervalMs = 400L)
    private var gameId = ""
    private var peerName = "对方"
    private var game: DrawGuessGame? = null
    private var afterSeq = 0
    private var lastRound = 0
    private var lastCanvasEpoch = -1
    private var selectedPaletteIndex = 0
    private var actionGateUntil = 0L
    private val strokeQueue = Channel<DrawGuessStroke>(Channel.UNLIMITED)
    private var strokeWorker: Job? = null

    /** 已入队 / 已上传完的笔画数；队列空不代表最后一笔已经到服务端。 */
    private val uploadTracker = DrawGuessUploadTracker()
    private var clockJob: Job? = null
    private var localSecondsLeft = 0

    override fun inflateBinding(inflater: LayoutInflater) = ActivityDrawguessBinding.inflate(inflater)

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
        roundCanvasCorners()
        binding.backButton.setOnClickListener { leaveAndFinish() }
        onBackPressedDispatcher.addCallback(
            this,
            object : androidx.activity.OnBackPressedCallback(true) {
                override fun handleOnBackPressed() = leaveAndFinish()
            },
        )
        binding.resignButton.setOnClickListener { confirmResign() }
        binding.rematchButton.setOnClickListener { rematch() }
        binding.canvasView.listener = this
        binding.clearButton.setOnClickListener { clearCanvas() }
        binding.confirmDrawButton.setOnClickListener { confirmDraw() }
        binding.guessButton.setOnClickListener { submitGuess() }
        binding.judgeRightButton.setOnClickListener { judge(true) }
        binding.judgeWrongButton.setOnClickListener { judge(false) }
        setupPalette()
        binding.guessInput.setOnEditorActionListener { _, actionId, _ ->
            if (actionId == EditorInfo.IME_ACTION_DONE) {
                submitGuess()
                true
            } else {
                false
            }
        }
        startStrokeWorker()
        lifecycleScope.launch { enterGame() }
        poller.start { refresh() }
    }

    override fun onDestroy() {
        poller.stop()
        strokeWorker?.cancel()
        clockJob?.cancel()
        strokeQueue.close()
        super.onDestroy()
    }

    private fun roundCanvasCorners() {
        val radius = 24f * resources.displayMetrics.density
        binding.canvasFrame.outlineProvider = object : ViewOutlineProvider() {
            override fun getOutline(view: View, outline: Outline) {
                outline.setRoundRect(0, 0, view.width, view.height, radius)
            }
        }
        binding.canvasFrame.clipToOutline = true
    }

    private fun startStrokeWorker() {
        strokeWorker?.cancel()
        uploadTracker.reset()
        strokeWorker = lifecycleScope.launch {
            for (stroke in strokeQueue) {
                if (!isActive) break
                try {
                    val actionRound = game?.round ?: continue
                    poller.acting = true
                    val result = runCatchingCancellable {
                        api.drawGuessStrokes(gameId, DrawGuessStrokesRequest(listOf(stroke)), round = actionRound)
                    }
                    result.onSuccess {
                        afterSeq = maxOf(afterSeq, stroke.seq)
                        // Keep local stroke; merge any accepted echo without wiping canvas.
                        applyGame(it.data, fromPoll = true)
                    }.onFailure {
                        // Never drop local ink blindly — resync from server so both sides match.
                        UgbTip.show(binding.root, ApiErrorMapper.message(it))
                        runCatching { api.drawGuessGame(gameId, 0) }
                            .onSuccess { envelope ->
                                binding.canvasView.replaceAll(envelope.data.strokes)
                                afterSeq = envelope.data.strokes.maxOfOrNull { s -> s.seq } ?: 0
                                lastCanvasEpoch = envelope.data.canvasEpoch
                                applyGame(envelope.data, fromPoll = false, hydrateCanvas = true)
                            }
                    }
                    poller.acting = false
                } finally {
                    // 成功、失败、跳过轮次都算这一笔不再「在路上」。
                    uploadTracker.onCompleted()
                }
            }
        }
    }

    private fun gated(): Boolean {
        if (SystemClock.elapsedRealtime() < actionGateUntil || poller.acting) {
            UgbTip.show(binding.root, R.string.drawguess_busy)
            return true
        }
        return false
    }

    private fun armGate(ms: Long = 650L) {
        actionGateUntil = SystemClock.elapsedRealtime() + ms
    }

    override fun onStrokeFinished(stroke: DrawGuessStroke) {
        if (game?.phase != "DRAWING" && game?.status == "PLAYING") {
            binding.canvasView.removeStroke(stroke.seq)
            return
        }
        if (strokeQueue.trySend(stroke).isSuccess) uploadTracker.onEnqueued()
    }

    private fun clearCanvas() {
        if (gated()) return
        val actionRound = game?.round ?: return
        armGate()
        poller.acting = true
        lifecycleScope.launch {
            runCatching { api.drawGuessClear(gameId, round = actionRound) }
                .onSuccess {
                    binding.canvasView.resetCanvas()
                    afterSeq = 0
                    lastCanvasEpoch = it.data.canvasEpoch
                    applyGame(it.data, fromPoll = false)
                }
                .onFailure { UgbTip.show(binding.root, ApiErrorMapper.message(it)) }
            poller.acting = false
        }
    }

    private fun confirmDraw() {
        if (gated()) return
        if ((game?.strokes?.size ?: 0) == 0 && afterSeq == 0) {
            // Local canvas may have strokes not yet echoed in game.strokes.
            // Server still validates; tip early if clearly empty.
        }
        val actionRound = game?.round ?: return
        armGate()
        poller.acting = true
        setActionEnabled(false)
        lifecycleScope.launch {
            // Flush pending stroke uploads before confirm：只看队列空会漏掉最后一条正在上传的笔画。
            val deadline = SystemClock.elapsedRealtime() + 5_000L
            while ((!strokeQueue.isEmpty || !uploadTracker.idle) && SystemClock.elapsedRealtime() < deadline) {
                delay(40)
            }
            delay(80)
            runCatching { api.drawGuessConfirm(gameId, round = actionRound) }
                .onSuccess { applyGame(it.data, fromPoll = false) }
                .onFailure {
                    val msg = ApiErrorMapper.message(it)
                    UgbTip.show(
                        binding.root,
                        if (msg.contains("画")) msg else getString(R.string.drawguess_need_stroke),
                    )
                }
            poller.acting = false
            setActionEnabled(true)
        }
    }

    private fun submitGuess() {
        if (gated()) return
        val text = binding.guessInput.text?.toString().orEmpty().trim()
        if (text.isBlank()) return
        val actionRound = game?.round ?: return
        armGate()
        poller.acting = true
        setActionEnabled(false)
        hideKeyboard()
        lifecycleScope.launch {
            runCatching { api.drawGuessGuess(gameId, DrawGuessGuessRequest(text), round = actionRound) }
                .onSuccess {
                    binding.guessInput.text?.clear()
                    applyGame(it.data, fromPoll = false)
                }
                .onFailure { UgbTip.show(binding.root, ApiErrorMapper.message(it)) }
            poller.acting = false
            setActionEnabled(true)
        }
    }

    private fun judge(correct: Boolean) {
        if (gated()) return
        val actionRound = game?.round ?: return
        armGate()
        poller.acting = true
        setActionEnabled(false)
        lifecycleScope.launch {
            runCatchingCancellable {
                api.drawGuessJudge(gameId, DrawGuessJudgeRequest(correct), round = actionRound)
            }
                .onSuccess { applyGame(it.data, fromPoll = false) }
                .onFailure { UgbTip.show(binding.root, ApiErrorMapper.message(it)) }
            poller.acting = false
            setActionEnabled(true)
        }
    }

    private fun setActionEnabled(enabled: Boolean) {
        binding.confirmDrawButton.isEnabled = enabled
        binding.clearButton.isEnabled = enabled
        binding.guessButton.isEnabled = enabled
        binding.judgeRightButton.isEnabled = enabled
        binding.judgeWrongButton.isEnabled = enabled
        binding.rematchButton.isEnabled = enabled
        binding.resignButton.isEnabled = enabled
        val alpha = if (enabled) 1f else 0.55f
        binding.confirmDrawButton.alpha = alpha
        binding.guessButton.alpha = alpha
        binding.judgeRightButton.alpha = alpha
        binding.judgeWrongButton.alpha = alpha
    }

    private fun hideKeyboard() {
        val imm = getSystemService(INPUT_METHOD_SERVICE) as? InputMethodManager
        imm?.hideSoftInputFromWindow(binding.guessInput.windowToken, 0)
    }

    private suspend fun enterGame() {
        runCatching { api.acceptDrawGuess(gameId) }
            .onSuccess { applyGame(it.data, fromPoll = false, hydrateCanvas = true) }
            .onFailure {
                runCatching { api.drawGuessGame(gameId, 0) }
                    .onSuccess { applyGame(it.data, fromPoll = false, hydrateCanvas = true) }
                    .onFailure { e ->
                        if (DualGameSession.isClosedApiError(e)) {
                            DualGameSession.onClosed(this@DrawGuessActivity, MiniGameType.DRAWGUESS, gameId)
                        }
                        UgbTip.show(binding.root, ApiErrorMapper.message(e))
                        finish()
                    }
            }
    }

    private suspend fun refresh() {
        runCatching { api.drawGuessGame(gameId, afterSeq) }
            .onSuccess { applyGame(it.data, fromPoll = true) }
            .onFailure { e ->
                if (DualGameSession.isClosedApiError(e)) {
                    poller.stop()
                    DualGameSession.onClosed(this@DrawGuessActivity, MiniGameType.DRAWGUESS, gameId)
                    UgbTip.show(binding.root, ApiErrorMapper.message(e))
                    finish()
                }
            }
    }

    private fun leaveAndFinish() {
        lifecycleScope.launch {
            DualGameSession.leave(api, MiniGameType.DRAWGUESS, gameId)
            finish()
        }
    }

    private fun applyGame(g: DrawGuessGame, fromPoll: Boolean, hydrateCanvas: Boolean = false) {
        if (isFinishing || isDestroyed) return
        game = g
        gameId = g.id
        if (DualGameSession.isClosedSession(g.status)) {
            poller.stop()
            strokeWorker?.cancel()
            clockJob?.cancel()
            DualGameSession.onClosed(this, MiniGameType.DRAWGUESS, gameId)
            UgbTip.show(
                binding.root,
                if (g.status == "ABANDONED") R.string.dual_game_session_abandoned
                else R.string.dual_game_session_expired,
            )
            finish()
            return
        }
        if (DualGameSession.isEndedSession(g.status)) {
            DualGameSession.noteEnded(this, MiniGameType.DRAWGUESS, gameId)
        }
        val me = session.userId
        val iAmDrawer = g.drawerUserId == me
        val phase = g.phase.ifBlank {
            when {
                g.status != "PLAYING" -> ""
                g.guessed -> ""
                else -> "DRAWING"
            }
        }

        if (g.round != lastRound) {
            if (lastRound > 0 && g.status == "PLAYING") {
                UgbTip.show(binding.root, getString(R.string.drawguess_round_next, g.round))
            }
            binding.canvasView.resetCanvas()
            afterSeq = 0
            lastRound = g.round
            lastCanvasEpoch = g.canvasEpoch
        } else if (g.canvasEpoch != lastCanvasEpoch && lastCanvasEpoch >= 0) {
            // Clear / new epoch: pull full stroke list so both sides stay identical.
            binding.canvasView.resetCanvas()
            afterSeq = 0
            lastCanvasEpoch = g.canvasEpoch
            if (!hydrateCanvas && g.strokes.isEmpty()) {
                lifecycleScope.launch {
                    runCatching { api.drawGuessGame(gameId, 0) }
                        .onSuccess { applyGame(it.data, fromPoll = false, hydrateCanvas = true) }
                }
            }
        } else if (lastCanvasEpoch < 0) {
            lastCanvasEpoch = g.canvasEpoch
        }

        when {
            hydrateCanvas -> {
                binding.canvasView.replaceAll(g.strokes)
                afterSeq = g.strokes.maxOfOrNull { it.seq } ?: 0
            }
            fromPoll && g.strokes.isNotEmpty() -> {
                binding.canvasView.appendRemote(g.strokes)
                afterSeq = g.strokes.maxOf { it.seq }.coerceAtLeast(afterSeq)
            }
            !fromPoll && g.strokes.isNotEmpty() && afterSeq == 0 -> {
                binding.canvasView.replaceAll(g.strokes)
                afterSeq = g.strokes.maxOf { it.seq }
            }
        }

        val drawing = g.status == "PLAYING" && phase == "DRAWING"
        val guessing = g.status == "PLAYING" && phase == "GUESSING"
        val judging = g.status == "PLAYING" && phase == "JUDGING"
        val ended = dualGameEnded(g.status)

        binding.canvasView.drawable = drawing && iAmDrawer
        binding.paletteScroll.isVisible = drawing && iAmDrawer
        binding.drawActions.isVisible = drawing && iAmDrawer
        binding.guessBar.isVisible = guessing && !iAmDrawer
        binding.judgeBar.isVisible = judging && iAmDrawer
        binding.waitHint.isVisible = g.status == "PLAYING" && !(
            (drawing && iAmDrawer) || (guessing && !iAmDrawer) || (judging && iAmDrawer)
            )
        binding.waitHint.text = when {
            drawing && !iAmDrawer -> getString(R.string.drawguess_wait_peer_draw)
            guessing && iAmDrawer -> getString(R.string.drawguess_wait_peer_guess)
            judging && !iAmDrawer -> getString(R.string.drawguess_wait_peer_judge)
            else -> ""
        }
        if (judging) {
            val pending = g.pendingGuess.ifBlank { "…" }
            binding.pendingGuessText.text = getString(R.string.drawguess_pending_guess, pending)
        }

        val remain = (g.maxGuessAttempts - g.guessAttempts).coerceAtLeast(0)
        binding.scoreText.text = if (g.status == "PLAYING" && (guessing || judging || drawing)) {
            if (guessing || judging) {
                getString(R.string.drawguess_score_attempts, g.hostScore, g.guestScore, remain)
            } else {
                getString(R.string.drawguess_score, g.hostScore, g.guestScore)
            }
        } else {
            getString(R.string.drawguess_score, g.hostScore, g.guestScore)
        }

        binding.statusText.text = when (g.status) {
            "WAITING" -> getString(R.string.dual_game_waiting_peer)
            "PLAYING" -> when (phase) {
                "DRAWING" -> if (iAmDrawer) {
                    getString(R.string.drawguess_draw_free, g.round)
                } else {
                    getString(R.string.drawguess_watch_draw, g.round, peerName)
                }
                "GUESSING" -> if (iAmDrawer) {
                    getString(R.string.drawguess_wait_guess, g.round)
                } else {
                    getString(R.string.drawguess_your_guess, g.round)
                }
                "JUDGING" -> if (iAmDrawer) {
                    getString(R.string.drawguess_judge_prompt, g.round)
                } else {
                    getString(R.string.drawguess_wait_judge, g.round, g.pendingGuess.ifBlank { "…" })
                }
                else -> getString(R.string.drawguess_score, g.hostScore, g.guestScore)
            }
            else -> dualOutcomeText(
                this, g.status, g.winnerUserId, me,
                R.string.dual_game_you_win, R.string.dual_game_you_lose, R.string.dual_game_draw,
            )
        }

        localSecondsLeft = g.secondsLeft
        updateDeadlineUi(g.status == "PLAYING" && phase.isNotBlank())
        restartClock(g.status == "PLAYING" && phase.isNotBlank())

        poller.myTurn = when {
            g.status != "PLAYING" -> true
            drawing && iAmDrawer -> true
            guessing && !iAmDrawer -> true
            judging && iAmDrawer -> true
            else -> false
        }
        poller.fastMode = drawing && !iAmDrawer

        binding.rematchButton.isVisible = g.status == "FINISHED" || g.status == "DRAW"
        binding.resignButton.visibility = if (ended) View.INVISIBLE else View.VISIBLE
        if (ended) {
            binding.paletteScroll.isVisible = false
            binding.drawActions.isVisible = false
            binding.guessBar.isVisible = false
            binding.judgeBar.isVisible = false
            binding.waitHint.isVisible = false
            binding.deadlineText.isVisible = false
            binding.canvasView.drawable = false
            clockJob?.cancel()
        }
    }

    private fun updateDeadlineUi(active: Boolean) {
        if (!active || localSecondsLeft <= 0) {
            binding.deadlineText.isVisible = false
            return
        }
        binding.deadlineText.isVisible = true
        binding.deadlineText.text = getString(R.string.drawguess_seconds_left, localSecondsLeft)
        binding.deadlineText.setTextColor(
            ContextCompat.getColor(
                this,
                if (localSecondsLeft <= 15) R.color.drawguess_deadline_urgent else R.color.drawguess_deadline,
            ),
        )
    }

    private fun restartClock(active: Boolean) {
        clockJob?.cancel()
        if (!active) return
        clockJob = lifecycleScope.launch {
            while (isActive) {
                delay(1000)
                if (localSecondsLeft > 0) localSecondsLeft--
                updateDeadlineUi(true)
                if (localSecondsLeft <= 0) break
            }
        }
    }

    private fun setupPalette() {
        val colors = intArrayOf(
            0xFF4338CA.toInt(), // indigo — matches page primary
            0xFFE11D48.toInt(),
            0xFF0D9488.toInt(),
            0xFFEA580C.toInt(),
            0xFF7C3AED.toInt(),
            0xFF1E1B4B.toInt(),
            0xFF0284C7.toInt(),
            0xFF78716C.toInt(),
        )
        val dm = resources.displayMetrics
        val selectedRing = ContextCompat.getColor(this, R.color.drawguess_ink)
        val idleRing = ContextCompat.getColor(this, R.color.drawguess_stroke)
        binding.paletteRow.removeAllViews()
        binding.canvasView.setInkColor(colors[0])
        colors.forEachIndexed { index, color ->
            val chip = View(this).apply {
                val size = (32 * dm.density).toInt()
                layoutParams = android.widget.LinearLayout.LayoutParams(size, size).also {
                    it.marginEnd = if (index == colors.lastIndex) 0 else (8 * dm.density).toInt()
                }
                background = GradientDrawable().apply {
                    shape = GradientDrawable.OVAL
                    setColor(color)
                    setStroke(
                        (2.5f * dm.density).toInt(),
                        if (index == selectedPaletteIndex) selectedRing else idleRing,
                    )
                }
                contentDescription = "color_$index"
                setOnClickListener {
                    selectedPaletteIndex = index
                    binding.canvasView.setInkColor(color)
                    for (i in 0 until binding.paletteRow.childCount) {
                        val child = binding.paletteRow.getChildAt(i)
                        val gd = child.background as? GradientDrawable
                        gd?.setStroke(
                            (2.5f * dm.density).toInt(),
                            if (i == index) selectedRing else idleRing,
                        )
                    }
                }
            }
            binding.paletteRow.addView(chip)
        }
    }

    private fun confirmResign() {
        if (gated()) return
        val dialog = Dialog(this)
        dialog.requestWindowFeature(Window.FEATURE_NO_TITLE)
        dialog.setContentView(R.layout.dialog_drawguess_confirm)
        dialog.setCancelable(true)
        dialog.window?.apply {
            setBackgroundDrawable(ColorDrawable(Color.TRANSPARENT))
            setLayout(UgbDialog.preferredWidthPx(this@DrawGuessActivity), ViewGroup.LayoutParams.WRAP_CONTENT)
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
                runCatching { api.drawGuessResign(gameId, revision = game?.updatedAt?.takeIf { it.isNotBlank() }) }
                    .onSuccess { applyGame(it.data, fromPoll = false) }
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
            setActionEnabled(false)
            runCatching { api.drawGuessRematch(gameId, revision = game?.updatedAt?.takeIf { it.isNotBlank() }) }
                .onSuccess {
                    binding.canvasView.resetCanvas()
                    afterSeq = 0
                    lastRound = 0
                    lastCanvasEpoch = -1
                    applyGame(it.data, fromPoll = false, hydrateCanvas = true)
                }
                .onFailure { UgbTip.show(binding.root, ApiErrorMapper.message(it)) }
            poller.acting = false
            setActionEnabled(true)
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
        ): Intent = Intent(context, DrawGuessActivity::class.java)
            .putExtra(EXTRA_GAME_ID, gameId)
            .putExtra(EXTRA_CONVERSATION_ID, conversationId)
            .putExtra(EXTRA_PEER_ID, peerId)
            .putExtra(EXTRA_PEER_NAME, peerName)
            .putExtra(EXTRA_PEER_AVATAR, peerAvatar)
    }
}
