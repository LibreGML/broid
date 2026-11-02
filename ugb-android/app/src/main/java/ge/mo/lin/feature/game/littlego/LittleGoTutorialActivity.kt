package ge.mo.lin.feature.game.littlego

import android.annotation.SuppressLint
import android.content.Context
import android.content.Intent
import android.os.Bundle
import android.view.LayoutInflater
import android.webkit.WebResourceRequest
import android.webkit.WebView
import android.webkit.WebViewClient
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.security.WebCapabilityGrant
import ge.mo.lin.common.security.WebUrlPolicy
import ge.mo.lin.databinding.ActivityLittlegoTutorialBinding

/** 小围棋「详细教学」：原生顶栏 + 本地 H5（assets/h5/littlego_tutorial.html）。 */
class LittleGoTutorialActivity : BaseActivity<ActivityLittlegoTutorialBinding>() {
    override val fitsSystemWindowInsets = false
    override val edgeToEdgeLightBars = true

    @Volatile
    private var activeGrant: WebCapabilityGrant? = null

    override fun inflateBinding(inflater: LayoutInflater) = ActivityLittlegoTutorialBinding.inflate(inflater)

    @SuppressLint("SetJavaScriptEnabled")
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        val page = WebUrlPolicy.page(PAGE_URL) ?: run {
            finish()
            return
        }
        activeGrant = WebUrlPolicy.grant(page)

        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { _, insets ->
            val top = insets.getInsets(WindowInsetsCompat.Type.systemBars()).top
            binding.statusBarSpace.layoutParams = binding.statusBarSpace.layoutParams.also { it.height = top }
            insets
        }
        ViewCompat.requestApplyInsets(binding.root)

        binding.backButton.setOnClickListener { finish() }

        val web = binding.webView
        WebUrlPolicy.configure(web.settings)
        web.settings.javaScriptEnabled = true
        web.settings.domStorageEnabled = false
        web.setBackgroundColor(0xFFFAF6F1.toInt())
        web.webViewClient = object : WebViewClient() {
            override fun shouldOverrideUrlLoading(view: WebView?, request: WebResourceRequest?): Boolean =
                route(request?.url?.toString().orEmpty(), request?.isForMainFrame == true)

            @Deprecated("Deprecated in Java")
            override fun shouldOverrideUrlLoading(view: WebView?, url: String?): Boolean =
                route(url.orEmpty(), true)

            override fun shouldInterceptRequest(
                view: WebView?,
                request: WebResourceRequest?,
            ): android.webkit.WebResourceResponse? {
                val current = activeGrant?.page ?: return WebUrlPolicy.blockedResponse()
                return WebUrlPolicy.intercept(
                    this@LittleGoTutorialActivity,
                    current,
                    request?.url?.toString().orEmpty(),
                    request?.isForMainFrame == true,
                )
            }
        }
        web.loadUrl(page.url)
    }

    /** 同页锚点交给 WebView；其它导航一律拦截。 */
    private fun route(raw: String, mainFrame: Boolean): Boolean {
        if (!mainFrame) return true
        val grant = activeGrant ?: return true
        val next = WebUrlPolicy.page(raw) ?: return true
        if (next.asset == grant.page.asset) return false
        return true
    }

    override fun onDestroy() {
        activeGrant?.revoke()
        activeGrant = null
        binding.webView.destroy()
        super.onDestroy()
    }

    companion object {
        private const val PAGE_URL = WebUrlPolicy.ASSET_PREFIX + "littlego_tutorial.html"

        fun intent(context: Context): Intent = Intent(context, LittleGoTutorialActivity::class.java)
    }
}
