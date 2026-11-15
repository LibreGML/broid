package ge.mo.lin.feature.mine

import android.content.Context
import android.view.View
import ge.mo.lin.R
import ge.mo.lin.common.prefs.ChatThemePalette
import ge.mo.lin.common.widget.FocusContextMenu

/** Rounded focus menu shared with the conversation list. */
class ChatMessageActionPopup(
    context: Context,
    private val hasImage: Boolean,
    private val hasLocalMedia: Boolean,
    private val canEdit: Boolean,
    private val canForward: Boolean = true,
    private val allowExternalShare: Boolean = true,
    onAction: (Action) -> Unit,
) {
    enum class Action {
        COPY, FORWARD, DELETE, MULTI, QUOTE, COLLECT,
        REPEAT, REACT, COPY_PHOTO, OPEN_EXTERNAL, EDIT, SCAN_QR, CLEAR_LOCAL,
    }

    private val focusMenu: FocusContextMenu
    init {
        val items = buildList {
            add(Action.COPY to (R.drawable.ic_chat_action_copy to R.string.chat_action_copy))
            if (canForward) {
                add(Action.FORWARD to (R.drawable.ic_chat_action_forward to R.string.chat_action_forward))
            }
            add(Action.DELETE to (R.drawable.ic_chat_action_delete to R.string.chat_action_delete))
            add(Action.MULTI to (R.drawable.ic_chat_action_multi to R.string.chat_action_multi))
            add(Action.QUOTE to (R.drawable.ic_chat_action_quote to R.string.chat_action_quote))
            add(Action.REACT to (R.drawable.ic_chat_action_react to R.string.chat_action_react))
            add(Action.REPEAT to (R.drawable.ic_chat_action_plus_one to R.string.chat_action_repeat))
            if (canEdit) add(Action.EDIT to (R.drawable.ic_chat_action_edit to R.string.chat_action_edit))
            if (hasImage) {
                add(Action.COLLECT to (R.drawable.ic_chat_action_collect to R.string.chat_action_collect))
                add(Action.COPY_PHOTO to (R.drawable.ic_chat_action_copy to R.string.chat_action_copy_photo))
                if (allowExternalShare) {
                    add(Action.OPEN_EXTERNAL to (R.drawable.ic_chat_action_forward to R.string.chat_action_open_external))
                }
                add(Action.SCAN_QR to (R.drawable.ic_chat_action_scan_qr to R.string.chat_action_scan_qr))
            }
            if (hasLocalMedia) {
                add(Action.CLEAR_LOCAL to (R.drawable.ic_chat_action_delete to R.string.chat_action_clear_local))
            }
        }
        focusMenu = FocusContextMenu(
            context,
            context.getString(R.string.chat_context_message_title),
            items.map { (action, pair) ->
                FocusContextMenu.Item(context.getString(pair.second), pair.first, action == Action.DELETE) {
                    onAction(action)
                }
            },
            themePalette = ChatThemePalette.current(),
        )
    }
    fun showAbove(anchor: View) = focusMenu.show(anchor)
    fun dismiss() = focusMenu.dismiss()
}
