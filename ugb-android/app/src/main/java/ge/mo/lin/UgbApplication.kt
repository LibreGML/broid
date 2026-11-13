package ge.mo.lin

import android.app.Application
import androidx.lifecycle.DefaultLifecycleObserver
import androidx.lifecycle.LifecycleOwner
import androidx.lifecycle.ProcessLifecycleOwner
import coil.ImageLoader
import coil.ImageLoaderFactory
import coil.disk.DiskCache
import coil.memory.MemoryCache
import com.tencent.mmkv.MMKV
import ge.mo.lin.common.network.NetworkModule

class UgbApplication : Application(), ImageLoaderFactory {
    override fun onCreate() {
        super.onCreate()
        val cryptKey = ge.mo.lin.common.security.SecureStoreKey.mmkvCryptKey(this)
        MMKV.initialize(this)
        // Warm encrypted session store so TokenStore uses Keystore-backed MMKV.
        ge.mo.lin.common.storage.SessionStore.init(cryptKey)
        NetworkModule.initialize(this)
        ge.mo.lin.common.location.RegionSession.init(this)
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
        ProcessLifecycleOwner.get().lifecycle.addObserver(object : DefaultLifecycleObserver {
            override fun onStart(owner: LifecycleOwner) {
                ge.mo.lin.common.security.SoftRiskReporter.onForeground(this@UgbApplication)
                ge.mo.lin.common.presence.PresenceReporter.onForeground()
            }

            override fun onStop(owner: LifecycleOwner) {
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
}
