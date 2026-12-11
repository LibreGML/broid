package ge.mo.lin

import android.app.Activity
import android.app.Application
import android.os.Bundle
import android.os.Handler
import android.os.Looper
import androidx.lifecycle.DefaultLifecycleObserver
import androidx.lifecycle.LifecycleOwner
import androidx.lifecycle.ProcessLifecycleOwner
import coil.ImageLoader
import coil.ImageLoaderFactory
import coil.disk.DiskCache
import coil.memory.MemoryCache
import com.tencent.mmkv.MMKV
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.prefs.ChatThemeUi

class UgbApplication : Application(), ImageLoaderFactory {
    override fun onCreate() {
        super.onCreate()
        // Keystore 派生失败（机型差异 / 密钥失效）不能让整个 App 崩：退化为明文库启动。
        val secure = ge.mo.lin.common.security.SecureBoot.resolve {
            ge.mo.lin.common.security.SecureStoreKey.mmkvCryptKey(this)
        }
        MMKV.initialize(this)
        // Warm encrypted session store so TokenStore uses Keystore-backed MMKV.
        runCatching { ge.mo.lin.common.storage.SessionStore.init(secure.cryptKey) }
        NetworkModule.initialize(this)
        ge.mo.lin.common.location.RegionSession.init(this)
        registerActivityLifecycleCallbacks(ThemeEditorChromeCallbacks)
        registerActivityLifecycleCallbacks(PresenceLifecycleCallbacks)
        // AboutPlanetAssets.prefetch() stays on Settings/Mine/About first open —
        // baking orbs during Application.onCreate competes with cold-start I/O.
        val startedAt = System.currentTimeMillis()
        java.util.concurrent.Executors.newSingleThreadExecutor().let { cleanup ->
            cleanup.execute { runCatching { ge.mo.lin.common.media.MediaCacheHygiene.retirePreviousProcessCache(cacheDir, startedAt) }; cleanup.shutdown() }
        }
        ge.mo.lin.common.security.AssetRequestIds.initialize(this)
        ge.mo.lin.common.security.FlashViewLedger.initialize(this)
        // Sensitive dictionary warm stays off the critical path's first frames.
        java.util.concurrent.Executors.newSingleThreadExecutor().execute {
            runCatching { ge.mo.lin.common.security.SensitiveWords.warm(this@UgbApplication) }
        }
        // Soft risk：进程可见（STARTED）。在线态见 PresenceLifecycleCallbacks（严格 RESUMED）。
        ProcessLifecycleOwner.get().lifecycle.addObserver(object : DefaultLifecycleObserver {
            override fun onStart(owner: LifecycleOwner) {
                ge.mo.lin.common.security.SoftRiskReporter.onForeground(this@UgbApplication)
            }
        })
        // ImageLoader 单例就绪后再预热，避免 newImageLoader 递归。
        Handler(Looper.getMainLooper()).post {
            runCatching { ge.mo.lin.common.media.ImageWarmup.prefetchRememberedProfile(this@UgbApplication) }
        }
    }

    /**
     * 公开图 + 私聊图（账号维度 key）共用磁盘缓存，保证杀进程重进仍快。
     * 闪照仍在页面侧强关缓存。不清理 coil_public_v2（见 MediaCacheHygiene）。
     */
    override fun newImageLoader(): ImageLoader {
        val client = NetworkModule.mediaReadClient
        return ImageLoader.Builder(this)
            .okHttpClient(client)
            .components { add(ge.mo.lin.common.media.PrivateMediaImageInterceptor()) }
            .crossfade(100)
            .respectCacheHeaders(false)
            .allowRgb565(true)
            .memoryCache {
                MemoryCache.Builder(this)
                    .maxSizePercent(0.28)
                    .build()
            }
            .diskCache {
                DiskCache.Builder()
                    .directory(cacheDir.resolve(ge.mo.lin.common.media.MediaCacheHygiene.PUBLIC_CACHE))
                    .maxSizeBytes(256L * 1024L * 1024L)
                    .build()
            }
            .build()
    }

    /** 所有 Activity 的输入框光标 / 选区拖拽柄跟当前聊天主题（含未继承 BaseActivity 的搜索页）。 */
    private object ThemeEditorChromeCallbacks : ActivityLifecycleCallbacks {
        override fun onActivityResumed(activity: Activity) {
            val decor = activity.window?.decorView ?: return
            decor.post { ChatThemeUi.applyEditorChromeToTree(decor) }
        }

        override fun onActivityCreated(activity: Activity, savedInstanceState: Bundle?) = Unit
        override fun onActivityStarted(activity: Activity) = Unit
        override fun onActivityPaused(activity: Activity) = Unit
        override fun onActivityStopped(activity: Activity) = Unit
        override fun onActivitySaveInstanceState(activity: Activity, outState: Bundle) = Unit
        override fun onActivityDestroyed(activity: Activity) = Unit
    }

    /**
     * 严格前台：至少一个「业务」Activity **RESUMED** 才在线。
     * 回桌面 / 切走 → 立刻 leave（不再与 ProcessLifecycle 双通道，避免 leave 后又被 restore）。
     * 透明支付/权限 trampoline 不计入，避免误上线。
     */
    private object PresenceLifecycleCallbacks : ActivityLifecycleCallbacks {
        private val mainHandler = Handler(Looper.getMainLooper())
        private var resumedCount = 0
        private val leaveRunnable = Runnable {
            if (resumedCount == 0) {
                ge.mo.lin.common.presence.PresenceClient.setForeground(false)
            }
        }

        private fun countsForPresence(activity: Activity): Boolean {
            val name = activity.javaClass.name
            // 支付/权限等透明跳板不计入前台，避免误上线
            if (name.endsWith("WXPayEntryActivity")) return false
            if (name.endsWith("PermissionActivity")) return false
            if (name.contains(".wxapi.")) return false
            if (name.startsWith("com.tencent.") && name.contains("Permission")) return false
            return true
        }

        override fun onActivityResumed(activity: Activity) {
            if (!countsForPresence(activity)) return
            val becameFg = resumedCount == 0
            resumedCount++
            mainHandler.removeCallbacks(leaveRunnable)
            if (becameFg) {
                ge.mo.lin.common.presence.PresenceClient.setForeground(true)
            }
        }

        override fun onActivityPaused(activity: Activity) {
            if (!countsForPresence(activity)) return
            resumedCount = (resumedCount - 1).coerceAtLeast(0)
            if (resumedCount == 0) {
                // 页间跳转：旧 onPause 略早于新 onResume；略延长避免误 leave
                mainHandler.postDelayed(leaveRunnable, 400L)
            }
        }

        override fun onActivityCreated(activity: Activity, savedInstanceState: Bundle?) = Unit
        override fun onActivityStarted(activity: Activity) = Unit
        override fun onActivityStopped(activity: Activity) = Unit
        override fun onActivitySaveInstanceState(activity: Activity, outState: Bundle) = Unit
        override fun onActivityDestroyed(activity: Activity) = Unit
    }
}
