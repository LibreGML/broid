package ge.mo.lin.feature.mine

import android.content.Context
import android.content.Intent
import android.graphics.Color
import android.graphics.Typeface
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
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.FollowUserItem
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.ui.ScrollFadeReveal
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.databinding.ActivityFansAttentionBinding
import kotlinx.coroutines.launch

/** 关注 / 粉丝列表，对齐 CUCU FansAttentionActivity。 */
class FansAttentionActivity : BaseActivity<ActivityFansAttentionBinding>() {
    private val api = NetworkModule.api
    private val sessions = NetworkModule.sessions
    private val adapter = FollowAdapter(
        onOpen = { user ->
            startActivity(
                Intent(this, UserProfileActivity::class.java)
                    .putExtra(UserProfileActivity.EXTRA_USER_ID, user.id),
            )
        },
        onToggle = { user, done -> toggleFollow(user, done) },
    )
    private var showFollowing = true
    private var targetUserId: String = ""
    private var fadeReveal: ScrollFadeReveal? = null

    override fun inflateBinding(inflater: LayoutInflater) = ActivityFansAttentionBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        showFollowing = intent.getBooleanExtra(EXTRA_SHOW_FOLLOWING, true)
        targetUserId = intent.getStringExtra(EXTRA_USER_ID).orEmpty().ifBlank {
            sessions.userId.orEmpty()
        }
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
        binding.tabFollowing.setOnClickListener { selectTab(true) }
        binding.tabFollowers.setOnClickListener { selectTab(false) }
        binding.emptyButton.setOnClickListener {
            // 引导去交友 Tab：回主页即可。
            finish()
        }
        // 仅本人列表进入时标记已读，我的页红角标随之消失。
        if (targetUserId == sessions.userId) {
            lifecycleScope.launch {
                runCatching { api.markFansRead() }
            }
        }
        selectTab(showFollowing)
    }

    override fun onDestroy() {
        fadeReveal?.detach()
        fadeReveal = null
        super.onDestroy()
    }

    private fun selectTab(following: Boolean) {
        showFollowing = following
        if (following) {
            binding.tabFollowing.setTextColor(Color.parseColor("#FF20242A"))
            binding.tabFollowing.typeface = Typeface.DEFAULT_BOLD
            binding.tabFollowing.textSize = 17f
            binding.tabFollowers.setTextColor(Color.parseColor("#FF999999"))
            binding.tabFollowers.typeface = Typeface.DEFAULT
            binding.tabFollowers.textSize = 16f
            binding.emptyText.setText(R.string.follow_empty_following)
            binding.emptyButton.setText(R.string.follow_go_follow)
        } else {
            binding.tabFollowers.setTextColor(Color.parseColor("#FF20242A"))
            binding.tabFollowers.typeface = Typeface.DEFAULT_BOLD
            binding.tabFollowers.textSize = 17f
            binding.tabFollowing.setTextColor(Color.parseColor("#FF999999"))
            binding.tabFollowing.typeface = Typeface.DEFAULT
            binding.tabFollowing.textSize = 16f
            binding.emptyText.setText(R.string.follow_empty_followers)
            binding.emptyButton.setText(R.string.follow_go_try)
        }
        loadList()
    }

    private fun loadList() {
        lifecycleScope.launch {
            val self = targetUserId.isBlank() || targetUserId == sessions.userId
            runCatching {
                when {
                    self && showFollowing -> api.myFollowing()
                    self -> api.myFollowers()
                    showFollowing -> api.userFollowing(targetUserId)
                    else -> api.userFollowers(targetUserId)
                }
            }.onSuccess { list ->
                adapter.submit(list, followingMode = showFollowing)
                binding.emptyPanel.visibility = if (list.isEmpty()) View.VISIBLE else View.GONE
                binding.userList.visibility = if (list.isEmpty()) View.GONE else View.VISIBLE
                fadeReveal?.onDataChanged()
            }.onFailure {
                adapter.submit(emptyList(), followingMode = showFollowing)
                binding.emptyPanel.visibility = View.VISIBLE
                binding.userList.visibility = View.GONE
                fadeReveal?.onDataChanged()
                UgbTip.show(this@FansAttentionActivity, ApiErrorMapper.message(it))
            }
        }
    }

    private fun toggleFollow(user: FollowUserItem, done: (Boolean) -> Unit) {
        lifecycleScope.launch {
            // 以目标用户真实关系为准：在「粉丝」Tab 也不能对已关注的人再发 follow。
            val unfollow = user.isFollowing
            val ok = runCatching {
                if (unfollow) api.unfollowUser(user.id) else api.followUser(user.id)
                !unfollow
            }.getOrDefault(unfollow)
            done(ok)
            // 两个 Tab 的行关系都会变，统一刷新。
            loadList()
        }
    }

    private class FollowAdapter(
        private val onOpen: (FollowUserItem) -> Unit,
        private val onToggle: (FollowUserItem, (Boolean) -> Unit) -> Unit,
    ) : RecyclerView.Adapter<FollowAdapter.VH>() {
        private val items = mutableListOf<FollowUserItem>()
        private var followingMode = true

        fun submit(rows: List<FollowUserItem>, followingMode: Boolean) {
            this.followingMode = followingMode
            items.clear()
            items.addAll(FollowRowState.rows(rows, followingMode))
            notifyDataSetChanged()
        }

        override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): VH {
            val view = LayoutInflater.from(parent.context).inflate(R.layout.item_follow_user, parent, false)
            return VH(view)
        }

        override fun getItemCount() = items.size

        override fun onBindViewHolder(holder: VH, position: Int) {
            val row = items[position]
            holder.name.text = row.nickname.ifBlank { "用户${row.id}" }
            holder.bio.text = row.bio?.takeIf { it.isNotBlank() } ?: "这个人很懒，什么都没写"
            ge.mo.lin.common.ui.CircularAvatar.load(
                holder.avatar,
                row.avatarUrl,
                placeholder = R.drawable.bg_visitor_avatar_placeholder,
            )
            // 按钮文案按该用户真实关系渲染，而不是按当前 Tab 反向着写。
            holder.action.text = if (row.isFollowing) {
                holder.itemView.context.getString(R.string.follow_action_done)
            } else {
                holder.itemView.context.getString(R.string.follow_action)
            }
            holder.itemView.setOnClickListener { onOpen(row) }
            holder.action.setOnClickListener {
                onToggle(row) { following ->
                    holder.action.text = if (following) {
                        holder.itemView.context.getString(R.string.follow_action_done)
                    } else {
                        holder.itemView.context.getString(R.string.follow_action)
                    }
                }
            }
        }

        class VH(view: View) : RecyclerView.ViewHolder(view) {
            val avatar: ImageView = view.findViewById(R.id.avatar)
            val name: TextView = view.findViewById(R.id.nickname)
            val bio: TextView = view.findViewById(R.id.bio)
            val action: TextView = view.findViewById(R.id.actionButton)
        }
    }

    companion object {
        const val EXTRA_SHOW_FOLLOWING = "show_following"
        const val EXTRA_USER_ID = "user_id"

        fun open(context: Context, showFollowing: Boolean, userId: String? = null) {
            context.startActivity(
                Intent(context, FansAttentionActivity::class.java)
                    .putExtra(EXTRA_SHOW_FOLLOWING, showFollowing)
                    .putExtra(EXTRA_USER_ID, userId),
            )
        }
    }
}
