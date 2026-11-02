package ge.mo.lin.common.network

import ge.mo.lin.common.security.PrivateMediaPolicy
import okhttp3.Authenticator
import okhttp3.OkHttpClient
import java.io.IOException

/** The refresh authenticator is shared with API calls, preserving single-flight. */
fun OkHttpClient.Builder.privateMediaAccess(
    policy: PrivateMediaPolicy,
    tokens: TokenStore,
    refresh: Authenticator,
): OkHttpClient.Builder = addInterceptor { chain ->
    val original = chain.request()
    val target = policy.privateUrl(original.url)
    if (policy.isChatMedia(original.url) && target == null) throw IOException("媒体地址不合法")
    val request = original.newBuilder().removeHeader("Authorization")
    if (target != null) {
        val snapshot = tokens.snapshot()
        request.url(target).tag(TokenSnapshot::class.java, snapshot)
        if (snapshot.accessToken.isNotBlank()) request.header("Authorization", "Bearer ${snapshot.accessToken}")
    }
    chain.proceed(request.build())
}.addNetworkInterceptor { chain ->
    val request = chain.request()
    val expected = policy.privateUrl(chain.call().request().url)
    if (expected != null) {
        if (request.url != expected) throw IOException("私聊媒体不允许重定向")
        if (request.tag(TokenSnapshot::class.java)?.generation != tokens.snapshot().generation) {
            throw IOException("登录状态已变化")
        }
    }
    val response = chain.proceed(if (policy.isPrivateRoute(request.url)) request else request.newBuilder().removeHeader("Authorization").build())
    if (expected != null && request.tag(TokenSnapshot::class.java)?.generation != tokens.snapshot().generation) {
        response.close()
        throw IOException("登录状态已变化")
    }
    response
}.authenticator { route, response ->
    if (policy.isPrivateRoute(response.request.url)) refresh.authenticate(route, response) else null
}
