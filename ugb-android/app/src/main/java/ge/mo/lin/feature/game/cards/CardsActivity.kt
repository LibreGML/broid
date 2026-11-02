package ge.mo.lin.feature.game.cards

import android.content.Context
import android.content.Intent
import android.os.Bundle
import android.view.LayoutInflater
import android.view.View
import android.widget.TextView
import androidx.core.view.isVisible
import androidx.lifecycle.lifecycleScope
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.CardsCard
import ge.mo.lin.common.network.CardsGame
import ge.mo.lin.common.network.CardsPlayRequest
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.databinding.ActivityCardsBinding
import ge.mo.lin.feature.game.dual.DualGamePoller
import ge.mo.lin.feature.game.dual.applyDualGameInsets
import ge.mo.lin.feature.game.dual.dualGameEnded
import ge.mo.lin.feature.game.dual.dualOutcomeText
import ge.mo.lin.ui.common.UgbDialog
import kotlinx.coroutines.launch

class CardsActivity : BaseActivity<ActivityCardsBinding>() {
    override val fitsSystemWindowInsets = false
    override val edgeToEdgeLightBars = true

    private val api = NetworkModule.api
    private val session = NetworkModule.sessions
    private val poller = DualGamePoller(lifecycleScope)
    private var gameId = ""
    private var peerName = "对方"
    private var game: CardsGame? = null

    override fun inflateBinding(inflater: LayoutInflater) = ActivityCardsBinding.inflate(inflater)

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
        binding.backButton.setOnClickListener { finish() }
        binding.resignButton.setOnClickListener { confirmResign() }
        binding.rematchButton.setOnClickListener { rematch() }
        binding.passButton.setOnClickListener { passTurn() }
        if (gameId.startsWith("preview")) {
            applyGame(
                CardsGame(
                    id = gameId,
                    status = "WAITING",
                    oppHandCount = 8,
                    myHand = emptyList(),
                ),
            )
            return
        }
        lifecycleScope.launch { enterGame() }
        poller.start { refresh() }
    }

    override fun onDestroy() {
        poller.stop()
        super.onDestroy()
    }

    private suspend fun enterGame() {
        runCatching { api.acceptCards(gameId) }
            .onSuccess { applyGame(it.data) }
            .onFailure {
                runCatching { api.cardsGame(gameId) }
                    .onSuccess { applyGame(it.data) }
                    .onFailure { UgbTip.show(binding.root, ApiErrorMapper.message(it)) }
            }
    }

    private suspend fun refresh() {
        runCatching { api.cardsGame(gameId) }.onSuccess { applyGame(it.data) }
    }

    private fun applyGame(g: CardsGame) {
        game = g
        gameId = g.id
        val me = session.userId
        val myTurn = g.turnUserId == me && g.status == "PLAYING"
        poller.myTurn = myTurn
        binding.oppHandText.text = getString(R.string.cards_opp_hand, g.oppHandCount)
        renderOppBacks(g.oppHandCount.coerceIn(0, 13).coerceAtLeast(if (g.status == "WAITING") 5 else 0))
        val last = g.lastPlay
        binding.lastPlayText.text = if (last == null) {
            getString(R.string.cards_no_last_play)
        } else {
            val who = if (last.userId.toString() == me) getString(R.string.cards_last_me) else peerName
            getString(R.string.cards_last_play, who, formatCard(last.card))
        }
        binding.tableHint.isVisible = g.lastPlay == null
        binding.tableHint.text = when (g.status) {
            "WAITING" -> getString(R.string.cards_table_waiting)
            "PLAYING" -> if (myTurn) getString(R.string.cards_your_turn) else getString(R.string.dual_game_peer_turn)
            else -> ""
        }
        val hand = g.handOrEmpty()
        renderHand(hand, myTurn)
        // 等待时展示样例手牌，桌面不空（不可点）
        if (g.status == "WAITING" && hand.isEmpty()) {
            renderPreviewHand()
        }
        binding.passButton.isEnabled = myTurn && !poller.acting
        val ended = dualGameEnded(g.status)
        binding.statusText.text = when (g.status) {
            "WAITING" -> getString(R.string.dual_game_waiting_peer)
            "PLAYING" -> if (myTurn) getString(R.string.cards_your_turn) else getString(R.string.dual_game_peer_turn)
            else -> dualOutcomeText(
                this, g.status, g.winnerUserId, me,
                R.string.dual_game_you_win, R.string.dual_game_you_lose, R.string.dual_game_draw,
            )
        }
        binding.rematchButton.isVisible = ended
        binding.resignButton.visibility = if (ended) View.INVISIBLE else View.VISIBLE
    }

    private fun renderOppBacks(count: Int) {
        binding.oppHandContainer.removeAllViews()
        val dm = resources.displayMetrics
        repeat(count) {
            val back = CardBackView(this).apply {
                val lp = android.widget.LinearLayout.LayoutParams(
                    android.widget.LinearLayout.LayoutParams.WRAP_CONTENT,
                    android.widget.LinearLayout.LayoutParams.WRAP_CONTENT,
                )
                lp.marginEnd = (-10 * dm.density).toInt()
                layoutParams = lp
                elevation = 2f * dm.density
                rotation = (it - count / 2f) * 2.5f
            }
            binding.oppHandContainer.addView(back)
        }
    }

    private fun renderPreviewHand() {
        binding.handContainer.removeAllViews()
        val dm = resources.displayMetrics
        val demo = listOf(
            CardsCard(id = "p1", suit = 0, rank = 14),
            CardsCard(id = "p2", suit = 3, rank = 13),
            CardsCard(id = "p3", suit = 2, rank = 10),
            CardsCard(id = "p4", suit = 1, rank = 7),
            CardsCard(id = "p5", suit = 0, rank = 5),
            CardsCard(id = "p6", suit = 3, rank = 3),
        )
        for (card in demo) {
            val chip = PlayingCardView(this).apply {
                bind(card, enabled = false)
                val lp = android.widget.LinearLayout.LayoutParams(
                    android.widget.LinearLayout.LayoutParams.WRAP_CONTENT,
                    android.widget.LinearLayout.LayoutParams.WRAP_CONTENT,
                )
                lp.marginEnd = (8 * dm.density).toInt()
                layoutParams = lp
                isEnabled = false
                isClickable = false
                elevation = 4f * dm.density
            }
            binding.handContainer.addView(chip)
        }
    }

    private fun renderHand(hand: List<CardsCard>, canPlay: Boolean) {
        binding.handContainer.removeAllViews()
        val dm = resources.displayMetrics
        for (card in hand.sortedBy { it.rank * 10 + it.suit }) {
            val chip = PlayingCardView(this).apply {
                bind(card, enabled = canPlay && !poller.acting)
                val lp = android.widget.LinearLayout.LayoutParams(
                    android.widget.LinearLayout.LayoutParams.WRAP_CONTENT,
                    android.widget.LinearLayout.LayoutParams.WRAP_CONTENT,
                )
                lp.marginEnd = (8 * dm.density).toInt()
                layoutParams = lp
                isEnabled = canPlay && !poller.acting
                isClickable = canPlay && !poller.acting
                setOnClickListener { playCard(card.id) }
                // 轻微抬升手感
                elevation = 4f * dm.density
            }
            binding.handContainer.addView(chip)
        }
    }

    private fun playCard(cardId: String) {
        poller.acting = true
        lifecycleScope.launch {
            runCatching { api.cardsPlay(gameId, CardsPlayRequest(cardId), revision = game?.updatedAt?.takeIf { it.isNotBlank() }) }
                .onSuccess { applyGame(it.data) }
                .onFailure { UgbTip.show(binding.root, ApiErrorMapper.message(it)) }
            poller.acting = false
        }
    }

    private fun passTurn() {
        poller.acting = true
        lifecycleScope.launch {
            runCatching { api.cardsPass(gameId, revision = game?.updatedAt?.takeIf { it.isNotBlank() }) }
                .onSuccess { applyGame(it.data) }
                .onFailure { UgbTip.show(binding.root, ApiErrorMapper.message(it)) }
            poller.acting = false
        }
    }

    private fun formatCard(card: CardsCard): String {
        val rank = when (card.rank) {
            11 -> "J"
            12 -> "Q"
            13 -> "K"
            14 -> "A"
            15 -> "2"
            else -> card.rank.toString()
        }
        val suit = when (card.suit) {
            1 -> "♦"
            2 -> "♣"
            3 -> "♥"
            else -> "♠"
        }
        return "$suit$rank"
    }

    private fun confirmResign() {
        UgbDialog.Builder(this)
            .setTitle(R.string.dual_game_resign)
            .setMessage(R.string.dual_game_resign_confirm)
            .setNegativeButton(R.string.common_cancel, null)
            .setPositiveButton(R.string.dual_game_resign) {
                lifecycleScope.launch {
                    runCatching { api.cardsResign(gameId, revision = game?.updatedAt?.takeIf { it.isNotBlank() }) }
                        .onSuccess { applyGame(it.data) }
                        .onFailure { UgbTip.show(binding.root, ApiErrorMapper.message(it)) }
                }
            }
            .show()
    }

    private fun rematch() {
        lifecycleScope.launch {
            runCatching { api.cardsRematch(gameId, revision = game?.updatedAt?.takeIf { it.isNotBlank() }) }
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
        ): Intent = Intent(context, CardsActivity::class.java)
            .putExtra(EXTRA_GAME_ID, gameId)
            .putExtra(EXTRA_CONVERSATION_ID, conversationId)
            .putExtra(EXTRA_PEER_ID, peerId)
            .putExtra(EXTRA_PEER_NAME, peerName)
            .putExtra(EXTRA_PEER_AVATAR, peerAvatar)
    }
}
