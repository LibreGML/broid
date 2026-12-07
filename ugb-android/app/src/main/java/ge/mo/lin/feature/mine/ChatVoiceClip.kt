package ge.mo.lin.feature.mine

/**
 * 按住说话的录音是否值得上传。
 *
 * 原先 `sec = elapsed/1000 且 coerceAtLeast(1)`：松手太快（200ms）也会变成 1 秒，
 * 把一条空录音传上去，对方点开只有静音。低于阈值应当直接删文件并提示。
 */
object ChatVoiceClip {
    /** 低于这个时长基本是点错，上传只会给对方一条空音。 */
    const val MIN_MILLIS = 800L

    sealed interface Plan {
        data object TooShort : Plan
        data class Send(val seconds: Long) : Plan
    }

    fun plan(startedAtMs: Long, endedAtMs: Long): Plan {
        val elapsed = endedAtMs - startedAtMs
        if (startedAtMs <= 0L || elapsed < MIN_MILLIS) return Plan.TooShort
        // 向上取整：0.8s..1.0s 都算 1 秒，跟气泡上的秒数一致
        return Plan.Send((elapsed + 999L) / 1000L)
    }
}
