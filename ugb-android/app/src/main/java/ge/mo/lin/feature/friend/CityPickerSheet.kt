package ge.mo.lin.feature.friend

import android.content.Context
import android.graphics.Color
import android.view.Gravity
import android.view.ViewGroup
import android.widget.LinearLayout
import android.widget.TextView
import androidx.core.content.ContextCompat
import androidx.recyclerview.widget.LinearLayoutManager
import androidx.recyclerview.widget.RecyclerView
import com.google.android.material.bottomsheet.BottomSheetDialog
import ge.mo.lin.R
import ge.mo.lin.common.network.CityCatalog
import ge.mo.lin.common.network.CityProvinceItem

/** Province → city picker sheet for friend filters / plaza city tab. */
object CityPickerSheet {
    fun show(
        context: Context,
        catalog: CityCatalog,
        onLocate: () -> Unit,
        onPicked: (String) -> Unit,
        onClear: () -> Unit,
        showLocate: Boolean = true,
        clearLabel: String? = null,
    ) {
        val density = context.resources.displayMetrics.density
        fun dp(v: Int) = (v * density).toInt()
        val dialog = BottomSheetDialog(context)
        val root = LinearLayout(context).apply {
            orientation = LinearLayout.VERTICAL
            setBackgroundResource(R.drawable.bg_bottom_sheet_round)
            setPadding(dp(16), dp(16), dp(16), dp(24))
        }
        root.addView(TextView(context).apply {
            text = context.getString(R.string.friend_city_picker_title)
            setTextColor(0xFF1A1625.toInt())
            textSize = 17f
            paint.isFakeBoldText = true
        })
        val actionRow = LinearLayout(context).apply {
            orientation = LinearLayout.HORIZONTAL
            gravity = Gravity.CENTER_VERTICAL
            setPadding(0, dp(12), 0, dp(8))
        }
        if (showLocate) {
            actionRow.addView(
                actionChip(context, context.getString(R.string.friend_city_locate), true) {
                    dialog.dismiss()
                    onLocate()
                },
                LinearLayout.LayoutParams(
                    ViewGroup.LayoutParams.WRAP_CONTENT,
                    ViewGroup.LayoutParams.WRAP_CONTENT,
                ),
            )
        }
        actionRow.addView(
            actionChip(
                context,
                clearLabel ?: context.getString(R.string.friend_city_clear),
                !showLocate,
            ) {
                dialog.dismiss()
                onClear()
            },
            LinearLayout.LayoutParams(
                ViewGroup.LayoutParams.WRAP_CONTENT,
                ViewGroup.LayoutParams.WRAP_CONTENT,
            ).apply { marginStart = if (showLocate) dp(8) else 0 },
        )
        root.addView(actionRow)

        if (catalog.hot.isNotEmpty()) {
            root.addView(sectionLabel(context, context.getString(R.string.friend_city_hot)))
            val hotWrap = LinearLayout(context).apply { orientation = LinearLayout.VERTICAL }
            var row = LinearLayout(context).apply { orientation = LinearLayout.HORIZONTAL }
            catalog.hot.forEachIndexed { index, city ->
                if (index > 0 && index % 4 == 0) {
                    hotWrap.addView(row)
                    row = LinearLayout(context).apply {
                        orientation = LinearLayout.HORIZONTAL
                        setPadding(0, dp(8), 0, 0)
                    }
                }
                row.addView(cityChip(context, city) {
                    dialog.dismiss()
                    onPicked(city)
                }.apply {
                    val lp = LinearLayout.LayoutParams(0, dp(34), 1f)
                    lp.marginEnd = dp(8)
                    layoutParams = lp
                })
            }
            hotWrap.addView(row)
            root.addView(hotWrap)
        }

        root.addView(sectionLabel(context, context.getString(R.string.friend_city_all)).apply {
            setPadding(0, dp(14), 0, dp(6))
        })

        val list = RecyclerView(context).apply {
            layoutManager = LinearLayoutManager(context)
            layoutParams = LinearLayout.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT,
                dp(420),
            )
            adapter = ProvinceAdapter(catalog.provinces) { city ->
                dialog.dismiss()
                onPicked(city)
            }
        }
        root.addView(list)
        dialog.setContentView(root)
        dialog.show()
    }

    private fun sectionLabel(context: Context, text: String) = TextView(context).apply {
        this.text = text
        setTextColor(0xFF7A5EB8.toInt())
        textSize = 13f
        paint.isFakeBoldText = true
        setPadding(0, 0, 0, (6 * context.resources.displayMetrics.density).toInt())
    }

    private fun actionChip(
        context: Context,
        label: String,
        primary: Boolean,
        onClick: () -> Unit,
    ): TextView {
        val density = context.resources.displayMetrics.density
        return TextView(context).apply {
            text = label
            gravity = Gravity.CENTER
            textSize = 13f
            paint.isFakeBoldText = true
            setPadding((14 * density).toInt(), 0, (14 * density).toInt(), 0)
            minHeight = (36 * density).toInt()
            if (primary) {
                setTextColor(Color.WHITE)
                setBackgroundResource(R.drawable.bg_friend_search_btn)
            } else {
                setTextColor(0xFF7A5EB8.toInt())
                setBackgroundResource(R.drawable.bg_friend_reset_btn)
            }
            setOnClickListener { onClick() }
        }
    }

    private fun cityChip(context: Context, city: String, onClick: () -> Unit): TextView {
        return TextView(context).apply {
            text = city
            gravity = Gravity.CENTER
            textSize = 13f
            setTextColor(ContextCompat.getColor(context, R.color.ugb_primary_deep))
            setBackgroundResource(R.drawable.bg_friend_chip_normal)
            setOnClickListener { onClick() }
        }
    }

    private class ProvinceAdapter(
        private val provinces: List<CityProvinceItem>,
        private val onCity: (String) -> Unit,
    ) : RecyclerView.Adapter<ProvinceAdapter.VH>() {
        private var expanded = -1

        class VH(val root: LinearLayout) : RecyclerView.ViewHolder(root) {
            val title: TextView = TextView(root.context)
            val cities: LinearLayout = LinearLayout(root.context)
        }

        override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): VH {
            val density = parent.resources.displayMetrics.density
            val root = LinearLayout(parent.context).apply {
                orientation = LinearLayout.VERTICAL
                layoutParams = RecyclerView.LayoutParams(
                    ViewGroup.LayoutParams.MATCH_PARENT,
                    ViewGroup.LayoutParams.WRAP_CONTENT,
                )
                setPadding(0, (4 * density).toInt(), 0, (4 * density).toInt())
            }
            return VH(root).also { vh ->
                vh.title.apply {
                    textSize = 15f
                    setTextColor(0xFF1A1625.toInt())
                    paint.isFakeBoldText = true
                    setPadding(0, (10 * density).toInt(), 0, (8 * density).toInt())
                }
                vh.cities.orientation = LinearLayout.VERTICAL
                root.addView(vh.title)
                root.addView(vh.cities)
            }
        }

        override fun getItemCount() = provinces.size

        override fun onBindViewHolder(holder: VH, position: Int) {
            val item = provinces[position]
            val open = expanded == position
            holder.title.text = if (open) "▾ ${item.province}" else "▸ ${item.province}"
            holder.title.setOnClickListener {
                val previous = expanded
                expanded = if (open) -1 else holder.bindingAdapterPosition
                if (previous >= 0) notifyItemChanged(previous)
                notifyItemChanged(holder.bindingAdapterPosition)
            }
            holder.cities.removeAllViews()
            if (!open) return
            val density = holder.root.resources.displayMetrics.density
            item.cities.forEach { city ->
                holder.cities.addView(TextView(holder.root.context).apply {
                    text = city
                    textSize = 14f
                    setTextColor(0xFF4A4260.toInt())
                    setPadding((18 * density).toInt(), (10 * density).toInt(), 0, (10 * density).toInt())
                    setOnClickListener { onCity(city) }
                })
            }
        }
    }
}
