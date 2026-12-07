package ge.mo.lin.feature.mine

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class FollowTogglePlanTest {

    @Test
    fun `not loaded never sends a request`() {
        // 关系未加载时点按钮：不能默认按「未关注」发 follow
        assertNull(FollowTogglePlan.action(serverFollowing = null, loaded = false))
        assertNull(FollowTogglePlan.action(serverFollowing = true, loaded = false))
    }

    @Test
    fun `follows only when server says not following`() {
        assertEquals(FollowAction.FOLLOW, FollowTogglePlan.action(serverFollowing = false, loaded = true))
    }

    @Test
    fun `unfollows an already followed target`() {
        assertEquals(FollowAction.UNFOLLOW, FollowTogglePlan.action(serverFollowing = true, loaded = true))
    }
}
