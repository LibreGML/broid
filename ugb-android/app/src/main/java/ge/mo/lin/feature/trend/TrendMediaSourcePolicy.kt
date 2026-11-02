package ge.mo.lin.feature.trend

import java.net.URI
import okhttp3.HttpUrl.Companion.toHttpUrl
import okhttp3.HttpUrl

/** Remote feed strings never grant access to local content providers or files. */
internal object TrendMediaSourcePolicy {
    private fun mediaRoot(base: HttpUrl) = base.encodedPath.trimEnd('/') + "/api/ugb/media/"

    private fun ownStreamableMp4(url: HttpUrl, base: HttpUrl): Boolean {
        if (url.host != base.host || url.port != base.port) return false
        if (!url.encodedPath.endsWith(".mp4", ignoreCase = true)) return false
        val root = mediaRoot(base)
        return listOf("file/trend/", "file/chat_video/", "private/chat_video/").any {
            url.encodedPath.startsWith(root + it)
        }
    }

    fun original(raw: String, apiBase: String): String? {
        val resolved = remote(raw, apiBase) ?: return null
        val url = resolved.toHttpUrl()
        return if (ownStreamableMp4(url, apiBase.toHttpUrl())) {
            url.newBuilder().removeAllQueryParameters("ugb_stream").build().toString()
        } else {
            resolved
        }
    }

    /** 动态 / 私聊视频默认走 ugb_stream 流畅副本，不默认原画。 */
    fun stream(raw: String, apiBase: String): String? {
        val resolved = remote(raw, apiBase) ?: return null
        val url = resolved.toHttpUrl()
        val base = apiBase.toHttpUrl()
        return if (ownStreamableMp4(url, base)) {
            url.newBuilder().setQueryParameter("ugb_stream", "1").build().toString()
        } else {
            resolved
        }
    }

    fun remote(raw: String, apiBase: String): String? = runCatching {
        val value = raw.trim()
        val base = URI(apiBase)
        val candidate = when {
            value.startsWith("/api/") -> apiBase.trimEnd('/') + value
            value.startsWith("/ugb-api/") -> "${base.scheme}://${base.rawAuthority}$value"
            else -> value
        }
        val uri = URI(candidate)
        if (!uri.scheme.equals("https", true) || uri.host.isNullOrBlank() || uri.rawUserInfo != null || uri.port !in setOf(-1, 443)) return@runCatching null
        // Preserve the existing correction for old same-host Nest media URLs.
        val corrected = if (uri.host.equals(base.host, true) && uri.rawPath.orEmpty().startsWith("/api/") && base.rawPath.orEmpty().trimEnd('/').isNotEmpty()) {
            apiBase.trimEnd('/') + uri.rawPath + (uri.rawQuery?.let { "?$it" } ?: "")
        } else candidate
        corrected.replaceRange(0, URI(corrected).scheme.length, "https")
    }.getOrNull()

    /** Only a caller holding an explicit local selection may opt into this path. */
    fun selectedContent(raw: String): String? = runCatching {
        val value = raw.trim()
        val uri = URI(value)
        if (!uri.scheme.equals("content", true) || uri.rawAuthority.isNullOrBlank()) null
        else value.replaceRange(0, uri.scheme.length, "content")
    }.getOrNull()
}
