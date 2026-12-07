package ge.mo.lin.feature.game.drawguess

/**
 * 你画我猜的笔画上传进度。
 *
 * 确认时只等 `strokeQueue.isEmpty` 是不够的：最后一条已经从 Channel 取走、正在上传，
 * 队列看起来是空的，服务端却还收不到那一笔，确认会被判成「至少画一笔」。
 * 这里用「入队数 / 完成数」把「还有笔画在路上」变成可判断的状态。
 */
class DrawGuessUploadTracker {
    private var enqueued = 0
    private var completed = 0

    val pending: Int get() = (enqueued - completed).coerceAtLeast(0)

    /** 一笔入队（即将上传）。 */
    fun onEnqueued() {
        enqueued++
    }

    /** 一笔上传结束（成功或失败都算出队，失败由重同步兜底）。 */
    fun onCompleted() {
        if (completed < enqueued) completed++
    }

    /** 没有任何一笔还在上传：此时才允许 confirm。 */
    val idle: Boolean get() = pending == 0

    fun reset() {
        enqueued = 0
        completed = 0
    }
}
