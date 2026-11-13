package ge.mo.lin.common.ui

import android.app.Activity
import android.content.Context
import ge.mo.lin.R
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.feature.web.WebViewActivity
import ge.mo.lin.ui.common.UgbDialog

/** 会员权益客户端闸门：未开通则引导开通，禁止继续使用会员功能. */
object VipGate {
    @Volatile
    private var cachedActive: Boolean? = null

    fun openVip(context: Context) {
        WebViewActivity.start(
            context,
            "file:///android_asset/h5/vip.html",
            context.getString(R.string.vip_member_title),
        )
    }

    /** 仅网络成功时更新缓存；失败一律 false（不赠付费权益）. */
    suspend fun isActive(): Boolean {
        val result = runCatching { NetworkModule.api.vipStatus().data.active }
        result.onSuccess { cachedActive = it }
        return result.getOrDefault(false)
    }

    /** 上次成功拉取的会员态；未知则为 null（勿当 true 用）. */
    fun cachedActiveOrNull(): Boolean? = cachedActive

    /** @return true if membership is active; otherwise shows tip / dialog and returns false. */
    suspend fun requireActive(
        activity: Activity,
        messageRes: Int = R.string.vip_gate_required,
        confirmOpen: Boolean = true,
    ): Boolean {
        if (isActive()) return true
        val message = activity.getString(messageRes)
        if (!confirmOpen) {
            UgbTip.show(activity, message)
            return false
        }
        UgbDialog.confirm(
            context = activity,
            title = activity.getString(R.string.vip_gate_title),
            message = message,
            positiveText = activity.getString(R.string.vip_gate_cta),
            negativeText = activity.getString(android.R.string.cancel),
            onPositive = { _ -> openVip(activity) },
        )
        return false
    }

    suspend fun videoAllowed(peerUserId: String): Pair<Boolean, String> {
        val result = runCatching {
            NetworkModule.api.vipVideoAllowed(peerUserId.trim()).data
        }.getOrNull()
        if (result == null) {
            // Fail closed for video: one-side membership is a paid privilege.
            return false to ""
        }
        return result.allowed to result.hint
    }
}
