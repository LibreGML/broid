package ge.mo.lin.feature.login

import android.view.LayoutInflater
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.databinding.ActivityLoginResourceProbeBinding

/**
 * M0 resource-pipeline proof. M2 replaces this with the full login flow after its smali evidence pass.
 */
class LoginResourceProbeActivity : BaseActivity<ActivityLoginResourceProbeBinding>() {
    override fun inflateBinding(inflater: LayoutInflater): ActivityLoginResourceProbeBinding = ActivityLoginResourceProbeBinding.inflate(inflater)
}
