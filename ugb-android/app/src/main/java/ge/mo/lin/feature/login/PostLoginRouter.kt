package ge.mo.lin.feature.login

import android.app.Activity
import android.content.Intent
import ge.mo.lin.MainActivity
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.feature.mine.ProfileOnboardingActivity

/** 登录后 / 冷启动：未完成资料引导的用户先进引导页，禁止进主壳。 */
object PostLoginRouter {

    suspend fun destinationClass(): Class<out Activity> {
        if (!NetworkModule.sessions.hasSession) return LoginMainActivity::class.java
        // 有网必须以服务端为准；失败才回落到本地标记（缺省未完成）
        val me = runCatching { NetworkModule.api.currentUser() }.getOrNull()
        if (me != null) {
            NetworkModule.sessions.onboardingCompleted = me.onboardingCompleted
        }
        return if (!NetworkModule.sessions.onboardingCompleted) {
            ProfileOnboardingActivity::class.java
        } else {
            MainActivity::class.java
        }
    }

    fun launchClearTask(from: Activity, destination: Class<out Activity>) {
        from.startActivity(
            Intent(from, destination)
                .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK or Intent.FLAG_ACTIVITY_CLEAR_TASK),
        )
        from.finish()
    }
}
