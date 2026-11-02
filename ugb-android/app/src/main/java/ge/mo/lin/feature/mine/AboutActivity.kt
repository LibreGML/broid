package ge.mo.lin.feature.mine

import android.os.Bundle
import android.view.LayoutInflater
import android.widget.FrameLayout
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.updateLayoutParams
import androidx.core.view.updatePadding
import ge.mo.lin.BuildConfig
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.config.ApiConfig
import ge.mo.lin.databinding.ActivityAboutBinding
import ge.mo.lin.databinding.ItemAboutGlassRowBinding
import ge.mo.lin.feature.web.WebViewActivity

/** 关于游个伴：全屏连续星空 + 精致星球 + 半透黑亚克力列表；无独立标题栏。 */
class AboutActivity : BaseActivity<ActivityAboutBinding>() {
    override val fitsSystemWindowInsets = false
    override val edgeToEdgeLightBars = false
    override fun inflateBinding(inflater: LayoutInflater) = ActivityAboutBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        // Prefer warm atlas from 我的/设置 prefetch — never bake on the UI thread.
        AboutPlanetAssets.prefetch()
        super.onCreate(savedInstanceState)
        // Light enter/exit so the cosmos+planet page does not feel like a hard cut.
        overridePendingTransition(android.R.anim.fade_in, android.R.anim.fade_out)
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { _, insets ->
            val bars = insets.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout())
            binding.backButton.updateLayoutParams<FrameLayout.LayoutParams> {
                topMargin = bars.top + (8 * resources.displayMetrics.density).toInt()
                marginStart = bars.left + (12 * resources.displayMetrics.density).toInt()
            }
            binding.scrollTopSpacer.layoutParams = binding.scrollTopSpacer.layoutParams.also {
                it.height = bars.top + (40 * resources.displayMetrics.density).toInt()
            }
            binding.aboutScroll.updatePadding(
                left = bars.left,
                right = bars.right,
                top = 0,
                bottom = bars.bottom + (18 * resources.displayMetrics.density).toInt(),
            )
            insets
        }
        ViewCompat.requestApplyInsets(binding.root)
        binding.backButton.setOnClickListener { finish() }
        binding.versionText.text = getString(R.string.about_version_fmt, BuildConfig.VERSION_NAME)
        bindProtocolRows()
    }

    private fun bindProtocolRows() {
        bindRow(
            binding.rowLiveProtocol,
            R.drawable.ic_about_live,
            R.string.settings_live_protocol,
        ) { openWeb(ApiConfig.LIVE_PROTOCOL_URL, R.string.settings_live_protocol) }
        bindRow(
            binding.rowUserProtocol,
            R.drawable.ic_about_doc,
            R.string.settings_user_protocol,
        ) { openWeb(ApiConfig.USER_AGREEMENT_URL, R.string.settings_user_protocol) }
        bindRow(
            binding.rowPrivacyPolicy,
            R.drawable.ic_about_shield,
            R.string.settings_privacy_policy,
        ) { openWeb(ApiConfig.PRIVACY_POLICY_URL, R.string.settings_privacy_policy) }
        bindRow(
            binding.rowInfoCollection,
            R.drawable.ic_about_list,
            R.string.settings_info_collection,
        ) { openWeb(ApiConfig.INFO_COLLECTION_URL, R.string.settings_info_collection) }
        bindRow(
            binding.rowSdkShare,
            R.drawable.ic_about_share,
            R.string.settings_sdk_share,
        ) { openWeb(ApiConfig.SDK_SHARE_URL, R.string.settings_sdk_share) }
    }

    private fun bindRow(
        row: ItemAboutGlassRowBinding,
        icon: Int,
        title: Int,
        onClick: () -> Unit,
    ) {
        row.rowIcon.setImageResource(icon)
        row.rowIcon.setColorFilter(0xFFB8D8FF.toInt())
        row.rowTitle.setText(title)
        row.rowTitle.setTextColor(0xFFE8F2FF.toInt())
        row.root.isLongClickable = false
        row.root.isHapticFeedbackEnabled = false
        row.root.setOnLongClickListener { true }
        row.root.setOnClickListener { onClick() }
    }

    private fun openWeb(url: String, titleRes: Int) {
        WebViewActivity.start(this, url, getString(titleRes))
    }
}
