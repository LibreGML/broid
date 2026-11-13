package ge.mo.lin.feature.mall

import android.annotation.SuppressLint
import android.content.Context
import android.content.Intent
import android.os.Bundle
import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import android.widget.ImageView
import android.widget.TextView
import androidx.activity.result.contract.ActivityResultContracts
import androidx.lifecycle.lifecycleScope
import androidx.recyclerview.widget.GridLayoutManager
import androidx.recyclerview.widget.RecyclerView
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
 * 原生货架：UGB 商城（独立入口，shopKey="ugb_official"）与入驻商家店内货架（shopKey=shelfShopId）共用。
 * 价格/扣款拆分全由服务端计算；客户端只提交 productId / qty / addressId / requestId。
 */
class MallShelfActivity : BaseActivity<ActivityMallShelfBinding>() {
    override val fitsSystemWindowInsets = false

    private val api = NetworkModule.api
    private val adapter = ProductAdapter { openProduct(it) }
    private var shelf: MallShelf? = null
    private var defaultAddress: MallAddress? = null

    /** 商品面板等待地址簿回填：参数为最新地址列表 + 用户选中的 id（返回键则为 null）。 */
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
            // 用户可能在地址簿里增删改过：总是刷新一次
            val list = runCatching { api.mallAddresses().data.items }.getOrDefault(emptyList())
            defaultAddress = list.firstOrNull { it.isDefault } ?: list.firstOrNull()
            cb(list, pickedId)
        }
    }

    private val shopKey: String by lazy { intent.getStringExtra(EXTRA_SHOP).orEmpty().ifBlank { OFFICIAL_CODE } }

    override fun inflateBinding(inflater: LayoutInflater) = ActivityMallShelfBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        MallUi.applyInsets(this, binding.root, binding.statusBarSpace)
        binding.backButton.setOnClickListener { finish() }
        binding.titleText.text = intent.getStringExtra(EXTRA_TITLE).orEmpty()
        binding.actionText.visibility = View.VISIBLE
        binding.actionText.setText(R.string.mall_my_orders)
        binding.actionText.setOnClickListener { MallOrdersActivity.start(this) }
        binding.balanceText.setText(R.string.mall_balance_loading)
        binding.productGrid.layoutManager = GridLayoutManager(this, 2)
        binding.productGrid.adapter = adapter
        binding.emptyText.setOnClickListener { load() }
        load()
    }

    override fun onResume() {
        super.onResume()
        refreshBalance()
    }

    private fun load() {
        lifecycleScope.launch {
            runCatching { api.mallShelf(shopKey).data }
                .onSuccess { data ->
                    shelf = data
                    if (binding.titleText.text.isNullOrBlank()) binding.titleText.text = data.shop.name
                    binding.payHintText.text = data.payHint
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
                binding.balanceText.text = getString(R.string.mall_balance_fmt, w.uBalance(), w.balancePaid, w.balanceWelfare)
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
        // 一次面板一个 requestId：网络重试/连点幂等，换数量/地址则换新 id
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

        MallUi.loadRounded(image, item.iconUrl, 14f)
        title.text = item.title
        price.text = getString(R.string.mall_price_fmt, item.uPrice())
        desc.text = item.subtitle
        desc.visibility = if (item.subtitle.isBlank()) View.GONE else View.VISIBLE
        payHint.text = data.payHint
        renderAddress()
        render()

        // 详情（描述 / 最新库存）
        lifecycleScope.launch {
            runCatching { api.mallProduct(item.id).data }.onSuccess { d ->
                val text = listOf(d.subtitle, d.description).filter { it.isNotBlank() }.joinToString("\n\n")
                desc.text = text
                desc.visibility = if (text.isBlank()) View.GONE else View.VISIBLE
                stockLeft = d.stock
                if (qty > stockLeft.coerceAtLeast(1)) qty = stockLeft.coerceAtLeast(1)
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
                runCatching {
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
                    // 失败后换新 requestId，允许用户充值/改数量后重试
                    requestId = MallUi.newRequestId()
                    render()
                    onBuyFailed(err)
                }
            }
        }

        sheet.setContentView(view)
        (view.parent as? ViewGroup)?.setBackgroundColor(android.graphics.Color.TRANSPARENT)
        sheet.show()
    }

    private fun onBought(result: MallBuyResult) {
        binding.balanceText.text = getString(
            R.string.mall_balance_fmt,
            result.uBalance(),
            result.balancePaid,
            result.balanceWelfare,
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
        private val onClick: (MallProductItem) -> Unit,
    ) : RecyclerView.Adapter<ProductAdapter.Holder>() {
        private val items = ArrayList<MallProductItem>()

        @SuppressLint("NotifyDataSetChanged")
        fun submit(list: List<MallProductItem>) {
            items.clear()
            items.addAll(list)
            notifyDataSetChanged()
        }

        override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): Holder =
            Holder(LayoutInflater.from(parent.context).inflate(R.layout.item_mall_product, parent, false))

        override fun getItemCount() = items.size

        override fun onBindViewHolder(holder: Holder, position: Int) {
            val item = items[position]
            val ctx = holder.itemView.context
            MallUi.loadRounded(holder.image, item.iconUrl, 12f)
            holder.title.text = item.title
            holder.price.text = ctx.getString(R.string.mall_price_fmt, item.uPrice())
            holder.stock.text = ctx.getString(R.string.mall_stock_fmt, item.stock.coerceAtLeast(0))
            val soldOut = item.isSoldOut()
            holder.soldOut.visibility = if (soldOut) View.VISIBLE else View.GONE
            holder.image.alpha = if (soldOut) 0.5f else 1f
            holder.itemView.setOnClickListener { onClick(item) }
        }

        class Holder(view: View) : RecyclerView.ViewHolder(view) {
            val image: ImageView = view.findViewById(R.id.productImage)
            val title: TextView = view.findViewById(R.id.productTitle)
            val price: TextView = view.findViewById(R.id.productPrice)
            val stock: TextView = view.findViewById(R.id.productStock)
            val soldOut: TextView = view.findViewById(R.id.soldOutTag)
        }
    }

    companion object {
        private const val EXTRA_SHOP = "shop"
        private const val EXTRA_TITLE = "title"
        private const val OFFICIAL_CODE = "ugb_official"
        private const val MAX_QTY = 10
        private val RECHARGE_REASONS = setOf("MALL_PAID_ONLY", "BALANCE_SHORT", "WELFARE_DAILY_LIMITED")

        /** UGB 商城（平台自营，独立入口，不出现在周边商家列表）。 */
        fun startOfficial(context: Context) {
            context.startActivity(
                Intent(context, MallShelfActivity::class.java)
                    .putExtra(EXTRA_SHOP, OFFICIAL_CODE)
                    .putExtra(EXTRA_TITLE, context.getString(R.string.ugb_mall_title)),
            )
        }

        /** 入驻商家店内货架（按 shopId）。 */
        fun startShop(context: Context, shopId: String, title: String) {
            context.startActivity(
                Intent(context, MallShelfActivity::class.java)
                    .putExtra(EXTRA_SHOP, shopId)
                    .putExtra(EXTRA_TITLE, title),
            )
        }
    }
}
