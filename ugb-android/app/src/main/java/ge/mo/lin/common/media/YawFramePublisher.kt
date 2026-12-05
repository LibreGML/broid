package ge.mo.lin.common.media

/**
 * Y-yaw 双缓冲：绘制线程只读 front，烘焙线程只写 back，写完再原子换 front。
 * 之前直接翻转 front 指针，若烘焙线程刚写一半就被读，会读到半张图（闪烁 / 撕裂）。
 */
class YawFramePublisher<T> {
    private val lock = Any()
    private var bufferA: T? = null
    private var bufferB: T? = null
    private var frontIsA = true

    fun seed(front: T, back: T) = synchronized(lock) {
        bufferA = front
        bufferB = back
        frontIsA = true
    }

    fun front(): T? = synchronized(lock) { if (frontIsA) bufferA else bufferB }

    fun back(): T? = synchronized(lock) { if (frontIsA) bufferB else bufferA }

    /** 烘焙写完 back 后调用：一次性把 front 换成刚写完的那张。 */
    fun publish() = synchronized(lock) { frontIsA = !frontIsA }

    val hasFront: Boolean get() = synchronized(lock) { (if (frontIsA) bufferA else bufferB) != null }
}
