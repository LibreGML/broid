package ge.mo.lin.feature.game.guandan

import android.content.Context
import android.content.Intent
import android.os.Bundle
import android.view.LayoutInflater
import android.view.View
import android.widget.LinearLayout
import android.widget.TextView
import androidx.core.view.isVisible
import androidx.lifecycle.lifecycleScope
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.GuandanGame
import ge.mo.lin.common.network.GuandanPlayRequest
import ge.mo.lin.common.network.GuandanSeat
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.databinding.ActivityGuandanTableBinding
import ge.mo.lin.feature.game.dual.DualGamePoller
import ge.mo.lin.feature.game.dual.applyDualGameInsets
import ge.mo.lin.ui.common.UgbDialog
import kotlinx.coroutines.launch

/**
 * 掼蛋四座牌桌（spec §2.1 / §7）：下=我，上=对家（队友），右=下家，左=上家。
 * 服务端权威：客户端只提交出牌意图；断线后重进只需 `GET guandan/{id}`。
 */
class GuandanTableActivity : BaseActivity<ActivityGuandanTableBinding>() {
    override val fitsSystemWindowInsets = false
    override val edgeToEdgeLightBars = false

    private val api = NetworkModule.api
    private val poller = DualGamePoller(lifecycleScope, intervalMs = 1500L, opponentIntervalMs = 900L)
    private var gameId = ""
    private var conversationId = ""
    private var peerId = ""
    private var game: GuandanGame? = null
    private val selected = linkedSetOf<String>()
    private var handSignature = ""

    override fun inflateBinding(inflater: LayoutInflater) = ActivityGuandanTableBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        gameId = intent.getStringExtra(EXTRA_GAME_ID).orEmpty()
        conversationId = intent.getStringExtra(EXTRA_CONVERSATION_ID).orEmpty()
        peerId = intent.getStringExtra(EXTRA_PEER_ID).orEmpty()
        if (gameId.isBlank()) {
            UgbTip.show(this, R.string.dual_game_invalid)
            finish()
            return
        }
        binding.root.applyDualGameInsets(binding.statusBarSpace, binding.bottomBar)
        binding.backButton.setOnClickListener { finish() }
        binding.resignButton.setOnClickListener { confirmResign() }
        binding.playButton.setOnClickListener { playSelected() }
        binding.passButton.setOnClickListener { passTurn() }
        binding.clearButton.setOnClickListener {
            selected.clear()
            syncSelection()
        }
        binding.readyButton.setOnClickListener { act { api.guandanReady(gameId).data } }
        binding.lobbyButton.setOnClickListener {
            startActivity(GuandanLobbyActivity.intent(this, conversationId, peerId))
            finish()
        }
        lifecycleScope.launch { runCatching { refresh() }.onFailure { UgbTip.show(binding.root, ApiErrorMapper.message(it)) } }
        poller.start { refresh() }
    }

    override fun onDestroy() {
        poller.stop()
        super.onDestroy()
    }

    private suspend fun refresh() {
        apply(api.guandanGame(gameId).data)
    }

    private fun act(block: suspend () -> GuandanGame) {
        if (poller.acting) return
        poller.acting = true
        lifecycleScope.launch {
            runCatching { block() }
                .onSuccess { apply(it) }
                .onFailure {
                    UgbTip.show(binding.root, ApiErrorMapper.message(it))
                    runCatching { refresh() }
                }
            poller.acting = false
        }
    }

    private fun revision(): String? = game?.updatedAt?.takeIf { it.isNotBlank() }

    private fun playSelected() {
        if (selected.isEmpty()) {
            UgbTip.show(binding.root, R.string.guandan_pick_cards)
            return
        }
        val ids = selected.toList()
        act {
            val next = api.guandanPlay(gameId, GuandanPlayRequest(ids), revision()).data
            selected.clear()
            next
        }
    }

    private fun passTurn() {
        act {
            val next = api.guandanPass(gameId, revision()).data
            selected.clear()
            next
        }
    }

    private fun confirmResign() {
        UgbDialog.Builder(this)
            .setTitle(R.string.dual_game_resign)
            .setMessage(R.string.guandan_resign_confirm)
            .setNegativeButton(R.string.common_cancel, null)
            .setPositiveButton(R.string.dual_game_resign) { act { api.guandanResign(gameId).data } }
            .show()
    }

    private fun apply(g: GuandanGame) {
        game = g
        val b = binding
        val playing = g.status == "PLAYING"
        poller.myTurn = playing && g.myTurn
        poller.fastMode = g.status == "SETTLING" || g.status == "READY"

        val mine = g.teamLevels.getOrElse(g.myTeam) { 2 }
        val theirs = g.teamLevels.getOrElse(1 - g.myTeam) { 2 }
        b.levelText.text = "第 ${g.round.coerceAtLeast(1)} 副 · 打 ${g.levelLabel} · 我方 ${GuandanText.level(mine)} | 对方 ${GuandanText.level(theirs)}"

        val seatAt = { offset: Int -> g.seats.firstOrNull { it.seat == (g.mySeat + offset) % 4 } }
        val trick = g.trick.orEmpty()
        val playOf = { seat: Int -> GuandanText.play(trick.getOrNull(seat), getString(R.string.guandan_pass_label)) }
        renderSeat(b.rightSeat, b.rightPlay, seatAt(1), g, "下家", playOf((g.mySeat + 1) % 4))
        renderSeat(b.topSeat, b.topPlay, seatAt(2), g, "队友", playOf((g.mySeat + 2) % 4))
        renderSeat(b.leftSeat, b.leftPlay, seatAt(3), g, "上家", playOf((g.mySeat + 3) % 4))
        b.myPlay.text = playOf(g.mySeat).let { if (it.isBlank()) "" else "我：${it.replace('\n', ' ')}" }

        b.centerText.text = centerLine(g)
        b.statusText.text = statusLine(g)

        renderHand(g)
        val ended = g.status == "FINISHED"
        b.actionRow.isVisible = playing
        b.playButton.isEnabled = g.myTurn
        b.playButton.alpha = if (g.myTurn) 1f else 0.5f
        b.passButton.isEnabled = g.canPass
        b.passButton.alpha = if (g.canPass) 1f else 0.5f
        val me = g.seats.firstOrNull { it.isMe }
        b.readyButton.isVisible = g.status == "READY" && me?.ready == false
        b.lobbyButton.isVisible = ended
        b.resignButton.visibility = if (ended) View.INVISIBLE else View.VISIBLE
    }

    private fun renderSeat(seatView: TextView, playView: TextView, seat: GuandanSeat?, g: GuandanGame, role: String, play: String) {
        if (seat == null) {
            seatView.text = role
            playView.text = ""
            return
        }
        val name = seat.nickname.ifBlank { "玩家" }
        val extra = when {
            g.status == "READY" -> if (seat.ready) "已准备" else "未准备"
            seat.finishRank > 0 -> finishLabel(seat.finishRank)
            else -> "剩 ${seat.handCount} 张"
        }
        seatView.text = "$role · ${GuandanText.seatLabel(seat.seat)}\n$name\n$extra"
        val turn = g.status == "PLAYING" && g.turnSeat == seat.seat
        seatView.setTextColor(if (turn) 0xFFFFE082.toInt() else 0xFFFFFFFF.toInt())
        seatView.alpha = if (seat.finishRank > 0) 0.7f else 1f
        playView.text = play
    }

    private fun finishLabel(rank: Int): String = when (rank) {
        1 -> "头游"
        2 -> "二游"
        3 -> "三游"
        else -> "末游"
    }

    private fun nameOf(g: GuandanGame, seat: Int): String {
        val s = g.seats.firstOrNull { it.seat == seat } ?: return GuandanText.seatLabel(seat)
        return if (s.isMe) "我" else s.nickname.ifBlank { GuandanText.seatLabel(seat) }
    }

    private fun centerLine(g: GuandanGame): String {
        val last = g.lastHand
        return when (g.status) {
            "READY" -> "四人准备后发牌\n逢人配：红心级牌可当任意牌"
            "SETTLING", "FINISHED" -> buildString {
                if (g.status == "FINISHED") {
                    append(if (g.winnerTeam == g.myTeam) getString(R.string.guandan_win) else getString(R.string.guandan_lose))
                    g.resignedSeat?.let { append("\n${nameOf(g, it)} 认输") }
                    if (last != null && g.resignedSeat == null) append("\n")
                }
                if (last != null && g.resignedSeat == null) {
                    val order = last.finishOrder.mapIndexed { i, s -> "${finishLabel(i + 1)} ${nameOf(g, s)}" }
                    append(order.joinToString("\n"))
                    val winners = if (last.winnerTeam == g.myTeam) "我方" else "对方"
                    append("\n$winners 升 ${last.upgrade} 级")
                }
            }
            else -> {
                val lp = g.lastPlay
                val tributes = g.tributes.orEmpty()
                when {
                    lp != null -> "${nameOf(g, lp.seat)}：${lp.combo?.label.orEmpty()}"
                    tributes.isNotEmpty() && g.trick.orEmpty().all { it == null } ->
                        tributes.joinToString("\n") { t ->
                            val verb = if (t.isReturn) "还贡" else "进贡"
                            "${nameOf(g, t.from)} → ${nameOf(g, t.to)} $verb ${GuandanText.card(t.card)}"
                        }
                    g.lastHand?.resisted == true && g.trick.orEmpty().all { it == null } -> "抗贡成功，头游先出"
                    else -> "新一轮 · ${nameOf(g, g.turnSeat)} 先出"
                }
            }
        }
    }

    private fun statusLine(g: GuandanGame): String {
        val left = GuandanText.secondsLeft(g.deadlineAt)
        return when (g.status) {
            "READY" -> getString(R.string.guandan_wait_ready, left)
            "PLAYING" -> when {
                g.myTurn && g.lastPlay == null -> getString(R.string.guandan_your_turn_lead, left)
                g.myTurn -> getString(R.string.guandan_your_turn, left)
                else -> getString(R.string.guandan_other_turn, nameOf(g, g.turnSeat), left)
            }
            "SETTLING" -> getString(R.string.guandan_settling, left)
            "FINISHED" -> if (g.winnerTeam == g.myTeam) getString(R.string.guandan_win) else getString(R.string.guandan_lose)
            else -> ""
        }
    }

    private fun renderHand(g: GuandanGame) {
        val hand = g.myHand.orEmpty()
        val signature = hand.joinToString(",") { it.id } + "|" + g.level
        selected.retainAll(hand.map { it.id }.toSet())
        if (signature == handSignature) {
            syncSelection()
            return
        }
        handSignature = signature
        val container = binding.handContainer
        container.removeAllViews()
        val dm = resources.displayMetrics
        hand.forEachIndexed { index, card ->
            val view = GuandanCardView(this).apply {
                bind(card, g.level)
                tag = card.id
                val lp = LinearLayout.LayoutParams(LinearLayout.LayoutParams.WRAP_CONTENT, LinearLayout.LayoutParams.WRAP_CONTENT)
                // 叠放：27 张也能在一屏内滑动浏览
                if (index > 0) lp.marginStart = (-22 * dm.density).toInt()
                layoutParams = lp
                elevation = (2 + index * 0.1f) * dm.density
                setOnClickListener {
                    if (!selected.remove(card.id)) selected.add(card.id)
                    syncSelection()
                }
            }
            container.addView(view)
        }
        syncSelection()
    }

    private fun syncSelection() {
        val container = binding.handContainer
        for (i in 0 until container.childCount) {
            val v = container.getChildAt(i) as? GuandanCardView ?: continue
            val id = v.tag as? String
            v.selectedCard = id != null && id in selected
        }
    }

    companion object {
        const val EXTRA_GAME_ID = "game_id"
        const val EXTRA_CONVERSATION_ID = "conversation_id"
        const val EXTRA_PEER_ID = "peer_id"

        fun intent(context: Context, gameId: String, conversationId: String = "", peerId: String = ""): Intent =
            Intent(context, GuandanTableActivity::class.java)
                .putExtra(EXTRA_GAME_ID, gameId)
                .putExtra(EXTRA_CONVERSATION_ID, conversationId)
                .putExtra(EXTRA_PEER_ID, peerId)
    }
}
