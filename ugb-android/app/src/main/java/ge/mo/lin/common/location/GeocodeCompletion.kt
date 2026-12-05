package ge.mo.lin.common.location

import java.util.concurrent.atomic.AtomicBoolean

/**
 * 地理编码回调三路竞争同一协程：成功 / [android.location.Geocoder.GeocodeListener.onError] / 超时。
 * 只允许第一路结束协程，既避免重复 resume 抛异常，也保证出错时协程不会永不恢复。
 */
class GeocodeCompletion {
    private val completed = AtomicBoolean(false)

    /** @return true 表示本次是第一次完成，调用方可以 resume；false 表示应忽略。 */
    fun complete(): Boolean = completed.compareAndSet(false, true)

    val isCompleted: Boolean get() = completed.get()
}
