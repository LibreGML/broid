package ge.mo.lin.feature.game.guandan

import android.app.Activity
import android.content.ClipData
import android.content.ClipboardManager
import android.content.Context
import android.content.Intent
import android.os.Bundle
import android.view.LayoutInflater
import androidx.core.view.ViewCompat
import androidx.core.view.WindowCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.WindowInsetsControllerCompat
import androidx.core.view.isVisible
import androidx.lifecycle.lifecycleScope
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.GomokuInviteRequest
import ge.mo.lin.common.network.MatchGameTypeRequest
import ge.mo.lin.common.network.MatchParty
import ge.mo.lin.common.network.MatchQueueRequest
import ge.mo.lin.common.network.MatchReadyRequest
import ge.mo.lin.common.network.MatchRoom
import ge.mo.lin.common.network.MatchStatus
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.databinding.ActivityGuandanLobbyBinding
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.isActive
import kotlinx.coroutines.launch

/**
 * 掼蛋匹配大厅（spec §7）：单人匹配 / 组队匹配 / 私人房间。
 * 状态唯一来源是 `GET matchmaking/ticket`（断线重连同入口），进局后跳四座牌桌。
 */
class GuandanLobbyActivity : BaseActivity<ActivityGuandanLobbyBinding>() {
    override val fitsSystemWindowInsets = false
    override val edgeToEdgeLightBars = false

    private val api = NetworkModule.api
    private var conversationId = ""
    private var peerId = ""
    private var status = MatchStatus()
    private var party: MatchParty? = null
    private var room: MatchRoom? = null
    private var pollJob: Job? = null
    private var busy = false
    private var openedGame = false

    override fun inflateBinding(inflater: LayoutInflater) = ActivityGuandanLobbyBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        conversationId = intent.getStringExtra(EXTRA_CONVERSATION_ID).orEmpty()
        peerId = intent.getStringExtra(EXTRA_PEER_ID).orEmpty()
        enterImmersive()
        val root = binding.root
        val statusBar = binding.statusBarSpace
        ViewCompat.setOnApplyWindowInsetsListener(root) { _, insets ->
            val cutout = insets.getInsets(WindowInsetsCompat.Type.displayCutout())
            statusBar.layoutParams = statusBar.layoutParams.also { it.height = 1 }
            statusBar.requestLayout()
            root.setPadding(cutout.left, 0, cutout.right, cutout.bottom)
            insets
        }
        ViewCompat.requestApplyInsets(root)
        binding.backButton.setOnClickListener { finish() }
        binding.soloButton.setOnClickListener { act { status = api.matchEnqueue(MatchQueueRequest(mode = "SOLO")).data } }
        binding.partyButton.setOnClickListener {
            act { party = api.matchCreateParty(MatchGameTypeRequest()).data }
        }
        binding.roomButton.setOnClickListener {
            act { room = api.matchCreateRoom(MatchGameTypeRequest()).data }
        }
        binding.joinButton.setOnClickListener { joinRoom(binding.codeInput.text?.toString().orEmpty().trim()) }
        binding.practiceButton.setOnClickListener {
            act {
                val game = api.guandanPractice().data
                openTable(game.id)
            }
        }
        if (savedInstanceState == null) {
            if (intent.getBooleanExtra(EXTRA_MIGRATED, false)) {
                UgbTip.show(binding.root, R.string.guandan_migrated)
            }
            intent.getStringExtra(EXTRA_JOIN_CODE)?.takeIf { it.isNotBlank() }?.let { joinRoom(it) }
            intent.getStringExtra(EXTRA_PARTY_ID)?.takeIf { it.isNotBlank() }?.let { id ->
                act { party = api.matchPartyReady(id, MatchReadyRequest(true)).data }
            }
        }
        render()
    }

    override fun onStart() {
        super.onStart()
        openedGame = false
        pollJob?.cancel()
        pollJob = lifecycleScope.launch {
            while (isActive) {
                if (!busy) runCatching { refresh() }
                delay(POLL_MS)
            }
        }
    }

    override fun onStop() {
        pollJob?.cancel()
        pollJob = null
        super.onStop()
    }

    override fun onWindowFocusChanged(hasFocus: Boolean) {
        super.onWindowFocusChanged(hasFocus)
        if (hasFocus) enterImmersive()
    }

    /** 全面屏手游：隐藏状态栏/导航栏。 */
    private fun enterImmersive() {
        WindowCompat.setDecorFitsSystemWindows(window, false)
        WindowInsetsControllerCompat(window, binding.root).apply {
            hide(WindowInsetsCompat.Type.systemBars())
            systemBarsBehavior = WindowInsetsControllerCompat.BEHAVIOR_SHOW_TRANSIENT_BARS_BY_SWIPE
        }
    }

    private fun joinRoom(code: String) {
        if (code.length != 6) {
            UgbTip.show(binding.root, R.string.guandan_room_code_hint)
            return
        }
        act { room = api.matchJoinRoom(code).data }
    }

    /** 串行执行一个操作，成功后立即刷新；失败提示服务端文案。 */
    private fun act(block: suspend () -> Unit) {
        if (busy) return
        busy = true
        lifecycleScope.launch {
            runCatching { block() }
                .onFailure { UgbTip.show(binding.root, ApiErrorMapper.message(it)) }
            runCatching { refresh() }
            busy = false
            render()
        }
    }

    private suspend fun refresh() {
        status = api.matchTicket().data
        val gameId = status.gameId
        if (status.status == "IN_GAME" && !gameId.isNullOrBlank()) {
            openTable(gameId)
            return
        }
        room = status.roomId?.let { id -> runCatching { api.matchRoom(id).data }.getOrNull() }
        party = status.partyId?.let { id -> runCatching { api.matchParty(id).data }.getOrNull() }
        render()
    }

    private fun openTable(gameId: String) {
        if (openedGame) return
        openedGame = true
        startActivity(GuandanTableActivity.intent(this, gameId, conversationId, peerId))
        finish()
    }

    private fun render() {
        val b = binding
        val s = status.status
        b.idlePanel.isVisible = s == "IDLE"
        b.activePanel.isVisible = s != "IDLE"
        b.inviteButton.isVisible = false
        b.readyButton.isVisible = false
        b.primaryButton.isVisible = false
        b.leaveButton.isVisible = false
        b.membersText.isVisible = false
        when (s) {
            "QUEUED" -> renderQueued()
            "IN_ROOM" -> room?.let { renderRoom(it) }
            "IN_PARTY" -> party?.let { renderParty(it) }
            else -> b.statusText.setText(R.string.guandan_lobby_idle)
        }
    }

    private fun renderQueued() {
        val b = binding
        b.statusText.text = getString(R.string.guandan_queued, status.queuedSeconds, status.timeoutSeconds)
        party?.let {
            b.membersText.isVisible = true
            b.membersText.text = partyLines(it)
        }
        b.primaryButton.isVisible = true
        b.primaryButton.setText(R.string.guandan_cancel_queue)
        b.primaryButton.setOnClickListener { act { status = api.matchCancel().data } }
    }

    private fun renderRoom(r: MatchRoom) {
        val b = binding
        b.statusText.text = getString(R.string.guandan_room_title, r.code)
        b.membersText.isVisible = true
        b.membersText.text = r.seats.joinToString("\n") { seat ->
            val name = when {
                seat.userId == null -> getString(R.string.guandan_empty_seat)
                seat.isMe -> "我"
                else -> seat.nickname.ifBlank { "玩家" }
            }
            val tags = buildList {
                if (seat.isHost) add("房主")
                if (seat.userId != null) add(if (seat.ready) "已准备" else "未准备")
            }.joinToString(" · ")
            val team = if (seat.team == 0) "A 队" else "B 队"
            "${GuandanText.seatLabel(seat.seat)}（$team）  $name  $tags".trimEnd()
        }
        val mine = r.seats.firstOrNull { it.isMe }
        b.inviteButton.isVisible = true
        b.inviteButton.setText(R.string.guandan_share_room)
        b.inviteButton.setOnClickListener { share(r.inviteText) }
        b.readyButton.isVisible = mine != null
        b.readyButton.setText(if (mine?.ready == true) R.string.guandan_unready else R.string.guandan_ready)
        b.readyButton.setOnClickListener {
            val next = mine?.ready != true
            act { room = api.matchRoomReady(r.id, MatchReadyRequest(next)).data }
        }
        b.primaryButton.isVisible = mine?.isHost == true
        b.primaryButton.setText(R.string.guandan_start_room)
        b.primaryButton.setOnClickListener { act { room = api.matchRoomStart(r.id).data } }
        b.leaveButton.isVisible = true
        b.leaveButton.setOnClickListener { act { room = api.matchRoomLeave(r.id).data } }
    }

    private fun renderParty(p: MatchParty) {
        val b = binding
        b.statusText.setText(R.string.guandan_party_title)
        b.membersText.isVisible = true
        b.membersText.text = partyLines(p)
        val mine = p.members.firstOrNull { it.isMe }
        val leader = mine?.isLeader == true
        b.inviteButton.isVisible = leader
        b.inviteButton.setText(R.string.guandan_invite_peer)
        b.inviteButton.setOnClickListener { inviteToParty(p) }
        b.readyButton.isVisible = true
        b.readyButton.setText(if (mine?.ready == true) R.string.guandan_unready else R.string.guandan_ready)
        b.readyButton.setOnClickListener {
            val next = mine?.ready != true
            act { party = api.matchPartyReady(p.id, MatchReadyRequest(next)).data }
        }
        b.primaryButton.isVisible = leader
        b.primaryButton.setText(R.string.guandan_start_queue)
        b.primaryButton.setOnClickListener {
            act { status = api.matchEnqueue(MatchQueueRequest(mode = "PARTY", partyId = p.id)).data }
        }
        b.leaveButton.isVisible = true
        b.leaveButton.setOnClickListener { act { party = api.matchPartyLeave(p.id).data } }
    }

    private fun partyLines(p: MatchParty): String = p.members.joinToString("\n") { m ->
        val name = if (m.isMe) "我" else m.nickname.ifBlank { "好友" }
        val state = when {
            m.status == "INVITED" -> "已邀请，等待加入"
            m.ready -> "已准备"
            else -> "未准备"
        }
        val role = if (m.isLeader) "队长 · " else ""
        "$role$name  $state"
    }

    private fun inviteToParty(p: MatchParty) {
        if (peerId.isBlank()) {
            UgbTip.show(binding.root, R.string.guandan_need_peer)
            return
        }
        act {
            val invited = api.matchPartyInvite(p.id, GomokuInviteRequest(peerUserId = peerId, conversationId = conversationId)).data
            party = invited
            share(invited.inviteText)
        }
    }

    /**
     * 邀请文本由私聊页代发（IM 发送依赖聊天会话上下文）：以 Activity 结果回传。
     * 非私聊入口（无调用方）时复制到剪贴板。
     */
    private fun share(text: String) {
        if (text.isBlank()) return
        if (callingActivity != null && peerId.isNotBlank()) {
            setResult(Activity.RESULT_OK, Intent().putExtra(EXTRA_SHARE_TEXT, text))
            finish()
            return
        }
        val clipboard = getSystemService(Context.CLIPBOARD_SERVICE) as? ClipboardManager
        clipboard?.setPrimaryClip(ClipData.newPlainText("guandan", text))
        UgbTip.show(binding.root, "邀请已复制，可粘贴发给好友")
    }

    companion object {
        private const val POLL_MS = 2000L
        const val EXTRA_CONVERSATION_ID = "conversation_id"
        const val EXTRA_PEER_ID = "peer_id"
        const val EXTRA_JOIN_CODE = "join_code"
        const val EXTRA_PARTY_ID = "party_id"
        const val EXTRA_MIGRATED = "migrated"
        const val EXTRA_SHARE_TEXT = "share_text"

        fun intent(
            context: Context,
            conversationId: String = "",
            peerId: String = "",
            joinCode: String = "",
            partyId: String = "",
            migrated: Boolean = false,
        ): Intent = Intent(context, GuandanLobbyActivity::class.java)
            .putExtra(EXTRA_CONVERSATION_ID, conversationId)
            .putExtra(EXTRA_PEER_ID, peerId)
            .putExtra(EXTRA_JOIN_CODE, joinCode)
            .putExtra(EXTRA_PARTY_ID, partyId)
            .putExtra(EXTRA_MIGRATED, migrated)
    }
}
