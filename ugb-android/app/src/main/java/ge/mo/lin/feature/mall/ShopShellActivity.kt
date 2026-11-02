package ge.mo.lin.feature.mall

import android.annotation.SuppressLint
import android.content.Context
import android.content.Intent
import android.os.Bundle
import android.graphics.Outline
import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import android.view.ViewOutlineProvider
import android.webkit.WebChromeClient
import android.webkit.WebView
import android.webkit.WebViewClient
import android.widget.ImageView
import android.widget.LinearLayout
import android.widget.TextView
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.lifecycle.lifecycleScope
import coil.load
import coil.transform.CircleCropTransformation
import com.google.android.material.bottomsheet.BottomSheetBehavior
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.config.MediaUrl
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.MallShopDescriptor
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.security.WebUrlPolicy
import ge.mo.lin.common.ui.UgbSheets
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.databinding.ActivityShopShellBinding
import ge.mo.lin.feature.web.WebViewActivity
import kotlinx.coroutines.launch
import kotlinx.serialization.encodeToString
import kotlinx.serialization.json.Json
import com.google.android.material.R as MaterialR

/** 进店壳：顶栏静态雾面 + WebView 全屏（禁用 BlurCapture，避免滑动闪烁）+ 品牌切换。 */
class ShopShellActivity : BaseActivity<ActivityShopShellBinding>() {
    override val fitsSystemWindowInsets = false

    private val api = NetworkModule.api
    private var shop: MallShopDescriptor? = null
    private var hubShops: List<MallShopDescriptor> = emptyList()
    private var switcherLoading = false
    private var chromeTopPx = 0
    private var webDisposed = false

    override fun inflateBinding(inflater: LayoutInflater) = ActivityShopShellBinding.inflate(inflater)

    @SuppressLint("SetJavaScriptEnabled")
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { _, insets ->
            val bars = insets.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout())
            binding.statusBarSpace.layoutParams = binding.statusBarSpace.layoutParams.also { it.height = bars.top }
            binding.statusBarSpace.requestLayout()
            binding.shopTopChrome.post { syncTopChromeHeight() }
            insets
        }
        ViewCompat.requestApplyInsets(binding.root)
        binding.backButton.setOnClickListener { finish() }
        binding.switchShopButton.setOnClickListener { showSwitcher() }

        val shopJson = intent.getStringExtra(EXTRA_SHOP_JSON).orEmpty()
        val entryUrl = intent.getStringExtra(EXTRA_ENTRY_URL).orEmpty()
        shop = runCatching { Json.decodeFromString<MallShopDescriptor>(shopJson) }.getOrNull()
        if (shop == null || entryUrl.isBlank()) {
            finish()
            return
        }
        bindShopChrome(shop!!)
        setupWeb(entryUrl)
        prefetchHub()
    }

    private fun bindShopChrome(s: MallShopDescriptor) {
        binding.titleText.text = s.name
        binding.shopTopChrome.post { syncTopChromeHeight() }
    }

    private fun syncTopChromeHeight() {
        val h = binding.shopTopChrome.height
        if (h <= 0 || h == chromeTopPx) return
        chromeTopPx = h
        injectNativeTopPad()
    }

    private fun injectNativeTopPad() {
        if (chromeTopPx <= 0 || webDisposed) return
        val js =
            "(function(){document.documentElement.style.setProperty('--native-top','${chromeTopPx}px');})();"
        binding.webView.evaluateJavascript(js, null)
    }

    @SuppressLint("SetJavaScriptEnabled")
    private fun setupWeb(rawUrl: String) {
        val page = WebUrlPolicy.page(rawUrl) ?: run {
            UgbTip.show(this, R.string.mall_upgrade_required)
            finish()
            return
        }
        binding.webView.removeJavascriptInterface("UGB")
        WebUrlPolicy.configure(binding.webView.settings)
        val url = page.url
        binding.webView.settings.javaScriptEnabled = true
        binding.webView.settings.domStorageEnabled = page.asset == null
        binding.webView.webChromeClient = WebChromeClient()
        binding.webView.webViewClient = object : WebViewClient() {
            override fun shouldOverrideUrlLoading(view: WebView?, request: android.webkit.WebResourceRequest?): Boolean {
                if (request?.isForMainFrame != true) return page.asset != null || !WebUrlPolicy.isHttps(request?.url?.toString().orEmpty())
                val next = WebUrlPolicy.page(request.url.toString()) ?: return true
                if (page.asset == null && next.asset != null) return true
                setupWeb(next.url)
                return true
            }

            @Deprecated("Deprecated in Java")
            override fun shouldOverrideUrlLoading(view: WebView?, url: String?): Boolean {
                val next = WebUrlPolicy.page(url.orEmpty()) ?: return true
                if (page.asset == null && next.asset != null) return true
                setupWeb(next.url)
                return true
            }

            override fun shouldInterceptRequest(view: WebView?, request: android.webkit.WebResourceRequest?): android.webkit.WebResourceResponse? =
                WebUrlPolicy.intercept(this@ShopShellActivity, page, request?.url?.toString().orEmpty(), request?.isForMainFrame == true)

            override fun onPageFinished(view: WebView?, url: String?) {
                injectNativeTopPad()
            }
        }
        val bridge = shop?.connector?.params?.jsBridge?.trim()?.lowercase().orEmpty()
        if (bridge == "mall_wallet" && page.asset == "h5/mall.html") {
            WebViewActivity.start(this, url, shop?.name.orEmpty())
            finish()
            return
        }
        binding.webView.loadUrl(url)
    }

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        setIntent(intent)
        shop = runCatching { Json.decodeFromString<MallShopDescriptor>(intent.getStringExtra(EXTRA_SHOP_JSON).orEmpty()) }.getOrNull()
        val next = intent.getStringExtra(EXTRA_ENTRY_URL).orEmpty()
        if (shop == null || next.isBlank()) { finish(); return }
        bindShopChrome(shop!!)
        setupWeb(next)
    }

    private fun prefetchHub() {
        lifecycleScope.launch {
            runCatching { api.mallHub() }
                .onSuccess { resp ->
                    hubShops = resp.data.resolvedShops()
                }
        }
    }

    private fun showSwitcher() {
        if (switcherLoading) return
        if (hubShops.isNotEmpty()) {
            showSwitcherDialog(hubShops)
            return
        }
        switcherLoading = true
        lifecycleScope.launch {
            runCatching { api.mallHub() }
                .onSuccess { resp ->
                    hubShops = resp.data.resolvedShops()
                    if (hubShops.isEmpty()) {
                        UgbTip.show(this@ShopShellActivity, R.string.mall_switch_empty)
                    } else {
                        showSwitcherDialog(hubShops)
                    }
                }
                .onFailure {
                    UgbTip.error(this@ShopShellActivity, ApiErrorMapper.message(it))
                }
            switcherLoading = false
        }
    }

    private fun showSwitcherDialog(shops: List<MallShopDescriptor>) {
        val sheet = UgbSheets.dialog(this)
        val view = layoutInflater.inflate(R.layout.bottom_sheet_mall_shop_switch, null)
        view.findViewById<TextView>(R.id.shopCountChip).text =
            getString(R.string.mall_switch_count_fmt, shops.size)
        val scroll = view.findViewById<androidx.core.widget.NestedScrollView>(R.id.shopScroll)
        scroll.isVerticalScrollBarEnabled = false
        val list = view.findViewById<LinearLayout>(R.id.shopList)
        val currentId = shop?.id
        shops.forEach { item ->
            val row = layoutInflater.inflate(R.layout.item_mall_shop_switch_row, list, false)
            val nameView = row.findViewById<TextView>(R.id.nameText)
            val metaView = row.findViewById<TextView>(R.id.metaText)
            nameView.text = item.name
            metaView.text = switchRowMeta(item)
            val currentTag = row.findViewById<TextView>(R.id.currentTag)
            val comingTag = row.findViewById<TextView>(R.id.comingTag)
            val chevron = row.findViewById<ImageView>(R.id.chevron)
            val logo = row.findViewById<ImageView>(R.id.logoImage)
            val isCurrent = item.id == currentId
            val isComing = item.kind.equals("COMING_SOON", ignoreCase = true) ||
                item.status.equals("COMING", ignoreCase = true)
            row.setBackgroundResource(
                when {
                    isCurrent -> R.drawable.bg_mall_switch_row_current
                    isComing -> R.drawable.bg_mall_switch_row_coming
                    else -> R.drawable.bg_mall_switch_row
                },
            )
            if (isComing && !isCurrent) {
                nameView.alpha = 0.72f
                metaView.alpha = 0.78f
                logo.alpha = 0.78f
            }
            currentTag.visibility = if (isCurrent) View.VISIBLE else View.GONE
            comingTag.visibility = if (!isCurrent && isComing) View.VISIBLE else View.GONE
            chevron.visibility = if (!isCurrent && !isComing) View.VISIBLE else View.GONE
            bindSwitchLogo(logo, item)
            row.setOnClickListener {
                if (isCurrent) {
                    sheet.dismiss()
                    return@setOnClickListener
                }
                sheet.dismiss()
                ShopOpener.open(this@ShopShellActivity, item)
                finish()
            }
            list.addView(row)
        }
        sheet.setContentView(view)
        UgbSheets.edgeToEdge(sheet)
        UgbSheets.padContentForNavigationBar(view)
        val maxScroll = (resources.displayMetrics.heightPixels * 0.58f).toInt()
        scroll.post {
            if (list.height > maxScroll) {
                scroll.layoutParams = scroll.layoutParams.apply { height = maxScroll }
                scroll.requestLayout()
            }
        }
        sheet.setOnShowListener {
            UgbSheets.clearGestureReserve(sheet)
            sheet.findViewById<View>(MaterialR.id.design_bottom_sheet)?.apply {
                setBackgroundResource(android.R.color.transparent)
                clipToOutline = true
                // 仅上方圆角：底边向下外扩，避免贴底时四角圆角留出导航栏缝
                outlineProvider = object : ViewOutlineProvider() {
                    override fun getOutline(v: View, outline: Outline) {
                        val r = 28f * resources.displayMetrics.density
                        outline.setRoundRect(0, 0, v.width, v.height + r.toInt(), r)
                    }
                }
            }
        }
        sheet.behavior.skipCollapsed = true
        sheet.behavior.state = BottomSheetBehavior.STATE_EXPANDED
        sheet.show()
    }

    private fun switchRowMeta(item: MallShopDescriptor): String {
        val tags = item.categoryTags
            .map { it.trim() }
            .filter { it.isNotEmpty() }
            .distinct()
            .filterNot {
                it == item.badge ||
                    it == getString(R.string.mall_badge_coming) ||
                    it == "即将开业"
            }
        if (tags.isNotEmpty()) return tags.joinToString(" · ")
        val slogan = item.slogan.trim()
        if (slogan.isNotEmpty()) return slogan
        val collect = item.collectLabel.trim()
        if (collect.isNotEmpty()) return collect
        return if (item.kind.equals("COMING_SOON", ignoreCase = true)) {
            getString(R.string.mall_badge_coming)
        } else {
            "品牌馆"
        }
    }

    private fun bindSwitchLogo(logo: ImageView, item: MallShopDescriptor) {
        val url = resolveShopImage(item.logoUrl) ?: resolveShopImage(item.coverUrl)
        logo.setImageResource(R.drawable.bg_mine_avatar)
        if (url == null) return
        logo.load(url) {
            crossfade(true)
            transformations(CircleCropTransformation())
            error(R.drawable.bg_mine_avatar)
            placeholder(R.drawable.bg_mine_avatar)
        }
    }

    private fun resolveShopImage(raw: String): String? =
        ShopImageSourcePolicy.resolve(raw, ge.mo.lin.common.config.ApiConfig.baseUrl)

    override fun onDestroy() {
        webDisposed = true
        binding.webView.apply {
            stopLoading()
            removeJavascriptInterface("UGB")
            webChromeClient = null
            webViewClient = WebViewClient()
            (parent as? ViewGroup)?.removeView(this)
            destroy()
        }
        super.onDestroy()
    }

    companion object {
        private const val EXTRA_SHOP_JSON = "shop_json"
        private const val EXTRA_ENTRY_URL = "entry_url"

        fun start(context: Context, shop: MallShopDescriptor, entryUrl: String) {
            val json = Json.encodeToString(shop)
            context.startActivity(
                Intent(context, ShopShellActivity::class.java)
                    .putExtra(EXTRA_SHOP_JSON, json)
                    .putExtra(EXTRA_ENTRY_URL, entryUrl),
            )
        }
    }
}
