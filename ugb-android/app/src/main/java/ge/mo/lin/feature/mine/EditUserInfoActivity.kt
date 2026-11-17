package ge.mo.lin.feature.mine

import android.graphics.Color
import android.graphics.drawable.GradientDrawable
import android.net.Uri
import android.os.Bundle
import android.text.InputType
import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import android.widget.EditText
import android.widget.ImageView
import android.widget.LinearLayout
import android.widget.TextView
import androidx.activity.result.PickVisualMediaRequest
import androidx.activity.result.contract.ActivityResultContracts
import androidx.core.content.ContextCompat
import androidx.core.graphics.ColorUtils
import androidx.core.view.ViewCompat
import androidx.core.view.WindowCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.isVisible
import androidx.core.view.updatePadding
import androidx.lifecycle.lifecycleScope
import androidx.recyclerview.widget.GridLayoutManager
import androidx.recyclerview.widget.RecyclerView
import coil.load
import coil.request.CachePolicy
import com.google.android.material.bottomsheet.BottomSheetDialog
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.config.MediaUrl
import ge.mo.lin.common.media.MediaAuditWait
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.CurrentUser
import ge.mo.lin.common.network.EditProfileRequest
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.network.PhotoAddRequest
import ge.mo.lin.common.network.UserPhotoItem
import ge.mo.lin.common.prefs.ChatThemePalette
import ge.mo.lin.common.prefs.ChatThemeUi
import ge.mo.lin.common.realtime.TimChatClient
import ge.mo.lin.common.ui.UgbSheets
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.common.widget.AcrylicBlurView
import ge.mo.lin.databinding.ActivityEditUserInfoBinding
import ge.mo.lin.ui.common.UgbDialog
import kotlinx.coroutines.launch
import java.util.Locale
import android.content.res.ColorStateList
import android.view.Gravity

/**
 * 资料编辑页：1:1 对照原版 page033 截图（负责人参考图）。
 * 头像 + 主页背景 + 形象照片（≤6 张，展示在主页关于我）+ 昵称/性别/生日等。
 */
class EditUserInfoActivity : BaseActivity<ActivityEditUserInfoBinding>() {
    private val api = NetworkModule.api
    private var profile: CurrentUser? = null
    private var photos: List<UserPhotoItem> = emptyList()

    private val pickAvatar = registerForActivityResult(
        ActivityResultContracts.PickVisualMedia(),
    ) { uri -> uri?.let { applyGalleryAvatar(it) } }

    private val pickPhoto = registerForActivityResult(
        ActivityResultContracts.PickVisualMedia(),
    ) { uri -> uri?.let { uploadProfilePhoto(it) } }

    private val pickBackground = registerForActivityResult(
        ActivityResultContracts.PickVisualMedia(),
    ) { uri -> uri?.let { applyBackground(it) } }

    override fun inflateBinding(inflater: LayoutInflater) = ActivityEditUserInfoBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        WindowCompat.getInsetsController(window, window.decorView).isAppearanceLightStatusBars = true
        window.statusBarColor = Color.TRANSPARENT
        if (android.os.Build.VERSION.SDK_INT >= android.os.Build.VERSION_CODES.Q) {
            window.isStatusBarContrastEnforced = false
        }
        // 与 MainActivity 底栏同参：固定顶栏高度 → AcrylicBlurView 拿到 EXACTLY，模糊才稳定
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { _, insets ->
            val bars = insets.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout())
            val titleH = (56 * resources.displayMetrics.density).toInt()
            val chromeH = bars.top + titleH
            binding.statusBarSpace.layoutParams = binding.statusBarSpace.layoutParams.also { it.height = bars.top }
            binding.statusBarSpace.requestLayout()
            val chromeLp = binding.editTopChrome.layoutParams
            if (chromeLp.height != chromeH) {
                chromeLp.height = chromeH
                binding.editTopChrome.layoutParams = chromeLp
            }
            binding.editScroll.updatePadding(top = chromeH)
            insets
        }
        ViewCompat.requestApplyInsets(binding.root)
        binding.editTopChromeBlur.setupWith(
            target = binding.editBlurCapture,
            overlay = AcrylicBlurView.DEFAULT_OVERLAY,
            radiusDp = 36f,
            downsample = 4f,
        )
        binding.backButton.setOnClickListener { finish() }
        binding.avatarCard.setOnClickListener { showAvatarSheet() }
        binding.backgroundCard.setOnClickListener {
            pickBackground.launch(PickVisualMediaRequest(ActivityResultContracts.PickVisualMedia.ImageOnly))
        }
        binding.photoGrid.layoutManager = GridLayoutManager(this, PHOTO_SPAN)
        binding.photoGrid.adapter = photoAdapter
        binding.rowNickname.setOnClickListener { editNickname() }
        binding.rowGender.setOnClickListener { pickGender() }
        binding.rowBirthday.setOnClickListener { pickBirthday() }
        binding.rowSignature.setOnClickListener { editSignature() }
        binding.rowVoice.setOnClickListener { pickVoice() }
        binding.rowPersonaCard.setOnClickListener { pickPersonaTags() }
        applyEditPageTheme()
        load()
    }

    override fun onResume() {
        super.onResume()
        applyEditPageTheme()
    }

    /** 资料编辑页底色 / 卡片描边 / 返回箭头跟随聊天主题（克制、不抢内容）。 */
    private fun applyEditPageTheme() {
        val theme = ChatThemePalette.current()
        val density = resources.displayMetrics.density
        binding.root.setBackgroundColor(theme.pageBg)
        binding.backButton.imageTintList = ColorStateList.valueOf(theme.onButton)
        binding.personaCardHint.setTextColor(theme.hint)
        binding.nicknameValue.setTextColor(theme.ink)
        binding.genderValue.setTextColor(theme.ink)
        binding.birthdayValue.setTextColor(theme.ink)
        binding.voiceValue.setTextColor(theme.ink)
        val content = binding.editScroll.getChildAt(0) as? ViewGroup
        if (content != null) {
            for (i in 0 until content.childCount) {
                val card = content.getChildAt(i)
                if (card !is LinearLayout) continue
                card.background = GradientDrawable().apply {
                    setColor(Color.WHITE)
                    cornerRadius = 16f * density
                    setStroke(
                        (1f * density).toInt().coerceAtLeast(1),
                        ColorUtils.setAlphaComponent(theme.border, 0xCC),
                    )
                }
            }
        }
    }

    private val photoAdapter = PhotoGridAdapter(
        onAdd = {
            if (photos.size >= PHOTO_MAX) {
                toast(getString(R.string.edit_photo_limit))
            } else {
                pickPhoto.launch(PickVisualMediaRequest(ActivityResultContracts.PickVisualMedia.ImageOnly))
            }
        },
        onPhoto = { item -> confirmDeletePhoto(item) },
    )

    // ---------- 数据 ----------

    private fun load() {
        lifecycleScope.launch {
            runCatching { api.currentUser() }
                .onSuccess { result ->
                    profile = result
                    renderProfile()
                }
                .onFailure { toast(ApiErrorMapper.message(it)) }
        }
        reloadPhotos()
    }

    private fun reloadPhotos() {
        lifecycleScope.launch {
            runCatching { api.myPhotos() }
                .onSuccess { result ->
                    photos = result.items
                    photoAdapter.submitCells(buildCells())
                    ge.mo.lin.common.media.ImageWarmup.prefetch(
                        this@EditUserInfoActivity,
                        *result.items.map { it.url }.toTypedArray(),
                    )
                }
                .onFailure { toast(ApiErrorMapper.message(it)) }
        }
    }

    private fun buildCells(): List<PhotoGridCell> {
        val cells = photos.map { PhotoGridCell.Photo(it) }
        return if (photos.size >= PHOTO_MAX) cells else listOf(PhotoGridCell.Add) + cells
    }

    private fun renderProfile() {
        val me = profile ?: return
        binding.nicknameValue.text = me.nickname
        binding.genderValue.text = when (me.gender) {
            "MALE", "男" -> getString(R.string.edit_gender_male)
            "FEMALE", "女" -> getString(R.string.edit_gender_female)
            null -> ""
            else -> me.gender
        }
        binding.birthdayValue.text = me.birthday?.takeIf { it.length >= 10 }
            ?.let { formatBirthday(it) }
            .orEmpty()
        binding.voiceValue.text = ge.mo.lin.common.util.VoiceTypes.normalize(me.voiceType)
            ?: getString(R.string.edit_voice_unset)
        val bg = MediaUrl.resolve(me.backgroundUrl)
        if (!bg.isNullOrBlank()) {
            binding.backgroundImage.load(bg) {
                placeholder(R.drawable.bg_mine_top)
                error(R.drawable.bg_mine_top)
                fallback(R.drawable.bg_mine_top)
                crossfade(true)
            }
        } else {
            binding.backgroundImage.setImageResource(R.drawable.bg_mine_top)
        }
        binding.avatarImage.load(MediaUrl.resolve(me.avatarUrl)) {
            placeholder(R.drawable.bg_edit_avatar_placeholder)
            error(R.drawable.bg_edit_avatar_placeholder)
            fallback(R.drawable.bg_edit_avatar_placeholder)
            memoryCachePolicy(CachePolicy.DISABLED)
            diskCachePolicy(CachePolicy.DISABLED)
        }
        renderPersonaChips(me.personaTags)
    }

    private fun renderPersonaChips(tags: List<String>) {
        val row = binding.personaChips
        val scroll = row.parent as? android.view.View
        row.removeAllViews()
        val display = PersonaTagCatalog.flattenDisplay(tags)
        if (display.isEmpty()) {
            binding.personaCardHint.isVisible = true
            binding.personaCardHint.text = getString(R.string.persona_picker_empty_hint)
            scroll?.isVisible = false
            row.isVisible = false
            return
        }
        binding.personaCardHint.isVisible = false
        scroll?.isVisible = true
        row.isVisible = true
        val density = resources.displayMetrics.density
        val theme = ChatThemePalette.current()
        display.take(PersonaTagCatalog.MAX_TOTAL).forEach { tag ->
            val chip = TextView(this).apply {
                text = tag
                textSize = 12f
                setTextColor(ColorUtils.blendARGB(theme.accent, Color.BLACK, 0.28f))
                includeFontPadding = false
                background = GradientDrawable().apply {
                    setColor(theme.soft)
                    cornerRadius = 14f * density
                    setStroke((1f * density).toInt(), ColorUtils.setAlphaComponent(theme.accent, 0x55))
                }
                setPadding((10 * density).toInt(), (5 * density).toInt(), (10 * density).toInt(), (5 * density).toInt())
                layoutParams = LinearLayout.LayoutParams(
                    ViewGroup.LayoutParams.WRAP_CONTENT,
                    ViewGroup.LayoutParams.WRAP_CONTENT,
                ).apply { marginEnd = (8 * density).toInt() }
            }
            row.addView(chip)
        }
    }

    /** "2000-01-01" → "2000.01.01 摩羯座" */
    private fun formatBirthday(iso: String): String {
        val parts = iso.split("-", ".", "/")
        val year = parts.getOrNull(0) ?: return iso
        val month = parts.getOrNull(1)?.toIntOrNull() ?: return iso
        val day = parts.getOrNull(2)?.toIntOrNull() ?: return iso
        return "$year.%02d.%02d %s".format(
            Locale.US,
            month,
            day,
            ge.mo.lin.common.util.Zodiac.of(month, day),
        )
    }

    // ---------- 头像：底部操作面板（推荐头像 / 从手机相册选择 / 取消） ----------

    private fun showAvatarSheet() {
        val theme = ChatThemePalette.current()
        val sheet = BottomSheetDialog(this, R.style.Theme_Ugb_BottomSheet)
        val container = themedSheetContainer(theme)
        sheetHandle(container, theme)
        sheetAction(container, getString(R.string.edit_sheet_presets), style = SheetActionStyle.Primary, theme) {
            sheet.dismiss()
            showPresetSheet()
        }
        sheetDivider(container, theme)
        sheetAction(container, getString(R.string.edit_sheet_gallery), style = SheetActionStyle.Normal, theme) {
            sheet.dismiss()
            pickAvatar.launch(PickVisualMediaRequest(ActivityResultContracts.PickVisualMedia.ImageOnly))
        }
        sheetDivider(container, theme)
        sheetAction(container, getString(R.string.edit_sheet_cancel), style = SheetActionStyle.Cancel, theme) {
            sheet.dismiss()
        }
        sheet.setContentView(container)
        sheet.show()
    }

    /** 推荐头像：平台预设头像网格，点选即换（PATCH avatarId）。 */
    private fun showPresetSheet() {
        val theme = ChatThemePalette.current()
        val sheet = BottomSheetDialog(this, R.style.Theme_Ugb_BottomSheet)
        val container = themedSheetContainer(theme)
        sheetHandle(container, theme)
        val title = TextView(this).apply {
            text = getString(R.string.edit_avatar_title)
            textSize = 16f
            setTextColor(theme.ink)
            setTypeface(typeface, android.graphics.Typeface.BOLD)
            gravity = Gravity.CENTER
            setPadding(0, dp(4), 0, dp(14))
        }
        container.addView(title)
        val grid = RecyclerView(this).apply {
            layoutManager = GridLayoutManager(context, 4)
            overScrollMode = View.OVER_SCROLL_NEVER
            // 左右等宽 padding，配合 item match_parent+gravity center → 头像组水平居中
            setPadding(dp(16), 0, dp(16), dp(8))
            clipToPadding = false
            layoutParams = LinearLayout.LayoutParams(
                LinearLayout.LayoutParams.MATCH_PARENT,
                LinearLayout.LayoutParams.WRAP_CONTENT,
            )
        }
        container.addView(grid)
        sheetAction(container, getString(R.string.edit_sheet_cancel), style = SheetActionStyle.Cancel, theme) {
            sheet.dismiss()
        }
        sheet.setContentView(container)
        lifecycleScope.launch {
            runCatching { api.avatarPresets() }
                .onSuccess { result ->
                    grid.adapter = PresetAvatarAdapter(result.items) { presetId ->
                        sheet.dismiss()
                        applyPresetAvatar(presetId)
                    }
                }
                .onFailure { toast(ApiErrorMapper.message(it)) }
        }
        sheet.show()
    }

    private fun applyPresetAvatar(presetId: String) {
        lifecycleScope.launch {
            patch(EditProfileRequest(avatarId = presetId))
        }
    }

    /** 相册选图 → 上传（kind=avatar）→ 审过 → PATCH avatarMediaId。 */
    private fun applyGalleryAvatar(uri: Uri) {
        // 先本地预览，避免「成功但看起来没变」。
        binding.avatarImage.load(uri) {
            placeholder(R.drawable.bg_edit_avatar_placeholder)
            error(R.drawable.bg_edit_avatar_placeholder)
        }
        lifecycleScope.launch {
            runCatching {
                toast("头像审核中…")
                val mediaId = uploadAndAwaitAudit(uri, "avatar")
                api.updateMe(EditProfileRequest(avatarMediaId = mediaId))
            }.onSuccess { result ->
                profile = result
                renderProfile()
                toast(getString(R.string.edit_avatar_saved))
                load()
                runCatching {
                    TimChatClient.syncSelfInfo(result.nickname, result.avatarUrl)
                }
            }.onFailure {
                tipAuditFailure(it)
                load()
            }
        }
    }

    // ---------- 主页背景 ----------

    private fun applyBackground(uri: Uri) {
        binding.backgroundImage.load(uri) {
            placeholder(R.drawable.bg_mine_top)
            error(R.drawable.bg_mine_top)
        }
        lifecycleScope.launch {
            runCatching {
                toast("背景审核中…")
                val mediaId = uploadAndAwaitAudit(uri, "background")
                api.updateMe(EditProfileRequest(backgroundMediaId = mediaId))
            }.onSuccess {
                toast(getString(R.string.edit_background_saved))
                load()
            }.onFailure {
                tipAuditFailure(it)
                load()
            }
        }
    }

    // ---------- 形象照片（主页「关于我」相册） ----------

    private fun uploadProfilePhoto(uri: Uri) {
        lifecycleScope.launch {
            runCatching {
                toast("照片审核中…")
                val mediaId = uploadAndAwaitAudit(uri, "photo")
                api.addMyPhoto(PhotoAddRequest(mediaId))
            }.onSuccess {
                toast(getString(R.string.edit_saved))
                reloadPhotos()
            }.onFailure { tipAuditFailure(it) }
        }
    }

    private fun confirmDeletePhoto(item: UserPhotoItem) {
        UgbDialog.Builder(this)
            .setMessage(R.string.edit_photo_delete_confirm)
            .setNegativeButton(R.string.common_cancel)
            .useThemeSoftButtons()
            .setPositiveButton(R.string.common_ok) {
                lifecycleScope.launch {
                    runCatching { api.deleteMyPhoto(item.id) }
                        .onSuccess { reloadPhotos() }
                        .onFailure { toast(ApiErrorMapper.message(it)) }
                }
            }
            .show()
    }

    // ---------- 各资料行 ----------

    private fun editNickname() {
        val me = profile ?: return
        UgbDialog.Builder(this)
            .setTitle(R.string.edit_nickname_dialog)
            .setInput(
                value = me.nickname,
                inputType = InputType.TYPE_CLASS_TEXT,
            )
            .setNegativeButton(R.string.common_cancel)
            .useThemeSoftButtons()
            .setPositiveButton(R.string.common_ok) { dlg ->
                val value = dlg.getInputText().trim()
                if (value.isEmpty()) {
                    toast(getString(R.string.edit_nickname_required))
                    return@setPositiveButton
                }
                if (ge.mo.lin.common.security.SensitiveWords.contains(this, value)) {
                    toast(getString(R.string.edit_sensitive_blocked))
                    return@setPositiveButton
                }
                lifecycleScope.launch { patch(EditProfileRequest(nickname = value)) }
            }
            .show()
    }

    private fun editSignature() {
        val me = profile ?: return
        UgbDialog.Builder(this)
            .setTitle(R.string.edit_signature_dialog)
            .setInput(
                value = me.bio.orEmpty(),
                inputType = InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_FLAG_MULTI_LINE,
            )
            .setNegativeButton(R.string.common_cancel)
            .useThemeSoftButtons()
            .setPositiveButton(R.string.common_ok) { dlg ->
                val value = dlg.getInputText().trim()
                if (value.isNotBlank() &&
                    ge.mo.lin.common.security.SensitiveWords.contains(this, value)
                ) {
                    toast(getString(R.string.edit_sensitive_blocked))
                    return@setPositiveButton
                }
                lifecycleScope.launch {
                    // 空签名发 null 清空（服务端 optionalNullable 最小 1）。
                    patch(EditProfileRequest(bio = value.ifBlank { null }))
                }
            }
            .show()
    }

    private fun pickGender() {
        val me = profile ?: return
        val options = arrayOf(
            getString(R.string.edit_gender_male),
            getString(R.string.edit_gender_female),
        )
        // 服务端白名单只收 中文枚举，历史 MALE/FEMALE 仅用于回显。
        val values = listOf("男", "女")
        UgbDialog.Builder(this)
            .setTitle(R.string.edit_gender_dialog)
            .setItems(options) { which ->
                lifecycleScope.launch { patch(EditProfileRequest(gender = values[which])) }
            }
            .setNegativeButton(R.string.common_cancel)
            .useThemeSoftNegative()
            .show()
    }

    private fun pickBirthday() {
        val me = profile ?: return
        UgbDatePickers.showBirthday(
            this,
            R.string.edit_birthday_dialog,
            me.birthday,
        ) { iso ->
            lifecycleScope.launch { patch(EditProfileRequest(birthday = iso)) }
        }
    }

    private fun pickVoice() {
        val me = profile ?: return
        val options = listOf(getString(R.string.edit_voice_unset)) + ge.mo.lin.common.util.VoiceTypes.ALL
        UgbDialog.Builder(this)
            .setTitle(R.string.edit_voice_dialog)
            .setItems(options.toTypedArray()) { which ->
                val value = if (which == 0) null else options[which]
                lifecycleScope.launch { patch(EditProfileRequest(voiceType = value)) }
            }
            .setNegativeButton(R.string.common_cancel)
            .useThemeSoftNegative()
            .show()
    }

    private fun pickPersonaTags() {
        val me = profile ?: return
        val sheet = UgbSheets.dialog(this)
        val density = resources.displayMetrics.density
        val sheetFill = UgbSheets.DEFAULT_SHEET_FILL
        val container = LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            // 圆角白底；导航区靠 Dialog navigationBarColor 同色，不垫假面板
            background = getDrawable(R.drawable.bg_persona_picker_page)
            setPadding(0, 0, 0, (16 * density).toInt())
        }
        // NestedScrollView：内容可双向滚动；isDraggable=false 避免上滑误关 Sheet
        val scroll = androidx.core.widget.NestedScrollView(this).apply {
            isVerticalScrollBarEnabled = false
            isHorizontalScrollBarEnabled = false
            overScrollMode = View.OVER_SCROLL_NEVER
            isNestedScrollingEnabled = true
            clipToPadding = false
            layoutParams = LinearLayout.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT,
                0,
                1f,
            )
        }
        val picker = PersonaTagPickerBinder.inflate(container)
        picker.setBackgroundColor(Color.TRANSPARENT)
        val binder = PersonaTagPickerBinder(picker, PersonaTagCatalog.parse(me.personaTags))
        scroll.addView(picker)
        container.addView(scroll)
        val confirm = TextView(this).apply {
            text = getString(R.string.persona_picker_confirm)
            gravity = android.view.Gravity.CENTER
            textSize = 16f
            setTextColor(Color.WHITE)
            setTypeface(typeface, android.graphics.Typeface.BOLD)
            background = ChatThemeUi.primaryButton(ChatThemePalette.current(), density)
            setPadding(0, (14 * density).toInt(), 0, (14 * density).toInt())
            layoutParams = LinearLayout.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT,
                ViewGroup.LayoutParams.WRAP_CONTENT,
            ).apply {
                marginStart = (20 * density).toInt()
                marginEnd = (20 * density).toInt()
                topMargin = (10 * density).toInt()
                bottomMargin = (4 * density).toInt()
            }
            setOnClickListener {
                val tags = binder.current().flatten()
                sheet.dismiss()
                lifecycleScope.launch { patch(EditProfileRequest(personaTags = tags)) }
            }
        }
        container.addView(confirm)
        // 固定高度：给确认按钮留足空间，避免半截
        val sheetH = (resources.displayMetrics.heightPixels * 0.78f).toInt()
        container.layoutParams = ViewGroup.LayoutParams(
            ViewGroup.LayoutParams.MATCH_PARENT,
            sheetH,
        )
        sheet.setContentView(container)
        UgbSheets.padContentForNavigationBar(container)
        UgbSheets.edgeToEdge(sheet, sheetFill)
        sheet.behavior.apply {
            skipCollapsed = true
            isFitToContents = true
            isDraggable = false
            isGestureInsetBottomIgnored = true
            state = com.google.android.material.bottomsheet.BottomSheetBehavior.STATE_EXPANDED
        }
        sheet.setOnShowListener {
            // Material enableEdgeToEdge 会刷回透明导航栏 → 预测返回露黑；show 后再钉同色
            UgbSheets.clearGestureReserve(sheet, sheetFill)
            sheet.findViewById<View>(com.google.android.material.R.id.design_bottom_sheet)?.apply {
                setBackgroundResource(R.drawable.bg_persona_picker_page)
                backgroundTintList = null
                layoutParams = layoutParams.apply { height = sheetH }
            }
        }
        sheet.show()
        UgbSheets.clearGestureReserve(sheet, sheetFill)
        sheet.findViewById<View>(com.google.android.material.R.id.design_bottom_sheet)?.apply {
            setBackgroundResource(R.drawable.bg_persona_picker_page)
            backgroundTintList = null
            layoutParams = layoutParams.apply { height = sheetH }
        }
    }

    // ---------- 通用 ----------

    private suspend fun patch(payload: EditProfileRequest) {
        runCatching { api.updateMe(payload) }
            .onSuccess { result ->
                profile = result
                renderProfile()
                toast(getString(R.string.edit_saved))
                if (payload.avatarId != null || payload.avatarMediaId != null) {
                    runCatching { TimChatClient.syncSelfInfo(result.nickname, result.avatarUrl) }
                }
            }
            .onFailure { toast(ApiErrorMapper.message(it)) }
    }

    private suspend fun uploadAndAwaitAudit(uri: Uri, kind: String): String =
        MediaAuditWait.uploadAndAwait(
            contentResolver = contentResolver,
            cacheDir = cacheDir,
            api = api,
            uri = uri,
            kind = kind,
            filePrefix = "edit",
            unreadableMessage = getString(R.string.edit_avatar_unreadable),
        )

    private fun tipAuditFailure(t: Throwable) = MediaAuditWait.tipFailure(this, t)

    private enum class SheetActionStyle { Primary, Normal, Cancel }

    private fun themedSheetContainer(theme: ChatThemePalette): LinearLayout =
        LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            background = GradientDrawable().apply {
                setColor(Color.WHITE)
                cornerRadii = floatArrayOf(
                    dp(20).toFloat(), dp(20).toFloat(),
                    dp(20).toFloat(), dp(20).toFloat(),
                    0f, 0f, 0f, 0f,
                )
            }
            setPadding(0, dp(8), 0, dp(28))
        }

    private fun sheetHandle(container: LinearLayout, theme: ChatThemePalette) {
        container.addView(View(this).apply {
            layoutParams = LinearLayout.LayoutParams(dp(36), dp(4)).apply {
                gravity = Gravity.CENTER_HORIZONTAL
                bottomMargin = dp(10)
            }
            background = GradientDrawable().apply {
                cornerRadius = dp(2).toFloat()
                setColor(ColorUtils.setAlphaComponent(theme.hint, 0x66))
            }
        })
    }

    private fun sheetAction(
        container: LinearLayout,
        label: String,
        style: SheetActionStyle,
        theme: ChatThemePalette,
        action: () -> Unit,
    ) {
        val item = TextView(this).apply {
            text = label
            textSize = when (style) {
                SheetActionStyle.Primary -> 16f
                else -> 15f
            }
            setTextColor(
                when (style) {
                    SheetActionStyle.Primary -> theme.onButton
                    SheetActionStyle.Cancel -> ChatThemeUi.CANCEL_INK
                    SheetActionStyle.Normal -> theme.ink
                },
            )
            paint.isFakeBoldText = style == SheetActionStyle.Primary
            gravity = Gravity.CENTER
            setPadding(dp(16), dp(16), dp(16), dp(16))
            foreground = android.graphics.drawable.RippleDrawable(
                ColorStateList.valueOf(ColorUtils.setAlphaComponent(theme.accent, 0x22)),
                null,
                GradientDrawable().apply { setColor(Color.WHITE) },
            )
            isClickable = true
            isFocusable = true
            setOnClickListener { action() }
        }
        container.addView(item)
    }

    private fun sheetDivider(container: LinearLayout, theme: ChatThemePalette) {
        container.addView(View(this).apply {
            layoutParams = LinearLayout.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT, 1,
            ).apply {
                marginStart = dp(20)
                marginEnd = dp(20)
            }
            setBackgroundColor(theme.border)
        })
    }

    private fun toast(message: String) {
        UgbTip.show(binding.root, message)
    }

    private fun dp(value: Int): Int = (value * resources.displayMetrics.density + 0.5f).toInt()

    private companion object {
        const val PHOTO_MAX = 6
        const val PHOTO_SPAN = 4
    }
}

/** 照片网格单元：Add = "+" 添加格，Photo = 已上传照片。 */
private sealed class PhotoGridCell {
    object Add : PhotoGridCell()
    data class Photo(val item: UserPhotoItem) : PhotoGridCell()
}

private class PhotoGridAdapter(
    private val onAdd: () -> Unit,
    private val onPhoto: (UserPhotoItem) -> Unit,
) : RecyclerView.Adapter<RecyclerView.ViewHolder>() {

    private val cells = mutableListOf<PhotoGridCell>()

    fun submitCells(items: List<PhotoGridCell>) {
        cells.clear()
        cells.addAll(items)
        notifyDataSetChanged()
    }

    class AddHolder(view: View) : RecyclerView.ViewHolder(view) {
        val root: View = view
    }

    class PhotoHolder(view: View) : RecyclerView.ViewHolder(view) {
        val image: ImageView = view.findViewById(R.id.photoImage)
    }

    override fun getItemViewType(position: Int) =
        if (cells[position] is PhotoGridCell.Add) 0 else 1

    override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): RecyclerView.ViewHolder {
        val layout = if (viewType == 0) R.layout.item_edit_photo_add else R.layout.item_edit_photo
        val view = LayoutInflater.from(parent.context).inflate(layout, parent, false)
        return if (viewType == 0) AddHolder(view) else PhotoHolder(view)
    }

    override fun onBindViewHolder(holder: RecyclerView.ViewHolder, position: Int) {
        when (val cell = cells[position]) {
            is PhotoGridCell.Add -> (holder as AddHolder).root.setOnClickListener { onAdd() }
            is PhotoGridCell.Photo -> {
                val photoHolder = holder as PhotoHolder
                ge.mo.lin.common.ui.FastThumbs.bind(
                    photoHolder.image,
                    cell.item.url,
                    placeholder = R.drawable.bg_mine_avatar,
                )
                photoHolder.image.setOnClickListener { onPhoto(cell.item) }
            }
        }
    }

    override fun getItemCount() = cells.size
}

/** 推荐头像网格：点选即应用。 */
private class PresetAvatarAdapter(
    private val items: List<ge.mo.lin.common.network.AvatarPresetItem>,
    private val onPick: (String) -> Unit,
) : RecyclerView.Adapter<PresetAvatarAdapter.Holder>() {

    class Holder(view: View) : RecyclerView.ViewHolder(view) {
        val avatar: ImageView = view.findViewById(R.id.presetAvatar)
    }

    override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): Holder {
        val view = LayoutInflater.from(parent.context)
            .inflate(R.layout.item_avatar_preset, parent, false)
        return Holder(view)
    }

    override fun onBindViewHolder(holder: Holder, position: Int) {
        val item = items[position]
        holder.avatar.load(item.url) {
            transformations(coil.transform.RoundedCornersTransformation(12f * holder.avatar.resources.displayMetrics.density))
            placeholder(R.drawable.bg_mine_avatar)
            error(R.drawable.bg_mine_avatar)
            fallback(R.drawable.bg_mine_avatar)
        }
        holder.avatar.clipToOutline = true
        holder.avatar.outlineProvider = object : android.view.ViewOutlineProvider() {
            override fun getOutline(view: android.view.View, outline: android.graphics.Outline) {
                val r = 12f * view.resources.displayMetrics.density
                outline.setRoundRect(0, 0, view.width, view.height, r)
            }
        }
        holder.itemView.setOnClickListener { onPick(item.id) }
    }

    override fun getItemCount() = items.size
}
