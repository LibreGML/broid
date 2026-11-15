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
        val cryptKey = ge.mo.lin.common.security.SecureStoreKey.mmkvCryptKey(this)
        MMKV.initialize(this)
        // Warm encrypted session store so TokenStore uses Keystore-backed MMKV.
        ge.mo.lin.common.storage.SessionStore.init(cryptKey)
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
        // Sensitive dictionary warm stays off the critical path's first frames.
        java.util.concurrent.Executors.newSingleThreadExecutor().execute {
            runCatching { ge.mo.lin.common.security.SensitiveWords.warm(this@UgbApplication) }
        }
        // Soft risk + 在线双保险：ProcessLifecycle 的 pause/resume = 是否有 Activity RESUMED。
        ProcessLifecycleOwner.get().lifecycle.addObserver(object : DefaultLifecycleObserver {
            override fun onStart(owner: LifecycleOwner) {
                ge.mo.lin.common.security.SoftRiskReporter.onForeground(this@UgbApplication)
            }

            override fun onResume(owner: LifecycleOwner) {
                ge.mo.lin.common.presence.PresenceReporter.onForeground()
            }

            override fun onPause(owner: LifecycleOwner) {
                // 一切非前台（含 OEM 保活后台）→ 立刻离线
                ge.mo.lin.common.presence.PresenceReporter.onBackground()
            }
        })
    }

    /**
     * Public images keep their existing disk cache. Private chat images use
     * account-scoped memory only; flash images retain their stricter no-cache policy.
     */
    override fun newImageLoader(): ImageLoader {
        val client = NetworkModule.mediaReadClient
        return ImageLoader.Builder(this)
            .okHttpClient(client)
            .components { add(ge.mo.lin.common.media.PrivateMediaImageInterceptor()) }
            .crossfade(140)
            .respectCacheHeaders(false)
            .allowRgb565(true)
            .memoryCache {
                MemoryCache.Builder(this)
                    .maxSizePercent(0.22)
                    .build()
            }
            .diskCache {
                DiskCache.Builder()
                    .directory(cacheDir.resolve(ge.mo.lin.common.media.MediaCacheHygiene.PUBLIC_CACHE))
                    .maxSizeBytes(96L * 1024L * 1024L)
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
     * 严格前台：至少一个 Activity **RESUMED** 才在线。
     * 回桌面 / 切走 / 划掉后进程仍被 OEM 保活 → 无 RESUMED → 立刻 leave。
     * 与 ProcessLifecycle onPause/onResume 双通道；PresenceReporter 幂等。
     */
    private object PresenceLifecycleCallbacks : ActivityLifecycleCallbacks {
        private val mainHandler = Handler(Looper.getMainLooper())
        private var resumedCount = 0
        private val leaveRunnable = Runnable {
            if (resumedCount == 0) {
                ge.mo.lin.common.presence.PresenceReporter.onBackground()
            }
        }

        override fun onActivityResumed(activity: Activity) {
            val becameFg = resumedCount == 0
            resumedCount++
            mainHandler.removeCallbacks(leaveRunnable)
            if (becameFg) {
                ge.mo.lin.common.presence.PresenceReporter.onForeground()
            }
        }

        override fun onActivityPaused(activity: Activity) {
            resumedCount = (resumedCount - 1).coerceAtLeast(0)
            if (resumedCount == 0) {
                // 配置变更：旧 Activity onPause 往往略早于新 Activity onResume
                mainHandler.postDelayed(leaveRunnable, 120L)
            }
        }

        override fun onActivityCreated(activity: Activity, savedInstanceState: Bundle?) = Unit
        override fun onActivityStarted(activity: Activity) = Unit
        override fun onActivityStopped(activity: Activity) = Unit
        override fun onActivitySaveInstanceState(activity: Activity, outState: Bundle) = Unit
        override fun onActivityDestroyed(activity: Activity) = Unit
    }
}
