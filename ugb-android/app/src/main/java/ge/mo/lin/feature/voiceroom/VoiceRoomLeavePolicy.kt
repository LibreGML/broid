package ge.mo.lin.feature.voiceroom

/**
 * 语音房页面的离开语义。两个动作必须完全分开，不允许互相兜底：
 *
 * - [MINIMIZE] 最小化：保留房间会话与麦位，页面收起后由主壳「回到房间」悬浮胶囊再次进入。
 * - [QUIT] 退出房间：立即退房、断麦、销毁悬浮胶囊；想再进只能从房间列表/历史记录重新进。
 */
enum class VoiceRoomLeaveKind {
    MINIMIZE,
    QUIT,
}

/**
 * 语音房页面销毁时「要不要离开房间」。
 *
 * 原先只看「这个 roomId 是否在悬浮条里最小化」：进 A 房成功 → 最小化 → 去进 B 房但密码错误，
 * B 页从未真正加入过，退出 B 页却把 A 的会话一起 exit 掉，悬浮条凭空消失。
 * 判据应该是「本页是否真的进过房」，并且只能退自己那个房间。
 */
object VoiceRoomLeavePolicy {
    /**
     * 页面销毁时是否应退房。
     *
     * @param joinedOnce 本页是否成功加入过（Ready 至少出现过一次）
     * @param minimizedHere 本页的房间是否就是被最小化的那个（要保留给悬浮条）
     * @param quitRequested 本页是否由「退出房间」触发销毁（必须退房，不再保留悬浮条）
     * @param activeRoomId 协调器里当前真正在房的房间
     * @param roomId 本页的房间
     */
    fun shouldExitOnCleared(
        joinedOnce: Boolean,
        minimizedHere: Boolean,
        activeRoomId: String?,
        roomId: String,
        quitRequested: Boolean = false,
    ): Boolean {
        if (!joinedOnce) return false
        // 明确点了「退出房间」：无论是否最小化过，都必须退房并销毁悬浮胶囊
        if (quitRequested) return activeRoomId == roomId
        if (minimizedHere) return false
        return activeRoomId != null && activeRoomId == roomId
    }
}
