package ge.mo.lin.feature.trend

import java.net.URI
import kotlinx.serialization.json.Json

internal data class TrendVideoAttachment(val videoUrl: String, val posterUrl: String?)

/** Existing URL-array contract: images, [video, poster?], optional trailing/leading audio (.m4a…). */
internal data class TrendMediaParts(val visuals: List<String>, val audioUrl: String?)

internal object TrendMedia {
    fun parseUrls(raw: String): List<String> = runCatching {
        if (raw.isBlank()) emptyList() else Json.decodeFromString<List<String>>(raw).map { it.trim() }.filter { it.isNotBlank() }
    }.getOrDefault(emptyList())

    fun parts(raw: String, apiBase: String): TrendMediaParts {
        val parsed = parseUrls(raw)
        val remotes = parsed.map { TrendMediaSourcePolicy.remote(it, apiBase) }
        val audio = remotes.filterNotNull().firstOrNull(::isAudio)
        val leadRaw = parsed.firstOrNull()
        // Honor raw slot structure: a rejected leading video must not fall back to later posters/images,
        // and a rejected poster slot must not promote a third URL into the poster position.
        if (leadRaw != null && isVideo(leadRaw)) {
            val video = remotes.firstOrNull() ?: return TrendMediaParts(emptyList(), audio)
            val poster = parsed.getOrNull(1)
                ?.takeIf(::isImage)
                ?.let { remotes.getOrNull(1) }
                ?.takeIf(::isImage)
            return TrendMediaParts(listOfNotNull(video, poster), audio)
        }
        val visuals = remotes.mapNotNull { url -> url?.takeUnless(::isAudio) }
        return TrendMediaParts(visuals, audio)
    }

    fun remoteUrls(raw: String, apiBase: String): List<String> = parts(raw, apiBase).visuals

    fun audioUrl(raw: String, apiBase: String): String? = parts(raw, apiBase).audioUrl

    private fun path(raw: String): String = runCatching { URI(raw).path.orEmpty().lowercase() }.getOrDefault("")
    fun isVideo(raw: String): Boolean = path(raw).endsWith(".mp4")
    fun isImage(raw: String): Boolean = listOf(".jpg", ".jpeg", ".png", ".webp").any { path(raw).endsWith(it) }
    fun isAudio(raw: String): Boolean =
        listOf(".m4a", ".aac", ".mp3", ".amr", ".3gp", ".wav").any { path(raw).endsWith(it) }

    fun video(urls: List<String>): TrendVideoAttachment? {
        val first = urls.firstOrNull()?.takeIf(::isVideo) ?: return null
        return TrendVideoAttachment(first, urls.getOrNull(1)?.takeIf(::isImage))
    }
}
