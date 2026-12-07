package ge.mo.lin.common.network

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class FollowListMapperTest {

    @Test
    fun `friend maps to followed item with string id`() {
        val mapped = FollowListMapper.fromFriend(
            SocialFriendItem(id = "9007199254740993", nickname = "小七"),
            bio = "好友 · 3天前",
        )
        assertEquals("9007199254740993", mapped?.id)
        assertEquals("好友 · 3天前", mapped?.bio)
        // 好友=双向关注
        assertTrue(mapped?.isFollowing == true)
    }

    @Test
    fun `blank or zero id is dropped`() {
        assertNull(FollowListMapper.fromFriend(SocialFriendItem(id = ""), bio = null))
        assertNull(FollowListMapper.fromFriend(SocialFriendItem(id = "0"), bio = null))
    }
}
