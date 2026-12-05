package ge.mo.lin.feature.mine

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class ChatSoftRefreshPlanTest {
    private val local = listOf("a", "b", "c")

    @Test
    fun `identical page does nothing`() {
        val plan = ChatSoftRefreshPlan.plan(local, local, atBottom = true)
        assertFalse(plan.rerender)
        assertEquals(0, plan.appended)
    }

    @Test
    fun `bottom rerenders with new messages`() {
        val plan = ChatSoftRefreshPlan.plan(local, local + "d", atBottom = true)
        assertTrue(plan.rerender)
        assertEquals(1, plan.appended)
    }

    @Test
    fun `scrolled into history keeps the viewport`() {
        // 从搜索结果跳到旧消息后，软刷新不能把列表整页拉回末尾。
        val plan = ChatSoftRefreshPlan.plan(local, listOf("x", "y") + local + "d", atBottom = false)
        assertFalse(plan.rerender)
        assertEquals(3, plan.appended)
    }

    @Test
    fun `empty current list always renders`() {
        val plan = ChatSoftRefreshPlan.plan(emptyList(), listOf("a"), atBottom = false)
        assertTrue(plan.rerender)
        assertEquals(1, plan.appended)
    }
}
