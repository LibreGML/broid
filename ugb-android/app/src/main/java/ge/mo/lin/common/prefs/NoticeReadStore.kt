package ge.mo.lin.common.prefs

import com.tencent.mmkv.MMKV

/**
 * 消息页公告入口已读水位：按 noticeType 记录已读到的最大 notice id。
 * 点进对应列表即抬高水位；仅当服务端出现更大 id 时重新显示角标。
 */
object NoticeReadStore {
    private val kv: MMKV get() = MMKV.defaultMMKV()

    fun lastReadId(noticeType: String): Long =
        kv.decodeLong(readKey(noticeType), 0L)

    /** 最近一次拉取到的该类型最新 id（用于点进时乐观已读）。 */
    fun newestKnownId(noticeType: String): Long =
        kv.decodeLong(newestKey(noticeType), 0L)

    fun rememberNewest(noticeType: String, newestId: Long) {
        if (newestId <= 0L) return
        if (newestId > newestKnownId(noticeType)) {
            kv.encode(newestKey(noticeType), newestId)
        }
        // 点进时尚未拉到最新 id：下次记住最新 id 时立刻抬水位，避免角标弹回。
        if (kv.decodeBool(pendingKey(noticeType), false)) {
            markReadUpTo(noticeType, newestId)
            kv.encode(pendingKey(noticeType), false)
        }
    }

    /** 将水位抬到 [newestId]（仅当更大时写入）。 */
    fun markReadUpTo(noticeType: String, newestId: Long) {
        if (newestId <= 0L) return
        if (newestId > newestKnownId(noticeType)) {
            kv.encode(newestKey(noticeType), newestId)
        }
        val prev = lastReadId(noticeType)
        if (newestId > prev) {
            kv.encode(readKey(noticeType), newestId)
        }
        kv.encode(pendingKey(noticeType), false)
    }

    /** 点进入口：按已知最新 id 立刻已读；未知则挂起，待下次拉取对齐。 */
    fun markOpened(noticeType: String) {
        val known = newestKnownId(noticeType)
        if (known > 0L) {
            markReadUpTo(noticeType, known)
        } else {
            kv.encode(pendingKey(noticeType), true)
        }
    }

    fun hasUnread(newestId: Long, noticeType: String): Boolean {
        if (newestId <= 0L) return false
        if (kv.decodeBool(pendingKey(noticeType), false)) return false
        return newestId > lastReadId(noticeType)
    }

    /**
     * 官方公告数字角标：用首页条目精确计数；若整页皆未读且 total 更大，则用 total（封顶 99）。
     */
    fun unreadCount(
        itemsNewestFirst: List<Long>,
        total: Long,
        noticeType: String,
    ): Int {
        if (total <= 0L || itemsNewestFirst.isEmpty()) return 0
        if (kv.decodeBool(pendingKey(noticeType), false)) return 0
        val last = lastReadId(noticeType)
        val unreadOnPage = itemsNewestFirst.count { it > last }
        if (unreadOnPage == 0) return 0
        val oldestOnPage = itemsNewestFirst.last()
        val count = if (oldestOnPage > last && total > itemsNewestFirst.size) {
            total
        } else {
            unreadOnPage.toLong()
        }
        return count.coerceAtMost(99L).toInt()
    }

    private fun readKey(noticeType: String): String = "notice_last_read_id_$noticeType"

    private fun newestKey(noticeType: String): String = "notice_newest_id_$noticeType"

    private fun pendingKey(noticeType: String): String = "notice_pending_open_$noticeType"
}
