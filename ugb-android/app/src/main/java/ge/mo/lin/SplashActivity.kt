package ge.mo.lin

import android.os.Bundle
import androidx.appcompat.app.AppCompatActivity
import androidx.lifecycle.lifecycleScope
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.feature.login.LoginMainActivity
import ge.mo.lin.feature.login.PostLoginRouter
import kotlinx.coroutines.launch
import android.content.Intent
import androidx.activity.enableEdgeToEdge
import androidx.activity.SystemBarStyle

class SplashActivity : AppCompatActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        enableEdgeToEdge(
            statusBarStyle = SystemBarStyle.light(android.graphics.Color.TRANSPARENT, android.graphics.Color.TRANSPARENT),
            navigationBarStyle = SystemBarStyle.light(android.graphics.Color.TRANSPARENT, android.graphics.Color.TRANSPARENT),
        )
        if (!isTaskRoot && intent.action == Intent.ACTION_MAIN && intent.hasCategory(Intent.CATEGORY_LAUNCHER)) {
            finish()
            return
        }
        val epoch = android.os.SystemClock.uptimeMillis()
        val portal = LaunchPortalView(this, epoch)
        setContentView(portal)
        window.setBackgroundDrawable(android.graphics.drawable.ColorDrawable(LaunchPortalView.BACKGROUND))
        window.statusBarColor = android.graphics.Color.TRANSPARENT
        window.navigationBarColor = android.graphics.Color.TRANSPARENT
        if (!NetworkModule.sessions.hasSession) {
            PostLoginRouter.launchClearTask(this@SplashActivity, LoginMainActivity::class.java)
            return
        }
        lifecycleScope.launch {
            val dest = PostLoginRouter.destinationClass()
            if (dest == MainActivity::class.java) {
                // Keep the visible splash window until Main has drawn. Clearing
                // the only task here exposes a black gap between two windows.
                startActivity(Intent(this@SplashActivity, dest)
                    .putExtra(LaunchPortalView.EXTRA_REVEAL, true)
                    .putExtra(LaunchPortalView.EXTRA_EPOCH, epoch)
                    .addFlags(Intent.FLAG_ACTIVITY_CLEAR_TOP or Intent.FLAG_ACTIVITY_SINGLE_TOP or Intent.FLAG_ACTIVITY_NO_ANIMATION))
                overridePendingTransition(0, 0)
                finish()
                overridePendingTransition(0, 0)
            } else {
                PostLoginRouter.launchClearTask(this@SplashActivity, dest)
            }
        }
    }
}
