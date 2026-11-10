package ge.mo.lin.common.security

import android.content.Context
import android.webkit.WebResourceResponse
import android.webkit.WebSettings
import java.io.ByteArrayInputStream
import java.net.URI
import java.util.concurrent.atomic.AtomicBoolean

enum class WebCapability { CLOSE, PROFILE, WALLET, EXCHANGE, VIP, VIP_BUY, MALL, MALL_BUY, ADDRESS, NAVIGATION, GAME }

class WebCapabilityGrant internal constructor(val page: WebUrlPolicy.Page) {
    private val live = AtomicBoolean(true)
    fun revoke() { live.set(false) }
    fun permits(capability: WebCapability): Boolean = live.get() && capability in page.capabilities
}

/** Browsing permission never implies a native capability. */
object WebUrlPolicy {
    const val ASSET_PREFIX = "file:///android_asset/h5/"
    private val pages = setOf(
        "agreement.html", "privacy.html", "live_protocol.html", "info_collection.html", "sdk_share.html",
        "faq.html", "gift_announce.html", "mbti.html",
        "earnings.html", "vip.html", "mall.html", "mall_demo_shop.html",
        "shop_wine.html", "shop_toy.html", "shop_plush.html", "shop_guohuo.html", "im_game.html",
        "littlego_tutorial.html",
    )
    private val actions = setOf("back", "bag", "mall", "dress", "recharge", "plaza", "home", "edit_profile", "activity", "goose")
    private val gameActions = setOf("invite-gomoku", "invite-cards", "invite-fight", "invite-pool", "invite-drawguess", "invite-mines", "invite-littlego", "home")
    // Shared restrictions only; sync-h5-csp.cjs adds each packaged page's exact script hashes.
    // Static meta policies protect assets, including reload/history (WebView does not intercept assets).
    private val csp = "default-src 'none'; style-src 'unsafe-inline'; img-src file: https: data:; font-src file:; connect-src 'none'; frame-src 'none'; child-src 'none'; object-src 'none'; base-uri 'none'; form-action 'none'"
    private val resourceExtensions = setOf("png", "jpg", "jpeg", "webp", "gif", "svg", "css", "js", "woff", "woff2", "ttf", "otf")
    internal val contentSecurityPolicy: String get() = csp

    data class Page(val url: String, val asset: String?, val capabilities: Set<WebCapability>)
    private fun uri(raw: String): URI? = runCatching { URI(raw.trim()) }.getOrNull()

    internal fun assetPath(raw: String): String? {
        val u = uri(raw) ?: return null
        val decoded = u.path ?: return null
        if (u.scheme != "file" || u.rawAuthority != null || u.rawPath != decoded || u.normalize().path != decoded || !decoded.startsWith("/android_asset/h5/")) return null
        val path = decoded.removePrefix("/android_asset/")
        if (!path.matches(Regex("h5/[A-Za-z0-9_./-]+")) || path.split('/').any { it == "." || it == ".." || it.isEmpty() }) return null
        return path
    }

    fun isHttps(raw: String): Boolean {
        val u = uri(raw) ?: return false
        return u.scheme?.lowercase() == "https" && !u.host.isNullOrBlank() && u.rawUserInfo == null && u.port in setOf(-1, 443)
    }

    fun page(raw: String): Page? {
        val u = uri(raw) ?: return null
        val asset = assetPath(raw)
        if (asset != null) {
            val name = asset.removePrefix("h5/")
            if (name !in pages) return null
            val hash = u.rawFragment.orEmpty()
            if (!hash.matches(Regex("[A-Za-z0-9_-]*"))) return null
            val query = if (name == "im_game.html" && u.rawQuery == "embed=1") "?embed=1" else ""
            val caps = mutableSetOf(WebCapability.CLOSE)
            when (name) {
                "earnings.html" -> caps.addAll(setOf(WebCapability.WALLET, WebCapability.NAVIGATION))
                "vip.html" -> caps.addAll(setOf(WebCapability.PROFILE, WebCapability.WALLET, WebCapability.VIP, WebCapability.VIP_BUY, WebCapability.NAVIGATION))
                "mall.html" -> caps.addAll(setOf(WebCapability.WALLET, WebCapability.MALL, WebCapability.MALL_BUY, WebCapability.ADDRESS, WebCapability.NAVIGATION))
                "im_game.html" -> caps.add(WebCapability.GAME)
            }
            return Page(ASSET_PREFIX + name + query + (if (hash.isEmpty()) "" else "#$hash"), asset, caps)
        }
        if (!isHttps(raw)) return null
        return Page(raw.trim(), null, emptySet())
    }

    fun isAllowed(raw: String): Boolean = page(raw) != null
    fun sanitize(raw: String): String = page(raw)?.url.orEmpty()
    fun grant(page: Page): WebCapabilityGrant = WebCapabilityGrant(page)

    fun businessError(throwable: Throwable, fallback: String): String {
        if (throwable !is retrofit2.HttpException) return "网络异常，请稍后重试"
        if (throwable.code() == 401) return "请先登录"
        if (throwable.code() >= 500) return "服务暂不可用，请稍后重试"
        if (throwable.code() !in setOf(400, 402, 403, 404, 409, 422, 429)) return fallback
        return ge.mo.lin.common.network.ApiErrorMapper.message(throwable).takeIf { it.isNotBlank() && it.length <= 160 } ?: fallback
    }

    fun action(raw: String, game: Boolean = false): String? {
        val u = uri(raw) ?: return null
        if (u.scheme != (if (game) "ugb-game" else "ugb") || u.rawUserInfo != null || u.port != -1 || !u.rawPath.isNullOrEmpty() || u.rawQuery != null || u.rawFragment != null) return null
        return u.rawAuthority?.takeIf { it in (if (game) gameActions else actions) }
    }

    fun actionAllowed(page: Page, action: String): Boolean = page.asset != null &&
        (action == "back" || (WebCapability.NAVIGATION in page.capabilities && action in actions))

    fun resourceAllowed(current: Page, raw: String, mainFrame: Boolean): Boolean {
        if (current.asset == null) return isHttps(raw)
        if (mainFrame) return page(raw)?.asset == current.asset
        val path = assetPath(raw)
        if (path != null) return path.substringAfterLast('.').lowercase() in resourceExtensions
        return isHttps(raw) // image context only, enforced by CSP script/connect/frame restrictions
    }

    @Suppress("DEPRECATION")
    fun configure(settings: WebSettings) {
        settings.allowFileAccess = false
        settings.allowContentAccess = false
        settings.allowFileAccessFromFileURLs = false
        settings.allowUniversalAccessFromFileURLs = false
        settings.mixedContentMode = WebSettings.MIXED_CONTENT_NEVER_ALLOW
        settings.javaScriptCanOpenWindowsAutomatically = false
        settings.setSupportMultipleWindows(false)
    }

    fun blockedResponse() = WebResourceResponse("text/plain", "UTF-8", 403, "Forbidden", mapOf("Cache-Control" to "no-store"), ByteArrayInputStream(byteArrayOf()))

    /**
     * Android excludes android_asset/android_res, blob and javascript from this
     * callback (and only reports the first URL of redirects). The first meta in
     * every packaged HTML enforces CSP on asset loads, reloads and history;
     * navigation guards and WebSettings supply the other layers.
     */
    @Suppress("UNUSED_PARAMETER")
    fun intercept(context: Context, current: Page, requestUrl: String, mainFrame: Boolean): WebResourceResponse? {
        if (!resourceAllowed(current, requestUrl, mainFrame)) return blockedResponse()
        // Normally never called for android_asset; do not claim an asset gate.
        if (assetPath(requestUrl) != null) return null
        return if (isHttps(requestUrl)) null else blockedResponse()
    }
}
