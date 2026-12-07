package ge.mo.lin.feature.trend

/**
 * 语音气泡秒数。
 *
 * 元数据里是毫秒字符串：解析失败或为 0 时要给一个可用的默认值（1 秒），
 * 上限 60 秒与气泡宽度一致。抽成纯逻辑便于单测。
 */
object VoiceSeconds {
    const val MAX_SECONDS = 60

    fun fromMetadataMs(raw: String?): Int {
        val ms = raw?.trim()?.toLongOrNull() ?: return 1
        if (ms <= 0L) return 1
        val seconds = ((ms + 999L) / 1000L).toInt()
        return seconds.coerceIn(1, MAX_SECONDS)
    }
}
