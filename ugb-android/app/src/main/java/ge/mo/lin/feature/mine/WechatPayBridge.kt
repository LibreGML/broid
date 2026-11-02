package ge.mo.lin.feature.mine

import android.content.Context
import com.tencent.mm.opensdk.modelpay.PayReq
import com.tencent.mm.opensdk.openapi.WXAPIFactory
import ge.mo.lin.BuildConfig
import ge.mo.lin.common.network.WechatAppPayParams

/** 微信支付调起与结果转发（WXPayEntryActivity → 充值页）。 */
object WechatPayBridge {
    private val resultListener = java.util.concurrent.atomic.AtomicReference<((Int) -> Unit)?>(null)

    fun setResultListener(listener: ((Int) -> Unit)?) {
        resultListener.set(listener)
    }

    fun clearResultListener(listener: (Int) -> Unit) {
        resultListener.compareAndSet(listener, null)
    }

    fun onPayResp(errCode: Int) {
        resultListener.get()?.invoke(errCode)
    }

    fun pay(context: Context, params: WechatAppPayParams): Boolean {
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
        return api.sendReq(req)
    }
}
