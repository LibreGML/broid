package ge.mo.lin.common.realtime

import android.content.Context
import android.util.Log
import com.tencent.imsdk.v2.V2TIMManager
import io.trtc.tuikit.atomicxcore.api.CompletionHandler
import io.trtc.tuikit.atomicxcore.api.login.LoginStore
import kotlin.coroutines.resume
import kotlin.coroutines.resumeWithException
import kotlinx.coroutines.suspendCancellableCoroutine
import java.util.concurrent.atomic.AtomicLong

class TencentRealtimeGateway(private val context: Context) : RealtimeGateway {

    private var sdkAppId: Int = 0

    override val isLoggedIn: Boolean
        get() = sdkAppId > 0 && V2TIMManager.getInstance().loginStatus == V2TIMManager.V2TIM_STATUS_LOGINED

    override suspend fun login(credential: RealtimeCredential) {
        val operation = nextOperation.incrementAndGet()
        Log.i(TAG, "tim-auth op=$operation stage=login_begin status=${V2TIMManager.getInstance().loginStatus}")
        suspendCancellableCoroutine { continuation ->
            continuation.invokeOnCancellation { cause ->
                Log.w(TAG, "tim-auth op=$operation stage=login_cancel type=${cause?.javaClass?.simpleName.orEmpty()}")
            }
            LoginStore.shared.login(
                context.applicationContext,
                credential.sdkAppId,
                credential.userId,
                credential.userSig,
                object : CompletionHandler {
                    override fun onSuccess() {
                        sdkAppId = credential.sdkAppId
                        Log.i(TAG, "tim-auth op=$operation stage=login_success active=${continuation.isActive} status=${V2TIMManager.getInstance().loginStatus}")
                        if (continuation.isActive) continuation.resume(Unit)
                    }

                    override fun onFailure(code: Int, desc: String) {
                        sdkAppId = 0
                        Log.w(TAG, "tim-auth op=$operation stage=login_failure code=$code active=${continuation.isActive}")
                        if (continuation.isActive) continuation.resumeWithException(RealtimeLoginException(code, desc))
                    }
                },
            )
        }
    }

    override suspend fun logout() {
        val operation = nextOperation.incrementAndGet()
        Log.i(TAG, "tim-auth op=$operation stage=logout_begin status=${V2TIMManager.getInstance().loginStatus}")
        suspendCancellableCoroutine { continuation ->
            continuation.invokeOnCancellation { cause ->
                Log.w(TAG, "tim-auth op=$operation stage=logout_cancel type=${cause?.javaClass?.simpleName.orEmpty()}")
            }
            LoginStore.shared.logout(object : CompletionHandler {
                override fun onSuccess() {
                    sdkAppId = 0
                    Log.i(TAG, "tim-auth op=$operation stage=logout_success active=${continuation.isActive}")
                    if (continuation.isActive) continuation.resume(Unit)
                }

                override fun onFailure(code: Int, desc: String) {
                    Log.w(TAG, "tim-auth op=$operation stage=logout_failure code=$code active=${continuation.isActive}")
                    if (continuation.isActive) continuation.resumeWithException(RealtimeLoginException(code, desc))
                }
            })
        }
    }

    private companion object {
        const val TAG = "UgbRealtimeAuth"
        val nextOperation = AtomicLong()
    }
}

@Suppress("UNUSED_PARAMETER")
class RealtimeLoginException(val code: Int, description: String) :
    IllegalStateException("即时通信登录失败（$code）")
