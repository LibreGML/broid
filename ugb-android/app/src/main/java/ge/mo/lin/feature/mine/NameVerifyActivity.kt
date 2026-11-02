package ge.mo.lin.feature.mine

import android.os.Bundle
import android.view.LayoutInflater
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.databinding.ActivityNameVerifyBinding
import ge.mo.lin.common.ui.UgbTip

/** 实名认证，对齐 CUCU NameVerifyActivity。 */
class NameVerifyActivity : BaseActivity<ActivityNameVerifyBinding>() {
    override fun inflateBinding(inflater: LayoutInflater) = ActivityNameVerifyBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { _, insets ->
            val bars = insets.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout())
            binding.statusBarSpace.layoutParams = binding.statusBarSpace.layoutParams.also { it.height = bars.top }
            binding.statusBarSpace.requestLayout()
            insets
        }
        ViewCompat.requestApplyInsets(binding.root)
        binding.backButton.setOnClickListener { finish() }
        binding.startButton.setOnClickListener {
            val name = binding.nameInput.text?.toString()?.trim().orEmpty()
            val id = binding.idInput.text?.toString()?.trim().orEmpty()
            when {
                name.isBlank() -> UgbTip.show(this, R.string.name_verify_real_name_hint)
                id.length < 15 -> UgbTip.show(this, R.string.name_verify_id_hint)
                else -> FaceVerifyActivity.start(this)
            }
        }
    }
}
