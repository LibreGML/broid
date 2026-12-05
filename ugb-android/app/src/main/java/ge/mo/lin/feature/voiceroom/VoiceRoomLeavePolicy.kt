package ge.mo.lin.feature.voiceroom

/**
 * 语音房页面销毁时「要不要离开房间」。
 *
 * 原先只看「这个 roomId 是否在悬浮条里最小化」：进 A 房成功 → 最小化 → 去进 B 房但密码错误，
 * B 页从未真正加入过，退出 B 页却把 A 的会话一起 exit 掉，悬浮条凭空消失。
 * 判据应该是「本页是否真的进过房」，并且只能退自己那个房间。
 */
object VoiceRoomLeavePolicy {
    /**
     * @param joinedOnce 本页是否成功加入过（Ready 至少出现过一次）
     * @param minimizedHere 本页的房间是否就是被最小化的那个（要保留给悬浮条）
     * @param activeRoomId 协调器里当前真正在房的房间
     * @param roomId 本页的房间
     */
    fun shouldExitOnCleared(
        joinedOnce: Boolean,
        minimizedHere: Boolean,
        activeRoomId: String?,
        roomId: String,
    ): Boolean {
        if (!joinedOnce) return false
        if (minimizedHere) return false
        return activeRoomId != null && activeRoomId == roomId
    }
}
