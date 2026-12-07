package ge.mo.lin.common.prefs

import com.tencent.mmkv.MMKV

/** Local chat / lock preferences (MMKV). */
object ChatPrefs {
    private val kv: MMKV get() = MMKV.defaultMMKV()

    enum class DoubleTapAction {
        NONE, REPLY, REPEAT;

        companion object {
            fun from(raw: String?): DoubleTapAction = when (raw) {
                "none" -> NONE
                "repeat" -> REPEAT
                else -> REPLY
            }
        }

        fun wire(): String = when (this) {
            NONE -> "none"
            REPLY -> "reply"
            REPEAT -> "repeat"
        }
    }

    var askBeforeCall: Boolean
        get() = kv.decodeBool(KEY_ASK_BEFORE_CALL, true)
        set(value) { kv.encode(KEY_ASK_BEFORE_CALL, value) }

    var confirmVoiceSend: Boolean
        get() = kv.decodeBool(KEY_CONFIRM_VOICE_SEND, true)
        set(value) { kv.encode(KEY_CONFIRM_VOICE_SEND, value) }

    var hideKeyboardOnScroll: Boolean
        get() = kv.decodeBool(KEY_HIDE_KEYBOARD_ON_SCROLL, true)
        set(value) { kv.encode(KEY_HIDE_KEYBOARD_ON_SCROLL, value) }

    var timeWithSeconds: Boolean
        get() = kv.decodeBool(KEY_TIME_WITH_SECONDS, false)
        set(value) { kv.encode(KEY_TIME_WITH_SECONDS, value) }

    var disableNumberRounding: Boolean
        get() = kv.decodeBool(KEY_DISABLE_NUMBER_ROUNDING, false)
        set(value) { kv.encode(KEY_DISABLE_NUMBER_ROUNDING, value) }

    var doubleTapAction: DoubleTapAction
        get() = DoubleTapAction.from(kv.decodeString(KEY_DOUBLE_TAP_ACTION, "reply"))
        set(value) { kv.encode(KEY_DOUBLE_TAP_ACTION, value.wire()) }

    /** 会话弹窗开关必须是持久化设置，只在 UI 上弹提示等于从不生效。 */
    var doNotDisturb: Boolean
        get() = kv.decodeBool(KEY_DO_NOT_DISTURB, false)
        set(value) { kv.encode(KEY_DO_NOT_DISTURB, value) }

    var silenceNonFollowing: Boolean
        get() = kv.decodeBool(KEY_SILENCE_NON_FOLLOWING, false)
        set(value) { kv.encode(KEY_SILENCE_NON_FOLLOWING, value) }

    /**
     * 聊天主题 id（purple/sky/slate/dream/teal）。
     * 写入后 [MMKV.sync] 落盘，保证杀进程/重启仍可读。
     * 旧版仅存 ARGB 时自动映射到最近五色并写回 id。
     */
    var themeId: String
        get() = resolveThemeId()
        set(value) {
            val id = ChatThemePalette.canonicalId(value)
            val palette = ChatThemePalette.byId(id)
            kv.encode(KEY_THEME_ID, id)
            // 双写 accent：便于排查，并兼容仍读 ARGB 的旧路径
            kv.encode(KEY_THEME_ACCENT, palette.accent)
            kv.sync()
        }

    /** 当前主题强调色；写入时按色相映射到五色之一。 */
    var themeAccentArgb: Int
        get() = ChatThemePalette.byId(themeId).accent
        set(value) {
            themeId = ChatThemePalette.nearestId(value)
        }

    private fun resolveThemeId(): String {
        val stored = kv.decodeString(KEY_THEME_ID, null)
        if (!stored.isNullOrBlank()) {
            val id = ChatThemePalette.canonicalId(stored)
            // 纠正非法/旧别名，并补齐 accent 双写
            if (stored != id || !kv.containsKey(KEY_THEME_ACCENT)) {
                kv.encode(KEY_THEME_ID, id)
                kv.encode(KEY_THEME_ACCENT, ChatThemePalette.byId(id).accent)
                kv.sync()
            }
            return id
        }
        if (kv.containsKey(KEY_THEME_ACCENT)) {
            val id = ChatThemePalette.nearestId(
                kv.decodeInt(KEY_THEME_ACCENT, ChatThemePalette.DEFAULT_ACCENT),
            )
            kv.encode(KEY_THEME_ID, id)
            kv.encode(KEY_THEME_ACCENT, ChatThemePalette.byId(id).accent)
            kv.sync()
            return id
        }
        return ChatThemePalette.DEFAULT_ID
    }

    /**
     * 草稿按「当前账号 + 对方」隔离：之前只带 peerId，
     * 换号后（或同设备登另一个账号）会读到上一个账号的草稿，可能把草稿发给下一任对话对象。
     */
    fun draftKey(peerId: String): String {
        val account = runCatching { ge.mo.lin.common.network.NetworkModule.sessions.userId }.getOrDefault("")
        return "ugb_chat_draft_" + account + "_" + peerId
    }

    fun getDraft(peerId: String): String =
        if (peerId.isBlank()) "" else kv.decodeString(draftKey(peerId), "").orEmpty()

    fun setDraft(peerId: String, text: String) {
        if (peerId.isBlank()) return
        if (text.isBlank()) kv.removeValueForKey(draftKey(peerId))
        else kv.encode(draftKey(peerId), text)
    }

    fun clearDraft(peerId: String) {
        if (peerId.isBlank()) return
        kv.removeValueForKey(draftKey(peerId))
    }

    /** Conversation IDs muted by「未关注免打扰」so we can unmute when the switch turns off. */
    fun autoSilencedIds(): Set<String> {
        val raw = kv.decodeString(KEY_AUTO_SILENCED, "").orEmpty()
        if (raw.isBlank()) return emptySet()
        return raw.split('\u0001').filter { it.isNotBlank() }.toSet()
    }

    fun addAutoSilenced(conversationId: String) {
        if (conversationId.isBlank()) return
        val next = autoSilencedIds() + conversationId
        kv.encode(KEY_AUTO_SILENCED, next.joinToString("\u0001"))
    }

    fun takeAutoSilencedIds(): Set<String> {
        val ids = autoSilencedIds()
        kv.removeValueForKey(KEY_AUTO_SILENCED)
        return ids
    }

    /** 写回待恢复列表：解静音失败的那些要留着下次重试，不能整批清空。 */
    fun setAutoSilencedIds(ids: Collection<String>) {
        val clean = ids.filter { it.isNotBlank() }.toSet()
        if (clean.isEmpty()) kv.removeValueForKey(KEY_AUTO_SILENCED)
        else kv.encode(KEY_AUTO_SILENCED, clean.joinToString(""))
    }

    private const val KEY_ASK_BEFORE_CALL = "ugb_chat_ask_before_call"
    private const val KEY_CONFIRM_VOICE_SEND = "ugb_chat_confirm_voice_send"
    private const val KEY_HIDE_KEYBOARD_ON_SCROLL = "ugb_chat_hide_keyboard_on_scroll"
    private const val KEY_TIME_WITH_SECONDS = "ugb_chat_time_with_seconds"
    private const val KEY_DISABLE_NUMBER_ROUNDING = "ugb_chat_disable_number_rounding"
    private const val KEY_DOUBLE_TAP_ACTION = "ugb_chat_double_tap_action"
    private const val KEY_SILENCE_NON_FOLLOWING = "ugb_chat_silence_non_following"
    private const val KEY_AUTO_SILENCED = "ugb_chat_auto_silenced_ids"
    private const val KEY_DO_NOT_DISTURB = "ugb_chat_do_not_disturb"
    private const val KEY_THEME_ID = "ugb_chat_theme_id"
    private const val KEY_THEME_ACCENT = "ugb_chat_theme_accent_argb"
}
