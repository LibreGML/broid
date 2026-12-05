package ge.mo.lin.feature.message

import android.content.Context
import android.content.Intent
import android.graphics.Color
import android.graphics.Outline
import android.os.Bundle
import android.view.Gravity
import android.view.LayoutInflater
import android.view.View
import android.view.ViewOutlineProvider
import android.widget.FrameLayout
import android.widget.ImageView
import android.widget.TextView
import android.app.Dialog
import android.os.Build
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.lifecycle.lifecycleScope
import com.google.android.material.bottomsheet.BottomSheetDialog
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.FateMatchRequest
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.storage.SessionStore
import ge.mo.lin.common.ui.UgbSheets
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.databinding.ActivityFateMatchBinding
import ge.mo.lin.databinding.BottomSheetFateGenderBinding
import ge.mo.lin.databinding.DialogFateUnlockBinding
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import java.util.Calendar

/** Visual discovery only; a successful server response is required before revealing a match. */
class FateMatchActivity : BaseActivity<ActivityFateMatchBinding>() {
    override val fitsSystemWindowInsets = false
    private val candidates = mutableListOf<FateCandidate>()
    private var loadJob: Job? = null
    private var matchJob: Job? = null
    private var quotaReady = false
    private var loading = false
    private var matching = false
    private var remaining = 0
    private var unlimitedUnlocked = false
    private var unlockCost = 5L
    private var unlocking = false
    /** 仅预览轮盘，不参与匹配结果。 */
    private var previewId: String? = null
    private var matched: FateCandidate? = null
    private var conversationId: String? = null
    /** null=不限；男/女 与交友发现、服务端白名单一致。 */
    private var genderFilter: String? = null
    private var genderSheet: BottomSheetDialog? = null
    private var unlockDialog: Dialog? = null
    private fun hasMatchQuota(): Boolean = unlimitedUnlocked || remaining < 0 || remaining > 0

    companion object {
        /** 星球预览人数上限：平台 ≥20 只显年龄近邻 20，不足则全显（服务端凑齐）。 */
        private const val PLANET_DISPLAY_CAP = 20

        fun start(context: Context) {
            context.startActivity(Intent(context, FateMatchActivity::class.java))
        }
    }

    override fun inflateBinding(inflater: LayoutInflater) = ActivityFateMatchBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        window.statusBarColor = Color.TRANSPARENT
        window.navigationBarColor = Color.rgb(10,19,37)
        ViewCompat.getWindowInsetsController(binding.root)?.isAppearanceLightStatusBars = false
        ViewCompat.getWindowInsetsController(binding.root)?.isAppearanceLightNavigationBars = false
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { _, insets ->
            val bars = insets.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout())
            binding.statusBarSpace.layoutParams = binding.statusBarSpace.layoutParams.also { it.height = bars.top }
            binding.navBarSpace.layoutParams = binding.navBarSpace.layoutParams.also { it.height = bars.bottom }
            binding.statusBarSpace.requestLayout()
            binding.navBarSpace.requestLayout()
            insets
        }
        ViewCompat.requestApplyInsets(binding.root)
        binding.backButton.setOnClickListener { finish() }
        binding.genderFilterButton.setOnClickListener { showGenderFilterMenu() }
        renderGenderFilter()
        binding.startButton.setOnClickListener {
            val result = matched
            val cid = conversationId
            when {
                matching || loading -> Unit
                result != null && !cid.isNullOrBlank() -> openChat(cid, result)
                !quotaReady || candidates.isEmpty() -> loadData()
                hasMatchQuota() -> startMatch()
                else -> confirmUnlockUnlimited()
            }
        }
        binding.rematchButton.setOnClickListener {
            if (!matching && !loading) {
                matched = null; conversationId = null; previewId = null
                binding.heroName.text = "下一次相遇，正在路上"
                binding.heroMeta.text = "点击头像可预览，开始匹配将真随机相遇"
                binding.wheel.startSpin()
                render()
            }
        }
        binding.unlockHint.setOnClickListener {
            if (!matching && !loading && !unlocking && quotaReady && !unlimitedUnlocked && remaining == 0) {
                confirmUnlockUnlimited()
            }
        }
    }

    override fun onStart() {
        super.onStart()
        // 在途匹配不打断：重新拉数据会把「正在寻找」状态冲掉。
        if (!matching && !unlocking) loadData()
        if (matching) binding.wheel.startSpin(matching = true)
    }

    override fun onStop() {
        // 匹配请求要活过 onStop（切后台 / 进聊天再回来）：交给 lifecycleScope 到 onDestroy 再取消，
        // 否则次数已扣、结果却被丢掉，用户回来还得重新匹配。
        loadJob?.cancel()
        loading = false
        quotaReady = false
        binding.wheel.setRotationEnabled(false)
        binding.wheel.stopSpin()
        super.onStop()
    }

    private fun renderGenderFilter() {
        binding.genderFilterButton.text = when (genderFilter) {
            "男" -> "筛选 · 男"
            "女" -> "筛选 · 女"
            else -> "筛选 · 不限"
        }
    }

    private fun showGenderFilterMenu() {
        if (matching || loading) return
        genderSheet?.dismiss()
        val sheet = BottomSheetDialog(this, R.style.Theme_Ugb_FateSheet)
        val sheetBinding = BottomSheetFateGenderBinding.inflate(layoutInflater)
        fun paintChips() {
            val options = listOf(
                sheetBinding.optionAny to null,
                sheetBinding.optionMale to "男",
                sheetBinding.optionFemale to "女",
            )
            options.forEach { (view, value) ->
                val selected = genderFilter == value
                view.setBackgroundResource(
                    if (selected) R.drawable.bg_fate_gender_chip_selected else R.drawable.bg_fate_gender_chip,
                )
                view.setTextColor(
                    if (selected) Color.rgb(9, 45, 48) else Color.rgb(184, 245, 232),
                )
            }
        }
        fun pick(next: String?) {
            sheet.dismiss()
            if (next == genderFilter) return
            genderFilter = next
            matched = null
            conversationId = null
            previewId = null
            renderGenderFilter()
            loadData()
        }
        paintChips()
        sheetBinding.optionAny.setOnClickListener { pick(null) }
        sheetBinding.optionMale.setOnClickListener { pick("男") }
        sheetBinding.optionFemale.setOnClickListener { pick("女") }
        sheet.setContentView(sheetBinding.root)
        // 雾面深色面板：导航栏用实色近似，避免预测返回透明合成露黑
        val fateFill = 0xFF0A1528.toInt()
        UgbSheets.edgeToEdge(sheet, fateFill)
        UgbSheets.padContentForNavigationBar(sheetBinding.root)
        sheet.setOnDismissListener {
            genderSheet = null
        }
        genderSheet = sheet
        sheet.show()
        applyFateBackdropBlur(sheet.window, radiusPx = 72)
        UgbSheets.clearGestureReserve(sheet, fateFill)
    }

    private fun render() {
        binding.wheel.setRotationEnabled(!matching && !loading)
        binding.remainText.text = when {
            !quotaReady -> "正在同步今日次数"
            unlimitedUnlocked || remaining < 0 -> "今日无限匹配已解锁"
            else -> "今日还可相遇 $remaining 次"
        }
        binding.unlockHint.text = when {
            unlimitedUnlocked || remaining < 0 -> "已解锁今日无限匹配"
            remaining == 0 && quotaReady -> "次数已用尽 · 点此消耗 ${unlockCost}U币 解锁今日无限"
            else -> "次数用尽后，可消耗 ${unlockCost}U币 解锁今日无限匹配"
        }
        binding.unlockHint.setTextColor(
            if (remaining == 0 && quotaReady && !unlimitedUnlocked) Color.rgb(138, 220, 202) else Color.rgb(111, 138, 168),
        )
        binding.startButton.text = when {
            matching -> "正在寻找心动引力…"
            unlocking -> "正在解锁无限次数…"
            loading -> "正在点亮星球…"
            matched != null -> "打个招呼"
            !quotaReady || candidates.isEmpty() -> "重新探索"
            !hasMatchQuota() -> "消耗 ${unlockCost}U币 解锁无限"
            else -> "开始匹配"
        }
        binding.startButton.isEnabled = !matching && !loading && !unlocking && (
            matched != null || !quotaReady || candidates.isEmpty() || hasMatchQuota() || remaining == 0
        )
        binding.startButton.alpha = if (binding.startButton.isEnabled) 1f else .55f
        binding.rematchButton.visibility = if (matched != null && !matching) View.VISIBLE else View.GONE
    }

    private fun confirmUnlockUnlimited() {
        if (unlocking || matching || loading || unlimitedUnlocked) return
        unlockDialog?.dismiss()
        val dialog = Dialog(this, R.style.Theme_Ugb_FateDialog)
        val dialogBinding = DialogFateUnlockBinding.inflate(layoutInflater)
        dialogBinding.unlockMessage.text = "消耗 ${unlockCost}U币，解锁今日无限次随缘匹配"
        dialogBinding.unlockCancel.setOnClickListener { dialog.dismiss() }
        dialogBinding.unlockConfirm.setOnClickListener {
            dialog.dismiss()
            unlockUnlimited()
        }
        dialog.setContentView(dialogBinding.root)
        dialog.setCanceledOnTouchOutside(true)
        dialog.window?.setLayout(
            (resources.displayMetrics.widthPixels * 0.88f).toInt(),
            android.view.ViewGroup.LayoutParams.WRAP_CONTENT,
        )
        unlockDialog = dialog
        dialog.setOnDismissListener { unlockDialog = null }
        dialog.show()
        applyFateBackdropBlur(dialog.window, radiusPx = 80)
    }

    /** S+ 系统背后模糊做雾面；低版本靠加深遮罩 + 实色雾面层。 */
    private fun applyFateBackdropBlur(window: android.view.Window?, radiusPx: Int) {
        if (window == null || Build.VERSION.SDK_INT < Build.VERSION_CODES.S) return
        runCatching {
            window.setBackgroundBlurRadius(radiusPx)
            // 部分机型需配合 dim 才启用跨窗口模糊
            window.addFlags(android.view.WindowManager.LayoutParams.FLAG_DIM_BEHIND)
        }
    }

    private fun unlockUnlimited() {
        if (unlocking || matching) return
        unlocking = true
        render()
        lifecycleScope.launch {
            try {
                // Stable requestId across retries → server securityops receipt; day ledger still once.
                val result = ge.mo.lin.common.security.AssetRequestIds.execute("FATE_UNLOCK", "unlimited") { requestId ->
                    NetworkModule.api.fateUnlockUnlimited(
                        ge.mo.lin.common.network.FateUnlockRequest(requestId = requestId),
                    ).data
                }
                unlimitedUnlocked = result.unlimitedUnlocked || result.remaining < 0
                if (result.remaining < 0) remaining = -1
                UgbTip.show(binding.root, if (result.cost > 0) "已消耗 ${result.cost}U币，今日可无限匹配" else "今日无限匹配已生效")
                loadData()
            } catch (cancelled: CancellationException) {
                throw cancelled
            } catch (error: Exception) {
                UgbTip.show(binding.root, ApiErrorMapper.message(error))
            } finally {
                unlocking = false
                render()
            }
        }
    }

    private fun loadData() {
        if (loading || matching) return
        loadJob?.cancel()
        loading = true
        render()
        loadJob = lifecycleScope.launch {
            try {
                val quota = NetworkModule.api.fateQuota().data
                unlimitedUnlocked = quota.unlimitedUnlocked || quota.remaining < 0
                unlockCost = quota.unlockCost.takeIf { it > 0 } ?: 5L
                remaining = if (unlimitedUnlocked) -1 else quota.remaining.coerceAtLeast(0)
                quotaReady = true
                if (matched == null) {
                    // 星球预览：≥20 人时服务端按年龄近邻凑满 20；不足则全显。
                    val meId = SessionStore().userId
                    val remote = NetworkModule.api.fatePlanetPreview(gender = genderFilter).data.items
                        .filter { it.id.isNotBlank() && it.id != meId }
                        .distinctBy { it.id }
                        .take(PLANET_DISPLAY_CAP)
                    candidates.clear()
                    candidates.addAll(remote.map {
                        FateCandidate(it.id, it.nickname.ifBlank { "游伴" }, it.avatarUrl, it.age, it.city)
                    })
                    previewId = previewId?.takeIf { id -> candidates.any { it.userId == id } }
                    bindPlanet()
                    binding.heroName.text = if (candidates.isEmpty()) {
                        "星球暂时有些安静"
                    } else {
                        "让相遇，发生在此刻"
                    }
                    binding.heroMeta.text = if (candidates.isEmpty()) {
                        "暂时没有合适的游伴，稍后再来看看"
                    } else {
                        "${candidates.size} 位真实游伴 · 开始匹配将真随机相遇"
                    }
                }
            } catch (cancelled: CancellationException) { throw cancelled
            } catch (error: Exception) {
                quotaReady = false
                binding.heroName.text = "连接星球时遇到一点波动"
                binding.heroMeta.text = "点击下方按钮重试"
                UgbTip.show(binding.root,ApiErrorMapper.message(error))
            } finally { loading = false; render() }
        }
    }

    private fun bindPlanet() {
        binding.wheel.stopSpin()
        binding.wheel.removeAllViews()
        val density = resources.displayMetrics.density
        // 上限 20：人多略缩小头像，保证球面上都看得见。
        val sizeDp = when {
            candidates.size >= 16 -> 46f
            candidates.size >= 10 -> 50f
            else -> 56f
        }
        val size = (sizeDp * density).toInt()
        val pad = (2.5f * density).toInt().coerceAtLeast(2)
        val initialSp = if (candidates.size >= 16) 15f else 18f
        candidates.forEachIndexed { index, candidate ->
            val node = FrameLayout(this).apply {
                layoutParams = FrameLayout.LayoutParams(size, size)
                setPadding(pad, pad, pad, pad)
                setBackgroundResource(R.drawable.bg_fate_planet_avatar)
                contentDescription = "查看${candidate.name}"
            }
            val initial = TextView(this).apply {
                gravity = Gravity.CENTER
                text = candidate.name.take(1)
                textSize = initialSp
                setTextColor(Color.rgb(196, 247, 236))
            }
            node.addView(initial,FrameLayout.LayoutParams(-1,-1))
            val avatar = ImageView(this).apply {
                scaleType = ImageView.ScaleType.CENTER_CROP
                outlineProvider = object : ViewOutlineProvider() {
                    override fun getOutline(view: View, outline: Outline) { outline.setOval(0,0,view.width,view.height) }
                }
                clipToOutline = true
            }
            node.addView(avatar,FrameLayout.LayoutParams(-1,-1))
            ge.mo.lin.common.ui.CircularAvatar.load(avatar, candidate.avatarUrl)
            node.setOnClickListener {
                if (!matching && !loading && matched == null) {
                    // 仅预览：不锁定匹配对象；服务端真随机出结果。
                    previewId = candidate.userId
                    binding.wheel.select(index)
                    binding.heroName.text = candidate.name
                    binding.heroMeta.text = listOfNotNull(
                        candidate.age?.let { "$it 岁" },
                        candidate.city?.takeIf { it.isNotBlank() },
                        "预览中 · 开始匹配仍真随机",
                    ).joinToString(" · ")
                }
            }
            binding.wheel.addView(node)
        }
        if (candidates.isNotEmpty()) binding.wheel.startSpin()
    }

    private fun startMatch() {
        if (matching || candidates.isEmpty() || !quotaReady || !hasMatchQuota()) return
        // 不传 peerId：服务端真随机；预览头像绝不决定结果。
        previewId = null
        matching = true
        binding.heroName.text = "穿过星海，寻找与你同频的人"
        binding.heroMeta.text = "正在真随机确认这一次相遇"
        binding.wheel.startSpin(matching = true)
        render()
        matchJob = lifecycleScope.launch {
            try {
                val response = NetworkModule.api.fateMatch(
                    FateMatchRequest(peerId = "", gender = genderFilter),
                ).data
                check(response.peerId.isNotBlank() && response.conversationId.isNotBlank()) { "匹配结果暂不可用，请稍后查看匹配记录" }
                if (response.remaining < 0 || unlimitedUnlocked) {
                    remaining = -1
                    unlimitedUnlocked = true
                } else {
                    remaining = response.remaining.coerceAtLeast(0)
                }
                val winner = candidates.firstOrNull { it.userId == response.peerId } ?: run {
                    val profile = NetworkModule.api.userProfile(response.peerId)
                    check(profile.id == response.peerId)
                    FateCandidate(profile.id,profile.nickname.ifBlank { "游伴" },profile.avatarUrl,
                        profile.birthYear?.let { Calendar.getInstance().get(Calendar.YEAR)-it },profile.city).also {
                        candidates.add(it)
                        bindPlanet()
                        binding.wheel.startSpin(matching = true)
                    }
                }
                delay(650)
                binding.wheel.settleOn(candidates.indexOfFirst { it.userId == response.peerId })
                matched = winner
                conversationId = response.conversationId
                binding.heroName.text = "与你相遇 · ${winner.name}"
                binding.heroMeta.text = listOfNotNull(winner.age?.let { "$it 岁" },winner.city?.takeIf { it.isNotBlank() },"缘分已确认，聊聊吧").joinToString(" · ")
                binding.heroName.announceForAccessibility("匹配成功，${winner.name}")
            } catch (cancelled: CancellationException) { throw cancelled
            } catch (error: Exception) {
                if (ApiErrorMapper.reason(error) == "FATE_QUOTA_EXHAUSTED") remaining = 0
                quotaReady = false
                binding.heroName.text = "这次未能完成相遇"
                binding.heroMeta.text = "可重试或前往匹配记录查看结果"
                binding.wheel.startSpin()
                UgbTip.show(binding.root,ApiErrorMapper.message(error))
            } finally { matching = false; render() }
        }
    }

    private fun openChat(cid: String, peer: FateCandidate) {
        startActivity(Intent(this,ge.mo.lin.feature.mine.ChatActivity::class.java)
            .putExtra(ge.mo.lin.feature.mine.ChatActivity.EXTRA_CONVERSATION_ID,cid)
            .putExtra(ge.mo.lin.feature.mine.ChatActivity.EXTRA_PEER_ID,peer.userId)
            .putExtra(ge.mo.lin.feature.mine.ChatActivity.EXTRA_PEER_NAME,peer.name))
    }

    override fun onDestroy() {
        genderSheet?.dismiss()
        genderSheet = null
        unlockDialog?.dismiss()
        unlockDialog = null
        super.onDestroy()
    }
}

private data class FateCandidate(val userId: String,val name: String,val avatarUrl: String?,val age: Int?,val city: String?)
