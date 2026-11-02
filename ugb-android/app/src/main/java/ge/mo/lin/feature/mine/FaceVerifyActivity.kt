package ge.mo.lin.feature.mine

import android.content.Context
import android.content.Intent
import android.os.Bundle
import android.view.LayoutInflater
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.databinding.ActivityFaceVerifyBinding
import ge.mo.lin.common.ui.UgbTip

/** 人脸认证引导页：替换 NameVerify 的 Toast stub，对齐 CUCU 人脸框流程。 */
class FaceVerifyActivity : BaseActivity<ActivityFaceVerifyBinding>() {
    override fun inflateBinding(inflater: LayoutInflater) = ActivityFaceVerifyBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { _, insets ->
            val bars = insets.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout())
            binding.statusBarSpace.layoutParams = binding.statusBarSpace.layoutParams
                .also { it.height = bars.top }
            binding.statusBarSpace.requestLayout()
            insets
        }
        ViewCompat.requestApplyInsets(binding.root)
        binding.backButton.setOnClickListener { finish() }
        binding.facePreview.clipToOutline = true
        binding.facePreview.outlineProvider = object : android.view.ViewOutlineProvider() {
            override fun getOutline(view: android.view.View, outline: android.graphics.Outline) {
                outline.setOval(0, 0, view.width, view.height)
            }
        }
        binding.submitButton.setOnClickListener {
            UgbTip.show(this, R.string.face_verify_submitted)
            setResult(RESULT_OK)
            finish()
        }
    }

    companion object {
        fun start(context: Context) {
            context.startActivity(Intent(context, FaceVerifyActivity::class.java))
        }
    }
}
