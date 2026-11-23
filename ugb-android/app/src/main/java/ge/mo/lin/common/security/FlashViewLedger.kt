package ge.mo.lin.common.security

import android.content.Context
import android.content.SharedPreferences
import ge.mo.lin.common.network.NetworkModule

/**
 * 接收方闪照「已查看」本地账本（#11）。
 *
 * 闪照的「一次性」不能只依赖服务端 burn 成功：网络失败、进程被杀时 burn 没落库，
 * 服务端仍是 PENDING，图片会被再次打开。这里在**展示之前**就落盘标记已查看，
 * 之后本机一律视为已销毁，并在 burn 成功前持续补偿重试。
 * 只存会话 / 消息 ID，不存图片地址等内容。
 */
object FlashViewLedger {
    private const val VIEWED = "v"
    private const val PENDING_BURN = "p"

    private lateinit var preferences: SharedPreferences

    fun initialize(context: Context) {
        preferences = context.getSharedPreferences("flash_view_ledger", Context.MODE_PRIVATE)
    }

    private fun key(conversationId: String, messageId: String) =
        "${NetworkModule.sessions.userId}|$conversationId|$messageId"

    fun isViewed(conversationId: String, messageId: String): Boolean =
        preferences.contains(key(conversationId, messageId))

    /** 展示前调用；同步写盘，写不进去就不展示。 */
    fun markViewed(conversationId: String, messageId: String): Boolean =
        preferences.edit().putString(key(conversationId, messageId), PENDING_BURN).commit()

    fun markBurned(conversationId: String, messageId: String) {
        preferences.edit().putString(key(conversationId, messageId), VIEWED).apply()
    }

    /** 当前账号在该会话里已查看但服务端还没确认销毁的消息 ID。 */
    fun pendingBurns(conversationId: String): List<String> {
        val prefix = "${NetworkModule.sessions.userId}|$conversationId|"
        return preferences.all.entries
            .filter { it.key.startsWith(prefix) && it.value == PENDING_BURN }
            .map { it.key.removePrefix(prefix) }
    }
}
