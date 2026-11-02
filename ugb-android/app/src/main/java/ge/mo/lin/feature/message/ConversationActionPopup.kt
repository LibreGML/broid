package ge.mo.lin.feature.message

import android.content.Context
import android.view.View
import ge.mo.lin.R
import ge.mo.lin.common.widget.FocusContextMenu

class ConversationActionPopup(context: Context, pinned: Boolean, muted: Boolean, onAction: (Action) -> Unit) {
    enum class Action { PIN, UNREAD, MUTE, DELETE }
    private val menu = FocusContextMenu(context, context.getString(R.string.chat_context_conversation_title), listOf(
        FocusContextMenu.Item(context.getString(if (pinned) R.string.conversation_action_unpin else R.string.conversation_action_pin), R.drawable.ic_context_pin) { onAction(Action.PIN) },
        FocusContextMenu.Item(context.getString(R.string.conversation_action_unread), R.drawable.ic_context_unread) { onAction(Action.UNREAD) },
        FocusContextMenu.Item(context.getString(if (muted) R.string.conversation_action_unmute else R.string.conversation_action_mute), R.drawable.ic_context_mute) { onAction(Action.MUTE) },
        FocusContextMenu.Item(context.getString(R.string.conversation_action_delete), R.drawable.ic_chat_action_delete, true) { onAction(Action.DELETE) },
    ), previewCornerRadiusDp = 24f)
    fun showAt(anchor: View) = menu.show(anchor)
}
