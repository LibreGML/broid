package ge.mo.lin.feature.voiceroom

import android.content.Context
import android.util.Log
import ge.mo.lin.common.data.PartyRoomRepository
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.network.PartyRoomSession
import ge.mo.lin.common.realtime.RealtimeCredential
import ge.mo.lin.common.realtime.RealtimeGateway
import ge.mo.lin.common.realtime.TencentRealtimeGateway
import com.trtc.uikit.livekit.voiceroom.VoiceRoomKit
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.NonCancellable
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import kotlinx.coroutines.withContext

/** Opens the live-room UI once the business session is established. E4 supplies the TUILiveKit implementation. */
fun interface VoiceRoomOpener {
    suspend fun open(roomId: String, title: String)
}

/**
 * Serializes every enter/exit for a voice room and owns the joined state at
 * process level, so Activity recreation never drops or duplicates a session.
 * Any failure after a successful join compensates with an idempotent leave.
 */
class VoiceRoomSessionCoordinator(
    private val repository: PartyRoomRepository,
    private val realtime: RealtimeGateway,
    private val credentials: suspend () -> RealtimeCredential,
) {
    private val mutex = Mutex()
    @Volatile private var active: ActiveSession? = null

    /** 麦克风在最小化那一刻的状态，用于「回到房间」悬浮条展示。 */
    enum class MicState { ON, MUTED, OFF_SEAT }

    /** 已最小化（页面收起但仍在房内）的房间；全局唯一状态源，主壳悬浮条订阅它（#22）。 */
    data class MinimizedRoom(
        val roomId: String,
        val title: String,
        val coverUrl: String,
        val category: String,
        val mic: MicState,
    )

    private val minimizedFlow = MutableStateFlow<MinimizedRoom?>(null)
    val minimizedRoom: StateFlow<MinimizedRoom?> = minimizedFlow.asStateFlow()


    /** 收起房间页但保留会话；仅对当前已进入的房间生效。 */
    fun minimize(room: MinimizedRoom): Boolean {
        if (active?.roomId != room.roomId) return false
        minimizedFlow.value = room
        return true
    }

    /** 重新打开房间页时调用：悬浮条消失。 */
    fun restore(roomId: String) {
        if (minimizedFlow.value?.roomId == roomId) minimizedFlow.value = null
    }

    fun isMinimized(roomId: String): Boolean = minimizedFlow.value?.roomId == roomId

    /** UI hook; leave it unset until the TUILiveKit UI increment lands. */
    var opener: VoiceRoomOpener? = null

    val activeRoomId: String?
        get() = active?.roomId

    sealed interface EnterResult {
        data class Ready(val snapshot: PartyRoomSession) : EnterResult
        data class Unavailable(val message: String) : EnterResult
        data class Failed(val message: String) : EnterResult
        data class PasswordRequired(val message: String) : EnterResult
    }

    private class ActiveSession(val roomId: String, val snapshot: PartyRoomSession)

    suspend fun enter(roomId: String, title: String, password: String? = null): EnterResult = mutex.withLock {
        val previous = active
        if (previous?.roomId == roomId) return EnterResult.Ready(previous.snapshot)
        // 先进 B 房；B 被拒（密码/权限）时保留 A 房会话与悬浮条，不能先离开 A。
        val joined = try {
            repository.join(roomId, password)
        } catch (cancelled: CancellationException) {
            throw cancelled
        } catch (throwable: Throwable) {
            if (ApiErrorMapper.reason(throwable) == "PARTY_ROOM_FORBIDDEN") {
                return EnterResult.PasswordRequired(joinFailureMessage(throwable))
            }
            return EnterResult.Failed(joinFailureMessage(throwable))
        }
        if (previous != null) {
            // 最小化着 A 房又成功进 B 房：离开 A，同一时间只保留一个房间会话。
            active = null
            minimizedFlow.value = null
            withContext(NonCancellable) { leaveQuietly(previous.roomId, closeIfRejected = false) }
        }
        try {
            // IM/RTC login is best-effort. Never call VoiceRoomKit.enterRoom when login
            // failed — TUIKit shows a blocking toast「未登录,请调用 Login 接口」that
            // covers the business seat UI (esp. under 70398 account-quota).
            val realtimeReady = runCatching {
                val credential = credentials()
                realtime.login(credential)
                true
            }.getOrElse { throwable ->
                if (throwable is CancellationException) throw throwable
                Log.w(TAG, "realtime login skipped type=${throwable.javaClass.simpleName}")
                false
            }
            val session = ActiveSession(roomId, joined)
            active = session
            if (realtimeReady) {
                opener?.let { hook ->
                    try {
                        hook.open(roomId, title)
                    } catch (throwable: Throwable) {
                        if (throwable is CancellationException) throw throwable
                        Log.w(TAG, "voice room opener failed type=${throwable.javaClass.simpleName}")
                    }
                }
            }
            return EnterResult.Ready(joined)
        } catch (cancelled: CancellationException) {
            compensate(roomId)
            throw cancelled
        } catch (throwable: Throwable) {
            // 业务进房已成功：实时层失败不挡麦位/公屏 UI 壳。
            Log.w(TAG, "post-join setup failed type=${throwable.javaClass.simpleName}")
            active = ActiveSession(roomId, joined)
            EnterResult.Ready(joined)
        }
    }

    /**
     * Idempotent exit. [closeIfRejected]：悬浮条上点关闭时，房主 leave 会被拒（409），
     * 此时改走 close，避免房间一直 OPEN（与旧悬浮条行为一致）。
     */
    suspend fun exit(closeIfRejected: Boolean = false) {
        mutex.withLock {
            // 退房即销毁「回到房间」胶囊：minimizedRoom 变 null，主壳订阅会立刻隐藏
            minimizedFlow.value = null
            val current = active ?: return
            active = null
            leaveQuietly(current.roomId, closeIfRejected)
        }
    }

    private suspend fun leaveQuietly(roomId: String, closeIfRejected: Boolean) {
        try {
            repository.leave(roomId)
        } catch (cancelled: CancellationException) {
            throw cancelled
        } catch (throwable: Throwable) {
            Log.w(TAG, "voice room leave compensation failed type=${throwable.javaClass.simpleName}")
            if (closeIfRejected) {
                runCatching { repository.close(roomId) }
                    .onFailure { Log.w(TAG, "voice room close failed type=${it.javaClass.simpleName}") }
            }
        }
    }

    private suspend fun compensate(roomId: String) {
        active = null
        minimizedFlow.value = null
        withContext(NonCancellable) {
            try {
                repository.leave(roomId)
            } catch (throwable: Throwable) {
                Log.w(TAG, "voice room leave compensation failed type=${throwable.javaClass.simpleName}")
            }
        }
    }

    private fun joinFailureMessage(throwable: Throwable): String =
        ApiErrorMapper.message(throwable).ifBlank { throwable.message.orEmpty().ifBlank { "进入房间失败" } }

    private fun openFailureMessage(throwable: Throwable): String =
        ApiErrorMapper.message(throwable).ifBlank { throwable.message.orEmpty().ifBlank { "语音服务暂未配置" } }

    private companion object {
        const val TAG = "ugb-voiceroom"
    }
}

/**
 * Process-wide singletons so rapid Activity recreation shares one coordinator,
 * one realtime gateway and one exit scope.
 */
object VoiceRoomSessionModule {
    private val exitScope = CoroutineScope(SupervisorJob() + Dispatchers.IO)

    @Volatile private var gateway: RealtimeGateway? = null
    @Volatile private var coordinator: VoiceRoomSessionCoordinator? = null

    fun gateway(context: Context): RealtimeGateway =
        gateway ?: TencentRealtimeGateway(context.applicationContext).also { gateway = it }

    fun coordinator(context: Context): VoiceRoomSessionCoordinator =
        coordinator ?: VoiceRoomSessionCoordinator(
            repository = PartyRoomRepository(),
            realtime = gateway(context),
            credentials = ::requestCredentials,
        ).also { instance ->
            val appContext = context.applicationContext
            instance.opener = VoiceRoomOpener { roomId, _ ->
                // The TUIKit voice-room activity drives engine join, seat grid,
                // barrage and gift views from the business JOIN behavior.
                VoiceRoomKit.createInstance(appContext).enterRoom(roomId)
            }
            coordinator = instance
        }

    fun exitAsync(closeIfRejected: Boolean = false) {
        exitScope.launch { coordinator?.exit(closeIfRejected) }
    }

    /** 只退指定房间：页面从未进过房时绝不能退出别人（悬浮条）的会话。 */
    fun exitAsyncFor(roomId: String, closeIfRejected: Boolean = false) {
        exitScope.launch {
            val instance = coordinator ?: return@launch
            if (instance.activeRoomId != roomId) return@launch
            instance.exit(closeIfRejected)
        }
    }

    /**
     * 可等待的退房：等 leave 真正完成后再返回。
     *
     * 「退出房间」必须先退房再关页面。若只派发到 [exitScope] 就立刻 finish，
     * 退房请求可能还没发出进程就被回收，人其实还在房内，服务端也没收到 leave。
     */
    suspend fun exitAndWait(onlyRoomId: String? = null, closeIfRejected: Boolean = false) {
        val instance = coordinator ?: return
        if (onlyRoomId != null && instance.activeRoomId != onlyRoomId) return
        instance.exit(closeIfRejected)
    }

    /** Fetches a fresh UserSig from ugb-server; never generates or caches credentials locally. */
    private suspend fun requestCredentials(): RealtimeCredential {
        val credential = NetworkModule.api.imCredential()
        check(credential.configured && credential.userSig.isNotBlank() && credential.sdkAppId.isNotBlank()) {
            "语音服务暂未配置"
        }
        return RealtimeCredential(credential.sdkAppId.toInt(), credential.userId, credential.userSig)
    }
}
