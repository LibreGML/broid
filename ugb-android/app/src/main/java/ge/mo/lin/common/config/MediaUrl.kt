package ge.mo.lin.common.config

object MediaUrl {
    private val managedAvatarFile = Regex("^[a-f0-9]{48}\\.(?:jpg|png|webp)$", RegexOption.IGNORE_CASE)

    /** 相对 `/api/...` 挂到 ugb-api；纠偏误写到 Nest 公网 `/api/` 的静态资源。 */
    fun resolve(raw: String?): String? {
        val value = raw?.trim().orEmpty()
        if (value.isEmpty()) return null
        if (value.startsWith("http://") || value.startsWith("https://")) {
            val nestPrefix = "https://minip.jsxzygb.com/api/"
            if (value.startsWith(nestPrefix)) {
                return "https://minip.jsxzygb.com/ugb-api/api/" + value.removePrefix(nestPrefix)
            }
            return value
        }
        if (value.startsWith("/api/")) {
            return ApiConfig.baseUrl.trimEnd('/') + value
        }
        // 平台预设：avatar-01.png
        if (value.startsWith("avatar-") && value.endsWith(".png") && !value.contains('/')) {
            return ApiConfig.baseUrl.trimEnd('/') + "/api/users/media/platform-avatars/" + value
        }
        // 上传媒体：avatar/2026/10/hash.jpg 或历史裸哈希文件名
        if (managedAvatarFile.matches(value) || value.contains('/')) {
            return ApiConfig.baseUrl.trimEnd('/') + "/api/ugb/media/file/" + value.trimStart('/')
        }
        return value
    }
}
