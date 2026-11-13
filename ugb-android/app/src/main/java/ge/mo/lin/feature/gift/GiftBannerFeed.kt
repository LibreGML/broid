package ge.mo.lin.feature.gift

import ge.mo.lin.common.network.RecentGiftItem
import ge.mo.lin.common.prefs.GiftBannerSeenStore
import java.time.Instant
import java.time.OffsetDateTime
import java.time.format.DateTimeParseException

/**
 * 首页/我的页礼物飘条共用策略：
 * - 全站一条队列：各语聊房送礼汇入同一 recent 流，按时间先后逐条播
 * - 仅播 [MAX_AGE_MS] 内的新鲜事件，过期直接丢弃
 * - 按 recordNo 本地已读去重，每条事件整机只通知一次
 */
object GiftBannerFeed {
    /** 与服务端 recentGiftMaxAge 对齐：超过则不再作为通知展示。 */
    const val MAX_AGE_MS = 2L * 60L * 60L * 1000L

    fun playable(
        items: List<RecentGiftItem>,
        nowMs: Long = System.currentTimeMillis(),
        hasSeen: (String) -> Boolean = GiftBannerSeenStore::hasSeen,
    ): List<RecentGiftItem> {
        return items
            .asSequence()
            .filter { it.recordNo.isNotBlank() && it.roomId.isNotBlank() }
            .filter { isFresh(it, nowMs) }
            .filter { !hasSeen(it.recordNo) }
            .sortedBy { createdAtMillis(it.createdAt) ?: Long.MAX_VALUE }
            .distinctBy { it.recordNo }
            .toList()
    }

    /** 首页静态条：只展示仍新鲜的最新一条，否则回落文明占位。 */
    fun latestFresh(
        items: List<RecentGiftItem>,
        nowMs: Long = System.currentTimeMillis(),
    ): RecentGiftItem? {
        return items
            .asSequence()
            .filter { it.roomId.isNotBlank() && isFresh(it, nowMs) }
            .maxByOrNull { createdAtMillis(it.createdAt) ?: 0L }
    }

    fun isFresh(item: RecentGiftItem, nowMs: Long = System.currentTimeMillis()): Boolean {
        val created = createdAtMillis(item.createdAt) ?: return false
        val age = nowMs - created
        return age in 0L..MAX_AGE_MS
    }

    fun createdAtMillis(raw: String?): Long? {
        if (raw.isNullOrBlank()) return null
        return try {
            Instant.parse(raw).toEpochMilli()
        } catch (_: DateTimeParseException) {
            try {
                OffsetDateTime.parse(raw).toInstant().toEpochMilli()
            } catch (_: DateTimeParseException) {
                null
            }
        }
    }
}
