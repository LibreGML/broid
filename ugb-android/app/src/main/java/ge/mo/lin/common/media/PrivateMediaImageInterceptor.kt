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
        return chain.proceed(chain.request.newBuilder()
            .memoryCacheKey(policy.cacheKey(url, sessions.userId, sessions.snapshot().generation))
            .diskCachePolicy(CachePolicy.DISABLED)
            // Coil's network read flag permits fetching. With disk disabled,
            // READ_ONLY fetches with no-cache/no-store, rather than forcing 504.
            .networkCachePolicy(CachePolicy.READ_ONLY)
            .build())
    }
}
