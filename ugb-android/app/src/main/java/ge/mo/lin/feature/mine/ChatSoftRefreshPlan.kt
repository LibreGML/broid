package ge.mo.lin.feature.mine

/**
 * 软刷新要不要整页重渲染。
 *
 * 原先只要服务端列表和本地不一样就整页重拉：用户从搜索结果跳到一条旧消息、
 * 正在往回翻历史时，2.5s 后的软刷新把整页覆盖回末尾，跳转位置直接丢失。
 * 只有「停在底部」时才整体重渲染；否则只累计新消息数、等用户自己滑回底部。
 */
object ChatSoftRefreshPlan {
    data class Plan(val rerender: Boolean, val appended: Int)

    fun plan(currentIds: List<String>, incomingIds: List<String>, atBottom: Boolean): Plan {
        if (incomingIds == currentIds) return Plan(rerender = false, appended = 0)
        if (currentIds.isEmpty()) return Plan(rerender = true, appended = incomingIds.size)
        val appended = (incomingIds.size - currentIds.size).coerceAtLeast(0)
        if (!atBottom) {
            // 用户正在看历史：不覆盖视图，只把「来了几条」交给滚动按钮计数。
            return Plan(rerender = false, appended = appended)
        }
        return Plan(rerender = true, appended = appended)
    }
}
