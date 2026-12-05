package ge.mo.lin.feature.mine

import android.graphics.Color
import android.os.Build
import ge.mo.lin.common.security.protectSensitiveTouch
import android.os.Bundle
import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import android.view.WindowManager
import android.widget.ImageView
import android.widget.TextView
import androidx.core.view.ViewCompat
import androidx.core.view.WindowCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.updatePadding
import androidx.lifecycle.lifecycleScope
import androidx.recyclerview.widget.DiffUtil
import androidx.recyclerview.widget.GridLayoutManager
import androidx.recyclerview.widget.ListAdapter
import androidx.recyclerview.widget.RecyclerView
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.network.RechargePackageItem
import ge.mo.lin.common.network.WechatAppPayRequest
import ge.mo.lin.common.security.AssetRequestIds
import ge.mo.lin.common.security.PaymentConfirmation
import ge.mo.lin.common.security.paymentConfirmation
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.common.widget.AcrylicBlurView
import ge.mo.lin.databinding.ActivityRechargeBinding
import kotlinx.coroutines.launch

/** U币充值页：页内选支付方式 + 微信支付 APP 调起（会员才用黑色 BottomSheet）。 */
class RechargeActivity : BaseActivity<ActivityRechargeBinding>() {
    private val api = NetworkModule.api
    private var selectedPackage: RechargePackageItem? = null
    private var payMethod = PayMethod.ALIPAY
    private var startingPayment = false
    private var pendingOrderNo = ""
    private var pendingGeneration = -1L
    private var pendingAt = 0L
    private var verificationJob: kotlinx.coroutines.Job? = null
    private var verificationOrder = ""
    private var verificationGeneration = -1L
    private val paymentListener: (Int) -> Unit = { code ->
        runOnUiThread { if (!isFinishing && !isDestroyed) verifyPayment(code) }
    }

    private lateinit var adapter: PackageAdapter

    /** 自行处理 inset：顶/底亚克力铺进系统栏，内容可滚入其下。 */
    override val fitsSystemWindowInsets = false

    override fun inflateBinding(inflater: LayoutInflater) = ActivityRechargeBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        applyImmersiveBars()
        pendingOrderNo = savedInstanceState?.getString("pendingOrderNo").orEmpty()
        pendingGeneration = savedInstanceState?.getLong("pendingGeneration", -1L) ?: -1L
        pendingAt = savedInstanceState?.getLong("pendingAt", 0L) ?: 0L
        adapter = PackageAdapter { item ->
            selectedPackage = item
            adapter.setSelectedId(item.id)
        }
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { _, insets ->
            val bars = insets.getInsets(
                WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout(),
            )
            val titleH = dp(52)
            val topChromeH = bars.top + titleH
            binding.statusBarSpace.layoutParams = binding.statusBarSpace.layoutParams.also {
                it.height = bars.top
            }
            binding.statusBarSpace.requestLayout()
            val topLp = binding.rechargeTopChrome.layoutParams
            if (topLp.height != topChromeH) {
                topLp.height = topChromeH
                binding.rechargeTopChrome.layoutParams = topLp
            }
            binding.navBarSpace.layoutParams = binding.navBarSpace.layoutParams.also {
                it.height = bars.bottom + dp(8)
            }
            binding.navBarSpace.requestLayout()
            binding.root.post { syncScrollChromePadding() }
            applyImmersiveBars()
            insets
        }
        ViewCompat.requestApplyInsets(binding.root)
        binding.rechargeTopChromeBlur.setupWith(
            target = binding.rechargeBlurCapture,
            overlay = AcrylicBlurView.CHROME_OVERLAY,
            radiusDp = 52f,
            downsample = 4f,
        )
        binding.rechargeBottomChromeBlur.setupWith(
            target = binding.rechargeBlurCapture,
            overlay = AcrylicBlurView.CHROME_OVERLAY,
            radiusDp = 52f,
            downsample = 4f,
        )
        binding.rechargeBottomBar.post { syncScrollChromePadding() }
        binding.backButton.setOnClickListener { finish() }
        binding.recordsEntry.setOnClickListener {
            startActivity(android.content.Intent(this, DiamondRecordActivity::class.java))
        }
        binding.cardCodeEntry.setOnClickListener {
            startActivity(android.content.Intent(this, CardCodeActivity::class.java))
        }
        binding.packageGrid.layoutManager = GridLayoutManager(this, 3)
        binding.packageGrid.adapter = adapter
        binding.packageGrid.isNestedScrollingEnabled = false
        // 充值协议同样不得默认勾选（#10）。
        binding.agreementCheck.isSelected = false
        binding.agreementCheck.refreshDrawableState()
        binding.agreementCheck.setOnClickListener {
            binding.agreementCheck.isSelected = !binding.agreementCheck.isSelected
            binding.agreementCheck.refreshDrawableState()
        }
        binding.payButton.protectSensitiveTouch()
        binding.payButton.setOnClickListener {
            if (!binding.agreementCheck.isSelected) {
                UgbTip.show(binding.root, R.string.recharge_agree_required)
                return@setOnClickListener
            }
            startPay()
        }
        fun selectPayMethod(selected: ImageView, method: PayMethod) {
            binding.checkAlipay.setImageResource(R.drawable.ic_check_off)
            binding.checkWechat.setImageResource(R.drawable.ic_check_off)
            binding.checkUnion.setImageResource(R.drawable.ic_check_off)
            selected.setImageResource(R.drawable.ic_check_on)
            payMethod = method
        }
        selectPayMethod(binding.checkAlipay, PayMethod.ALIPAY)
        binding.payMethodAlipay.setOnClickListener { selectPayMethod(binding.checkAlipay, PayMethod.ALIPAY) }
        binding.payMethodWechat.setOnClickListener { selectPayMethod(binding.checkWechat, PayMethod.WECHAT) }
        binding.payMethodUnion.setOnClickListener { selectPayMethod(binding.checkUnion, PayMethod.UNION) }
        load()
    }

    override fun onDestroy() {
        WechatPayBridge.unregister(paymentListener)
        verificationJob?.cancel()
        super.onDestroy()
    }

    override fun onSaveInstanceState(outState: Bundle) {
        outState.putString("pendingOrderNo", pendingOrderNo)
        outState.putLong("pendingGeneration", pendingGeneration)
        // 进程重建后重复订单保护仍然生效（之前 pendingAt 丢了，守卫形同关闭）。
        outState.putLong("pendingAt", pendingAt)
        super.onSaveInstanceState(outState)
    }

    override fun onResume() {
        super.onResume()
        if (pendingOrderNo.isNotBlank()) verifyPayment(null)
    }

    private fun verifyPayment(callbackCode: Int?) {
        val order = pendingOrderNo
        if (order.isBlank()) return
        val generation = NetworkModule.sessions.snapshot().generation
        if (pendingGeneration != generation) {
            pendingOrderNo = ""
            return
        }
        // 同一订单的查单只保留一个：回到前台不再取消微信回调发起的查单。
        if (verificationJob?.isActive == true &&
            verificationOrder == order && verificationGeneration == generation
        ) {
            return
        }
        verificationJob?.cancel()
        verificationOrder = order
        verificationGeneration = generation
        verificationJob = lifecycleScope.launch {
            var status: String? = null
            val delays = if (callbackCode == 0) ge.mo.lin.common.security.PAYMENT_POLL_DELAYS_MS else LongArray(0)
            for (attempt in 0..delays.size) {
                try {
                    val result = api.wechatOrderStatus(order).data
                    if (result.orderNo == order) status = result.status
                } catch (cancel: kotlinx.coroutines.CancellationException) {
                    throw cancel
                } catch (_: Exception) {
                    status = null
                }
                if (status == "PAID" || status == "CLOSED") break
                if (attempt < delays.size) kotlinx.coroutines.delay(delays[attempt])
            }
            if (pendingOrderNo != order ||
                pendingGeneration != NetworkModule.sessions.snapshot().generation
            ) {
                return@launch
            }
            load()
            if (callbackCode != null) {
                val text = when (paymentConfirmation(status, callbackCode)) {
                    PaymentConfirmation.CONFIRMED -> getString(R.string.pay_sheet_recharge_ok)
                    PaymentConfirmation.PENDING -> getString(R.string.pay_sheet_pending)
                    PaymentConfirmation.CANCELLED -> getString(R.string.recharge_pay_cancel)
                    PaymentConfirmation.NOT_CONFIRMED -> getString(R.string.recharge_pay_fail)
                }
                UgbTip.show(binding.root, text, UgbTip.LENGTH_LONG)
            }
            if (status == "PAID" || status == "CLOSED" ||
                (callbackCode != null && callbackCode != 0 && status != null)
            ) {
                pendingOrderNo = ""
            }
        }
    }

    private fun startPay() {
        if (startingPayment) return
        if (pendingOrderNo.isNotBlank() &&
            android.os.SystemClock.elapsedRealtime() - pendingAt < ge.mo.lin.common.security.PENDING_ORDER_GUARD_MS
        ) {
            UgbTip.show(binding.root, R.string.pay_sheet_pending)
            verifyPayment(null)
            return
        }
        val pkg = selectedPackage ?: adapter.currentList.firstOrNull()
        if (pkg == null) {
            UgbTip.show(binding.root, R.string.recharge_pick_package)
            return
        }
        if (payMethod != PayMethod.WECHAT) {
            UgbTip.show(binding.root, R.string.recharge_pay_blocked, UgbTip.LENGTH_LONG)
            return
        }
        startingPayment = true
        binding.payButton.isEnabled = false
        val generation = NetworkModule.sessions.snapshot().generation
        lifecycleScope.launch {
            try {
                runCatching {
                    AssetRequestIds.execute("RECHARGE", pkg.id) { id ->
                        api.createWechatAppPay(WechatAppPayRequest(pkg.id, id))
                    }
                }
                    .onSuccess { envelope ->
                        if (generation != NetworkModule.sessions.snapshot().generation) return@onSuccess
                        val params = envelope.data
                        if (params.orderNo.isBlank()) {
                            UgbTip.show(binding.root, "无法确认充值订单，请稍后重试")
                            return@onSuccess
                        }
                        pendingOrderNo = params.orderNo
                        pendingGeneration = generation
                        pendingAt = android.os.SystemClock.elapsedRealtime()
                        if (!WechatPayBridge.pay(this@RechargeActivity, params, paymentListener)) {
                            pendingOrderNo = ""
                            UgbTip.show(binding.root, R.string.recharge_wechat_missing, UgbTip.LENGTH_LONG)
                        }
                    }
                    .onFailure {
                        if (it is kotlinx.coroutines.CancellationException) throw it
                        UgbTip.show(binding.root, ApiErrorMapper.message(it), UgbTip.LENGTH_LONG)
                    }
            } finally {
                startingPayment = false
                binding.payButton.isEnabled = true
            }
        }
    }

    private fun load() {
        lifecycleScope.launch {
            runCatching { api.walletMe() }
                .onSuccess { binding.balanceText.text = it.data.uBalance().toString() }
        }
        lifecycleScope.launch {
            runCatching { api.rechargePackages() }
                .onSuccess { result ->
                    adapter.submitList(result.data.items)
                    if (selectedPackage == null) {
                        selectedPackage = result.data.items.firstOrNull()
                    }
                    selectedPackage?.id?.let { adapter.setSelectedId(it) }
                    binding.packageEmpty.visibility =
                        if (result.data.items.isEmpty()) View.VISIBLE else View.GONE
                }
        }
    }

    private fun syncScrollChromePadding() {
        val top = binding.rechargeTopChrome.height.coerceAtLeast(dp(52))
        val bottom = binding.rechargeBottomBar.height.coerceAtLeast(dp(100))
        binding.rechargeScroll.updatePadding(top = top + dp(8), bottom = bottom + dp(8))
    }

    private fun applyImmersiveBars() {
        WindowCompat.setDecorFitsSystemWindows(window, false)
        window.statusBarColor = Color.TRANSPARENT
        window.navigationBarColor = Color.TRANSPARENT
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
            window.isNavigationBarContrastEnforced = false
            window.isStatusBarContrastEnforced = false
        }
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.P) {
            window.attributes = window.attributes.also {
                it.layoutInDisplayCutoutMode =
                    WindowManager.LayoutParams.LAYOUT_IN_DISPLAY_CUTOUT_MODE_SHORT_EDGES
            }
        }
        WindowCompat.getInsetsController(window, window.decorView).apply {
            isAppearanceLightStatusBars = true
            isAppearanceLightNavigationBars = true
        }
    }

    private fun dp(value: Int): Int =
        (value * resources.displayMetrics.density + 0.5f).toInt()

    private enum class PayMethod { WECHAT, ALIPAY, UNION }

    private class PackageAdapter(
        private val onClick: (RechargePackageItem) -> Unit,
    ) : ListAdapter<RechargePackageItem, PackageAdapter.Holder>(DIFF) {

        private var selectedId: String? = null

        fun setSelectedId(id: String?) {
            val old = selectedId
            selectedId = id
            currentList.forEachIndexed { index, item ->
                if (item.id == old || item.id == id) notifyItemChanged(index)
            }
        }

        class Holder(view: View) : RecyclerView.ViewHolder(view) {
            val card: View = view.findViewById(R.id.packageCard)
            val coins: TextView = view.findViewById(R.id.coinsText)
            val price: TextView = view.findViewById(R.id.priceText)
        }

        override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): Holder {
            val view = LayoutInflater.from(parent.context)
                .inflate(R.layout.item_recharge_package, parent, false)
            return Holder(view)
        }

        override fun onBindViewHolder(holder: Holder, position: Int) {
            val item = getItem(position)
            holder.itemView.setOnClickListener { onClick(item) }
            holder.coins.text = item.paidPoints.toString()
            holder.price.text = holder.itemView.context.getString(
                R.string.recharge_price_fmt, item.priceFen / 100.0,
            )
            holder.card.setBackgroundResource(
                if (item.id == selectedId) R.drawable.bg_recharge_package_selected
                else R.drawable.bg_recharge_package,
            )
        }

        private companion object {
            val DIFF = object : DiffUtil.ItemCallback<RechargePackageItem>() {
                override fun areItemsTheSame(oldItem: RechargePackageItem, newItem: RechargePackageItem) =
                    oldItem.id == newItem.id

                override fun areContentsTheSame(oldItem: RechargePackageItem, newItem: RechargePackageItem) =
                    oldItem == newItem
            }
        }
    }
}
