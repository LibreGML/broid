package ge.mo.lin.wxapi

import android.app.Activity
import android.content.Intent
import android.os.Bundle
import com.tencent.mm.opensdk.constants.ConstantsAPI
import com.tencent.mm.opensdk.modelbase.BaseReq
import com.tencent.mm.opensdk.modelbase.BaseResp
import com.tencent.mm.opensdk.modelpay.PayResp
import com.tencent.mm.opensdk.openapi.IWXAPI
import com.tencent.mm.opensdk.openapi.IWXAPIEventHandler
import com.tencent.mm.opensdk.openapi.WXAPIFactory
import ge.mo.lin.BuildConfig
import ge.mo.lin.feature.mine.WechatPayBridge

/** 微信支付回调页：包名.wxapi.WXPayEntryActivity（微信 SDK 硬约定）。 */
class WXPayEntryActivity : Activity(), IWXAPIEventHandler {
    private lateinit var api: IWXAPI

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        api = WXAPIFactory.createWXAPI(this, BuildConfig.WECHAT_APP_ID, false)
        handleCallbackIntent(intent)
    }

    override fun onNewIntent(intent: Intent?) {
        super.onNewIntent(intent)
        setIntent(intent)
        handleCallbackIntent(intent)
    }

    private fun handleCallbackIntent(callbackIntent: Intent?) {
        val handled = callbackIntent != null && runCatching {
            api.handleIntent(callbackIntent, this)
        }.getOrDefault(false)
        if (!handled) finish()
    }

    override fun onReq(req: BaseReq?) { finish() }

    override fun onResp(resp: BaseResp?) {
        if (resp?.type == ConstantsAPI.COMMAND_PAY_BY_WX) {
            WechatPayBridge.onPayResp((resp as? PayResp)?.prepayId, resp.errCode)
        }
        finish()
    }
}
