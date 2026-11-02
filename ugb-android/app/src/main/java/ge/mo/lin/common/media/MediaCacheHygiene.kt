package ge.mo.lin.common.media

import java.io.File

/** Only retired image cache and our dedicated playback scratch directory. */
object MediaCacheHygiene {
    const val PUBLIC_CACHE = "coil_public_v2"
    const val PRIVATE_VOICE = "ugb_private_voice"

    fun createVoice(cacheDir: File): File {
        val dir = File(cacheDir, PRIVATE_VOICE)
        check(dir.isDirectory || dir.mkdirs())
        check(dir.canonicalFile == File(cacheDir.canonicalFile, PRIVATE_VOICE))
        return File.createTempFile("voice_", ".tmp", dir)
    }

    fun retirePreviousProcessCache(cacheDir: File, startedAt: Long) {
        val root = cacheDir.canonicalFile
        var remaining = 2048
        fun remove(file: File, all: Boolean) {
            if (remaining-- <= 0) return
            // Never follow a link out of the app cache, or touch drafts/MMKV.
            // Paths originate only from the canonical cache root and listFiles;
            // File comparison avoids java.nio.file (unavailable on API 24/25).
            val canonical = file.canonicalFile
            if (canonical != file.absoluteFile || !canonical.path.startsWith(root.path + File.separator)) {
                file.delete()
                return
            }
            if (file.isDirectory) {
                file.listFiles()?.take(2048)?.forEach { remove(it, all) }
                if (all && file.list()?.isEmpty() == true) file.delete()
            } else if (all || file.lastModified() < startedAt) {
                file.delete()
            }
        }
        remove(File(root, "coil_media"), true)
        remove(File(root, PRIVATE_VOICE), false)
    }
}
