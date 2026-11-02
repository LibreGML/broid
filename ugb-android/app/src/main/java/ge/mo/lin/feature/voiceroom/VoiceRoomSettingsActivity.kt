package ge.mo.lin.feature.voiceroom

import android.os.Bundle
import android.view.LayoutInflater
import android.view.View
import android.view.WindowManager
import androidx.lifecycle.lifecycleScope
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.data.PartyRoomRepository
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.network.PartyRoomSettingsRequest
import ge.mo.lin.databinding.ActivityVoiceRoomSettingsBinding
import kotlinx.coroutines.launch
import ge.mo.lin.common.ui.UgbTip

/**
 * 房间设置（房主）：加载房间详情回显，保存走 PATCH（baseRevision 乐观锁）。
 * 密码语义：切私密且留空 = 沿用原密码（从未设过时服务端 400 提示）；
 * 切公开 = 服务端清密码。非房主时服务端 403，本页禁用保存。
 */
class VoiceRoomSettingsActivity : BaseActivity<ActivityVoiceRoomSettingsBinding>() {
    override val fitsSystemWindowInsets = false
    private val repository = PartyRoomRepository()
    private var roomId = ""
    private var baseRevision = 0
    private var saving = false
    private var loaded = false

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
        loadRoom()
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
                    val mine = room.ownerUserId == NetworkModule.sessions.userId
                    binding.saveButton.isEnabled = mine
                    binding.saveButton.alpha = if (mine) 1f else 0.45f
                    if (!mine) {
                        UgbTip.show(binding.root, R.string.voice_settings_not_owner, UgbTip.LENGTH_LONG)
                    }
                }
                .onFailure { throwable ->
                    UgbTip.show(binding.root, ApiErrorMapper.message(throwable), UgbTip.LENGTH_LONG)
                }
        }
    }

    private fun onSaveClicked() {
        if (saving || !loaded) return
        val title = binding.titleInput.text?.toString()?.trim().orEmpty()
        val capacity = binding.capacityInput.text?.toString()?.trim()?.toIntOrNull()
        if (title.isEmpty()) {
            UgbTip.show(binding.root, R.string.voice_create_title_required)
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
                    )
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
