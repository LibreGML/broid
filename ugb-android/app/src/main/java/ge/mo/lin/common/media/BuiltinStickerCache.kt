package ge.mo.lin.common.media

import com.tencent.mmkv.MMKV

/**
 * 内置表情（hello1..6）上传一次后按账号缓存地址。
 *
 * 之前每发一次内置表情都要重新上传一张 chat_image：服务端 outbound 在 AUDITING
 * 时直接拒绝，于是「大概率发送失败」，同时每发一次多一条存储和一次 COS 审核费用。
 * 键里带 userId：换号后不同账号复用同一地址会造成越权引用（#53）。
 */
internal object BuiltinStickerCache {
    private const val CHANNEL = "ugb_builtin_stickers"

    fun memoKey(userId: String, resId: Int): String = userId + ":" + resId

    fun url(userId: String, resId: Int): String? = runCatching {
        if (userId.isBlank()) return@runCatching null
        MMKV.mmkvWithID(CHANNEL)?.decodeString(memoKey(userId, resId), "")
    }.getOrNull()?.takeIf { it.isNotBlank() }

    fun put(userId: String, resId: Int, url: String) {
        if (userId.isBlank() || url.isBlank()) return
        runCatching {
            val kv = MMKV.mmkvWithID(CHANNEL) ?: return@runCatching
            kv.encode(memoKey(userId, resId), url)
            kv.sync()
        }
    }
}
