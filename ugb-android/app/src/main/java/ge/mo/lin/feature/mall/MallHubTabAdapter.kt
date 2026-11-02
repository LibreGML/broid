package ge.mo.lin.feature.mall

import android.view.LayoutInflater
import android.view.ViewGroup
import android.widget.TextView
import androidx.recyclerview.widget.RecyclerView
import ge.mo.lin.R
import ge.mo.lin.common.network.MallHubTab

/** Hub 顶部分段：完全由后端 tabs 驱动，无业务标签白名单。 */
class MallHubTabAdapter(
    private val onSelect: (MallHubTab) -> Unit,
) : RecyclerView.Adapter<MallHubTabAdapter.VH>() {

    private var items: List<MallHubTab> = emptyList()
    private var selectedKey: String = "__all__"

    fun submit(tabs: List<MallHubTab>, selected: String) {
        items = tabs
        selectedKey = selected
        notifyDataSetChanged()
    }

    fun selectedKey(): String = selectedKey

    override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): VH {
        val view = LayoutInflater.from(parent.context)
            .inflate(R.layout.item_mall_hub_tab, parent, false) as TextView
        return VH(view)
    }

    override fun onBindViewHolder(holder: VH, position: Int) {
        val tab = items[position]
        val on = tab.key == selectedKey
        holder.chip.text = tab.title
        holder.chip.setBackgroundResource(if (on) R.drawable.bg_mall_tab_on else R.drawable.bg_mall_tab_off)
        // 选中白字；未选中用与页主题一致的玫紫灰，避免冷灰跳色
        holder.chip.setTextColor(if (on) 0xFFFFFFFF.toInt() else 0xFF9A6B8C.toInt())
        holder.chip.setOnClickListener {
            if (selectedKey == tab.key) return@setOnClickListener
            selectedKey = tab.key
            notifyDataSetChanged()
            onSelect(tab)
        }
    }

    override fun getItemCount(): Int = items.size

    class VH(val chip: TextView) : RecyclerView.ViewHolder(chip)
}
