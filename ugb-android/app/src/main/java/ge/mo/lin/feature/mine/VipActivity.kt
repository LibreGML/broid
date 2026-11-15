package ge.mo.lin.feature.mine

import android.content.Context
import android.content.Intent
import android.graphics.Color
import android.os.Bundle
import android.text.SpannableString
import android.text.Spanned
import android.text.method.LinkMovementMethod
import android.text.style.ClickableSpan
import android.text.style.ForegroundColorSpan
import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.lifecycle.lifecycleScope
import androidx.recyclerview.widget.DiffUtil
import androidx.recyclerview.widget.LinearLayoutManager
import androidx.recyclerview.widget.ListAdapter
import androidx.recyclerview.widget.RecyclerView
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.network.VipPlan
import ge.mo.lin.common.network.VipPrivilege
import ge.mo.lin.common.network.VipStatus
import ge.mo.lin.common.security.protectSensitiveTouch
import ge.mo.lin.common.ui.CircularAvatar
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.common.ui.VipBadge
import ge.mo.lin.databinding.ActivityVipBinding
import ge.mo.lin.databinding.ItemVipPerkBinding
import ge.mo.lin.databinding.ItemVipPerkHeaderBinding
import ge.mo.lin.databinding.ItemVipPlanBinding
import ge.mo.lin.ui.common.UgbDialog
import kotlinx.coroutines.async
import kotlinx.coroutines.launch
import java.util.Locale

/** 原生会员中心：钻级选购 + 全部权益一览 + 微信真钱支付. */
class VipActivity : BaseActivity<ActivityVipBinding>() {
    override val fitsSystemWindowInsets = false
    override val edgeToEdgeLightBars = false
    override val contentEnterMotion = true

    private val api = NetworkModule.api
    private lateinit var planAdapter: PlanAdapter
    private var selectedPlan: VipPlan? = null
    private var vipActive = false
    private var agreed = true

    override fun inflateBinding(inflater: LayoutInflater) = ActivityVipBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        planAdapter = PlanAdapter { plan ->
            selectedPlan = plan
            planAdapter.setSelectedId(plan.id)
            refreshBuyLabel()
        }
        binding.planList.layoutManager =
            LinearLayoutManager(this, LinearLayoutManager.HORIZONTAL, false)
        binding.planList.adapter = planAdapter
        binding.planList.itemAnimator = null
        binding.planList.setHasFixedSize(true)

        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { _, insets ->
            val bars = insets.getInsets(
                WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout(),
            )
            binding.statusBarSpace.layoutParams = binding.statusBarSpace.layoutParams.also {
                it.height = bars.top
            }
            binding.statusBarSpace.requestLayout()
            val topChromeH = bars.top + dp(52)
            binding.scrollTopSpacer.layoutParams = binding.scrollTopSpacer.layoutParams.also {
                it.height = topChromeH
            }
            binding.scrollTopSpacer.requestLayout()
            binding.navBarSpace.layoutParams = binding.navBarSpace.layoutParams.also {
                it.height = bars.bottom + dp(8)
            }
            binding.navBarSpace.requestLayout()
            binding.vipBottomBar.post { syncBottomSpacer() }
            insets
        }
        ViewCompat.requestApplyInsets(binding.root)

        binding.backButton.setOnClickListener { finish() }
        binding.walletChip.setOnClickListener {
            startActivity(Intent(this, WalletActivity::class.java))
        }
        binding.agreeCheck.setOnClickListener { toggleAgree() }
        bindAgreeText()
        binding.buyButton.protectSensitiveTouch()
        binding.buyButton.setOnClickListener { onBuyClick() }
        renderFallbackPerks(active = false)
        load()
    }

    override fun onResume() {
        super.onResume()
        if (::planAdapter.isInitialized && planAdapter.currentList.isNotEmpty()) {
            refreshQuiet()
        }
    }

    private fun syncBottomSpacer() {
        val h = binding.vipBottomBar.height.coerceAtLeast(dp(140))
        if (binding.scrollBottomSpacer.layoutParams.height != h) {
            binding.scrollBottomSpacer.layoutParams =
                binding.scrollBottomSpacer.layoutParams.also { it.height = h }
            binding.scrollBottomSpacer.requestLayout()
        }
    }

    private fun toggleAgree() {
        agreed = !agreed
        binding.agreeCheck.setImageResource(
            if (agreed) R.drawable.ic_check_on_gold else R.drawable.ic_check_off_gold,
        )
    }

    private fun bindAgreeText() {
        val full = getString(R.string.vip_agree_text)
        val link = getString(R.string.vip_agree_link)
        val start = full.indexOf(link)
        if (start < 0) {
            binding.agreeText.text = full
            return
        }
        val span = SpannableString(full)
        span.setSpan(
            object : ClickableSpan() {
                override fun onClick(widget: View) {
                    UgbDialog.alert(
                        this@VipActivity,
                        getString(R.string.vip_agree_title),
                        getString(R.string.vip_agree_body),
                    )
                }

                override fun updateDrawState(ds: android.text.TextPaint) {
                    ds.isUnderlineText = false
                    ds.color = 0xFFE8D5A8.toInt()
                }
            },
            start,
            start + link.length,
            Spanned.SPAN_EXCLUSIVE_EXCLUSIVE,
        )
        span.setSpan(
            ForegroundColorSpan(0xFFE8D5A8.toInt()),
            start,
            start + link.length,
            Spanned.SPAN_EXCLUSIVE_EXCLUSIVE,
        )
        binding.agreeText.text = span
        binding.agreeText.movementMethod = LinkMovementMethod.getInstance()
        binding.agreeText.highlightColor = Color.TRANSPARENT
    }

    private fun load() {
        binding.loading.visibility = View.VISIBLE
        lifecycleScope.launch {
            try {
                val statusDef = async { runCatching { api.vipStatus().data }.getOrNull() }
                val plansDef = async { runCatching { api.vipPlans().data }.getOrNull() }
                val meDef = async { runCatching { api.currentUser() }.getOrNull() }
                val balDef = async { runCatching { api.walletMe().data.uBalance() }.getOrNull() }
                applyProfile(meDef.await())
                applyBalance(balDef.await())
                applyStatus(statusDef.await())
                val remotePlans = plansDef.await()?.allPlans().orEmpty()
                applyPlans(remotePlans.ifEmpty { fallbackPlans() })
            } catch (t: Throwable) {
                if (t is kotlinx.coroutines.CancellationException) throw t
                applyPlans(fallbackPlans())
                UgbTip.show(binding.root, ApiErrorMapper.message(t))
            } finally {
                binding.loading.visibility = View.GONE
            }
        }
    }

    private fun refreshQuiet() {
        lifecycleScope.launch {
            val st = runCatching { api.vipStatus().data }.getOrNull()
            val plans = runCatching { api.vipPlans().data }.getOrNull()
            val bal = runCatching { api.walletMe().data.uBalance() }.getOrNull()
            applyBalance(bal)
            applyStatus(st)
            val list = plans?.allPlans().orEmpty()
            if (list.isNotEmpty()) applyPlans(list)
        }
    }

    private fun applyProfile(me: ge.mo.lin.common.network.CurrentUser?) {
        if (me == null) return
        binding.nicknameText.text = me.nickname.ifBlank { getString(R.string.vip_guest_name) }
        CircularAvatar.load(binding.avatarImage, me.avatarUrl)
    }

    private fun applyBalance(balance: Long?) {
        val u = balance ?: 0L
        binding.walletChip.text = getString(R.string.vip_wallet_chip, formatU(u))
    }

    private fun applyStatus(st: VipStatus?) {
        val active = st != null && (st.active || st.permanent)
        vipActive = active
        val tier = st?.tier.orEmpty()
        VipBadge.bind(binding.vipBadge, active, tier)
        binding.crownArt.alpha = if (active) 1f else 0.42f
        binding.crownArt.setColorFilter(
            when {
                !active -> 0xFFC9C3B8.toInt()
                tier.equals("PURPLE", true) -> 0xFFD0A8FF.toInt()
                tier.equals("GOLD", true) || tier.equals("SVIP", true) -> 0xFFFFE08A.toInt()
                tier.equals("RED", true) || tier.equals("VIP", true) -> 0xFFFF8A8A.toInt()
                else -> 0xFF7EB8FF.toInt()
            },
        )
        if (active) {
            val status = requireNotNull(st)
            binding.statusTag.background = getDrawable(R.drawable.bg_vip_status_on)
            binding.statusTag.setTextColor(0xFFE8D5A8.toInt())
            binding.statusTag.text = when {
                status.permanent || tier.equals("PURPLE", true) ->
                    getString(R.string.vip_status_permanent, status.tierLabel.ifBlank { getString(R.string.vip_badge_purple) })
                status.daysLeft > 0 ->
                    getString(
                        R.string.vip_status_days,
                        status.tierLabel.ifBlank { getString(R.string.vip_member_short) },
                        status.daysLeft,
                    )
                else -> status.tierLabel.ifBlank { getString(R.string.vip_member_short) }
            }
        } else {
            binding.statusTag.background = getDrawable(R.drawable.bg_vip_status_off)
            binding.statusTag.setTextColor(0xFF9A9488.toInt())
            binding.statusTag.setText(R.string.vip_status_inactive)
        }
        val perks = st?.privileges.orEmpty().ifEmpty { fallbackPrivileges(active) }
        renderPerks(perks, active)
        refreshBuyLabel()
    }

    private fun applyPlans(plans: List<VipPlan>) {
        binding.planEmpty.visibility = if (plans.isEmpty()) View.VISIBLE else View.GONE
        if (plans.isEmpty()) {
            planAdapter.submitList(emptyList())
            selectedPlan = null
            refreshBuyLabel()
            return
        }
        val keepId = selectedPlan?.id
        val nextSelected = plans.firstOrNull { it.id == keepId }
            ?: plans.firstOrNull { it.id == "purple_life" && vipActive }
            ?: plans.firstOrNull { it.recommend }
            ?: plans.first()
        selectedPlan = nextSelected
        planAdapter.setSelectedId(nextSelected.id)
        planAdapter.submitList(plans)
        refreshBuyLabel()
    }

    private fun refreshBuyLabel() {
        val plan = selectedPlan
        binding.buyButton.text = when {
            plan == null -> getString(if (vipActive) R.string.vip_renew else R.string.vip_buy_now)
            vipActive -> getString(R.string.vip_buy_renew_fmt, plan.name, plan.yuanAmount())
            else -> getString(R.string.vip_buy_fmt, plan.name, plan.yuanAmount())
        }
    }

    private fun onBuyClick() {
        if (!agreed) {
            UgbTip.show(binding.root, R.string.vip_agree_required)
            return
        }
        val plan = selectedPlan
        if (plan == null) {
            UgbTip.show(binding.root, R.string.vip_select_plan)
            return
        }
        val fen = when {
            plan.priceFen > 0 -> plan.priceFen
            plan.yuanAmount() > 0 -> plan.yuanAmount() * 100
            else -> 0
        }
        if (fen <= 0) {
            UgbTip.show(binding.root, R.string.vip_plan_price_invalid)
            return
        }
        PayBottomSheet.show(
            this,
            this,
            PayBottomSheet.Request(
                productId = plan.id,
                title = plan.name,
                subtitle = listOf(plan.name, plan.subtitle).filter { it.isNotBlank() }.joinToString(" · "),
                amountFen = fen,
                onPaid = { refreshQuiet() },
            ),
        )
    }

    private fun renderPerks(perks: List<VipPrivilege>, active: Boolean) {
        val ordered = orderPrivileges(perks)
        val unlocked = ordered.count { it.unlocked }
        binding.perkSummary.text = getString(R.string.vip_perk_summary, unlocked, ordered.size)
        binding.perkHint.text = if (active && unlocked == ordered.size) {
            getString(R.string.vip_perk_hint_all)
        } else {
            getString(R.string.vip_perk_hint_locked)
        }
        val container = binding.perkContainer
        container.removeAllViews()
        var lastGroup = ""
        val inflater = layoutInflater
        for (perk in ordered) {
            val group = perk.group.ifBlank { getString(R.string.vip_group_default) }
            if (group != lastGroup) {
                lastGroup = group
                val header = ItemVipPerkHeaderBinding.inflate(inflater, container, false)
                header.groupTitle.text = group
                container.addView(header.root)
            }
            val row = ItemVipPerkBinding.inflate(inflater, container, false)
            row.perkIcon.text = perk.icon.ifBlank { "✦" }
            row.perkLabel.text = perk.label
            row.perkDesc.text = perk.desc.ifBlank { getString(R.string.vip_perk_desc_fallback) }
            if (perk.unlocked) {
                row.perkState.setText(R.string.vip_perk_unlocked)
                row.perkState.setTextColor(0xFF7DCEA0.toInt())
                row.root.alpha = 1f
            } else {
                row.perkState.setText(R.string.vip_perk_locked)
                row.perkState.setTextColor(0xFF7A7468.toInt())
                row.root.alpha = 0.92f
            }
            container.addView(row.root)
        }
    }

    private fun renderFallbackPerks(active: Boolean) {
        renderPerks(fallbackPrivileges(active), active)
    }

    private fun orderPrivileges(list: List<VipPrivilege>): List<VipPrivilege> {
        val rank = mapOf(
            "身份形象" to 0,
            "隐私安全" to 1,
            "聊天互动" to 2,
            "内容成长" to 3,
        )
        return list.sortedWith(
            compareBy<VipPrivilege> { rank[it.group] ?: 99 }
                .thenBy { it.code },
        )
    }

    private fun fallbackPlans(): List<VipPlan> = listOf(
        VipPlan("blue_7", "BLUE", "蓝钻", "7天会员", 7, 5800, 58, 580, 580, 580, "尝鲜", true, true, "开通送 580 充值 U币"),
        VipPlan("red_30", "RED", "红钻", "30天会员", 30, 9800, 98, 980, 980, 980, "", false, true, "开通送 980 充值 U币"),
        VipPlan("gold_365", "GOLD", "金钻", "365天会员", 365, 29800, 298, 2980, 2980, 2980, "", false, true, "开通送 2980 充值 U币"),
        VipPlan("purple_life", "PURPLE", "紫钻", "终身会员", 0, 69800, 698, 6980, 6980, 6980, "永久", false, true, "开通送 6980 充值 U币"),
    )

    private fun fallbackPrivileges(active: Boolean): List<VipPrivilege> = listOf(
        VipPrivilege("badge", "尊贵标识", "♛", "资料与昵称旁点亮钻级皇冠，彰显会员身份", "身份形象", "BLUE", active),
        VipPrivilege("view_visitors", "谁看过我", "👤", "查看全部访客记录（非会员仅可见少量）", "身份形象", "BLUE", active),
        VipPrivilege("vip_templates", "会员文案模板", "✍", "发布动态时可使用会员专属文案模板", "身份形象", "BLUE", active),
        VipPrivilege("anonymous_visit", "匿名访问", "🕵", "浏览他人主页不留下访客痕迹、不通知对方", "隐私安全", "BLUE", active),
        VipPrivilege("online_hide", "在线隐身", "👻", "人在 App 前台时，对外仍显示为离线", "隐私安全", "BLUE", active),
        VipPrivilege("whisper_peek", "悄悄看消息", "👁", "阅读私聊不触发对方已读回执", "隐私安全", "BLUE", active),
        VipPrivilege("block_share", "禁止对方分享聊天", "🛡", "禁止对方转发聊天内容，并加强防截屏保护", "隐私安全", "BLUE", active),
        VipPrivilege("hide_popularity", "隐藏人气等级", "🌡", "他人主页上看不到你的人气等级", "隐私安全", "BLUE", active),
        VipPrivilege("allow_view_fans", "关注粉丝可见控制", "🔒", "自主决定他人是否可查看你的关注与粉丝列表", "隐私安全", "BLUE", active),
        VipPrivilege("flash_photo", "发送闪照", "📷", "发送阅后即焚闪照，看完即焚", "聊天互动", "BLUE", active),
        VipPrivilege("video_call", "视频通话", "📹", "发起视频通话（双方任一开通会员即可）", "聊天互动", "BLUE", active),
        VipPrivilege("chat_bg", "设置当前聊天背景", "🖼", "为指定会话自定义聊天背景图", "聊天互动", "BLUE", active),
        VipPrivilege("auto_reply", "离线自动回复", "💬", "不在前台时，陌生人来信可自动回复你设定的内容", "聊天互动", "BLUE", active),
        VipPrivilege("trend_unlimited", "无限动态", "✨", "动态发布不受免费额度限制", "内容成长", "BLUE", active),
        VipPrivilege("trend_boost", "动态优先显示", "⬆", "公域广场中会员动态获得智能优先曝光", "内容成长", "BLUE", active),
    )

    private fun formatU(v: Long): String =
        String.format(Locale.CHINA, "%,d", v)

    private fun dp(v: Int): Int = (v * resources.displayMetrics.density).toInt()

    private class PlanAdapter(
        private val onSelect: (VipPlan) -> Unit,
    ) : ListAdapter<VipPlan, PlanAdapter.VH>(DIFF) {
        private var selectedId: String = ""

        fun setSelectedId(id: String) {
            if (selectedId == id) return
            val old = selectedId
            selectedId = id
            currentList.forEachIndexed { index, plan ->
                if (plan.id == old || plan.id == id) notifyItemChanged(index, PAYLOAD_SELECT)
            }
        }

        override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): VH {
            val binding = ItemVipPlanBinding.inflate(LayoutInflater.from(parent.context), parent, false)
            return VH(binding)
        }

        override fun onBindViewHolder(holder: VH, position: Int) {
            holder.bind(getItem(position), selectedId == getItem(position).id, onSelect)
        }

        override fun onBindViewHolder(holder: VH, position: Int, payloads: MutableList<Any>) {
            if (payloads.contains(PAYLOAD_SELECT)) {
                holder.bindSelected(selectedId == getItem(position).id)
            } else {
                super.onBindViewHolder(holder, position, payloads)
            }
        }

        class VH(private val binding: ItemVipPlanBinding) : RecyclerView.ViewHolder(binding.root) {
            fun bind(plan: VipPlan, selected: Boolean, onSelect: (VipPlan) -> Unit) {
                binding.planName.text = plan.name
                binding.planSubtitle.text = plan.subtitle.ifBlank {
                    if (plan.days > 0) "${plan.days}天会员" else "终身会员"
                }
                binding.planPrice.text = "¥${plan.yuanAmount()}"
                binding.planGift.text = when {
                    plan.giftHint.isNotBlank() -> plan.giftHint
                    plan.willGift && plan.giftU > 0 -> "开通送 ${plan.giftU} 充值 U币"
                    else -> "真钱支付开通"
                }
                val tag = plan.tag.ifBlank { if (plan.recommend) "推荐" else "" }
                if (tag.isNotBlank()) {
                    binding.planTag.visibility = View.VISIBLE
                    binding.planTag.text = tag
                } else {
                    binding.planTag.visibility = View.GONE
                }
                bindSelected(selected)
                binding.root.setOnClickListener { onSelect(plan) }
            }

            fun bindSelected(selected: Boolean) {
                binding.planCard.setBackgroundResource(
                    if (selected) R.drawable.bg_vip_plan_selected else R.drawable.bg_vip_plan,
                )
                binding.root.scaleX = if (selected) 1.02f else 1f
                binding.root.scaleY = if (selected) 1.02f else 1f
            }
        }

        companion object {
            private const val PAYLOAD_SELECT = "select"
            private val DIFF = object : DiffUtil.ItemCallback<VipPlan>() {
                override fun areItemsTheSame(a: VipPlan, b: VipPlan) = a.id == b.id
                override fun areContentsTheSame(a: VipPlan, b: VipPlan) = a == b
            }
        }
    }

    companion object {
        fun start(context: Context) {
            context.startActivity(Intent(context, VipActivity::class.java))
        }
    }
}
