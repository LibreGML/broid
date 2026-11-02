package ge.mo.lin.feature.web

import android.annotation.SuppressLint
import android.content.Context
import android.content.Intent
import android.graphics.Bitmap
import ge.mo.lin.common.security.protectSensitiveTouch
import android.os.Bundle
import android.view.LayoutInflater
import android.view.View
import android.webkit.JavascriptInterface
import android.webkit.WebChromeClient
import android.webkit.WebResourceError
import android.webkit.WebResourceRequest
import android.webkit.WebView
import android.webkit.WebViewClient
import ge.mo.lin.common.security.WebUrlPolicy
import ge.mo.lin.common.security.WebCapability
import ge.mo.lin.common.security.WebCapabilityGrant
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.lifecycle.lifecycleScope
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.databinding.ActivityWebViewBinding
import kotlinx.coroutines.launch
import ge.mo.lin.common.ui.UgbTip

/** H5 容器（page008/009/012/013/032）：标题栏 + WebView，对照 CUCU WebViewActivity。 */
class WebViewActivity : BaseActivity<ActivityWebViewBinding>() {
    override val fitsSystemWindowInsets = false
    /** MBTI 等深色全面屏页用浅色系统栏图标，避免白底对比底板。 */
    override val edgeToEdgeLightBars: Boolean
        get() {
            val u = intent?.getStringExtra(EXTRA_URL).orEmpty()
            return !(u.contains("mbti.html") ||
                u.contains("vip.html") || u.contains("dress.html"))
        }
    private var url: String = ""
    private var titleExtra: String = ""
    @Volatile private var activeGrant: WebCapabilityGrant? = null
    private var documentLoading = false
    private var pendingSafeTop = 0
    private var pendingSafeBottom = 0
    /** 防 H5 touchend+click 连开两个周边商家页。 */
    private var lastMallOpenAtMs = 0L

    override fun inflateBinding(inflater: LayoutInflater) = ActivityWebViewBinding.inflate(inflater)

    @SuppressLint("SetJavaScriptEnabled")
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        val approved = WebUrlPolicy.page(intent.getStringExtra(EXTRA_URL).orEmpty()) ?: run {
            finish()
            return
        }
        url = approved.url
        titleExtra = intent.getStringExtra(EXTRA_TITLE).orEmpty()
        val edgeToEdgeH5 = url.contains("mbti.html") || url.contains("mall.html") || url.contains("vip.html")
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { _, insets ->
            val bars = insets.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout())
            // 全面屏 H5：占位高度恒为 0，把 inset 交给页面 --safe-top/--safe-bottom
            val topSpace = if (edgeToEdgeH5) 0 else bars.top
            binding.statusBarSpace.layoutParams = binding.statusBarSpace.layoutParams.also { it.height = topSpace }
            binding.statusBarSpace.requestLayout()
            pendingSafeTop = bars.top
            pendingSafeBottom = bars.bottom
            injectSafeAreaIfNeeded()
            insets
        }
        ViewCompat.requestApplyInsets(binding.root)

        binding.backButton.setOnClickListener {
            // immersive H5 自带返回；原生栏返回统一 finish，避免 history.back 空转。
            finish()
        }
        if (titleExtra.isNotBlank()) binding.titleText.text = titleExtra
        val legalChrome = url.contains("agreement.html") ||
            url.contains("privacy.html") ||
            url.contains("live_protocol.html") ||
            url.contains("info_collection.html") ||
            url.contains("sdk_share.html")
        if (legalChrome) {
            val surface = 0xFFFFFBFE.toInt()
            val onSurface = 0xFF1C1B1F.toInt()
            val outline = 0xFFE7E0EC.toInt()
            binding.root.setBackgroundColor(surface)
            binding.statusBarSpace.setBackgroundColor(surface)
            binding.titleText.setTextColor(onSurface)
            binding.titleText.textSize = 18f
            binding.titleDivider.setBackgroundColor(outline)
            binding.webView.setBackgroundColor(surface)
            binding.emptyState.setBackgroundColor(surface)
            binding.backButton.setColorFilter(onSurface)
            androidx.core.view.WindowCompat.getInsetsController(window, window.decorView).apply {
                isAppearanceLightStatusBars = true
                isAppearanceLightNavigationBars = true
            }
        }
        val darkChrome = url.contains("vip.html") ||
            url.contains("pretty.html")
        val immersiveChrome = darkChrome || url.contains("mbti.html") ||
            url.contains("gift_announce.html") || url.contains("mall.html")
        if (immersiveChrome) {
            binding.backButton.visibility = View.GONE
            binding.titleText.visibility = View.GONE
            binding.titleDivider.visibility = View.GONE
            val bg = when {
                url.contains("pretty.html") -> 0xFFC9A8FF.toInt()
                url.contains("gift_announce.html") -> 0xFFFFFFFF.toInt()
                url.contains("mall.html") -> 0xFFF6F0FF.toInt()
                url.contains("mbti.html") -> 0xFF1B1340.toInt()
                else -> 0xFF0A0A0A.toInt()
            }
            binding.statusBarSpace.setBackgroundColor(bg)
            binding.root.setBackgroundColor(bg)
            binding.webView.setBackgroundColor(bg)
            // 沉浸：WebView 顶到状态栏下方（星座页 H5 自带返回）
            val lp = binding.webView.layoutParams as androidx.constraintlayout.widget.ConstraintLayout.LayoutParams
            if (edgeToEdgeH5) {
                // 全面屏：内容延伸到状态栏/手势条下，由 H5 + --safe-top/--safe-bottom 自行避让
                binding.statusBarSpace.layoutParams =
                    binding.statusBarSpace.layoutParams.also { it.height = 0 }
                binding.statusBarSpace.requestLayout()
                lp.topToTop = androidx.constraintlayout.widget.ConstraintLayout.LayoutParams.PARENT_ID
                lp.topToBottom = androidx.constraintlayout.widget.ConstraintLayout.LayoutParams.UNSET
                window.statusBarColor = android.graphics.Color.TRANSPARENT
                window.navigationBarColor = android.graphics.Color.TRANSPARENT
                if (android.os.Build.VERSION.SDK_INT >= android.os.Build.VERSION_CODES.Q) {
                    window.isNavigationBarContrastEnforced = false
                }
                when {
                    url.contains("mbti.html") -> {
                        androidx.core.view.WindowCompat.setDecorFitsSystemWindows(window, false)
                        androidx.core.view.WindowCompat.getInsetsController(window, window.decorView).apply {
                            isAppearanceLightStatusBars = false
                            isAppearanceLightNavigationBars = false
                        }
                        if (android.os.Build.VERSION.SDK_INT >= android.os.Build.VERSION_CODES.Q) {
                            window.isNavigationBarContrastEnforced = false
                            window.isStatusBarContrastEnforced = false
                        }
                        window.statusBarColor = android.graphics.Color.TRANSPARENT
                        window.navigationBarColor = android.graphics.Color.TRANSPARENT
                        binding.root.setBackgroundColor(0xFF1B1340.toInt())
                        binding.webView.setBackgroundColor(0xFF1B1340.toInt())
                    }
                    url.contains("mall.html") -> {
                        androidx.core.view.WindowCompat.setDecorFitsSystemWindows(window, false)
                        androidx.core.view.WindowCompat.getInsetsController(window, window.decorView).apply {
                            isAppearanceLightStatusBars = true
                            isAppearanceLightNavigationBars = true
                        }
                        if (android.os.Build.VERSION.SDK_INT >= android.os.Build.VERSION_CODES.Q) {
                            window.isNavigationBarContrastEnforced = false
                            window.isStatusBarContrastEnforced = false
                        }
                        window.statusBarColor = android.graphics.Color.TRANSPARENT
                        window.navigationBarColor = android.graphics.Color.TRANSPARENT
                        binding.root.setBackgroundColor(0xFFF6F0FF.toInt())
                        binding.webView.setBackgroundColor(0xFFF6F0FF.toInt())
                    }
                    url.contains("vip.html") -> {
                        androidx.core.view.WindowCompat.setDecorFitsSystemWindows(window, false)
                        androidx.core.view.WindowCompat.getInsetsController(window, window.decorView).apply {
                            isAppearanceLightStatusBars = false
                            isAppearanceLightNavigationBars = false
                        }
                        if (android.os.Build.VERSION.SDK_INT >= android.os.Build.VERSION_CODES.Q) {
                            window.isNavigationBarContrastEnforced = false
                            window.isStatusBarContrastEnforced = false
                        }
                        window.statusBarColor = android.graphics.Color.TRANSPARENT
                        window.navigationBarColor = android.graphics.Color.TRANSPARENT
                        binding.root.setBackgroundColor(0xFF0B0B0F.toInt())
                        binding.webView.setBackgroundColor(0xFF0B0B0F.toInt())
                    }
                }
            } else {
                lp.topToBottom = binding.statusBarSpace.id
            }
            binding.webView.layoutParams = lp
        }

        WebUrlPolicy.configure(binding.webView.settings)
        binding.webView.webChromeClient = object : WebChromeClient() {
            override fun onReceivedTitle(view: WebView?, title: String?) {
                if (titleExtra.isBlank() && !title.isNullOrBlank() && !title.startsWith("http")) {
                    binding.titleText.text = title
                }
            }
        }
        binding.webView.webViewClient = object : WebViewClient() {
            override fun shouldOverrideUrlLoading(view: WebView?, request: WebResourceRequest?): Boolean =
                routeNavigation(request?.url?.toString().orEmpty(), request?.isForMainFrame == true)

            @Deprecated("Deprecated in Java")
            override fun shouldOverrideUrlLoading(view: WebView?, url: String?): Boolean =
                routeNavigation(url.orEmpty(), true)

            override fun shouldInterceptRequest(view: WebView?, request: WebResourceRequest?): android.webkit.WebResourceResponse? {
                val page = activeGrant?.page ?: return WebUrlPolicy.blockedResponse()
                return WebUrlPolicy.intercept(this@WebViewActivity, page, request?.url?.toString().orEmpty(), request?.isForMainFrame == true)
            }

            override fun onPageFinished(view: WebView?, url: String?) {
                super.onPageFinished(view, url)
                val page = activeGrant?.page ?: return
                if (page.asset == null || WebUrlPolicy.page(url.orEmpty())?.asset != page.asset) return
                documentLoading = false
                injectSafeAreaIfNeeded()
                if (url.orEmpty().contains("vip.html")) {
                    binding.webView.evaluateJavascript(
                        "(function(){try{if(typeof fillUserProfile==='function')fillUserProfile();if(typeof loadVip==='function')loadVip();}catch(e){}})();",
                        null,
                    )
                }
                if (url.orEmpty().contains("vip.html")) {
                    injectVipState()
                }
                // 真机自动化：确认兑换用 touchend，避免底部手势区吞掉 click
                binding.webView.evaluateJavascript(
                    """
                    (function(){
                      var b=document.getElementById('confirmBtn');
                      if(b&&!b.__ugbBound){
                        b.__ugbBound=true;
                        b.addEventListener('touchend', function(e){ e.preventDefault(); if(typeof doExchange==='function') doExchange(); }, false);
                      }
                      var ex=document.getElementById('exchangeBtn');
                      if(ex&&!ex.__ugbBound){
                        ex.__ugbBound=true;
                        function openEx(e){ if(e){e.preventDefault();} if(typeof openSheet==='function') openSheet(); }
                        ex.addEventListener('touchend', openEx, false);
                        ex.addEventListener('click', openEx, false);
                      }
                      var tip=document.getElementById('tipExchange');
                      if(tip&&!tip.__ugbBound){
                        tip.__ugbBound=true;
                        tip.addEventListener('touchend', function(e){ e.preventDefault(); if(typeof openSheet==='function') openSheet(); }, false);
                      }
                      var m=document.getElementById('mallEntry');
                      if(m&&!m.__ugbBound){
                        m.__ugbBound=true;
                        function goMall(){ try{ if(window.UGB&&UGB.openMall){UGB.openMall();return;} }catch(e){} location.href='ugb://mall'; }
                        m.addEventListener('touchend', function(e){ e.preventDefault(); goMall(); }, false);
                        m.addEventListener('click', function(e){ e.preventDefault(); goMall(); }, false);
                      }
                    })();
                    """.trimIndent(),
                    null,
                )
                if (url.orEmpty().contains("mbti.html")) {
                    injectSafeAreaIfNeeded()
                }
            }

            override fun onPageStarted(view: WebView?, url: String?, favicon: Bitmap?) {
                val expected = activeGrant?.page
                val next = WebUrlPolicy.page(url.orEmpty())
                if (!documentLoading && expected?.asset != null && next != null && next.asset != expected.asset) {
                    // History navigation also needs a fresh bridge before document scripts run.
                    loadApprovedPage(next.url)
                    return
                }
                if (next == null || (expected?.asset == null && next.asset != null) ||
                    (documentLoading && expected?.asset != null && next.asset != expected.asset)) {
                    activeGrant?.revoke()
                    activeGrant = null
                    binding.webView.removeJavascriptInterface("UGB")
                    binding.webView.stopLoading()
                    binding.emptyState.visibility = View.VISIBLE
                    return
                }
                binding.emptyState.visibility = View.GONE
                binding.webView.visibility = View.VISIBLE
            }

            override fun onReceivedError(
                view: WebView?,
                request: WebResourceRequest?,
                error: WebResourceError?,
            ) {
                if (request?.isForMainFrame == true) {
                    binding.webView.visibility = View.GONE
                    binding.emptyState.visibility = View.VISIBLE
                }
            }
        }
        binding.emptyState.setOnClickListener { loadApprovedPage(url) }
        loadApprovedPage(approved.url)
    }

    @SuppressLint("SetJavaScriptEnabled")
    private fun loadApprovedPage(raw: String) {
        activeGrant?.revoke()
        activeGrant = null
        binding.webView.removeJavascriptInterface("UGB")
        binding.webView.stopLoading()
        val page = WebUrlPolicy.page(raw) ?: run { finish(); return }
        url = page.url
        documentLoading = true
        val grant = WebUrlPolicy.grant(page)
        activeGrant = grant
        binding.webView.settings.javaScriptEnabled = true
        binding.webView.settings.domStorageEnabled = page.asset == null
        if (page.asset != null) binding.webView.addJavascriptInterface(NativeBridge(grant), "UGB")
        if (page.capabilities.any { it in setOf(WebCapability.EXCHANGE,WebCapability.VIP_BUY,WebCapability.MALL_BUY,WebCapability.ADDRESS) }) {
            binding.webView.protectSensitiveTouch()
        } else {
            binding.webView.setOnTouchListener(null)
            binding.webView.filterTouchesWhenObscured = false
        }
        binding.webView.loadUrl(page.url)
    }

    private fun routeNavigation(raw: String, mainFrame: Boolean): Boolean {
        if (!mainFrame) return activeGrant?.page?.asset != null || !WebUrlPolicy.isHttps(raw)
        val grant = activeGrant ?: return true
        val action = WebUrlPolicy.action(raw)
        if (action != null) {
            if (!grant.permits(WebCapability.CLOSE) || !WebUrlPolicy.actionAllowed(grant.page, action)) return true
            when (action) {
                "back" -> finish()
                "bag", "mall", "dress" -> openMallPage()
                else -> handleOpenAction(action)
            }
            return true
        }
        val next = WebUrlPolicy.page(raw) ?: return true
        // A remote display document cannot acquire local native capabilities.
        if (grant.page.asset == null && next.asset != null) return true
        loadApprovedPage(next.url)
        return true
    }

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        setIntent(intent)
        titleExtra = intent.getStringExtra(EXTRA_TITLE).orEmpty()
        binding.titleText.text = titleExtra
        loadApprovedPage(intent.getStringExtra(EXTRA_URL).orEmpty())
    }

    override fun dispatchKeyEvent(event: android.view.KeyEvent): Boolean {
        if (event.action != android.view.KeyEvent.ACTION_DOWN) {
            return super.dispatchKeyEvent(event)
        }
        if (ge.mo.lin.BuildConfig.DEBUG && activeGrant?.page?.asset == "h5/earnings.html" && activeGrant?.permits(WebCapability.EXCHANGE) == true) {
            when (event.keyCode) {
                android.view.KeyEvent.KEYCODE_VOLUME_DOWN -> {
                    binding.webView.evaluateJavascript(
                        "if(typeof openSheet==='function'){openSheet();}",
                        null,
                    )
                    return true
                }
                android.view.KeyEvent.KEYCODE_VOLUME_UP -> {
                    binding.webView.evaluateJavascript(
                        "if(typeof doExchange==='function'){doExchange();}",
                        null,
                    )
                    return true
                }
            }
        }
        return super.dispatchKeyEvent(event)
    }

    override fun onDestroy() {
        activeGrant?.revoke()
        activeGrant = null
        binding.webView.removeJavascriptInterface("UGB")
        binding.webView.destroy()
        super.onDestroy()
    }

    inner class NativeBridge(private val grant: WebCapabilityGrant) {

        private fun allowed(capability: WebCapability) = activeGrant === grant && grant.permits(capability)
        private fun denied() = "{\"error\":\"页面无权调用此功能\"}"
        @JavascriptInterface
        fun appVersion(): String = if (allowed(WebCapability.CLOSE)) "1.0" else ""

        @JavascriptInterface
        fun close() {
            if (!allowed(WebCapability.CLOSE)) return
            runOnUiThread { if (allowed(WebCapability.CLOSE)) finish() }
        }

        /** 会员/贵族等 H5 拉取当前用户昵称头像（file:// 无 CORS）。 */
        @JavascriptInterface
        fun meProfileJson(): String {
            if (!allowed(WebCapability.PROFILE)) return denied()
            return try {
                val sessions = ge.mo.lin.common.network.NetworkModule.sessions
                val me = runCatching {
                    kotlinx.coroutines.runBlocking {
                        ge.mo.lin.common.network.NetworkModule.api.currentUser()
                    }
                }.getOrNull()
                org.json.JSONObject()
                    .put("nickname", me?.nickname?.takeIf { it.isNotBlank() } ?: sessions.nickname)
                    .put("avatarUrl", ge.mo.lin.common.config.MediaUrl.resolve(me?.avatarUrl).orEmpty())
                    .put("userId", me?.id ?: sessions.userId)
                    .toString()
            } catch (t: Throwable) {
                org.json.JSONObject().put("error", WebUrlPolicy.businessError(t, "用户信息加载失败")).toString()
            }
        }

        /** H5 file:// 无法直连公网 API（CORS），钱包读写走原生。 */
        @JavascriptInterface
        fun walletMeJson(): String {
            if (!allowed(WebCapability.WALLET)) return denied()
            return try {
                val bal = kotlinx.coroutines.runBlocking {
                    ge.mo.lin.common.network.NetworkModule.api.walletMe().data
                }
                org.json.JSONObject()
                    .put("balanceU", bal.uBalance())
                    .put("balanceDiamond", bal.uBalance())
                    .put("balanceWelfare", bal.balanceWelfare)
                    .put("balancePaid", bal.balancePaid)
                    .put("todayWelfareLeft", bal.todayWelfareLeft)
                    .put("todayWelfareCap", bal.todayWelfareCap)
                    .put("userId", bal.userId)
                    .toString()
            } catch (t: Throwable) {
                org.json.JSONObject().put("error", WebUrlPolicy.businessError(t, "钱包加载失败")).toString()
            }
        }

        @JavascriptInterface
        fun uLedgerJson(): String {
            if (!allowed(WebCapability.WALLET)) return denied()
            return try {
                val items = kotlinx.coroutines.runBlocking {
                    runCatching { ge.mo.lin.common.network.NetworkModule.api.uLedger().data.items }
                        .getOrElse { ge.mo.lin.common.network.NetworkModule.api.diamondLedger().data.items }
                }
                val rows = org.json.JSONArray()
                items.forEach { item -> rows.put(org.json.JSONObject().put("title", item.title).put("createdAt", item.createdAt).put("delta", item.delta)) }
                org.json.JSONObject().put("items", rows).toString()
            } catch (t: Throwable) {
                org.json.JSONObject().put("error", WebUrlPolicy.businessError(t, "明细加载失败")).toString()
            }
        }

        @JavascriptInterface
        fun vipStatusJson(): String {
            if (!allowed(WebCapability.VIP)) return denied()
            return try {
                val st = kotlinx.coroutines.runBlocking {
                    ge.mo.lin.common.network.NetworkModule.api.vipStatus().data
                }
                // Only server active/permanent — expired rows may still report a tier name.
                val active = st.active || st.permanent
                // 不回传 emoji 特权图标：部分 WebView 桥接会把含 emoji 的 JSON 弄坏，导致 H5 解析失败一直显示未开通
                val label = when {
                    !active -> "NONE"
                    st.tier.equals("PURPLE", ignoreCase = true) -> "PURPLE"
                    st.tier.equals("GOLD", ignoreCase = true) || st.tier.equals("SVIP", ignoreCase = true) -> "GOLD"
                    st.tier.equals("RED", ignoreCase = true) || st.tier.equals("VIP", ignoreCase = true) -> "RED"
                    st.tier.equals("BLUE", ignoreCase = true) -> "BLUE"
                    else -> st.tierLabel.ifBlank { "会员" }
                }
                val out = org.json.JSONObject()
                    .put("active", active)
                    .put("tier", st.tier)
                    .put("tierLabel", label)
                    .put("daysLeft", st.daysLeft)
                    .put("privileges", org.json.JSONArray())
                android.util.Log.i("UGB_VIP", "native bridge action")
                out.toString()
            } catch (t: Throwable) {
                android.util.Log.e("UGB_VIP", "vipStatus failed")
                org.json.JSONObject().put("error", WebUrlPolicy.businessError(t, "会员状态加载失败")).toString()
            }
        }

        @JavascriptInterface
        fun vipPlansJson(): String {
            if (!allowed(WebCapability.VIP)) return denied()
            return try {
                val plans = kotlinx.coroutines.runBlocking {
                    ge.mo.lin.common.network.NetworkModule.api.vipPlans().data
                }
                fun planArr(list: List<ge.mo.lin.common.network.VipPlan>) = org.json.JSONArray().also { arr ->
                    list.forEach { p ->
                                arr.put(
                                    org.json.JSONObject()
                                        .put("id", p.id)
                                        .put("tier", p.tier)
                                        .put("name", p.name)
                                        .put("subtitle", p.subtitle)
                                        .put("days", p.days)
                                        .put("priceFen", if (p.priceFen > 0) p.priceFen else p.yuanAmount() * 100)
                                        .put("priceYuan", p.yuanAmount())
                                        .put("priceDiamond", p.giftU.takeIf { it > 0 } ?: p.priceU.takeIf { it > 0 } ?: p.priceDiamond)
                                        .put("priceU", p.giftU.takeIf { it > 0 } ?: p.priceU.takeIf { it > 0 } ?: p.priceDiamond)
                                        .put("giftU", p.giftU)
                                        .put("willGift", p.willGift)
                                        .put("giftHint", p.giftHint)
                                        .put("tag", p.tag)
                                        .put("recommend", p.recommend),
                                )
                    }
                }
                val all = plans.allPlans()
                org.json.JSONObject()
                    .put("plans", planArr(all))
                    .put("vip", planArr(all))
                    .put("svip", org.json.JSONArray())
                    .toString()
            } catch (t: Throwable) {
                org.json.JSONObject().put("error", WebUrlPolicy.businessError(t, "会员方案加载失败")).toString()
            }
        }

        @JavascriptInterface
        fun vipPurchaseJson(planId: String): String {
            // U币购会员已下线；引导走真钱 BottomSheet。
            return org.json.JSONObject()
                .put("error", "会员需使用微信支付购买")
                .put("code", "VIP_CASH_ONLY")
                .toString()
        }

        @JavascriptInterface
        fun showVipPaySheet(payloadJson: String): String {
            if (!allowed(WebCapability.VIP_BUY)) return denied()
            return try {
                val obj = org.json.JSONObject(payloadJson.orEmpty())
                val planId = obj.optString("planId").trim()
                if (planId.isEmpty()) {
                    return org.json.JSONObject().put("error", "请选择套餐").toString()
                }
                val name = obj.optString("name").ifBlank { "会员" }
                val subtitle = obj.optString("subtitle")
                val fen = when {
                    obj.optInt("priceFen") > 0 -> obj.optInt("priceFen")
                    obj.optInt("priceYuan") > 0 -> obj.optInt("priceYuan") * 100
                    else -> 0
                }
                if (fen <= 0) {
                    return org.json.JSONObject().put("error", "套餐价格无效").toString()
                }
                runOnUiThread {
                    if (!allowed(WebCapability.VIP_BUY)) return@runOnUiThread
                    ge.mo.lin.feature.mine.PayBottomSheet.show(
                        this@WebViewActivity,
                        this@WebViewActivity,
                        ge.mo.lin.feature.mine.PayBottomSheet.Request(
                            productId = planId,
                            title = name,
                            subtitle = listOf(name, subtitle).filter { it.isNotBlank() }.joinToString(" · "),
                            amountFen = fen,
                            onPaid = {
                                binding.webView.evaluateJavascript(
                                    "(function(){try{if(typeof refreshAfterCashPay==='function')refreshAfterCashPay();}catch(e){}})();",
                                    null,
                                )
                                injectVipState()
                            },
                        ),
                    )
                }
                org.json.JSONObject().put("ok", true).toString()
            } catch (t: Throwable) {
                org.json.JSONObject().put("error", WebUrlPolicy.businessError(t, "打开付款页失败")).toString()
            }
        }

        @JavascriptInterface
        fun buyDressJson(name: String, itemId: String): String {
            if (!allowed(WebCapability.MALL_BUY)) return denied()
            android.util.Log.i("UGB_DRESS", "native bridge action")
            return try {
                val result = kotlinx.coroutines.runBlocking {
                    ge.mo.lin.common.security.AssetRequestIds.execute("DRESS", org.json.JSONArray(listOf(itemId, name)).toString()) { requestId ->
                        ge.mo.lin.common.network.NetworkModule.api.buyDress(
                            ge.mo.lin.common.network.BuyDressRequest(itemId = itemId, name = name, requestId = requestId),
                        ).data
                    }
                }
                android.util.Log.i("UGB_DRESS", "native bridge action")
                org.json.JSONObject()
                    .put("itemId", result.itemId)
                    .put("name", result.name)
                    .put("priceDiamond", result.priceDiamond)
                    .put("balanceDiamond", result.balanceDiamond)
                    .toString()
            } catch (t: Throwable) {
                android.util.Log.e("UGB_DRESS", "buy failed")
                org.json.JSONObject().put("error", WebUrlPolicy.businessError(t, "购买失败，请稍后重试")).toString()
            }
        }

        @JavascriptInterface
        fun openBag() {
            if (!allowed(WebCapability.NAVIGATION)) return
            runOnUiThread { if (allowed(WebCapability.NAVIGATION)) openMallPage() }
        }

        @JavascriptInterface
        fun openMall() {
            if (!allowed(WebCapability.NAVIGATION)) return
            runOnUiThread { if (allowed(WebCapability.NAVIGATION)) openMallPage() }
        }

        @JavascriptInterface
        fun mallCatalogJson(): String {
            if (!allowed(WebCapability.MALL)) return denied()
            return try {
                val data = kotlinx.coroutines.runBlocking {
                    ge.mo.lin.common.network.NetworkModule.api.mallCatalog().data
                }
                val arr = org.json.JSONArray()
                data.items.forEach { p ->
                    arr.put(
                        org.json.JSONObject()
                            .put("id", p.id)
                            .put("sku", p.sku)
                            .put("title", p.title)
                            .put("subtitle", p.subtitle)
                            .put("iconUrl", p.iconUrl)
                            .put("priceU", p.uPrice())
                            .put("priceDiamond", p.uPrice())
                            .put("sold", p.sold)
                            .put("stock", p.stock),
                    )
                }
                org.json.JSONObject().put("items", arr).toString()
            } catch (t: Throwable) {
                android.util.Log.e("UGB_MALL", "catalog failed")
                org.json.JSONObject().put("error", WebUrlPolicy.businessError(t, "商品加载失败")).toString()
            }
        }

        @JavascriptInterface
        fun buyMallJson(productId: String, payWith: String): String {
            if (!allowed(WebCapability.MALL_BUY)) return denied()
            android.util.Log.i("UGB_MALL", "native bridge action")
            return try {
                val result = kotlinx.coroutines.runBlocking {
                    ge.mo.lin.common.security.AssetRequestIds.execute("MALL", org.json.JSONArray(listOf(productId, payWith)).toString()) { requestId ->
                        ge.mo.lin.common.network.NetworkModule.api.mallBuy(
                            ge.mo.lin.common.network.MallBuyRequest(productId = productId, payWith = payWith, requestId = requestId),
                        ).data
                    }
                }
                org.json.JSONObject()
                    .put("orderId", result.orderId)
                    .put("orderNo", result.orderNo)
                    .put("productId", result.productId)
                    .put("title", result.title)
                    .put("payCurrency", result.payCurrency)
                    .put("amount", result.amount)
                    .put("balanceU", result.uBalance())
                    .put("balanceDiamond", result.uBalance())
                    .toString()
            } catch (t: Throwable) {
                android.util.Log.e("UGB_MALL", "buy failed")
                val msg = WebUrlPolicy.businessError(t, "操作失败，请稍后重试")
                org.json.JSONObject()
                    .put("error", msg)
                    .put("code", if (msg.contains("余额不足") || msg.contains("U币不足")) "BALANCE_SHORT" else "BUY_FAILED")
                    .toString()
            }
        }

        @JavascriptInterface
        fun mallOrdersJson(): String {
            if (!allowed(WebCapability.MALL)) return denied()
            return try {
                val data = kotlinx.coroutines.runBlocking {
                    ge.mo.lin.common.network.NetworkModule.api.mallOrders().data
                }
                val arr = org.json.JSONArray()
                data.items.forEach { o ->
                    arr.put(
                        org.json.JSONObject()
                            .put("id", o.id)
                            .put("orderNo", o.orderNo)
                            .put("title", o.title)
                            .put("iconUrl", o.iconUrl)
                            .put("payCurrency", o.payCurrency)
                            .put("amount", o.amount)
                            .put("status", o.status)
                            .put("receiverName", o.receiverName)
                            .put("receiverPhone", o.receiverPhone)
                            .put("receiverRegion", o.receiverRegion)
                            .put("receiverDetail", o.receiverDetail)
                            .put("createdAt", o.createdAt),
                    )
                }
                org.json.JSONObject().put("items", arr).toString()
            } catch (t: Throwable) {
                org.json.JSONObject().put("error", WebUrlPolicy.businessError(t, "订单加载失败")).toString()
            }
        }

        @JavascriptInterface
        fun mallAddressJson(): String {
            if (!allowed(WebCapability.ADDRESS)) return denied()
            return try {
                val a = kotlinx.coroutines.runBlocking {
                    ge.mo.lin.common.network.NetworkModule.api.mallAddress().data
                }
                org.json.JSONObject()
                    .put("name", a.name)
                    .put("phone", a.phone)
                    .put("region", a.region)
                    .put("detail", a.detail)
                    .toString()
            } catch (t: Throwable) {
                org.json.JSONObject().put("error", WebUrlPolicy.businessError(t, "地址加载失败")).toString()
            }
        }

        @JavascriptInterface
        fun saveMallAddressJson(name: String, phone: String, region: String, detail: String): String {
            if (!allowed(WebCapability.ADDRESS)) return denied()
            return try {
                val a = kotlinx.coroutines.runBlocking {
                    ge.mo.lin.common.network.NetworkModule.api.saveMallAddress(
                        ge.mo.lin.common.network.MallAddress(
                            name = name,
                            phone = phone,
                            region = region,
                            detail = detail,
                        ),
                    ).data
                }
                org.json.JSONObject()
                    .put("name", a.name)
                    .put("phone", a.phone)
                    .put("region", a.region)
                    .put("detail", a.detail)
                    .toString()
            } catch (t: Throwable) {
                org.json.JSONObject()
                    .put("error", WebUrlPolicy.businessError(t, "操作失败，请稍后重试"))
                    .toString()
            }
        }

        @JavascriptInterface
        fun openRecharge() {
            if (!allowed(WebCapability.NAVIGATION)) return
            runOnUiThread {
                if (!allowed(WebCapability.NAVIGATION)) return@runOnUiThread
                startActivity(
                    android.content.Intent(
                        this@WebViewActivity,
                        ge.mo.lin.feature.mine.RechargeActivity::class.java,
                    ),
                )
            }
        }

        @JavascriptInterface
        fun openAction(action: String) {
            if (!allowed(WebCapability.NAVIGATION)) return
            runOnUiThread { if (allowed(WebCapability.NAVIGATION) && WebUrlPolicy.actionAllowed(grant.page, action)) handleOpenAction(action) }
        }
    }

    private fun handleOpenAction(action: String) {
        when (action) {
            "plaza" -> {
                ge.mo.lin.MainActivity.openTab(
                    this,
                    ge.mo.lin.MainActivity.TAB_TREND,
                    ge.mo.lin.MainActivity.TREND_SUBTAB_FEED,
                )
                finish()
            }
            "home" -> {
                ge.mo.lin.MainActivity.openTab(this, ge.mo.lin.MainActivity.TAB_VOICE)
                finish()
            }
            "recharge" -> {
                startActivity(android.content.Intent(this, ge.mo.lin.feature.mine.RechargeActivity::class.java))
            }
            "edit_profile" -> {
                startActivity(android.content.Intent(this, ge.mo.lin.feature.mine.EditUserInfoActivity::class.java))
            }
            "dress", "mall" -> openMallPage()
            "activity", "goose" -> {
                binding.webView.evaluateJavascript(
                    "(function(){try{if(typeof switchTab==='function')switchTab('shop');}catch(e){}})();",
                    null,
                )
            }
            else -> UgbTip.show(this, "功能准备中")
        }
    }

    /** 原生拉会员态注入 H5，避免仅依赖 JS Bridge 调用时机。 */
    private fun injectVipState() {
        val sourceGrant = activeGrant ?: return
        android.util.Log.i("UGB_VIP", "injectVipState start")
        lifecycleScope.launch {
            val st = runCatching {
                ge.mo.lin.common.network.NetworkModule.api.vipStatus().data
            }.onFailure {
                android.util.Log.e("UGB_VIP", "injectVipState status failed")
            }.getOrNull()
            if (st == null) return@launch
            val plans = runCatching {
                ge.mo.lin.common.network.NetworkModule.api.vipPlans().data
            }.getOrNull()
            val bal = runCatching {
                ge.mo.lin.common.network.NetworkModule.api.walletMe().data.uBalance()
            }.getOrNull()
            // Only server active/permanent — never treat leftover tier names as live membership.
            val active = st.active || st.permanent
            android.util.Log.i("UGB_VIP", "native page action")
            val label = when {
                !active -> "NONE"
                st.tier.equals("PURPLE", true) -> "PURPLE"
                st.tier.equals("GOLD", true) || st.tier.equals("SVIP", true) -> "GOLD"
                st.tier.equals("RED", true) || st.tier.equals("VIP", true) -> "RED"
                st.tier.equals("BLUE", true) -> "BLUE"
                else -> st.tier.ifBlank { "VIP" }
            }
            val balJs = bal?.toString() ?: "null"
            val days = st.daysLeft
            val tagJs = when {
                !active -> "'\\u672a\\u5f00\\u901a'"
                st.permanent || label == "PURPLE" -> "'\\u7d2b\\u94bb \\u00b7 \\u6c38\\u4e45'"
                days > 0 -> "'\\u4f1a\\u5458 \\u00b7 \\u5269\\u4f59${days}\\u5929'"
                else -> "'\\u4f1a\\u5458'"
            }
            val btnJs = if (active) "'\\u7eed\\u8d39 / \\u5347\\u7ea7'" else "'\\u7acb\\u5373\\u5f00\\u901a'"
            val plansJson = plans?.let { p ->
                org.json.JSONObject()
                    .put(
                        "plans",
                        org.json.JSONArray().also { arr ->
                            p.allPlans().forEach { plan ->
                                arr.put(
                                    org.json.JSONObject()
                                        .put("id", plan.id)
                                        .put("tier", plan.tier)
                                        .put("name", plan.name)
                                        .put("days", plan.days)
                                        .put("priceFen", if (plan.priceFen > 0) plan.priceFen else plan.yuanAmount() * 100)
                                        .put("priceYuan", plan.yuanAmount())
                                        .put("priceDiamond", plan.giftU.takeIf { it > 0 } ?: plan.priceU.takeIf { it > 0 } ?: plan.priceDiamond)
                                        .put("giftU", plan.giftU)
                                        .put("willGift", plan.willGift)
                                        .put("giftHint", plan.giftHint)
                                        .put("tag", plan.tag)
                                        .put("recommend", plan.recommend),
                                )
                            }
                        },
                    )
            }?.toString() ?: "null"
            val js = """
                (function(){
                  try{
                    var st={active:${if (active) "true" else "false"},tier:${org.json.JSONObject.quote(st.tier)},tierLabel:${org.json.JSONObject.quote(st.tierLabel)},daysLeft:$days,permanent:${if (st.permanent) "true" else "false"},privileges:[]};
                    var bal=$balJs;
                    var pl=$plansJson;
                    if(typeof applyVipState==='function'){applyVipState(st,pl,bal);}
                    var tag=document.getElementById('statusTag');
                    if(tag){tag.textContent=$tagJs;tag.className='${if (active) "tag on" else "tag"}';}
                    var btn=document.getElementById('buyBtn');
                    if(btn){btn.textContent=$btnJs;btn.className='${if (active) "btn renew" else "btn"}';}
                    if(typeof bal==='number'){var b=document.getElementById('balText');if(b)b.textContent=String(bal);}
                  }catch(e){}
                })();
            """.trimIndent()
            if (activeGrant === sourceGrant && sourceGrant.permits(WebCapability.CLOSE)) binding.webView.evaluateJavascript(js, null)
        }
    }

    /** 打开周边商家；已在商家页或短时间内重复调用则忽略，避免返回栈叠两层。 */
    private fun openMallPage() {
        val now = android.os.SystemClock.elapsedRealtime()
        if (now - lastMallOpenAtMs < 800L) return
        val current = binding.webView.url.orEmpty().ifBlank { url }
        if (current.contains("mall.html")) return
        lastMallOpenAtMs = now
        start(this, "file:///android_asset/h5/mall.html", "周边商家")
    }

    private fun injectSafeAreaIfNeeded() {
        if (!url.contains("mbti.html") && !url.contains("mall.html") && !url.contains("vip.html")) {
            return
        }
        val density = resources.displayMetrics.density
        val topPx = (pendingSafeTop / density).toInt()
        val bottomPx = (pendingSafeBottom / density).toInt().coerceAtLeast(12)
        binding.webView.evaluateJavascript(
            "try{if(typeof window.__ugbApplySafe==='function'){window.__ugbApplySafe($topPx,$bottomPx);}else{window.__UGB_SAFE={top:$topPx,bottom:$bottomPx};document.documentElement.style.setProperty('--safe-top','${topPx}px');document.documentElement.style.setProperty('--safe-bottom','${bottomPx}px');}}catch(e){}",
            null,
        )
    }

    companion object {
        const val EXTRA_URL = "url"
        const val EXTRA_TITLE = "title"

        fun start(context: Context, url: String, title: String = "") {
            context.startActivity(
                Intent(context, WebViewActivity::class.java)
                    .putExtra(EXTRA_URL, url)
                    .putExtra(EXTRA_TITLE, title),
            )
        }
    }
}
