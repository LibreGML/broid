package ge.mo.lin.feature.voiceroom

import android.content.Context

/** 语聊房内本地偏好（音效/静音/礼物特效），不依赖服务端。 */
object VoiceRoomLocalPrefs {
    private const val PREF = "ugb_voice_room_session"
    private const val KEY_ROOM_SFX = "room_sfx_enabled"
    private const val KEY_ROOM_MUTE = "room_mute"
    private const val KEY_GIFT_EFFECT = "gift_effect_enabled"

    fun isRoomSfxEnabled(context: Context): Boolean =
        context.getSharedPreferences(PREF, Context.MODE_PRIVATE).getBoolean(KEY_ROOM_SFX, true)

    fun setRoomSfxEnabled(context: Context, enabled: Boolean) {
        context.getSharedPreferences(PREF, Context.MODE_PRIVATE).edit().putBoolean(KEY_ROOM_SFX, enabled).apply()
    }

    fun isRoomMuted(context: Context): Boolean =
        context.getSharedPreferences(PREF, Context.MODE_PRIVATE).getBoolean(KEY_ROOM_MUTE, false)

    fun setRoomMuted(context: Context, muted: Boolean) {
        context.getSharedPreferences(PREF, Context.MODE_PRIVATE).edit().putBoolean(KEY_ROOM_MUTE, muted).apply()
    }

    fun isGiftEffectEnabled(context: Context): Boolean =
        context.getSharedPreferences(PREF, Context.MODE_PRIVATE).getBoolean(KEY_GIFT_EFFECT, true)

    fun setGiftEffectEnabled(context: Context, enabled: Boolean) {
        context.getSharedPreferences(PREF, Context.MODE_PRIVATE).edit().putBoolean(KEY_GIFT_EFFECT, enabled).apply()
    }
}
