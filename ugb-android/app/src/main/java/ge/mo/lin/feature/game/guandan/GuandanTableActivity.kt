package ge.mo.lin.feature.game.guandan

import android.content.Context
import android.content.Intent
import android.os.Build
import android.os.Bundle
import android.os.SystemClock
import android.os.VibrationEffect
import android.os.Vibrator
import android.view.HapticFeedbackConstants
import android.view.Gravity
import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import android.widget.ImageView
import android.widget.LinearLayout
import android.widget.TextView
import androidx.core.view.isVisible
import androidx.lifecycle.lifecycleScope
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.GuandanCard
import ge.mo.lin.common.network.GuandanGame
import ge.mo.lin.common.network.GuandanHostingRequest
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
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch

/**
 * 掼蛋四座牌桌（spec §2.1 / §7）：下=我，上=对家（队友），右=下家，左=上家。
 * 服务端权威：客户端只提交出牌意图；断线后重进只需 `GET guandan/{id}`。
 */
class GuandanTableActivity : BaseActivity<ActivityGuandanTableBinding>() {
    override val fitsSystemWindowInsets = false
    override val edgeToEdgeLightBars = false

    private val api = NetworkModule.api
    // 长轮询：服务端有变化才返回（机器人节奏由服务端控制），这里只留很短的间隔
    private val poller = DualGamePoller(lifecycleScope, intervalMs = LONG_POLL_GAP_MS, opponentIntervalMs = LONG_POLL_GAP_MS)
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

    /** 提示候选缓存：同一手牌 + 同一上家出牌时循环点「提示」。 */
    private var hints: List<List<GuandanCard>> = emptyList()
    private var hintKey = ""
    private var hintIndex = 0

    /** 发牌动画：只在新一副开局播放一次，播完再理牌分组。 */
    private var dealtRound = -1
    private var dealing = false
    private var dealJob: Job? = null

    /** 理牌方式：false=按点数，true=按牌型（炸弹/同花顺单独成组）。 */
    private var sortByType = false
    /** 本回合是否已震动提醒（按 deadlineAt 去重）。 */
    private var warnedDeadline: String? = null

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
        // 手牌 elevation 必须低于 myPlay，否则候选牌会盖住己方出牌与牌型角标
        binding.bottomPanel.elevation = 4f * resources.displayMetrics.density
        binding.handScroll.elevation = 2f * resources.displayMetrics.density
        binding.handSlot.elevation = 12f * resources.displayMetrics.density
        binding.actionArea.elevation = 4f * resources.displayMetrics.density
        binding.myPlay.elevation = 18f * resources.displayMetrics.density
        // 选牌抬高 / 发牌飞入不得被父级裁切，也不得被操作条盖住
        binding.bottomPanel.clipChildren = false
        binding.handSlot.clipChildren = false
        binding.handSlot.clipToPadding = false
        binding.handScroll.clipChildren = false
        binding.handScroll.clipToPadding = false
        binding.handContainer.clipChildren = false
        binding.handContainer.clipToPadding = false
        binding.backButton.setOnClickListener { finish() }
        binding.resignButton.setOnClickListener { confirmResign() }
        binding.playButton.setOnClickListener { playSelected() }
        binding.passButton.setOnClickListener { passTurn() }
        binding.hintButton.setOnClickListener { showHint() }
        binding.hostButton.setOnClickListener {
            val hosted = game?.myHosted == true
            setHosting(!hosted)
        }
        binding.hostingBar.setOnClickListener { setHosting(false) }
        sortByType = getPreferences(MODE_PRIVATE).getBoolean(PREF_SORT_BY_TYPE, false)
        updateSortButton()
        binding.sortButton.setOnClickListener {
            sortByType = !sortByType
            getPreferences(MODE_PRIVATE).edit().putBoolean(PREF_SORT_BY_TYPE, sortByType).apply()
            updateSortButton()
            if (!dealing) {
                handSignature = ""
                game?.let { renderHand(it) }
            }
        }
        binding.handContainer.listener = object : GuandanHandLayout.Listener {
            override fun isCardSelected(id: String) = id in selected
            override fun onCardsSelected(changes: Map<String, Boolean>) {
                changes.forEach { (id, on) -> if (on) selected.add(id) else selected.remove(id) }
                // 与远程同构：bottomMargin 瞬时抬起，无 Animator
                syncSelection(changedIds = changes.keys)
            }
        }
        binding.readyButton.setOnClickListener { act { api.guandanReady(gameId).data } }
        binding.lobbyButton.setOnClickListener {
            startActivity(GuandanLobbyActivity.intent(this, conversationId, peerId))
            finish()
        }
        lifecycleScope.launch { runCatching { refresh() }.onFailure { UgbTip.show(binding.root, ApiErrorMapper.message(it)) } }
        poller.start { refresh() }
        startCountdown()
    }

    /** 倒计时每秒本地刷新；轮到我且剩 ≤5 秒时震动一次。 */
    private fun startCountdown() {
        lifecycleScope.launch {
            while (true) {
                delay(COUNTDOWN_TICK_MS)
                val g = game ?: continue
                val line = statusLine(g)
                if (binding.statusText.text.toString() != line) binding.statusText.text = line
                val left = GuandanText.secondsLeft(g.deadlineAt)
                if (g.status == "PLAYING" && g.myTurn && !g.myHosted && left in 1..5 &&
                    warnedDeadline != g.deadlineAt
                ) {
                    warnedDeadline = g.deadlineAt
                    buzz()
                }
            }
        }
    }

    private fun buzz() {
        binding.root.performHapticFeedback(HapticFeedbackConstants.LONG_PRESS)
        val vibrator = getSystemService(Vibrator::class.java) ?: return
        if (!vibrator.hasVibrator()) return
        runCatching {
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
                vibrator.vibrate(VibrationEffect.createOneShot(250L, VibrationEffect.DEFAULT_AMPLITUDE))
            } else {
                @Suppress("DEPRECATION")
                vibrator.vibrate(250L)
            }
        }
    }

    private fun updateSortButton() {
        binding.sortButton.setText(if (sortByType) R.string.guandan_sort_type else R.string.guandan_sort_rank)
    }

    private fun groupsOf(hand: List<GuandanCard>, level: Int): List<List<GuandanCard>> =
        if (sortByType) GuandanHint.groupByType(hand, level) else GuandanHint.groupHand(hand, level)

    override fun onWindowFocusChanged(hasFocus: Boolean) {
        super.onWindowFocusChanged(hasFocus)
        if (hasFocus) enterImmersive()
    }

    override fun onDestroy() {
        dealJob?.cancel()
        poller.stop()
        super.onDestroy()
    }

    override fun onResume() {
        super.onResume()
        enterImmersive()
        binding.root.post { enterImmersive() }
    }

    /** 全面屏：内容铺满含刘海；隐藏状态栏与侧边导航，背景左右无黑边。 */
    private fun enterImmersive() {
        val decor = window.decorView
        WindowCompat.setDecorFitsSystemWindows(window, false)
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.P) {
            window.attributes = window.attributes.also {
                it.layoutInDisplayCutoutMode =
                    android.view.WindowManager.LayoutParams.LAYOUT_IN_DISPLAY_CUTOUT_MODE_SHORT_EDGES
            }
        }
        window.addFlags(android.view.WindowManager.LayoutParams.FLAG_DRAWS_SYSTEM_BAR_BACKGROUNDS)
        window.clearFlags(android.view.WindowManager.LayoutParams.FLAG_TRANSLUCENT_STATUS)
        window.clearFlags(android.view.WindowManager.LayoutParams.FLAG_TRANSLUCENT_NAVIGATION)
        window.statusBarColor = android.graphics.Color.TRANSPARENT
        window.navigationBarColor = android.graphics.Color.TRANSPARENT
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
            window.isNavigationBarContrastEnforced = false
            window.isStatusBarContrastEnforced = false
        }
        WindowInsetsControllerCompat(window, decor).apply {
            hide(
                WindowInsetsCompat.Type.statusBars() or
                    WindowInsetsCompat.Type.navigationBars() or
                    WindowInsetsCompat.Type.displayCutout(),
            )
            systemBarsBehavior = WindowInsetsControllerCompat.BEHAVIOR_SHOW_TRANSIENT_BARS_BY_SWIPE
        }
        @Suppress("DEPRECATION")
        val flags = (
            View.SYSTEM_UI_FLAG_IMMERSIVE_STICKY
                or View.SYSTEM_UI_FLAG_LAYOUT_STABLE
                or View.SYSTEM_UI_FLAG_LAYOUT_HIDE_NAVIGATION
                or View.SYSTEM_UI_FLAG_LAYOUT_FULLSCREEN
                or View.SYSTEM_UI_FLAG_HIDE_NAVIGATION
                or View.SYSTEM_UI_FLAG_FULLSCREEN
            )
        @Suppress("DEPRECATION")
        decor.systemUiVisibility = flags
        @Suppress("DEPRECATION")
        binding.root.systemUiVisibility = flags
        @Suppress("DEPRECATION")
        decor.setOnSystemUiVisibilityChangeListener { visibility ->
            if (visibility and View.SYSTEM_UI_FLAG_HIDE_NAVIGATION == 0) {
                decor.post { enterImmersive() }
            }
        }
    }

    private suspend fun refresh() {
        if (poller.acting) return
        val epoch = stateEpoch
        val current = game
        // 长轮询：带上当前版本，服务端有变化立刻返回，否则最多挂 15 秒
        val wait = if (current != null && current.status != "FINISHED") current.updatedAt.takeIf { it.isNotBlank() } else null
        val started = SystemClock.elapsedRealtime()
        val next = api.guandanGame(gameId, wait).data
        // 旧服务端不认 wait 会立刻原样返回：退回普通轮询节奏，避免空转
        if (wait != null && next.updatedAt == wait && SystemClock.elapsedRealtime() - started < 1000L) {
            poller.holdFor(LEGACY_POLL_MS)
        }
        if (next.status == "FINISHED") poller.holdFor(LEGACY_POLL_MS * 2)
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
        // 本地已判定不合法：直接提示，不浪费一次请求
        val g = game
        if (g != null) {
            val picked = g.myHand.orEmpty().filter { it.id in selected }
            val prev = GuandanHint.fromServer(g.lastPlay?.takeIf { !it.pass }?.combo)
            when (GuandanHint.check(picked, g.level, prev)) {
                GuandanHint.Check.CannotBeat -> { UgbTip.show(binding.root, R.string.guandan_check_cannot_beat); return }
                GuandanHint.Check.NotACombo -> { UgbTip.show(binding.root, R.string.guandan_check_not_combo); return }
                else -> Unit
            }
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

    /** 一键托管 / 取消托管：仅右上角按钮切换文案，不弹桌心 Tip。 */
    private fun setHosting(on: Boolean) {
        act {
            val next = api.guandanHosting(gameId, GuandanHostingRequest(on)).data
            selected.clear()
            next
        }
    }

    /** 本地提示：按上家牌型给出能压过的最小组合，再点循环下一组。 */
    private fun showHint() {
        val g = game ?: return
        if (!g.myTurn || dealing || g.myHosted) return
        val hand = g.myHand.orEmpty()
        val last = g.lastPlay?.takeIf { !it.pass }
        val key = hand.joinToString(",") { it.id } + "|" + g.level + "|" +
            (last?.cards.orEmpty().joinToString(",") { it.id })
        if (key != hintKey) {
            hintKey = key
            hintIndex = 0
            hints = GuandanHint.suggestions(hand, g.level, GuandanHint.fromServer(last?.combo))
        }
        if (hints.isEmpty()) {
            UgbTip.show(binding.root, R.string.guandan_hint_none)
            return
        }
        val pick = hints[hintIndex % hints.size]
        hintIndex++
        selected.clear()
        pick.forEach { selected.add(it.id) }
        syncSelection()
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
        // 长轮询下机器人/托管节奏由服务端控制（思考 1.2–1.6s），客户端不再自行停顿

        // 参考图顶栏只留「本局打 X」
        b.levelText.text = getString(R.string.guandan_level_badge, g.levelLabel)
        b.mySeat.text = g.levelLabel

        val seatAt = { offset: Int -> g.seats.firstOrNull { it.seat == (g.mySeat + offset) % 4 } }
        val trick = g.trick.orEmpty()
        val passLabel = getString(R.string.guandan_pass_label)
        val playAt = { seat: Int -> trick.getOrNull(seat) }
        renderSeat(b.rightSeat, b.rightAvatar, b.rightHandCount, seatAt(1), g, teammate = false)
        renderSeat(b.topSeat, b.topAvatar, b.topHandCount, seatAt(2), g, teammate = true)
        renderSeat(b.leftSeat, b.leftAvatar, b.leftHandCount, seatAt(3), g, teammate = false)
        renderSeatAvatar(b.myAvatar, seatAt(0))
        // 托管 / 机器人：头像右下角 bot 角标，四个座位都能看到
        renderBotBadge(b.rightBot, seatAt(1))
        renderBotBadge(b.topBot, seatAt(2))
        renderBotBadge(b.leftBot, seatAt(3))
        renderBotBadge(b.myBot, seatAt(0))
        GuandanPlayStrip.bind(b.rightPlay, playAt((g.mySeat + 1) % 4), g.level, passLabel, Gravity.CENTER)
        GuandanPlayStrip.bind(b.topPlay, playAt((g.mySeat + 2) % 4), g.level, passLabel, Gravity.CENTER_HORIZONTAL)
        GuandanPlayStrip.bind(b.leftPlay, playAt((g.mySeat + 3) % 4), g.level, passLabel, Gravity.CENTER)
        GuandanPlayStrip.bind(b.myPlay, playAt(g.mySeat), g.level, passLabel, Gravity.CENTER_HORIZONTAL)

        val center = centerLine(g)
        b.centerText.text = center
        b.centerText.isVisible = center.isNotBlank()
        b.statusText.text = statusLine(g)
        b.statusText.isVisible = b.statusText.text.isNotBlank()

        if (g.myHosted) selected.clear()
        renderHand(g)
        updateControls(g)
    }

    /** 操作区：轮到我才出现「不出 / 提示 / 出牌」；托管只改右上角按钮，不占桌心。 */
    private fun updateControls(g: GuandanGame) {
        val b = binding
        val playing = g.status == "PLAYING"
        val ended = g.status == "FINISHED"
        val myAction = playing && g.myTurn && !g.myHosted && !dealing
        b.actionRow.visibility = if (myAction) View.VISIBLE else View.INVISIBLE
        b.playButton.isEnabled = myAction
        b.hintButton.isEnabled = myAction
        b.passButton.isEnabled = myAction && g.canPass
        b.passButton.alpha = if (g.canPass) 1f else 0.4f
        b.hostingBar.isVisible = false
        b.hostButton.isVisible = !ended
        b.hostButton.setText(if (g.myHosted) R.string.guandan_hosting_active else R.string.guandan_hosting_on)
        b.handContainer.touchEnabled = !dealing && !g.myHosted
        updateSelectionCheck()
        val me = g.seats.firstOrNull { it.isMe }
        b.readyButton.isVisible = g.status == "READY" && me?.ready == false
        b.lobbyButton.isVisible = ended
        b.resignButton.visibility = if (ended) View.INVISIBLE else View.VISIBLE
    }

    /** 选牌实时校验：合法 → 牌型名 + 出牌可点；不合法 → 原因 + 出牌置灰。 */
    private fun updateSelectionCheck() {
        val g = game ?: return
        val b = binding
        val myAction = g.status == "PLAYING" && g.myTurn && !g.myHosted && !dealing
        if (!myAction) {
            b.comboLabel.visibility = View.INVISIBLE
            return
        }
        val hand = g.myHand.orEmpty()
        val picked = hand.filter { it.id in selected }
        val prev = GuandanHint.fromServer(g.lastPlay?.takeIf { !it.pass }?.combo)
        when (val check = GuandanHint.check(picked, g.level, prev)) {
            GuandanHint.Check.Empty -> {
                b.comboLabel.visibility = View.INVISIBLE
                b.playButton.alpha = 0.4f
            }
            is GuandanHint.Check.Ok -> {
                b.comboLabel.text = check.label
                b.comboLabel.setTextColor(COLOR_OK)
                b.comboLabel.visibility = View.VISIBLE
                b.playButton.alpha = 1f
            }
            GuandanHint.Check.CannotBeat, GuandanHint.Check.NotACombo -> {
                b.comboLabel.setText(
                    if (check == GuandanHint.Check.CannotBeat) R.string.guandan_check_cannot_beat else R.string.guandan_check_not_combo,
                )
                b.comboLabel.setTextColor(COLOR_BAD)
                b.comboLabel.visibility = View.VISIBLE
                b.playButton.alpha = 0.4f
            }
        }
    }

    private fun renderBotBadge(badge: ImageView, seat: GuandanSeat?) {
        badge.isVisible = seat != null && (seat.hosted || seat.bot)
    }

    /** 座位：圆形头像 + 右上角张数角标 +「队友/对手」；牌面永不公开。 */
    private fun renderSeat(
        seatView: TextView,
        avatarView: ImageView,
        handCountView: TextView,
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
            handCountView.isVisible = false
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
        renderHandCount(handCountView, seat, g)
    }

    /** 头像右上角圆形角标：只显示剩余张数。 */
    private fun renderHandCount(view: TextView, seat: GuandanSeat, g: GuandanGame) {
        val playing = g.status == "PLAYING" || g.status == "SETTLING"
        val count = seat.handCount
        val show = playing && seat.finishRank == 0 && count > 0
        view.isVisible = show
        if (!show) return
        view.text = getString(R.string.guandan_hand_count, count)
        view.contentDescription = getString(R.string.guandan_hand_count_desc, count)
        view.setBackgroundResource(
            if (count <= 10) R.drawable.bg_guandan_hand_count_warn else R.drawable.bg_guandan_hand_count,
        )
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
                g.myTurn && g.myHosted -> getString(R.string.guandan_hosting_turn, left)
                g.myTurn && g.lastPlay == null -> getString(R.string.guandan_your_turn_lead, left) + timeoutWarn(g)
                g.myTurn -> getString(R.string.guandan_your_turn, left) + timeoutWarn(g)
                else -> getString(R.string.guandan_other_turn, nameOf(g, g.turnSeat), left)
            }
            "SETTLING" -> getString(R.string.guandan_settling, left)
            "FINISHED" -> if (g.winnerTeam == g.myTeam) getString(R.string.guandan_win) else getString(R.string.guandan_lose)
            else -> ""
        }
    }

    private fun timeoutWarn(g: GuandanGame): String =
        if (g.myTimeouts >= 1 && !g.myHosted) getString(R.string.guandan_hosting_warn) else ""

    private fun renderHand(g: GuandanGame) {
        val hand = g.myHand.orEmpty()
        val ids = hand.map { it.id }.toSet()
        val signature = hand.joinToString(",") { it.id } + "|" + g.level
        selected.retainAll(ids)
        if (signature == handSignature) {
            if (!dealing) syncSelection()
            return
        }
        // 手牌变了（出牌/进贡）：中止发牌动画，直接理好
        if (dealing) {
            dealJob?.cancel()
            binding.handContainer.animate().cancel()
            dealing = false
        }
        handSignature = signature
        if (isFreshDeal(g, hand)) {
            dealtRound = g.round
            playDealAnimation(hand, g.level)
            return
        }
        if (g.round > dealtRound) dealtRound = g.round
        layoutHand(groupsOf(hand, g.level), g.level, animate = false)
    }

    /** 新一副刚发完：四家都满手、桌面无人出过牌。重进对局中途不重播。 */
    private fun isFreshDeal(g: GuandanGame, hand: List<GuandanCard>): Boolean =
        g.status == "PLAYING" && g.round > dealtRound && hand.size >= 20 &&
            g.lastPlay == null && g.trick.orEmpty().all { it == null } &&
            g.seats.size == 4 && g.seats.all { it.handCount == hand.size }

    /** 发牌：乱序一张张飞入（不理牌），发完 → 自动按点数分组并压紧排好。 */
    private fun playDealAnimation(hand: List<GuandanCard>, level: Int) {
        dealing = true
        game?.let { updateControls(it) }
        val shuffled = hand.shuffled()
        val container = binding.handContainer
        container.removeAllViews()
        dealJob?.cancel()
        dealJob = lifecycleScope.launch {
            val steps = handSteps(shuffled.size, 1)
            val dens = resources.displayMetrics.density
            // 飞入幅度不超过 paddingTop，整张牌始终在可见区内
            val padTop = binding.handScroll.paddingTop.toFloat().coerceAtLeast(1f)
            val fly = -minOf(22f * dens, padTop * 0.85f)
            shuffled.forEachIndexed { i, card ->
                val v = newCardView(card, level, i, if (i == 0) 0 else steps.first)
                v.alpha = 0f
                v.translationY = fly
                container.addView(v)
                v.animate().alpha(1f).translationY(0f).setDuration(160L).start()
                delay(DEAL_STEP_MS)
            }
            delay(260L)
            val sig = handSignature
            container.animate().alpha(0f).setDuration(120L).withEndAction {
                if (sig != handSignature || !dealing) return@withEndAction
                dealing = false
                layoutHand(groupsOf(hand, level), level, animate = true)
                game?.let { updateControls(it) }
            }.start()
        }
    }

    /**
     * 理好的手牌：同点数一组，组内叠得更紧、组间留缝；
     * 步长按可用宽度自动压缩，27 张横屏一屏放下（太窄才退回横向滚动）。
     */
    private fun layoutHand(groups: List<List<GuandanCard>>, level: Int, animate: Boolean) {
        val container = binding.handContainer
        val scrollW = binding.handScroll.width
        if (scrollW == 0) {
            binding.handScroll.post { layoutHand(groups, level, animate) }
            return
        }
        container.removeAllViews()
        val total = groups.sumOf { it.size }
        val (inner, between) = handSteps(total, groups.size)
        var index = 0
        groups.forEachIndexed { gi, group ->
            group.forEachIndexed { ci, card ->
                val step = when {
                    index == 0 -> 0
                    ci == 0 && gi > 0 -> between
                    else -> inner
                }
                container.addView(newCardView(card, level, index, step))
                index++
            }
        }
        if (animate) {
            container.alpha = 0f
            container.animate().alpha(1f).setDuration(180L).start()
        } else {
            container.alpha = 1f
        }
        syncSelection()
    }

    /** 组内步长 / 组间步长（px）。空余再多也不拉开，保持边缘扇叠。 */
    private fun handSteps(cards: Int, groups: Int): Pair<Int, Int> {
        val dens = resources.displayMetrics.density
        val cardW = cardWidthPx()
        val avail = binding.handScroll.width - binding.handContainer.paddingStart - binding.handContainer.paddingEnd
        // 组内露出约 30% 牌面；组间约 45%（ visibly 叠边，不留蓝缝）
        val preferInner = (cardW * 0.30f).toInt().coerceAtLeast((12f * dens).toInt())
        val preferBetween = (cardW * 0.45f).toInt().coerceAtLeast(preferInner + (6f * dens).toInt())
        val minInner = (10f * dens).toInt()
        if (cards <= 1) return preferInner to preferInner
        val innerSlots = (cards - groups).coerceAtLeast(0)
        val betweenSlots = (groups - 1).coerceAtLeast(0)
        // between ≈ inner * (preferBetween/preferInner)
        val ratio = if (preferInner > 0) preferBetween.toFloat() / preferInner else 1.5f
        val units = innerSlots + betweenSlots * ratio
        val fit = if (avail > cardW && units > 0f) ((avail - cardW) / units).toInt() else preferInner
        // 只压缩、不撑开：空间够用就保持 prefer 扇叠
        val inner = fit.coerceAtMost(preferInner).coerceAtLeast(minInner)
        val between = if (fit < minInner) {
            inner + (4f * dens).toInt()
        } else {
            (inner * ratio).toInt().coerceAtMost(preferBetween)
        }
        return inner to between
    }

    private fun cardWidthPx(): Int {
        val (w, _) = GuandanUiScale.handCardDp(this)
        return (w * resources.displayMetrics.density).toInt()
    }

    private fun newCardView(card: GuandanCard, level: Int, index: Int, stepPx: Int): GuandanCardView {
        val dens = resources.displayMetrics.density
        return GuandanCardView(this).apply {
            setSizeMode(GuandanCardView.SizeMode.HAND)
            bind(card, level)
            tag = card.id
            val lp = LinearLayout.LayoutParams(
                LinearLayout.LayoutParams.WRAP_CONTENT,
                LinearLayout.LayoutParams.WRAP_CONTENT,
            )
            if (index > 0) lp.marginStart = stepPx - cardWidthPx()
            layoutParams = lp
            elevation = (3 + index * 0.2f) * dens
            translationZ = 0f
            setOnClickListener {
                val g = game
                if (dealing || g?.myHosted == true) return@setOnClickListener
                if (!selected.remove(card.id)) selected.add(card.id)
                syncSelection()
            }
        }
    }

    /** 与远程 lan/main 同构：选中用 bottomMargin 抬起 + 金边，无 Animator。 */
    private fun syncSelection(changedIds: Set<String>? = null) {
        val container = binding.handContainer
        val dens = resources.displayMetrics.density
        var needLayout = false
        for (i in 0 until container.childCount) {
            val v = container.getChildAt(i) as? GuandanCardView ?: continue
            val id = v.tag as? String
            if (changedIds != null && (id == null || id !in changedIds)) continue
            val on = id != null && id in selected
            if (v.selectedCard != on) v.selectedCard = on
            // 选中只抬高一截 + 金边；保持原扇叠 z，禁止 elevation 顶到最前
            v.elevation = (3f + i * 0.2f) * dens
            v.translationZ = 0f
            v.translationY = 0f
            v.animate().cancel()
            val lp = v.layoutParams as? android.widget.LinearLayout.LayoutParams ?: continue
            val raise = if (on) v.selectionRaisePx() else 0
            if (lp.bottomMargin != raise) {
                lp.bottomMargin = raise
                v.layoutParams = lp
                needLayout = true
            }
        }
        if (needLayout) container.requestLayout()
        updateSelectionCheck()
    }

    /**
     * 全面屏：root 左右不加刘海 padding，牌桌背景与系统栏区域连成一体；
     * 仅给顶栏控件加少量 start 边距，避免按钮顶进挖孔。
     */
    private fun applyLandscapeInsets() {
        val root = binding.root
        val status = binding.statusBarSpace
        val panel = binding.bottomPanel
        val dens = resources.displayMetrics.density
        ViewCompat.setOnApplyWindowInsetsListener(root) { _, insets ->
            val cutout = insets.getInsets(WindowInsetsCompat.Type.displayCutout())
            val h = 1
            if (status.layoutParams.height != h) {
                status.layoutParams = status.layoutParams.also { it.height = h }
                status.requestLayout()
            }
            // 背景铺满：禁止 root 左右 padding（否则左侧会空出一条「非牌桌」缝）
            root.setPadding(0, 0, 0, 0)
            val safeStart = maxOf(cutout.left, cutout.top)
            val wantStart = (10 * dens).toInt() + (safeStart * 2 / 3)
            (binding.levelText.layoutParams as? ViewGroup.MarginLayoutParams)?.let { lp ->
                if (lp.marginStart != wantStart) {
                    lp.marginStart = wantStart
                    binding.levelText.layoutParams = lp
                }
            }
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
        private const val LONG_POLL_GAP_MS = 120L
        private const val LEGACY_POLL_MS = 1500L
        private const val COUNTDOWN_TICK_MS = 500L
        private const val PREF_SORT_BY_TYPE = "guandan_sort_by_type"
        private val COLOR_OK = 0xFFFFD54F.toInt()
        private val COLOR_BAD = 0xFFFF8A80.toInt()
        private const val DEAL_STEP_MS = 40L

        fun intent(context: Context, gameId: String, conversationId: String = "", peerId: String = ""): Intent =
            Intent(context, GuandanTableActivity::class.java)
                .putExtra(EXTRA_GAME_ID, gameId)
                .putExtra(EXTRA_CONVERSATION_ID, conversationId)
                .putExtra(EXTRA_PEER_ID, peerId)
    }
}
