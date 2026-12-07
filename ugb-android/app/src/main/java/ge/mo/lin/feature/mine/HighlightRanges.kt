package ge.mo.lin.feature.mine

/**
 * 搜索结果的高亮区间。
 *
 * 原先用「原文转小写后的下标」去套原串：大小写折叠会改变长度
 * （土耳其语 İ 小写后是两个码点、德语 ß 大写后是 SS），下标整体错位甚至越界。
 * 这里直接用原文做大小写不敏感匹配，区间天然落在原文上。
 */
object HighlightRanges {
    fun findAll(text: String, query: String): List<IntRange> {
        val needle = query.trim()
        if (needle.isEmpty() || text.isEmpty() || needle.length > text.length) return emptyList()
        val ranges = ArrayList<IntRange>(4)
        var start = 0
        val limit = text.length - needle.length
        while (start <= limit) {
            val index = text.indexOf(needle, start, ignoreCase = true)
            if (index < 0) break
            ranges += index until index + needle.length
            start = index + needle.length
        }
        return ranges
    }
}
