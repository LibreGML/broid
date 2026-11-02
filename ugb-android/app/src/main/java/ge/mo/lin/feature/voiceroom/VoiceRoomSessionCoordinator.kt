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
    private var active: ActiveSession? = null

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
        active?.let { current ->
            if (current.roomId == roomId) return EnterResult.Ready(current.snapshot)
        }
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

    /** Idempotent exit. Owner room-closing arrives with the in-room UI increment. */
    suspend fun exit() {
        mutex.withLock {
            val current = active ?: return
            active = null
            try {
                repository.leave(current.roomId)
            } catch (throwable: Throwable) {
                Log.w(TAG, "voice room leave compensation failed type=${throwable.javaClass.simpleName}")
            }
        }
    }

    private suspend fun compensate(roomId: String) {
        active = null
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

    fun exitAsync() {
        exitScope.launch { coordinator?.exit() }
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
