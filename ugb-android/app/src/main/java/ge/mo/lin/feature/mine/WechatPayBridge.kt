package ge.mo.lin.feature.mine

import android.content.Context
import com.tencent.mm.opensdk.modelpay.PayReq
import com.tencent.mm.opensdk.openapi.WXAPIFactory
import ge.mo.lin.BuildConfig
import ge.mo.lin.common.network.WechatAppPayParams
import java.util.concurrent.ConcurrentHashMap

/**
 * 微信支付调起与结果转发（WXPayEntryActivity → 发起该笔支付的页面）。
 *
 * 回调按 prepayId 路由给发起这笔支付的监听者，避免多个支付入口（充值页 / 会员 Sheet）
 * 互相覆盖同一个全局槽位，导致 A 页面的支付结果被 B 页面吞掉（#7）。
 */
object WechatPayBridge {
    private val listeners = ConcurrentHashMap<String, (Int) -> Unit>()

    /** 页面销毁 / Sheet 关闭时移除它登记过的所有回调。 */
    fun unregister(listener: (Int) -> Unit) {
        listeners.entries.removeIf { it.value === listener }
    }

    fun onPayResp(prepayId: String?, errCode: Int) {
        val key = prepayId?.takeIf { it.isNotBlank() }
        val listener = if (key != null) {
            listeners.remove(key)
        } else {
            // 极少数微信版本回调不带 prepayId：仅当只有一笔在途支付时才能无歧义地投递。
            listeners.entries.singleOrNull()?.let { listeners.remove(it.key, it.value); it.value }
        }
        listener?.invoke(errCode)
    }

    fun pay(context: Context, params: WechatAppPayParams, onResult: (Int) -> Unit): Boolean {
        if (params.prepayId.isBlank()) return false
        val api = WXAPIFactory.createWXAPI(context, BuildConfig.WECHAT_APP_ID, false)
        if (!api.registerApp(BuildConfig.WECHAT_APP_ID)) return false
        if (!api.isWXAppInstalled) return false
        val req = PayReq().apply {
            appId = params.appId.ifBlank { BuildConfig.WECHAT_APP_ID }
            partnerId = params.partnerId
            prepayId = params.prepayId
            packageValue = params.packageValue.ifBlank { "Sign=WXPay" }
            nonceStr = params.nonceStr
            timeStamp = params.timestamp
            sign = params.sign
        }
        listeners[params.prepayId] = onResult
        val sent = api.sendReq(req)
        if (!sent) listeners.remove(params.prepayId, onResult)
        return sent
    }
}
