package ge.mo.lin.feature.trend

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
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.network.TopicAggItem
import ge.mo.lin.databinding.ActivityTopicBinding
import kotlinx.coroutines.launch
import ge.mo.lin.common.ui.ScrollFadeReveal
import ge.mo.lin.common.ui.UgbTip

/** 话题列表（page037）：ugb_trend 内容 #话题# 聚合 + 话题动态流。 */
class TopicActivity : BaseActivity<ActivityTopicBinding>() {
    private val api = NetworkModule.api
    private var topicFadeReveal: ScrollFadeReveal? = null

    override fun inflateBinding(inflater: LayoutInflater) = ActivityTopicBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { v, insets ->
            val bars = insets.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout())
            v.updatePadding(top = bars.top, bottom = bars.bottom)
            insets
        }
        binding.backButton.setOnClickListener { finish() }
        binding.topicGrid.layoutManager = LinearLayoutManager(this)
        binding.topicGrid.isNestedScrollingEnabled = false
        binding.topicFeedList.layoutManager = LinearLayoutManager(this)
        binding.topicFeedList.isNestedScrollingEnabled = false
        topicFadeReveal = ScrollFadeReveal(binding.topicScroll, binding.topicGrid).also { it.attach() }
        loadTopics()
    }

    override fun onDestroy() {
        topicFadeReveal?.detach()
        topicFadeReveal = null
        super.onDestroy()
    }

    private fun loadTopics() {
        lifecycleScope.launch {
            runCatching { api.trendTopics() }
                .onSuccess { result ->
                    val items = result.data.items
                    binding.topicsEmpty.visibility = if (items.isEmpty()) View.VISIBLE else View.GONE
                    binding.topicGrid.visibility = if (items.isEmpty()) View.GONE else View.VISIBLE
                    binding.topicGrid.adapter = TopicAdapter(items) { topic -> openTopicFeed(topic) }
                    topicFadeReveal?.onDataChanged()
                }
                .onFailure {
                    UgbTip.show(binding.root, ApiErrorMapper.message(it))
                }
        }
    }

    private fun openTopicFeed(topic: TopicAggItem) {
        TopicDetailActivity.start(this, topic.name)
    }
}

private class TopicAdapter(
    private val items: List<TopicAggItem>,
    private val onClick: (TopicAggItem) -> Unit,
) : RecyclerView.Adapter<TopicAdapter.Holder>() {

    override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): Holder {
        val view = LayoutInflater.from(parent.context).inflate(R.layout.item_topic, parent, false)
        return Holder(view)
    }

    override fun getItemCount(): Int = items.size

    override fun onBindViewHolder(holder: Holder, position: Int) {
        val item = items[position]
        holder.itemView.setOnClickListener { onClick(item) }
        holder.name.text = item.name
        holder.count.text = "${item.count} 条动态"
    }

    class Holder(view: View) : RecyclerView.ViewHolder(view) {
        val name: TextView = view.findViewById(R.id.topicName)
        val count: TextView = view.findViewById(R.id.topicCount)
    }
}
