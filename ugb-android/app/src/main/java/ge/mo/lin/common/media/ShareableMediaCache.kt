package ge.mo.lin.common.media

import java.io.File

/** Matches the sole cache-path exposed by the non-exported FileProvider. */
object ShareableMediaCache {
    fun create(cacheDir: File, prefix: String, suffix: String = ".tmp"): File {
        require(prefix.matches(Regex("[A-Za-z0-9_-]{1,40}")))
        require(suffix.matches(Regex("\\.[A-Za-z0-9]{1,8}")))
        val directory = File(cacheDir, "ugb_media")
        check(directory.isDirectory || directory.mkdirs()) { "无法创建媒体缓存" }
        check(directory.canonicalFile == File(cacheDir.canonicalFile, "ugb_media")) { "媒体缓存路径不合法" }
        return File.createTempFile("${prefix}_", suffix, directory)
    }
}
