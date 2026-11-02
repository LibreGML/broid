package ge.mo.lin.common.security

import java.net.URI

/** Network-derived strings must never become reads from Android files/providers.
 * Explicit Uri/File/resource objects from native pickers remain supported.
 */
object NativeImageSourcePolicy {
    fun allows(data: Any): Boolean {
        if (data !is String) return true
        if (ExternalImageUrlPolicy.httpsUrl(data) != null) return true
        // The native mall uses packaged artwork. Permit only canonical image assets.
        val uri = runCatching { URI(data) }.getOrNull() ?: return false
        val path = uri.path ?: return false
        return uri.scheme == "file" && uri.rawAuthority == null &&
            uri.rawQuery == null && uri.rawFragment == null && uri.rawPath == path &&
            data == "file://$path" && path.startsWith("/android_asset/h5/img/") &&
            path.matches(Regex("/[A-Za-z0-9_./-]+")) &&
            path.removePrefix("/").split('/').none { it.isEmpty() || it == "." || it == ".." } &&
            path.substringAfterLast('.').lowercase() in setOf("png", "jpg", "jpeg", "webp", "gif", "svg")
    }
}
