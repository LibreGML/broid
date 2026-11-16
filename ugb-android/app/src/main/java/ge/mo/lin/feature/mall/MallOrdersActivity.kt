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
import androidx.lifecycle.lifecycleScope
import androidx.recyclerview.widget.LinearLayoutManager
import androidx.recyclerview.widget.RecyclerView
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.MallOrderItem
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.databinding.ActivityMallListBinding
import ge.mo.lin.ui.common.UgbDialog
import kotlinx.coroutines.launch
import java.text.SimpleDateFormat
import java.util.Locale
import java.util.TimeZone

/** 我的订单：UGB 商城 / 周边商家分别打标，状态可见，点开看详情。 */
class MallOrdersActivity : BaseActivity<ActivityMallListBinding>() {
    override val fitsSystemWindowInsets = false

    private val api = NetworkModule.api
    private val adapter = OrderAdapter { showDetail(it) }

    override fun inflateBinding(inflater: LayoutInflater) = ActivityMallListBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        MallUi.applyInsets(this, binding.root, binding.statusBarSpace)
        binding.backButton.setOnClickListener { finish() }
        binding.titleText.setText(R.string.mall_my_orders)
        binding.actionText.visibility = View.VISIBLE
        binding.actionText.setText(R.string.mall_address_title)
        binding.actionText.setOnClickListener { MallAddressActivity.start(this) }
        binding.list.layoutManager = LinearLayoutManager(this)
        binding.list.adapter = adapter
        binding.emptyText.setOnClickListener { load() }
        applyMallTheme()
    }

    override fun onResume() {
        applyMallTheme()
        super.onResume()
        load()
    }

    private fun applyMallTheme() {
        val theme = MallTheme.current()
        MallTheme.pageBg(binding.root, theme)
        MallTheme.tintBack(binding.backButton, theme)
        MallTheme.inkText(binding.titleText, theme)
        MallTheme.navAction(binding.actionText, theme)
        MallTheme.mutedText(binding.emptyText, theme)
        adapter.accent = theme.accent
        adapter.ink = theme.ink
        adapter.hint = theme.hint
        adapter.notifyDataSetChanged()
    }

    private fun load() {
        lifecycleScope.launch {
            runCatching { api.mallOrders().data.items }
                .onSuccess { items ->
                    adapter.submit(items)
                    binding.emptyText.visibility = if (items.isEmpty()) View.VISIBLE else View.GONE
                    binding.emptyText.setText(R.string.mall_orders_empty)
                }
                .onFailure {
                    binding.emptyText.visibility = View.VISIBLE
                    binding.emptyText.text = getString(R.string.mine_profile_retry, ApiErrorMapper.message(it))
                }
        }
    }

    private fun showDetail(item: MallOrderItem) {
        lifecycleScope.launch {
            val o = runCatching { api.mallOrder(item.id).data }.getOrElse {
                UgbTip.show(this@MallOrdersActivity, ApiErrorMapper.message(it))
                return@launch
            }
            var text = getString(
                R.string.mall_order_detail_fmt,
                o.orderNo,
                o.title,
                o.qty.coerceAtLeast(1),
                o.shopName.ifBlank { tagText(o) },
                o.statusLabel.ifBlank { o.status },
                o.amount,
                o.paidDebit,
                o.welfareDebit,
                o.receiverName,
                o.receiverPhone,
                listOf(o.receiverRegion, o.receiverDetail).filter { it.isNotBlank() }.joinToString(" "),
                formatTime(o.createdAt),
            )
            if (o.refundReason.isNotBlank()) text += getString(R.string.mall_order_refund_fmt, o.refundReason)
            UgbDialog.Builder(this@MallOrdersActivity)
                .setTitle(R.string.mall_order_detail_title)
                .setMessage(text)
                .setPositiveButton(android.R.string.ok)
                .show()
        }
    }

    private fun tagText(o: MallOrderItem): String =
        getString(if (o.isOfficial) R.string.mall_order_tag_official else R.string.mall_order_tag_merchant)

    private inner class OrderAdapter(
        private val onClick: (MallOrderItem) -> Unit,
    ) : RecyclerView.Adapter<OrderAdapter.Holder>() {
        private val items = ArrayList<MallOrderItem>()
        var accent: Int = MallTheme.current().accent
        var ink: Int = MallTheme.current().ink
        var hint: Int = MallTheme.current().hint

        @SuppressLint("NotifyDataSetChanged")
        fun submit(list: List<MallOrderItem>) {
            items.clear()
            items.addAll(list)
            notifyDataSetChanged()
        }

        override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): Holder =
            Holder(LayoutInflater.from(parent.context).inflate(R.layout.item_mall_order, parent, false))

        override fun getItemCount() = items.size

        override fun onBindViewHolder(holder: Holder, position: Int) {
            val o = items[position]
            holder.tag.text = tagText(o)
            holder.tag.setBackgroundResource(if (o.isOfficial) R.drawable.bg_mall_tag_official else R.drawable.bg_mall_tag_merchant)
            holder.tag.setTextColor(if (o.isOfficial) accent else 0xFF8A5A2B.toInt())
            holder.shop.text = o.shopName
            holder.shop.setTextColor(hint)
            holder.status.text = o.statusLabel.ifBlank { o.status }
            holder.status.setTextColor(if (o.status == "REFUNDED") hint else accent)
            holder.title.text = o.title
            holder.title.setTextColor(ink)
            holder.amount.text = getString(R.string.mall_order_amount_fmt, o.qty.coerceAtLeast(1), o.amount)
            holder.amount.setTextColor(hint)
            // UGB 官方单与货架一致，强制本地方块图，避免订单里仍显示圆形 LOGO
            MallUi.loadProductIcon(holder.image, o.iconUrl, officialShelf = o.isOfficial, radiusDp = 10f)
            holder.itemView.setOnClickListener { onClick(o) }
        }

        inner class Holder(view: View) : RecyclerView.ViewHolder(view) {
            val tag: TextView = view.findViewById(R.id.orderTag)
            val shop: TextView = view.findViewById(R.id.orderShop)
            val status: TextView = view.findViewById(R.id.orderStatus)
            val image: ImageView = view.findViewById(R.id.orderImage)
            val title: TextView = view.findViewById(R.id.orderTitle)
            val amount: TextView = view.findViewById(R.id.orderAmount)
        }
    }

    companion object {
        fun start(context: Context) {
            context.startActivity(Intent(context, MallOrdersActivity::class.java))
        }

        internal fun formatTime(raw: String): String = runCatching {
            val src = raw.substringBefore('.').removeSuffix("Z")
            val inFmt = SimpleDateFormat("yyyy-MM-dd'T'HH:mm:ss", Locale.US).apply { timeZone = TimeZone.getTimeZone("UTC") }
            val outFmt = SimpleDateFormat("yyyy-MM-dd HH:mm", Locale.CHINA)
            outFmt.format(inFmt.parse(src)!!)
        }.getOrDefault(raw)
    }
}
