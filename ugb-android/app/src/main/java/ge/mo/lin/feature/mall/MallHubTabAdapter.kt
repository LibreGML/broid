package ge.mo.lin.feature.mall

import android.view.LayoutInflater
import android.view.ViewGroup
import android.widget.TextView
import androidx.recyclerview.widget.RecyclerView
import ge.mo.lin.R
import ge.mo.lin.common.network.MallHubTab
import ge.mo.lin.common.prefs.ChatThemePalette

/** Hub 顶部分段：完全由后端 tabs 驱动，选中态跟随主题色。 */
class MallHubTabAdapter(
    private val onSelect: (MallHubTab) -> Unit,
) : RecyclerView.Adapter<MallHubTabAdapter.VH>() {

    private var items: List<MallHubTab> = emptyList()
    private var selectedKey: String = "__all__"
    private var palette: ChatThemePalette = ChatThemePalette.current()

    fun submit(tabs: List<MallHubTab>, selected: String, theme: ChatThemePalette = ChatThemePalette.current()) {
        items = tabs
        selectedKey = selected
        palette = theme
        notifyDataSetChanged()
    }

    fun selectedKey(): String = selectedKey

    fun applyTheme(theme: ChatThemePalette) {
        palette = theme
        notifyDataSetChanged()
    }

    override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): VH {
        val view = LayoutInflater.from(parent.context)
            .inflate(R.layout.item_mall_hub_tab, parent, false) as TextView
        return VH(view)
    }

    override fun onBindViewHolder(holder: VH, position: Int) {
        val tab = items[position]
        val on = tab.key == selectedKey
        val density = holder.chip.resources.displayMetrics.density
        holder.chip.text = tab.title
        holder.chip.background = if (on) MallTheme.tabOn(density, palette) else MallTheme.tabOff(density, palette)
        holder.chip.setTextColor(if (on) 0xFFFFFFFF.toInt() else palette.ink)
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
