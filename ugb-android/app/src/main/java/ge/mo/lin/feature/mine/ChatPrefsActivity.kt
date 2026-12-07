package ge.mo.lin.feature.mine

import android.content.res.ColorStateList
import android.graphics.Color
import android.graphics.drawable.GradientDrawable
import android.graphics.drawable.LayerDrawable
import android.os.Bundle
import android.view.Gravity
import android.view.LayoutInflater
import android.view.View
import android.widget.FrameLayout
import android.widget.ImageView
import android.widget.LinearLayout
import android.widget.RadioButton
import android.widget.TextView
import androidx.appcompat.widget.SwitchCompat
import androidx.core.graphics.ColorUtils
import androidx.core.view.ViewCompat
import androidx.core.view.WindowCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.updatePadding
import androidx.lifecycle.lifecycleScope
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.data.ConversationRepository
import ge.mo.lin.common.prefs.ChatPrefs
import ge.mo.lin.common.prefs.ChatThemePalette
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.common.widget.AcrylicBlurView
import ge.mo.lin.databinding.ActivityChatPrefsBinding
import ge.mo.lin.databinding.ItemChatPrefSwitchBinding
import kotlinx.coroutines.launch

/** 聊天设置偏好（本地 MMKV，均已接线到聊天/消息列表）。 */
class ChatPrefsActivity : BaseActivity<ActivityChatPrefsBinding>() {
    override val fitsSystemWindowInsets = false

    override fun inflateBinding(inflater: LayoutInflater) = ActivityChatPrefsBinding.inflate(inflater)

    private var selectedThemeId: String = ChatThemePalette.DEFAULT_ID

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        window.statusBarColor = Color.TRANSPARENT
        window.navigationBarColor = Color.TRANSPARENT
        if (android.os.Build.VERSION.SDK_INT >= android.os.Build.VERSION_CODES.Q) {
            window.isNavigationBarContrastEnforced = false
            window.isStatusBarContrastEnforced = false
        }
        WindowCompat.getInsetsController(window, window.decorView).apply {
            isAppearanceLightStatusBars = true
            isAppearanceLightNavigationBars = true
        }
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { _, insets ->
            val bars = insets.getInsets(
                WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout(),
            )
            val titleH = (52 * resources.displayMetrics.density).toInt()
            val chromeH = bars.top + titleH
            binding.statusBarSpace.layoutParams = binding.statusBarSpace.layoutParams.also {
                it.height = bars.top
            }
            binding.statusBarSpace.requestLayout()
            val chromeLp = binding.chatPrefsTopChrome.layoutParams
            if (chromeLp.height != chromeH) {
                chromeLp.height = chromeH
                binding.chatPrefsTopChrome.layoutParams = chromeLp
            }
            binding.chatPrefsScroll.updatePadding(top = chromeH, bottom = bars.bottom)
            insets
        }
        ViewCompat.requestApplyInsets(binding.root)
        binding.chatPrefsTopChromeBlur.setupWith(
            target = binding.chatPrefsBlurCapture,
            overlay = AcrylicBlurView.CHROME_OVERLAY,
            radiusDp = 52f,
            downsample = 4f,
        )
        binding.backButton.setOnClickListener { finish() }

        selectedThemeId = ChatPrefs.themeId
        bindThemePicker()

        bindSwitch(binding.rowAskBeforeCall, R.string.chat_prefs_ask_before_call, ChatPrefs.askBeforeCall) {
            ChatPrefs.askBeforeCall = it
        }
        bindSwitch(binding.rowConfirmVoice, R.string.chat_prefs_confirm_voice, ChatPrefs.confirmVoiceSend) {
            ChatPrefs.confirmVoiceSend = it
        }
        bindSwitch(binding.rowHideKeyboard, R.string.chat_prefs_hide_keyboard, ChatPrefs.hideKeyboardOnScroll) {
            ChatPrefs.hideKeyboardOnScroll = it
        }
        bindSwitch(binding.rowTimeSeconds, R.string.chat_prefs_time_seconds, ChatPrefs.timeWithSeconds) {
            ChatPrefs.timeWithSeconds = it
        }
        bindSwitch(binding.rowNumberFull, R.string.chat_prefs_number_full, ChatPrefs.disableNumberRounding) {
            ChatPrefs.disableNumberRounding = it
        }
        bindSwitch(binding.rowSilenceStranger, R.string.chat_prefs_silence_stranger, ChatPrefs.silenceNonFollowing) { checked ->
            ChatPrefs.silenceNonFollowing = checked
            if (!checked) unmuteAutoSilenced()
        }

        when (ChatPrefs.doubleTapAction) {
            ChatPrefs.DoubleTapAction.NONE -> binding.doubleTapNone.isChecked = true
            ChatPrefs.DoubleTapAction.REPLY -> binding.doubleTapReply.isChecked = true
            ChatPrefs.DoubleTapAction.REPEAT -> binding.doubleTapRepeat.isChecked = true
        }
        binding.doubleTapGroup.setOnCheckedChangeListener { _, checkedId ->
            ChatPrefs.doubleTapAction = when (checkedId) {
                R.id.doubleTapNone -> ChatPrefs.DoubleTapAction.NONE
                R.id.doubleTapRepeat -> ChatPrefs.DoubleTapAction.REPEAT
                else -> ChatPrefs.DoubleTapAction.REPLY
            }
        }
        applyPrefsPageTheme()
    }

    override fun onResume() {
        super.onResume()
        // 从其它入口改偏好后回到本页时，与磁盘对齐
        val latest = ChatPrefs.themeId
        if (latest != selectedThemeId) {
            selectedThemeId = latest
            bindThemePicker()
            applyPrefsPageTheme()
        }
    }

    private fun bindThemePicker() {
        val row = binding.themeColorRow
        row.removeAllViews()
        val metrics = themeSwatchMetrics()
        ChatThemePalette.PRESETS.forEach { preset ->
            row.addView(buildThemeCard(preset, metrics))
        }
        refreshThemeLabel()
    }

    /** 主题管辖本页：页底、磨砂顶栏、卡片、开关、单选、PIN、分区标题。 */
    private fun applyPrefsPageTheme() {
        val theme = ChatThemePalette.byId(selectedThemeId)
        binding.root.setBackgroundColor(theme.pageBg)
        binding.titleText.setTextColor(theme.ink)
        // 饱满箭头直接着色，无圆底胶囊
        binding.backButton.imageTintList = ColorStateList.valueOf(theme.ink)
        binding.backButton.background = null
        binding.backButton.setBackgroundResource(0)
        // 轻量水波：仅圆形涟漪，不画胶囊底
        binding.backButton.foreground = android.graphics.drawable.RippleDrawable(
            ColorStateList.valueOf(ColorUtils.setAlphaComponent(theme.accent, 0x40)),
            null,
            GradientDrawable().apply {
                shape = GradientDrawable.OVAL
                setColor(0xFFFFFFFF.toInt())
            },
        )

        val density = resources.displayMetrics.density
        val radius = 18f * density
        val stroke = (1f * density).toInt().coerceAtLeast(1)
        fun cardDrawable() = GradientDrawable().apply {
            setColor(Color.WHITE)
            cornerRadius = radius
            setStroke(stroke, theme.border)
        }
        binding.themeCard.background = cardDrawable()
        binding.optionsCard.background = cardDrawable()
        binding.doubleTapCard.background = cardDrawable()

        binding.themeHint.setTextColor(theme.hint)
        binding.sectionDoubleTap.setTextColor(theme.hint)

        // 顶栏磨砂叠色跟主题，滚动时与页底一体
        val chromeOverlay = ColorUtils.setAlphaComponent(theme.pageBg, 0xA8)
        binding.chatPrefsTopChromeBlur.setupWith(
            target = binding.chatPrefsBlurCapture,
            overlay = chromeOverlay,
            radiusDp = 52f,
            downsample = 4f,
        )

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
        themedSwitches().forEach { sw ->
            sw.trackTintList = trackTint
            sw.thumbTintList = thumbTint
        }

        val radioTint = ColorStateList(
            arrayOf(
                intArrayOf(android.R.attr.state_checked),
                intArrayOf(-android.R.attr.state_checked),
            ),
            intArrayOf(theme.accent, 0xFFB0B8C0.toInt()),
        )
        themedRadios().forEach { radio ->
            radio.buttonTintList = radioTint
            radio.setTextColor(theme.ink)
        }

        refreshThemeLabel()
    }

    private fun themedSwitches(): List<SwitchCompat> = listOf(
        binding.rowAskBeforeCall.switchPref,
        binding.rowConfirmVoice.switchPref,
        binding.rowHideKeyboard.switchPref,
        binding.rowTimeSeconds.switchPref,
        binding.rowNumberFull.switchPref,
        binding.rowSilenceStranger.switchPref,
    )

    private fun themedRadios(): List<RadioButton> = listOf(
        binding.doubleTapNone,
        binding.doubleTapReply,
        binding.doubleTapRepeat,
    )

    /** 按屏宽算色球尺寸，保证五列在最窄机型也能完整落下。 */
    private fun themeSwatchMetrics(): ThemeSwatchMetrics {
        val density = resources.displayMetrics.density
        // ScrollView 左右 16dp + 卡片内边 8dp×2
        val chromePx = (16f * 2f + 8f * 2f) * density
        val available = (resources.displayMetrics.widthPixels - chromePx).coerceAtLeast(1f)
        val cell = available / 5f
        // 色球约占列宽 58%，夹在 26–38dp，窄屏优先缩小而不是挤出屏幕
        val swatch = (cell * 0.58f).coerceIn(26f * density, 38f * density).toInt()
        val check = (swatch * 0.38f).toInt().coerceIn((10 * density).toInt(), (14 * density).toInt())
        val labelSp = if (cell < 52f * density) 10f else 11f
        val vPad = (4 * density).toInt()
        val labelGap = (5 * density).toInt()
        return ThemeSwatchMetrics(swatch, check, labelSp, vPad, labelGap, density)
    }

    private data class ThemeSwatchMetrics(
        val swatchPx: Int,
        val checkPx: Int,
        val labelSp: Float,
        val verticalPadPx: Int,
        val labelGapPx: Int,
        val density: Float,
    )

    private fun buildThemeCard(preset: ChatThemePalette, m: ThemeSwatchMetrics): View {
        val selected = preset.id == selectedThemeId
        val ringWidth = (2f * m.density).toInt().coerceAtLeast(2)
        val inset = (2.5f * m.density).toInt().coerceAtLeast(2)

        val ring = GradientDrawable().apply {
            shape = GradientDrawable.OVAL
            setColor(0x00000000)
            setStroke(ringWidth, if (selected) preset.accent else ColorUtils.setAlphaComponent(0xFF1A1A1A.toInt(), 0x12))
        }
        val fill = GradientDrawable(
            GradientDrawable.Orientation.TL_BR,
            intArrayOf(preset.bubbleStart, preset.accent, preset.bubbleEnd),
        ).apply { shape = GradientDrawable.OVAL }
        val layers = LayerDrawable(arrayOf(ring, fill)).apply {
            setLayerInset(1, inset, inset, inset, inset)
        }

        val swatch = FrameLayout(this).apply {
            layoutParams = LinearLayout.LayoutParams(m.swatchPx, m.swatchPx).apply {
                gravity = Gravity.CENTER_HORIZONTAL
            }
            background = layers
            if (selected) {
                addView(ImageView(this@ChatPrefsActivity).apply {
                    layoutParams = FrameLayout.LayoutParams(m.checkPx, m.checkPx, Gravity.CENTER)
                    setImageResource(R.drawable.ic_chat_select_on)
                    imageTintList = ColorStateList.valueOf(0xFFFFFFFF.toInt())
                    importantForAccessibility = View.IMPORTANT_FOR_ACCESSIBILITY_NO
                })
            }
        }

        val label = TextView(this).apply {
            layoutParams = LinearLayout.LayoutParams(
                LinearLayout.LayoutParams.MATCH_PARENT,
                LinearLayout.LayoutParams.WRAP_CONTENT,
            ).apply {
                topMargin = m.labelGapPx
            }
            text = preset.label
            textSize = m.labelSp
            gravity = Gravity.CENTER
            maxLines = 1
            ellipsize = android.text.TextUtils.TruncateAt.END
            includeFontPadding = false
            setTextColor(if (selected) preset.onButton else 0xFF8B8399.toInt())
            paint.isFakeBoldText = selected
        }

        val cellBg = GradientDrawable().apply {
            shape = GradientDrawable.RECTANGLE
            cornerRadius = 12f * m.density
            setColor(
                if (selected) ColorUtils.setAlphaComponent(preset.soft, 0xFF)
                else 0x00000000,
            )
        }

        return LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            gravity = Gravity.CENTER_HORIZONTAL
            layoutParams = LinearLayout.LayoutParams(0, LinearLayout.LayoutParams.WRAP_CONTENT, 1f)
            isClickable = true
            isFocusable = true
            contentDescription = preset.label
            background = cellBg
            setPadding(0, m.verticalPadPx, 0, m.verticalPadPx)
            foreground = android.graphics.drawable.RippleDrawable(
                ColorStateList.valueOf(ColorUtils.setAlphaComponent(preset.accent, 0x38)),
                null,
                GradientDrawable().apply {
                    shape = GradientDrawable.RECTANGLE
                    cornerRadius = 12f * m.density
                    setColor(0xFFFFFFFF.toInt())
                },
            )
            addView(swatch)
            addView(label)
            setOnClickListener { selectTheme(preset) }
        }
    }

    private fun selectTheme(preset: ChatThemePalette) {
        if (preset.id == selectedThemeId) return
        // 先落盘再刷新 UI，避免进程被杀时丢写入
        ChatPrefs.themeId = preset.id
        // 回读校验：确保 MMKV 已真正写入
        val confirmed = ChatPrefs.themeId
        if (confirmed != preset.id) {
            UgbTip.show(binding.root, R.string.chat_prefs_theme_save_failed)
            return
        }
        selectedThemeId = confirmed
        bindThemePicker()
        applyPrefsPageTheme()
        binding.themeSelectedLabel.animate().cancel()
        binding.themeSelectedLabel.alpha = 0.35f
        binding.themeSelectedLabel.animate().alpha(1f).setDuration(180).start()
        UgbTip.show(binding.root, getString(R.string.chat_prefs_theme_selected, preset.label))
    }

    private fun refreshThemeLabel() {
        val theme = ChatThemePalette.byId(selectedThemeId)
        binding.themeSelectedLabel.text = getString(R.string.chat_prefs_theme_selected, theme.label)
        binding.themeSelectedLabel.setTextColor(theme.onButton)
        val chip = binding.themeSelectedLabel.background?.mutate()
        if (chip is GradientDrawable) {
            chip.setColor(theme.soft)
        } else {
            binding.themeSelectedLabel.background = GradientDrawable().apply {
                cornerRadius = 999f * resources.displayMetrics.density
                setColor(theme.soft)
            }
        }
    }

    private fun unmuteAutoSilenced() {
        // 不能先整批消费再解静音：中途失败的那些会话记录已被清空，会永久停在静音。
        val ids = ChatPrefs.autoSilencedIds()
        if (ids.isEmpty()) return
        lifecycleScope.launch {
            val repo = ConversationRepository()
            val restored = ids.filter { id ->
                runCatching { repo.setMuted(id, false) }.isSuccess
            }
            ChatPrefs.setAutoSilencedIds(AutoSilenceRestore.remaining(ids, restored))
            if (restored.isNotEmpty()) {
                UgbTip.show(binding.root, R.string.chat_prefs_silence_restored)
            }
        }
    }

    private fun bindSwitch(
        row: ItemChatPrefSwitchBinding,
        titleRes: Int,
        checked: Boolean,
        onChange: (Boolean) -> Unit,
    ) {
        row.title.setText(titleRes)
        row.switchPref.setOnCheckedChangeListener(null)
        row.switchPref.isChecked = checked
        row.switchPref.setOnCheckedChangeListener { _, isChecked -> onChange(isChecked) }
    }
}
