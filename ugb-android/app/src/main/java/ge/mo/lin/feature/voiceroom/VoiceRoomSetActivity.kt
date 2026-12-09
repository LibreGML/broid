package ge.mo.lin.feature.voiceroom

import ge.mo.lin.common.util.runCatchingCancellable
import android.content.Intent
import android.graphics.Color
import android.net.Uri
import android.os.Bundle
import android.text.InputType
import android.view.Gravity
import android.view.LayoutInflater
import android.view.View
import android.view.ViewOutlineProvider
import android.view.WindowManager
import android.widget.FrameLayout
import android.widget.ImageView
import android.widget.TextView
import androidx.activity.result.PickVisualMediaRequest
import androidx.activity.result.contract.ActivityResultContracts
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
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
import ge.mo.lin.common.network.PartyCreateRequest
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.databinding.ActivityVoiceRoomSetBinding
import ge.mo.lin.ui.common.UgbDialog
import kotlinx.coroutines.launch
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.MultipartBody
import okhttp3.RequestBody.Companion.asRequestBody
import okhttp3.RequestBody.Companion.toRequestBody
import java.io.File

/**
 * 建房表单：提交走 ugb-server 建房事务（POST /api/party/rooms），成功后直接
 * 进入房间会话页。可选手动封面 / 自定义上传；未选则服务端按分类随机封面池。
 */
class VoiceRoomSetActivity : BaseActivity<ActivityVoiceRoomSetBinding>() {
    override val fitsSystemWindowInsets = false
    private val repository = PartyRoomRepository()
    private val api = NetworkModule.api
    private val categoryLabels = mutableListOf<String>()
    private val categoryIds = mutableListOf<String>()
    private var creating = false
    private var uploadingCover = false
    private var selectedCoverPath: String? = null
    private var customCoverPath: String? = null
    private val coverSlots = mutableListOf<CoverSlot>()
    private lateinit var customCoverImage: ImageView
    private lateinit var customCoverHint: TextView

    private val pickCover = registerForActivityResult(
        ActivityResultContracts.PickVisualMedia(),
    ) { uri ->
        if (uri != null) uploadCustomCover(uri)
    }

    private data class CoverSlot(val view: View, val pathProvider: () -> String?)

    override fun inflateBinding(inflater: LayoutInflater) = ActivityVoiceRoomSetBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        androidx.core.view.WindowCompat.getInsetsController(window, window.decorView)
            .isAppearanceLightStatusBars = false
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { _, insets ->
            val bars = insets.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout())
            binding.statusBarSpace.layoutParams = binding.statusBarSpace.layoutParams.also { it.height = bars.top }
            binding.statusBarSpace.requestLayout()
            insets
        }
        ViewCompat.requestApplyInsets(binding.root)
        binding.root.visibility = View.INVISIBLE
        binding.backButton.setOnClickListener { finish() }
        binding.createButton.setOnClickListener { onCreateClicked() }
        binding.categoryInput.setOnClickListener { showCategoryPicker() }
        VoiceRoomCreateGate.checkOrFinish(this) {
            binding.root.visibility = View.VISIBLE
            // 房间名只由用户输入：不再提供预设名称，也不再自动填入任何默认标题。
            bindCoverPicker()
            binding.roomTypeRow.visibility = View.GONE
            loadCategories()
        }
    }



    private fun bindCoverPicker() {
        binding.coverPickerRow.removeAllViews()
        coverSlots.clear()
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
            layoutParams = android.widget.LinearLayout.LayoutParams(size, size).apply { marginEnd = gap }
            clipToOutline = true
            outlineProvider = roundOutline
            setBackgroundResource(R.drawable.bg_room_cover_add)
            contentDescription = getString(R.string.voice_room_cover_upload)
            setOnClickListener {
                val path = customCoverPath
                if (path.isNullOrBlank()) {
                    pickCover.launch(PickVisualMediaRequest(ActivityResultContracts.PickVisualMedia.ImageOnly))
                } else if (selectedCoverPath == path) {
                    pickCover.launch(PickVisualMediaRequest(ActivityResultContracts.PickVisualMedia.ImageOnly))
                } else {
                    selectCover(path)
                }
            }
            setOnLongClickListener {
                pickCover.launch(PickVisualMediaRequest(ActivityResultContracts.PickVisualMedia.ImageOnly))
                true
            }
        }
        customCoverImage = ImageView(this).apply {
            layoutParams = FrameLayout.LayoutParams(
                FrameLayout.LayoutParams.MATCH_PARENT,
                FrameLayout.LayoutParams.MATCH_PARENT,
            )
            scaleType = ImageView.ScaleType.CENTER_CROP
            visibility = View.GONE
        }
        customCoverHint = TextView(this).apply {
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
        customSlot.addView(customCoverImage)
        customSlot.addView(customCoverHint)
        binding.coverPickerRow.addView(customSlot)
        coverSlots.add(CoverSlot(customSlot) { customCoverPath })

        PartyRoomCovers.relativePaths.forEach { file ->
            val path = PartyRoomCovers.apiPath(file)
            val iv = ImageView(this).apply {
                layoutParams = android.widget.LinearLayout.LayoutParams(size, size).apply {
                    marginEnd = gap
                }
                scaleType = ImageView.ScaleType.CENTER_CROP
                contentDescription = getString(R.string.voice_room_cover)
                clipToOutline = true
                outlineProvider = roundOutline
                setOnClickListener { selectCover(path) }
            }
            iv.load(MediaUrl.resolve(path)) {
                crossfade(true)
                placeholder(R.drawable.bg_voice_room_cover)
                error(R.drawable.bg_voice_room_cover)
            }
            binding.coverPickerRow.addView(iv)
            coverSlots.add(CoverSlot(iv) { path })
        }
        val firstPreset = PartyRoomCovers.relativePaths.firstOrNull()?.let(PartyRoomCovers::apiPath)
        if (firstPreset != null) selectCover(firstPreset) else refreshCoverSelection()
    }

    private fun selectCover(path: String) {
        selectedCoverPath = path
        refreshCoverSelection()
    }

    private fun refreshCoverSelection() {
        val selected = selectedCoverPath
        coverSlots.forEach { slot ->
            val path = slot.pathProvider()
            val isSelected = !path.isNullOrBlank() && path == selected
            slot.view.alpha = when {
                path.isNullOrBlank() -> 1f
                isSelected -> 1f
                else -> 0.55f
            }
        }
    }

    private fun uploadCustomCover(uri: Uri) {
        if (uploadingCover) return
        uploadingCover = true
        UgbTip.show(binding.root, R.string.voice_room_cover_uploading)
        customCoverImage.load(uri) {
            crossfade(true)
        }
        customCoverImage.visibility = View.VISIBLE
        customCoverHint.visibility = View.GONE
        lifecycleScope.launch {
            runCatching {
                // #34 + #56：房间封面走统一上传管线，并在建房前先等审核结论，
                // 否则封面可能在 AUDITING 状态被带进创建请求。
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
                        error(MediaAuditWait.blockMessage("room_cover", uploaded.auditReason))
                    else -> {
                        val audited = MediaAuditWait.await(api, uploaded.id)
                        when (audited.status) {
                            "PASS" -> audited.url
                            "BLOCK" -> error(MediaAuditWait.blockMessage("room_cover", audited.reason))
                            else -> error("封面审核较慢，请稍后再试")
                        }
                    }
                }
                ge.mo.lin.common.config.MediaUrl.resolve(raw) ?: raw.takeIf { it.isNotBlank() } ?: error("empty cover url")
            }.onSuccess { url ->            }.onSuccess { url ->
                uploadingCover = false
                customCoverPath = url
                customCoverImage.setBackgroundColor(Color.TRANSPARENT)
                selectCover(url)
                UgbTip.show(binding.root, R.string.voice_room_cover_upload_ok)
            }.onFailure { throwable ->
                uploadingCover = false
                if (customCoverPath.isNullOrBlank()) {
                    customCoverImage.setImageDrawable(null)
                    customCoverImage.visibility = View.GONE
                    customCoverHint.visibility = View.VISIBLE
                }
                UgbTip.show(binding.root, ApiErrorMapper.message(throwable), UgbTip.LENGTH_LONG)
            }
        }
    }

    private fun loadCategories() {
        lifecycleScope.launch {
            runCatching { repository.categories() }
                .onSuccess { list ->
                    categoryLabels.clear()
                    categoryIds.clear()
                    PartyRoomCategories.filterHomeTabs(list.items).forEach {
                        categoryLabels.add(it.label)
                        categoryIds.add(it.id)
                    }
                    if (categoryLabels.isNotEmpty()) {
                        binding.categoryInput.setText(categoryLabels.first())
                    }
                }
                .onFailure { throwable ->
                    UgbTip.show(binding.root, ApiErrorMapper.message(throwable), UgbTip.LENGTH_LONG)
                }
        }
    }

    private fun showCategoryPicker() {
        if (categoryLabels.isEmpty()) return
        UgbDialog.Builder(this)
            .setTitle(R.string.voice_room_category)
            .setItems(categoryLabels.toTypedArray()) { which ->
                binding.categoryInput.setText(categoryLabels[which])
            }
            .show()
    }

    private fun selectedCategoryId(): String? {
        val label = binding.categoryInput.text?.toString()?.trim().orEmpty()
        val index = categoryLabels.indexOf(label)
        return categoryIds.getOrNull(index)
    }

    private fun onCreateClicked() {
        if (creating) return
        val title = binding.titleInput.text?.toString()?.trim().orEmpty()
        val categoryId = selectedCategoryId()
        val announcement = binding.announcementInput.text?.toString()?.trim().orEmpty()
        if (title.isEmpty()) {
            UgbTip.show(binding.root, R.string.voice_create_title_required)
            return
        }
        if (categoryId == null) {
            UgbTip.show(binding.root, R.string.voice_create_category_required)
            return
        }
        if (binding.privateSwitch.isChecked) {
            askPrivatePassword { password -> create(title, categoryId, announcement, password) }
        } else {
            create(title, categoryId, announcement, null)
        }
    }

    private fun askPrivatePassword(onPassword: (String) -> Unit) {
        val prompt = UgbDialog.Builder(this)
            .setTitle(R.string.voice_create_private_password)
            .setInput(
                hint = getString(R.string.voice_create_password_hint),
                inputType = InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_VARIATION_PASSWORD,
            )
            .setNegativeButton(R.string.back)
            .setPositiveButton(R.string.voice_create_confirm) { dlg ->
                dlg.getInputText().takeIf { it.isNotBlank() }?.let(onPassword)
            }
            .create()
        val dialog = prompt.asDialog()
        dialog.window?.addFlags(WindowManager.LayoutParams.FLAG_SECURE)
        val input = dialog.findViewById<android.widget.EditText>(R.id.dialogInput)
        input?.isSaveEnabled = false
        if (android.os.Build.VERSION.SDK_INT >= android.os.Build.VERSION_CODES.O) {
            input?.importantForAutofill = View.IMPORTANT_FOR_AUTOFILL_NO
        }
        dialog.setOnDismissListener { input?.text?.clear() }
        prompt.show()
    }

    private fun create(title: String, categoryId: String, announcement: String, password: String?) {
        creating = true
        lifecycleScope.launch {
            runCatchingCancellable {
                repository.createRoom(
                    PartyCreateRequest(
                        title = title,
                        category = categoryId,
                        coverUrl = selectedCoverPath,
                        announcement = announcement.ifBlank { null },
                        visibility = if (binding.privateSwitch.isChecked) "PRIVATE" else "PUBLIC",
                        password = password,
                    )
                )
            }.onSuccess { room ->
                startActivity(
                    Intent(this@VoiceRoomSetActivity, VoiceRoomSessionActivity::class.java)
                        .putExtra(VoiceRoomSessionActivity.EXTRA_ROOM_ID, room.id)
                        .putExtra(VoiceRoomSessionActivity.EXTRA_ROOM_TITLE, room.title)
                        .putExtra(VoiceRoomSessionActivity.EXTRA_ROOM_COVER, room.coverUrl)
                )
                finish()
            }.onFailure { throwable ->
                creating = false
                UgbTip.show(binding.root, ApiErrorMapper.message(throwable), UgbTip.LENGTH_LONG)
            }
        }
    }
}
