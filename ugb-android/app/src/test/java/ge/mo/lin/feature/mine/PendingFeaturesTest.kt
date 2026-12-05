package ge.mo.lin.feature.mine

import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class PendingFeaturesTest {

    @Test
    fun `every pending entry says not open yet`() {
        listOf(
            PendingFeatures.CARD_CODE,
            PendingFeatures.REPORT,
            PendingFeatures.CANCEL_ACCOUNT,
            PendingFeatures.FACE_VERIFY,
        ).forEach { assertTrue(it, PendingFeatures.isPlaceholder(it)) }
    }

    @Test
    fun `old fake success copy is rejected`() {
        // 历史文案会让用户以为真的提交成功
        assertFalse(PendingFeatures.isPlaceholder("注销申请已提交"))
        assertFalse(PendingFeatures.isPlaceholder("认证已提交，预计 1 个工作日内完成复核"))
        assertFalse(PendingFeatures.isPlaceholder("举报已提交"))
    }
}
