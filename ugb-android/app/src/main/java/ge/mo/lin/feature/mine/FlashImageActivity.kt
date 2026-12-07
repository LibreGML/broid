package ge.mo.lin.feature.mine

import ge.mo.lin.common.util.runCatchingCancellable
import android.content.Context
import android.content.Intent
import android.os.Bundle
import android.view.LayoutInflater
import android.view.WindowManager
import androidx.activity.OnBackPressedCallback
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.lifecycle.lifecycleScope
import coil.load
import coil.request.CachePolicy
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.security.FlashViewLedger
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.databinding.ActivityFlashImageBinding
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.isActive
import kotlinx.coroutines.launch

/**
 * QQ 风格闪照全屏查看。
 * - 接收方：关闭 / 倒计时结束 → 调用 burn 销毁。
 * - 发送方预览：可反复查看，关闭不销毁；对方销毁后服务端 URL 失效。
 */
class FlashImageActivity : BaseActivity<ActivityFlashImageBinding>() {
    override val fitsSystemWindowInsets = false
    override val edgeToEdgeLightBars = false

    private val api = NetworkModule.api
    private var conversationId = ""
    private var messageId = ""
    private var imageUrl = ""
    private var burnOnClose = true
    private var burned = false
    private var countdownJob: Job? = null

    override fun inflateBinding(inflater: LayoutInflater) = ActivityFlashImageBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        window.addFlags(WindowManager.LayoutParams.FLAG_SECURE)
        conversationId = intent.getStringExtra(EXTRA_CONVERSATION_ID).orEmpty()
        messageId = intent.getStringExtra(EXTRA_MESSAGE_ID).orEmpty()
        imageUrl = intent.getStringExtra(EXTRA_IMAGE_URL).orEmpty()
        burnOnClose = intent.getBooleanExtra(EXTRA_BURN_ON_CLOSE, true)
        if (conversationId.isBlank() || messageId.isBlank() || imageUrl.isBlank()) {
            UgbTip.show(binding.root, R.string.chat_flash_invalid)
            finish()
            return
        }
        if (burnOnClose) {
            // 接收方：已看过（哪怕上次 burn 失败）就不再展示；展示前先落盘「已查看」（#11）。
            if (FlashViewLedger.isViewed(conversationId, messageId) ||
                !FlashViewLedger.markViewed(conversationId, messageId)
            ) {
                UgbTip.show(binding.root, R.string.chat_flash_destroyed)
                burned = true
                setResult(RESULT_OK)
                finish()
                return
            }
        }
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { _, insets ->
            val bars = insets.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout())
            binding.statusBarSpace.layoutParams = binding.statusBarSpace.layoutParams.also { it.height = bars.top }
            binding.statusBarSpace.requestLayout()
            insets
        }
        ViewCompat.requestApplyInsets(binding.root)
        binding.hintText.setText(
            if (burnOnClose) R.string.chat_flash_viewing else R.string.chat_flash_viewing_preview,
        )
        binding.closeHint.setText(
            if (burnOnClose) R.string.chat_flash_close_hint else R.string.chat_flash_close_hint_preview,
        )
        binding.flashImage.load(imageUrl) {
            diskCachePolicy(CachePolicy.DISABLED)
            memoryCachePolicy(CachePolicy.DISABLED)
            networkCachePolicy(CachePolicy.READ_ONLY)
            crossfade(true)
            allowHardware(true)
        }
        binding.root.setOnClickListener { finishViewer() }
        binding.closeHint.setOnClickListener { finishViewer() }
        onBackPressedDispatcher.addCallback(this, object : OnBackPressedCallback(true) {
            override fun handleOnBackPressed() = finishViewer()
        })
        startCountdown()
    }

    override fun onDestroy() {
        countdownJob?.cancel()
        binding.flashImage.setImageDrawable(null)
        super.onDestroy()
    }

    private fun startCountdown() {
        countdownJob?.cancel()
        countdownJob = lifecycleScope.launch {
            for (sec in COUNTDOWN_SEC downTo 1) {
                if (!isActive) return@launch
                binding.countdownText.text = getString(R.string.chat_flash_countdown, sec)
                delay(1000)
            }
            finishViewer()
        }
    }

    private fun finishViewer() {
        if (isFinishing) return
        if (!burnOnClose) {
            setResult(RESULT_OK)
            finish()
            return
        }
        lifecycleScope.launch {
            burnOnce()
            setResult(RESULT_OK)
            finish()
        }
    }

    private suspend fun burnOnce() {
        if (burned) return
        burned = true
        runCatchingCancellable {
            api.burnFlashImage(conversationId, messageId)
        }.onSuccess {
            FlashViewLedger.markBurned(conversationId, messageId)
        }.onFailure {
            // 服务端未确认销毁：本机账本仍记为已查看，聊天页会补偿重试 burn，图片不会再展示。
            if (it is kotlinx.coroutines.CancellationException) throw it
            UgbTip.show(binding.root, ApiErrorMapper.message(it))
        }
    }

    companion object {
        private const val EXTRA_CONVERSATION_ID = "conversation_id"
        private const val EXTRA_MESSAGE_ID = "message_id"
        private const val EXTRA_IMAGE_URL = "image_url"
        private const val EXTRA_BURN_ON_CLOSE = "burn_on_close"
        private const val COUNTDOWN_SEC = 10

        fun intent(
            context: Context,
            conversationId: String,
            messageId: String,
            imageUrl: String,
            burnOnClose: Boolean = true,
        ): Intent = Intent(context, FlashImageActivity::class.java)
            .putExtra(EXTRA_CONVERSATION_ID, conversationId)
            .putExtra(EXTRA_MESSAGE_ID, messageId)
            .putExtra(EXTRA_IMAGE_URL, imageUrl)
            .putExtra(EXTRA_BURN_ON_CLOSE, burnOnClose)
    }
}
