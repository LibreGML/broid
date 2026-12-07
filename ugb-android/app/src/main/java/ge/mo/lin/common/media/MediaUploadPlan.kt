package ge.mo.lin.common.media

/**
 * 媒体上传的唯一规则表：所有「选图/选视频 → 上传」都由这里决定
 * 「转码、原样拷贝、还是提前拒绝」，避免每个页面各写一套判断。
 *
 * 这里只放纯逻辑（不碰 Android API），JVM 单测可直接覆盖：
 * - HEIC/HEIF 必须转码成 JPEG：服务端 sniffMedia 把 ftyp 开头的 HEIC 归到
 *   audio/mp4，客户端不做的话用户拍的照片会一直「图片文件格式不正确」；
 * - GIF / WebP 动图保留原字节：转码会把动图压成一张静态图；
 * - 视频只判大小不转码：1GB 的视频必须在拷贝前就被拒，不能先整拷再判 64MB。
 */
internal object MediaUploadPlan {
    enum class Action { COPY, TRANSCODE, REJECT }

    /** kind 描述「这张媒体要传到哪」，与服务端 allowedMime / GatedImageKind 对齐。 */
    data class Kind(
        val wire: String,
        val maxBytes: Long,
        val needsAudit: Boolean,
        val maxEdgePx: Int,
        val quality: Int,
        val video: Boolean,
    )

    data class Decision(
        val action: Action,
        val mime: String,
        val extension: String,
        val message: String = "",
    )

    const val IMAGE_LIMIT: Long = 8L * 1024 * 1024
    const val VIDEO_LIMIT: Long = 64L * 1024 * 1024

    private val heicMimes = setOf("image/heic", "image/heif", "image/heic-sequence", "image/heif-sequence")
    private val heicExtensions = setOf("heic", "heif")

    val AVATAR = Kind("avatar", IMAGE_LIMIT, true, 1024, 88, false)
    val BACKGROUND = Kind("background", IMAGE_LIMIT, true, 1440, 86, false)
    val PHOTO = Kind("photo", IMAGE_LIMIT, true, 2560, 85, false)
    val CHAT_IMAGE = Kind("chat_image", IMAGE_LIMIT, true, 2560, 85, false)
    val ROOM_COVER = Kind("room_cover", IMAGE_LIMIT, true, 1280, 86, false)
    val TREND = Kind("trend", IMAGE_LIMIT, true, 2048, 85, false)
    val CHAT_VIDEO = Kind("chat_video", VIDEO_LIMIT, false, 0, 0, true)
    val TREND_VIDEO = Kind("trend", VIDEO_LIMIT, false, 0, 0, true)

    /** 调用点用同一条 kind 字符串，视频显式标注，避免展示图与视频混用上限。 */
    fun forKind(wire: String, video: Boolean = false): Kind? = when (wire) {
        "avatar" -> AVATAR
        "background" -> BACKGROUND
        "photo" -> PHOTO
        "chat_image" -> CHAT_IMAGE
        "room_cover" -> ROOM_COVER
        "trend" -> if (video) TREND_VIDEO else TREND
        "chat_video", "trend_video" -> CHAT_VIDEO
        else -> null
    }

    fun limitMessage(kind: Kind): String =
        if (kind.video) "视频不能超过64MB，请选择较短视频" else "图片压缩后仍超过8MB，请换一张"

    /**
     * sizeHint < 0 表示选择器拿不到大小：此时仍然放行，由流式拷贝计数截断，
     * 绝不先整拷再判断（1GB 视频会让主线程/内存直接炸）。
     */
    fun decide(kind: Kind, mime: String?, fileName: String?, sizeHint: Long): Decision {
        val declared = mime.orEmpty().substringBefore(';').trim().lowercase()
        val ext = fileName.orEmpty().substringAfterLast('.', "").trim().lowercase()
        if (kind.video) {
            val videoMime = when {
                declared == "video/mp4" -> "video/mp4"
                declared.isEmpty() && ext == "mp4" -> "video/mp4"
                else -> null
            } ?: return Decision(Action.REJECT, "", "", "请选择MP4视频")
            if (sizeHint > kind.maxBytes) {
                return Decision(Action.REJECT, "", "", limitMessage(kind))
            }
            return Decision(Action.COPY, videoMime, "mp4")
        }
        // 选择器常给 application/octet-stream 甚至空 mime：扩展名认 HEIC 时必须转码，
        // 否则服务端 sniffMedia 会把它当成 audio/mp4，用户只看到「图片文件格式不正确」。
        val heic = declared in heicMimes || (ext in heicExtensions && !declared.startsWith("image/"))
        if (heic) return Decision(Action.TRANSCODE, "image/jpeg", "jpg")
        if (declared == "image/gif" || (declared.isEmpty() && ext == "gif")) {
            // 动图转码只剩第一帧，宁可拒绝也不静默丢动画。
            if (sizeHint > kind.maxBytes) {
                return Decision(Action.REJECT, "", "", "GIF动图不能超过8MB，请换一张或截图后再发")
            }
            return Decision(Action.COPY, "image/gif", "gif")
        }
        if (declared == "image/webp" || (declared.isEmpty() && ext == "webp")) {
            if (sizeHint in 0..kind.maxBytes) return Decision(Action.COPY, "image/webp", "webp")
            // 超限的 WebP 只能压成 JPEG（可能丢动画帧），优先保证能发出去。
            return Decision(Action.TRANSCODE, "image/jpeg", "jpg")
        }
        val octetStream = declared == "application/octet-stream" || declared == "binary/octet-stream"
        val knownImageExt = ext in setOf("jpg", "jpeg", "png", "webp", "heic", "heif", "bmp")
        val imageDeclared = declared.startsWith("image/") ||
            ((declared.isEmpty() || octetStream) && knownImageExt)
        if (!imageDeclared) return Decision(Action.REJECT, "", "", "请选择图片或视频")
        return Decision(Action.TRANSCODE, "image/jpeg", "jpg")
    }

    /** 采样率：先按 inSampleSize 粗采，再按最长边缩放，避免 50MP 原图直接进内存。 */
    fun sampleSize(width: Int, height: Int, maxEdge: Int): Int {
        if (width <= 0 || height <= 0 || maxEdge <= 0) return 1
        var sample = 1
        while (maxOf(width / (sample * 2), height / (sample * 2)) >= maxEdge) sample *= 2
        return sample
    }

    fun scaledEdge(width: Int, height: Int, maxEdge: Int): Int {
        if (width <= 0 || height <= 0) return maxEdge
        return minOf(maxEdge, maxOf(width, height))
    }
}
