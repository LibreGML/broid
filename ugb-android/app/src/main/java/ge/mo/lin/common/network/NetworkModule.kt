package ge.mo.lin.common.network

import android.content.Context
import ge.mo.lin.common.config.ApiConfig
import ge.mo.lin.common.storage.SessionStore
import kotlinx.serialization.json.Json
import okhttp3.ConnectionPool
import okhttp3.Dispatcher
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import retrofit2.Retrofit
import com.jakewharton.retrofit2.converter.kotlinx.serialization.asConverterFactory
import java.util.concurrent.TimeUnit
import ge.mo.lin.common.security.PrivateMediaPolicy

object NetworkModule {
    private val json = Json { ignoreUnknownKeys = true; explicitNulls = false }
    private lateinit var sessionStore: SessionStore
    private lateinit var refreshService: ApiService
    /** Shared across API + media clients so high-fan-out feeds reuse sockets. */
    private val sharedDispatcher by lazy {
        Dispatcher().apply {
            maxRequests = 64
            maxRequestsPerHost = 24
        }
    }
    private val sharedPool = ConnectionPool(32, 5, TimeUnit.MINUTES)
    private val sharedAuthenticator by lazy {
        TokenAuthenticator(
            sessionStore,
            { refreshService.refresh(RefreshRequest(it)) },
            ::notifySessionExpired,
            refreshWithRequestId = { refreshService.refresh(it) },
        )
    }

    val api: ApiService by lazy {
        Retrofit.Builder().baseUrl(ApiConfig.baseUrl).callFactory(SessionBoundCallFactory(authorizedClient(), sessionStore)).addConverterFactory(json.asConverterFactory("application/json".toMediaType())).build().create(ApiService::class.java)
    }

    /** Authenticated OkHttp for long-lived streams (CS AI SSE). */
    val authorizedHttp: OkHttpClient by lazy {
        authorizedClient().newBuilder()
            .readTimeout(180, TimeUnit.SECONDS)
            .callTimeout(0, TimeUnit.SECONDS)
            .build()
    }

    /** Foreground presence uses the same TLS and token refresh policy as the HTTP API. */
    val presenceHttp: OkHttpClient by lazy {
        authorizedClient().newBuilder()
            .followRedirects(false)
            .followSslRedirects(false)
            .pingInterval(8, TimeUnit.SECONDS)
            .build()
    }

    /** Large media only: same auth, refresh and TLS policy, bounded upload timeout. */
    val mediaApi: ApiService by lazy {
        val client = authorizedClient().newBuilder().writeTimeout(120, TimeUnit.SECONDS).readTimeout(120, TimeUnit.SECONDS).callTimeout(180, TimeUnit.SECONDS).build()
        Retrofit.Builder().baseUrl(ApiConfig.baseUrl).callFactory(SessionBoundCallFactory(client, sessionStore)).addConverterFactory(json.asConverterFactory("application/json".toMediaType())).build().create(ApiService::class.java)
    }

    val sessions: SessionStore
        get() = sessionStore

    val privateMediaPolicy by lazy { PrivateMediaPolicy(ApiConfig.baseUrl) }
    val mediaReadClient: OkHttpClient by lazy {
        baseClient().newBuilder().readTimeout(30, TimeUnit.SECONDS).callTimeout(60, TimeUnit.SECONDS)
            .privateMediaAccess(privateMediaPolicy, sessionStore, sharedAuthenticator).build()
    }

    fun initialize(context: Context) {
        sessionStore = SessionStore()
        refreshService = Retrofit.Builder().baseUrl(ApiConfig.baseUrl).client(apiBaseClient()).addConverterFactory(json.asConverterFactory("application/json".toMediaType())).build().create(ApiService::class.java)
    }

    private fun baseClient(): OkHttpClient = ge.mo.lin.common.security.TlsPolicy.configure(OkHttpClient.Builder())
        .dispatcher(sharedDispatcher)
        .connectionPool(sharedPool)
        .retryOnConnectionFailure(true)
        .connectTimeout(8, TimeUnit.SECONDS)
        .readTimeout(20, TimeUnit.SECONDS)
        .apply {
            if (ge.mo.lin.BuildConfig.DEBUG) addInterceptor { chain ->
                val started = System.nanoTime()
                val response = chain.proceed(chain.request())
                // No URL, query, payload, token, phone, or media capability in Logcat.
                android.util.Log.d("UGBNetwork", "method=${chain.request().method} status=${response.code} elapsedMs=${(System.nanoTime() - started) / 1_000_000}")
                response
            }
        }.build()

    private fun apiBaseClient(): OkHttpClient = baseClient().newBuilder()
        .addNetworkInterceptor(ApiOriginGuard(ApiConfig.baseUrl)).build()

    private fun authorizedClient(): OkHttpClient = apiBaseClient().newBuilder()
        .addInterceptor(AuthInterceptor(sessionStore))
        .addNetworkInterceptor(SessionGenerationGuard(sessionStore))
        .authenticator(sharedAuthenticator).build()

    private fun notifySessionExpired(clearedGeneration: Long) = SessionEvents.notifyExpired(clearedGeneration)
}
