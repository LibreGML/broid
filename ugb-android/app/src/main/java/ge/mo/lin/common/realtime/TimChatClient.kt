package ge.mo.lin.common.realtime

import android.content.Context
import android.util.Log
import com.tencent.imsdk.v2.V2TIMAdvancedMsgListener
import com.tencent.imsdk.v2.V2TIMCallback
import com.tencent.imsdk.v2.V2TIMManager
import com.tencent.imsdk.v2.V2TIMMessage
import com.tencent.imsdk.v2.V2TIMMessageReceipt
import com.tencent.imsdk.v2.V2TIMSendCallback
import com.tencent.imsdk.v2.V2TIMUserFullInfo
import ge.mo.lin.common.config.MediaUrl
import io.trtc.tuikit.atomicxcore.api.login.LoginStore
import kotlin.coroutines.resume
import kotlin.coroutines.resumeWithException
import kotlinx.coroutines.delay
import kotlinx.coroutines.withTimeout
import kotlinx.coroutines.TimeoutCancellationException
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.SharedFlow
import kotlinx.coroutines.flow.asSharedFlow
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import kotlinx.coroutines.suspendCancellableCoroutine
import org.json.JSONObject

/**
 * Thin TIM C2C/Group send/receive bridge. UI stays in ChatActivity;
 * transport is 100% Tencent IM. CloudCustomData carries ugb-server envelope.
 *
 * TIM listener is process-global and never torn down by ChatActivity so the
 * message tab can refresh unread badges from real inbound traffic.
 */
object TimChatClient {

    private const val TAG = "TimChatClient"
    const val TYPE_TYPING = "ugb_typing"

    data class Incoming(
        val peerImUserId: String,
        val text: String,
        val msgType: String,
        val mediaUrl: String?,
        val envelopeJson: String?,
        val timMsgId: String?,
        val isGroup: Boolean,
        val groupId: String?,
    )

    fun interface IncomingListener {
        fun onMessage(msg: Incoming)
    }

    fun interface ReceiptListener {
        fun onReceipts(peerImUserId: String, timestamp: Long)
    }

    fun interface RevokedListener {
        fun onRevoked()
    }

    @Volatile private var msgListener: V2TIMAdvancedMsgListener? = null
    @Volatile private var sessionIncoming: IncomingListener? = null
    @Volatile private var sessionReceipt: ReceiptListener? = null
    @Volatile private var sessionRevoked: RevokedListener? = null
    @Volatile private var appContext: Context? = null

    private val loginMutex = Mutex()

    private val mutableInbound = MutableSharedFlow<Incoming>(extraBufferCapacity = 16)
    /** 任意新消息（含群）；消息列表订阅后拉取 /api/conversations 刷新 unreadCount。 */
    val inboundMessages: SharedFlow<Incoming> = mutableInbound.asSharedFlow()

    private fun installHubIfNeeded() {
        if (msgListener != null) return
        val listener = object : V2TIMAdvancedMsgListener() {
            override fun onRecvNewMessage(msg: V2TIMMessage?) {
                if (msg == null) return
                val incoming = mapIncoming(msg)
                // typing 信令不进全局 hub，避免消息 Tab / 角标无谓刷新
                if (!incoming.msgType.equals(TYPE_TYPING, ignoreCase = true)) {
                    mutableInbound.tryEmit(incoming)
                }
                sessionIncoming?.onMessage(incoming)
            }

            override fun onRecvMessageReadReceipts(receiptList: MutableList<V2TIMMessageReceipt>?) {
                receiptList.orEmpty().forEach { r ->
                    val user = r.userID ?: return@forEach
                    sessionReceipt?.onReceipts(user, r.timestamp)
                }
            }

            override fun onRecvMessageRevoked(msgID: String?) {
                sessionRevoked?.onRevoked()
            }
        }
        msgListener = listener
        V2TIMManager.getMessageManager().addAdvancedMsgListener(listener)
    }

    /** ChatActivity 会话级回调；不拆除全局 hub，离开聊天只清 session。 */
    fun ensureListener(
        onIncoming: IncomingListener,
        onReceipt: ReceiptListener? = null,
        onRevoked: RevokedListener? = null,
    ) {
        installHubIfNeeded()
        sessionIncoming = onIncoming
        sessionReceipt = onReceipt
        sessionRevoked = onRevoked
    }

    fun clearListener() {
        sessionIncoming = null
        sessionReceipt = null
        sessionRevoked = null
    }

    /** 消息 Tab 等：确保 hub 已挂，即使尚未进入聊天页也能收推送。 */
    fun ensureHub() {
        installHubIfNeeded()
    }

    suspend fun sendTextC2C(peerImUserId: String, text: String, cloudCustomData: String): String =
        sendMessage(
            V2TIMManager.getMessageManager().createTextMessage(text).also {
                it.cloudCustomData = cloudCustomData
            },
            peerImUserId,
            null,
        )

    suspend fun sendCustomC2C(peerImUserId: String, data: ByteArray, description: String, cloudCustomData: String): String {
        val msg = V2TIMManager.getMessageManager().createCustomMessage(data, description, null)
        msg.cloudCustomData = cloudCustomData
        return sendMessage(msg, peerImUserId, null)
    }

    /**
     * 「正在输入」信令：不计未读、不改会话最后一条；失败由调用方静默忽略。
     * @param state `start` | `stop`
     */
    suspend fun sendTypingC2C(peerImUserId: String, conversationId: String, state: String): String {
        val payload = JSONObject()
            .put("type", TYPE_TYPING)
            .put("state", state)
            .put("cid", conversationId)
            .toString()
            .toByteArray(Charsets.UTF_8)
        val msg = V2TIMManager.getMessageManager().createCustomMessage(payload, TYPE_TYPING, null)
        msg.setExcludedFromUnreadCount(true)
        msg.setExcludedFromLastMessage(true)
        return sendMessage(
            msg,
            peerImUserId,
            null,
            priority = V2TIMMessage.V2TIM_PRIORITY_LOW,
        )
    }

    suspend fun sendImageC2C(peerImUserId: String, localPath: String, cloudCustomData: String): String {
        val msg = V2TIMManager.getMessageManager().createImageMessage(localPath)
        msg.cloudCustomData = cloudCustomData
        return sendMessage(msg, peerImUserId, null)
    }

    suspend fun sendSoundC2C(peerImUserId: String, localPath: String, durationSec: Int, cloudCustomData: String): String {
        val msg = V2TIMManager.getMessageManager().createSoundMessage(localPath, durationSec)
        msg.cloudCustomData = cloudCustomData
        return sendMessage(msg, peerImUserId, null)
    }

    suspend fun markC2CRead(peerImUserId: String) = suspendCancellableCoroutine { cont ->
        V2TIMManager.getMessageManager().markC2CMessageAsRead(
            peerImUserId,
            object : V2TIMCallback {
                override fun onSuccess() {
                    if (cont.isActive) cont.resume(Unit)
                }

                override fun onError(code: Int, desc: String?) {
                    if (cont.isActive) cont.resumeWithException(IllegalStateException("消息已读同步失败（$code）"))
                }
            },
        )
    }

    suspend fun sendReadReceipts(messages: List<V2TIMMessage>) = suspendCancellableCoroutine { cont ->
        if (messages.isEmpty()) {
            cont.resume(Unit)
            return@suspendCancellableCoroutine
        }
        V2TIMManager.getMessageManager().sendMessageReadReceipts(
            ArrayList(messages),
            object : V2TIMCallback {
                override fun onSuccess() {
                    if (cont.isActive) cont.resume(Unit)
                }

                override fun onError(code: Int, desc: String?) {
                    // Receipt may be disabled in console; don't block UX.
                    if (cont.isActive) cont.resume(Unit)
                }
            },
        )
    }

    private suspend fun sendMessage(
        message: V2TIMMessage,
        userId: String?,
        groupId: String?,
        priority: Int = V2TIMMessage.V2TIM_PRIORITY_NORMAL,
    ): String {
        // 发前再确认一次真实 TIM 登录态，避免 LoginStore 有缓存但 SDK 未就绪。
        appContext?.let { ctx ->
            runCatching { ensureLoggedIn(ctx) }
        }
        val ctx = appContext ?: return sendMessageOnce(message, userId, groupId, priority)
        var attempt = 0
        return sendWithCredentialRecovery(
            send = {
                attempt++
                Log.i(TAG, "credential-recovery stage=send attempt=$attempt")
                sendMessageOnce(message, userId, groupId, priority)
            },
            refresh = {
                Log.i(TAG, "credential-recovery stage=refresh_begin")
                ensureLoggedIn(ctx, force = true)
                Log.i(TAG, "credential-recovery stage=refresh_ready")
            },
        )
    }

    private suspend fun sendMessageOnce(
        message: V2TIMMessage,
        userId: String?,
        groupId: String?,
        priority: Int = V2TIMMessage.V2TIM_PRIORITY_NORMAL,
    ): String =
        suspendCancellableCoroutine { cont ->
            // Do NOT set isNeedReadReceipt: requires TIM Premium (error 7013) and
            // blocks the entire send on standard edition. Read state uses markC2C +
            // ugb-server /read + CallbackAfterMsgReport instead.
            val status = V2TIMManager.getInstance().loginStatus
            Log.i(
                TAG,
                "send begin user=$userId group=$groupId status=$status customLen=${message.cloudCustomData?.length ?: 0}",
            )
            V2TIMManager.getMessageManager().sendMessage(
                message,
                userId,
                groupId,
                priority,
                false,
                null,
                object : V2TIMSendCallback<V2TIMMessage> {
                    override fun onProgress(progress: Int) = Unit
                    override fun onSuccess(t: V2TIMMessage?) {
                        Log.i(TAG, "send ok msgId=${t?.msgID}")
                        if (cont.isActive) cont.resume(t?.msgID.orEmpty())
                    }

                    override fun onError(code: Int, desc: String?) {
                        Log.e(TAG, "send fail code=$code")
                        if (cont.isActive) {
                            cont.resumeWithException(TimSendException(code, desc.orEmpty()))
                        }
                    }
                },
            )
        }

    private fun mapIncoming(msg: V2TIMMessage): Incoming {
        val custom = msg.cloudCustomData
        var text = msg.textElem?.text.orEmpty()
        var mediaUrl: String? = null
        var type = "TEXT"
        when (msg.elemType) {
            V2TIMMessage.V2TIM_ELEM_TYPE_IMAGE -> {
                type = "IMAGE"
                mediaUrl = msg.imageElem?.imageList?.firstOrNull()?.url
                if (text.isBlank()) text = mediaUrl.orEmpty()
            }
            V2TIMMessage.V2TIM_ELEM_TYPE_SOUND -> {
                type = "AUDIO"
                mediaUrl = msg.soundElem?.path
                if (text.isBlank()) text = mediaUrl.orEmpty()
            }
            V2TIMMessage.V2TIM_ELEM_TYPE_CUSTOM -> {
                val raw = msg.customElem?.data?.toString(Charsets.UTF_8).orEmpty()
                runCatching {
                    val o = JSONObject(raw)
                    val customType = o.optString("type", "TEXT")
                    when {
                        customType.equals("ugb_gift", ignoreCase = true) ||
                            customType.equals("GIFT", ignoreCase = true) -> {
                            type = "GIFT"
                            val name = o.optString("giftName").ifBlank { "礼物" }
                            val count = o.optInt("giftCount", 1).coerceAtLeast(1)
                            text = "[礼物] ${name}×$count"
                        }
                        customType.equals(TYPE_TYPING, ignoreCase = true) -> {
                            type = TYPE_TYPING
                            // text 承载 start|stop，供 ChatActivity 短路处理
                            text = o.optString("state", "start").ifBlank { "start" }
                        }
                        else -> {
                            type = customType
                            text = o.optString("text", text)
                            mediaUrl = o.optString("url").ifBlank { null }
                        }
                    }
                }
            }
        }
        // Prefer our server URLs from envelope content if present later in UI layer.
        val isGroup = msg.groupID?.isNotBlank() == true
        return Incoming(
            peerImUserId = if (isGroup) msg.sender.orEmpty() else msg.userID.orEmpty(),
            text = text,
            msgType = type,
            mediaUrl = mediaUrl,
            envelopeJson = custom,
            timMsgId = msg.msgID,
            isGroup = isGroup,
            groupId = msg.groupID,
        )
    }

    /**
     * 确保 TIM SDK 真正处于已登录态。
     * 不能只看 LoginStore.userID：登录过程中/弱网时会出现「有 userId 但 SDK 仍是 not login(6014)」。
     */
    suspend fun ensureLoggedIn(context: Context, force: Boolean = false) {
        appContext = context.applicationContext
        loginMutex.withLock {
            val status = V2TIMManager.getInstance().loginStatus
            val storeUser = LoginStore.shared.loginState.loginUserInfo.value?.userID
            if (!force &&
                status == V2TIMManager.V2TIM_STATUS_LOGINED &&
                !storeUser.isNullOrBlank()
            ) {
                Log.i(TAG, "already logged in status=$status")
                return
            }
            val api = ge.mo.lin.common.network.NetworkModule.api
            val credential = api.imCredential()
            check(credential.configured && credential.userSig.isNotBlank() && credential.sdkAppId.isNotBlank()) {
                "腾讯 IM 服务暂不可用"
            }
            // 若 Store 残留旧账号而 SDK 未就绪，仍走正式 login。
            if (!force &&
                status == V2TIMManager.V2TIM_STATUS_LOGINED &&
                storeUser == credential.userId
            ) {
                Log.i(TAG, "credential matches logged-in session")
                return
            }
            Log.i(TAG, "login begin force=$force prevStatus=$status stage=credential_ready")
            val gateway = TencentRealtimeGateway(context.applicationContext)
            try {
                withTimeout(20_000L) {
                    // AtomicX 4.3.0.25 login always forwards the supplied signature to V2TIM
                    // and updates LoginStore state. Recovery needs no preceding logout.
                    gateway.login(
                        RealtimeCredential(
                            credential.sdkAppId.toInt(),
                            credential.userId,
                            credential.userSig,
                        ),
                    )
                }
            } catch (timeout: TimeoutCancellationException) {
                Log.w(TAG, "login recovery stage=login_timeout force=$force status=${V2TIMManager.getInstance().loginStatus}")
                throw IllegalStateException("腾讯 IM 登录超时，请稍后重试", timeout)
            } catch (error: Exception) {
                Log.w(TAG, "login recovery stage=login_failed force=$force type=${error.javaClass.simpleName}")
                throw error
            }
            var waits = 0
            while (
                V2TIMManager.getInstance().loginStatus != V2TIMManager.V2TIM_STATUS_LOGINED &&
                waits < 50
            ) {
                delay(100)
                waits++
            }
            val finalStatus = V2TIMManager.getInstance().loginStatus
            check(finalStatus == V2TIMManager.V2TIM_STATUS_LOGINED) {
                "TIM 登录未完成(status=$finalStatus)，请稍后重试"
            }
            Log.i(TAG, "login done force=$force status=$finalStatus waits=${waits * 100}ms")
            runCatching { syncSelfProfileFromServer() }
                .onFailure { Log.w(TAG, "self profile sync skipped: ${it.message}") }
        }
    }

    /**
     * 把 /me 头像与昵称推到 TIM FaceUrl，保证通话/会话侧与资料页一致。
     * 失败不影响主流程。
     */
    suspend fun syncSelfProfileFromServer() {
        val me = ge.mo.lin.common.network.NetworkModule.api.currentUser()
        syncSelfInfo(me.nickname, me.avatarUrl)
    }

    fun syncSelfInfo(nickname: String?, avatarUrl: String?) {
        if (V2TIMManager.getInstance().loginStatus != V2TIMManager.V2TIM_STATUS_LOGINED) return
        val resolved = MediaUrl.resolve(avatarUrl).orEmpty()
        val info = V2TIMUserFullInfo()
        if (!nickname.isNullOrBlank()) info.setNickname(nickname)
        if (resolved.isNotBlank()) info.setFaceUrl(resolved)
        V2TIMManager.getInstance().setSelfInfo(info, object : V2TIMCallback {
            override fun onSuccess() {
                Log.i(TAG, "self face/nick synced")
            }

            override fun onError(code: Int, desc: String?) {
                Log.w(TAG, "self face sync fail code=$code desc=$desc")
            }
        })
        val ctx = appContext ?: return
        runCatching {
            com.tencent.qcloud.tuikit.tuicallkit.TUICallKit.createInstance(ctx)
                .setSelfInfo(nickname, resolved.ifBlank { null }, null)
        }
    }

    /** Derive peer TIM account from self wire id (`{generation}_u_{id}`). */
    fun peerWireUserId(selfWireUserId: String, peerBusinessUserId: String): String {
        val gen = selfWireUserId.substringBefore("_u_")
        require(gen.isNotBlank() && peerBusinessUserId.isNotBlank()) { "IM 账号无效" }
        return "${gen}_u_$peerBusinessUserId"
    }
}
