package ge.mo.lin.common.data

import ge.mo.lin.common.network.ApiService
import ge.mo.lin.common.network.ConversationList
import ge.mo.lin.common.network.ConversationSettingsRequest
import ge.mo.lin.common.network.HideConversationResult
import ge.mo.lin.common.network.MarkAllReadResult
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.network.OkFlag

/** 会话列表数据源（/api/conversations），envelope 在此解包。 */
class ConversationRepository(private val api: ApiService = NetworkModule.api) {

    suspend fun conversations(): ConversationList = api.conversations().data

    suspend fun markAllRead(): MarkAllReadResult = api.markAllRead().data

    suspend fun setPinned(conversationId: String, pinned: Boolean): OkFlag =
        api.updateConversationSettings(
            conversationId,
            ConversationSettingsRequest(pinned = pinned),
        ).data

    suspend fun setMuted(conversationId: String, muted: Boolean): OkFlag =
        api.updateConversationSettings(
            conversationId,
            ConversationSettingsRequest(muted = muted),
        ).data

    suspend fun markUnread(conversationId: String): OkFlag =
        api.markConversationUnread(conversationId).data

    suspend fun hide(conversationId: String): HideConversationResult =
        api.hideConversation(conversationId).data
}
