package ge.mo.lin.feature.mine

/**
 * 软刷新轮询的开闸。
 *
 * 2.5s 轮询挂在 lifecycleScope 上：页面被下一个 Activity 盖住（stopped）后协程照跑，
 * 后台持续拉会话列表。改成只在 started 时轮询，onStop 立刻停。
 */
class ChatPollGate {
    private var starts = 0

    fun onStart() {
        starts++
    }

    /** 成对调用也不会把计数减成负数（onStart 可能重复触发）。 */
    fun onStop() {
        if (starts > 0) starts--
    }

    val shouldRun: Boolean get() = starts > 0

    fun reset() {
        starts = 0
    }
}
