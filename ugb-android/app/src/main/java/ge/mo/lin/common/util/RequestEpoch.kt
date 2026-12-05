package ge.mo.lin.common.util

import java.util.concurrent.atomic.AtomicInteger

/**
 * 请求代次：切 Tab / 重新加载时递增，迟到的旧响应通过代次校验被丢弃。
 * 否则「热点 → 最新」快速切换时，先发的热点请求后到，会覆盖最新列表。
 */
class RequestEpoch {
    private val epoch = AtomicInteger(0)

    /** 开始一次新请求，返回本次代次。 */
    fun next(): Int = epoch.incrementAndGet()

    /** 响应到达时校验：只有最新代次的响应才允许写回 UI。 */
    fun isCurrent(token: Int): Boolean = token == epoch.get()

    val current: Int get() = epoch.get()
}
