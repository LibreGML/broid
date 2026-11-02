package ge.mo.lin.feature.mine

import android.content.Context
import android.content.Intent
import android.graphics.Color
import android.os.Bundle
import android.view.LayoutInflater
import android.view.View
import android.widget.TextView
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.lifecycle.lifecycleScope
import androidx.recyclerview.widget.LinearLayoutManager
import androidx.recyclerview.widget.RecyclerView
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.DiamondLedgerItem
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.databinding.ActivityWalletBinding
import ge.mo.lin.ui.common.UgbDialog
import kotlinx.coroutines.launch
import java.text.NumberFormat
import java.text.SimpleDateFormat
import java.util.Locale
import java.util.TimeZone

/** 钱包：唯一货币 U币；充值 / 商城 / 流水。 */
class WalletActivity : BaseActivity<ActivityWalletBinding>() {
    override val fitsSystemWindowInsets = false

    private val api = NetworkModule.api
    private var balanceU = 0L
    private var balanceWelfare = 0L
    private var balancePaid = 0L
    private var todayWelfareLeft = 10L
    private val numberFmt = NumberFormat.getIntegerInstance(Locale.CHINA)

    override fun inflateBinding(inflater: LayoutInflater) = ActivityWalletBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        window.statusBarColor = Color.TRANSPARENT
        window.navigationBarColor = Color.TRANSPARENT
        if (android.os.Build.VERSION.SDK_INT >= android.os.Build.VERSION_CODES.Q) {
            window.isNavigationBarContrastEnforced = false
            window.isStatusBarContrastEnforced = false
        }
        androidx.core.view.WindowCompat.getInsetsController(window, window.decorView).apply {
            isAppearanceLightStatusBars = true
            isAppearanceLightNavigationBars = true
        }
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { _, insets ->
            val bars = insets.getInsets(
                WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout(),
            )
            binding.statusBarSpace.layoutParams = binding.statusBarSpace.layoutParams.also {
                it.height = bars.top
            }
            binding.statusBarSpace.requestLayout()
            binding.walletScroll.setPadding(
                binding.walletScroll.paddingLeft,
                binding.walletScroll.paddingTop,
                binding.walletScroll.paddingRight,
                bars.bottom + (20 * resources.displayMetrics.density).toInt(),
            )
            insets
        }
        ViewCompat.requestApplyInsets(binding.root)

        WalletBalanceTilt.attach(binding.balanceCard)

        binding.backButton.setOnClickListener { finish() }
        binding.actionExchange.setOnClickListener {
            startActivity(Intent(this, DiamondRecordActivity::class.java))
        }
        binding.tipExchangeLink.setOnClickListener {
            startActivity(Intent(this, RechargeActivity::class.java))
        }
        binding.actionRecharge.setOnClickListener {
            startActivity(Intent(this, RechargeActivity::class.java))
        }
        binding.mallEntry.setOnClickListener {
            ge.mo.lin.feature.mall.MallHubActivity.start(this)
        }
        binding.actionTips.setOnClickListener { showTipsDialog() }
        binding.ledgerList.layoutManager = LinearLayoutManager(this)
        binding.ledgerList.itemAnimator = null
        load()
    }

    override fun onResume() {
        super.onResume()
        refreshBalanceOnly()
    }

    private fun load() {
        binding.loading.visibility = View.VISIBLE
        binding.ledgerEmpty.visibility = View.GONE
        binding.ledgerList.visibility = View.GONE
        lifecycleScope.launch {
            val walletResult = runCatching { api.walletMe().data }
            val ledgerResult = runCatching {
                runCatching { api.uLedger().data.items }.getOrElse { api.diamondLedger().data.items }
            }
            binding.loading.visibility = View.GONE
            walletResult
                .onSuccess { bal ->
                    balanceU = bal.uBalance()
                    balanceWelfare = bal.balanceWelfare
                    balancePaid = bal.balancePaid
                    todayWelfareLeft = bal.todayWelfareLeft
                    renderBalance()
                }
                .onFailure {
                    UgbTip.error(this@WalletActivity, ApiErrorMapper.message(it))
                }
            ledgerResult
                .onSuccess { items ->
                    if (items.isEmpty()) {
                        binding.ledgerList.visibility = View.GONE
                        binding.ledgerEmpty.visibility = View.VISIBLE
                    } else {
                        binding.ledgerEmpty.visibility = View.GONE
                        binding.ledgerList.visibility = View.VISIBLE
                        binding.ledgerList.adapter = WalletLedgerAdapter(items)
                    }
                }
                .onFailure {
                    binding.ledgerList.visibility = View.GONE
                    binding.ledgerEmpty.visibility = View.VISIBLE
                }
        }
    }

    private fun refreshBalanceOnly() {
        lifecycleScope.launch {
            runCatching { api.walletMe().data }
                .onSuccess { bal ->
                    balanceU = bal.uBalance()
                    balanceWelfare = bal.balanceWelfare
                    balancePaid = bal.balancePaid
                    todayWelfareLeft = bal.todayWelfareLeft
                    renderBalance()
                }
        }
    }

    private fun renderBalance() {
        binding.silverValue.text = numberFmt.format(balanceU)
        binding.diamondChip.text = getString(R.string.wallet_welfare_left_fmt, todayWelfareLeft)
        binding.todaySilver.text = numberFmt.format(balanceWelfare)
        binding.totalSilver.text = numberFmt.format(balancePaid)
    }

    private fun showTipsDialog() {
        UgbDialog.confirm(
            context = this,
            title = getString(R.string.wallet_tips_title),
            message = getString(R.string.wallet_tips),
            positiveText = getString(R.string.wallet_action_recharge),
            negativeText = getString(android.R.string.cancel),
            onPositive = {
                startActivity(Intent(this, RechargeActivity::class.java))
            },
            onNegative = null,
        )
    }

    companion object {
        fun intent(context: Context): Intent = Intent(context, WalletActivity::class.java)

        fun start(context: Context) {
            context.startActivity(intent(context))
        }
    }
}

private class WalletLedgerAdapter(
    private val items: List<DiamondLedgerItem>,
) : RecyclerView.Adapter<WalletLedgerAdapter.Holder>() {

    class Holder(view: View) : RecyclerView.ViewHolder(view) {
        val title: TextView = view.findViewById(R.id.recordTitle)
        val time: TextView = view.findViewById(R.id.recordTime)
        val delta: TextView = view.findViewById(R.id.recordDelta)
    }

    override fun onCreateViewHolder(parent: android.view.ViewGroup, viewType: Int): Holder {
        val view = LayoutInflater.from(parent.context).inflate(R.layout.item_diamond_record, parent, false)
        return Holder(view)
    }

    override fun getItemCount(): Int = items.size

    override fun onBindViewHolder(holder: Holder, position: Int) {
        val item = items[position]
        holder.title.text = item.title
        holder.time.text = formatLedgerTime(item.createdAt)
        val sign = if (item.delta > 0) "+" else ""
        holder.delta.text = "$sign${item.delta}"
        holder.delta.setTextColor(
            if (item.delta >= 0) 0xFF2FAE6A.toInt() else 0xFFE07050.toInt(),
        )
    }

    private fun formatLedgerTime(raw: String): String {
        if (raw.isBlank()) return ""
        return try {
            val inFmt = SimpleDateFormat("yyyy-MM-dd'T'HH:mm:ss", Locale.US).apply {
                timeZone = TimeZone.getTimeZone("UTC")
            }
            val outFmt = SimpleDateFormat("MM-dd HH:mm", Locale.CHINA)
            val parsed = inFmt.parse(raw.substringBefore('.')) ?: return raw
            outFmt.format(parsed)
        } catch (_: Exception) {
            raw.take(16).replace('T', ' ')
        }
    }
}
