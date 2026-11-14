package ge.mo.lin.feature.mine

import android.text.Spannable
import android.text.Spanned
import ge.mo.lin.common.network.ChatMessage
import ge.mo.lin.common.prefs.ChatSpoilerRevealStore

/** 给遮罩打 persistId，并按本地「已揭开」记录恢复状态。 */
internal fun CharSequence.withSpoilerPersistState(
    message: ChatMessage,
    scopeSuffix: String = "",
): CharSequence {
    val sp = this as? Spannable ?: return this
    val spans = sp.getSpans(0, sp.length, ChatSpoilerSpan::class.java)
        .sortedBy { sp.getSpanStart(it) }
    if (spans.isEmpty()) return sp
    val primary = ChatSpoilerRevealStore.primaryMessageKey(message)
    spans.forEachIndexed { index, span ->
        span.persistScope = scopeSuffix
        span.persistIndex = index
        if (primary.isNotEmpty()) {
            span.persistId = ChatSpoilerRevealStore.spoilerPersistId(
                messageKey = primary,
                index = index,
                plainText = span.plainText,
                scopeSuffix = scopeSuffix,
            )
        }
        if (ChatSpoilerRevealStore.isRevealed(message, index, span.plainText, scopeSuffix)) {
            span.revealProgress = 1f
            // server/client 双写，避免本地 id → 服务端 id 后丢状态
            ChatSpoilerRevealStore.markRevealed(message, index, span.plainText, scopeSuffix)
        }
    }
    return sp
}

internal fun Spanned.spoilerIndexOf(span: ChatSpoilerSpan): Int {
    if (span.persistIndex >= 0) return span.persistIndex
    val spans = getSpans(0, length, ChatSpoilerSpan::class.java)
        .sortedBy { getSpanStart(it) }
    return spans.indexOf(span)
}
