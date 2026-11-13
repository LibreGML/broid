package ge.mo.lin.common.prefs

import com.tencent.mmkv.MMKV

/**
 * 礼物飘条已播记录：按 recordNo 去重，跨页面/重启仍有效，避免几天前的送礼反复通知。
 * FIFO 封顶，防止集合无限膨胀。
 */
object GiftBannerSeenStore {
    private const val KEY = "gift_banner_seen_record_nos_v1"
    private const val MAX = 256
    private const val SEP = '\u0001'
    private val lock = Any()
    private val kv: MMKV get() = MMKV.defaultMMKV()

    fun hasSeen(recordNo: String): Boolean = synchronized(lock) {
        val key = recordNo.trim()
        if (key.isEmpty()) return true
        load().contains(key)
    }

    /** @return true 表示首次标记成功，调用方应播放；false 表示已播过。 */
    fun markSeen(recordNo: String): Boolean = synchronized(lock) {
        val key = recordNo.trim()
        if (key.isEmpty()) return false
        val list = load()
        if (list.contains(key)) return false
        list.add(key)
        while (list.size > MAX) {
            list.removeAt(0)
        }
        save(list)
        true
    }

    private fun load(): MutableList<String> =
        kv.decodeString(KEY, "")
            .orEmpty()
            .split(SEP)
            .filter { it.isNotEmpty() }
            .toMutableList()

    private fun save(list: List<String>) {
        kv.encode(KEY, list.joinToString(SEP.toString()))
    }
}
