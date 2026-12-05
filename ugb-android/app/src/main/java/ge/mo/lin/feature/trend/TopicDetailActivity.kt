package ge.mo.lin.feature.trend

import android.content.Intent
import android.os.Bundle
import android.view.LayoutInflater
import android.view.View
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.lifecycle.lifecycleScope
import androidx.recyclerview.widget.LinearLayoutManager
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.network.TrendItem
import ge.mo.lin.databinding.ActivityTopicDetailBinding
import kotlinx.coroutines.launch
import ge.mo.lin.common.ui.ScrollFadeReveal
import ge.mo.lin.common.ui.UgbTip

/** 话题详情（page037）：话题横幅卡 + 推荐(热)/最新 tab + 话题动态流 + 参加话题。 */
class TopicDetailActivity : BaseActivity<ActivityTopicDetailBinding>() {
    private val api = NetworkModule.api
    private val topic: String by lazy { intent.getStringExtra(EXTRA_TOPIC).orEmpty() }
    private var hotTab = false
    private var fadeReveal: ScrollFadeReveal? = null
    /** 热点/最新切换代次：迟到的旧 Tab 响应必须丢弃，否则会覆盖刚切到的新列表。 */
    private val feedEpoch = ge.mo.lin.common.util.RequestEpoch()

    override fun inflateBinding(inflater: LayoutInflater) = ActivityTopicDetailBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { v, insets ->
            val bars = insets.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout())
            binding.statusBarSpace.layoutParams = binding.statusBarSpace.layoutParams
                .also { it.height = bars.top }
            binding.statusBarSpace.requestLayout()
            (binding.joinButton.layoutParams as? androidx.constraintlayout.widget.ConstraintLayout.LayoutParams)?.let { lp ->
                lp.bottomMargin = bars.bottom + (18 * resources.displayMetrics.density).toInt()
                binding.joinButton.layoutParams = lp
            }
            insets
        }
        ViewCompat.requestApplyInsets(binding.root)
        if (topic.isBlank()) {
            finish()
            return
        }
        binding.backButton.setOnClickListener { finish() }
        binding.topicName.text = getString(R.string.topic_hash_title, topic)
        val coverRes = intent.getIntExtra(EXTRA_COVER_RES, R.drawable.post_topic_bg1)
        binding.topicIcon.setImageResource(coverRes)
        binding.topicIcon.post {
            binding.topicIcon.clipToOutline = true
            binding.topicIcon.outlineProvider = object : android.view.ViewOutlineProvider() {
                override fun getOutline(view: android.view.View, outline: android.graphics.Outline) {
                    val r = 12f * resources.displayMetrics.density
                    outline.setRoundRect(0, 0, view.width, view.height, r)
                }
            }
            binding.topicIcon.invalidateOutline()
        }
        binding.feedList.layoutManager = LinearLayoutManager(this)
        fadeReveal = ScrollFadeReveal(binding.feedList).also { it.attach() }
        binding.tabHot.setOnClickListener { selectTab(hot = true) }
        binding.tabNew.setOnClickListener { selectTab(hot = false) }
        binding.joinButton.setOnClickListener {
            lifecycleScope.launch {
                if (!TrendQuotaGate.ensureCanPublish(this@TopicDetailActivity)) return@launch
                startActivity(
                    Intent(this@TopicDetailActivity, TrendPostActivity::class.java)
                        .putExtra(TrendPostActivity.EXTRA_TOPIC, topic),
                )
            }
        }
        loadTopicInfo()
        selectTab(hot = true)
    }

    override fun onDestroy() {
        fadeReveal?.detach()
        fadeReveal = null
        super.onDestroy()
    }

    private fun selectTab(hot: Boolean) {
        hotTab = hot
        binding.tabHot.setTextColor(if (hot) 0xFF181818.toInt() else 0xFF999999.toInt())
        binding.tabHot.setTypeface(null, if (hot) android.graphics.Typeface.BOLD else android.graphics.Typeface.NORMAL)
        binding.tabNew.setTextColor(if (hot) 0xFF999999.toInt() else 0xFF181818.toInt())
        binding.tabNew.setTypeface(null, if (hot) android.graphics.Typeface.NORMAL else android.graphics.Typeface.BOLD)
        binding.tabIndicatorHot.visibility = if (hot) View.VISIBLE else View.INVISIBLE
        binding.tabIndicatorNew.visibility = if (hot) View.INVISIBLE else View.VISIBLE
        loadFeed()
    }

    private fun loadTopicInfo() {
        lifecycleScope.launch {
            runCatching { api.topicInfo(topic) }
                .onSuccess { result ->
                    val desc = result.data.description
                    binding.topicDescription.text = desc.ifBlank { getString(R.string.topic_meta_fmt, result.data.trendCount) }
                    binding.topicDescription.visibility = View.VISIBLE
                    binding.topicMeta.visibility = View.GONE
                }
                .onFailure { /* 横幅信息失败不阻塞动态流 */ }
        }
    }

    private fun loadFeed() {
        val token = feedEpoch.next()
        lifecycleScope.launch {
            runCatching { api.topicTrends(topic, sort = if (hotTab) "hot" else null) }
                .onSuccess { result ->
                    if (!feedEpoch.isCurrent(token)) return@onSuccess
                    render(result.data.items)
                }
                .onFailure {
                    if (!feedEpoch.isCurrent(token)) return@onFailure
                    UgbTip.show(binding.root, ApiErrorMapper.message(it))
                }
        }
    }

    private fun render(items: List<TrendItem>) {
        binding.feedEmpty.visibility = if (items.isEmpty()) View.VISIBLE else View.GONE
        binding.feedList.adapter = TrendFeedAdapter(
            items = items,
            onClick = { trend ->
                startActivity(
                    Intent(this, TrendDetailActivity::class.java)
                        .putExtra(TrendDetailActivity.EXTRA_TREND_ID, trend.id),
                )
            },
            onComment = { trend ->
                startActivity(
                    Intent(this, TrendDetailActivity::class.java)
                        .putExtra(TrendDetailActivity.EXTRA_TREND_ID, trend.id)
                        .putExtra(TrendDetailActivity.EXTRA_FOCUS_COMMENT, true),
                )
            },
            onShare = { trend ->
                val payload = "${trend.nickname}：${displayTrendContent(trend.content)}"
                val send = Intent(Intent.ACTION_SEND).apply {
                    type = "text/plain"
                    putExtra(Intent.EXTRA_TEXT, payload)
                }
                runCatching {
                    startActivity(Intent.createChooser(send, getString(R.string.trend_share)))
                }.onFailure {
                    UgbTip.show(binding.root, R.string.trend_share_no_app)
                }
            },
            onHi = { trend ->
                val uid = trend.userId.takeIf { it.isNotBlank() } ?: return@TrendFeedAdapter
                val me = ge.mo.lin.common.storage.SessionStore().userId
                if (uid == me) return@TrendFeedAdapter
                lifecycleScope.launch {
                    runCatching {
                        val conv = api.directConversation(
                            ge.mo.lin.common.network.DirectConversationRequest(uid),
                        )
                        startActivity(
                            Intent(this@TopicDetailActivity, ge.mo.lin.feature.mine.ChatActivity::class.java)
                                .putExtra(ge.mo.lin.feature.mine.ChatActivity.EXTRA_CONVERSATION_ID, conv.data.conversationId)
                                .putExtra(ge.mo.lin.feature.mine.ChatActivity.EXTRA_PEER_ID, uid)
                                .putExtra(ge.mo.lin.feature.mine.ChatActivity.EXTRA_PEER_NAME, trend.nickname)
                                .putExtra(ge.mo.lin.feature.mine.ChatActivity.EXTRA_PEER_AVATAR, trend.avatarUrl),
                        )
                    }.onFailure {
                        UgbTip.show(binding.root, ApiErrorMapper.message(it))
                    }
                }
            },
            onFollow = { trend ->
                val uid = trend.userId.takeIf { it.isNotBlank() } ?: return@TrendFeedAdapter
                val me = ge.mo.lin.common.storage.SessionStore().userId
                if (uid == me) return@TrendFeedAdapter
                lifecycleScope.launch {
                    runCatching {
                        if (trend.following) api.unfollowUser(uid) else api.followUser(uid)
                    }.onSuccess { loadFeed() }.onFailure {
                        UgbTip.show(binding.root, ApiErrorMapper.message(it))
                    }
                }
            },
        )
        fadeReveal?.onDataChanged()
    }

    companion object {
        const val EXTRA_TOPIC = "topic"
        const val EXTRA_COVER_RES = "cover_res"

        fun start(context: android.content.Context, topic: String, coverRes: Int = R.drawable.post_topic_bg1) {
            context.startActivity(
                Intent(context, TopicDetailActivity::class.java)
                    .putExtra(EXTRA_TOPIC, topic)
                    .putExtra(EXTRA_COVER_RES, coverRes),
            )
        }
    }
}
