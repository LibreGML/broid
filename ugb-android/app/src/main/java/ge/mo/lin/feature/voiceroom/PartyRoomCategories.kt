package ge.mo.lin.feature.voiceroom

import ge.mo.lin.common.network.PartyCategory

/** 首页：顶栏收藏/精选；副栏女神/男神/最近。分类作标签筛选，不区分玩法房型。 */
object PartyRoomCategories {
    const val GODDESS = "GODDESS"
    const val GOD = "GOD"
    /** 本地副栏：语聊房观看历史（非服务端 category）。 */
    const val RECENT = "RECENT"

    private val homeTabIds = setOf(GODDESS, GOD)

    fun isHomeTab(id: String): Boolean =
        id.trim().uppercase() in homeTabIds

    fun isRecentTab(id: String?): Boolean =
        id.equals(RECENT, ignoreCase = true)

    fun filterHomeTabs(items: List<PartyCategory>): List<PartyCategory> =
        items.filter { isHomeTab(it.id) }
            .sortedBy { if (it.id.equals(GODDESS, true)) 0 else 1 }

    fun displayLabel(id: String, fallback: String = id): String = when (id.trim().uppercase()) {
        GODDESS, "GIRL" -> "女神"
        GOD, "BOY", "MALE" -> "男神"
        RECENT -> "最近"
        else -> fallback.ifBlank { id }
    }
}
