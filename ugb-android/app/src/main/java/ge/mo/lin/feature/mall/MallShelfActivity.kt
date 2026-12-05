package ge.mo.lin.feature.mall

import ge.mo.lin.common.util.runCatchingCancellable
import android.annotation.SuppressLint
import android.content.Context
import android.content.Intent
import android.graphics.Color
import android.os.Bundle
import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import android.widget.ImageButton
import android.widget.ImageView
import android.widget.TextView
import androidx.activity.result.contract.ActivityResultContracts
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.lifecycle.lifecycleScope
import androidx.recyclerview.widget.GridLayoutManager
import androidx.recyclerview.widget.RecyclerView
import com.google.android.material.bottomsheet.BottomSheetBehavior
import com.google.android.material.bottomsheet.BottomSheetDialog
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.MallAddress
import ge.mo.lin.common.network.MallBuyRequest
import ge.mo.lin.common.network.MallBuyResult
import ge.mo.lin.common.network.MallProductItem
import ge.mo.lin.common.network.MallShelf
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.databinding.ActivityMallShelfBinding
import ge.mo.lin.feature.mine.RechargeActivity
import ge.mo.lin.ui.common.UgbDialog
import kotlinx.coroutines.launch

/**
 * 原生货架：整页一体滚动——返回/大标题/订单/余额作为列表头，下滑整块划走；仅商品网格接在后面。
 */
class MallShelfActivity : BaseActivity<ActivityMallShelfBinding>() {
    override val fitsSystemWindowInsets = false

    private val api = NetworkModule.api
    private val adapter by lazy {
        ProductAdapter(
            officialShelf = shopKey == OFFICIAL_CODE,
            onBack = { finish() },
            onOrders = { MallOrdersActivity.start(this) },
            onProduct = { openProduct(it) },
        )
    }
    private var shelf: MallShelf? = null
    private var defaultAddress: MallAddress? = null
    private var statusBarPx: Int = 0

    private var pendingAddressPick: ((List<MallAddress>, String?) -> Unit)? = null

    private val pickAddress = registerForActivityResult(ActivityResultContracts.StartActivityForResult()) { result ->
        val cb = pendingAddressPick ?: return@registerForActivityResult
        pendingAddressPick = null
        val pickedId = if (result.resultCode == RESULT_OK) {
            result.data?.getStringExtra(MallAddressActivity.EXTRA_ADDRESS_ID)
        } else {
            null
        }
        lifecycleScope.launch {
            val list = runCatching { api.mallAddresses().data.items }.getOrDefault(emptyList())
            defaultAddress = list.firstOrNull { it.isDefault } ?: list.firstOrNull()
            cb(list, pickedId)
        }
    }

    private val shopKey: String by lazy { intent.getStringExtra(EXTRA_SHOP).orEmpty().ifBlank { OFFICIAL_CODE } }

    override fun inflateBinding(inflater: LayoutInflater) = ActivityMallShelfBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { _, insets ->
            val bars = insets.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout())
            statusBarPx = bars.top
            binding.statusBarSpace.layoutParams = binding.statusBarSpace.layoutParams.also { it.height = 0 }
            binding.productGrid.setPadding(
                binding.productGrid.paddingLeft,
                0,
                binding.productGrid.paddingRight,
                bars.bottom + (20 * resources.displayMetrics.density).toInt(),
            )
            adapter.statusBarPx = statusBarPx
            adapter.notifyItemChanged(0)
            insets
        }
        ViewCompat.requestApplyInsets(binding.root)

        val title = intent.getStringExtra(EXTRA_TITLE).orEmpty()
            .ifBlank { getString(R.string.ugb_mall_title) }
        adapter.setTitle(title)
        adapter.setBalanceLoading(getString(R.string.mall_balance_loading))

        val glm = GridLayoutManager(this, 2)
        glm.spanSizeLookup = object : GridLayoutManager.SpanSizeLookup() {
            override fun getSpanSize(position: Int): Int =
                if (adapter.getItemViewType(position) == ProductAdapter.TYPE_HEADER) 2 else 1
        }
        binding.productGrid.layoutManager = glm
        binding.productGrid.adapter = adapter
        binding.emptyText.setOnClickListener { load() }
        applyMallTheme()
        load()
    }

    override fun onResume() {
        super.onResume()
        applyMallTheme()
        refreshBalance()
    }

    private fun applyMallTheme() {
        val theme = MallTheme.current()
        MallTheme.liquidMesh(binding.root, theme)
        MallTheme.mutedText(binding.emptyText, theme)
        adapter.accent = theme.accent
        adapter.ink = theme.ink
        adapter.hint = theme.hint
        adapter.notifyDataSetChanged()
    }

    private fun load() {
        lifecycleScope.launch {
            runCatching { api.mallShelf(shopKey).data }
                .onSuccess { data ->
                    shelf = data
                    val name = data.shop.name.ifBlank {
                        intent.getStringExtra(EXTRA_TITLE).orEmpty()
                    }.ifBlank { getString(R.string.ugb_mall_title) }
                    adapter.setTitle(name)
                    adapter.setPayHint(data.payHint)
                    adapter.submit(data.items)
                    binding.emptyText.visibility = if (data.items.isEmpty()) View.VISIBLE else View.GONE
                    binding.emptyText.setText(R.string.mall_shelf_empty)
                }
                .onFailure {
                    adapter.submit(emptyList())
                    binding.emptyText.visibility = View.VISIBLE
                    binding.emptyText.text = getString(R.string.mine_profile_retry, ApiErrorMapper.message(it))
                }
        }
        lifecycleScope.launch {
            val list = runCatching { api.mallAddresses().data.items }.getOrDefault(emptyList())
            defaultAddress = list.firstOrNull { it.isDefault } ?: list.firstOrNull()
        }
    }

    private fun refreshBalance() {
        lifecycleScope.launch {
            runCatching { api.walletMe().data }.onSuccess { w ->
                adapter.setBalance(
                    getString(R.string.mall_balance_fmt, w.uBalance(), w.balancePaid, w.balanceWelfare),
                )
            }
        }
    }

    @SuppressLint("SetTextI18n")
    private fun openProduct(item: MallProductItem) {
        val data = shelf ?: return
        val sheet = BottomSheetDialog(this, R.style.Theme_Ugb_GiftSheet)
        val view = layoutInflater.inflate(R.layout.sheet_mall_product, null)
        val image = view.findViewById<ImageView>(R.id.sheetImage)
        val title = view.findViewById<TextView>(R.id.sheetTitle)
        val price = view.findViewById<TextView>(R.id.sheetPrice)
        val stock = view.findViewById<TextView>(R.id.sheetStock)
        val desc = view.findViewById<TextView>(R.id.sheetDesc)
        val qtyValue = view.findViewById<TextView>(R.id.qtyValue)
        val addressText = view.findViewById<TextView>(R.id.addressText)
        val payHint = view.findViewById<TextView>(R.id.sheetPayHint)
        val buy = view.findViewById<TextView>(R.id.buyButton)

        var qty = 1
        var address: MallAddress? = defaultAddress
        var stockLeft = item.stock
        var buying = false
        var requestId = MallUi.newRequestId()

        fun renderAddress() {
            val a = address
            addressText.text = if (a == null) {
                getString(R.string.mall_address_none)
            } else {
                getString(R.string.mall_address_line_fmt, a.name, a.phone, a.oneLine())
            }
        }

        fun render() {
            qtyValue.text = qty.toString()
            val soldOut = stockLeft <= 0
            buy.isEnabled = !soldOut && !buying
            buy.text = when {
                buying -> getString(R.string.mall_buying)
                soldOut -> getString(R.string.mall_buy_sold_out)
                else -> getString(R.string.mall_buy_fmt, item.uPrice() * qty)
            }
            stock.text = getString(R.string.mall_stock_sold_fmt, stockLeft.coerceAtLeast(0), item.sold)
        }

        val theme = MallTheme.current()
        view.setBackgroundResource(R.drawable.bg_mall_liquid_sheet)
        MallTheme.inkText(title, theme)
        MallTheme.accentText(price, theme)
        MallTheme.mutedText(stock, theme)
        MallTheme.mutedText(desc, theme)
        MallTheme.mutedText(payHint, theme)
        MallTheme.liquidCard(view.findViewById(R.id.addressRow), 16f)
        MallTheme.inkText(addressText, theme)
        MallTheme.liquidBuyButton(buy, theme)
        MallUi.loadProductIcon(image, item.iconUrl, officialShelf = shopKey == OFFICIAL_CODE, radiusDp = 12f)
        title.text = item.title
        price.text = getString(R.string.mall_price_fmt, item.uPrice())
        val brief = item.subtitle.trim()
        if (brief.isBlank()) {
            desc.visibility = View.GONE
        } else {
            desc.visibility = View.VISIBLE
            desc.text = brief
        }
        payHint.text = data.payHint
        renderAddress()
        render()

        lifecycleScope.launch {
            runCatching { api.mallProduct(item.id).data }.onSuccess { d ->
                stockLeft = d.stock
                if (qty > stockLeft.coerceAtLeast(1)) qty = stockLeft.coerceAtLeast(1)
                val briefLine = listOf(d.subtitle, d.description)
                    .map { it.trim() }
                    .firstOrNull { it.isNotBlank() }
                    .orEmpty()
                if (briefLine.isBlank()) {
                    desc.visibility = View.GONE
                } else {
                    desc.visibility = View.VISIBLE
                    desc.text = briefLine
                }
                render()
            }
        }

        view.findViewById<View>(R.id.qtyMinus).setOnClickListener {
            if (qty > 1) {
                qty--
                requestId = MallUi.newRequestId()
                render()
            }
        }
        view.findViewById<View>(R.id.qtyPlus).setOnClickListener {
            if (qty < MAX_QTY && qty < stockLeft) {
                qty++
                requestId = MallUi.newRequestId()
                render()
            }
        }
        view.findViewById<View>(R.id.addressRow).setOnClickListener {
            pendingAddressPick = { list, pickedId ->
                val current = address?.id
                address = list.firstOrNull { it.id == pickedId }
                    ?: list.firstOrNull { it.id == current }
                    ?: defaultAddress
                requestId = MallUi.newRequestId()
                renderAddress()
            }
            pickAddress.launch(MallAddressActivity.pickIntent(this, address?.id))
        }
        buy.setOnClickListener {
            if (buying) return@setOnClickListener
            val a = address
            if (a == null) {
                UgbTip.show(this, R.string.mall_buy_need_address)
                view.findViewById<View>(R.id.addressRow).performClick()
                return@setOnClickListener
            }
            buying = true
            render()
            lifecycleScope.launch {
                runCatchingCancellable {
                    api.mallBuy(
                        MallBuyRequest(
                            requestId = requestId,
                            productId = item.id,
                            payWith = "u",
                            qty = qty,
                            addressId = a.id,
                        ),
                    ).data
                }.onSuccess { result ->
                    buying = false
                    sheet.dismiss()
                    onBought(result)
                }.onFailure { err ->
                    buying = false
                    // 只有服务端明确拒绝（4xx 业务失败）才换 requestId；
                    // 超时 / 网络错误 / 5xx 说明请求可能已到达，换掉会让重试变成第二笔订单。
                    val rejected = err is retrofit2.HttpException && err.code() in 400..499
                    if (rejected) requestId = MallUi.newRequestId()
                    render()
                    onBuyFailed(err)
                }
            }
        }

        sheet.setContentView(view)
        (view.parent as? ViewGroup)?.setBackgroundColor(Color.TRANSPARENT)
        sheet.setOnShowListener {
            val bottom = sheet.findViewById<View>(com.google.android.material.R.id.design_bottom_sheet) ?: return@setOnShowListener
            bottom.layoutParams = bottom.layoutParams.apply {
                height = ViewGroup.LayoutParams.WRAP_CONTENT
            }
            val behavior = BottomSheetBehavior.from(bottom)
            behavior.skipCollapsed = true
            behavior.isFitToContents = true
            behavior.state = BottomSheetBehavior.STATE_EXPANDED
        }
        sheet.show()
    }

    private fun onBought(result: MallBuyResult) {
        adapter.setBalance(
            getString(
                R.string.mall_balance_fmt,
                result.uBalance(),
                result.balancePaid,
                result.balanceWelfare,
            ),
        )
        load()
        refreshBalance()
        UgbDialog.Builder(this)
            .setTitle(R.string.mall_buy_success_title)
            .setMessage(
                getString(
                    R.string.mall_buy_success_msg,
                    result.orderNo,
                    result.amount,
                    result.paidDebit,
                    result.welfareDebit,
                    result.uBalance(),
                ),
            )
            .setPositiveButton(R.string.mall_buy_view_order) { MallOrdersActivity.start(this) }
            .setNegativeButton(R.string.mall_buy_continue)
            .show()
    }

    private fun onBuyFailed(err: Throwable) {
        val reason = ApiErrorMapper.reason(err)
        val message = ApiErrorMapper.message(err)
        if (reason in RECHARGE_REASONS) {
            UgbDialog.Builder(this)
                .setTitle(R.string.mall_buy_fail_title)
                .setMessage(message)
                .setPositiveButton(R.string.mall_go_recharge) {
                    startActivity(Intent(this, RechargeActivity::class.java))
                }
                .setNegativeButton(R.string.mall_cancel)
                .show()
        } else {
            UgbTip.show(this, message)
            if (reason == "MALL_SOLD_OUT" || reason == "MALL_PRODUCT_NOT_FOUND") load()
        }
    }

    private class ProductAdapter(
        private val officialShelf: Boolean,
        private val onBack: () -> Unit,
        private val onOrders: () -> Unit,
        private val onProduct: (MallProductItem) -> Unit,
    ) : RecyclerView.Adapter<RecyclerView.ViewHolder>() {
        private val items = ArrayList<MallProductItem>()
        private var titleText: String = ""
        private var balanceText: String = ""
        private var payHintText: String = ""
        var statusBarPx: Int = 0
        var accent: Int = MallTheme.current().accent
        var ink: Int = MallTheme.current().ink
        var hint: Int = MallTheme.current().hint

        @SuppressLint("NotifyDataSetChanged")
        fun submit(list: List<MallProductItem>) {
            items.clear()
            items.addAll(list)
            notifyDataSetChanged()
        }

        fun setTitle(text: String) {
            titleText = text
            notifyItemChanged(0)
        }

        fun setBalanceLoading(text: String) {
            balanceText = text
            notifyItemChanged(0)
        }

        fun setBalance(text: String) {
            balanceText = text
            notifyItemChanged(0)
        }

        fun setPayHint(text: String) {
            payHintText = text
            notifyItemChanged(0)
        }

        override fun getItemViewType(position: Int): Int =
            if (position == 0) TYPE_HEADER else TYPE_PRODUCT

        override fun getItemCount(): Int = items.size + 1

        override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): RecyclerView.ViewHolder {
            val inflater = LayoutInflater.from(parent.context)
            return if (viewType == TYPE_HEADER) {
                HeaderHolder(inflater.inflate(R.layout.item_mall_shelf_header, parent, false))
            } else {
                ProductHolder(inflater.inflate(R.layout.item_mall_product, parent, false))
            }
        }

        override fun onBindViewHolder(holder: RecyclerView.ViewHolder, position: Int) {
            if (holder is HeaderHolder) {
                holder.statusPad.layoutParams = holder.statusPad.layoutParams.also { it.height = statusBarPx }
                holder.back.setOnClickListener { onBack() }
                holder.action.setOnClickListener { onOrders() }
                holder.title.text = titleText
                holder.title.setTextColor(ink)
                holder.action.setTextColor(accent)
                holder.action.background = null
                holder.balance.text = balanceText
                holder.balance.setTextColor(ink)
                holder.payHint.text = payHintText
                holder.payHint.setTextColor(hint)
                MallTheme.tintBack(holder.back, MallTheme.current())
                MallTheme.liquidGlass(holder.balanceCard, 22f)
                return
            }
            val productHolder = holder as ProductHolder
            val item = items[position - 1]
            val ctx = holder.itemView.context
            MallTheme.liquidCard(productHolder.itemView, 22f)
            MallUi.loadProductIcon(productHolder.image, item.iconUrl, officialShelf = officialShelf, radiusDp = 16f)
            productHolder.title.text = item.title
            productHolder.title.setTextColor(ink)
            productHolder.price.text = ctx.getString(R.string.mall_price_fmt, item.uPrice())
            productHolder.price.setTextColor(accent)
            productHolder.stock.text = ctx.getString(R.string.mall_stock_fmt, item.stock.coerceAtLeast(0))
            productHolder.stock.setTextColor(hint)
            val soldOut = item.isSoldOut()
            productHolder.soldOut.visibility = if (soldOut) View.VISIBLE else View.GONE
            productHolder.image.alpha = if (soldOut) 0.5f else 1f
            productHolder.itemView.setOnClickListener { onProduct(item) }
        }

        class HeaderHolder(view: View) : RecyclerView.ViewHolder(view) {
            val statusPad: View = view.findViewById(R.id.headerStatusPad)
            val back: ImageButton = view.findViewById(R.id.backButton)
            val action: TextView = view.findViewById(R.id.actionText)
            val title: TextView = view.findViewById(R.id.titleText)
            val balanceCard: View = view.findViewById(R.id.balanceCard)
            val balance: TextView = view.findViewById(R.id.balanceText)
            val payHint: TextView = view.findViewById(R.id.payHintText)
        }

        class ProductHolder(view: View) : RecyclerView.ViewHolder(view) {
            val image: ImageView = view.findViewById(R.id.productImage)
            val title: TextView = view.findViewById(R.id.productTitle)
            val price: TextView = view.findViewById(R.id.productPrice)
            val stock: TextView = view.findViewById(R.id.productStock)
            val soldOut: TextView = view.findViewById(R.id.soldOutTag)
        }

        companion object {
            const val TYPE_HEADER = 0
            const val TYPE_PRODUCT = 1
        }
    }

    companion object {
        private const val EXTRA_SHOP = "shop"
        private const val EXTRA_TITLE = "title"
        private const val OFFICIAL_CODE = "ugb_official"
        private const val MAX_QTY = 10
        private val RECHARGE_REASONS = setOf("MALL_PAID_ONLY", "BALANCE_SHORT", "WELFARE_DAILY_LIMITED")

        fun startOfficial(context: Context) {
            context.startActivity(
                Intent(context, MallShelfActivity::class.java)
                    .putExtra(EXTRA_SHOP, OFFICIAL_CODE)
                    .putExtra(EXTRA_TITLE, context.getString(R.string.ugb_mall_title)),
            )
        }

        fun startShop(context: Context, shopId: String, title: String) {
            context.startActivity(
                Intent(context, MallShelfActivity::class.java)
                    .putExtra(EXTRA_SHOP, shopId)
                    .putExtra(EXTRA_TITLE, title),
            )
        }
    }
}
