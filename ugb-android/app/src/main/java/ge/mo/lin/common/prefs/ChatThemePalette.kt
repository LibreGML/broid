package ge.mo.lin.common.prefs

import android.graphics.Color
import androidx.core.graphics.ColorUtils
import ge.mo.lin.common.ui.OutgoingBubbleDrawable
import kotlin.math.abs
import kotlin.math.roundToInt

/**
 * 聊天主题色板。五种预设均为手工调色；持久化存 [id]，读时按 id 还原，重启不丢。
 */
data class ChatThemePalette(
    val id: String,
    val label: String,
    val accent: Int,
    val bubbleStart: Int,
    val bubbleEnd: Int,
    val soft: Int,
    val button: Int,
    val onButton: Int,
    val border: Int,
    val focus: Int,
    val hint: Int,
    val ink: Int,
    val ripple: Int,
    val pageBg: Int,
    val chromeSoft: Int,
    val receiptRead: Int,
    val editorIndicator: Int,
    val editorSelection: Int,
    val menuIconBg: Int,
    val menuIconTint: Int,
    /** 色卡外圈 / 选中描边 */
    val swatchRing: Int = accent,
) {
    fun toBubblePalette(): OutgoingBubbleDrawable.Palette =
        OutgoingBubbleDrawable.Palette(mid = accent, start = bubbleStart, end = bubbleEnd)

    companion object {
        const val DEFAULT_ID = "purple"

        /** 与历史默认紫气泡一致 */
        const val DEFAULT_ACCENT = 0xFF8068BA.toInt()

        val PRESETS: List<ChatThemePalette> = listOf(
            // 幻紫：沿用原 chat_composer_colors 锚点，渐变微抬对比
            craft(
                id = "purple",
                label = "幻紫",
                accent = 0xFF8068BA.toInt(),
                bubbleStart = 0xFF9A78C9.toInt(),
                bubbleEnd = 0xFF6B63B0.toInt(),
                soft = 0xFFF1EDF8.toInt(),
                button = 0xFFDFD9EE.toInt(),
                onButton = 0xFF66518D.toInt(),
                border = 0xFFE3DDEE.toInt(),
                focus = 0xFFB3A4D5.toInt(),
                hint = 0xFFA49AB5.toInt(),
                ink = 0xFF3D3647.toInt(),
                pageBg = 0xFFF7F5FA.toInt(),
                chromeSoft = 0xCCF1EDF8.toInt(),
                receiptRead = 0xFFA18AC8.toInt(),
            ),
            // 天蓝：清透天空蓝，偏冷干净
            craft(
                id = "sky",
                label = "天蓝",
                accent = 0xFF2B9FE8.toInt(),
                bubbleStart = 0xFF4DB4F2.toInt(),
                bubbleEnd = 0xFF1A84C9.toInt(),
                soft = 0xFFE8F5FC.toInt(),
                button = 0xFFD5ECF8.toInt(),
                onButton = 0xFF1E6FA3.toInt(),
                border = 0xFFCDE6F5.toInt(),
                focus = 0xFF7EC4EB.toInt(),
                hint = 0xFF7FA8C2.toInt(),
                ink = 0xFF2A3A48.toInt(),
                pageBg = 0xFFF3F9FD.toInt(),
                chromeSoft = 0xCCE8F5FC.toInt(),
                receiptRead = 0xFF5BAAD9.toInt(),
            ),
            // 石墨：克制冷灰，偏商务
            craft(
                id = "slate",
                label = "石墨",
                accent = 0xFF6B7A8F.toInt(),
                bubbleStart = 0xFF8494A8.toInt(),
                bubbleEnd = 0xFF556274.toInt(),
                soft = 0xFFF1F3F6.toInt(),
                button = 0xFFE2E6EB.toInt(),
                onButton = 0xFF3D4A5C.toInt(),
                border = 0xFFD8DDE4.toInt(),
                focus = 0xFFA0ABB8.toInt(),
                hint = 0xFF8B95A3.toInt(),
                ink = 0xFF2F3640.toInt(),
                pageBg = 0xFFF6F7F9.toInt(),
                chromeSoft = 0xCCF1F3F6.toInt(),
                receiptRead = 0xFF7E8C9E.toInt(),
            ),
            // 梦粉：柔粉不刺眼，偏浪漫
            craft(
                id = "dream",
                label = "梦粉",
                accent = 0xFFE891B8.toInt(),
                bubbleStart = 0xFFF0A8C9.toInt(),
                bubbleEnd = 0xFFD67AA3.toInt(),
                soft = 0xFFFDF0F6.toInt(),
                button = 0xFFF8DCEC.toInt(),
                onButton = 0xFFA14E78.toInt(),
                border = 0xFFF3D5E5.toInt(),
                focus = 0xFFE8AFC9.toInt(),
                hint = 0xFFC48AA8.toInt(),
                ink = 0xFF4A3040.toInt(),
                pageBg = 0xFFFFF7FB.toInt(),
                chromeSoft = 0xCCFDF0F6.toInt(),
                receiptRead = 0xFFD98BB0.toInt(),
            ),
            // 青绿：清爽 teal，偏自然
            craft(
                id = "teal",
                label = "青绿",
                accent = 0xFF2ABBA4.toInt(),
                bubbleStart = 0xFF3FCBB5.toInt(),
                bubbleEnd = 0xFF1A9582.toInt(),
                soft = 0xFFE6F7F4.toInt(),
                button = 0xFFD0EFE9.toInt(),
                onButton = 0xFF1B7A6B.toInt(),
                border = 0xFFC5E8E1.toInt(),
                focus = 0xFF7BCFBF.toInt(),
                hint = 0xFF7AA99F.toInt(),
                ink = 0xFF2A3F3B.toInt(),
                pageBg = 0xFFF2FAF8.toInt(),
                chromeSoft = 0xCCE6F7F4.toInt(),
                receiptRead = 0xFF4DB5A0.toInt(),
            ),
        )

        val DEFAULT: ChatThemePalette = PRESETS.first { it.id == DEFAULT_ID }

        fun current(): ChatThemePalette = byId(ChatPrefs.themeId)

        fun byId(id: String?): ChatThemePalette {
            val key = canonicalId(id)
            return PRESETS.firstOrNull { it.id == key } ?: DEFAULT
        }

        fun canonicalId(id: String?): String {
            val raw = id?.trim()?.lowercase().orEmpty()
            if (raw.isBlank()) return DEFAULT_ID
            // 旧 id / 别名迁移
            return when (raw) {
                "purple", "幻紫" -> "purple"
                "sky", "天蓝", "blue" -> "sky"
                "slate", "石墨", "gray", "grey" -> "slate"
                "dream", "梦粉", "pink", "rose" -> "dream"
                "teal", "青绿", "green", "cyan" -> "teal"
                // 已下架主题 → 最近邻
                "coral", "amber", "indigo" -> "dream"
                else -> if (PRESETS.any { it.id == raw }) raw else DEFAULT_ID
            }
        }

        /** 旧版只存 ARGB 时，按色相距离映射到五色之一。 */
        fun nearestId(accentArgb: Int): String {
            val hsl = FloatArray(3)
            ColorUtils.colorToHSL(accentArgb or 0xFF000000.toInt(), hsl)
            var best = DEFAULT
            var bestScore = Float.MAX_VALUE
            for (p in PRESETS) {
                val ph = FloatArray(3)
                ColorUtils.colorToHSL(p.accent, ph)
                var dh = abs(hsl[0] - ph[0])
                if (dh > 180f) dh = 360f - dh
                val score = dh + abs(hsl[1] - ph[1]) * 40f + abs(hsl[2] - ph[2]) * 60f
                if (score < bestScore) {
                    bestScore = score
                    best = p
                }
            }
            return best.id
        }

        /** @deprecated 仅兼容旧调用；新代码请用 [byId] / [current]。 */
        fun fromAccent(raw: Int): ChatThemePalette = byId(nearestId(raw))

        fun normalizeAccent(raw: Int): Int = byId(nearestId(raw)).accent

        fun presetIdForAccent(accent: Int): String = nearestId(accent)

        private fun craft(
            id: String,
            label: String,
            accent: Int,
            bubbleStart: Int,
            bubbleEnd: Int,
            soft: Int,
            button: Int,
            onButton: Int,
            border: Int,
            focus: Int,
            hint: Int,
            ink: Int,
            pageBg: Int,
            chromeSoft: Int,
            receiptRead: Int,
        ): ChatThemePalette {
            val hsl = FloatArray(3)
            ColorUtils.colorToHSL(accent, hsl)
            fun withAlpha(color: Int, alpha: Float): Int {
                val a = (alpha.coerceIn(0f, 1f) * 255f).roundToInt()
                return Color.argb(a, Color.red(color), Color.green(color), Color.blue(color))
            }
            return ChatThemePalette(
                id = id,
                label = label,
                accent = accent,
                bubbleStart = bubbleStart,
                bubbleEnd = bubbleEnd,
                soft = soft,
                button = button,
                onButton = onButton,
                border = border,
                focus = focus,
                hint = hint,
                ink = ink,
                ripple = withAlpha(accent, 0.16f),
                pageBg = pageBg,
                chromeSoft = chromeSoft,
                receiptRead = receiptRead,
                editorIndicator = focus,
                editorSelection = withAlpha(accent, 0.22f),
                menuIconBg = soft,
                menuIconTint = onButton,
                swatchRing = accent,
            )
        }
    }
}
