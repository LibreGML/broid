package ge.mo.lin.feature.mall

import android.annotation.SuppressLint
import android.content.Context
import android.content.Intent
import android.os.Bundle
import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import android.widget.CheckBox
import android.widget.EditText
import android.widget.TextView
import androidx.lifecycle.lifecycleScope
import androidx.recyclerview.widget.LinearLayoutManager
import androidx.recyclerview.widget.RecyclerView
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.MallAddress
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.databinding.ActivityMallListBinding
import ge.mo.lin.ui.common.UgbDialog
import kotlinx.coroutines.launch

/** 收货地址簿：增删改、设默认；pick 模式下点选即返回 addressId 给下单面板。 */
class MallAddressActivity : BaseActivity<ActivityMallListBinding>() {
    override val fitsSystemWindowInsets = false

    private val api = NetworkModule.api
    private val pickMode by lazy { intent.getBooleanExtra(EXTRA_PICK, false) }
    private val selectedId by lazy { intent.getStringExtra(EXTRA_ADDRESS_ID).orEmpty() }
    private val adapter = AddressAdapter()
    private var busy = false

    override fun inflateBinding(inflater: LayoutInflater) = ActivityMallListBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        MallUi.applyInsets(this, binding.root, binding.statusBarSpace)
        binding.backButton.setOnClickListener { finish() }
        binding.titleText.setText(if (pickMode) R.string.mall_address_pick_title else R.string.mall_address_title)
        binding.list.layoutManager = LinearLayoutManager(this)
        binding.list.adapter = adapter
        binding.primaryButton.visibility = View.VISIBLE
        binding.primaryButton.setText(R.string.mall_address_add)
        binding.primaryButton.setOnClickListener { edit(null) }
        binding.emptyText.setOnClickListener { load() }
        applyMallTheme()
        load()
    }

    override fun onResume() {
        super.onResume()
        applyMallTheme()
    }

    private fun applyMallTheme() {
        val theme = MallTheme.current()
        MallTheme.pageBg(binding.root, theme)
        MallTheme.tintBack(binding.backButton, theme)
        MallTheme.inkText(binding.titleText, theme)
        MallTheme.mutedText(binding.emptyText, theme)
        MallTheme.buyButton(binding.primaryButton, theme)
    }

    private fun load() {
        lifecycleScope.launch {
            runCatching { api.mallAddresses().data.items }
                .onSuccess { items ->
                    adapter.submit(items)
                    binding.emptyText.visibility = if (items.isEmpty()) View.VISIBLE else View.GONE
                    binding.emptyText.setText(R.string.mall_address_empty)
                }
                .onFailure {
                    binding.emptyText.visibility = View.VISIBLE
                    binding.emptyText.text = getString(R.string.mine_profile_retry, ApiErrorMapper.message(it))
                }
        }
    }

    private fun pick(a: MallAddress) {
        setResult(RESULT_OK, Intent().putExtra(EXTRA_ADDRESS_ID, a.id))
        finish()
    }

    private fun edit(existing: MallAddress?) {
        val form = layoutInflater.inflate(R.layout.dialog_mall_address_edit, null)
        val name = form.findViewById<EditText>(R.id.editName)
        val phone = form.findViewById<EditText>(R.id.editPhone)
        val region = form.findViewById<EditText>(R.id.editRegion)
        val detail = form.findViewById<EditText>(R.id.editDetail)
        val asDefault = form.findViewById<CheckBox>(R.id.editDefault)
        existing?.let {
            name.setText(it.name)
            phone.setText(it.phone)
            region.setText(it.region)
            detail.setText(it.detail)
            asDefault.isChecked = it.isDefault
        }
        UgbDialog.Builder(this)
            .setTitle(if (existing == null) R.string.mall_address_add else R.string.mall_address_edit)
            .setView(form)
            .setDismissOnButton(positive = false)
            .setPositiveButton(R.string.mall_save) { dialog ->
                val body = MallAddress(
                    name = name.text.toString().trim(),
                    phone = phone.text.toString().trim(),
                    region = region.text.toString().trim(),
                    detail = detail.text.toString().trim(),
                    isDefault = asDefault.isChecked,
                )
                if (body.name.isEmpty() || body.phone.isEmpty() || body.detail.isEmpty()) {
                    UgbTip.show(this, R.string.mall_address_invalid)
                    return@setPositiveButton
                }
                if (busy) return@setPositiveButton
                busy = true
                lifecycleScope.launch {
                    runCatching {
                        if (existing == null) api.createMallAddress(body).data
                        else api.updateMallAddress(existing.id, body).data
                    }.onSuccess { saved ->
                        dialog.dismiss()
                        UgbTip.show(this@MallAddressActivity, R.string.mall_address_saved)
                        // 选择模式下新建地址即用
                        if (pickMode && existing == null) pick(saved) else load()
                    }.onFailure {
                        UgbTip.show(this@MallAddressActivity, ApiErrorMapper.message(it))
                    }
                    busy = false
                }
            }
            .setNegativeButton(R.string.mall_cancel)
            .show()
    }

    private fun remove(a: MallAddress) {
        UgbDialog.Builder(this)
            .setMessage(R.string.mall_address_delete_confirm)
            .setPositiveButton(R.string.mall_address_delete) {
                lifecycleScope.launch {
                    runCatching { api.deleteMallAddress(a.id) }
                        .onSuccess { load() }
                        .onFailure { UgbTip.show(this@MallAddressActivity, ApiErrorMapper.message(it)) }
                }
            }
            .setNegativeButton(R.string.mall_cancel)
            .show()
    }

    private fun makeDefault(a: MallAddress) {
        lifecycleScope.launch {
            runCatching { api.defaultMallAddress(a.id) }
                .onSuccess { load() }
                .onFailure { UgbTip.show(this@MallAddressActivity, ApiErrorMapper.message(it)) }
        }
    }

    private inner class AddressAdapter : RecyclerView.Adapter<AddressAdapter.Holder>() {
        private val items = ArrayList<MallAddress>()

        @SuppressLint("NotifyDataSetChanged")
        fun submit(list: List<MallAddress>) {
            items.clear()
            items.addAll(list)
            notifyDataSetChanged()
        }

        override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): Holder =
            Holder(LayoutInflater.from(parent.context).inflate(R.layout.item_mall_address, parent, false))

        override fun getItemCount() = items.size

        override fun onBindViewHolder(holder: Holder, position: Int) {
            val a = items[position]
            holder.name.text = a.name
            holder.phone.text = a.phone
            holder.detail.text = a.oneLine()
            holder.defaultTag.visibility = if (a.isDefault) View.VISIBLE else View.GONE
            holder.setDefault.visibility = if (a.isDefault) View.GONE else View.VISIBLE
            holder.itemView.isSelected = pickMode && a.id == selectedId
            holder.itemView.alpha = if (pickMode && selectedId.isNotBlank() && a.id != selectedId) 0.85f else 1f
            holder.itemView.setOnClickListener { if (pickMode) pick(a) else edit(a) }
            holder.edit.setOnClickListener { edit(a) }
            holder.delete.setOnClickListener { remove(a) }
            holder.setDefault.setOnClickListener { makeDefault(a) }
        }

        inner class Holder(view: View) : RecyclerView.ViewHolder(view) {
            val name: TextView = view.findViewById(R.id.addrName)
            val phone: TextView = view.findViewById(R.id.addrPhone)
            val detail: TextView = view.findViewById(R.id.addrDetail)
            val defaultTag: TextView = view.findViewById(R.id.addrDefault)
            val setDefault: TextView = view.findViewById(R.id.addrSetDefault)
            val edit: TextView = view.findViewById(R.id.addrEdit)
            val delete: TextView = view.findViewById(R.id.addrDelete)
        }
    }

    companion object {
        const val EXTRA_ADDRESS_ID = "address_id"
        private const val EXTRA_PICK = "pick"

        fun start(context: Context) {
            context.startActivity(Intent(context, MallAddressActivity::class.java))
        }

        fun pickIntent(context: Context, currentId: String?): Intent =
            Intent(context, MallAddressActivity::class.java)
                .putExtra(EXTRA_PICK, true)
                .putExtra(EXTRA_ADDRESS_ID, currentId.orEmpty())
    }
}
