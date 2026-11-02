package ge.mo.lin.feature.mine

import android.os.Bundle
import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import android.widget.TextView
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.updatePadding
import androidx.lifecycle.lifecycleScope
import androidx.recyclerview.widget.LinearLayoutManager
import androidx.recyclerview.widget.RecyclerView
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.network.DiamondLedgerItem
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.ui.ScrollFadeReveal
import ge.mo.lin.databinding.ActivityDiamondRecordBinding
import kotlinx.coroutines.launch
import java.text.SimpleDateFormat
import java.util.Locale
import java.util.TimeZone

/** 钻石记录：充值/送礼/兑换流水。 */
class DiamondRecordActivity : BaseActivity<ActivityDiamondRecordBinding>() {
    private val api = NetworkModule.api
    private var fadeReveal: ScrollFadeReveal? = null

    override fun inflateBinding(inflater: LayoutInflater) = ActivityDiamondRecordBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { v, insets ->
            val bars = insets.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout())
            binding.statusBarSpace.layoutParams = binding.statusBarSpace.layoutParams.also { it.height = bars.top }
            binding.statusBarSpace.requestLayout()
            v.updatePadding(bottom = bars.bottom)
            insets
        }
        ViewCompat.requestApplyInsets(binding.root)
        binding.backButton.setOnClickListener { finish() }
        binding.recordList.layoutManager = LinearLayoutManager(this)
        fadeReveal = ScrollFadeReveal(binding.recordList).also { it.attach() }
        load()
    }

    override fun onDestroy() {
        fadeReveal?.detach()
        fadeReveal = null
        super.onDestroy()
    }

    private fun load() {
        lifecycleScope.launch {
            runCatching { api.diamondLedger() }
                .onSuccess { result ->
                    val items = result.data.items
                    if (items.isEmpty()) {
                        binding.emptyState.visibility = View.VISIBLE
                        binding.recordList.visibility = View.GONE
                    } else {
                        binding.emptyState.visibility = View.GONE
                        binding.recordList.visibility = View.VISIBLE
                        binding.recordList.adapter = DiamondRecordAdapter(items)
                        fadeReveal?.onDataChanged()
                    }
                }
                .onFailure {
                    binding.emptyState.visibility = View.VISIBLE
                    binding.recordList.visibility = View.GONE
                }
        }
    }
}

private class DiamondRecordAdapter(
    private val items: List<DiamondLedgerItem>,
) : RecyclerView.Adapter<DiamondRecordAdapter.Holder>() {

    class Holder(view: View) : RecyclerView.ViewHolder(view) {
        val title: TextView = view.findViewById(R.id.recordTitle)
        val time: TextView = view.findViewById(R.id.recordTime)
        val delta: TextView = view.findViewById(R.id.recordDelta)
    }

    override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): Holder {
        val view = LayoutInflater.from(parent.context).inflate(R.layout.item_diamond_record, parent, false)
        return Holder(view)
    }

    override fun getItemCount(): Int = items.size

    override fun onBindViewHolder(holder: Holder, position: Int) {
        val item = items[position]
        holder.title.text = item.title
        holder.time.text = formatTime(item.createdAt)
        val sign = if (item.delta > 0) "+" else ""
        holder.delta.text = "$sign${item.delta}"
        holder.delta.setTextColor(
            if (item.delta >= 0) 0xFF2EBA6F.toInt() else 0xFFFF4D6A.toInt(),
        )
    }

    private fun formatTime(raw: String): String {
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
