package ge.mo.lin.feature.game.guandan

import android.content.Context
import android.content.Intent
import android.os.Bundle
import android.view.Gravity
import android.view.LayoutInflater
import android.view.View
import android.widget.ImageView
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
import ge.mo.lin.common.ui.CircularAvatar
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.databinding.ActivityGuandanTableBinding
import ge.mo.lin.feature.game.dual.DualGamePoller
import ge.mo.lin.ui.common.UgbDialog
import androidx.core.view.ViewCompat
import androidx.core.view.WindowCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.WindowInsetsControllerCompat
import kotlinx.coroutines.launch

/**
 * 掼蛋四座牌桌（spec §2.1 / §7）：下=我，上=对家（队友），右=下家，左=上家。
 * 服务端权威：客户端只提交出牌意图；断线后重进只需 `GET guandan/{id}`。
 */
class GuandanTableActivity : BaseActivity<ActivityGuandanTableBinding>() {
    override val fitsSystemWindowInsets = false
    override val edgeToEdgeLightBars = false

    private val api = NetworkModule.api
    // 对方/机器人回合稍慢，避免「下家 B1」出牌中一闪就被 poll 推走
    private val poller = DualGamePoller(lifecycleScope, intervalMs = 1500L, opponentIntervalMs = 1600L)
    private var gameId = ""
    private var conversationId = ""
    private var peerId = ""
    private var game: GuandanGame? = null
    private val selected = linkedSetOf<String>()
    private var handSignature = ""
    /** 递增以丢弃过期的 Get，避免盖住「下家出牌中」。 */
    private var stateEpoch = 0
    /** seat → 已加载的 avatarUrl，避免 poll 反复打 Coil。 */
    private val avatarLoaded = HashMap<Int, String>()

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
        enterImmersive()
        applyLandscapeInsets()
        binding.bottomPanel.elevation = 24f * resources.displayMetrics.density
        binding.handScroll.elevation = 20f * resources.displayMetrics.density
        binding.backButton.setOnClickListener { finish() }
        binding.resignButton.setOnClickListener { confirmResign() }
        binding.playButton.setOnClickListener { playSelected() }
        binding.passButton.setOnClickListener { passTurn() }
        binding.readyButton.setOnClickListener { act { api.guandanReady(gameId).data } }
        binding.lobbyButton.setOnClickListener {
            startActivity(GuandanLobbyActivity.intent(this, conversationId, peerId))
            finish()
        }
        lifecycleScope.launch { runCatching { refresh() }.onFailure { UgbTip.show(binding.root, ApiErrorMapper.message(it)) } }
        poller.start { refresh() }
    }

    override fun onWindowFocusChanged(hasFocus: Boolean) {
        super.onWindowFocusChanged(hasFocus)
        if (hasFocus) enterImmersive()
    }

    override fun onDestroy() {
        poller.stop()
        super.onDestroy()
    }

    /** 全面屏手游：隐藏状态栏/导航栏，下滑仅短暂露出。 */
    private fun enterImmersive() {
        WindowCompat.setDecorFitsSystemWindows(window, false)
        WindowInsetsControllerCompat(window, binding.root).apply {
            hide(WindowInsetsCompat.Type.systemBars())
            systemBarsBehavior = WindowInsetsControllerCompat.BEHAVIOR_SHOW_TRANSIENT_BARS_BY_SWIPE
        }
    }

    private suspend fun refresh() {
        if (poller.acting) return
        val epoch = stateEpoch
        val next = api.guandanGame(gameId).data
        // 操作中/已有更新的结果：丢弃飞行中的旧 Get，否则会把 B1 回合直接推到对家
        if (poller.acting || epoch != stateEpoch) return
        apply(next)
    }

    private fun act(block: suspend () -> GuandanGame) {
        if (poller.acting) return
        poller.acting = true
        stateEpoch++
        val epoch = stateEpoch
        lifecycleScope.launch {
            try {
                val next = runCatching { block() }.getOrElse { err ->
                    UgbTip.show(binding.root, ApiErrorMapper.message(err))
                    if (epoch == stateEpoch) {
                        runCatching { api.guandanGame(gameId).data }.getOrNull()?.let { apply(it) }
                    }
                    return@launch
                }
                if (epoch != stateEpoch) return@launch
                apply(next)
                // 轮到机器人时维持 acting，挡住并发 Get，让「下家出牌中」停够一会
                val g = game
                if (g != null && g.status == "PLAYING" && !g.myTurn) {
                    poller.holdFor(BOT_TURN_HOLD_MS)
                    kotlinx.coroutines.delay(BOT_TURN_HOLD_MS)
                }
            } finally {
                if (epoch == stateEpoch) poller.acting = false
            }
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
        // 轮到机器人时先停住，让「下家/对家/上家出牌中」能看清再步进
        if (playing && !g.myTurn) {
            poller.holdFor(BOT_TURN_HOLD_MS)
        }

        // 参考图顶栏只留「本局打 X」
        b.levelText.text = getString(R.string.guandan_level_badge, g.levelLabel)
        b.mySeat.text = g.levelLabel

        val seatAt = { offset: Int -> g.seats.firstOrNull { it.seat == (g.mySeat + offset) % 4 } }
        val trick = g.trick.orEmpty()
        val passLabel = getString(R.string.guandan_pass_label)
        val playAt = { seat: Int -> trick.getOrNull(seat) }
        renderSeat(b.rightSeat, b.rightAvatar, seatAt(1), g, teammate = false)
        renderSeat(b.topSeat, b.topAvatar, seatAt(2), g, teammate = true)
        renderSeat(b.leftSeat, b.leftAvatar, seatAt(3), g, teammate = false)
        renderSeatAvatar(b.myAvatar, seatAt(0))
        GuandanPlayStrip.bind(b.rightPlay, playAt((g.mySeat + 1) % 4), g.level, passLabel, Gravity.CENTER)
        GuandanPlayStrip.bind(b.topPlay, playAt((g.mySeat + 2) % 4), g.level, passLabel, Gravity.CENTER_HORIZONTAL)
        GuandanPlayStrip.bind(b.leftPlay, playAt((g.mySeat + 3) % 4), g.level, passLabel, Gravity.CENTER)
        GuandanPlayStrip.bind(b.myPlay, playAt(g.mySeat), g.level, passLabel, Gravity.CENTER_HORIZONTAL)

        val center = centerLine(g)
        b.centerText.text = center
        b.centerText.isVisible = center.isNotBlank()
        b.statusText.text = statusLine(g)
        b.statusText.isVisible = b.statusText.text.isNotBlank()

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

    /** 座位：圆形头像 +「队友/对手」；真人用 APP 头像，练习机器人用默认鸡仔。 */
    private fun renderSeat(
        seatView: TextView,
        avatarView: ImageView,
        seat: GuandanSeat?,
        g: GuandanGame,
        teammate: Boolean,
    ) {
        val role = getString(if (teammate) R.string.guandan_role_teammate else R.string.guandan_role_opponent)
        if (seat == null) {
            seatView.text = role
            seatView.setBackgroundResource(R.drawable.bg_guandan_seat_role)
            seatView.setTextColor(0xFFFFB74D.toInt())
            renderSeatAvatar(avatarView, null)
            return
        }
        val turn = g.status == "PLAYING" && g.turnSeat == seat.seat
        // 身份永远是队友/对手；头游只作后缀，禁止整标签被游次顶替（易被当成逻辑坏了）
        seatView.text = when {
            g.status == "READY" -> if (seat.ready) "已准备" else role
            seat.finishRank > 0 -> "$role·${finishLabel(seat.finishRank)}"
            else -> role
        }
        seatView.alpha = if (seat.finishRank > 0) 0.72f else 1f
        seatView.setBackgroundResource(
            if (turn) R.drawable.bg_guandan_seat_role_turn else R.drawable.bg_guandan_seat_role,
        )
        seatView.setTextColor(if (turn) 0xFF1A2744.toInt() else 0xFFFFB74D.toInt())
        renderSeatAvatar(avatarView, seat)
    }

    private fun renderSeatAvatar(avatarView: ImageView, seat: GuandanSeat?) {
        CircularAvatar.force(avatarView)
        val url = seat?.avatarUrl?.trim().orEmpty()
        val key = seat?.seat ?: -1
        val cacheKey = if (url.isBlank()) "" else url
        if (avatarLoaded[key] == cacheKey && avatarView.drawable != null) return
        avatarLoaded[key] = cacheKey
        CircularAvatar.load(
            avatarView,
            url.ifBlank { null },
            placeholder = R.drawable.ic_guandan_avatar,
            error = R.drawable.ic_guandan_avatar,
        )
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
                val tributes = g.tributes.orEmpty()
                val trickEmpty = g.trick.orEmpty().all { it == null }
                when {
                    // 出牌细节已在四座牌区展示，中心不再复述，避免叠字
                    !trickEmpty -> ""
                    // 对局已开打时只提示谁先出，进贡文案不占桌心
                    g.status == "PLAYING" -> "新一轮 · ${nameOf(g, g.turnSeat)} 先出"
                    tributes.isNotEmpty() ->
                        tributes.joinToString("\n") { t ->
                            val verb = if (t.isReturn) "还贡" else "进贡"
                            "${nameOf(g, t.from)} → ${nameOf(g, t.to)} $verb ${GuandanText.card(t.card)}"
                        }
                    g.lastHand?.resisted == true -> "抗贡成功，头游先出"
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
        val ids = hand.map { it.id }.toSet()
        val signature = hand.joinToString(",") { it.id } + "|" + g.level
        selected.retainAll(ids)
        if (signature == handSignature) {
            syncSelection()
            return
        }
        handSignature = signature
        val container = binding.handContainer
        container.removeAllViews()
        val dm = resources.displayMetrics
        val landscape = resources.configuration.orientation ==
            android.content.res.Configuration.ORIENTATION_LANDSCAPE
        hand.forEachIndexed { index, card ->
            val view = GuandanCardView(this).apply {
                setSizeMode(GuandanCardView.SizeMode.HAND)
                bind(card, g.level)
                tag = card.id
                val lp = LinearLayout.LayoutParams(
                    LinearLayout.LayoutParams.WRAP_CONTENT,
                    LinearLayout.LayoutParams.WRAP_CONTENT,
                )
                // 轻叠收一点：放大后仍露出角标/花色，避免糊成一条
                if (index > 0) lp.marginStart = ((if (landscape) -6f else -10f) * dm.density).toInt()
                layoutParams = lp
                elevation = (3 + index * 0.2f) * dm.density
                translationZ = 0f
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
        val dens = resources.displayMetrics.density
        var needLayout = false
        for (i in 0 until container.childCount) {
            val v = container.getChildAt(i) as? GuandanCardView ?: continue
            val id = v.tag as? String
            val on = id != null && id in selected
            v.selectedCard = on
            // 选中只抬高一截 + 金边；保持原扇叠 z，禁止 elevation 顶到最前
            v.elevation = (3f + i * 0.2f) * dens
            v.translationZ = 0f
            val lp = v.layoutParams as? android.widget.LinearLayout.LayoutParams ?: continue
            val raise = if (on) v.selectionRaisePx() else 0
            if (lp.bottomMargin != raise) {
                lp.bottomMargin = raise
                v.layoutParams = lp
                needLayout = true
            }
        }
        if (needLayout) container.requestLayout()
    }

    /** 全面屏：不占状态栏高度；仅刘海左右安全区；底边留少量手牌边距。 */
    private fun applyLandscapeInsets() {
        val root = binding.root
        val status = binding.statusBarSpace
        val panel = binding.bottomPanel
        ViewCompat.setOnApplyWindowInsetsListener(root) { _, insets ->
            val cutout = insets.getInsets(WindowInsetsCompat.Type.displayCutout())
            // 1px 锚点：CL 的 0dp=MATCH_CONSTRAINT 会在单侧约束下铺满父布局
            val h = 1
            if (status.layoutParams.height != h) {
                status.layoutParams = status.layoutParams.also { it.height = h }
                status.requestLayout()
            }
            root.setPadding(cutout.left, 0, cutout.right, 0)
            val dens = resources.displayMetrics.density
            panel.setPadding(
                panel.paddingLeft,
                panel.paddingTop,
                panel.paddingRight,
                (4 * dens).toInt(),
            )
            insets
        }
        ViewCompat.requestApplyInsets(root)
    }

    companion object {
        const val EXTRA_GAME_ID = "game_id"
        const val EXTRA_CONVERSATION_ID = "conversation_id"
        const val EXTRA_PEER_ID = "peer_id"
        private const val BOT_TURN_HOLD_MS = 1800L

        fun intent(context: Context, gameId: String, conversationId: String = "", peerId: String = ""): Intent =
            Intent(context, GuandanTableActivity::class.java)
                .putExtra(EXTRA_GAME_ID, gameId)
                .putExtra(EXTRA_CONVERSATION_ID, conversationId)
                .putExtra(EXTRA_PEER_ID, peerId)
    }
}
