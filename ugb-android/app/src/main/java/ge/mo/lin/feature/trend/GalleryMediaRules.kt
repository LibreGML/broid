package ge.mo.lin.feature.trend

/** Pure metadata policy shared by gallery rows and the permission-free system picker. */
internal object GalleryMediaRules {
    enum class Kind { IMAGE, VIDEO }

    fun classify(videoCollection: Boolean, mime: String?, durationMillis: Long, mediaType: Int? = null): Kind? {
        // MediaStore MEDIA_TYPE_IMAGE=1, MEDIA_TYPE_VIDEO=3. Reject crossed rows.
        if (mediaType != null && mediaType != (if (videoCollection) 3 else 1)) return null
        val type = normalizeMime(mime)
        return when {
            videoCollection && type.startsWith("video/") -> Kind.VIDEO
            !videoCollection && type.startsWith("image/") -> Kind.IMAGE
            // Some OEM indexes leave MIME empty. Positive video duration is additional
            // evidence; a photo MIME must never become a video merely by switching tabs.
            videoCollection && type in setOf("", "application/octet-stream") && durationMillis > 0 -> Kind.VIDEO
            else -> null
        }
    }

    fun normalizeMime(mime: String?): String = mime.orEmpty().substringBefore(';').trim().lowercase()

    fun rejection(kind: Kind, mime: String?, sizeBytes: Long): String? {
        val type = normalizeMime(mime)
        return when {
            kind == Kind.VIDEO && type != "video/mp4" -> "该视频格式暂不支持发布，请选择MP4视频（最大64MB）"
            kind == Kind.IMAGE && type !in setOf("image/jpeg", "image/png", "image/webp") -> "该图片格式暂不支持，请选择JPG、PNG或WebP图片"
            kind == Kind.VIDEO && sizeBytes > 64L * 1024 * 1024 -> "视频不能超过64MB，请选择较短视频"
            kind == Kind.IMAGE && sizeBytes > 8L * 1024 * 1024 -> "图片不能超过8MB"
            else -> null
        }
    }

    fun durationLabel(durationMillis: Long): String {
        if (durationMillis <= 0) return "视频"
        val seconds = durationMillis / 1000
        return "%d:%02d".format(seconds / 60, seconds % 60)
    }
}
