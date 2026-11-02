package ge.mo.lin.feature.mine

import ge.mo.lin.common.network.ChatMessage
import ge.mo.lin.feature.game.dual.MiniGameInvite

object ChatTextEditPolicy {
    fun canEdit(message: ChatMessage, actorId: String): Boolean =
        actorId.isNotBlank() && message.senderId == actorId &&
            message.id.toLongOrNull()?.let { it > 0 } == true &&
            message.type == "TEXT" && message.deliveryStatus == "SENT" &&
            MiniGameInvite.parse(message.content) == null
}
