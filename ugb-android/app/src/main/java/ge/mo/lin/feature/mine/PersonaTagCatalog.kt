package ge.mo.lin.feature.mine

/**
 * 交友特征标签：MBTI（单选）+ 运动/游戏（多选）。
 * 仍以扁平 [List]<[String]> 落库，按集合归属拆分。
 */
object PersonaTagCatalog {
    /** 个人主页与交友卡片：最多 6 个标签。 */
    const val MAX_TOTAL = 6

    val MBTI: List<String> = listOf(
        "ESFP", "ESTP", "ISFP", "ISTP",
        "ESFJ", "ESTJ", "ISFJ", "ISTJ",
        "ENFP", "ENFJ", "INFP", "INFJ",
        "ENTP", "ENTJ", "INTP", "INTJ",
    )

    val SPORTS: List<String> = listOf(
        "极限运动", "库里", "梅西", "C罗", "科比", "各种球类", "撸铁狂魔", "世界杯",
        "NBA", "跑步", "游泳", "滑冰", "网球王子", "羽毛球", "乒乓球", "足球",
        "篮球王", "赛车", "滑翔", "跳伞", "蹦极", "攀岩", "越野", "马术",
        "瑜伽", "高尔夫", "单车骑行", "潜水", "街头滑板", "冲浪", "拳击", "滑雪",
    )

    val GAMES: List<String> = listOf(
        "养成类", "经营类", "策略类", "模拟人生", "RNG", "EDG", "重庆狼队", "AG",
        "拳皇", "哈利波特", "我的世界", "宝可梦", "qq飞车", "消消乐", "明日方舟", "守望先锋",
        "永劫无间", "分手厨房", "剑三", "塞尔达", "崩坏3", "斗罗大陆", "魔兽世界", "阴阳师",
        "狼人杀", "绝地求生", "炉石传说", "穿越火线", "CSGO", "第五人格", "switch", "蛋仔派对",
        "Steam", "双人成行", "原神", "LOL", "吃鸡", "王者荣耀", "游戏解说", "金铲铲之战",
        "光遇",
    )

    private val mbtiSet = MBTI.toSet()
    private val sportsSet = SPORTS.toSet()
    private val gamesSet = GAMES.toSet()

    data class Selection(
        val mbti: String? = null,
        val sports: Set<String> = emptySet(),
        val games: Set<String> = emptySet(),
    ) {
        fun flatten(): List<String> {
            val out = ArrayList<String>(1 + sports.size + games.size)
            mbti?.takeIf { it.isNotBlank() }?.let { out.add(it) }
            out.addAll(sports.filter { it.isNotBlank() })
            out.addAll(games.filter { it.isNotBlank() })
            return out.distinct().take(MAX_TOTAL)
        }

        fun totalCount(): Int = flatten().size
    }

    fun parse(tags: List<String>): Selection {
        var mbti: String? = null
        val sports = linkedSetOf<String>()
        val games = linkedSetOf<String>()
        tags.map { it.trim() }.filter { it.isNotBlank() }.forEach { tag ->
            when {
                mbtiSet.contains(tag) && mbti == null -> mbti = tag
                sportsSet.contains(tag) -> sports.add(tag)
                gamesSet.contains(tag) -> games.add(tag)
                // 旧人设等未知标签：尽量挂到游戏区末尾展示，保存时会被新选择覆盖
                else -> games.add(tag)
            }
        }
        return Selection(mbti, sports, games)
    }

    fun flattenDisplay(tags: List<String>): List<String> = parse(tags).flatten()

    fun isMbti(tag: String): Boolean = mbtiSet.contains(tag.trim())

    /** 仅保留白名单标签，避免脏数据导致 PATCH 校验失败。 */
    fun sanitize(tags: List<String>): List<String> =
        parse(tags.filter { tag ->
            val t = tag.trim()
            mbtiSet.contains(t) || sportsSet.contains(t) || gamesSet.contains(t)
        }).flatten()
}
