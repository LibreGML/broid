package ge.mo.lin.feature.mine

import android.content.res.ColorStateList
import android.graphics.Color
import android.graphics.Outline
import android.graphics.drawable.GradientDrawable
import android.graphics.drawable.RippleDrawable
import android.os.Bundle
import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import android.view.ViewOutlineProvider
import android.widget.ImageView
import android.widget.TextView
import androidx.core.graphics.ColorUtils
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.lifecycle.lifecycleScope
import androidx.recyclerview.widget.LinearLayoutManager
import androidx.recyclerview.widget.RecyclerView
import coil.load
import coil.transform.CircleCropTransformation
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.DirectConversationRequest
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.network.VipVisitorItem
import ge.mo.lin.common.prefs.ChatThemePalette
import ge.mo.lin.common.prefs.ChatThemeUi
import ge.mo.lin.common.ui.ScrollFadeReveal
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.databinding.ActivityVisitorsBinding
import kotlinx.coroutines.launch

/** 访客：谁看过我 / 我看过谁；界面跟随「聊天设置」主题，一体化染色。 */
class VisitorsActivity : BaseActivity<ActivityVisitorsBinding>() {
    private data class VisitorRow(
        val avatarUrl: String?,
        val metaWindow: String,
        val metaCount: Int,
        val displayName: String,
        val actionRes: Int,
        val userId: String,
        val ctaRes: Int,
    )

    private var tabSeenMe = true
    /** 切 Tab 代次：旧 Tab 的响应迟到时不能覆盖新 Tab 的列表。 */
    private val listEpoch = ge.mo.lin.common.util.RequestEpoch()
    private val api by lazy { NetworkModule.api }
    private val adapter = VisitorAdapter(
        onPrimary = { row -> onPrimaryAction(row) },
        onOpenProfile = { row -> openProfile(row) },
    )
    private var fadeReveal: ScrollFadeReveal? = null
    private var appliedThemeId: String? = null

    override val fitsSystemWindowInsets = false

    override fun inflateBinding(inflater: LayoutInflater) = ActivityVisitorsBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        window.statusBarColor = Color.TRANSPARENT
        window.navigationBarColor = Color.TRANSPARENT
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { _, insets ->
            val bars = insets.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout())
            binding.statusBarSpace.layoutParams = binding.statusBarSpace.layoutParams.also { it.height = bars.top }
            binding.statusBarSpace.requestLayout()
            insets
        }
        ViewCompat.requestApplyInsets(binding.root)

        binding.backButton.setOnClickListener { finish() }
        binding.visitorList.layoutManager = LinearLayoutManager(this)
        binding.visitorList.adapter = adapter
        fadeReveal = ScrollFadeReveal(binding.visitorList).also { it.attach() }

        binding.tabSeenMe.setOnClickListener { selectTab(true) }
        binding.tabISaw.setOnClickListener { selectTab(false) }
        binding.vipPromoBanner.setOnClickListener {
            ge.mo.lin.common.ui.VipGate.openVip(this)
        }

        applyTheme(force = true)
        lifecycleScope.launch {
            runCatching { api.markVisitorsRead() }
        }
        selectTab(true)
    }

    override fun onResume() {
        super.onResume()
        applyTheme(force = false)
    }

    override fun onDestroy() {
        fadeReveal?.detach()
        fadeReveal = null
        super.onDestroy()
    }

    private fun applyTheme(force: Boolean) {
        val theme = ChatThemePalette.current()
        if (!force && theme.id == appliedThemeId) return
        appliedThemeId = theme.id
        val density = resources.displayMetrics.density
        val lightBars = ColorUtils.calculateLuminance(theme.pageBg) > 0.55
        androidx.core.view.WindowCompat.getInsetsController(window, window.decorView).apply {
            isAppearanceLightStatusBars = lightBars
            isAppearanceLightNavigationBars = lightBars
        }

        binding.visitorRoot.background = GradientDrawable(
            GradientDrawable.Orientation.TOP_BOTTOM,
            intArrayOf(
                ColorUtils.blendARGB(theme.soft, theme.pageBg, 0.22f),
                theme.pageBg,
                ColorUtils.blendARGB(theme.pageBg, theme.soft, 0.18f),
            ),
        )
        binding.backButton.setImageResource(R.drawable.ic_back_rounded)
        binding.backButton.imageTintList = ColorStateList.valueOf(theme.ink)
        // 与钱包同款圆底，按主题微染
        binding.backButton.background = RippleDrawable(
            ColorStateList.valueOf(ColorUtils.setAlphaComponent(theme.accent, 0x33)),
            GradientDrawable().apply {
                shape = GradientDrawable.OVAL
                setColor(ColorUtils.blendARGB(Color.WHITE, theme.soft, 0.12f).let {
                    ColorUtils.setAlphaComponent(it, 0xE6)
                })
                setStroke((1f * density).toInt().coerceAtLeast(1), ColorUtils.setAlphaComponent(Color.WHITE, 0x33))
            },
            GradientDrawable().apply {
                shape = GradientDrawable.OVAL
                setColor(Color.WHITE)
            },
        )
        binding.backButton.foreground = null
        binding.titleText.setTextColor(theme.ink)
        binding.subtitleText.setTextColor(theme.hint)
        binding.emptyHintText.setTextColor(theme.hint)
        binding.loading.indeterminateTintList = ColorStateList.valueOf(theme.accent)
        binding.emptyIcon.imageTintList = ColorStateList.valueOf(
            ColorUtils.setAlphaComponent(theme.accent, 0x66),
        )

        binding.tabTrack.background = GradientDrawable().apply {
            setColor(ColorUtils.blendARGB(theme.soft, Color.WHITE, 0.35f))
            cornerRadius = 22f * density
            setStroke((1f * density).toInt().coerceAtLeast(1), theme.border)
        }
        renderTabs(theme, density)
        adapter.applyTheme(theme)
    }

    private fun renderTabs(theme: ChatThemePalette, density: Float) {
        val onBg = ChatThemeUi.primaryButton(theme, density)
        val offBg = GradientDrawable().apply {
            setColor(Color.TRANSPARENT)
            cornerRadius = 20f * density
        }
        if (tabSeenMe) {
            binding.tabSeenMe.background = onBg
            binding.tabSeenMe.setTextColor(Color.WHITE)
            binding.tabISaw.background = offBg
            binding.tabISaw.setTextColor(theme.hint)
        } else {
            binding.tabISaw.background = onBg
            binding.tabISaw.setTextColor(Color.WHITE)
            binding.tabSeenMe.background = offBg
            binding.tabSeenMe.setTextColor(theme.hint)
        }
        binding.tabSeenMe.setTypeface(binding.tabSeenMe.typeface, if (tabSeenMe) android.graphics.Typeface.BOLD else android.graphics.Typeface.NORMAL)
        binding.tabISaw.setTypeface(binding.tabISaw.typeface, if (!tabSeenMe) android.graphics.Typeface.BOLD else android.graphics.Typeface.NORMAL)
    }

    private fun selectTab(seenMe: Boolean) {
        tabSeenMe = seenMe
        val theme = ChatThemePalette.current()
        renderTabs(theme, resources.displayMetrics.density)
        loadList()
    }

    private fun loadList() {
        binding.loading.visibility = View.VISIBLE
        binding.emptyHint.visibility = View.GONE
        binding.visitorList.visibility = View.GONE
        binding.vipPromoBanner.visibility = View.GONE
        val direction = if (tabSeenMe) "inbound" else "outbound"
        val token = listEpoch.next()
        lifecycleScope.launch {
            runCatching { api.socialVisitors(direction = direction).data }
                .onSuccess { page ->
                    if (!listEpoch.isCurrent(token)) return@onSuccess
                    binding.loading.visibility = View.GONE
                    val items = page.items
                    if (tabSeenMe && !page.fullAccess) {
                        binding.vipPromoBanner.visibility = View.VISIBLE
                        binding.vipPromoBanner.text = if (page.hiddenMore > 0) {
                            getString(R.string.vip_gate_visitors_more, page.hiddenMore)
                        } else {
                            getString(R.string.vip_gate_visitors)
                        }
                    }
                    if (items.isEmpty()) {
                        adapter.submit(emptyList())
                        binding.visitorList.visibility = View.GONE
                        binding.emptyHint.visibility = View.VISIBLE
                        binding.emptyHintText.setText(
                            if (tabSeenMe) R.string.visitors_empty else R.string.visitors_empty_outbound,
                        )
                    } else {
                        binding.emptyHint.visibility = View.GONE
                        binding.visitorList.visibility = View.VISIBLE
                        adapter.submit(items.map { it.toRow(inbound = tabSeenMe) })
                    }
                    fadeReveal?.onDataChanged()
                }
                .onFailure {
                    if (!listEpoch.isCurrent(token)) return@onFailure
                    binding.loading.visibility = View.GONE
                    binding.visitorList.visibility = View.GONE
                    binding.emptyHint.visibility = View.VISIBLE
                    binding.emptyHintText.text = ApiErrorMapper.message(it)
                    UgbTip.show(this@VisitorsActivity, ApiErrorMapper.message(it))
                }
        }
    }

    private fun VipVisitorItem.toRow(inbound: Boolean): VisitorRow {
        val name = nickname.ifBlank { "游个伴用户" }
        return VisitorRow(
            // 原始 URL 交给 CircularAvatar（内部 MediaUrl.resolve），禁止双重拼接。
            avatarUrl = avatarUrl,
            metaWindow = relativeWindow(lastVisitedAt),
            metaCount = visitCount.coerceAtLeast(1),
            displayName = name,
            actionRes = if (inbound) R.string.visitors_action_inbound else R.string.visitors_action_visited,
            userId = userId,
            ctaRes = if (inbound) R.string.visitors_chat_cta else R.string.visitors_open_profile,
        )
    }

    private fun relativeWindow(iso: String): String {
        if (iso.isBlank()) return "最近"
        return runCatching {
            val then = ge.mo.lin.common.util.parseTimestampMillis(iso) ?: return "最近"
            val days = (System.currentTimeMillis() - then) / 86_400_000L
            when {
                days <= 0 -> "今天"
                days == 1L -> "昨天"
                days <= 3L -> "3天内"
                days <= 7L -> "7天内"
                else -> "${days}天前"
            }
        }.getOrDefault("最近")
    }

    private fun onPrimaryAction(row: VisitorRow) {
        if (row.userId.isBlank()) {
            UgbTip.show(this, "暂无对象")
            return
        }
        if (!tabSeenMe) {
            openProfile(row)
            return
        }
        lifecycleScope.launch {
            runCatching {
                val conv = api.directConversation(DirectConversationRequest(row.userId))
                startActivity(
                    android.content.Intent(this@VisitorsActivity, ChatActivity::class.java)
                        .putExtra(ChatActivity.EXTRA_CONVERSATION_ID, conv.data.conversationId)
                        .putExtra(ChatActivity.EXTRA_PEER_ID, row.userId)
                        .putExtra(ChatActivity.EXTRA_PEER_NAME, row.displayName),
                )
            }.onFailure {
                UgbTip.show(this@VisitorsActivity, ApiErrorMapper.message(it))
            }
        }
    }

    private fun openProfile(row: VisitorRow) {
        if (row.userId.isBlank()) return
        startActivity(
            android.content.Intent(this, UserProfileActivity::class.java)
                .putExtra(UserProfileActivity.EXTRA_USER_ID, row.userId),
        )
    }

    private class VisitorAdapter(
        private val onPrimary: (VisitorRow) -> Unit,
        private val onOpenProfile: (VisitorRow) -> Unit,
    ) : RecyclerView.Adapter<VisitorAdapter.RowVH>() {
        private val items = mutableListOf<VisitorRow>()
        private var theme: ChatThemePalette = ChatThemePalette.current()

        fun applyTheme(next: ChatThemePalette) {
            theme = next
            notifyDataSetChanged()
        }

        fun submit(rows: List<VisitorRow>) {
            items.clear()
            items.addAll(rows)
            notifyDataSetChanged()
        }

        override fun getItemCount(): Int = items.size

        override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): RowVH {
            val view = LayoutInflater.from(parent.context).inflate(R.layout.item_visitor_row, parent, false)
            return RowVH(view)
        }

        override fun onBindViewHolder(holder: RowVH, position: Int) {
            val row = items[position]
            val ctx = holder.itemView.context
            val density = ctx.resources.displayMetrics.density
            holder.name.text = row.displayName
            holder.name.setTextColor(theme.ink)
            holder.action.text = ctx.getString(row.actionRes)
            holder.action.setTextColor(theme.hint)
            holder.meta.text = ctx.getString(R.string.visitors_meta_fmt, row.metaWindow, row.metaCount)
            holder.meta.setTextColor(ColorUtils.blendARGB(theme.accent, theme.ink, 0.35f))
            holder.meta.background = GradientDrawable().apply {
                setColor(ColorUtils.setAlphaComponent(theme.accent, 0x16))
                cornerRadius = 999f * density
            }
            holder.chat.text = ctx.getString(row.ctaRes)
            holder.chat.background = ChatThemeUi.softFillButton(theme, density)
            holder.chat.setTextColor(ColorUtils.blendARGB(theme.accent, Color.BLACK, 0.28f))

            holder.itemView.background = RippleDrawable(
                ColorStateList.valueOf(ColorUtils.setAlphaComponent(theme.accent, 0x22)),
                GradientDrawable().apply {
                    setColor(ColorUtils.blendARGB(Color.WHITE, theme.soft, 0.28f))
                    cornerRadius = 20f * density
                    setStroke(
                        (1f * density).toInt().coerceAtLeast(1),
                        ColorUtils.setAlphaComponent(theme.accent, 0x1A),
                    )
                },
                null,
            )
            holder.avatarRing.background = GradientDrawable().apply {
                shape = GradientDrawable.OVAL
                setColor(ColorUtils.setAlphaComponent(theme.accent, 0x20))
            }

            ge.mo.lin.common.ui.CircularAvatar.load(
                holder.avatar,
                row.avatarUrl,
                placeholder = R.drawable.bg_visitor_avatar_placeholder,
            )
            holder.chat.setOnClickListener { onPrimary(row) }
            holder.itemView.setOnClickListener { onOpenProfile(row) }
        }

        class RowVH(view: View) : RecyclerView.ViewHolder(view) {
            val avatarRing: View = view.findViewById(R.id.avatarRing)
            val avatar: ImageView = view.findViewById(R.id.avatar)
            val action: TextView = view.findViewById(R.id.actionText)
            val name: TextView = view.findViewById(R.id.nameText)
            val meta: TextView = view.findViewById(R.id.visitMeta)
            val chat: TextView = view.findViewById(R.id.chatButton)
        }
    }
}
