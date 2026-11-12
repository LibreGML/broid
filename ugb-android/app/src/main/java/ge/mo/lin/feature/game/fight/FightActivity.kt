package ge.mo.lin.feature.game.fight

import android.content.Context
import android.content.Intent
import android.content.pm.ActivityInfo
import android.os.Bundle
import android.os.SystemClock
import android.view.LayoutInflater
import android.view.View
import android.view.WindowManager
import androidx.core.view.WindowCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.WindowInsetsControllerCompat
import androidx.core.view.isVisible
import androidx.lifecycle.lifecycleScope
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.FightGame
import ge.mo.lin.common.network.FightThrowRequest
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.databinding.ActivityFightBinding
import ge.mo.lin.feature.game.dual.DualGamePoller
import ge.mo.lin.feature.game.dual.DualGameSession
import ge.mo.lin.feature.game.dual.MiniGameType
import ge.mo.lin.feature.game.dual.dualGameEnded
import ge.mo.lin.feature.game.dual.dualOutcomeText
import ge.mo.lin.ui.common.UgbDialog
import kotlinx.coroutines.launch
import java.time.Instant
import java.time.format.DateTimeParseException

/** 横屏标枪对决：后拉调力 · 松手投掷；服务端权威弹道结算。 */
class FightActivity : BaseActivity<ActivityFightBinding>() {
    override val fitsSystemWindowInsets = false
    override val edgeToEdgeLightBars = false

    private val api = NetworkModule.api
    private val session = NetworkModule.sessions
    private val poller = DualGamePoller(lifecycleScope, opponentIntervalMs = 420L)
    private var gameId = ""
    private var peerName = "对手"
    private var game: FightGame? = null
    private var throwing = false
    private var lastThrowAt = 0L

    override fun inflateBinding(inflater: LayoutInflater) = ActivityFightBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        requestedOrientation = ActivityInfo.SCREEN_ORIENTATION_SENSOR_LANDSCAPE
        super.onCreate(savedInstanceState)
        window.addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON)
        WindowCompat.setDecorFitsSystemWindows(window, false)
        WindowInsetsControllerCompat(window, binding.root).apply {
            hide(WindowInsetsCompat.Type.systemBars())
            systemBarsBehavior = WindowInsetsControllerCompat.BEHAVIOR_SHOW_TRANSIENT_BARS_BY_SWIPE
        }

        gameId = intent.getStringExtra(EXTRA_GAME_ID).orEmpty()
        peerName = intent.getStringExtra(EXTRA_PEER_NAME).orEmpty().ifBlank { "对手" }
        // 标枪已下线：任何入口进页只提示并退出，不再拉对局。
        UgbTip.show(binding.root, R.string.chat_game_fight_removed)
        finish()
    }

    override fun onDestroy() {
        poller.stop()
        super.onDestroy()
    }

    /**
     * 实时对决：双方随时可投，对方每次出手都会刷新 updatedAt，
     * 所以投掷不带 X-Game-Revision（带了几乎必然 409「对局已更新」）；并发由服务端行锁 + 个人装填保证。
     */
    private fun submitThrow(angleDeg: Double, power: Double) {
        val g = game ?: return
        if (g.status != "PLAYING" || !g.schemaOk || !g.canThrow) {
            UgbTip.show(binding.root, R.string.fight_locked_or_waiting)
            return
        }
        val now = SystemClock.elapsedRealtime()
        if (throwing || now - lastThrowAt < RELOAD_MS) {
            UgbTip.show(binding.root, R.string.fight_reloading)
            return
        }
        throwing = true
        lastThrowAt = now
        poller.acting = true
        lifecycleScope.launch {
            runCatching { api.fightThrow(gameId, FightThrowRequest(angleDeg = angleDeg, power = power)) }
                .onSuccess { applyGame(it.data) }
                .onFailure { UgbTip.show(binding.root, ApiErrorMapper.message(it)) }
            throwing = false
            poller.acting = false
        }
    }

    private suspend fun enterGame() {
        runCatching { api.acceptFight(gameId) }
            .onSuccess { applyGame(it.data) }
            .onFailure {
                runCatching { api.fightGame(gameId) }
                    .onSuccess { applyGame(it.data) }
                    .onFailure { UgbTip.show(binding.root, ApiErrorMapper.message(it)) }
            }
    }

    private suspend fun refresh() {
        runCatching { api.fightGame(gameId) }
            .onSuccess { applyGame(it.data) }
    }

    private fun leaveAndFinish() {
        lifecycleScope.launch {
            DualGameSession.leave(api, MiniGameType.FIGHT, gameId)
            finish()
        }
    }

    private fun applyGame(g: FightGame) {
        game = g
        gameId = g.id
        if (DualGameSession.isClosedSession(g.status)) {
            poller.stop()
            UgbTip.show(
                binding.root,
                if (g.status == "ABANDONED") R.string.dual_game_session_abandoned
                else R.string.dual_game_session_expired,
            )
            finish()
            return
        }
        val me = session.userId
        val iAmHost = g.hostUserId == me
        val myHp = if (iAmHost) g.hostHp else g.guestHp
        val peerHp = if (iAmHost) g.guestHp else g.hostHp
        // Realtime: canThrow stays true for both while PLAYING — no turn / volley lock.
        val canThrow = g.status == "PLAYING" && g.schemaOk && g.canThrow
        poller.myTurn = canThrow
        val ended = dualGameEnded(g.status)
        val status = when {
            !g.schemaOk && g.status == "PLAYING" -> getString(R.string.fight_legacy_rematch)
            g.status == "WAITING" -> getString(R.string.fight_waiting_practice)
            g.status == "PLAYING" -> getString(R.string.fight_pick_move_arena)
            else -> dualOutcomeText(
                this, g.status, g.winnerUserId, me,
                R.string.dual_game_you_win, R.string.dual_game_you_lose, R.string.dual_game_draw,
            )
        }
        val matchSec = remainSeconds(g.matchDeadline)
        val throws = listOfNotNull(g.lastHostThrow, g.lastGuestThrow, g.lastThrow).distinctBy {
            "${it.throwerUserId}|${it.thrownAt}"
        }
        // Apply newest first so the latest flight wins the active path; older peer throw still flashes HP.
        throws.sortedBy { it.thrownAt }.forEach { lt ->
            val path = lt.path.map { it.x.toFloat() to it.y.toFloat() }
            val throwerIsMe = lt.throwerUserId == me
            val throwKey = "${lt.throwerUserId}|${lt.thrownAt}|${lt.damage}|${lt.hitZone}"
            binding.arenaView.bindMatch(
                myHp = myHp,
                peerHp = peerHp,
                round = g.round,
                status = status,
                myName = getString(R.string.fight_fighter_me),
                peerName = peerName,
                canAim = canThrow,
                ended = ended,
                iAmHost = iAmHost,
                phase = g.phase.ifBlank { "AIMING" },
                aimRemainSec = -1,
                matchRemainSec = matchSec,
                lastThrowKey = throwKey,
                pathWorld = path,
                flightMs = lt.flightMs,
                damage = lt.damage,
                throwerIsMe = throwerIsMe,
                hitZone = lt.hitZone,
            )
        }
        if (throws.isEmpty()) {
            binding.arenaView.bindMatch(
                myHp = myHp,
                peerHp = peerHp,
                round = g.round,
                status = status,
                myName = getString(R.string.fight_fighter_me),
                peerName = peerName,
                canAim = canThrow,
                ended = ended,
                iAmHost = iAmHost,
                phase = g.phase.ifBlank { "AIMING" },
                aimRemainSec = -1,
                matchRemainSec = matchSec,
                lastThrowKey = "",
                pathWorld = emptyList(),
                flightMs = 900L,
                damage = 0,
                throwerIsMe = false,
                hitZone = "",
            )
        }
        val canRematch = g.status == "FINISHED" || g.status == "DRAW" || (!g.schemaOk && g.status == "PLAYING")
        binding.rematchButton.isVisible = canRematch
        binding.resignButton.visibility = if (ended) View.INVISIBLE else View.VISIBLE
    }

    private fun remainSeconds(iso: String): Int {
        if (iso.isBlank()) return -1
        return try {
            val deadline = Instant.parse(iso)
            val sec = ((deadline.toEpochMilli() - System.currentTimeMillis()) / 1000L).toInt()
            sec.coerceAtLeast(0)
        } catch (_: DateTimeParseException) {
            -1
        }
    }

    private fun confirmResign() {
        UgbDialog.Builder(this)
            .setTitle(R.string.dual_game_resign)
            .setMessage(R.string.dual_game_resign_confirm)
            .setNegativeButton(R.string.common_cancel, null)
            .setPositiveButton(R.string.dual_game_resign) {
                lifecycleScope.launch {
                    runCatching { api.fightResign(gameId, revision = game?.updatedAt?.takeIf { it.isNotBlank() }) }
                        .onSuccess { applyGame(it.data) }
                        .onFailure { UgbTip.show(binding.root, ApiErrorMapper.message(it)) }
                }
            }
            .show()
    }

    private fun rematch() {
        lifecycleScope.launch {
            runCatching { api.fightRematch(gameId, revision = game?.updatedAt?.takeIf { it.isNotBlank() }) }
                .onSuccess { applyGame(it.data) }
                .onFailure { UgbTip.show(binding.root, ApiErrorMapper.message(it)) }
        }
    }

    companion object {
        /** 与服务端 throwReload（450ms）一致。 */
        private const val RELOAD_MS = 450L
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
        ): Intent = Intent(context, FightActivity::class.java)
            .putExtra(EXTRA_GAME_ID, gameId)
            .putExtra(EXTRA_CONVERSATION_ID, conversationId)
            .putExtra(EXTRA_PEER_ID, peerId)
            .putExtra(EXTRA_PEER_NAME, peerName)
            .putExtra(EXTRA_PEER_AVATAR, peerAvatar)
    }
}
