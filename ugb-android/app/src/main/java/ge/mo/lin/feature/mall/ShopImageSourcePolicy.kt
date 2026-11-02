package ge.mo.lin.feature.mall

import java.net.URI

/** Native Coil can read files; remote shop descriptors may only name packaged image assets. */
internal object ShopImageSourcePolicy {
    fun resolve(raw: String, apiBase: String): String? = runCatching {
        val value = raw.trim()
        val base = URI(apiBase)
        val resolved = when {
            value.startsWith("/api/") -> apiBase.trimEnd('/') + value
            value.startsWith("/ugb-api/") -> "${base.scheme}://${base.rawAuthority}$value"
            value.startsWith("img/") -> "file:///android_asset/h5/$value"
            value.startsWith("h5/img/") -> "file:///android_asset/${value}"
            else -> value
        }
        val uri = URI(resolved)
        if (uri.scheme.equals("https", true) && !uri.host.isNullOrBlank() && uri.rawUserInfo == null && uri.port in setOf(-1, 443)) {
            val corrected = if (uri.host.equals(base.host, true) && uri.rawPath.orEmpty().startsWith("/api/") && base.rawPath.orEmpty().trimEnd('/').isNotEmpty()) {
                apiBase.trimEnd('/') + uri.rawPath + (uri.rawQuery?.let { "?$it" } ?: "")
            } else resolved
            return@runCatching corrected.replaceRange(0, URI(corrected).scheme.length, "https")
        }
        val path = uri.path ?: return@runCatching null
        if (uri.scheme != "file" || uri.rawAuthority != null || uri.rawQuery != null || uri.rawFragment != null || uri.rawPath != path || uri.normalize().path != path) return@runCatching null
        if (!path.startsWith("/android_asset/h5/img/") || !path.matches(Regex("/[A-Za-z0-9_./-]+"))) return@runCatching null
        if (path.removePrefix("/").split('/').any { it.isEmpty() || it == "." || it == ".." }) return@runCatching null
        if (path.substringAfterLast('.').lowercase() !in setOf("png", "jpg", "jpeg", "webp", "gif", "svg")) return@runCatching null
        val canonical = "file://$path"
        canonical.takeIf { resolved == canonical }
    }.getOrNull()
}
