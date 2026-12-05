package ge.mo.lin.feature.friend

/**
 * 「换一批」分页策略：服务端首屏可能已经容下全部结果（hasMore=false）。
 * 此时再请求第 2 页只会拿到空列表并把当前列表清空，因此必须禁用，而不是「回第 1 页」。
 */
object DiscoverShufflePolicy {
    /**
     * @param page 当前页（0 表示尚未初始化）
     * @param hasMore 服务端是否还有下一页
     * @param total 结果总数
     * @param pageSize 每页条数
     * @return 下一页页码；null 表示不该发请求（只有一页，换一批无意义）。
     */
    fun nextPage(page: Int, hasMore: Boolean, total: Long, pageSize: Int): Int? {
        if (pageSize <= 0) return null
        return when {
            hasMore && page > 0 -> page + 1
            hasMore -> 2
            page > 1 -> 1
            // 只有一页：结果全在首屏里，换一批没有下页可取。
            total > pageSize -> 1
            else -> null
        }
    }

    /** 按钮可用性：与 [nextPage] 同源，避免 UI 可点但请求被拒。 */
    fun canShuffle(page: Int, hasMore: Boolean, total: Long, pageSize: Int): Boolean =
        nextPage(page, hasMore, total, pageSize) != null
}
