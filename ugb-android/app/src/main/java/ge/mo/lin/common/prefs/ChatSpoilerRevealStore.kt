package ge.mo.lin.common.prefs

import com.tencent.mmkv.MMKV
import ge.mo.lin.common.network.ChatMessage

/**
 * 剧透遮罩「已揭开」本地持久化：揭开后跨进出会话仍保持揭开。
 *
 * 完整 persistId 形如：`{messageKey}[@scope]#{index}#{plainText}`
 */
object ChatSpoilerRevealStore {
    private val kv: MMKV get() = MMKV.defaultMMKV()

    fun messageKeys(message: ChatMessage): List<String> {
        val out = ArrayList<String>(2)
        val id = message.id.trim()
        if (id.isNotEmpty()) out.add(id)
        val client = message.clientMessageId.trim()
        if (client.isNotEmpty() && client != id) out.add(client)
        return out
    }

    fun primaryMessageKey(message: ChatMessage): String =
        messageKeys(message).firstOrNull().orEmpty()

    fun spoilerPersistId(messageKey: String, index: Int, plainText: String, scopeSuffix: String = ""): String {
        val scope = if (scopeSuffix.isBlank()) "" else "@$scopeSuffix"
        return "$messageKey$scope#$index#$plainText"
    }

    fun isRevealed(persistId: String): Boolean {
        if (persistId.isBlank()) return false
        return kv.decodeBool(flagKey(persistId), false)
    }

    fun markRevealed(persistId: String) {
        if (persistId.isBlank()) return
        kv.encode(flagKey(persistId), true)
    }

    fun markRevealed(message: ChatMessage, index: Int, plainText: String, scopeSuffix: String = "") {
        for (key in messageKeys(message)) {
            markRevealed(spoilerPersistId(key, index, plainText, scopeSuffix))
        }
    }

    fun isRevealed(message: ChatMessage, index: Int, plainText: String, scopeSuffix: String = ""): Boolean {
        for (key in messageKeys(message)) {
            if (isRevealed(spoilerPersistId(key, index, plainText, scopeSuffix))) return true
        }
        return false
    }

    private fun flagKey(persistId: String): String = "chat.spoiler.revealed.$persistId"
}
