package ge.mo.lin.common.media

/**
 * 语音播放的请求代次。
 *
 * 连点两条语音时两次下载并发：旧请求返回后如果照样建 MediaPlayer，
 * 就同时存在两个播放器，一条没停、另一条已经在放。用代次让旧请求自删文件、直接退出。
 */
class VoicePlaybackToken {
    private var generation = 0

    /** 开始一次新的播放请求；之前发出的请求全部作废。 */
    fun next(): Int = ++generation

    fun isCurrent(token: Int): Boolean = token == generation

    /** 停止/切换时让在途请求全部作废。 */
    fun invalidate() {
        generation++
    }
}
