package ge.mo.lin.feature.mine

import android.content.Intent
import android.os.Bundle
import android.view.LayoutInflater
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.databinding.ActivityAccountSecurityBinding

/** 已并入账号管理；保留 Activity 以免旧入口崩溃，打开后直接跳转。 */
class AccountSecurityActivity : BaseActivity<ActivityAccountSecurityBinding>() {
    override fun inflateBinding(inflater: LayoutInflater) = ActivityAccountSecurityBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        startActivity(Intent(this, AccountManagerActivity::class.java))
        finish()
    }
}
