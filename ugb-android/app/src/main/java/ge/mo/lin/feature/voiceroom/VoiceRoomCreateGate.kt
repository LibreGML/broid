package ge.mo.lin.feature.voiceroom

import android.app.Activity
import android.content.Context
import android.content.Intent
import androidx.fragment.app.Fragment
import androidx.lifecycle.LifecycleOwner
import androidx.lifecycle.lifecycleScope
import ge.mo.lin.R
import ge.mo.lin.common.data.PartyRoomRepository
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.PartyRoom
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.ui.common.UgbDialog
import kotlinx.coroutines.launch

/**
 * 建房入口统一门闸：一人仅一间 OPEN。
 * 已有进行中语聊房时提示并引导进入，禁止再开创建表单。
 */
object VoiceRoomCreateGate {

    fun open(fragment: Fragment) {
        open(fragment.requireContext(), fragment.viewLifecycleOwner)
    }

    fun open(context: Context, lifecycleOwner: LifecycleOwner) {
        lifecycleOwner.lifecycleScope.launch {
            val existing = runCatching { PartyRoomRepository().myOpenRoom() }
                .onFailure { err ->
                    UgbTip.show(context, ApiErrorMapper.message(err), UgbTip.LENGTH_LONG)
                }
                .getOrNull()
            if (existing != null) {
                showAlreadyOpen(context, existing)
            } else {
                context.startActivity(Intent(context, VoiceRoomSetActivity::class.java))
            }
        }
    }

    /** 建房页兜底：若已有 OPEN 房则提示并结束表单；查询失败则放行表单。 */
    fun checkOrFinish(activity: Activity, onClear: () -> Unit) {
        (activity as? LifecycleOwner)?.lifecycleScope?.launch {
            val result = runCatching { PartyRoomRepository().myOpenRoom() }
            val existing = result.getOrNull()
            if (result.isSuccess && existing != null) {
                showAlreadyOpen(activity, existing, finishAfter = true)
            } else {
                onClear()
            }
        }
    }

    private fun showAlreadyOpen(context: Context, room: PartyRoom, finishAfter: Boolean = false) {
        val title = room.title.ifBlank { context.getString(R.string.voice_room_default_title) }
        val dialog = UgbDialog.Builder(context)
            .setTitle(R.string.voice_create_already_title)
            .setMessage(context.getString(R.string.voice_create_already_message, title))
            .setNegativeButton(R.string.common_cancel) {
                if (finishAfter && context is Activity) context.finish()
            }
            .setPositiveButton(R.string.voice_create_enter_existing) {
                context.startActivity(
                    Intent(context, VoiceRoomSessionActivity::class.java)
                        .putExtra(VoiceRoomSessionActivity.EXTRA_ROOM_ID, room.id)
                        .putExtra(VoiceRoomSessionActivity.EXTRA_ROOM_TITLE, room.title)
                        .putExtra(VoiceRoomSessionActivity.EXTRA_ROOM_COVER, room.coverUrl),
                )
                if (finishAfter && context is Activity) context.finish()
            }
            .create()
        if (finishAfter && context is Activity) {
            dialog.asDialog().setOnCancelListener { context.finish() }
        }
        dialog.show()
    }
}
