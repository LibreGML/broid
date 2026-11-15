package ge.mo.lin.feature.trend

import android.content.Intent
import android.os.Bundle
import android.text.Editable
import android.text.TextWatcher
import android.view.LayoutInflater
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.updatePadding
import androidx.lifecycle.lifecycleScope
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.databinding.ActivityWriteTextBinding
import kotlinx.coroutines.launch

/** 写文字（page027）：便签式文本创作，下一步进入发布页真实发布。 */
class WriteTextActivity : BaseActivity<ActivityWriteTextBinding>() {

    override fun inflateBinding(inflater: LayoutInflater) = ActivityWriteTextBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { v, insets ->
            val bars = insets.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout())
            binding.statusBarSpace.layoutParams = binding.statusBarSpace.layoutParams
                .also { it.height = bars.top }
            binding.statusBarSpace.requestLayout()
            v.updatePadding(bottom = 0)
            insets
        }
        ViewCompat.requestApplyInsets(binding.root)
        binding.backButton.setOnClickListener { finish() }
        val maxLen = 150
        binding.contentInput.addTextChangedListener(object : TextWatcher {
            override fun beforeTextChanged(s: CharSequence?, st: Int, c: Int, a: Int) = Unit
            override fun onTextChanged(s: CharSequence?, st: Int, c: Int, a: Int) = Unit
            override fun afterTextChanged(s: Editable?) {
                val len = s?.toString()?.length ?: 0
                binding.charCount.text = getString(R.string.writetext_count_fmt, len, maxLen)
                val hasText = len > 0
                binding.nextButton.setTextColor(if (hasText) 0xFF17D2DE.toInt() else 0xFFBBBBBB.toInt())
                binding.nextButton.isEnabled = hasText
                binding.nextButton.setBackgroundResource(R.drawable.bg_writetext_next)
            }
        })
        binding.nextButton.setOnClickListener {
            val text = binding.contentInput.text?.toString()?.trim().orEmpty()
            if (text.isEmpty()) return@setOnClickListener
            lifecycleScope.launch {
                if (!TrendQuotaGate.ensureCanPublish(this@WriteTextActivity)) return@launch
                // 跳过「选择配图」，直接进入发布动态页。
                startActivity(
                    Intent(this@WriteTextActivity, TrendPostActivity::class.java)
                        .putExtra(TrendPostActivity.EXTRA_TEXT, text),
                )
            }
        }
    }
}
