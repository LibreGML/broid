package ge.mo.lin.common.network

/**
 * 服务端社交 ID 是字符串（AGENTS 铁律 §3），映射到关注项时保持字符串，
 * 空 ID / "0" 直接丢弃，避免 Long 转换失败后静默变成 0 号用户。
 */
object FollowListMapper {
    fun fromFriend(item: SocialFriendItem, bio: String?): FollowUserItem? {
        val id = item.id.trim()
        if (id.isEmpty() || id == "0") return null
        // 好友=双向关注，关系一定是已关注。
        return FollowUserItem(
            id = id,
            nickname = item.nickname,
            avatarUrl = item.avatarUrl,
            bio = bio ?: item.bio,
            isFollowing = true,
        )
    }
}
