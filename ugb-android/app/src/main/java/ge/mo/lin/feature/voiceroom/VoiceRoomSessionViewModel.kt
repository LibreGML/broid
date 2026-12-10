package ge.mo.lin.feature.voiceroom

import android.app.Application
import androidx.lifecycle.AndroidViewModel
import androidx.lifecycle.viewModelScope
import ge.mo.lin.common.data.GiftRepository
import ge.mo.lin.common.data.PartyRoomRepository
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.GiftItem
import ge.mo.lin.common.network.GiftSendResult
import ge.mo.lin.common.network.PartyHandItem
import ge.mo.lin.common.network.PartyRoom
import ge.mo.lin.common.network.PartyRoomEvent
import ge.mo.lin.common.network.PartyRoomSession
import ge.mo.lin.common.network.PartySeatItem
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asSharedFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.isActive
import kotlinx.coroutines.launch

/**
 * Renders the voice-room business session: join state, seat grid data and the
 * seat/hand actions. The joined session itself lives in the process-wide
 * coordinator, so rotation never re-joins or mis-leaves.
 */
class VoiceRoomSessionViewModel(application: Application) : AndroidViewModel(application) {
    private val coordinator = VoiceRoomSessionModule.coordinator(application)

    /** 本页是否成功进过房；只有进过房，页面销毁时才应该离开房间。 */
    private var joinedOnce = false

    /** 本页是否由「退出房间」触发销毁；为真时 onCleared 必须退房，绝不保留悬浮胶囊。 */
    private var quitRequested = false
    private val repository = PartyRoomRepository()
    private val giftRepository = GiftRepository()
    private val mutableState = MutableStateFlow<VoiceRoomSessionUiState>(VoiceRoomSessionUiState.Entering)
    val state = mutableState.asStateFlow()
    private val mutableGifts = MutableStateFlow<List<GiftItem>>(emptyList())
    val gifts = mutableGifts.asStateFlow()
    private val mutableEvents = MutableSharedFlow<VoiceRoomSessionEvent>(extraBufferCapacity = 8)
    val events = mutableEvents.asSharedFlow()
    private var started = false
    private var roomId = ""
    private var pollJob: Job? = null
    private var refreshJob: Job? = null
    private var refreshBackoffMs = 0L
    /** 清屏后公屏列表为空，轮询仍从此事件 ID 之后拉取，避免历史消息回填。 */
    private var feedCursorAfterClear: String? = null
    /** 房主进房若未在麦上，自动占主持位一次（对齐 CUCU 建房即上麦）。 */
    private var hostSeatAutoTried = false

    fun start(roomId: String, title: String) {
        if (started) return
        started = true
        this.roomId = roomId
        enter(roomId, title)
    }

    fun retry() {
        val current = mutableState.value
        if (current is VoiceRoomSessionUiState.PasswordRequired) {
            mutableState.value = current.copy(promptPending = true)
        } else if (current !is VoiceRoomSessionUiState.Entering && current !is VoiceRoomSessionUiState.Ready) {
            enter(roomId, "")
        }
    }

    fun consumePasswordPrompt() {
        val current = mutableState.value as? VoiceRoomSessionUiState.PasswordRequired ?: return
        mutableState.value = current.copy(promptPending = false)
    }

    fun submitPassword(password: String) {
        if (mutableState.value is VoiceRoomSessionUiState.PasswordRequired && password.isNotBlank()) {
            enter(roomId, "", password)
        }
    }

    private fun enter(roomId: String, title: String, password: String? = null) {
        mutableState.value = VoiceRoomSessionUiState.Entering
        viewModelScope.launch {
            when (val result = coordinator.enter(roomId, title, password)) {
                is VoiceRoomSessionCoordinator.EnterResult.Ready -> {
                    joinedOnce = true
                    mutableState.value =
                        VoiceRoomSessionUiState.Ready(result.snapshot, emptyList(), emptyList(), emptyList())
                    loadRoomInfo()
                    startPolling()
                }
                is VoiceRoomSessionCoordinator.EnterResult.Unavailable ->
                    mutableState.value = VoiceRoomSessionUiState.Unavailable(result.message)
                is VoiceRoomSessionCoordinator.EnterResult.Failed ->
                    mutableState.value = VoiceRoomSessionUiState.Failed(result.message)
                is VoiceRoomSessionCoordinator.EnterResult.PasswordRequired ->
                    mutableState.value = VoiceRoomSessionUiState.PasswordRequired(result.message)
            }
        }
    }

    /** 房主展示区/公告/在线数：进房后拉一次详情，失败不影响麦位。 */
    private fun loadRoomInfo() {
        viewModelScope.launch {
            runCatching { repository.roomDetail(roomId) }
                .onSuccess { room ->
                    val ready = mutableState.value as? VoiceRoomSessionUiState.Ready ?: return@onSuccess
                    val next = ready.copy(roomInfo = room)
                    mutableState.value = next
                    maybeAutoTakeHostSeat(next)
                }
        }
    }

    /**
     * Polls the room snapshot and public-screen feed while joined. The room
     * has no IM realtime yet (credentials pending), so the public screen runs
     * on this interval; the loop dies with the ViewModel scope.
     */
    private fun startPolling() {
        pollJob?.cancel()
        pollJob = viewModelScope.launch {
            while (isActive) {
                refreshRoom()
                val wait = POLL_INTERVAL_MS + refreshBackoffMs
                delay(wait)
            }
        }
    }

    /** Reloads the seat grid, hand list, wallet and public-screen feed (single-flight). */
    fun refreshRoom() {
        val current = mutableState.value as? VoiceRoomSessionUiState.Ready ?: return
        if (refreshJob?.isActive == true) return
        refreshJob = viewModelScope.launch {
            runCatching {
                val detail = runCatching { repository.roomDetail(roomId) }.getOrNull()
                if (detail != null && !detail.status.equals("OPEN", ignoreCase = true)) {
                    mutableEvents.tryEmit(VoiceRoomSessionEvent.Closed("房间已关闭"))
                    return@launch
                }
                val seats = repository.seats(roomId)
                val hands = repository.hands(roomId)
                val cursor = current.messages.lastOrNull()?.id ?: feedCursorAfterClear
                val feed = repository.events(roomId, cursor)
                val wallet = giftRepository.wallet()
                PollSnapshot(detail, seats.items, hands.items, feed.items, wallet.uBalance())
            }.onSuccess { snap ->
                refreshBackoffMs = 0L
                val ready = mutableState.value as? VoiceRoomSessionUiState.Ready ?: return@onSuccess
                val withInfo = if (snap.detail != null) ready.copy(roomInfo = snap.detail) else ready
                mutableState.value = withInfo.copy(
                    seats = snap.seats,
                    hands = snap.hands,
                    // 并发轮询窗口重叠时按事件 ID 去重，避免公屏重复行。
                    messages = (withInfo.messages + snap.feed).distinctBy(PartyRoomEvent::id).takeLast(MAX_MESSAGES),
                    balance = snap.balance,
                )
                maybeAutoTakeHostSeat(withInfo.copy(seats = snap.seats))
            }.onFailure { throwable ->
                refreshBackoffMs = (refreshBackoffMs * 2).coerceIn(1_000L, 15_000L).let { if (it == 0L) 1_000L else it }
                mutableEvents.tryEmit(VoiceRoomSessionEvent.Message(ApiErrorMapper.message(throwable)))
            }
        }
    }

    private data class PollSnapshot(
        val detail: PartyRoom?,
        val seats: List<PartySeatItem>,
        val hands: List<PartyHandItem>,
        val feed: List<PartyRoomEvent>,
        val balance: Long,
    )

    /** 房主且未占麦时，静默申请 1 号主持位。 */
    private fun maybeAutoTakeHostSeat(state: VoiceRoomSessionUiState.Ready) {
        if (hostSeatAutoTried) return
        val me = ge.mo.lin.common.network.NetworkModule.sessions.userId
        val isOwner = state.snapshot.role.equals("OWNER", ignoreCase = true) ||
            (me.isNotBlank() && state.roomInfo?.ownerUserId == me)
        if (!isOwner) {
            hostSeatAutoTried = true
            return
        }
        val memberId = state.snapshot.memberId
        val alreadyOnSeat = state.seats.any {
            it.occupantMemberId == memberId || it.occupant?.id == memberId
        }
        if (alreadyOnSeat) {
            hostSeatAutoTried = true
            return
        }
        val hostFree = state.seats.firstOrNull { it.seatNo == 1 }?.let { it.occupant == null } ?: true
        if (!hostFree) {
            hostSeatAutoTried = true
            return
        }
        hostSeatAutoTried = true
        viewModelScope.launch {
            runCatching { repository.applySeat(roomId, 1) }
                .onSuccess { refreshRoom() }
        }
    }

    /** Loads the gift catalog once for the panel. */
    fun loadGifts() {
        if (mutableGifts.value.isNotEmpty()) return
        viewModelScope.launch {
            runCatching { giftRepository.giftList() }
                .onSuccess { mutableGifts.value = it }
                .onFailure { throwable ->
                    mutableEvents.tryEmit(VoiceRoomSessionEvent.Message(ApiErrorMapper.message(throwable)))
                }
        }
    }

    fun sendGift(
        gift: GiftItem,
        receiverMemberIds: List<String> = emptyList(),
        count: Int = 1,
    ) = act("") {
        // 成功只播全屏动效，不弹 Tip；失败由 act 统一提示
        sendGiftInternal(gift, receiverMemberIds, count)
    }

    /** Panel-driven send: returns last ledger result for fullscreen SVGA. */
    suspend fun sendGiftForPanel(
        gift: GiftItem,
        receiverMemberIds: List<String> = emptyList(),
        count: Int = 1,
    ): GiftSendResult = sendGiftInternal(gift, receiverMemberIds, count)

    private suspend fun sendGiftInternal(
        gift: GiftItem,
        receiverMemberIds: List<String>,
        count: Int,
    ): GiftSendResult {
        val sendCount = count.coerceAtLeast(1)
        val targets = receiverMemberIds.filter { it.isNotBlank() }.distinct()
        if (targets.isEmpty()) {
            val result = giftRepository.sendGift(roomId, gift.id, count = sendCount)
            val ready = mutableState.value as? VoiceRoomSessionUiState.Ready
            if (ready != null) {
                mutableState.value = ready.copy(balance = result.uBalance())
            }
            emitGiftEffect(gift, result)
            return result
        }
        var last: GiftSendResult? = null
        var okCount = 0
        var firstError: Throwable? = null
        val orderedTargets = targets.sorted()
        val parameters = org.json.JSONArray(listOf(roomId, gift.id, sendCount, orderedTargets)).toString()
        ge.mo.lin.common.security.AssetRequestIds.execute("GIFT_BATCH", parameters) { batchId ->
            for (memberId in orderedTargets) {
                runCatching {
                    giftRepository.sendGift(
                        roomId = roomId,
                        giftId = gift.id,
                        count = sendCount,
                        receiverMemberId = memberId,
                        requestId = ge.mo.lin.common.security.AssetRequestIds.child(batchId, memberId),
                    )
                }.onSuccess { result ->
                    last = result
                    okCount++
                    emitGiftEffect(gift, result)
                }.onFailure { err ->
                    if (firstError == null) firstError = err
                }
            }
        }
        if (okCount == 0) {
            throw firstError ?: IllegalStateException("送礼失败")
        }
        if (firstError != null) {
            mutableEvents.tryEmit(
                VoiceRoomSessionEvent.Message(
                    "部分送礼失败：${ApiErrorMapper.message(firstError!!)}",
                ),
            )
        }
        val ready = mutableState.value as? VoiceRoomSessionUiState.Ready
        val completed = last
        if (ready != null && completed != null) {
            mutableState.value = ready.copy(balance = completed.uBalance())
        }
        return completed ?: GiftSendResult(recordNo = "")
    }

    private fun emitGiftEffect(gift: GiftItem, result: GiftSendResult) {
        mutableEvents.tryEmit(
            VoiceRoomSessionEvent.GiftEffect(
                giftCode = result.giftCode.ifBlank { gift.giftCode },
                animationUrl = result.animationUrl.ifBlank { gift.animationUrl.orEmpty() },
                giftName = result.giftName.ifBlank { gift.name },
                recordNo = result.recordNo,
            ),
        )
    }

    /** 公屏文本弹幕：写审计流，轮询即回显（服务端校验长度/成员）。 */
    fun sendBarrage(text: String) = act("已发送") {
        repository.sendBarrage(roomId, text)
    }

    /** 本地清公屏：仅清空当前列表，后续轮询只追加新事件。 */
    fun clearPublicScreen() {
        val ready = mutableState.value as? VoiceRoomSessionUiState.Ready ?: return
        feedCursorAfterClear = ready.messages.lastOrNull()?.id ?: feedCursorAfterClear
        mutableState.value = ready.copy(messages = emptyList())
    }

    fun applySeat(seatNo: Int) = act("上麦成功") { repository.applySeat(roomId, seatNo) }

    fun leaveSeat(seatNo: Int) = act("已下麦") { repository.leaveSeat(roomId, seatNo) }

    fun raiseHand() = act("已举手，等待房主同意") { repository.raiseHand(roomId) }

    fun cancelHand() = act("已取消举手") { repository.cancelHand(roomId) }

    fun hostMuteSeat(seatNo: Int, muted: Boolean) =
        act(if (muted) "已静音该麦位" else "已解除静音") { repository.hostMuteSeat(roomId, seatNo, muted) }

    fun kickSeat(seatNo: Int) = act("已抱下麦") { repository.kickSeat(roomId, seatNo) }

    fun lockSeat(seatNo: Int, locked: Boolean) =
        act(if (locked) "已锁麦" else "已解锁") { repository.lockSeat(roomId, seatNo, locked) }

    fun approveHand(memberId: String, seatNo: Int) = act("已同意上麦") { repository.approveHand(roomId, memberId, seatNo) }

    fun denyHand(memberId: String) = act("已拒绝") { repository.denyHand(roomId, memberId) }

    /** 收起房间页、保留会话；返回 false 表示尚未进房成功，调用方应按退出处理。 */
    fun minimize(title: String, coverUrl: String, category: String): Boolean {
        val ready = mutableState.value as? VoiceRoomSessionUiState.Ready ?: return false
        val memberId = ready.snapshot.memberId
        val mySeat = ready.seats.firstOrNull { memberId.isNotBlank() && it.occupantMemberId == memberId }
        val mic = when {
            mySeat == null -> VoiceRoomSessionCoordinator.MicState.OFF_SEAT
            mySeat.muted -> VoiceRoomSessionCoordinator.MicState.MUTED
            else -> VoiceRoomSessionCoordinator.MicState.ON
        }
        val info = ready.roomInfo
        return coordinator.minimize(
            VoiceRoomSessionCoordinator.MinimizedRoom(
                roomId = roomId,
                title = info?.title?.takeIf(String::isNotBlank) ?: title,
                coverUrl = info?.coverUrl?.takeIf(String::isNotBlank) ?: coverUrl,
                category = category,
                mic = mic,
            ),
        )
    }

    fun restoreFromMinimized() = coordinator.restore(roomId)

    /**
     * 明确「退出房间」：立即退房、断麦、销毁「回到房间」悬浮胶囊。
     *
     * 与 [minimize] 严格区分：最小化只收起页面、保留会话与悬浮条；
     * 退出必须真的离开，之后想再进只能从房间列表/历史记录重新进入。
     * 这里主动退房而不是等 onCleared 兜底 —— 退房后悬浮条必须立刻消失，
     * 而且不能让服务端「最近访问」记录把胶囊又带回来。
     */
    fun quitRoom(onDone: () -> Unit = {}) {
        quitRequested = true
        viewModelScope.launch {
            // 先清掉最小化态：悬浮条订阅的 minimizedRoom 立刻变 null → 胶囊立即消失
            coordinator.restore(roomId)
            // 等 leave 真正完成再关页面，否则请求可能还没发出进程就被回收
            runCatching { VoiceRoomSessionModule.exitAndWait(onlyRoomId = roomId) }
            onDone()
        }
    }

    fun closeRoom() = act("房间已关闭", finishOnSuccess = true) { repository.closeRoom(roomId) }

    private fun act(successMessage: String, finishOnSuccess: Boolean = false, action: suspend () -> Unit) {
        viewModelScope.launch {
            runCatching { action() }
                .onSuccess {
                    if (finishOnSuccess) {
                        mutableEvents.tryEmit(VoiceRoomSessionEvent.Closed(successMessage))
                    } else {
                        refreshRoom()
                        if (successMessage.isNotBlank()) {
                            mutableEvents.tryEmit(VoiceRoomSessionEvent.Message(successMessage))
                        }
                    }
                }
                .onFailure { throwable ->
                    mutableEvents.tryEmit(VoiceRoomSessionEvent.Message(ApiErrorMapper.message(throwable)))
                }
        }
    }

    override fun onCleared() {
        // A cleared ViewModel means the activity is really finishing; leave the
        // room on a scope that outlives this ViewModel. 最小化时页面也会 finish，
        // 但会话要保留给「回到房间」悬浮条（#22）。
        // 判据是「本页有没有真正进过房」：进 B 房密码错误时退出 B 页，
        // 原先会把悬浮条里 A 的会话也 exit 掉（悬浮条凭空消失）。
        val shouldExit = VoiceRoomLeavePolicy.shouldExitOnCleared(
            joinedOnce = joinedOnce,
            minimizedHere = coordinator.isMinimized(roomId),
            activeRoomId = coordinator.activeRoomId,
            roomId = roomId,
            quitRequested = quitRequested,
        )
        if (shouldExit) VoiceRoomSessionModule.exitAsyncFor(roomId)
    }
}

sealed interface VoiceRoomSessionUiState {
    data object Entering : VoiceRoomSessionUiState
    data class Ready(
        val snapshot: PartyRoomSession,
        val seats: List<PartySeatItem>,
        val hands: List<PartyHandItem>,
        val messages: List<PartyRoomEvent> = emptyList(),
        val balance: Long? = null,
        val roomInfo: PartyRoom? = null,
    ) : VoiceRoomSessionUiState
    data class Unavailable(val message: String) : VoiceRoomSessionUiState
    data class Failed(val message: String) : VoiceRoomSessionUiState
    data class PasswordRequired(val message: String, val promptPending: Boolean = true) : VoiceRoomSessionUiState
}

sealed interface VoiceRoomSessionEvent {
    data class Message(val text: String) : VoiceRoomSessionEvent
    data class Closed(val text: String) : VoiceRoomSessionEvent
    data class GiftEffect(
        val giftCode: String,
        val animationUrl: String,
        val giftName: String,
        val recordNo: String,
    ) : VoiceRoomSessionEvent
}

private const val POLL_INTERVAL_MS = 5_000L
private const val MAX_MESSAGES = 100
