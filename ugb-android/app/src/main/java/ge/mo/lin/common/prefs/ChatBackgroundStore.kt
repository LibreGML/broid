package ge.mo.lin.common.prefs

import android.content.Context
import android.net.Uri
import com.tencent.mmkv.MMKV
import java.io.File
import java.io.FileOutputStream

/** 按会话本地保存聊天背景图（相册选图 → filesDir，MMKV 记路径）。 */
object ChatBackgroundStore {
    private val kv: MMKV get() = MMKV.defaultMMKV()

    fun hasCustom(conversationId: String): Boolean =
        path(conversationId)?.let { File(it).isFile } == true

    fun path(conversationId: String): String? {
        val key = keyOf(conversationId) ?: return null
        val stored = kv.decodeString(mmkvKey(key), null)?.takeIf { it.isNotBlank() } ?: return null
        return if (File(stored).isFile) stored else {
            kv.removeValueForKey(mmkvKey(key))
            null
        }
    }

    fun setFromUri(context: Context, conversationId: String, uri: Uri): Boolean {
        val key = keyOf(conversationId) ?: return false
        val dir = File(context.filesDir, "chat_bg").apply { mkdirs() }
        val dest = File(dir, "$key.jpg")
        return try {
            context.contentResolver.openInputStream(uri)?.use { input ->
                FileOutputStream(dest).use { output -> input.copyTo(output) }
            } ?: return false
            kv.encode(mmkvKey(key), dest.absolutePath)
            true
        } catch (_: Exception) {
            false
        }
    }

    fun clear(context: Context, conversationId: String) {
        val key = keyOf(conversationId) ?: return
        val path = kv.decodeString(mmkvKey(key), null)
        kv.removeValueForKey(mmkvKey(key))
        path?.let { runCatching { File(it).delete() } }
        runCatching { File(File(context.filesDir, "chat_bg"), "$key.jpg").delete() }
    }

    private fun keyOf(conversationId: String): String? {
        val raw = conversationId.trim()
        if (raw.isEmpty()) return null
        return raw.replace(Regex("[^A-Za-z0-9_-]"), "_").take(80)
    }

    private fun mmkvKey(safeConversationKey: String): String =
        "ugb_chat_bg_$safeConversationKey"
}
