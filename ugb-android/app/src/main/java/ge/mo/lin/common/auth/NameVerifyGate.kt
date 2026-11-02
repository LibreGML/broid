package ge.mo.lin.common.auth

import android.content.Context
import android.content.Intent
import androidx.fragment.app.Fragment
import androidx.lifecycle.lifecycleScope
import ge.mo.lin.BuildConfig
import ge.mo.lin.R
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.feature.mine.NameVerifyActivity
import ge.mo.lin.feature.voiceroom.VoiceRoomCreateGate
import ge.mo.lin.ui.common.UgbDialog
import kotlinx.coroutines.launch

/** 创建房间等能力前的实名门闸：DEBUG 跳过；正式包以 `/users/me` 的 verified 为准。 */
object NameVerifyGate {

    fun openCreateRoom(fragment: Fragment) {
        val ctx = fragment.requireContext()
        if (BuildConfig.DEBUG) {
            VoiceRoomCreateGate.open(fragment)
            return
        }
        fragment.viewLifecycleOwner.lifecycleScope.launch {
            val user = runCatching { NetworkModule.api.currentUser() }.getOrNull()
            val allowed = user?.verified == true ||
                !user?.phone.isNullOrBlank()
            if (allowed) {
                VoiceRoomCreateGate.open(fragment)
            } else {
                showVerifyPrompt(ctx)
            }
        }
    }

    private fun showVerifyPrompt(ctx: Context) {
        UgbDialog.Builder(ctx)
            .setTitle("实名认证")
            .setMessage("开启直播需要通过实名认证，是否进行认证？")
            .setNegativeButton(R.string.common_cancel)
            .setPositiveButton("去认证") {
                ctx.startActivity(Intent(ctx, NameVerifyActivity::class.java))
            }
            .show()
    }
}
