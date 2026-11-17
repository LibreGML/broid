package ge.mo.lin.common.media

import coil.intercept.Interceptor
import coil.request.CachePolicy
import coil.request.ImageResult
import ge.mo.lin.common.config.ApiConfig
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.security.PrivateMediaPolicy
import okhttp3.HttpUrl.Companion.toHttpUrlOrNull

/** Ordinary chat may use account-scoped memory; private bytes never reach disk. */
class PrivateMediaImageInterceptor : Interceptor {
    private val policy = PrivateMediaPolicy(ApiConfig.baseUrl)
    override suspend fun intercept(chain: Interceptor.Chain): ImageResult {
        check(ge.mo.lin.common.security.NativeImageSourcePolicy.allows(chain.request.data)) {
            "Unsupported image source"
        }
        val url = chain.request.data.toString().toHttpUrlOrNull()
        if (url == null || !policy.isChatMedia(url)) return chain.proceed(chain.request)
        val sessions = NetworkModule.sessions
        // 账号+generation 维度的磁盘缓存：滑回聊天气泡不必反复下原图；闪照仍在 Activity 侧强关缓存。
        val key = policy.cacheKey(url, sessions.userId, sessions.snapshot().generation)
        return chain.proceed(chain.request.newBuilder()
            .memoryCacheKey(key)
            .diskCacheKey(key)
            .diskCachePolicy(CachePolicy.ENABLED)
            .networkCachePolicy(CachePolicy.ENABLED)
            .build())
    }
}
