package ge.mo.lin.feature.mine

import android.graphics.Color
import android.graphics.Outline
import android.graphics.drawable.GradientDrawable
import android.net.Uri
import android.os.Bundle
import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import android.view.ViewOutlineProvider
import android.widget.ImageView
import android.widget.TextView
import androidx.activity.OnBackPressedCallback
import androidx.activity.result.PickVisualMediaRequest
import androidx.activity.result.contract.ActivityResultContracts
import androidx.core.graphics.ColorUtils
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.lifecycle.lifecycleScope
import androidx.recyclerview.widget.LinearLayoutManager
import androidx.recyclerview.widget.RecyclerView
import coil.load
import coil.transform.CircleCropTransformation
import com.google.android.material.chip.Chip
import ge.mo.lin.MainActivity
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.config.MediaUrl
import ge.mo.lin.common.media.MediaAuditWait
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.AvatarPresetItem
import ge.mo.lin.common.network.EditProfileRequest
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.prefs.ChatThemePalette
import ge.mo.lin.common.prefs.ChatThemeUi
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.databinding.ActivityProfileOnboardingBinding
import ge.mo.lin.feature.login.PostLoginRouter
import kotlinx.coroutines.launch
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.MultipartBody
import okhttp3.RequestBody.Companion.asRequestBody
import okhttp3.RequestBody.Companion.toRequestBody
import java.io.File

/**
 * 初次登录资料引导：头像 / 昵称 / 城市 / 性别 / 生日为必填；
 * 交友签名 / 声线 / 交友卡片（MBTI·运动·游戏）为选填。
 * 仅 `onboardingCompleted == false` 时进入；完成后写回服务端并进主页。
 */
class ProfileOnboardingActivity : BaseActivity<ActivityProfileOnboardingBinding>() {
    override val fitsSystemWindowInsets = false

    private val api = NetworkModule.api
    private var selectedGender: String? = null
    private var selectedBirthday: String? = null
    private var selectedCity: String? = null
    private var selectedVoice: String? = null
    private var selectedPresetId: String? = null
    private var pendingGalleryUri: Uri? = null
    private var avatarChosen = false
    private var submitting = false
    private var personaBinder: PersonaTagPickerBinder? = null
    private var cityCatalog: ge.mo.lin.common.network.CityCatalog? = null

    private val pickAvatar = registerForActivityResult(ActivityResultContracts.PickVisualMedia()) { uri ->
        if (uri == null) return@registerForActivityResult
        pendingGalleryUri = uri
        selectedPresetId = null
        avatarChosen = true
        binding.avatarImage.load(uri) {
            transformations(CircleCropTransformation())
            placeholder(R.drawable.bg_edit_avatar_placeholder)
            error(R.drawable.bg_edit_avatar_placeholder)
        }
        binding.avatarHint.text = getString(R.string.onboarding_avatar_picked)
    }

    override fun inflateBinding(inflater: LayoutInflater) =
        ActivityProfileOnboardingBinding.inflate(inflater)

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
            binding.navBarSpace.layoutParams = binding.navBarSpace.layoutParams.also { it.height = bars.bottom }
            binding.navBarSpace.requestLayout()
            insets
        }
        ViewCompat.requestApplyInsets(binding.root)

        onBackPressedDispatcher.addCallback(
            this,
            object : OnBackPressedCallback(true) {
                override fun handleOnBackPressed() {
                    UgbTip.show(binding.root, R.string.onboarding_back_blocked)
                }
            },
        )

        binding.avatarImage.outlineProvider = object : ViewOutlineProvider() {
            override fun getOutline(view: View, outline: Outline) {
                outline.setOval(0, 0, view.width.coerceAtLeast(1), view.height.coerceAtLeast(1))
            }
        }
        binding.avatarImage.clipToOutline = true
        binding.avatarWrap.setOnClickListener {
            pickAvatar.launch(PickVisualMediaRequest(ActivityResultContracts.PickVisualMedia.ImageOnly))
        }
        binding.avatarHint.setOnClickListener { binding.avatarWrap.performClick() }

        // 服务端白名单只收中文：男 / 女
        binding.genderFemale.setOnClickListener { selectGender("女") }
        binding.genderMale.setOnClickListener { selectGender("男") }
        binding.birthdayValue.setOnClickListener { pickBirthday() }
        binding.cityValue.setOnClickListener { openCityPicker() }
        binding.submitButton.setOnClickListener { submit() }
        binding.submitButton.isClickable = true
        binding.submitButton.isFocusable = true
        binding.bottomBar.bringToFront()
        binding.bottomBar.elevation = 24f * resources.displayMetrics.density
        applyOnboardingTheme()

        binding.presetList.layoutManager =
            LinearLayoutManager(this, LinearLayoutManager.HORIZONTAL, false)
        bindVoiceChips()
        bindPersonaChips()
        loadPresets()
        preloadCityCatalog()
        // DEBUG 采证：adb am start … --ez ugb_preview true 可强制停留本页（不跳主页）
        if (!(ge.mo.lin.BuildConfig.DEBUG && intent.getBooleanExtra("ugb_preview", false))) {
            ensureNeedOnboarding()
        }
    }

    /** 统一 ChatTheme：去掉粉紫混用，CTA/选中态跟聊天主题。 */
    private fun applyOnboardingTheme() {
        val theme = ChatThemePalette.current()
        val density = resources.displayMetrics.density
        binding.submitButton.background = ChatThemeUi.primaryButton(theme, density)
        binding.avatarHint.setTextColor(ColorUtils.blendARGB(theme.accent, Color.BLACK, 0.22f))
    }

    private fun ensureNeedOnboarding() {
        lifecycleScope.launch {
            val me = runCatching { api.currentUser() }.getOrNull()
            if (me == null) {
                PostLoginRouter.launchClearTask(this@ProfileOnboardingActivity, ge.mo.lin.feature.login.LoginMainActivity::class.java)
                return@launch
            }
            NetworkModule.sessions.onboardingCompleted = me.onboardingCompleted
            if (me.onboardingCompleted) {
                PostLoginRouter.launchClearTask(this@ProfileOnboardingActivity, MainActivity::class.java)
                return@launch
            }
            // 预填：手机号尾号默认昵称可改；城市若已有则回显
            val nick = me.nickname.trim()
            if (nick.isNotBlank() && binding.nicknameInput.text.isNullOrBlank()) {
                binding.nicknameInput.setText(nick)
                binding.nicknameInput.setSelection(nick.length.coerceAtMost(binding.nicknameInput.text?.length ?: 0))
            }
            me.city?.trim()?.takeIf { it.isNotBlank() }?.let { applyCity(it) }
        }
    }

    private fun preloadCityCatalog() {
        lifecycleScope.launch {
            cityCatalog = runCatching { api.cityCatalog().data }.getOrElse {
                runCatching { ge.mo.lin.common.location.CityCatalogLocal.load(applicationContext) }.getOrNull()
            }
        }
    }

    private fun openCityPicker() {
        val catalog = cityCatalog
            ?: runCatching { ge.mo.lin.common.location.CityCatalogLocal.load(applicationContext) }.getOrNull()
        if (catalog == null) {
            UgbTip.show(binding.root, R.string.onboarding_need_city)
            preloadCityCatalog()
            return
        }
        cityCatalog = catalog
        ge.mo.lin.feature.friend.CityPickerSheet.show(
            context = this,
            catalog = catalog,
            onLocate = { /* 引导页不强制定位权限，用户手动选城 */ },
            onPicked = { city -> applyCity(city) },
            onClear = { /* 城市为必填，不允许清空 */ },
        )
    }

    private fun applyCity(city: String) {
        selectedCity = city
        binding.cityValue.text = city
        binding.cityValue.setTextColor(0xFF1A1A1A.toInt())
    }

    private fun loadPresets() {
        lifecycleScope.launch {
            runCatching { api.avatarPresets() }
                .onSuccess { list ->
                    binding.presetList.adapter = PresetAdapter(list.items) { item ->
                        applyPreset(item)
                    }
                    // 默认点亮首个预设，降低漏选；用户仍可换相册/其他预设
                    list.items.firstOrNull()?.let { applyPreset(it) }
                }
        }
    }

    private fun applyPreset(item: AvatarPresetItem) {
        selectedPresetId = item.id
        pendingGalleryUri = null
        avatarChosen = true
        binding.avatarImage.load(MediaUrl.resolve(item.url)) {
            transformations(CircleCropTransformation())
            placeholder(R.drawable.bg_edit_avatar_placeholder)
            error(R.drawable.bg_edit_avatar_placeholder)
        }
        binding.avatarHint.text = getString(R.string.onboarding_avatar_picked)
    }

    private fun selectGender(value: String) {
        selectedGender = value
        styleGender(binding.genderFemale, value == "女")
        styleGender(binding.genderMale, value == "男")
    }

    private fun styleGender(view: TextView, selected: Boolean) {
        val theme = ChatThemePalette.current()
        val density = resources.displayMetrics.density
        view.background = GradientDrawable().apply {
            cornerRadius = 16f * density
            if (selected) {
                setColor(theme.accent)
            } else {
                setColor(0xFFF3F4F6.toInt())
                setStroke((1f * density).toInt(), 0x14000000)
            }
        }
        view.setTextColor(if (selected) Color.WHITE else 0xFF404040.toInt())
    }

    private fun pickBirthday() {
        UgbDatePickers.showBirthday(
            this,
            R.string.onboarding_section_birthday,
            selectedBirthday,
        ) { iso ->
            selectedBirthday = iso
            binding.birthdayValue.text = iso
            binding.birthdayValue.setTextColor(0xFF1A1A1A.toInt())
        }
    }

    private fun bindVoiceChips() {
        val voices = ge.mo.lin.common.util.VoiceTypes.ALL
        binding.voiceChips.isSingleSelection = true
        // 声线选填：允许全部不选，避免 Material 默认 selectionRequired 卡住提交
        binding.voiceChips.isSelectionRequired = false
        binding.voiceChips.removeAllViews()
        voices.forEach { label ->
            binding.voiceChips.addView(makeChip(label))
        }
        binding.voiceChips.setOnCheckedStateChangeListener { group, checkedIds ->
            val id = checkedIds.firstOrNull()
            selectedVoice = if (id == null) {
                null
            } else {
                ge.mo.lin.common.util.VoiceTypes.normalize(
                    group.findViewById<Chip>(id)?.text?.toString(),
                )
            }
            restyleChips(binding.voiceChips)
        }
    }

    private fun bindPersonaChips() {
        val host = binding.personaPickerHost
        host.removeAllViews()
        val picker = PersonaTagPickerBinder.inflate(host)
        picker.findViewById<View>(R.id.personaPickerHandle)?.visibility = View.GONE
        // 内嵌于资料引导：去掉顶圆角白卡片感，改为圆角卡片描边
        picker.background = android.graphics.drawable.GradientDrawable().apply {
            setColor(0xFFFFFFFF.toInt())
            cornerRadius = 20f * resources.displayMetrics.density
            setStroke((1f * resources.displayMetrics.density).toInt(), 0x14000000)
        }
        host.addView(picker)
        personaBinder = PersonaTagPickerBinder(picker)
    }

    private fun makeChip(label: String): Chip {
        val theme = ChatThemePalette.current()
        return Chip(this).apply {
            id = View.generateViewId()
            text = label
            isCheckable = true
            isCheckedIconVisible = false
            chipCornerRadius = 16f * resources.displayMetrics.density
            chipBackgroundColor = android.content.res.ColorStateList.valueOf(theme.soft)
            setTextColor(0xFF404040.toInt())
            textSize = 13f
        }
    }

    private fun restyleChips(group: com.google.android.material.chip.ChipGroup) {
        val theme = ChatThemePalette.current()
        for (i in 0 until group.childCount) {
            val chip = group.getChildAt(i) as Chip
            val on = chip.isChecked
            chip.chipBackgroundColor = android.content.res.ColorStateList.valueOf(
                if (on) theme.accent else theme.soft,
            )
            chip.setTextColor(if (on) Color.WHITE else 0xFF404040.toInt())
        }
    }

    private fun selectedPersonaTags(): List<String> =
        PersonaTagCatalog.sanitize(personaBinder?.current()?.flatten().orEmpty())

    private fun submit() {
        if (submitting) return
        val nickname = binding.nicknameInput.text?.toString()?.trim().orEmpty()
        val city = selectedCity?.trim().orEmpty()
        val gender = selectedGender?.trim()?.takeIf { it == "男" || it == "女" }
        val birthday = selectedBirthday?.trim()?.takeIf { it.isNotEmpty() }
        val bio = binding.bioInput.text?.toString()?.trim().orEmpty()
        val voice = ge.mo.lin.common.util.VoiceTypes.normalize(selectedVoice)
        val tags = selectedPersonaTags()
        when {
            !avatarChosen || (selectedPresetId.isNullOrBlank() && pendingGalleryUri == null) -> {
                UgbTip.show(binding.root, R.string.onboarding_need_avatar); return
            }
            nickname.isBlank() -> {
                UgbTip.show(binding.root, R.string.onboarding_need_nickname); return
            }
            nickname.length > 16 -> {
                UgbTip.show(binding.root, R.string.onboarding_need_nickname); return
            }
            ge.mo.lin.common.security.SensitiveWords.contains(this, nickname) -> {
                UgbTip.show(binding.root, R.string.onboarding_sensitive_blocked); return
            }
            city.isBlank() -> {
                UgbTip.show(binding.root, R.string.onboarding_need_city); return
            }
            gender == null -> {
                UgbTip.show(binding.root, R.string.onboarding_need_gender); return
            }
            birthday == null -> {
                UgbTip.show(binding.root, R.string.onboarding_need_birthday); return
            }
            !ge.mo.lin.common.util.AgeBounds.containsIso(birthday) -> {
                UgbTip.show(binding.root, R.string.birthday_age_range_tip); return
            }
        }
        // 交友签名 / 声线 / 交友卡片均为选填；仅有内容时做敏感词校验
        if (bio.isNotBlank() && ge.mo.lin.common.security.SensitiveWords.contains(this, bio)) {
            UgbTip.show(binding.root, R.string.onboarding_sensitive_blocked)
            return
        }
        for (tag in tags) {
            if (ge.mo.lin.common.security.SensitiveWords.contains(this, tag)) {
                UgbTip.show(binding.root, R.string.onboarding_sensitive_blocked)
                return
            }
        }
        submitting = true
        binding.submitButton.isEnabled = false
        binding.submitButton.alpha = 0.7f
        lifecycleScope.launch {
            runCatching {
                var avatarId: String? = selectedPresetId?.trim()?.takeIf { it.isNotEmpty() }
                var avatarMediaId: String? = null
                val gallery = pendingGalleryUri
                if (gallery != null) {
                    UgbTip.show(binding.root, R.string.onboarding_avatar_auditing)
                    avatarMediaId = uploadOnboardingAvatar(gallery)
                    avatarId = null
                } else if (avatarId.isNullOrBlank()) {
                    error(getString(R.string.onboarding_need_avatar))
                }
                // 必填字段一律显式带上；选填只在有有效值时下发，杜绝 "" 触发服务端校验失败
                api.updateMe(
                    EditProfileRequest(
                        nickname = nickname,
                        avatarId = avatarId,
                        avatarMediaId = avatarMediaId,
                        city = city,
                        gender = gender,
                        birthday = birthday,
                        bio = bio.takeIf { it.isNotBlank() },
                        voiceType = voice,
                        personaTags = tags.takeIf { it.isNotEmpty() },
                        onboardingCompleted = true,
                    ),
                )
            }.onSuccess { me ->
                NetworkModule.sessions.onboardingCompleted = true
                if (me.nickname.isNotBlank()) {
                    NetworkModule.sessions.updateNickname(me.nickname)
                }
                UgbTip.success(this@ProfileOnboardingActivity, getString(R.string.onboarding_done))
                PostLoginRouter.launchClearTask(this@ProfileOnboardingActivity, MainActivity::class.java)
            }.onFailure {
                submitting = false
                binding.submitButton.isEnabled = true
                binding.submitButton.alpha = 1f
                if (it is MediaAuditWait.FailedException) {
                    MediaAuditWait.tipFailure(this@ProfileOnboardingActivity, it)
                } else {
                    UgbTip.error(this@ProfileOnboardingActivity, ApiErrorMapper.message(it))
                }
            }
        }
    }

    /**
     * 相册头像：先短轮询安审；超时仍返回 mediaId，由服务端在 onboardingCompleted 时允许绑定审核中头像。
     * 驳回则抛错，不允许用违规图完成引导。
     */
    private suspend fun uploadOnboardingAvatar(uri: Uri): String {
        val bytes = contentResolver.openInputStream(uri)?.use { it.readBytes() }
            ?: error(getString(R.string.edit_avatar_unreadable))
        val cache = File(cacheDir, "onboard_${System.currentTimeMillis()}.jpg")
        cache.writeBytes(bytes)
        val part = MultipartBody.Part.createFormData(
            "file",
            cache.name,
            cache.asRequestBody("image/jpeg".toMediaType()),
        )
        val kindBody = "avatar".toRequestBody("text/plain".toMediaType())
        val uploaded = api.uploadMedia(part, kindBody).data
        if (uploaded.auditStatus.equals("PASS", true)) return uploaded.id
        if (uploaded.auditStatus.equals("BLOCK", true)) {
            throw MediaAuditWait.FailedException(
                MediaAuditWait.blockMessage("avatar", uploaded.auditReason),
            )
        }
        val audited = MediaAuditWait.await(api, uploaded.id, timeoutMs = 20_000L)
        return when (audited.status) {
            "PASS" -> uploaded.id
            "BLOCK" -> throw MediaAuditWait.FailedException(
                MediaAuditWait.blockMessage("avatar", audited.reason),
            )
            // 超时 / 仍在审：带着 mediaId 继续提交，服务端引导收尾放行
            else -> uploaded.id
        }
    }

    private class PresetAdapter(
        private val items: List<AvatarPresetItem>,
        private val onPick: (AvatarPresetItem) -> Unit,
    ) : RecyclerView.Adapter<PresetAdapter.Holder>() {
        class Holder(view: View) : RecyclerView.ViewHolder(view) {
            val image: ImageView = view.findViewById(R.id.presetAvatar)
        }

        override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): Holder {
            val view = LayoutInflater.from(parent.context)
                .inflate(R.layout.item_onboarding_avatar_preset, parent, false)
            return Holder(view).also { holder ->
                val oval = object : ViewOutlineProvider() {
                    override fun getOutline(view: View, outline: Outline) {
                        outline.setOval(0, 0, view.width.coerceAtLeast(1), view.height.coerceAtLeast(1))
                    }
                }
                holder.itemView.outlineProvider = oval
                holder.itemView.clipToOutline = true
                holder.image.outlineProvider = oval
                holder.image.clipToOutline = true
            }
        }

        override fun onBindViewHolder(holder: Holder, position: Int) {
            val item = items[position]
            holder.image.load(MediaUrl.resolve(item.url)) {
                transformations(CircleCropTransformation())
                placeholder(R.drawable.bg_edit_avatar_placeholder)
                error(R.drawable.bg_edit_avatar_placeholder)
            }
            holder.itemView.setOnClickListener { onPick(item) }
        }

        override fun getItemCount(): Int = items.size
    }
}
