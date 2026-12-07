package ge.mo.lin.feature.mine

import ge.mo.lin.common.network.FollowUserItem
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class FollowRowStateTest {

    private fun item(id: String, following: Boolean) =
        FollowUserItem(id = id, nickname = "u$id", isFollowing = following)

    @Test
    fun `following tab renders every row as followed`() {
        val rows = FollowRowState.rows(listOf(item("1", false), item("2", false)), followingTab = true)
        assertTrue(rows.all { it.isFollowing })
    }

    @Test
    fun `followers tab keeps server relation`() {
        val rows = FollowRowState.rows(listOf(item("1", true), item("2", false)), followingTab = false)
        assertTrue(rows[0].isFollowing)
        assertFalse(rows[1].isFollowing)
    }
}
