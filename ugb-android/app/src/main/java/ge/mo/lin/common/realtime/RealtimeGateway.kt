package ge.mo.lin.common.realtime

/**
 * M0 keeps Tencent SDK use behind this boundary. M2 binds login; M5/M6 bind room/call/chat flows.
 */
interface RealtimeGateway {
    /** Whether the underlying Tencent IM session is currently logged in. */
    val isLoggedIn: Boolean

    suspend fun login(credential: RealtimeCredential)

    suspend fun logout()
}

/** The three Tencent login factors; UserSig always comes from ugb-server. */
data class RealtimeCredential(
    val sdkAppId: Int,
    val userId: String,
    val userSig: String,
)
