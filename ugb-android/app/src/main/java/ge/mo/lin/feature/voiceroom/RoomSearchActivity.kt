package ge.mo.lin.feature.voiceroom

import android.content.Context
import android.os.Bundle
import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import android.view.inputmethod.EditorInfo
import android.view.inputmethod.InputMethodManager
import android.widget.ImageView
import android.widget.TextView
import androidx.appcompat.app.AppCompatActivity
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.isVisible
import androidx.core.view.updatePadding
import androidx.lifecycle.lifecycleScope
import androidx.recyclerview.widget.LinearLayoutManager
import androidx.recyclerview.widget.ListAdapter
import androidx.recyclerview.widget.DiffUtil
import androidx.recyclerview.widget.RecyclerView
import coil.load
import coil.transform.RoundedCornersTransformation
import ge.mo.lin.R
import ge.mo.lin.common.data.PartyRoomRepository
import ge.mo.lin.common.network.PartyRoom
import ge.mo.lin.common.ui.ScrollFadeReveal
import ge.mo.lin.databinding.ActivityRoomSearchBinding
import ge.mo.lin.feature.main.PartyRoomAdapter
import kotlinx.coroutines.launch

/** 房间搜索页（page031）：默认浏览（靓号/最近/推荐/榜）+ keyword 实搜。 */
class RoomSearchActivity : AppCompatActivity() {
    private lateinit var binding: ActivityRoomSearchBinding
    private val repository = PartyRoomRepository()
    private val resultAdapter = PartyRoomAdapter(onRoomClick = ::openRoom)
    private val recentAdapter = SearchCardAdapter(::openRoom)
    private val recommendAdapter = SearchCardAdapter(::openRoom)
    private val rankAdapter = SearchRankAdapter(::openRoom)
    private var rankModeRecommend = true
    private var allRooms: List<PartyRoom> = emptyList()
    private var categoryLabels: Map<String, String> = emptyMap()
    private var resultFadeReveal: ScrollFadeReveal? = null
    private var rankFadeReveal: ScrollFadeReveal? = null
    private var joinById: String? = null

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        binding = ActivityRoomSearchBinding.inflate(layoutInflater)
        setContentView(binding.root)
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { v, insets ->
            val bars = insets.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout())
            v.updatePadding(top = bars.top, bottom = bars.bottom)
            insets
        }
        binding.resultList.layoutManager = LinearLayoutManager(this)
        binding.resultList.adapter = resultAdapter
        binding.recentList.layoutManager = LinearLayoutManager(this, LinearLayoutManager.HORIZONTAL, false)
        binding.recentList.adapter = recentAdapter
        binding.recommendList.layoutManager = LinearLayoutManager(this, LinearLayoutManager.HORIZONTAL, false)
        binding.recommendList.adapter = recommendAdapter
        binding.rankList.layoutManager = LinearLayoutManager(this)
        binding.rankList.adapter = rankAdapter
        binding.rankList.isNestedScrollingEnabled = false
        resultFadeReveal = ScrollFadeReveal(binding.resultList).also { it.attach() }
        rankFadeReveal = ScrollFadeReveal(binding.browseScroll, binding.rankList).also { it.attach() }

        binding.backButton.setOnClickListener { finish() }
        binding.searchAction.setOnClickListener { search() }
        binding.joinByIdButton.setOnClickListener {
            val id = joinById ?: return@setOnClickListener
            startActivity(
                android.content.Intent(this, VoiceRoomSessionActivity::class.java)
                    .putExtra(VoiceRoomSessionActivity.EXTRA_ROOM_ID, id),
            )
        }
        binding.searchInput.setOnEditorActionListener { _, actionId, _ ->
            if (actionId == EditorInfo.IME_ACTION_SEARCH) {
                search()
                true
            } else false
        }
        binding.errorView.setOnClickListener { search() }
        binding.clearRecentButton.setOnClickListener {
            RecentWatchStore.clear(this)
            recentAdapter.submitList(emptyList())
        }
        binding.tabRecommend.setOnClickListener { selectRankTab(recommend = true) }
        binding.tabNewcomer.setOnClickListener { selectRankTab(recommend = false) }

        loadBrowse()
    }

    private fun loadBrowse() {
        lifecycleScope.launch {
            runCatching { repository.categories() }
                .onSuccess { list ->
                    categoryLabels = list.items.associate { it.id to it.label }
                    recentAdapter.setCategoryLabels(categoryLabels)
                    recommendAdapter.setCategoryLabels(categoryLabels)
                }
            runCatching { repository.rooms(pageSize = 30) }
                .onSuccess { page ->
                    allRooms = page.items
                    val recentIds = RecentWatchStore.ids(this@RoomSearchActivity)
                    val recent = recentIds.mapNotNull { id -> allRooms.find { it.id == id } }
                        .ifEmpty { allRooms.take(6) }
                    recentAdapter.submitList(recent)
                    recommendAdapter.submitList(allRooms.take(8))
                    renderRank()
                }
        }
    }

    private fun selectRankTab(recommend: Boolean) {
        rankModeRecommend = recommend
        binding.tabRecommend.setTextColor(if (recommend) 0xFF181818.toInt() else 0x99181818.toInt())
        binding.tabNewcomer.setTextColor(if (!recommend) 0xFF181818.toInt() else 0x99181818.toInt())
        binding.tabRecommend.textSize = if (recommend) 15f else 14f
        binding.tabNewcomer.textSize = if (!recommend) 15f else 14f
        binding.tabRecommend.paint.isFakeBoldText = recommend
        binding.tabNewcomer.paint.isFakeBoldText = !recommend
        renderRank()
    }

    private fun renderRank() {
        val ranked = if (rankModeRecommend) allRooms else allRooms.asReversed()
        rankAdapter.submitList(ranked.take(20).mapIndexed { index, room -> RankRow(index + 1, room) }) {
            rankFadeReveal?.onDataChanged()
        }
    }

    override fun onDestroy() {
        resultFadeReveal?.detach()
        rankFadeReveal?.detach()
        resultFadeReveal = null
        rankFadeReveal = null
        super.onDestroy()
    }

    private fun search() {
        joinById = null
        binding.joinByIdButton.isVisible = false
        val keyword = binding.searchInput.text?.toString()?.trim().orEmpty()
        if (keyword.isEmpty()) {
            showBrowse()
            return
        }
        val imm = getSystemService(INPUT_METHOD_SERVICE) as InputMethodManager
        imm.hideSoftInputFromWindow(binding.searchInput.windowToken, 0)
        binding.errorView.isVisible = false
        binding.browseScroll.isVisible = false
        binding.resultList.isVisible = true
        lifecycleScope.launch {
            runCatching { repository.searchRooms(keyword) }
                .onSuccess { result ->
                    if (binding.searchInput.text?.toString()?.trim() != keyword) return@onSuccess
                    var items = result.items
                    if (items.isEmpty()) {
                        // 房号/关键字本地兜底：服务端 LIKE 未命中时仍可按 id/title 进房。
                        items = allRooms.filter { room ->
                            room.id.contains(keyword, ignoreCase = true) ||
                                room.title.contains(keyword, ignoreCase = true)
                        }
                    }
                    resultAdapter.submitList(items) { resultFadeReveal?.onDataChanged() }
                    binding.emptyView.isVisible = items.isEmpty()
                    joinById = if (items.isEmpty()) roomJoinId(keyword) else null
                    binding.joinByIdButton.isVisible = joinById != null
                    binding.joinByIdButton.text = getString(R.string.voice_room_join_by_id, joinById.orEmpty())
                    binding.resultList.isVisible = items.isNotEmpty()
                }
                .onFailure { throwable ->
                    binding.errorView.text = getString(
                        R.string.voice_room_retry,
                        throwable.message ?: getString(R.string.search_empty),
                    )
                    binding.errorView.isVisible = true
                }
        }
    }

    private fun showBrowse() {
        joinById = null
        binding.joinByIdButton.isVisible = false
        binding.browseScroll.isVisible = true
        binding.resultList.isVisible = false
        binding.emptyView.isVisible = false
        binding.errorView.isVisible = false
    }

    private fun openRoom(room: PartyRoom) {
        RecentWatchStore.push(this, room.id)
        startActivity(
            android.content.Intent(this, VoiceRoomSessionActivity::class.java)
                .putExtra(VoiceRoomSessionActivity.EXTRA_ROOM_ID, room.id)
                .putExtra(VoiceRoomSessionActivity.EXTRA_ROOM_TITLE, room.title)
                .putExtra(VoiceRoomSessionActivity.EXTRA_ROOM_COVER, room.coverUrl ?: room.owner.avatarUrl),
        )
    }
}

private data class RankRow(val rank: Int, val room: PartyRoom)

private class SearchCardAdapter(
    private val onClick: (PartyRoom) -> Unit,
) : ListAdapter<PartyRoom, SearchCardAdapter.Holder>(DIFF) {
    private var categoryLabels: Map<String, String> = emptyMap()

    fun setCategoryLabels(labels: Map<String, String>) {
        categoryLabels = labels
        notifyDataSetChanged()
    }

    class Holder(view: View) : RecyclerView.ViewHolder(view) {
        val cover: ImageView = view.findViewById(R.id.cover)
        val tag: TextView = view.findViewById(R.id.categoryTag)
        val title: TextView = view.findViewById(R.id.title)
    }

    override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): Holder {
        val view = LayoutInflater.from(parent.context).inflate(R.layout.item_search_room_card, parent, false)
        return Holder(view)
    }

    override fun onBindViewHolder(holder: Holder, position: Int) {
        val item = getItem(position)
        holder.title.text = item.title
        val label = categoryLabels[item.category]?.takeIf { it.isNotBlank() }
            ?: mapCategoryFallback(item.category)
        holder.tag.text = label
        holder.tag.isVisible = label.isNotBlank()
        val density = holder.itemView.resources.displayMetrics.density
        val radius = 10f * density
        holder.itemView.outlineProvider = object : android.view.ViewOutlineProvider() {
            override fun getOutline(view: View, outline: android.graphics.Outline) {
                outline.setRoundRect(0, 0, view.width, view.height, radius)
            }
        }
        holder.itemView.clipToOutline = true
        holder.cover.outlineProvider = holder.itemView.outlineProvider
        holder.cover.clipToOutline = true
        val cover = ge.mo.lin.common.config.MediaUrl.resolve(item.coverUrl)
            ?: ge.mo.lin.common.config.MediaUrl.resolve(item.owner.avatarUrl)
        holder.cover.load(cover) {
            transformations(RoundedCornersTransformation(radius))
            placeholder(R.drawable.bg_voice_room_cover)
            error(R.drawable.bg_voice_room_cover)
            fallback(R.drawable.bg_voice_room_cover)
        }
        holder.itemView.setOnClickListener { onClick(item) }
    }

    private fun mapCategoryFallback(raw: String): String =
        PartyRoomCategories.displayLabel(raw, raw.ifBlank { "精选" })

    companion object {
        val DIFF = object : DiffUtil.ItemCallback<PartyRoom>() {
            override fun areItemsTheSame(oldItem: PartyRoom, newItem: PartyRoom) = oldItem.id == newItem.id
            override fun areContentsTheSame(oldItem: PartyRoom, newItem: PartyRoom) = oldItem == newItem
        }
    }
}

private class SearchRankAdapter(
    private val onClick: (PartyRoom) -> Unit,
) : ListAdapter<RankRow, SearchRankAdapter.Holder>(DIFF) {
    class Holder(view: View) : RecyclerView.ViewHolder(view) {
        val rank: TextView = view.findViewById(R.id.rankBadge)
        val medal: ImageView = view.findViewById(R.id.rankMedal)
        val cover: ImageView = view.findViewById(R.id.cover)
        val title: TextView = view.findViewById(R.id.title)
    }

    override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): Holder {
        val view = LayoutInflater.from(parent.context).inflate(R.layout.item_search_rank_room, parent, false)
        return Holder(view)
    }

    override fun onBindViewHolder(holder: Holder, position: Int) {
        val row = getItem(position)
        val medalRes = when (row.rank) {
            1 -> R.drawable.ic_online_list_rank_first
            2 -> R.drawable.ic_online_list_rank_second
            3 -> R.drawable.ic_online_list_rank_third
            else -> 0
        }
        if (medalRes != 0) {
            holder.medal.setImageResource(medalRes)
            holder.medal.isVisible = true
            holder.rank.isVisible = false
        } else {
            holder.medal.isVisible = false
            holder.rank.isVisible = true
            holder.rank.text = row.rank.toString()
        }
        holder.title.text = row.room.title
        val radius = 8f * holder.itemView.resources.displayMetrics.density
        val cover = ge.mo.lin.common.config.MediaUrl.resolve(row.room.coverUrl)
            ?: ge.mo.lin.common.config.MediaUrl.resolve(row.room.owner.avatarUrl)
        holder.cover.load(cover) {
            transformations(RoundedCornersTransformation(radius))
            placeholder(R.drawable.bg_voice_room_cover)
            error(R.drawable.bg_voice_room_cover)
            fallback(R.drawable.bg_voice_room_cover)
        }
        holder.itemView.setOnClickListener { onClick(row.room) }
    }

    companion object {
        val DIFF = object : DiffUtil.ItemCallback<RankRow>() {
            override fun areItemsTheSame(oldItem: RankRow, newItem: RankRow) =
                oldItem.rank == newItem.rank && oldItem.room.id == newItem.room.id
            override fun areContentsTheSame(oldItem: RankRow, newItem: RankRow) = oldItem == newItem
        }
    }
}

private object RecentWatchStore {
    private const val PREF = "ugb_room_search"
    private const val KEY = "recent_ids"

    fun ids(context: Context): List<String> {
        val raw = context.getSharedPreferences(PREF, Context.MODE_PRIVATE).getString(KEY, "").orEmpty()
        return raw.split(',').map { it.trim() }.filter { it.isNotEmpty() }
    }

    fun push(context: Context, id: String) {
        val next = (listOf(id) + ids(context).filter { it != id }).take(20)
        context.getSharedPreferences(PREF, Context.MODE_PRIVATE)
            .edit().putString(KEY, next.joinToString(",")).apply()
    }

    fun clear(context: Context) {
        context.getSharedPreferences(PREF, Context.MODE_PRIVATE).edit().remove(KEY).apply()
    }
}
