package ge.mo.lin.common.security

import okhttp3.HttpUrl
import okhttp3.HttpUrl.Companion.toHttpUrl

/** Only UGB's exact HTTPS origin/path may receive a login credential. */
class PrivateMediaPolicy(baseUrl: String) {
    private val base = baseUrl.toHttpUrl()
    private val root = base.encodedPath.trimEnd('/') + "/api/ugb/media/"
    private val kinds = setOf("chat_image", "chat_voice", "chat_video")

    private fun sameOrigin(url: HttpUrl) = base.scheme == "https" && url.scheme == "https" &&
        url.host == base.host && url.port == base.port && url.username.isEmpty() && url.password.isEmpty()

    fun isChatMedia(url: HttpUrl): Boolean {
        if (!sameOrigin(url)) return false
        val decoded = "/" + url.pathSegments.joinToString("/")
        return listOf("file/", "private/").any { prefix ->
            val start = root + prefix
            decoded.startsWith(start) && decoded.removePrefix(start).substringBefore('/') in kinds
        }
    }

    /** 无查询 / ugb_stream=1 / ugb_preview={48,360,720}；禁止其它查询串夹带凭证。 */
    private fun queryAllowed(url: HttpUrl): Boolean {
        if (url.fragment != null) return false
        val names = url.queryParameterNames
        if (names.isEmpty()) return true
        if (names == setOf("ugb_stream") && url.queryParameter("ugb_stream") == "1") return true
        return names == setOf("ugb_preview") &&
            url.queryParameter("ugb_preview") in setOf("48", "360", "720")
    }

    fun privateUrl(url: HttpUrl): HttpUrl? {
        if (!isChatMedia(url) || !queryAllowed(url)) return null
        val prefix = listOf(root + "file/", root + "private/").firstOrNull { url.encodedPath.startsWith(it) } ?: return null
        val rel = url.encodedPath.removePrefix(prefix)
        if (!rel.matches(Regex("[A-Za-z0-9_./-]+")) || rel.split('/').any { it.isEmpty() || it == "." || it == ".." }) return null
        return url.newBuilder().encodedPath(root + "private/" + rel).build()
    }

    fun isPrivateRoute(url: HttpUrl) = privateUrl(url) == url

    fun cacheKey(url: HttpUrl, userId: String, generation: Long) =
        "ugb-private:$userId:$generation:${privateUrl(url) ?: url}"
}
