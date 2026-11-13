package ge.mo.lin.common.security

import org.junit.Assert.*
import org.junit.Test
import okhttp3.MediaType.Companion.toMediaType

class WebUrlPolicyTest {
    private val prefix = WebUrlPolicy.ASSET_PREFIX

    @Test
    fun dataHtmlAndOpaqueSchemesNeverBecomeBusinessDocuments() {
        listOf("data:text/html;base64,PHNjcmlwdD4=", "about:blank", "javascript:alert(1)", "intent://mall", "content://provider/file", "file:vip.html", "http://minip.jsxzygb.com/").forEach {
            assertNull(it, WebUrlPolicy.page(it))
        }
    }

    @Test
    fun onlyExactCanonicalLocalPagesCanAcquireCapabilities() {
        listOf("${prefix}../vip.html", "${prefix}%2e%2e/vip.html", "${prefix}img/../vip.html", "${prefix}vip.html/evil", "${prefix}unknown.html", "file://evil/android_asset/h5/vip.html", "${prefix}vip.html#x%27").forEach {
            assertNull(it, WebUrlPolicy.page(it))
        }
        assertEquals("${prefix}mall.html#orders", WebUrlPolicy.sanitize("${prefix}mall.html?token=secret#orders"))
        assertEquals("${prefix}im_game.html?embed=1", WebUrlPolicy.sanitize("${prefix}im_game.html?embed=1"))
    }

    @Test
    fun remoteHttpsBrowsingNeverGrantsWalletOrNavigationAuthority() {
        val remote = WebUrlPolicy.page("https://shop.example.test/catalog")!!
        assertTrue(remote.capabilities.isEmpty())
        assertFalse(WebUrlPolicy.grant(remote).permits(WebCapability.WALLET))
        assertFalse(WebUrlPolicy.actionAllowed(remote, "recharge"))
        listOf("https://user@shop.example.test/", "https://shop.example.test:444/", "https:///").forEach {
            assertNull(WebUrlPolicy.page(it))
        }
    }

    @Test
    fun vipMallEarningsAndReadOnlyPagesHaveSeparateCapabilities() {
        val vip = WebUrlPolicy.grant(WebUrlPolicy.page("${prefix}vip.html")!!)
        val mall = WebUrlPolicy.grant(WebUrlPolicy.page("${prefix}mall.html")!!)
        val earn = WebUrlPolicy.grant(WebUrlPolicy.page("${prefix}earnings.html")!!)
        val faq = WebUrlPolicy.grant(WebUrlPolicy.page("${prefix}faq.html")!!)
        assertTrue(vip.permits(WebCapability.VIP_BUY))
        assertFalse(vip.permits(WebCapability.ADDRESS))
        assertTrue(mall.permits(WebCapability.ADDRESS))
        assertFalse(mall.permits(WebCapability.EXCHANGE))
        assertTrue(earn.permits(WebCapability.EXCHANGE))
        assertFalse(earn.permits(WebCapability.MALL_BUY))
        assertTrue(faq.permits(WebCapability.CLOSE))
        assertFalse(faq.permits(WebCapability.WALLET))
    }

    @Test
    fun documentReplacementRevokesOldBridgeWithoutGrantingNewDocumentItsPowers() {
        val old = WebUrlPolicy.grant(WebUrlPolicy.page("${prefix}mall.html")!!)
        assertTrue(old.permits(WebCapability.ADDRESS))
        old.revoke()
        val next = WebUrlPolicy.grant(WebUrlPolicy.page("${prefix}faq.html")!!)
        assertFalse(old.permits(WebCapability.ADDRESS))
        assertFalse(next.permits(WebCapability.ADDRESS))
        assertTrue(next.permits(WebCapability.CLOSE))
    }

    @Test
    fun localDocumentCannotLoadHtmlFramesOrFilesOutsideItsAssetRoot() {
        val page = WebUrlPolicy.page("${prefix}vip.html")!!
        assertFalse(WebUrlPolicy.resourceAllowed(page, "${prefix}mall.html", false))
        assertFalse(WebUrlPolicy.resourceAllowed(page, "file:///data/data/ge.mo.lin/token.png", false))
        assertFalse(WebUrlPolicy.resourceAllowed(page, "content://photos/image.png", false))
        assertFalse(WebUrlPolicy.resourceAllowed(page, "http://cdn.example.test/image.png", false))
        assertTrue(WebUrlPolicy.resourceAllowed(page, "${prefix}img/vip_badge_locked.png", false))
        assertTrue(WebUrlPolicy.resourceAllowed(page, "https://cdn.example.test/avatar/0", false))
        val orders = WebUrlPolicy.page("${prefix}mall.html#orders")!!
        assertTrue(WebUrlPolicy.resourceAllowed(orders, "${prefix}mall.html", true))
        assertTrue(WebUrlPolicy.contentSecurityPolicy.contains("frame-src 'none'"))
        assertTrue(WebUrlPolicy.contentSecurityPolicy.contains("connect-src 'none'"))
    }

    @Test
    fun actionsMustMatchExactlyAndAllGameEntriesRemainSupported() {
        listOf("gomoku", "cards", "fight", "pool", "doodle", "mines", "littlego").forEach {
            assertEquals("invite-$it", WebUrlPolicy.action("ugb-game://invite-$it", game = true))
        }
        // 一起玩「你画我猜」已换成本地随心涂鸦：旧邀请动作不再放行
        assertNull(WebUrlPolicy.action("ugb-game://invite-drawguess", game = true))
        listOf("ugb-game://invite-cards-evil", "ugb-game://invite-cards/path", "ugb-game://invite-cards?token=x", "ugb://recharge-evil", "ugb://user@recharge").forEach {
            assertNull(WebUrlPolicy.action(it, game = it.startsWith("ugb-game:")))
        }
        assertTrue(WebUrlPolicy.actionAllowed(WebUrlPolicy.page("${prefix}earnings.html")!!, "mall"))
        assertEquals("edit_profile", WebUrlPolicy.action("ugb://edit_profile"))
        assertFalse(WebUrlPolicy.actionAllowed(WebUrlPolicy.page("${prefix}faq.html")!!, "recharge"))
    }

    @Test
    fun bridgeErrorsKeepBusinessRejectionsButHideInternalFailures() {
        fun http(status: Int, message: String) = retrofit2.HttpException(retrofit2.Response.error<Any>(
            status,
            okhttp3.ResponseBody.create("application/json".toMediaType(), "{\"error\":{\"message\":\"$message\"}}"),
        ))
        assertEquals("钻石不足", WebUrlPolicy.businessError(http(400, "钻石不足"), "购买失败"))
        assertEquals("服务暂不可用，请稍后重试", WebUrlPolicy.businessError(http(500, "internal database details"), "购买失败"))
        assertEquals("网络异常，请稍后重试", WebUrlPolicy.businessError(IllegalStateException("internal exception details"), "购买失败"))
        assertEquals("请先登录", WebUrlPolicy.businessError(http(401, "internal details"), "购买失败"))
    }
}
