package ge.mo.lin.common.network

import okhttp3.Interceptor
import okhttp3.Response

class AuthInterceptor(private val sessionStore: TokenStore) : Interceptor {
    override fun intercept(chain: Interceptor.Chain): Response {
        val snapshot = sessionStore.snapshot()
        val originating = chain.request().tag(TokenSnapshot::class.java)
        if (originating != null && originating.generation != snapshot.generation) throw SessionChangedException()
        val token = snapshot.accessToken
        val request = chain.request().newBuilder().apply {
            removeHeader("Authorization")
            tag(TokenSnapshot::class.java, snapshot)
            if (token.isNotBlank()) header("Authorization", "Bearer $token")
        }.build()
        return chain.proceed(request)
    }
}
