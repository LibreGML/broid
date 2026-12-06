package ge.mo.lin.common.util

import kotlinx.coroutines.CancellationException

/**
 * 和 runCatching 一样兜底，但协程取消必须继续向上传播。
 *
 * runCatching 会吞掉 CancellationException：离开页面时协程被取消，却被当成
 * 「请求失败」进入 onFailure —— 弹出 “StandaloneCoroutine was cancelled”，
 * 后续代码还会在已经离开的页面上继续跑（刷新列表、写状态）。
 * 与 runCatching 一样是 inline，所以在 launch {} 里可以直接包挂起调用。
 */
inline fun <T> runCatchingCancellable(block: () -> T): Result<T> =
    try {
        Result.success(block())
    } catch (cancelled: CancellationException) {
        throw cancelled
    } catch (error: Throwable) {
        Result.failure(error)
    }
