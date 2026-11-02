package ge.mo.lin.feature.mine

import com.tencent.mmkv.MMKV
import java.util.UUID

/** Device-local CS guest identity; cleared on logout / login to avoid cross-account bleed. */
object CsGuestIds {
    private const val MMKV_ID = "ugb_cs"
    private const val KEY_GUEST_ID = "guest_id"

    fun clear() {
        runCatching { MMKV.mmkvWithID(MMKV_ID).removeValueForKey(KEY_GUEST_ID) }
    }

    fun current(): String {
        val kv = MMKV.mmkvWithID(MMKV_ID)
        val existing = kv.decodeString(KEY_GUEST_ID, null)?.trim().orEmpty()
        if (isValid(existing)) return existing
        val created = "g_" + UUID.randomUUID().toString().replace("-", "")
        kv.encode(KEY_GUEST_ID, created)
        return created
    }

    fun isValid(id: String): Boolean {
        if (id.length !in 18..64 || !id.startsWith("g_")) return false
        return id.substring(2).all { ch ->
            ch.isLetterOrDigit() || ch == '-' || ch == '_'
        }
    }
}
