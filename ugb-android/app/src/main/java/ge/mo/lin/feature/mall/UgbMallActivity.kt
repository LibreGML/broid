package ge.mo.lin.feature.mall

import android.content.Context
import android.content.Intent
import android.os.Bundle
import android.view.LayoutInflater
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.databinding.ActivityUgbMallBinding

/** 平台自营 UGB商城占位页（区别于首页「周边商家」入驻馆）。 */
class UgbMallActivity : BaseActivity<ActivityUgbMallBinding>() {
    override val fitsSystemWindowInsets = false

    override fun inflateBinding(inflater: LayoutInflater) = ActivityUgbMallBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { _, insets ->
            val bars = insets.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout())
            val extraTop = (16 * resources.displayMetrics.density).toInt()
            binding.statusBarSpace.layoutParams = binding.statusBarSpace.layoutParams.also {
                it.height = bars.top + extraTop
            }
            binding.statusBarSpace.requestLayout()
            binding.root.setPadding(
                binding.root.paddingLeft,
                binding.root.paddingTop,
                binding.root.paddingRight,
                bars.bottom + (24 * resources.displayMetrics.density).toInt(),
            )
            insets
        }
        ViewCompat.requestApplyInsets(binding.root)
        binding.backButton.setOnClickListener { finish() }
    }

    companion object {
        fun start(context: Context) {
            context.startActivity(Intent(context, UgbMallActivity::class.java))
        }
    }
}
