package ge.mo.lin.feature.trend

import android.content.Intent
import android.os.Bundle
import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import android.widget.ImageView
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.lifecycle.lifecycleScope
import androidx.recyclerview.widget.RecyclerView
import ge.mo.lin.R
import ge.mo.lin.common.base.BaseActivity
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.databinding.ActivitySelectTextTemplateBinding
import ge.mo.lin.feature.web.WebViewActivity
import kotlinx.coroutines.launch

/** 选择配图（page028）：预览卡 + 横向模板条 + 下一步进发布；VIP 模板需会员解锁。 */
class SelectTextTemplateActivity : BaseActivity<ActivitySelectTextTemplateBinding>() {
    private val contentText: String by lazy { intent.getStringExtra(EXTRA_TEXT).orEmpty() }
    private var selected = 0
    private var vipActive = false
    private val templates = listOf(
        TextTpl(R.drawable.bg_text_tpl_1, vip = false, lightText = false),
        TextTpl(R.drawable.bg_text_tpl_2, vip = true, lightText = true),
        TextTpl(R.drawable.bg_text_tpl_3, vip = true, lightText = true),
        TextTpl(R.drawable.bg_text_tpl_4, vip = false, lightText = false),
        TextTpl(R.drawable.bg_text_tpl_5, vip = false, lightText = false),
    )

    override fun inflateBinding(inflater: LayoutInflater) = ActivitySelectTextTemplateBinding.inflate(inflater)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        if (contentText.isBlank()) {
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

        binding.backButton.setOnClickListener { finish() }
        binding.previewText.text = contentText
        binding.templateList.adapter = TemplateAdapter(templates, selected) { index, tpl ->
            if (tpl.vip && !vipActive) {
                UgbTip.show(this, "会员专属模板，开通后可用")
                openVip()
                return@TemplateAdapter
            }
            selected = index
            renderPreview()
            (binding.templateList.adapter as? TemplateAdapter)?.select(index)
        }
        renderPreview()
        binding.nextButton.setOnClickListener {
            val tpl = templates[selected]
            if (tpl.vip && !vipActive) {
                UgbTip.show(this, "请先开通会员使用该模板")
                openVip()
                return@setOnClickListener
            }
            startActivity(
                Intent(this, TrendPostActivity::class.java)
                    .putExtra(TrendPostActivity.EXTRA_TEXT, contentText)
                    .putExtra(EXTRA_TEMPLATE_INDEX, selected),
            )
            finish()
        }
        refreshVip()
    }

    override fun onResume() {
        super.onResume()
        refreshVip()
    }

    private fun refreshVip() {
        lifecycleScope.launch {
            vipActive = runCatching { NetworkModule.api.vipStatus().data.active }.getOrDefault(false)
            renderPreview()
        }
    }

    private fun openVip() {
        WebViewActivity.start(
            this,
            "file:///android_asset/h5/vip.html",
            getString(R.string.vip_member_title),
        )
    }

    private fun renderPreview() {
        val tpl = templates[selected]
        binding.previewBg.setImageResource(tpl.bgRes)
        binding.previewText.setTextColor(if (tpl.lightText) 0xFFFFFFFF.toInt() else 0xFF181818.toInt())
        binding.previewVip.visibility = if (tpl.vip && !vipActive) View.VISIBLE else View.GONE
    }

    private class TemplateAdapter(
        private val items: List<TextTpl>,
        private var selected: Int,
        private val onClick: (Int, TextTpl) -> Unit,
    ) : RecyclerView.Adapter<TemplateAdapter.Holder>() {
        class Holder(view: View) : RecyclerView.ViewHolder(view) {
            val thumb: ImageView = view.findViewById(R.id.thumbImage)
            val vip: ImageView = view.findViewById(R.id.vipBadge)
            val check: ImageView = view.findViewById(R.id.selectedCheck)
        }

        override fun onCreateViewHolder(parent: ViewGroup, viewType: Int): Holder {
            val view = LayoutInflater.from(parent.context).inflate(R.layout.item_text_template, parent, false)
            val holder = Holder(view)
            holder.thumb.clipToOutline = true
            holder.thumb.outlineProvider = object : android.view.ViewOutlineProvider() {
                override fun getOutline(view: View, outline: android.graphics.Outline) {
                    outline.setRoundRect(0, 0, view.width, view.height, 12f * view.resources.displayMetrics.density)
                }
            }
            holder.itemView.setOnClickListener {
                val currentPosition = holder.bindingAdapterPosition
                if (currentPosition == RecyclerView.NO_POSITION) return@setOnClickListener
                val currentItem = items.getOrNull(currentPosition) ?: return@setOnClickListener
                onClick(currentPosition, currentItem)
            }
            return holder
        }

        override fun getItemCount(): Int = items.size

        override fun onBindViewHolder(holder: Holder, position: Int) {
            val item = items[position]
            holder.thumb.setImageResource(item.bgRes)
            holder.vip.visibility = if (item.vip) View.VISIBLE else View.GONE
            holder.check.visibility = if (position == selected) View.VISIBLE else View.GONE
        }

        fun select(index: Int) {
            val old = selected
            selected = index
            notifyItemChanged(old)
            notifyItemChanged(index)
        }
    }

    private data class TextTpl(val bgRes: Int, val vip: Boolean, val lightText: Boolean)

    companion object {
        const val EXTRA_TEXT = "text"
        const val EXTRA_TEMPLATE_INDEX = "template_index"
    }
}
