package ge.mo.lin.feature.voiceroom

import android.graphics.Color
import android.net.Uri
import android.os.Bundle
import android.view.Gravity
import android.view.LayoutInflater
import android.view.View
import android.view.ViewOutlineProvider
import android.view.WindowManager
import android.widget.FrameLayout
import android.widget.ImageView
import android.widget.LinearLayout
import android.widget.TextView
import androidx.activity.result.PickVisualMediaRequest
import androidx.activity.result.contract.ActivityResultContracts
import androidx.lifecycle.lifecycleScope
import coil.load
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.config.MediaUrl
import ge.mo.lin.common.data.PartyRoomRepository
import ge.mo.lin.common.media.MediaAuditWait
import ge.mo.lin.common.media.MediaUploadPlan
import ge.mo.lin.common.media.MediaUploader
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.network.PartyRoomSettingsRequest
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.databinding.ActivityVoiceRoomSettingsBinding
import kotlinx.coroutines.launch
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.MultipartBody
import okhttp3.RequestBody.Companion.asRequestBody
import okhttp3.RequestBody.Companion.toRequestBody
import java.io.File

/**
 * 房主房间设置：头像/壁纸/名称/公告/容量/私密。
 * 非房主由会话页拦截入口；本页仍二次校验并禁用保存。
 */
class VoiceRoomSettingsActivity : BaseActivity<ActivityVoiceRoomSettingsBinding>() {
    override val fitsSystemWindowInsets = false
    private val repository = PartyRoomRepository()
    private val api get() = NetworkModule.api
    private var roomId = ""
    private var baseRevision = 0
    private var saving = false
    private var loaded = false
    private var isOwner = false

    private var selectedCoverPath: String? = null
    private var selectedWallpaperPath: String? = null
    private var customCoverPath: String? = null
    private var customWallpaperPath: String? = null
    private var uploadingCover = false
    private var uploadingWallpaper = false

    private data class MediaSlot(val view: View, val pathProvider: () -> String?)
    private val coverSlots = mutableListOf<MediaSlot>()
    private val wallpaperSlots = mutableListOf<MediaSlot>()
    private lateinit var customCoverImage: ImageView
    private lateinit var customCoverHint: TextView
    private lateinit var customWallpaperImage: ImageView
    private lateinit var customWallpaperHint: TextView

    private val pickCover = registerForActivityResult(ActivityResultContracts.PickVisualMedia()) { uri ->
        if (uri != null) uploadCustomMedia(uri, cover = true)
    }
    private val pickWallpaper = registerForActivityResult(ActivityResultContracts.PickVisualMedia()) { uri ->
        if (uri != null) uploadCustomMedia(uri, cover = false)
    }

    override fun inflateBinding(inflater: LayoutInflater) = ActivityVoiceRoomSettingsBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        androidx.core.view.ViewCompat.setOnApplyWindowInsetsListener(binding.root) { _, insets ->
            val bars = insets.getInsets(
                androidx.core.view.WindowInsetsCompat.Type.systemBars() or
                    androidx.core.view.WindowInsetsCompat.Type.displayCutout(),
            )
            binding.statusBarSpace.layoutParams = binding.statusBarSpace.layoutParams.also { it.height = bars.top }
            binding.statusBarSpace.requestLayout()
            insets
        }
        androidx.core.view.ViewCompat.requestApplyInsets(binding.root)
        binding.backButton.setOnClickListener { finish() }
        binding.saveButton.setOnClickListener { onSaveClicked() }
        binding.privateSwitch.setOnCheckedChangeListener { _, checked ->
            binding.passwordInputLayout.visibility = if (checked) View.VISIBLE else View.GONE
            if (checked) window.addFlags(WindowManager.LayoutParams.FLAG_SECURE)
            else window.clearFlags(WindowManager.LayoutParams.FLAG_SECURE)
        }
        binding.passwordInput.isSaveEnabled = false
        if (android.os.Build.VERSION.SDK_INT >= android.os.Build.VERSION_CODES.O) {
            binding.passwordInput.importantForAutofill = View.IMPORTANT_FOR_AUTOFILL_NO
        }
        roomId = intent.getStringExtra(EXTRA_ROOM_ID).orEmpty()
        bindMediaPickers()
        loadRoom()
    }

    private fun bindMediaPickers() {
        bindPickerRow(
            row = binding.coverPickerRow,
            slots = coverSlots,
            uploadDesc = getString(R.string.voice_room_cover_upload),
            onCustomClick = {
                val path = customCoverPath
                if (path.isNullOrBlank() || selectedCoverPath == path) {
                    pickCover.launch(PickVisualMediaRequest(ActivityResultContracts.PickVisualMedia.ImageOnly))
                } else {
                    selectCover(path)
                }
            },
            onCustomLong = {
                pickCover.launch(PickVisualMediaRequest(ActivityResultContracts.PickVisualMedia.ImageOnly))
            },
            onPreset = ::selectCover,
            customPath = { customCoverPath },
            bindCustomViews = { image, hint ->
                customCoverImage = image
                customCoverHint = hint
            },
        )
        bindPickerRow(
            row = binding.wallpaperPickerRow,
            slots = wallpaperSlots,
            uploadDesc = getString(R.string.voice_settings_wallpaper_upload),
            onCustomClick = {
                val path = customWallpaperPath
                if (path.isNullOrBlank() || selectedWallpaperPath == path) {
                    pickWallpaper.launch(PickVisualMediaRequest(ActivityResultContracts.PickVisualMedia.ImageOnly))
                } else {
                    selectWallpaper(path)
                }
            },
            onCustomLong = {
                pickWallpaper.launch(PickVisualMediaRequest(ActivityResultContracts.PickVisualMedia.ImageOnly))
            },
            onPreset = ::selectWallpaper,
            customPath = { customWallpaperPath },
            bindCustomViews = { image, hint ->
                customWallpaperImage = image
                customWallpaperHint = hint
            },
        )
    }

    private fun bindPickerRow(
        row: LinearLayout,
        slots: MutableList<MediaSlot>,
        uploadDesc: String,
        onCustomClick: () -> Unit,
        onCustomLong: () -> Unit,
        onPreset: (String) -> Unit,
        customPath: () -> String?,
        bindCustomViews: (ImageView, TextView) -> Unit,
    ) {
        row.removeAllViews()
        slots.clear()
        val density = resources.displayMetrics.density
        val size = (72 * density).toInt()
        val gap = (10 * density).toInt()
        val radius = 12f * density
        val roundOutline = object : ViewOutlineProvider() {
            override fun getOutline(view: View, outline: android.graphics.Outline) {
                outline.setRoundRect(0, 0, view.width, view.height, radius)
            }
        }
        val customSlot = FrameLayout(this).apply {
            layoutParams = LinearLayout.LayoutParams(size, size).apply { marginEnd = gap }
            clipToOutline = true
            outlineProvider = roundOutline
            setBackgroundResource(R.drawable.bg_room_cover_add)
            contentDescription = uploadDesc
            setOnClickListener { if (isOwner) onCustomClick() }
            setOnLongClickListener {
                if (isOwner) onCustomLong()
                true
            }
        }
        val customImage = ImageView(this).apply {
            layoutParams = FrameLayout.LayoutParams(
                FrameLayout.LayoutParams.MATCH_PARENT,
                FrameLayout.LayoutParams.MATCH_PARENT,
            )
            scaleType = ImageView.ScaleType.CENTER_CROP
            visibility = View.GONE
        }
        val customHint = TextView(this).apply {
            layoutParams = FrameLayout.LayoutParams(
                FrameLayout.LayoutParams.MATCH_PARENT,
                FrameLayout.LayoutParams.MATCH_PARENT,
            )
            gravity = Gravity.CENTER
            text = "+"
            setTextColor(0xB3FFFFFF.toInt())
            textSize = 28f
            includeFontPadding = false
        }
        bindCustomViews(customImage, customHint)
        customSlot.addView(customImage)
        customSlot.addView(customHint)
        row.addView(customSlot)
        slots.add(MediaSlot(customSlot, customPath))

        PartyRoomCovers.relativePaths.forEach { file ->
            val path = PartyRoomCovers.apiPath(file)
            val iv = ImageView(this).apply {
                layoutParams = LinearLayout.LayoutParams(size, size).apply { marginEnd = gap }
                scaleType = ImageView.ScaleType.CENTER_CROP
                clipToOutline = true
                outlineProvider = roundOutline
                setOnClickListener { if (isOwner) onPreset(path) }
            }
            iv.load(MediaUrl.resolve(path)) {
                crossfade(true)
                placeholder(R.drawable.bg_voice_room_cover)
                error(R.drawable.bg_voice_room_cover)
            }
            row.addView(iv)
            slots.add(MediaSlot(iv) { path })
        }
    }

    private fun selectCover(path: String) {
        selectedCoverPath = path
        refreshSelection(coverSlots, selectedCoverPath)
    }

    private fun selectWallpaper(path: String) {
        selectedWallpaperPath = path
        refreshSelection(wallpaperSlots, selectedWallpaperPath)
    }

    private fun refreshSelection(slots: List<MediaSlot>, selected: String?) {
        slots.forEach { slot ->
            val path = slot.pathProvider()
            val isSelected = !path.isNullOrBlank() && path == selected
            slot.view.alpha = when {
                path.isNullOrBlank() -> 1f
                isSelected -> 1f
                else -> 0.55f
            }
        }
    }

    private fun uploadCustomMedia(uri: Uri, cover: Boolean) {
        if (cover && uploadingCover) return
        if (!cover && uploadingWallpaper) return
        if (cover) uploadingCover = true else uploadingWallpaper = true
        UgbTip.show(
            binding.root,
            if (cover) R.string.voice_room_cover_uploading else R.string.voice_settings_wallpaper_uploading,
        )
        val image = if (cover) customCoverImage else customWallpaperImage
        val hint = if (cover) customCoverHint else customWallpaperHint
        image.load(uri) { crossfade(true) }
        image.visibility = View.VISIBLE
        hint.visibility = View.GONE
        lifecycleScope.launch {
            runCatching {
                // #34 + #56：封面/壁纸同样走统一上传管线，并先等审核结论。
                val uploaded = MediaUploader.upload(
                    contentResolver,
                    cacheDir,
                    uri,
                    MediaUploadPlan.ROOM_COVER,
                    api,
                )
                val raw = when {
                    uploaded.auditStatus.equals("PASS", true) -> uploaded.url
                    uploaded.auditStatus.equals("BLOCK", true) ->
                        error(MediaAuditWait.blockMessage("background", uploaded.auditReason))
                    else -> {
                        val audited = MediaAuditWait.await(api, uploaded.id)
                        when (audited.status) {
                            "PASS" -> audited.url
                            "BLOCK" -> error(MediaAuditWait.blockMessage("background", audited.reason))
                            else -> error("素材审核较慢，请稍后再试")
                        }
                    }
                }
                ge.mo.lin.common.config.MediaUrl.resolve(raw) ?: raw.takeIf { it.isNotBlank() } ?: error("empty media url")
            }.onSuccess { url ->            }.onSuccess { url ->
                if (cover) {
                    uploadingCover = false
                    customCoverPath = url
                    customCoverImage.setBackgroundColor(Color.TRANSPARENT)
                    selectCover(url)
                    UgbTip.show(binding.root, R.string.voice_room_cover_upload_ok)
                } else {
                    uploadingWallpaper = false
                    customWallpaperPath = url
                    customWallpaperImage.setBackgroundColor(Color.TRANSPARENT)
                    selectWallpaper(url)
                    UgbTip.show(binding.root, R.string.voice_settings_wallpaper_upload_ok)
                }
            }.onFailure { throwable ->
                if (cover) {
                    uploadingCover = false
                    if (customCoverPath.isNullOrBlank()) {
                        customCoverImage.setImageDrawable(null)
                        customCoverImage.visibility = View.GONE
                        customCoverHint.visibility = View.VISIBLE
                    }
                } else {
                    uploadingWallpaper = false
                    if (customWallpaperPath.isNullOrBlank()) {
                        customWallpaperImage.setImageDrawable(null)
                        customWallpaperImage.visibility = View.GONE
                        customWallpaperHint.visibility = View.VISIBLE
                    }
                }
                UgbTip.show(binding.root, ApiErrorMapper.message(throwable), UgbTip.LENGTH_LONG)
            }
        }
    }

    private fun loadRoom() {
        lifecycleScope.launch {
            runCatching { repository.roomDetail(roomId) }
                .onSuccess { room ->
                    loaded = true
                    baseRevision = room.revision
                    binding.roomTitle.text = getString(R.string.voice_room_id, roomId)
                    binding.titleInput.setText(room.title)
                    binding.announcementInput.setText(room.announcement.orEmpty())
                    binding.capacityInput.setText(room.capacity.toString())
                    binding.privateSwitch.isChecked = room.visibility == "PRIVATE"
                    isOwner = room.ownerUserId == NetworkModule.sessions.userId
                    binding.saveButton.isEnabled = isOwner
                    binding.saveButton.alpha = if (isOwner) 1f else 0.45f
                    setFieldsEnabled(isOwner)
                    val cover = room.coverUrl?.takeIf { it.isNotBlank() }
                    if (!cover.isNullOrBlank()) {
                        if (PartyRoomCovers.relativePaths.none { PartyRoomCovers.apiPath(it) == cover }) {
                            customCoverPath = cover
                            customCoverImage.load(MediaUrl.resolve(cover)) { crossfade(true) }
                            customCoverImage.visibility = View.VISIBLE
                            customCoverHint.visibility = View.GONE
                        }
                        selectCover(cover)
                    } else {
                        PartyRoomCovers.relativePaths.firstOrNull()?.let { selectCover(PartyRoomCovers.apiPath(it)) }
                    }
                    val wall = room.wallpaperUrl?.takeIf { it.isNotBlank() } ?: cover
                    if (!wall.isNullOrBlank()) {
                        if (PartyRoomCovers.relativePaths.none { PartyRoomCovers.apiPath(it) == wall }) {
                            customWallpaperPath = wall
                            customWallpaperImage.load(MediaUrl.resolve(wall)) { crossfade(true) }
                            customWallpaperImage.visibility = View.VISIBLE
                            customWallpaperHint.visibility = View.GONE
                        }
                        selectWallpaper(wall)
                    } else {
                        PartyRoomCovers.relativePaths.firstOrNull()?.let { selectWallpaper(PartyRoomCovers.apiPath(it)) }
                    }
                    if (!isOwner) {
                        UgbTip.show(binding.root, R.string.voice_settings_not_owner, UgbTip.LENGTH_LONG)
                        finish()
                    }
                }
                .onFailure { throwable ->
                    UgbTip.show(binding.root, ApiErrorMapper.message(throwable), UgbTip.LENGTH_LONG)
                }
        }
    }

    private fun setFieldsEnabled(enabled: Boolean) {
        binding.titleInput.isEnabled = enabled
        binding.announcementInput.isEnabled = enabled
        binding.capacityInput.isEnabled = enabled
        binding.privateSwitch.isEnabled = enabled
        binding.passwordInput.isEnabled = enabled
    }

    private fun onSaveClicked() {
        if (saving || !loaded || !isOwner) return
        val title = binding.titleInput.text?.toString()?.trim().orEmpty()
        val capacity = binding.capacityInput.text?.toString()?.trim()?.toIntOrNull()
        val cover = selectedCoverPath?.trim().orEmpty()
        val wallpaper = selectedWallpaperPath?.trim().orEmpty()
        if (title.isEmpty()) {
            UgbTip.show(binding.root, R.string.voice_create_title_required)
            return
        }
        if (cover.isEmpty()) {
            UgbTip.show(binding.root, R.string.voice_settings_cover_required)
            return
        }
        if (capacity == null) {
            UgbTip.show(binding.root, R.string.voice_settings_capacity_invalid)
            return
        }
        val privateNow = binding.privateSwitch.isChecked
        val typedPassword = binding.passwordInput.text?.toString()?.trim().orEmpty()
        val password: String? = when {
            !privateNow -> null
            typedPassword.isNotBlank() -> typedPassword
            else -> null
        }
        saving = true
        lifecycleScope.launch {
            runCatching {
                repository.updateSettings(
                    roomId,
                    PartyRoomSettingsRequest(
                        baseRevision = baseRevision,
                        title = title,
                        announcement = binding.announcementInput.text?.toString()?.trim()?.ifBlank { null },
                        visibility = if (privateNow) "PRIVATE" else "PUBLIC",
                        password = password,
                        capacity = capacity,
                        coverUrl = cover,
                        wallpaperUrl = wallpaper.ifBlank { cover },
                    ),
                )
            }.onSuccess {
                UgbTip.show(binding.root, R.string.voice_settings_saved)
                finish()
            }.onFailure { throwable ->
                saving = false
                UgbTip.show(binding.root, ApiErrorMapper.message(throwable), UgbTip.LENGTH_LONG)
            }
        }
    }

    companion object {
        const val EXTRA_ROOM_ID = "room_id"
    }
}
