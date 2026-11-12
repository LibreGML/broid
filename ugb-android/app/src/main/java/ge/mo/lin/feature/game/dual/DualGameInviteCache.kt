package ge.mo.lin.feature.game.dual

import android.content.Context
import android.os.SystemClock

/**
 * 聊天邀请卡本地缓存：失效 / 已结束 / live 短缓存。
 * 避免对已关闭对局反复 startActivity，并为失效/已结束样式提供即时判定。
 */
object DualGameInviteCache {
    private const val PREFS = "dual_game_invite_cache_v2"
    private const val KEY_EXPIRED = "expired_keys"
    private const val KEY_ENDED = "ended_keys"
    private const val LIVE_TTL_MS = 60_000L
    private const val MAX_PERSISTED = 200

    private val memoryExpired = linkedSetOf<String>()
    private val memoryEnded = linkedSetOf<String>()
    private val liveUntilMs = HashMap<String, Long>()
    private val probing = HashSet<String>()

    fun cacheKey(type: MiniGameType, gameId: String): String = "${type.id}:$gameId"

    fun isAlwaysExpired(type: MiniGameType): Boolean =
        type == MiniGameType.FIGHT || type == MiniGameType.CARDS

    fun isMigrated(type: MiniGameType): Boolean = type == MiniGameType.CARDS

    fun isExpired(context: Context, type: MiniGameType, gameId: String): Boolean {
        if (isAlwaysExpired(type)) return true
        if (type.isGuandan || gameId.isBlank()) return false
        val key = cacheKey(type, gameId)
        if (key in memoryExpired) return true
        val persisted = prefs(context).getStringSet(KEY_EXPIRED, emptySet()).orEmpty()
        if (key in persisted) {
            memoryExpired.add(key)
            return true
        }
        return false
    }

    fun isEnded(context: Context, type: MiniGameType, gameId: String): Boolean {
        if (isExpired(context, type, gameId) || type.isGuandan || gameId.isBlank()) return false
        val key = cacheKey(type, gameId)
        if (key in memoryEnded) return true
        val persisted = prefs(context).getStringSet(KEY_ENDED, emptySet()).orEmpty()
        if (key in persisted) {
            memoryEnded.add(key)
            return true
        }
        return false
    }

    fun markExpired(context: Context, type: MiniGameType, gameId: String) {
        if (type.isGuandan || gameId.isBlank()) return
        val key = cacheKey(type, gameId)
        memoryExpired.add(key)
        memoryEnded.remove(key)
        liveUntilMs.remove(key)
        probing.remove(key)
        persistAdd(context, KEY_EXPIRED, key)
        persistRemove(context, KEY_ENDED, key)
    }

    /**
     * 同玩法新邀请已发出：把聊天里其它同类型对局 id 标为失效（对齐服务端 SUPERSEDED），
     * [keepGameId] 为本次保留的局。
     */
    fun markOthersOfTypeExpired(
        context: Context,
        type: MiniGameType,
        keepGameId: String,
        contents: Sequence<String>,
    ): Boolean {
        if (type.isGuandan) return false
        var changed = false
        contents.forEach { content ->
            val parsed = MiniGameInvite.parse(content) ?: return@forEach
            if (parsed.type != type) return@forEach
            if (parsed.gameId.isBlank() || parsed.gameId == keepGameId) return@forEach
            if (!isExpired(context, type, parsed.gameId)) {
                markExpired(context, type, parsed.gameId)
                changed = true
            }
        }
        if (keepGameId.isNotBlank()) {
            markLive(type, keepGameId)
        }
        return changed
    }

    fun markEnded(context: Context, type: MiniGameType, gameId: String) {
        if (type.isGuandan || gameId.isBlank()) return
        if (isExpired(context, type, gameId)) return
        val key = cacheKey(type, gameId)
        memoryEnded.add(key)
        liveUntilMs.remove(key)
        probing.remove(key)
        persistAdd(context, KEY_ENDED, key)
    }

    fun markLive(type: MiniGameType, gameId: String) {
        if (type.isGuandan || gameId.isBlank()) return
        val key = cacheKey(type, gameId)
        probing.remove(key)
        liveUntilMs[key] = SystemClock.elapsedRealtime() + LIVE_TTL_MS
    }

    fun needsProbe(context: Context, type: MiniGameType, gameId: String): Boolean {
        if (isAlwaysExpired(type) || type.isGuandan || gameId.isBlank()) return false
        if (isExpired(context, type, gameId)) return false
        val key = cacheKey(type, gameId)
        if (key in probing) return false
        val until = liveUntilMs[key] ?: 0L
        return SystemClock.elapsedRealtime() >= until
    }

    fun beginProbe(type: MiniGameType, gameId: String): Boolean {
        if (type.isGuandan || gameId.isBlank()) return false
        return probing.add(cacheKey(type, gameId))
    }

    fun endProbe(type: MiniGameType, gameId: String) {
        probing.remove(cacheKey(type, gameId))
    }

    private fun persistAdd(context: Context, setKey: String, value: String) {
        val prefs = prefs(context)
        val next = LinkedHashSet(prefs.getStringSet(setKey, emptySet()).orEmpty())
        if (!next.add(value)) return
        while (next.size > MAX_PERSISTED) {
            val first = next.iterator().next()
            next.remove(first)
        }
        prefs.edit().putStringSet(setKey, next).apply()
    }

    private fun persistRemove(context: Context, setKey: String, value: String) {
        val prefs = prefs(context)
        val next = HashSet(prefs.getStringSet(setKey, emptySet()).orEmpty())
        if (!next.remove(value)) return
        prefs.edit().putStringSet(setKey, next).apply()
    }

    private fun prefs(context: Context) =
        context.applicationContext.getSharedPreferences(PREFS, Context.MODE_PRIVATE)
}
