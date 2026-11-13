package ge.mo.lin.feature.mine

import android.app.Activity
import android.view.LayoutInflater
import android.view.View
import androidx.lifecycle.LifecycleOwner
import androidx.lifecycle.lifecycleScope
import com.google.android.material.bottomsheet.BottomSheetBehavior
import com.google.android.material.R as MaterialR
import ge.mo.lin.R
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.network.VipWechatPayRequest
import ge.mo.lin.common.security.AssetRequestIds
import ge.mo.lin.common.security.PaymentConfirmation
import ge.mo.lin.common.security.paymentConfirmation
import ge.mo.lin.common.ui.UgbSheets
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.databinding.BottomSheetPayBinding
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import java.util.Locale

/** 会员真钱付款黑色 BottomSheet（微信 / 支付宝 / 银联 UI；下单目前仅微信）。 */
object PayBottomSheet {
    private enum class Method { WECHAT, ALIPAY, UNION }

    data class Request(
        val productId: String,
        val title: String,
        val subtitle: String,
        val amountFen: Int,
        val onPaid: (() -> Unit)? = null,
    )

    fun show(activity: Activity, owner: LifecycleOwner, request: Request) {
        if (activity.isFinishing || activity.isDestroyed) return
        val binding = BottomSheetPayBinding.inflate(LayoutInflater.from(activity))
        val sheet = UgbSheets.dialog(activity)
        sheet.setContentView(binding.root)
        // 支付 Sheet 深色面板；导航栏必须同色，否则预测返回露系统黑/白断层
        val payFill = 0xFF141418.toInt()
        UgbSheets.edgeToEdge(sheet, payFill)
        UgbSheets.padContentForNavigationBar(binding.paySheetRoot)

        binding.paySheetTitle.setText(R.string.pay_sheet_title)
        binding.paySheetSubtitle.text = request.subtitle.ifBlank { request.title }
        val yuan = request.amountFen / 100.0
        binding.paySheetAmount.text = activity.getString(
            R.string.pay_sheet_amount_fmt,
            String.format(Locale.CHINA, if (yuan % 1.0 == 0.0) "%.0f" else "%.2f", yuan),
        )

        var method = Method.WECHAT
        fun select(m: Method) {
            method = m
            binding.checkWechat.setImageResource(if (m == Method.WECHAT) R.drawable.ic_check_on_gold else R.drawable.ic_check_off_gold)
            binding.checkAlipay.setImageResource(if (m == Method.ALIPAY) R.drawable.ic_check_on_gold else R.drawable.ic_check_off_gold)
            binding.checkUnion.setImageResource(if (m == Method.UNION) R.drawable.ic_check_on_gold else R.drawable.ic_check_off_gold)
        }
        select(Method.WECHAT)
        binding.payMethodWechat.setOnClickListener { select(Method.WECHAT) }
        binding.payMethodAlipay.setOnClickListener { select(Method.ALIPAY) }
        binding.payMethodUnion.setOnClickListener { select(Method.UNION) }

        var starting = false
        var pendingOrder = ""
        var pendingGeneration = -1L
        var verifyJob: Job? = null
        val api = NetworkModule.api

        fun tip(message: CharSequence, long: Boolean = true) {
            // 用 sheet 窗口 context，配合 UgbTip 顶层 host，保证盖在 BottomSheet 之上。
            val ctx = sheet.context
            if (long) UgbTip.show(ctx, message, UgbTip.LENGTH_LONG)
            else UgbTip.show(ctx, message)
        }

        fun tipRes(res: Int) {
            tip(activity.getString(res))
        }

        fun verify(callbackCode: Int?) {
            val order = pendingOrder
            if (order.isBlank()) return
            if (pendingGeneration != NetworkModule.sessions.snapshot().generation) {
                pendingOrder = ""
                return
            }
            verifyJob?.cancel()
            verifyJob = owner.lifecycleScope.launch {
                var status: String? = null
                val attempts = if (callbackCode == 0) 4 else 1
                for (attempt in 0 until attempts) {
                    status = runCatching { api.wechatOrderStatus(order).data }
                        .getOrNull()
                        ?.takeIf { it.orderNo == order }
                        ?.status
                    if (status == "PAID" || status == "CLOSED") break
                    if (attempt + 1 < attempts) delay(650)
                }
                if (pendingOrder != order) return@launch
                if (callbackCode != null) {
                    val msg = when (paymentConfirmation(status, callbackCode)) {
                        PaymentConfirmation.CONFIRMED -> activity.getString(R.string.pay_sheet_vip_ok)
                        PaymentConfirmation.PENDING -> activity.getString(R.string.pay_sheet_pending)
                        PaymentConfirmation.CANCELLED -> "已取消支付"
                        PaymentConfirmation.NOT_CONFIRMED -> activity.getString(R.string.pay_sheet_pending)
                    }
                    tip(msg)
                }
                if (status == "PAID") {
                    pendingOrder = ""
                    request.onPaid?.invoke()
                    if (sheet.isShowing) sheet.dismiss()
                } else if (status == "CLOSED" || (callbackCode != null && callbackCode != 0 && status != null)) {
                    pendingOrder = ""
                }
            }
        }

        val listener: (Int) -> Unit = { code ->
            activity.runOnUiThread {
                if (!activity.isFinishing && !activity.isDestroyed) verify(code)
            }
        }
        WechatPayBridge.setResultListener(listener)
        sheet.setOnDismissListener {
            WechatPayBridge.clearResultListener(listener)
            verifyJob?.cancel()
        }

        binding.paySheetConfirm.setOnClickListener {
            if (starting) return@setOnClickListener
            if (method != Method.WECHAT) {
                tipRes(R.string.recharge_pay_blocked)
                return@setOnClickListener
            }
            starting = true
            binding.paySheetConfirm.isEnabled = false
            val generation = NetworkModule.sessions.snapshot().generation
            owner.lifecycleScope.launch {
                try {
                    val envelope = AssetRequestIds.execute("VIP_CASH", request.productId) { id ->
                        api.createVipWechatAppPay(VipWechatPayRequest(request.productId, id))
                    }
                    if (generation != NetworkModule.sessions.snapshot().generation) return@launch
                    val params = envelope.data
                    if (params.orderNo.isBlank()) {
                        tip("无法确认支付订单，请稍后重试")
                        return@launch
                    }
                    pendingOrder = params.orderNo
                    pendingGeneration = generation
                    if (!WechatPayBridge.pay(activity, params)) {
                        pendingOrder = ""
                        tipRes(R.string.recharge_wechat_missing)
                    }
                } catch (t: Throwable) {
                    if (t is kotlinx.coroutines.CancellationException) throw t
                    tip(ApiErrorMapper.message(t))
                } finally {
                    starting = false
                    binding.paySheetConfirm.isEnabled = true
                }
            }
        }

        sheet.setOnShowListener {
            expandFully(sheet)
            UgbSheets.clearGestureReserve(sheet, payFill)
        }
        sheet.show()
        UgbSheets.clearGestureReserve(sheet, payFill)
    }

    private fun expandFully(sheet: com.google.android.material.bottomsheet.BottomSheetDialog) {
        val bottom = sheet.findViewById<View>(MaterialR.id.design_bottom_sheet) ?: return
        val behavior = BottomSheetBehavior.from(bottom)
        behavior.skipCollapsed = true
        behavior.isFitToContents = true
        behavior.isDraggable = true
        fun applyExpanded() {
            bottom.measure(
                View.MeasureSpec.makeMeasureSpec(bottom.width.coerceAtLeast(1), View.MeasureSpec.EXACTLY),
                View.MeasureSpec.makeMeasureSpec(0, View.MeasureSpec.UNSPECIFIED),
            )
            val h = bottom.measuredHeight.coerceAtLeast(bottom.height)
            if (h > 0) behavior.peekHeight = h
            behavior.state = BottomSheetBehavior.STATE_EXPANDED
        }
        applyExpanded()
        bottom.post { applyExpanded() }
    }
}
