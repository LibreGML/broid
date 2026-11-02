package ge.mo.lin.common.util

/** 可选声线白名单；历史「磁性音/温柔音」等一律视为未设置。 */
object VoiceTypes {
    val ALL = listOf("甜妹音", "御姐音", "萝莉音", "正太音", "少年音", "大叔音")

    fun normalize(raw: String?): String? {
        val value = raw?.trim()?.takeIf { it.isNotEmpty() } ?: return null
        return value.takeIf { it in ALL }
    }
}
