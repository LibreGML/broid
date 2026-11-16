package ge.mo.lin.feature.mall

import android.content.Context
import android.content.Intent
import android.os.Bundle
import android.view.LayoutInflater
import android.view.View
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.lifecycle.lifecycleScope
import androidx.recyclerview.widget.GridLayoutManager
import androidx.recyclerview.widget.LinearLayoutManager
import androidx.recyclerview.widget.RecyclerView
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.MallHubTab
import ge.mo.lin.common.network.MallShopDescriptor
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.databinding.ActivityMallHubBinding
import kotlinx.coroutines.launch

/** 周边商家中枢：Tab 完全由后端 category_tags 并集驱动，按标签过滤店铺网格。 */
class MallHubActivity : BaseActivity<ActivityMallHubBinding>() {
    override val fitsSystemWindowInsets = false

    private val api = NetworkModule.api
    private val shopAdapter = MallShopTileAdapter { ShopOpener.open(this, it) }
    private val tabAdapter = MallHubTabAdapter { tab ->
        selectedTabKey = tab.key
        renderShops()
    }

    private var allShops: List<MallShopDescriptor> = emptyList()
    private var tabs: List<MallHubTab> = emptyList()
    private var selectedTabKey: String = "__all__"

    override fun inflateBinding(inflater: LayoutInflater) = ActivityMallHubBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        ViewCompat.setOnApplyWindowInsetsListener(binding.root) { _, insets ->
            val bars = insets.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout())
            // 状态栏下留一点呼吸，保持 Display 标题不顶头
            val extraTop = (8 * resources.displayMetrics.density).toInt()
            binding.statusBarSpace.layoutParams = binding.statusBarSpace.layoutParams.also {
                it.height = bars.top + extraTop
            }
            binding.statusBarSpace.requestLayout()
            val bottomPad = (36 * resources.displayMetrics.density).toInt() + bars.bottom
            binding.contentColumn.setPadding(
                binding.contentColumn.paddingLeft,
                binding.contentColumn.paddingTop,
                binding.contentColumn.paddingRight,
                bottomPad,
            )
            insets
        }
        ViewCompat.requestApplyInsets(binding.root)

        binding.backButton.setOnClickListener { finish() }
        binding.listError.setOnClickListener { load() }
        binding.applyBanner.setOnClickListener { MallApplyActivity.start(this) }
        binding.ordersChip.setOnClickListener { MallOrdersActivity.start(this) }

        binding.tabList.layoutManager = LinearLayoutManager(this, RecyclerView.HORIZONTAL, false)
        binding.tabList.adapter = tabAdapter
        binding.tabList.isNestedScrollingEnabled = false
        binding.tabList.itemAnimator = null
        // 末项额外右间距，滑到头时最后一枚 chip 不被屏边裁半截
        binding.tabList.addItemDecoration(object : RecyclerView.ItemDecoration() {
            override fun getItemOffsets(
                outRect: android.graphics.Rect,
                view: View,
                parent: RecyclerView,
                state: RecyclerView.State,
            ) {
                val pos = parent.getChildAdapterPosition(view)
                if (pos == RecyclerView.NO_POSITION) return
                if (pos == (parent.adapter?.itemCount ?: 0) - 1) {
                    outRect.right = (12 * resources.displayMetrics.density).toInt()
                }
            }
        })
        binding.shopGrid.layoutManager = GridLayoutManager(this, 2)
        binding.shopGrid.adapter = shopAdapter
        applyMallTheme()
        load()
    }

    override fun onResume() {
        super.onResume()
        applyMallTheme()
        load()
    }

    private fun applyMallTheme() {
        val theme = MallTheme.current()
        MallTheme.pageBg(binding.root, theme)
        MallTheme.tintBack(binding.backButton, theme)
        MallTheme.navAction(binding.ordersChip, theme)
        MallTheme.badge(binding.kickerBadge, theme)
        MallTheme.inkText(binding.titleText, theme)
        MallTheme.mutedText(binding.subtitleText, theme)
        MallTheme.heroPanel(binding.applyBanner, theme)
        MallTheme.glassCta(binding.applyCta, theme)
        MallTheme.inkText(binding.sectionTitle, theme)
        MallTheme.sectionChip(binding.shopCountText, theme)
        MallTheme.mutedText(binding.listError, theme)
        tabAdapter.applyTheme(theme)
    }

    private fun load() {
        lifecycleScope.launch {
            runCatching { api.mallHub() }
                .onSuccess { resp ->
                    binding.listError.visibility = View.GONE
                    allShops = resp.data.resolvedShops()
                    tabs = resp.data.resolvedTabs()
                    if (tabs.none { it.key == selectedTabKey }) {
                        selectedTabKey = tabs.firstOrNull()?.key ?: "__all__"
                    }
                    tabAdapter.submit(tabs, selectedTabKey, MallTheme.current())
                    renderShops()
                }
                .onFailure {
                    binding.listError.visibility = View.VISIBLE
                    binding.listError.text = getString(R.string.mine_profile_retry, ApiErrorMapper.message(it))
                    binding.shopGrid.visibility = View.GONE
                    binding.shopCountText.text = ""
                    tabAdapter.submit(emptyList(), selectedTabKey, MallTheme.current())
                }
        }
    }

    private fun renderShops() {
        val filtered = if (selectedTabKey == "__all__") {
            allShops
        } else {
            allShops.filter { shop -> shop.categoryTags.any { it == selectedTabKey } }
        }
        shopAdapter.submit(filtered)
        binding.shopCountText.text = getString(R.string.mall_shop_count_fmt, filtered.size)
        if (filtered.isEmpty()) {
            binding.shopGrid.visibility = View.GONE
            binding.listError.visibility = View.VISIBLE
            binding.listError.text = getString(R.string.mall_hub_empty)
        } else {
            binding.shopGrid.visibility = View.VISIBLE
            binding.listError.visibility = View.GONE
        }
    }

    companion object {
        fun start(context: Context) {
            context.startActivity(Intent(context, MallHubActivity::class.java))
        }
    }
}
