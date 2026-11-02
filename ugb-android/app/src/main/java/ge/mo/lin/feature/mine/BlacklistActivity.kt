package ge.mo.lin.feature.mine

import android.graphics.Outline
import android.os.Bundle
import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import android.view.ViewOutlineProvider
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.lifecycle.lifecycleScope
import androidx.recyclerview.widget.LinearLayoutManager
import androidx.recyclerview.widget.RecyclerView
import coil.load
import coil.transform.CircleCropTransformation
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.config.MediaUrl
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.BlockUserItem
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.databinding.ActivityBlacklistBinding
import ge.mo.lin.databinding.ItemBlacklistUserBinding
import kotlinx.coroutines.launch
import ge.mo.lin.common.ui.ScrollFadeReveal
import ge.mo.lin.common.ui.UgbTip

/** 黑名单管理，对齐 CUCU BlacklistActivity；读写 Nest BlockRelation。 */
class BlacklistActivity : BaseActivity<ActivityBlacklistBinding>() {
    override fun inflateBinding(inflater: LayoutInflater) = ActivityBlacklistBinding.inflate(inflater)

    private val api = NetworkModule.api
    private val items = mutableListOf<BlockUserItem>()
    private val adapter = Adapter(
        items = items,
        onUnblock = { item -> unblock(item) },
        onOpenProfile = { item -> UserProfileActivity.start(this, item.id.toString()) },
    )
    private var fadeReveal: ScrollFadeReveal? = null

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { _, insets ->
            val bars = insets.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout())
            binding.statusBarSpace.layoutParams = binding.statusBarSpace.layoutParams.also { it.height = bars.top }
            binding.statusBarSpace.requestLayout()
            insets
        }
        ViewCompat.requestApplyInsets(binding.root)
        binding.backButton.setOnClickListener { finish() }
        binding.userList.layoutManager = LinearLayoutManager(this)
        binding.userList.adapter = adapter
        fadeReveal = ScrollFadeReveal(binding.userList).also { it.attach() }
        load()
    }

    override fun onResume() {
        super.onResume()
        load()
    }

    override fun onDestroy() {
        fadeReveal?.detach()
        fadeReveal = null
        super.onDestroy()
    }

    private fun load() {
        lifecycleScope.launch {
            runCatching { api.myBlocks() }
                .onSuccess { list ->
                    items.clear()
                    items.addAll(list)
                    adapter.notifyDataSetChanged()
                    fadeReveal?.onDataChanged()
                    renderEmpty()
                }
                .onFailure {
                    UgbTip.error(this@BlacklistActivity, ApiErrorMapper.message(it).ifBlank {
                        getString(R.string.blacklist_load_failed)
                    })
                    renderEmpty()
                }
        }
    }

    private fun unblock(item: BlockUserItem) {
        lifecycleScope.launch {
            runCatching { api.unblockUser(item.id.toString()) }
                .onSuccess {
                    val idx = items.indexOfFirst { it.id == item.id }
                    if (idx >= 0) {
                        items.removeAt(idx)
                        adapter.notifyItemRemoved(idx)
                    }
                    UgbTip.success(
                        this@BlacklistActivity,
                        getString(R.string.blacklist_unblocked_fmt, item.nickname.ifBlank { "用户" }),
                    )
                    renderEmpty()
                }
                .onFailure {
                    UgbTip.error(this@BlacklistActivity, ApiErrorMapper.message(it).ifBlank {
                        getString(R.string.blacklist_unblock_failed)
                    })
                }
        }
    }

    private fun renderEmpty() {
        val empty = items.isEmpty()
        binding.emptyPanel.visibility = if (empty) View.VISIBLE else View.GONE
        binding.userList.visibility = if (empty) View.GONE else View.VISIBLE
    }

    private class Adapter(
        private val items: List<BlockUserItem>,
        private val onUnblock: (BlockUserItem) -> Unit,
        private val onOpenProfile: (BlockUserItem) -> Unit,
    ) : RecyclerView.Adapter<Adapter.Holder>() {
        class Holder(val binding: ItemBlacklistUserBinding) : RecyclerView.ViewHolder(binding.root)

        override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): Holder {
            val binding = ItemBlacklistUserBinding.inflate(LayoutInflater.from(parent.context), parent, false)
            return Holder(binding)
        }

        override fun onBindViewHolder(holder: Holder, position: Int) {
            val item = items[position]
            val b = holder.binding
            b.nickname.text = item.nickname.ifBlank { "用户" }
            val date = item.createdAt.orEmpty().ifBlank { "—" }
            b.reason.text = b.root.context.getString(R.string.blacklist_reason_fmt, date)
            ge.mo.lin.common.ui.CircularAvatar.load(
                b.avatar,
                item.avatarUrl,
                placeholder = R.drawable.ugb_blacklist_avatar_a,
            )
            b.avatar.setOnClickListener { onOpenProfile(item) }
            b.root.setOnClickListener { onOpenProfile(item) }
            b.unblock.setOnClickListener { onUnblock(item) }
        }

        override fun getItemCount(): Int = items.size
    }
}
