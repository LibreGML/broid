package ge.mo.lin.feature.message

import android.content.Context
import android.content.Intent
import android.os.Bundle
import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import android.widget.ImageView
import android.widget.TextView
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
import ge.mo.lin.common.network.FateRecordItem
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.ui.ScrollFadeReveal
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.databinding.ActivityMatchRecordBinding
import ge.mo.lin.feature.mine.ChatActivity
import kotlinx.coroutines.launch

/** 匹配记录页：展示服务端随缘匹配日志 + 再匹配入口。 */
class MatchRecordActivity : BaseActivity<ActivityMatchRecordBinding>() {
    private val api = NetworkModule.api
    private val adapter = MatchRecordAdapter { openChat(it) }
    private var fadeReveal: ScrollFadeReveal? = null

    override fun inflateBinding(inflater: LayoutInflater) = ActivityMatchRecordBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { _, insets ->
            val bars = insets.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout())
            binding.statusBarSpace.layoutParams = binding.statusBarSpace.layoutParams
                .also { it.height = bars.top }
            binding.statusBarSpace.requestLayout()
            insets
        }
        ViewCompat.requestApplyInsets(binding.root)
        binding.backButton.setOnClickListener { finish() }
        binding.startMatchButton.setOnClickListener { FateMatchActivity.start(this) }
        binding.emptyStartButton.setOnClickListener { FateMatchActivity.start(this) }
        binding.recordList.layoutManager = LinearLayoutManager(this)
        binding.recordList.adapter = adapter
        fadeReveal = ScrollFadeReveal(binding.recordList).also { it.attach() }
        load()
    }

    override fun onDestroy() {
        fadeReveal?.detach()
        fadeReveal = null
        super.onDestroy()
    }

    override fun onResume() {
        super.onResume()
        load()
    }

    private fun load() {
        lifecycleScope.launch {
            runCatching { api.fateRecords(limit = 50).data.items }
                .onSuccess { rows ->
                    adapter.submit(rows)
                    fadeReveal?.onDataChanged()
                    val empty = rows.isEmpty()
                    binding.emptyState.visibility = if (empty) View.VISIBLE else View.GONE
                    binding.recordList.visibility = if (empty) View.GONE else View.VISIBLE
                }
                .onFailure {
                    UgbTip.show(this@MatchRecordActivity, ApiErrorMapper.message(it))
                }
        }
    }

    private fun openChat(item: FateRecordItem) {
        val cid = item.conversationId.takeIf { it.isNotBlank() } ?: return
        startActivity(
            Intent(this, ChatActivity::class.java)
                .putExtra(ChatActivity.EXTRA_CONVERSATION_ID, cid)
                .putExtra(ChatActivity.EXTRA_PEER_NAME, item.nickname.ifBlank { "游伴" })
                .putExtra(ChatActivity.EXTRA_PEER_ID, item.peerId),
        )
    }

    companion object {
        fun start(context: Context) {
            context.startActivity(Intent(context, MatchRecordActivity::class.java))
        }
    }
}

private class MatchRecordAdapter(
    private val onOpen: (FateRecordItem) -> Unit,
) : RecyclerView.Adapter<MatchRecordAdapter.Holder>() {
    private val items = mutableListOf<FateRecordItem>()

    class Holder(view: View) : RecyclerView.ViewHolder(view) {
        val avatar: ImageView = view.findViewById(R.id.avatar)
        val nickname: TextView = view.findViewById(R.id.nickname)
        val lastMessage: TextView = view.findViewById(R.id.lastMessage)
        val timeText: TextView = view.findViewById(R.id.timeText)
    }

    fun submit(rows: List<FateRecordItem>) {
        items.clear()
        items.addAll(rows)
        notifyDataSetChanged()
    }

    override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): Holder {
        val view = LayoutInflater.from(parent.context).inflate(R.layout.item_match_record, parent, false)
        return Holder(view)
    }

    override fun getItemCount(): Int = items.size

    override fun onBindViewHolder(holder: Holder, position: Int) {
        val item = items[position]
        holder.nickname.text = item.nickname.ifBlank { "游伴" }
        holder.lastMessage.text = "随缘匹配成功"
        holder.timeText.text = item.matchedAt.takeIf { it.isNotBlank() }?.let { formatRelativeTime(it) }.orEmpty()
        ge.mo.lin.common.ui.CircularAvatar.load(holder.avatar, item.avatarUrl)
        holder.itemView.setOnClickListener { onOpen(item) }
    }
}
