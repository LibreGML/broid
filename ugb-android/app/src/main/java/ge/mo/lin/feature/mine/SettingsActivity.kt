package ge.mo.lin.feature.mine

import android.content.Intent
import android.graphics.Color
import android.net.Uri
import android.os.Bundle
import android.provider.Settings
import android.view.LayoutInflater
import android.view.View
import android.widget.ImageView
import android.widget.TextView
import androidx.core.view.ViewCompat
import androidx.core.view.WindowCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.updatePadding
import androidx.lifecycle.lifecycleScope
import coil.imageLoader
import coil.load
import ge.mo.lin.BuildConfig
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.common.widget.AcrylicBlurView
import ge.mo.lin.databinding.ActivitySettingsBinding
import ge.mo.lin.databinding.ItemSettingsRowBinding
import ge.mo.lin.feature.login.LoginMainActivity
import ge.mo.lin.ui.common.UgbDialog
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import java.io.File
import java.util.Locale

/** 设置：仅真实可用入口（账号 / 权限通知 / 聊天偏好 / 客服缓存关于 / 退出）。 */
class SettingsActivity : BaseActivity<ActivitySettingsBinding>() {
    private val api = NetworkModule.api
    private val sessions = NetworkModule.sessions

    override val fitsSystemWindowInsets = false

    override fun inflateBinding(inflater: LayoutInflater) = ActivitySettingsBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        window.statusBarColor = Color.TRANSPARENT
        window.navigationBarColor = Color.TRANSPARENT
        if (android.os.Build.VERSION.SDK_INT >= android.os.Build.VERSION_CODES.Q) {
            window.isNavigationBarContrastEnforced = false
            window.isStatusBarContrastEnforced = false
        }
        WindowCompat.getInsetsController(window, window.decorView).apply {
            isAppearanceLightStatusBars = true
            isAppearanceLightNavigationBars = true
        }
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { _, insets ->
            val bars = insets.getInsets(
                WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout(),
            )
            val titleH = (52 * resources.displayMetrics.density).toInt()
            val chromeH = bars.top + titleH
            binding.statusBarSpace.layoutParams = binding.statusBarSpace.layoutParams.also {
                it.height = bars.top
            }
            binding.statusBarSpace.requestLayout()
            val chromeLp = binding.settingsTopChrome.layoutParams
            if (chromeLp.height != chromeH) {
                chromeLp.height = chromeH
                binding.settingsTopChrome.layoutParams = chromeLp
            }
            binding.settingsScroll.updatePadding(top = chromeH, bottom = bars.bottom)
            insets
        }
        ViewCompat.requestApplyInsets(binding.root)
        binding.settingsTopChromeBlur.setupWith(
            target = binding.settingsBlurCapture,
            overlay = AcrylicBlurView.CHROME_OVERLAY,
            radiusDp = 52f,
            downsample = 4f,
        )
        binding.backButton.setOnClickListener { finish() }
        AboutPlanetAssets.prefetch()
        bindRows()
        bindClicks()
        loadAccountAvatar()
    }

    private fun bindRows() {
        titleOf(binding.rowAccountManage).setText(R.string.settings_account_manage)
        avatarOf(binding.rowAccountManage).visibility = View.VISIBLE

        titleOf(binding.rowBlacklist).setText(R.string.settings_blacklist)
        titleOf(binding.rowPermission).setText(R.string.settings_permission)
        titleOf(binding.rowNotice).setText(R.string.settings_notice)
        titleOf(binding.rowPrivacy).setText(R.string.settings_privacy)
        titleOf(binding.rowChatPrefs).setText(R.string.settings_chat_prefs)

        titleOf(binding.rowCustomerService).setText(R.string.settings_customer_service)
        titleOf(binding.rowClearCache).setText(R.string.settings_clear_cache)
        hintOf(binding.rowClearCache).apply {
            visibility = View.VISIBLE
            text = "—"
        }
        titleOf(binding.rowAbout).setText(R.string.settings_about)
        hintOf(binding.rowAbout).apply {
            visibility = View.VISIBLE
            text = BuildConfig.VERSION_NAME
        }
        titleOf(binding.rowLogout).setText(R.string.settings_logout)
        bindCacheSize()
    }

    private fun bindClicks() {
        binding.rowAccountManage.root.setOnClickListener {
            startActivity(Intent(this, AccountManagerActivity::class.java))
        }
        binding.rowBlacklist.root.setOnClickListener {
            startActivity(Intent(this, BlacklistActivity::class.java))
        }
        binding.rowPermission.root.setOnClickListener { openAppSettings() }
        binding.rowNotice.root.setOnClickListener { openNotificationSettings() }
        binding.rowPrivacy.root.setOnClickListener {
            startActivity(Intent(this, PrivacySettingsActivity::class.java))
        }
        binding.rowChatPrefs.root.setOnClickListener {
            startActivity(Intent(this, ChatPrefsActivity::class.java))
        }
        binding.rowCustomerService.root.setOnClickListener {
            startActivity(Intent(this, CustomerServiceActivity::class.java))
        }
        binding.rowClearCache.root.setOnClickListener {
            UgbDialog.Builder(this)
                .setMessage(R.string.settings_clear_cache_confirm)
                .setNegativeButton(R.string.common_cancel)
                .setPositiveButton(R.string.settings_clear_cache) {
                    lifecycleScope.launch {
                        withContext(Dispatchers.IO) {
                            cacheDir.deleteRecursively()
                            externalCacheDir?.deleteRecursively()
                        }
                        UgbTip.show(this@SettingsActivity, R.string.settings_cache_cleared)
                        bindCacheSize()
                    }
                }
                .show()
        }
        binding.rowAbout.root.setOnClickListener {
            AboutPlanetAssets.prefetch()
            startActivity(Intent(this, AboutActivity::class.java))
            overridePendingTransition(android.R.anim.fade_in, android.R.anim.fade_out)
        }
        binding.rowLogout.root.setOnClickListener {
            UgbDialog.Builder(this)
                .setMessage(R.string.settings_logout_confirm)
                .setNegativeButton(R.string.back)
                .setPositiveButton(R.string.settings_logout) { logout() }
                .show()
        }
    }

    private fun loadAccountAvatar() {
        lifecycleScope.launch {
            val me = runCatching { api.currentUser() }.getOrNull() ?: return@launch
            val url = me.avatarUrl
            if (!url.isNullOrBlank()) {
                avatarOf(binding.rowAccountManage).load(url) {
                    transformations(coil.transform.CircleCropTransformation())
                    placeholder(R.drawable.bg_mine_avatar)
                    error(R.drawable.bg_mine_avatar)
                }
            }
        }
    }

    private fun openAppSettings() {
        startActivity(
            Intent(Settings.ACTION_APPLICATION_DETAILS_SETTINGS, Uri.parse("package:$packageName")),
        )
    }

    private fun openNotificationSettings() {
        startActivity(
            Intent(Settings.ACTION_APP_NOTIFICATION_SETTINGS)
                .putExtra(Settings.EXTRA_APP_PACKAGE, packageName),
        )
    }

    private fun bindCacheSize() {
        lifecycleScope.launch {
            val bytes = withContext(Dispatchers.IO) {
                dirSize(cacheDir) + (externalCacheDir?.let { dirSize(it) } ?: 0L)
            }
            hintOf(binding.rowClearCache).text = formatSize(bytes)
        }
    }

    private fun dirSize(dir: File?): Long {
        if (dir == null || !dir.exists()) return 0L
        var total = 0L
        dir.walkTopDown().forEach { f ->
            if (f.isFile) total += f.length()
        }
        return total
    }

    private fun formatSize(bytes: Long): String {
        if (bytes < 1024) return "${bytes}B"
        val kb = bytes / 1024.0
        if (kb < 1024) return String.format(Locale.US, "%.1fK", kb)
        val mb = kb / 1024.0
        return String.format(Locale.US, "%.1fM", mb)
    }

    private fun logout() {
        lifecycleScope.launch {
            ge.mo.lin.common.presence.PresenceReporter.leaveNow()
            runCatching { api.presenceLeave() }
            runCatching { api.logout() }
            sessions.clear()
            CsGuestIds.clear()
            ge.mo.lin.common.location.RegionSession.clear(this@SettingsActivity)
            // 私聊图按账号落盘，退出时清 Coil，避免串号残留。
            runCatching {
                ge.mo.lin.common.media.ImageWarmup.clear(this@SettingsActivity)
                val loader = imageLoader
                loader.memoryCache?.clear()
                loader.diskCache?.clear()
            }
            startActivity(
                Intent(this@SettingsActivity, LoginMainActivity::class.java)
                    .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK or Intent.FLAG_ACTIVITY_CLEAR_TASK),
            )
        }
    }

    private fun titleOf(row: ItemSettingsRowBinding): TextView = row.rowTitle
    private fun hintOf(row: ItemSettingsRowBinding): TextView = row.rowHint
    private fun avatarOf(row: ItemSettingsRowBinding): ImageView = row.rowAvatar
}
