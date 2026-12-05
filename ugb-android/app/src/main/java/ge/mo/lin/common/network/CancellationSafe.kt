package ge.mo.lin.common.network

import kotlinx.coroutines.CancellationException

/**
 * 页面协程里的网络调用封装。
 *
 * 直接 `runCatching { api.xxx() }` 会把 CancellationException 也当成业务失败，
 * 页面销毁后仍然拿着已回收的视图去弹提示。这里让取消继续向上抛，只把真正的
 * 失败交给调用方处理。
 */
object CancellationSafe {
    suspend fun <T> call(block: suspend () -> T): Result<T> = try {
        Result.success(block())
    } catch (cancelled: CancellationException) {
        throw cancelled
    } catch (failure: Throwable) {
        Result.failure(failure)
    }
}
