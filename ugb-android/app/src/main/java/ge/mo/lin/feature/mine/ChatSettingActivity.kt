package ge.mo.lin.feature.mine

import ge.mo.lin.common.util.runCatchingCancellable
import android.os.Bundle
import android.view.LayoutInflater
import android.view.View
import android.widget.TextView
import androidx.activity.result.PickVisualMediaRequest
import androidx.activity.result.contract.ActivityResultContracts
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.updatePadding
import androidx.lifecycle.lifecycleScope
import coil.load
import coil.transform.CircleCropTransformation
import com.google.android.material.bottomsheet.BottomSheetDialog
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.config.MediaUrl
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.prefs.ChatBackgroundStore
import ge.mo.lin.common.prefs.ChatPrefs
import ge.mo.lin.common.realtime.TimCallClient
import ge.mo.lin.common.realtime.TimChatClient
import ge.mo.lin.common.ui.UgbSheets
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.databinding.ActivityChatSettingBinding
import ge.mo.lin.ui.common.UgbDialog
import kotlinx.coroutines.launch

/** 单聊右上角更多 → 聊天设置（背景 / 通话 / 免打扰 / 清空 / 拉黑 / 举报）。 */
class ChatSettingActivity : BaseActivity<ActivityChatSettingBinding>() {
    override fun inflateBinding(inflater: LayoutInflater) = ActivityChatSettingBinding.inflate(inflater)

    private val api = NetworkModule.api
    private var peerImUserId: String = ""
    private var peerId: String = ""
    private var conversationId: String = ""
    private var blockedByMe = false
    private var blockActionBusy = false
    private var backgroundSheet: BottomSheetDialog? = null

    private val pickChatBackground = registerForActivityResult(
        ActivityResultContracts.PickVisualMedia(),
    ) { uri ->
        if (uri == null) return@registerForActivityResult
        if (conversationId.isBlank()) {
            UgbTip.show(this, R.string.chat_call_peer_missing)
            return@registerForActivityResult
        }
        lifecycleScope.launch {
            if (!ge.mo.lin.common.ui.VipGate.requireActive(
                    this@ChatSettingActivity,
                    R.string.vip_gate_chat_bg,
                )
            ) {
                return@launch
            }
            val ok = ChatBackgroundStore.setFromUri(this@ChatSettingActivity, conversationId, uri)
            if (ok) {
                UgbTip.success(this@ChatSettingActivity, getString(R.string.chat_setting_background_saved))
                setResult(RESULT_OK)
            } else {
                UgbTip.error(this@ChatSettingActivity, getString(R.string.chat_setting_background_failed))
            }
        }
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { v, insets ->
            val bars = insets.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout())
            binding.statusBarSpace.layoutParams = binding.statusBarSpace.layoutParams.also { it.height = bars.top }
            binding.statusBarSpace.requestLayout()
            v.updatePadding(bottom = bars.bottom)
            insets
        }
        ViewCompat.requestApplyInsets(binding.root)
        binding.backButton.setOnClickListener { finish() }
        val peerName = intent.getStringExtra(EXTRA_PEER_NAME).orEmpty()
            .ifBlank { getString(R.string.chat_title) }
        peerId = intent.getStringExtra(EXTRA_PEER_ID).orEmpty()
        peerImUserId = intent.getStringExtra(EXTRA_PEER_IM_USER_ID).orEmpty()
        conversationId = intent.getStringExtra(EXTRA_CONVERSATION_ID).orEmpty()
        val peerAvatar = intent.getStringExtra(EXTRA_PEER_AVATAR).orEmpty()
        val convType = intent.getStringExtra(EXTRA_CONV_TYPE).orEmpty()
        binding.peerName.text = peerName
        if (convType.equals("FAMILY", ignoreCase = true)) {
            UgbTip.show(binding.root, "圈子功能已下线")
            finish()
            return
        }
        binding.peerIdText.text = when {
            peerId.isNotBlank() -> getString(R.string.chat_setting_id_fmt, peerId)
            else -> getString(R.string.chat_setting_id_fmt, "—")
        }
        if (peerId.isNotBlank()) {
            lifecycleScope.launch {
                runCatching { api.userProfile(peerId) }.onSuccess { profile ->
                    if (profile.nickname.isNotBlank()) binding.peerName.text = profile.nickname
                    val displayId = profile.publicId?.takeIf { it.isNotBlank() }
                        ?: profile.id.takeIf { it.isNotBlank() }
                        ?: peerId
                    binding.peerIdText.text = getString(R.string.chat_setting_id_fmt, displayId)
                    val av = profile.avatarUrl.orEmpty()
                    if (av.isNotBlank()) {
                        binding.peerAvatar.load(MediaUrl.resolve(av)) {
                            crossfade(true)
                            transformations(CircleCropTransformation())
                            placeholder(R.drawable.ugb_peer_qingning_avatar)
                            error(R.drawable.ugb_peer_qingning_avatar)
                        }
                    }
                }
            }
        }
        val remote = MediaUrl.resolve(peerAvatar)
        if (!remote.isNullOrBlank()) {
            binding.peerAvatar.load(remote) {
                crossfade(true)
                transformations(CircleCropTransformation())
                placeholder(R.drawable.ugb_peer_qingning_avatar)
                error(R.drawable.ugb_peer_qingning_avatar)
            }
        } else {
            binding.peerAvatar.load(R.drawable.ugb_peer_qingning_avatar) {
                transformations(CircleCropTransformation())
            }
        }
        binding.peerHeader.setOnClickListener {
            if (peerId.isNotBlank()) {
                UserProfileActivity.start(this, peerId)
            }
        }
        bindFriendsSinceRow()
        binding.rowVoiceCall.setOnClickListener { requestTimCall(TimCallClient.Media.Audio) }
        binding.rowVideoCall.setOnClickListener { requestTimCall(TimCallClient.Media.Video) }
        // 回读持久化状态；先赋值再挂监听，避免初始化时误弹提示。
        binding.switchDisturb.isChecked = ChatPrefs.doNotDisturb
        binding.switchDisturb.setOnCheckedChangeListener { _, checked ->
            ChatPrefs.doNotDisturb = checked
            UgbTip.show(this, if (checked) R.string.chat_disturb_on else R.string.chat_disturb_off)
        }
        binding.rowBackground.setOnClickListener { showBackgroundSheet() }
        binding.rowClear.setOnClickListener { confirmClearHistory() }
        refreshBlockedState()
        binding.rowBlacklist.setOnClickListener { toggleBlock() }
        binding.rowReport.setOnClickListener {
            ReportUserSheet.show(this)
        }
    }

    private fun bindBlacklistRow() {
        binding.rowBlacklist.setText(
            if (blockedByMe) R.string.chat_setting_unblacklist else R.string.chat_setting_blacklist,
        )
    }

    private fun refreshBlockedState() {
        val uid = peerId
        if (uid.isBlank()) {
            bindBlacklistRow()
            return
        }
        lifecycleScope.launch {
            runCatching { api.myBlocks() }
                .onSuccess { list ->
                    blockedByMe = list.any { it.id.toString() == uid }
                    bindBlacklistRow()
                }
                .onFailure { bindBlacklistRow() }
        }
    }

    private fun toggleBlock() {
        if (peerId.isBlank() || blockActionBusy) {
            if (peerId.isBlank()) UgbTip.show(this, R.string.chat_call_peer_missing)
            return
        }
        blockActionBusy = true
        val removing = blockedByMe
        lifecycleScope.launch {
            val result = if (removing) {
                runCatching { api.unblockUser(peerId) }
            } else {
                runCatching { api.blockUser(peerId) }
            }
            result
                .onSuccess {
                    blockedByMe = !removing
                    bindBlacklistRow()
                    UgbTip.show(
                        this@ChatSettingActivity,
                        if (removing) R.string.chat_unblacklist_done else R.string.chat_blacklist_done,
                    )
                    if (!removing) finish()
                }
                .onFailure {
                    UgbTip.show(
                        this@ChatSettingActivity,
                        ApiErrorMapper.message(it).ifBlank {
                            getString(
                                if (removing) R.string.blacklist_unblock_failed
                                else R.string.blacklist_load_failed,
                            )
                        },
                    )
                }
            blockActionBusy = false
        }
    }

    private fun showBackgroundSheet() {
        if (conversationId.isBlank()) {
            UgbTip.show(this, R.string.chat_call_peer_missing)
            return
        }
        lifecycleScope.launch {
            if (!ge.mo.lin.common.ui.VipGate.requireActive(
                    this@ChatSettingActivity,
                    R.string.vip_gate_chat_bg,
                )
            ) {
                return@launch
            }
            val sheet = UgbSheets.dialog(this@ChatSettingActivity)
            backgroundSheet = sheet
            val view = layoutInflater.inflate(R.layout.bottom_sheet_chat_background, null)
            val hasCustom = ChatBackgroundStore.hasCustom(conversationId)
            val reset = view.findViewById<TextView>(R.id.bgReset)
            val resetDivider = view.findViewById<View>(R.id.bgResetDivider)
            reset.visibility = if (hasCustom) View.VISIBLE else View.GONE
            resetDivider.visibility = if (hasCustom) View.VISIBLE else View.GONE
            view.findViewById<TextView>(R.id.bgPick).setOnClickListener {
                sheet.dismiss()
                pickChatBackground.launch(
                    PickVisualMediaRequest(ActivityResultContracts.PickVisualMedia.ImageOnly),
                )
            }
            reset.setOnClickListener {
                ChatBackgroundStore.clear(this@ChatSettingActivity, conversationId)
                UgbTip.success(this@ChatSettingActivity, getString(R.string.chat_setting_background_reset_done))
                setResult(RESULT_OK)
                sheet.dismiss()
            }
            view.findViewById<TextView>(R.id.bgCancel).setOnClickListener { sheet.dismiss() }
            sheet.setContentView(view)
            sheet.behavior.skipCollapsed = true
            sheet.show()
        }
    }

    private fun bindFriendsSinceRow() {
        if (peerId.isBlank()) {
            binding.rowFriendsSince.visibility = View.GONE
            binding.friendsSinceDivider.visibility = View.GONE
            return
        }
        lifecycleScope.launch {
            runCatching { api.socialRelation(peerId).data }
                .onSuccess { relation ->
                    if (relation.isFriend && !relation.friendsSince.isNullOrBlank()) {
                        binding.rowFriendsSince.visibility = View.VISIBLE
                        binding.friendsSinceDivider.visibility = View.VISIBLE
                        binding.friendsSinceValue.text = getString(
                            R.string.chat_setting_friends_since_fmt,
                            ge.mo.lin.feature.message.formatFriendsSince(relation.friendsSince),
                        )
                    } else {
                        binding.rowFriendsSince.visibility = View.VISIBLE
                        binding.friendsSinceDivider.visibility = View.VISIBLE
                        binding.friendsSinceValue.text = getString(R.string.chat_setting_not_friend)
                    }
                }
                .onFailure {
                    binding.rowFriendsSince.visibility = View.GONE
                    binding.friendsSinceDivider.visibility = View.GONE
                }
        }
    }

    private fun confirmClearHistory() {
        val conversationId = intent.getStringExtra(EXTRA_CONVERSATION_ID).orEmpty()
        if (conversationId.isBlank()) {
            UgbTip.show(this, R.string.chat_call_peer_missing)
            return
        }
        ge.mo.lin.ui.common.UgbDialog.confirm(
            this,
            title = getString(R.string.chat_setting_clear),
            message = getString(R.string.chat_clear_confirm),
            positiveText = getString(R.string.chat_setting_clear),
            onPositive = {
                lifecycleScope.launch {
                    runCatching { api.clearChatMessages(conversationId) }
                        .onSuccess {
                            UgbTip.show(this@ChatSettingActivity, R.string.chat_clear_done)
                            setResult(RESULT_OK)
                            finish()
                        }
                        .onFailure { err ->
                            UgbTip.show(this@ChatSettingActivity, ApiErrorMapper.message(err))
                        }
                }
            },
        )
    }

    private fun requestTimCall(media: TimCallClient.Media) {
        lifecycleScope.launch {
            if (media == TimCallClient.Media.Video) {
                val (allowed, hint) = ge.mo.lin.common.ui.VipGate.videoAllowed(peerId)
                if (!allowed) {
                    val message = hint.ifBlank { getString(R.string.vip_gate_video) }
                    UgbDialog.confirm(
                        context = this@ChatSettingActivity,
                        title = getString(R.string.vip_gate_title),
                        message = message,
                        positiveText = getString(R.string.vip_gate_cta),
                        onPositive = { _ -> ge.mo.lin.common.ui.VipGate.openVip(this@ChatSettingActivity) },
                    )
                    return@launch
                }
            }
            if (!ChatPrefs.askBeforeCall) {
                startTimCall(media)
                return@launch
            }
            val msg = if (media == TimCallClient.Media.Video) {
                R.string.chat_call_confirm_video
            } else {
                R.string.chat_call_confirm_audio
            }
            UgbDialog.Builder(this@ChatSettingActivity)
                .setMessage(msg)
                .setNegativeButton(R.string.common_cancel)
                .setPositiveButton(R.string.common_ok) { startTimCall(media) }
                .show()
        }
    }

    private fun startTimCall(media: TimCallClient.Media) {
        if (peerId.isBlank() && peerImUserId.isBlank()) {
            UgbTip.show(this, R.string.chat_call_peer_missing)
            return
        }
        lifecycleScope.launch {
            runCatching {
                TimChatClient.ensureLoggedIn(this@ChatSettingActivity)
                if (peerId.isNotBlank()) {
                    runCatchingCancellable {
                        api.ensureImAccounts(
                            ge.mo.lin.common.network.ImEnsureAccountsRequest(listOf(peerId)),
                        )
                    }
                }
                var wire = peerImUserId
                if (wire.isBlank()) {
                    val me = api.imCredential()
                    wire = TimChatClient.peerWireUserId(me.userId, peerId)
                    peerImUserId = wire
                }
                TimCallClient.startCall(this@ChatSettingActivity, listOf(wire), media)
            }.onFailure {
                UgbTip.show(this@ChatSettingActivity, ApiErrorMapper.message(it))
            }
        }
    }

    companion object {
        const val EXTRA_PEER_NAME = "peer_name"
        const val EXTRA_PEER_ID = "peer_id"
        const val EXTRA_PEER_AVATAR = "peer_avatar"
        const val EXTRA_CONV_TYPE = "conv_type"
        const val EXTRA_PEER_IM_USER_ID = "peer_im_user_id"
        const val EXTRA_CONVERSATION_ID = "conversation_id"
    }
}
