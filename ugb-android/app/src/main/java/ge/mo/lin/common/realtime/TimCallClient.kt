package ge.mo.lin.common.realtime

import android.content.Context
import android.util.Log
import com.tencent.cloud.tuikit.engine.call.TUICallEngine
import com.tencent.cloud.tuikit.engine.common.TUICommonDefine
import com.tencent.qcloud.tuikit.tuicallkit.TUICallKit
import io.trtc.tuikit.atomicxcore.api.CompletionHandler
import io.trtc.tuikit.atomicxcore.api.call.CallMediaType
import kotlin.coroutines.resume
import kotlin.coroutines.resumeWithException
import kotlinx.coroutines.suspendCancellableCoroutine

/**
 * 1v1 / multi RTC via Tencent TUICallKit (CallMainActivity UI).
 * Login uses the same TIM UserSig as chat; Call engine is initialized explicitly.
 */
object TimCallClient {

    private const val TAG = "TimCallClient"

    enum class Media { Audio, Video }

    suspend fun startCall(context: Context, peerImUserIds: List<String>, media: Media) {
        ensureCallEngineReady(context)
        val kit = TUICallKit.createInstance(context.applicationContext)
        kit.enableFloatWindow(true)
        kit.enableIncomingBanner(true)
        suspendCancellableCoroutine { cont ->
            val type = if (media == Media.Audio) CallMediaType.Audio else CallMediaType.Video
            kit.calls(
                peerImUserIds,
                type,
                null,
                object : CompletionHandler {
                    override fun onSuccess() {
                        if (cont.isActive) cont.resume(Unit)
                    }

                    override fun onFailure(code: Int, desc: String) {
                        Log.e(TAG, "calls failed code=$code category=${callFailureCategory(code, desc)}")
                        if (cont.isActive) {
                            cont.resumeWithException(IllegalStateException(callFailureMessage(code, desc)))
                        }
                    }
                },
            )
        }
    }

    /** Ensure IM login + CallEngine init, then place a 1v1 call. */
    suspend fun ensureAndCall(context: Context, peerImUserId: String, media: Media) {
        require(peerImUserId.isNotBlank()) { "对方账号无效" }
        TimChatClient.ensureLoggedIn(context)
        startCall(context, listOf(peerImUserId), media)
    }

    private suspend fun ensureCallEngineReady(context: Context) {
        TimChatClient.ensureLoggedIn(context)
        val credential = ge.mo.lin.common.network.NetworkModule.api.imCredential()
        check(credential.configured && credential.userSig.isNotBlank() && credential.sdkAppId.isNotBlank()) {
            "腾讯 IM 服务暂不可用"
        }
        val sdkAppId = credential.sdkAppId.toInt()
        suspendCancellableCoroutine { cont ->
            TUICallEngine.createInstance(context.applicationContext).init(
                sdkAppId,
                credential.userId,
                credential.userSig,
                object : TUICommonDefine.Callback {
                    override fun onSuccess() {
                        Log.i(TAG, "TUICallEngine init ok")
                        if (cont.isActive) cont.resume(Unit)
                    }

                    override fun onError(errCode: Int, errMsg: String?) {
                        Log.e(TAG, "TUICallEngine init failed code=$errCode category=${callFailureCategory(errCode, errMsg.orEmpty())}")
                        if (cont.isActive) cont.resumeWithException(
                            IllegalStateException(callFailureMessage(errCode, errMsg.orEmpty())),
                        )
                    }
                },
            )
        }
    }

}
