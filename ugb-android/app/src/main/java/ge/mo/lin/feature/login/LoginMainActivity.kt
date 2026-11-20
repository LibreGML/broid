package ge.mo.lin.feature.login

import android.content.Intent
import android.graphics.Color
import android.graphics.Matrix
import android.graphics.SurfaceTexture
import android.media.MediaPlayer
import android.net.Uri
import android.os.Bundle
import android.text.SpannableString
import android.text.Spanned
import android.text.method.LinkMovementMethod
import android.text.style.ClickableSpan
import android.text.TextPaint
import android.view.LayoutInflater
import android.view.Surface
import android.view.TextureView
import android.view.View
import android.view.ViewGroup
import androidx.activity.SystemBarStyle
import androidx.activity.enableEdgeToEdge
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.updateLayoutParams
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
    private var mediaPlayer: MediaPlayer? = null
    private var videoContentWidth = 0
    private var videoContentHeight = 0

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
        // 合规：协议必须由用户主动勾选，不得默认勾选（#10）。
        binding.agreementCheck.isChecked = false
        binding.agreeNotice.visibility = View.GONE
        // 真机自动化：长按 logo 勾选协议，仅 debug 包启用，release 包不存在此入口（#10）。
        if (ge.mo.lin.BuildConfig.DEBUG) {
            binding.loginLogo.setOnLongClickListener {
                binding.agreementCheck.isChecked = true
                true
            }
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
        mediaPlayer?.takeIf { !it.isPlaying }?.start()
    }

    override fun onPause() {
        mediaPlayer?.takeIf { it.isPlaying }?.pause()
        super.onPause()
    }

    override fun onDestroy() {
        releasePlayer()
        super.onDestroy()
    }

    private fun setupVideo() {
        binding.backgroundPoster.setImageResource(R.drawable.bg_login_couple_sunset)
        binding.backgroundPoster.visibility = View.VISIBLE
        binding.backgroundVideo.addOnLayoutChangeListener { _, _, _, _, _, _, _, _, _ ->
            applyCoverTransform()
        }
        binding.backgroundVideo.surfaceTextureListener = object : TextureView.SurfaceTextureListener {
            override fun onSurfaceTextureAvailable(surface: SurfaceTexture, width: Int, height: Int) {
                startPlayer(Surface(surface))
            }

            override fun onSurfaceTextureSizeChanged(surface: SurfaceTexture, width: Int, height: Int) {
                applyCoverTransform()
            }

            override fun onSurfaceTextureDestroyed(surface: SurfaceTexture): Boolean {
                releasePlayer()
                return true
            }

            override fun onSurfaceTextureUpdated(surface: SurfaceTexture) = Unit
        }
        // 若 surface 已就绪（少见），直接开播
        binding.backgroundVideo.surfaceTexture?.let { startPlayer(Surface(it)) }
    }

    private fun startPlayer(surface: Surface) {
        if (mediaPlayer != null) {
            mediaPlayer?.setSurface(surface)
            applyCoverTransform()
            return
        }
        val uri = Uri.parse("android.resource://$packageName/${R.raw.login_bg_video}")
        runCatching {
            MediaPlayer().apply {
                setDataSource(this@LoginMainActivity, uri)
                setSurface(surface)
                isLooping = true
                setVolume(0f, 0f)
                setOnPreparedListener { player ->
                    videoContentWidth = player.videoWidth
                    videoContentHeight = player.videoHeight
                    applyCoverTransform()
                    player.start()
                    binding.backgroundPoster.visibility = View.GONE
                }
                setOnErrorListener { _, _, _ ->
                    binding.backgroundPoster.visibility = View.VISIBLE
                    binding.backgroundVideo.visibility = View.GONE
                    releasePlayer()
                    true
                }
                prepareAsync()
                mediaPlayer = this
            }
        }.onFailure {
            binding.backgroundPoster.visibility = View.VISIBLE
            binding.backgroundVideo.visibility = View.GONE
            surface.release()
        }
    }

    /**
     * TextureView 默认已把纹理拉伸铺满 view；再按像素比做 centerCrop 会绕原点二次放大 → 只剩左上角。
     * 正确做法：仅按宽高比差，绕中心放大较短边，裁掉两侧/上下。
     */
    private fun applyCoverTransform() {
        val vw = videoContentWidth
        val vh = videoContentHeight
        val view = binding.backgroundVideo
        val viewW = view.width.toFloat()
        val viewH = view.height.toFloat()
        if (vw <= 0 || vh <= 0 || viewW <= 0f || viewH <= 0f) return
        val videoRatio = vw.toFloat() / vh.toFloat()
        val viewRatio = viewW / viewH
        val matrix = Matrix()
        if (videoRatio > viewRatio) {
            // 视频比屏幕「更宽」：高度已铺满，横向放大裁左右
            matrix.setScale(videoRatio / viewRatio, 1f, viewW / 2f, viewH / 2f)
        } else {
            // 视频比屏幕「更高/更瘦」：宽度已铺满，纵向放大裁上下（全面屏常见）
            matrix.setScale(1f, viewRatio / videoRatio, viewW / 2f, viewH / 2f)
        }
        view.setTransform(matrix)
    }

    private fun releasePlayer() {
        mediaPlayer?.runCatching {
            stop()
            release()
        }
        mediaPlayer = null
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
