package ge.mo.lin.feature.mine

import ge.mo.lin.common.network.FollowUserItem

/**
 * 关注 / 粉丝 Tab 的行关系：
 * 「关注」Tab 里的每一行一定已关注；「粉丝」Tab 里保留服务端返回的关系，不能按 Tab 反推。
 */
object FollowRowState {
    fun rows(rows: List<FollowUserItem>, followingTab: Boolean): List<FollowUserItem> =
        if (followingTab) rows.map { it.copy(isFollowing = true) } else rows
}
