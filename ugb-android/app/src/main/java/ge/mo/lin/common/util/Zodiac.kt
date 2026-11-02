package ge.mo.lin.common.util

/**
 * 统一星座推算（西式日期分界，与编辑资料页历史规则一致）。
 * 支持生日串分隔符 `-` / `.` / `/`。
 */
object Zodiac {
    val ALL_NAMES: List<String> = listOf(
        "白羊座", "金牛座", "双子座", "巨蟹座",
        "狮子座", "处女座", "天秤座", "天蝎座",
        "射手座", "摩羯座", "水瓶座", "双鱼座",
    )

    fun fromBirthday(birthday: String?): String? {
        if (birthday.isNullOrBlank()) return null
        val parts = birthday.trim().split("-", ".", "/")
        val month = parts.getOrNull(1)?.toIntOrNull() ?: return null
        val day = parts.getOrNull(2)?.toIntOrNull() ?: return null
        if (month !in 1..12 || day !in 1..31) return null
        return of(month, day)
    }

    fun of(month: Int, day: Int): String = when (month) {
        1 -> if (day < 20) "摩羯座" else "水瓶座"
        2 -> if (day < 19) "水瓶座" else "双鱼座"
        3 -> if (day < 21) "双鱼座" else "白羊座"
        4 -> if (day < 20) "白羊座" else "金牛座"
        5 -> if (day < 21) "金牛座" else "双子座"
        6 -> if (day < 22) "双子座" else "巨蟹座"
        7 -> if (day < 23) "巨蟹座" else "狮子座"
        8 -> if (day < 23) "狮子座" else "处女座"
        9 -> if (day < 23) "处女座" else "天秤座"
        10 -> if (day < 24) "天秤座" else "天蝎座"
        11 -> if (day < 23) "天蝎座" else "射手座"
        12 -> if (day < 22) "射手座" else "摩羯座"
        else -> "摩羯座"
    }

    /** 「摩羯座 · 2000-01-01」；无生日返回 null。 */
    fun labelWithBirthday(birthday: String?): String? {
        val z = fromBirthday(birthday) ?: return null
        val normalized = birthday!!.trim().replace('.', '-').replace('/', '-')
        return "$z · $normalized"
    }
}
