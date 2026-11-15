package ge.mo.lin.feature.mine

import android.content.res.ColorStateList
import android.graphics.Color
import android.graphics.drawable.GradientDrawable
import android.graphics.drawable.RippleDrawable
import android.os.Bundle
import android.view.LayoutInflater
import androidx.appcompat.widget.SwitchCompat
import androidx.core.graphics.ColorUtils
import androidx.core.view.ViewCompat
import androidx.core.view.WindowCompat
import androidx.core.view.WindowInsetsCompat
import androidx.lifecycle.lifecycleScope
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.network.VipAutoReplyConfig
import ge.mo.lin.common.network.VipAutoReplyUpdateRequest
import ge.mo.lin.common.network.VipPrivacyPrefs
import ge.mo.lin.common.network.VipPrivacyUpdateRequest
import ge.mo.lin.common.prefs.ChatThemePalette
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.common.ui.VipGate
import ge.mo.lin.databinding.ActivityPrivacySettingsBinding
import kotlinx.coroutines.launch
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock

/** 隐私设置；会员隐私开关与离线自动回复。 */
class PrivacySettingsActivity : BaseActivity<ActivityPrivacySettingsBinding>() {
    private val api = NetworkModule.api
    private var syncing = false
    private val updateMutex = Mutex()
    private var lastGoodPrefs: VipPrivacyPrefs? = null
    private var lastAutoReply: VipAutoReplyConfig? = null
    private var appliedThemeId: String? = null

    override val fitsSystemWindowInsets = false

    override fun inflateBinding(inflater: LayoutInflater) = ActivityPrivacySettingsBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        window.statusBarColor = Color.TRANSPARENT
        window.navigationBarColor = Color.TRANSPARENT
        if (android.os.Build.VERSION.SDK_INT >= android.os.Build.VERSION_CODES.Q) {
            window.isNavigationBarContrastEnforced = false
            window.isStatusBarContrastEnforced = false
        }
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { _, insets ->
            val bars = insets.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout())
            binding.statusBarSpace.layoutParams = binding.statusBarSpace.layoutParams.also { it.height = bars.top }
            binding.statusBarSpace.requestLayout()
            insets
        }
        ViewCompat.requestApplyInsets(binding.root)
        binding.backButton.setOnClickListener { finish() }
        applyPrivacyTheme(force = true)
        bindVipSwitch(
            binding.switchHidePopularity,
            gateMessage = R.string.vip_gate_hide_popularity,
        ) { checked -> VipPrivacyUpdateRequest(hidePopularity = checked) }
        bindVipSwitch(
            binding.switchShowFans,
            gateMessage = R.string.vip_gate_allow_view_fans,
        ) { checked -> VipPrivacyUpdateRequest(allowViewFans = checked) }
        bindVipSwitch(
            binding.switchHideOnline,
            gateMessage = R.string.vip_gate_hide_online,
        ) { checked -> VipPrivacyUpdateRequest(hideOnline = checked) }
        bindVipSwitch(
            binding.switchBlockShare,
            gateMessage = R.string.vip_gate_block_share,
        ) { checked -> VipPrivacyUpdateRequest(blockShare = checked) }
        binding.switchAutoReply.setOnCheckedChangeListener { _, checked ->
            if (syncing) return@setOnCheckedChangeListener
            lifecycleScope.launch {
                updateMutex.withLock {
                    if (checked && !VipGate.requireActive(this@PrivacySettingsActivity, R.string.vip_gate_auto_reply)) {
                        applySwitch(binding.switchAutoReply, false)
                        return@withLock
                    }
                    val text = binding.autoReplyInput.text?.toString().orEmpty().trim()
                    if (checked && text.isEmpty()) {
                        applySwitch(binding.switchAutoReply, false)
                        UgbTip.show(this@PrivacySettingsActivity, R.string.privacy_auto_reply_placeholder)
                        return@withLock
                    }
                    runCatching {
                        api.vipAutoReplyUpdate(
                            VipAutoReplyUpdateRequest(enabled = checked, text = text.ifBlank { null }),
                        ).data
                    }.onSuccess { applyAutoReply(it) }
                        .onFailure {
                            applySwitch(binding.switchAutoReply, !checked)
                            UgbTip.show(this@PrivacySettingsActivity, ApiErrorMapper.message(it))
                        }
                }
            }
        }
        binding.autoReplySave.setOnClickListener {
            lifecycleScope.launch {
                updateMutex.withLock {
                    val text = binding.autoReplyInput.text?.toString().orEmpty().trim()
                    val enabled = binding.switchAutoReply.isChecked
                    if (enabled && !VipGate.requireActive(this@PrivacySettingsActivity, R.string.vip_gate_auto_reply)) {
                        return@withLock
                    }
                    if (enabled && text.isEmpty()) {
                        UgbTip.show(this@PrivacySettingsActivity, R.string.privacy_auto_reply_placeholder)
                        return@withLock
                    }
                    runCatching {
                        api.vipAutoReplyUpdate(
                            VipAutoReplyUpdateRequest(enabled = enabled, text = text, scope = "STRANGERS"),
                        ).data
                    }.onSuccess {
                        applyAutoReply(it)
                        UgbTip.show(this@PrivacySettingsActivity, R.string.privacy_auto_reply_save)
                    }.onFailure {
                        UgbTip.show(this@PrivacySettingsActivity, ApiErrorMapper.message(it))
                    }
                }
            }
        }
    }

    override fun onResume() {
        super.onResume()
        applyPrivacyTheme(force = false)
        refreshFromServer()
    }

    private fun applyPrivacyTheme(force: Boolean) {
        val theme = ChatThemePalette.current()
        if (!force && theme.id == appliedThemeId) return
        appliedThemeId = theme.id
        val density = resources.displayMetrics.density
        val lightBars = ColorUtils.calculateLuminance(theme.pageBg) > 0.55
        WindowCompat.getInsetsController(window, window.decorView).apply {
            isAppearanceLightStatusBars = lightBars
            isAppearanceLightNavigationBars = lightBars
        }

        binding.privacyRoot.setBackgroundColor(theme.pageBg)
        binding.statusBarSpace.setBackgroundColor(Color.WHITE)
        binding.topBar.setBackgroundColor(Color.WHITE)
        binding.titleText.setTextColor(theme.ink)

        binding.backButton.setImageResource(R.drawable.ic_about_back)
        binding.backButton.imageTintList = ColorStateList.valueOf(theme.ink)
        binding.backButton.background = null
        binding.backButton.setBackgroundResource(0)
        binding.backButton.foreground = RippleDrawable(
            ColorStateList.valueOf(ColorUtils.setAlphaComponent(theme.accent, 0x40)),
            null,
            GradientDrawable().apply {
                shape = GradientDrawable.OVAL
                setColor(0xFFFFFFFF.toInt())
            },
        )

        val radius = 12f * density
        val stroke = (1f * density).toInt().coerceAtLeast(1)
        fun cardBg() = GradientDrawable().apply {
            setColor(Color.WHITE)
            cornerRadius = radius
            setStroke(stroke, ColorUtils.setAlphaComponent(theme.border, 0xCC))
        }
        binding.cardMain.background = cardBg()
        binding.cardOnline.background = cardBg()
        binding.cardAutoReply.background = cardBg()
        binding.dividerMain.setBackgroundColor(ColorUtils.setAlphaComponent(theme.border, 0xAA))
        binding.dividerOnline.setBackgroundColor(ColorUtils.setAlphaComponent(theme.border, 0xAA))

        binding.titleHidePopularity.setTextColor(theme.ink)
        binding.titleShowFans.setTextColor(theme.ink)
        binding.titleHideOnline.setTextColor(theme.ink)
        binding.titleBlockShare.setTextColor(theme.ink)
        binding.titleAutoReply.setTextColor(theme.ink)
        binding.hintHidePopularity.setTextColor(theme.hint)
        binding.hintShowFans.setTextColor(theme.hint)
        binding.hintHideOnline.setTextColor(theme.hint)
        binding.hintBlockShare.setTextColor(theme.hint)
        binding.hintAutoReply.setTextColor(theme.hint)
        binding.autoReplyInput.setTextColor(theme.ink)
        binding.autoReplySave.setTextColor(theme.accent)

        val trackTint = ColorStateList(
            arrayOf(
                intArrayOf(android.R.attr.state_checked),
                intArrayOf(-android.R.attr.state_checked),
            ),
            intArrayOf(theme.accent, 0xFFC8C8C8.toInt()),
        )
        val thumbTint = ColorStateList(
            arrayOf(
                intArrayOf(android.R.attr.state_checked),
                intArrayOf(-android.R.attr.state_checked),
            ),
            intArrayOf(Color.WHITE, 0xFFF5F5F5.toInt()),
        )
        listOf(
            binding.switchHidePopularity,
            binding.switchShowFans,
            binding.switchHideOnline,
            binding.switchBlockShare,
            binding.switchAutoReply,
        ).forEach { sw ->
            sw.trackTintList = trackTint
            sw.thumbTintList = thumbTint
        }
    }

    private fun bindVipSwitch(
        sw: SwitchCompat,
        gateMessage: Int,
        body: (Boolean) -> VipPrivacyUpdateRequest,
    ) {
        sw.setOnCheckedChangeListener { _, checked ->
            if (syncing) return@setOnCheckedChangeListener
            lifecycleScope.launch {
                updateMutex.withLock {
                    if (checked && !VipGate.requireActive(this@PrivacySettingsActivity, gateMessage)) {
                        applySwitch(sw, false)
                        return@withLock
                    }
                    runCatching { api.vipPrivacyUpdate(body(checked)).data }
                        .onSuccess { prefs -> applyPrefs(prefs) }
                        .onFailure {
                            applySwitch(sw, !checked)
                            UgbTip.show(this@PrivacySettingsActivity, ApiErrorMapper.message(it))
                        }
                }
            }
        }
    }

    private fun refreshFromServer() {
        lifecycleScope.launch {
            updateMutex.withLock {
                runCatching { api.vipPrivacy().data }
                    .onSuccess { applyPrefs(it) }
                    .onFailure { lastGoodPrefs?.let { applyPrefs(it) } }
                runCatching { api.vipAutoReply().data }
                    .onSuccess { applyAutoReply(it) }
                    .onFailure { lastAutoReply?.let { applyAutoReply(it) } }
            }
        }
    }

    private fun applyPrefs(prefs: VipPrivacyPrefs) {
        lastGoodPrefs = prefs
        syncing = true
        val active = prefs.active
        binding.switchHideOnline.isChecked = active && prefs.hideOnline
        binding.switchHidePopularity.isChecked = active && prefs.hidePopularity
        binding.switchShowFans.isChecked = active && prefs.allowViewFans
        binding.switchBlockShare.isChecked = active && prefs.blockShare
        syncing = false
    }

    private fun applyAutoReply(cfg: VipAutoReplyConfig) {
        lastAutoReply = cfg
        syncing = true
        binding.switchAutoReply.isChecked = cfg.active && cfg.enabled
        if (binding.autoReplyInput.text?.toString().orEmpty() != cfg.text) {
            binding.autoReplyInput.setText(cfg.text)
        }
        syncing = false
    }

    private fun applySwitch(sw: SwitchCompat, checked: Boolean) {
        syncing = true
        sw.isChecked = checked
        syncing = false
    }
}
