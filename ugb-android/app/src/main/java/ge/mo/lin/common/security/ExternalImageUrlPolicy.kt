package ge.mo.lin.common.security

import java.net.URI

/** Message image URLs are untrusted data, never arbitrary Android navigation instructions. */
object ExternalImageUrlPolicy {
    fun httpsUrl(raw: String): String? {
        val value = raw.trim()
        val uri = runCatching { URI(value) }.getOrNull() ?: return null
        if (!uri.scheme.equals("https", ignoreCase = true) || uri.isOpaque ||
            uri.host.isNullOrBlank() || uri.rawUserInfo != null ||
            (uri.port != -1 && uri.port !in 1..65535)
        ) return null
        // Android Intent scheme matching is case-sensitive; preserve signed URL bytes otherwise.
        return "https" + value.substring(value.indexOf(':'))
    }
}
