package ge.mo.lin.feature.mine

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
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.databinding.ActivityFlashImageBinding
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.isActive
import kotlinx.coroutines.launch

/** QQ 风格闪照：全屏查看，关闭或倒计时结束后销毁。 */
class FlashImageActivity : BaseActivity<ActivityFlashImageBinding>() {
    override val fitsSystemWindowInsets = false
    override val edgeToEdgeLightBars = false

    private val api = NetworkModule.api
    private var conversationId = ""
    private var messageId = ""
    private var imageUrl = ""
    private var burned = false
    private var countdownJob: Job? = null

    override fun inflateBinding(inflater: LayoutInflater) = ActivityFlashImageBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        window.addFlags(WindowManager.LayoutParams.FLAG_SECURE)
        conversationId = intent.getStringExtra(EXTRA_CONVERSATION_ID).orEmpty()
        messageId = intent.getStringExtra(EXTRA_MESSAGE_ID).orEmpty()
        imageUrl = intent.getStringExtra(EXTRA_IMAGE_URL).orEmpty()
        if (conversationId.isBlank() || messageId.isBlank() || imageUrl.isBlank()) {
            UgbTip.show(binding.root, R.string.chat_flash_invalid)
            finish()
            return
        }
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { _, insets ->
            val bars = insets.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout())
            binding.statusBarSpace.layoutParams = binding.statusBarSpace.layoutParams.also { it.height = bars.top }
            binding.statusBarSpace.requestLayout()
            insets
        }
        ViewCompat.requestApplyInsets(binding.root)
        binding.flashImage.load(imageUrl) {
            diskCachePolicy(CachePolicy.DISABLED)
            memoryCachePolicy(CachePolicy.DISABLED)
            // Permit the authenticated network fetch; disk/memory remain off.
            networkCachePolicy(CachePolicy.READ_ONLY)
            crossfade(true)
            allowHardware(true)
        }
        binding.root.setOnClickListener { finishAfterBurn() }
        binding.closeHint.setOnClickListener { finishAfterBurn() }
        onBackPressedDispatcher.addCallback(this, object : OnBackPressedCallback(true) {
            override fun handleOnBackPressed() = finishAfterBurn()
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
            finishAfterBurn()
        }
    }

    private fun finishAfterBurn() {
        if (isFinishing) return
        lifecycleScope.launch {
            burnOnce()
            finish()
        }
    }

    private suspend fun burnOnce() {
        if (burned) return
        burned = true
        runCatching {
            api.burnFlashImage(conversationId, messageId)
        }.onFailure {
            // Still close UI; next history refresh will reconcile.
            UgbTip.show(binding.root, ApiErrorMapper.message(it))
        }
    }

    companion object {
        private const val EXTRA_CONVERSATION_ID = "conversation_id"
        private const val EXTRA_MESSAGE_ID = "message_id"
        private const val EXTRA_IMAGE_URL = "image_url"
        private const val COUNTDOWN_SEC = 10

        fun intent(
            context: Context,
            conversationId: String,
            messageId: String,
            imageUrl: String,
        ): Intent = Intent(context, FlashImageActivity::class.java)
            .putExtra(EXTRA_CONVERSATION_ID, conversationId)
            .putExtra(EXTRA_MESSAGE_ID, messageId)
            .putExtra(EXTRA_IMAGE_URL, imageUrl)
    }
}
