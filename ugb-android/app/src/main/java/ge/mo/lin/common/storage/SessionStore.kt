package ge.mo.lin.common.storage

import com.tencent.mmkv.MMKV
import ge.mo.lin.common.network.TokenPair
import ge.mo.lin.common.network.TokenSnapshot
import ge.mo.lin.common.network.TokenStore
import ge.mo.lin.common.network.SessionExpiry
import kotlinx.serialization.encodeToString
import kotlinx.serialization.json.Json

class SessionStore : TokenStore {
    private val kv: MMKV = encryptedOrPlain()
    private val record = AtomicSessionRecord(sessionLock, ::readRecord) { value ->
        check(kv.encode(KEY_RECORD, json.encodeToString(value))) { "保存登录状态失败" }
    }

    init {
        synchronized(sessionLock) {
            if (!kv.containsKey(KEY_RECORD)) {
                record.update {
                    SessionRecord(
                        accessToken = kv.decodeString(KEY_ACCESS_TOKEN, "").orEmpty(),
                        refreshToken = kv.decodeString(KEY_REFRESH_TOKEN, "").orEmpty(),
                        userId = kv.decodeString(KEY_USER_ID, "").orEmpty(),
                        nickname = kv.decodeString(KEY_NICKNAME, "").orEmpty(),
                        onboardingCompleted = kv.decodeBool(KEY_ONBOARDING_COMPLETED, false),
                        generation = 1,
                    )
                }
            }
            kv.removeValuesForKeys(LEGACY_SESSION_KEYS)
        }
    }

    override var accessToken: String
        get() = record.get().accessToken
        set(value) { record.update { it.copy(accessToken = value) } }

    override var refreshToken: String
        get() = record.get().refreshToken
        set(value) { record.update { it.copy(refreshToken = value) } }

    val userId: String get() = record.get().userId
    val nickname: String get() = record.get().nickname
    val hasSession: Boolean get() = record.get().let {
        it.accessToken.isNotBlank() && it.refreshToken.isNotBlank() && it.userId.isNotBlank()
    }

    var onboardingCompleted: Boolean
        get() = record.get().onboardingCompleted
        set(value) { record.update { it.copy(onboardingCompleted = value) } }

    /** Survives logout; this UI preference is outside the session record. */
    var lastLoginMethod: String
        get() = kv.decodeString(KEY_LAST_LOGIN_METHOD, "").orEmpty()
        set(value) { kv.encode(KEY_LAST_LOGIN_METHOD, value) }

    fun save(accessToken: String, refreshToken: String, userId: String, nickname: String) {
        record.update { current ->
            SessionRecord(
                accessToken = accessToken,
                refreshToken = refreshToken,
                userId = userId,
                nickname = nickname,
                onboardingCompleted = current.onboardingCompleted,
                generation = current.generation + 1,
            )
        }
    }

    fun updateNickname(nickname: String) {
        record.update { it.copy(nickname = nickname) }
    }

    override fun snapshot(): TokenSnapshot = record.get().snapshot()
    override fun replaceIfCurrent(expected: TokenSnapshot, tokens: TokenPair): Boolean = record.replace(expected, tokens)
    override fun clearIfCurrent(expected: TokenSnapshot): Boolean = record.clear(expected)
    override fun refreshRequestId(expected: TokenSnapshot, nowMs: Long, create: () -> String): String? =
        record.requestId(expected, nowMs, create)
    override fun clear() { record.clear() }

    fun shouldHandleExpiry(event: SessionExpiry): Boolean = record.get().let { current ->
        val hasSession = current.accessToken.isNotBlank() && current.refreshToken.isNotBlank() && current.userId.isNotBlank()
        event.shouldRedirect(current.snapshot(), hasSession)
    }

    private fun readRecord(): SessionRecord = kv.decodeString(KEY_RECORD, null)?.let {
        runCatching { json.decodeFromString<SessionRecord>(it) }.getOrNull()
    } ?: SessionRecord()

    companion object {
        const val LOGIN_PHONE = "phone"
        const val LOGIN_PASSWORD = "password"
        const val LOGIN_WECHAT = "wechat"
        private const val KEY_RECORD = "session_record_v1"
        private const val KEY_ACCESS_TOKEN = "access_token"
        private const val KEY_REFRESH_TOKEN = "refresh_token"
        private const val KEY_USER_ID = "user_id"
        private const val KEY_NICKNAME = "nickname"
        private const val KEY_LAST_LOGIN_METHOD = "last_login_method"
        private const val KEY_ONBOARDING_COMPLETED = "onboarding_completed"
        private val LEGACY_SESSION_KEYS = arrayOf(KEY_ACCESS_TOKEN, KEY_REFRESH_TOKEN, KEY_USER_ID, KEY_NICKNAME, KEY_ONBOARDING_COMPLETED)
        private val sessionLock = Any()
        private val json = Json { ignoreUnknownKeys = true }
        @Volatile private var cryptKey: String? = null

        fun init(key: String) {
            synchronized(sessionLock) {
                cryptKey = key
                // 迁移失败（加密库不可用 / 旧库损坏）不能阻断启动：后续 encryptedOrPlain 会降级。
                runCatching { migratePlaintext() }
            }
        }

        private fun migratePlaintext() {
            val key = cryptKey?.takeIf { it.isNotBlank() }
            val plain = MMKV.mmkvWithID("ugb_session") ?: return
            val enc = key?.let { MMKV.mmkvWithID("ugb_session_enc", MMKV.SINGLE_PROCESS_MODE, it) }
            if (enc == null) {
                // 加密库不可用：保留明文旧键，SessionStore 仍能从 plain 读到登录态。
                return
            }
            // Never resurrect plaintext credentials over a persisted encrypted logout.
            if (!enc.containsKey(KEY_RECORD) && enc.decodeString(KEY_ACCESS_TOKEN, "").isNullOrBlank()) {
                val access = plain.decodeString(KEY_ACCESS_TOKEN, "").orEmpty()
                if (access.isNotBlank()) {
                    val migrated = SessionRecord(
                        accessToken = access,
                        refreshToken = plain.decodeString(KEY_REFRESH_TOKEN, "").orEmpty(),
                        userId = plain.decodeString(KEY_USER_ID, "").orEmpty(),
                        nickname = plain.decodeString(KEY_NICKNAME, "").orEmpty(),
                        onboardingCompleted = plain.decodeBool(KEY_ONBOARDING_COMPLETED, false),
                        generation = 1,
                    )
                    check(enc.encode(KEY_RECORD, json.encodeToString(migrated))) { "迁移登录状态失败" }
                    enc.encode(KEY_LAST_LOGIN_METHOD, plain.decodeString(KEY_LAST_LOGIN_METHOD, "").orEmpty())
                }
            }
            plain.removeValuesForKeys(LEGACY_SESSION_KEYS)
        }

        private fun encryptedOrPlain(): MMKV {
            val key = cryptKey?.takeIf { it.isNotBlank() }
            if (key != null) {
                // 加密库初始化失败时退化为明文库，不能因此让会话整体崩掉。
                runCatching {
                    return requireNotNull(MMKV.mmkvWithID("ugb_session_enc", MMKV.SINGLE_PROCESS_MODE, key))
                }
            }
            return requireNotNull(MMKV.mmkvWithID("ugb_session"))
        }
    }
}
