package ge.mo.lin.common.util

/**
 * 进程级共享资源的引用计数。
 *
 * TIM 监听器与礼物播放器是整个进程共享的：第二个聊天页打开再销毁时，
 * 原先 onDestroy 无条件 clearListener/release，把第一个还开着的聊天页的监听与音效一起清掉。
 * 只有最后一个持有者离开时才真正释放。
 */
class LeaseCounter {
    private var count = 0

    fun acquire() {
        count++
    }

    /** @return true 表示这是最后一个持有者，调用方应释放共享资源。 */
    fun release(): Boolean {
        if (count > 0) count--
        return count == 0
    }

    val active: Boolean get() = count > 0

    val holders: Int get() = count
}
