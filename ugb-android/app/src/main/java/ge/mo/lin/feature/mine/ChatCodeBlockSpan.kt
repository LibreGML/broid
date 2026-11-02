package ge.mo.lin.feature.mine

/**
 * 代码块标记：整块圆角底 / 复制图标由 [ChatMessageTextView] 绘制；
 * 左内边距另挂 [android.text.style.LeadingMarginSpan.Standard]。
 */
internal class ChatCodeBlockSpan(
    val backgroundColor: Int,
    val radiusPx: Float,
    val padVPx: Float,
    val code: String,
    val iconTint: Int,
)
