package ge.mo.lin.common.security

/**
 * 启动期 Keystore 派生失败（机型差异 / 密钥失效 / 校验器异常）不能让整个 App 崩。
 * 失败时退化为空 cryptKey：会话存储走 MMKV 明文库，登录态仍可用，只是少了加密。
 */
object SecureBoot {
    data class Resolution(val cryptKey: String, val encrypted: Boolean)

    fun resolve(derive: () -> String): Resolution {
        val key = runCatching { derive() }.getOrNull().orEmpty()
        return Resolution(cryptKey = key, encrypted = key.isNotBlank())
    }
}
