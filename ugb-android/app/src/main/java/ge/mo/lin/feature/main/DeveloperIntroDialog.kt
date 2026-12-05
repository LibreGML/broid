package ge.mo.lin.feature.main

import ge.mo.lin.common.util.runCatchingCancellable
import android.animation.AnimatorSet
import android.animation.ObjectAnimator
import android.animation.ValueAnimator
import android.app.Activity
import android.app.Dialog
import android.content.Intent
import android.graphics.Color
import android.graphics.Outline
import android.graphics.drawable.ColorDrawable
import android.net.Uri
import android.os.Build
import android.os.Bundle
import android.os.Handler
import android.os.Looper
import android.text.SpannableStringBuilder
import android.text.Spanned
import android.text.style.ForegroundColorSpan
import android.view.Gravity
import android.view.HapticFeedbackConstants
import android.view.View
import android.view.ViewGroup
import android.view.ViewOutlineProvider
import android.view.Window
import android.view.WindowManager
import android.view.animation.LinearInterpolator
import android.view.animation.PathInterpolator
import androidx.core.animation.doOnEnd
import androidx.core.view.ViewCompat
import androidx.core.view.WindowCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.isVisible
import androidx.core.view.updatePadding
import androidx.lifecycle.LifecycleOwner
import androidx.lifecycle.lifecycleScope
import coil.load
import coil.request.CachePolicy
import ge.mo.lin.R
import ge.mo.lin.common.config.MediaUrl
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.DirectConversationRequest
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.ui.UgbMotion
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.databinding.DialogDeveloperIntroBinding
import ge.mo.lin.feature.mine.ChatActivity
import kotlinx.coroutines.launch
import java.util.Calendar
import java.util.Locale
import kotlin.random.Random

/**
 * 长按首页 Tab → 原生玻璃开发者卡片（仅卡片，无整页背景）。
 * 头像 / 私聊对接 [UgbDeveloper]（18952131770 / id=3）。
 */
class DeveloperIntroDialog(
    private val host: Activity,
) : Dialog(host, R.style.Theme_Ugb_DeveloperIntro) {

    private lateinit var binding: DialogDeveloperIntroBinding
    private val mainHandler = Handler(Looper.getMainLooper())
    private var dismissing = false
    private var chatOpening = false
    private var peerName: String = UgbDeveloper.DISPLAY_NAME
    private var peerAvatar: String? = null
    private var typeIndex = 0
    private var typingDone = false
    private var caretPhase = 0f
    private var pillPulse: ObjectAnimator? = null
    private var glowPulse: ObjectAnimator? = null

    private val clockTick = object : Runnable {
        override fun run() {
            if (!::binding.isInitialized) return
            val cal = Calendar.getInstance()
            binding.devTime.text = String.format(
                Locale.US,
                "%02d:%02d:%02d",
                cal.get(Calendar.HOUR_OF_DAY),
                cal.get(Calendar.MINUTE),
                cal.get(Calendar.SECOND),
            )
            val delay = 1000L - (System.currentTimeMillis() % 1000L)
            mainHandler.postDelayed(this, delay)
        }
    }

    /**
     * 炫酷打字机：双字快进、标点顿挫、末尾字短暂高亮，
     * 尾部始终挂青蓝发光光标（呼吸相位驱动）。
     */
    private val typeTick = object : Runnable {
        override fun run() {
            if (!::binding.isInitialized) return
            val full = host.getString(R.string.dev_intro_bio)
            if (typeIndex < full.length) {
                val ch = full.getOrNull(typeIndex)
                val step = when {
                    typeIndex < 3 -> 1
                    ch == '，' || ch == '。' || ch == '：' || ch == '、' -> 1
                    else -> 2 + if (Random.nextFloat() < 0.18f) 1 else 0
                }
                typeIndex = (typeIndex + step).coerceAtMost(full.length)
                caretPhase = (caretPhase + 0.18f) % 1f
                renderTypedBio(full)
                val pause = when {
                    typeIndex > 0 && full[typeIndex - 1] in charArrayOf('，', '。', '：') -> 42L
                    else -> 9L + Random.nextLong(0, 6)
                }
                mainHandler.postDelayed(this, pause)
            } else if (!typingDone) {
                typingDone = true
                renderTypedBio(full)
                mainHandler.post(caretPulse)
            }
        }
    }

    private val caretPulse = object : Runnable {
        override fun run() {
            if (!::binding.isInitialized) return
            caretPhase = (caretPhase + 0.07f) % 1f
            renderTypedBio(host.getString(R.string.dev_intro_bio))
            mainHandler.postDelayed(this, 42L)
        }
    }

    private fun renderTypedBio(full: String) {
        val end = typeIndex.coerceIn(0, full.length)
        val shown = full.substring(0, end)
        val builder = SpannableStringBuilder(shown)
        // 刚打出的尾部 1～3 字带青蓝余晖，形成「墨迹刚落」的高级感
        if (end > 0 && !typingDone) {
            val glowLen = minOf(3, end)
            val from = end - glowLen
            for (i in from until end) {
                val t = (i - from + 1).toFloat() / glowLen
                val color = Color.argb(
                    (255 * (0.55f + 0.45f * t)).toInt(),
                    (47 + (79 - 47) * t).toInt(),
                    (123 + (208 - 123) * t).toInt(),
                    255,
                )
                builder.setSpan(
                    ForegroundColorSpan(color),
                    i,
                    i + 1,
                    Spanned.SPAN_EXCLUSIVE_EXCLUSIVE,
                )
            }
        }
        val caretStart = builder.length
        builder.append("\u200B") // 零宽占位，由 ReplacementSpan 画光标
        builder.setSpan(
            DevGlowCaretSpan(host.resources.displayMetrics.density, caretPhase),
            caretStart,
            builder.length,
            Spanned.SPAN_EXCLUSIVE_EXCLUSIVE,
        )
        binding.devBio.text = builder
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        requestWindowFeature(Window.FEATURE_NO_TITLE)
        binding = DialogDeveloperIntroBinding.inflate(layoutInflater)
        setContentView(binding.root)

        window?.let { win ->
            win.setBackgroundDrawable(ColorDrawable(Color.TRANSPARENT))
            win.setLayout(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT)
            win.setGravity(Gravity.CENTER)
            win.clearFlags(WindowManager.LayoutParams.FLAG_DIM_BEHIND)
            win.addFlags(WindowManager.LayoutParams.FLAG_DRAWS_SYSTEM_BAR_BACKGROUNDS)
            win.statusBarColor = Color.TRANSPARENT
            win.navigationBarColor = Color.TRANSPARENT
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
                win.isNavigationBarContrastEnforced = false
                win.isStatusBarContrastEnforced = false
            }
            win.setWindowAnimations(0)
            WindowCompat.setDecorFitsSystemWindows(win, false)
            WindowCompat.getInsetsController(win, win.decorView).apply {
                isAppearanceLightStatusBars = true
                isAppearanceLightNavigationBars = true
            }
        }
        setCancelable(true)
        setCanceledOnTouchOutside(true)

        ViewCompat.setOnApplyWindowInsetsListener(binding.devCenterStage) { v, insets ->
            val bars = insets.getInsets(
                WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout(),
            )
            val dens = host.resources.displayMetrics.density
            v.updatePadding(
                left = (28f * dens).toInt(),
                top = maxOf((28f * dens).toInt(), bars.top + (12f * dens).toInt()),
                right = (28f * dens).toInt(),
                bottom = maxOf((28f * dens).toInt(), bars.bottom + (12f * dens).toInt()),
            )
            insets
        }
        ViewCompat.requestApplyInsets(binding.devCenterStage)

        clipCardAndAvatar()
        clipCtaRipple()
        // BlurMaskFilter 光标外晕需要软件层
        binding.devBio.setLayerType(View.LAYER_TYPE_SOFTWARE, null)
        binding.devScrim.setOnClickListener { dismissAnimated() }
        binding.devClose.setOnClickListener { dismissAnimated() }
        binding.devOp.setOnClickListener { openBlog() }
        binding.devBlogUrl.setOnClickListener { openBlog() }
        binding.devCta.setOnClickListener { openChat() }
        UgbMotion.bindPressScale(binding.devCta, scale = 0.978f)
        UgbMotion.bindPressScale(binding.devClose, scale = 0.9f)
        UgbMotion.bindPressScale(binding.devOp, scale = 0.94f)

        prepareEnterState()
        binding.devCardShell.post {
            lockCenterPivot()
            playEnter()
            mainHandler.post(clockTick)
            mainHandler.postDelayed(typeTick, 70L)
            startPillPulse()
            startCornerGlowPulse()
            loadDeveloperProfile()
        }
    }

    private fun clipCardAndAvatar() {
        val dens = host.resources.displayMetrics.density
        val radius = 28f * dens
        binding.devCardShell.outlineProvider = object : ViewOutlineProvider() {
            override fun getOutline(view: View, outline: Outline) {
                outline.setRoundRect(0, 0, view.width, view.height, radius)
            }
        }
        binding.devCardShell.clipToOutline = true
        val avatar = binding.devAvatar
        avatar.outlineProvider = object : ViewOutlineProvider() {
            override fun getOutline(view: View, outline: Outline) {
                outline.setOval(0, 0, view.width, view.height)
            }
        }
        avatar.clipToOutline = true
    }

    /** CTA 圆角 outline：按压涟漪不得画出长方形。 */
    private fun clipCtaRipple() {
        val dens = host.resources.displayMetrics.density
        val radius = 15f * dens
        val cta = binding.devCta
        cta.outlineProvider = object : ViewOutlineProvider() {
            override fun getOutline(view: View, outline: Outline) {
                outline.setRoundRect(0, 0, view.width, view.height, radius)
            }
        }
        cta.clipToOutline = true
    }

    /** 每次打开都打接口；Coil 跳过内存/磁盘缓存，头像一变卡片立刻跟上。 */
    private fun loadDeveloperProfile() {
        val owner = host as? LifecycleOwner ?: return
        owner.lifecycleScope.launch {
            runCatching { NetworkModule.api.userProfile(UgbDeveloper.USER_ID) }
                .onSuccess { profile ->
                    peerName = profile.nickname.ifBlank { UgbDeveloper.DISPLAY_NAME }
                    peerAvatar = MediaUrl.resolve(profile.avatarUrl)
                    binding.devName.text = peerName
                    val url = peerAvatar
                    if (!url.isNullOrBlank()) {
                        binding.devAvatarGlyph.isVisible = false
                        // 跳过 Coil 内存/磁盘缓存，仍走网络； bustKey 保证同 URL 换图也刷新
                        val bustKey = "dev-avatar-${UgbDeveloper.USER_ID}-${System.currentTimeMillis()}"
                        binding.devAvatar.load(url) {
                            crossfade(160)
                            memoryCachePolicy(CachePolicy.DISABLED)
                            diskCachePolicy(CachePolicy.DISABLED)
                            memoryCacheKey(bustKey)
                            diskCacheKey(bustKey)
                            listener(
                                onSuccess = { _, _ ->
                                    binding.devAvatarGlyph.isVisible = false
                                },
                                onError = { _, _ ->
                                    binding.devAvatarGlyph.isVisible = true
                                },
                            )
                        }
                    } else {
                        binding.devAvatar.setImageDrawable(null)
                        binding.devAvatarGlyph.isVisible = true
                    }
                }
        }
    }

    private fun prepareEnterState() {
        val dens = host.resources.displayMetrics.density
        binding.devScrim.alpha = 0f
        binding.devCardShell.alpha = 0f
        binding.devCardShell.scaleX = 0.94f
        binding.devCardShell.scaleY = 0.94f
        binding.devCardShell.translationY = 16f * dens
        binding.devBio.text = ""
        lockCenterPivot()
    }

    private fun lockCenterPivot() {
        val shell = binding.devCardShell
        if (shell.width > 0) shell.pivotX = shell.width / 2f
        if (shell.height > 0) shell.pivotY = shell.height / 2f
    }

    private fun playEnter() {
        lockCenterPivot()
        val dens = host.resources.displayMetrics.density
        val soft = PathInterpolator(0.2f, 0.9f, 0.24f, 1f)
        val scrim = ObjectAnimator.ofFloat(binding.devScrim, View.ALPHA, 0f, 1f).setDuration(220)
        val cardAlpha = ObjectAnimator.ofFloat(binding.devCardShell, View.ALPHA, 0f, 1f).setDuration(280)
        val sx = ObjectAnimator.ofFloat(binding.devCardShell, View.SCALE_X, 0.94f, 1f).setDuration(360)
        val sy = ObjectAnimator.ofFloat(binding.devCardShell, View.SCALE_Y, 0.94f, 1f).setDuration(360)
        val ty = ObjectAnimator.ofFloat(binding.devCardShell, View.TRANSLATION_Y, 16f * dens, 0f).setDuration(360)
        listOf(scrim, cardAlpha, sx, sy, ty).forEach { it.interpolator = soft }
        AnimatorSet().apply {
            playTogether(scrim, cardAlpha, sx, sy, ty)
            start()
        }
    }

    private fun startPillPulse() {
        pillPulse?.cancel()
        pillPulse = ObjectAnimator.ofFloat(binding.devPillDot, View.ALPHA, 1f, 0.42f, 1f).apply {
            duration = 2000L
            repeatCount = ValueAnimator.INFINITE
            interpolator = LinearInterpolator()
            start()
        }
    }

    private fun startCornerGlowPulse() {
        glowPulse?.cancel()
        val glow = binding.devCornerGlow
        // 淡淡呼吸，始终可见
        glowPulse = ObjectAnimator.ofFloat(glow, View.ALPHA, 0.82f, 1f, 0.82f).apply {
            duration = 3600L
            repeatCount = ValueAnimator.INFINITE
            interpolator = LinearInterpolator()
            start()
        }
    }

    private fun openBlog() {
        runCatching {
            host.startActivity(Intent(Intent.ACTION_VIEW, Uri.parse(UgbDeveloper.BLOG_URL)))
        }
    }

    private fun openChat() {
        if (chatOpening) return
        // 葛墨林本人点「去和TA聊天」：不打接口、不进会话，温柔提示自爱。
        if (UgbDeveloper.isSelf(NetworkModule.sessions.userId)) {
            UgbTip.show(host, R.string.dev_intro_chat_self_tip)
            return
        }
        chatOpening = true
        binding.devCta.isEnabled = false
        binding.devCtaText.setText(R.string.dev_intro_cta_connecting)
        val owner = host as? LifecycleOwner
        if (owner == null) {
            resetChatCta()
            return
        }
        owner.lifecycleScope.launch {
            runCatchingCancellable {
                NetworkModule.api.directConversation(DirectConversationRequest(UgbDeveloper.USER_ID))
            }.onSuccess { result ->
                val cid = result.data.conversationId.trim()
                if (cid.isEmpty()) {
                    resetChatCta()
                    UgbTip.show(host, R.string.dev_intro_chat_failed, UgbTip.LENGTH_LONG)
                    return@onSuccess
                }
                dismissAnimated {
                    host.startActivity(
                        Intent(host, ChatActivity::class.java)
                            .putExtra(ChatActivity.EXTRA_CONVERSATION_ID, cid)
                            .putExtra(ChatActivity.EXTRA_PEER_ID, UgbDeveloper.USER_ID)
                            .putExtra(ChatActivity.EXTRA_PEER_NAME, peerName)
                            .putExtra(ChatActivity.EXTRA_PEER_AVATAR, peerAvatar),
                    )
                }
            }.onFailure { err ->
                resetChatCta()
                UgbTip.show(host, ApiErrorMapper.message(err), UgbTip.LENGTH_LONG)
            }
        }
    }

    private fun resetChatCta() {
        chatOpening = false
        if (!::binding.isInitialized) return
        binding.devCta.isEnabled = true
        binding.devCtaText.setText(R.string.dev_intro_blog_cta)
    }

    fun dismissAnimated(after: (() -> Unit)? = null) {
        if (dismissing || !isShowing) {
            after?.invoke()
            return
        }
        dismissing = true
        stopLoops()
        lockCenterPivot()
        val dens = host.resources.displayMetrics.density
        val ease = PathInterpolator(0.4f, 0f, 1f, 1f)
        val scrim = ObjectAnimator.ofFloat(binding.devScrim, View.ALPHA, binding.devScrim.alpha, 0f)
        val cardAlpha = ObjectAnimator.ofFloat(binding.devCardShell, View.ALPHA, binding.devCardShell.alpha, 0f)
        val sx = ObjectAnimator.ofFloat(binding.devCardShell, View.SCALE_X, binding.devCardShell.scaleX, 0.96f)
        val sy = ObjectAnimator.ofFloat(binding.devCardShell, View.SCALE_Y, binding.devCardShell.scaleY, 0.96f)
        val ty = ObjectAnimator.ofFloat(
            binding.devCardShell,
            View.TRANSLATION_Y,
            binding.devCardShell.translationY,
            10f * dens,
        )
        listOf(scrim, cardAlpha, sx, sy, ty).forEach {
            it.duration = 180
            it.interpolator = ease
        }
        AnimatorSet().apply {
            playTogether(scrim, cardAlpha, sx, sy, ty)
            doOnEnd {
                dismiss()
                after?.invoke()
            }
            start()
        }
    }

    private fun stopLoops() {
        mainHandler.removeCallbacks(clockTick)
        mainHandler.removeCallbacks(typeTick)
        mainHandler.removeCallbacks(caretPulse)
        pillPulse?.cancel()
        pillPulse = null
        glowPulse?.cancel()
        glowPulse = null
    }

    override fun dismiss() {
        stopLoops()
        super.dismiss()
    }

    @Deprecated("Deprecated in Java")
    override fun onBackPressed() {
        dismissAnimated()
    }

    companion object {
        fun show(activity: Activity, anchor: View? = null) {
            if (activity.isFinishing || activity.isDestroyed) return
            anchor?.performHapticFeedback(HapticFeedbackConstants.LONG_PRESS)
            DeveloperIntroDialog(activity).show()
        }
    }
}
