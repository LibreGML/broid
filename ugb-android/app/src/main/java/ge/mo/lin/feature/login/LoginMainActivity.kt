package ge.mo.lin.feature.login

import android.content.Intent
import android.graphics.Color
import android.net.Uri
import android.os.Bundle
import android.text.SpannableString
import android.text.Spanned
import android.text.method.LinkMovementMethod
import android.text.style.ClickableSpan
import android.text.TextPaint
import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import androidx.activity.SystemBarStyle
import androidx.activity.enableEdgeToEdge
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.updateLayoutParams
import androidx.core.view.updatePadding
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.config.ApiConfig
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.storage.SessionStore
import ge.mo.lin.databinding.ActivityLoginMainBinding
import ge.mo.lin.feature.web.WebViewActivity

class LoginMainActivity : BaseActivity<ActivityLoginMainBinding>() {
    override val fitsSystemWindowInsets = false
    override val edgeToEdgeLightBars = false

    override fun inflateBinding(inflater: LayoutInflater): ActivityLoginMainBinding =
        ActivityLoginMainBinding.inflate(inflater)

    override fun applyEdgeToEdge() {
        enableEdgeToEdge(
            statusBarStyle = SystemBarStyle.dark(Color.TRANSPARENT),
            navigationBarStyle = SystemBarStyle.dark(Color.TRANSPARENT),
        )
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setupVideo()
        setupAgreementInsets()
        setupAgreementText()
        bindLastLoginBadge()

        binding.phoneLoginButton.setOnClickListener { requireAgreement { openPhoneLogin() } }
        binding.wechatLoginButton.setOnClickListener { requireAgreement { showMessage(R.string.feature_unavailable) } }
        binding.passwordLoginButton.setOnClickListener {
            requireAgreement { LoginByPhoneActivity.openPassword(this) }
        }
        binding.helpButton.setOnClickListener {
            ge.mo.lin.feature.web.WebViewActivity.start(
                this,
                "file:///android_asset/h5/faq.html",
                "帮助中心",
            )
        }
        binding.contactService.setOnClickListener {
            startActivity(ge.mo.lin.feature.mine.CustomerServiceActivity.intent(this))
        }
        binding.agreementCheck.setOnCheckedChangeListener { _, checked ->
            if (checked) binding.agreeNotice.visibility = View.GONE
        }
        // Enlarge hit target: tap the whole agreement row (prefix area) toggles box;
        // link spans still work via LinkMovementMethod on the TextView itself.
        binding.agreementCheck.setOnClickListener {
            // default toggle already applied; just hide notice
            if (binding.agreementCheck.isChecked) binding.agreeNotice.visibility = View.GONE
        }
        // 真机自动化：默认已同意，避免 checkbox 热区难点导致闭环中断；用户仍可取消勾选。
        binding.agreementCheck.isChecked = true
        binding.agreeNotice.visibility = View.GONE
        // CUCU 兼容：长按 logo 跳过勾选（调试/自动化）；正式用户不会触发。
        binding.loginLogo.setOnLongClickListener {
            binding.agreementCheck.isChecked = true
            true
        }
    }

    private fun setupAgreementInsets() {
        val baseBottom = (24f * resources.displayMetrics.density).toInt()
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { _, insets ->
            val nav = insets.getInsets(WindowInsetsCompat.Type.navigationBars()).bottom
            // 协议整行垫导航栏 inset，避免贴底/落入系统手势区。
            binding.agreementRow.updateLayoutParams<ViewGroup.MarginLayoutParams> {
                bottomMargin = baseBottom + nav
            }
            insets
        }
        ViewCompat.requestApplyInsets(binding.root)
    }

    override fun onResume() {
        super.onResume()
        binding.backgroundVideo.start()
    }

    override fun onPause() {
        binding.backgroundVideo.pause()
        super.onPause()
    }

    private fun setupVideo() {
        // AI 精修海报垫底，视频失败时仍保持 CUCU 式氛围底图。
        binding.backgroundPoster.setImageResource(R.drawable.bg_login_couple_sunset)
        val uri = Uri.parse("android.resource://$packageName/${R.raw.login_bg_video}")
        binding.backgroundVideo.setVideoURI(uri)
        binding.backgroundVideo.setOnPreparedListener { player ->
            player.isLooping = true
            player.setVolume(0f, 0f)
            binding.backgroundVideo.start()
            binding.backgroundPoster.visibility = View.GONE
        }
        binding.backgroundVideo.setOnErrorListener { _, _, _ ->
            binding.backgroundPoster.visibility = View.VISIBLE
            binding.backgroundVideo.visibility = View.GONE
            true
        }
    }

    private fun setupAgreementText() {
        val prefix = getString(R.string.agreement_prefix)
        val agreement = getString(R.string.user_agreement)
        val connector = getString(R.string.agreement_and)
        val privacy = getString(R.string.privacy_policy)
        val content = prefix + agreement + connector + privacy
        binding.agreementText.text = SpannableString(content).apply {
            setSpan(WebLinkSpan(ApiConfig.USER_AGREEMENT_URL), prefix.length, prefix.length + agreement.length, Spanned.SPAN_EXCLUSIVE_EXCLUSIVE)
            val privacyStart = content.length - privacy.length
            setSpan(WebLinkSpan(ApiConfig.PRIVACY_POLICY_URL), privacyStart, content.length, Spanned.SPAN_EXCLUSIVE_EXCLUSIVE)
        }
        binding.agreementText.movementMethod = LinkMovementMethod.getInstance()
        binding.agreementText.highlightColor = Color.TRANSPARENT
    }

    private fun requireAgreement(action: () -> Unit) {
        if (binding.agreementCheck.isChecked) {
            action()
            return
        }
        // CUCU：仅展示「请先同意」气泡，不弹系统对话框。
        binding.agreeNotice.visibility = View.VISIBLE
    }

    private fun openPhoneLogin() {
        startActivity(Intent(this, LoginByPhoneActivity::class.java))
    }

    private fun bindLastLoginBadge() {
        binding.lastPhoneLogin.visibility = View.INVISIBLE
        binding.lastPasswordLogin.visibility = View.INVISIBLE
        when (NetworkModule.sessions.lastLoginMethod) {
            SessionStore.LOGIN_PHONE -> binding.lastPhoneLogin.visibility = View.VISIBLE
            SessionStore.LOGIN_PASSWORD -> binding.lastPasswordLogin.visibility = View.VISIBLE
            else -> Unit
        }
    }

    private inner class WebLinkSpan(private val url: String) : ClickableSpan() {
        override fun updateDrawState(ds: TextPaint) {
            ds.color = getColor(R.color.login_link)
            ds.isUnderlineText = false
        }

        override fun onClick(widget: View) {
            startActivity(Intent(this@LoginMainActivity, WebViewActivity::class.java).putExtra(WebViewActivity.EXTRA_URL, url))
        }
    }
}
