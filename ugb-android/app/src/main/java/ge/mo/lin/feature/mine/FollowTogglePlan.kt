package ge.mo.lin.feature.mine

/** 关注按钮要发出的动作。 */
enum class FollowAction { FOLLOW, UNFOLLOW }

/**
 * 关注按钮必须以「目标用户在服务端的真实关系」为准，而不是本地缓存或当前 Tab。
 * 在关系加载完成前返回 null：宁可暂不下发，也不要对已关注的人重复 follow。
 */
object FollowTogglePlan {
    fun action(serverFollowing: Boolean?, loaded: Boolean): FollowAction? {
        if (!loaded) return null
        return when (serverFollowing) {
            true -> FollowAction.UNFOLLOW
            false -> FollowAction.FOLLOW
            null -> null
        }
    }
}
