package ge.mo.lin.feature.mine

import android.content.res.ColorStateList
import android.graphics.drawable.GradientDrawable
import android.graphics.drawable.RippleDrawable
import android.view.View
import android.widget.ImageView
import android.widget.TextView
import androidx.core.graphics.ColorUtils
import ge.mo.lin.common.prefs.ChatThemePalette
import ge.mo.lin.common.prefs.ChatThemeUi
import ge.mo.lin.databinding.ActivityChatBinding

/** 将 [ChatThemePalette] 应用到聊天页 chrome / 输入区 / 引用条（气泡由 Adapter 单独刷新）。 */
object ChatThemeApplier {

    fun apply(binding: ActivityChatBinding, palette: ChatThemePalette) {
        val density = binding.root.resources.displayMetrics.density
        binding.root.setBackgroundColor(palette.pageBg)
        // 仅当未加载自定义聊天背景图时，给 ImageView 底色；有图时透出图片
        if (binding.chatBackground.drawable == null || binding.chatBackground.visibility != View.VISIBLE) {
            binding.chatBackground.setBackgroundColor(palette.pageBg)
        }

        tintImage(binding.backButton, palette.accent)
        tintImage(binding.voiceCallButton, palette.accent)
        tintImage(binding.videoCallButton, palette.accent)
        tintImage(binding.searchButton, palette.accent)
        tintImage(binding.moreButton, palette.accent)
        tintImage(binding.scrollToBottomButton, palette.accent)

        // 多选条：圆角白卡 + 固定高对比文案 + 主题色转发/删除
        binding.multiSelectBar.background = ChatThemeUi.multiSelectBarBackground(palette, density)
        binding.multiSelectCancel.background = ChatThemeUi.multiSelectCancelChip(density)
        binding.multiSelectCancel.setTextColor(ChatThemeUi.MULTI_CANCEL_INK)
        binding.multiSelectCount.setTextColor(ChatThemeUi.MULTI_CANCEL_INK)
        binding.multiSelectForward.background = ChatThemeUi.multiSelectCancelChip(density)
        binding.multiSelectForward.setTextColor(palette.accent)
        binding.multiSelectDelete.background = ChatThemeUi.multiSelectDeletePill(palette, density)
        binding.multiSelectDelete.setTextColor(0xFFFFFFFF.toInt())

        binding.quoteAuthor.setTextColor(palette.accent)
        binding.quotePreview.setTextColor(palette.onButton)
        tintImage(binding.quoteClose, palette.accent)
        tintQuoteCard(binding.quoteCard, palette)

        for (i in 0 until binding.composerHeader.childCount) {
            (binding.composerHeader.getChildAt(i) as? TextView)?.takeIf { it.id != binding.composerCount.id }
                ?.setTextColor(palette.onButton)
        }
        binding.composerCount.setTextColor(palette.accent)
        tintImage(binding.collapseComposer, palette.accent)
        binding.collapseComposer.background =
            toolBackground(palette, density).constantState?.newDrawable()?.mutate()
                ?: toolBackground(palette, density)
        tintImage(binding.expandComposer, palette.accent)
        binding.messageInput.setTextColor(palette.ink)
        binding.messageInput.setHintTextColor(palette.hint)
        ChatThemeUi.applyEditorChrome(binding.messageInput, palette)
        binding.voiceHoldButton.setTextColor(palette.accent)
        binding.voiceHoldButton.waveColor = ColorUtils.setAlphaComponent(palette.accent, 0x40)
        binding.composerDivider.setBackgroundColor(palette.border)

        val toolBg = toolBackground(palette, density)
        listOf(
            binding.btnAudio, binding.btnImg, binding.btnEmoji, binding.btnGame, binding.btnGift,
            binding.expandComposer,
        ).forEach { btn ->
            tintImage(btn, palette.accent)
            btn.background = toolBg.constantState?.newDrawable()?.mutate() ?: toolBackground(palette, density)
        }
        binding.sendButton.background = toolBackground(palette, density)
        binding.sendButton.setTextColor(palette.accent)

        applyComposerFieldStroke(binding.compactEditor, palette, density)

        binding.emojiTabEmoji.setTextColor(palette.accent)
        binding.emojiTabSticker.setTextColor(palette.hint)
        tintImage(binding.emojiCollapse, palette.accent)
        tintImage(binding.emojiDelete, palette.accent)
    }

    fun tintQuoteCard(card: View, palette: ChatThemePalette) {
        val density = card.resources.displayMetrics.density
        card.background = GradientDrawable().apply {
            setColor(0xFFFFFFFF.toInt())
            cornerRadius = 14f * density
            setStroke((1f * density).toInt().coerceAtLeast(1), palette.border)
        }
    }

    fun toolBackground(palette: ChatThemePalette, density: Float): RippleDrawable {
        val shape = GradientDrawable().apply {
            setColor(palette.soft)
            cornerRadius = 16f * density
        }
        return RippleDrawable(ColorStateList.valueOf(palette.ripple), shape, null)
    }

    private fun applyComposerFieldStroke(field: View, palette: ChatThemePalette, density: Float) {
        val focused = GradientDrawable().apply {
            setColor(0x00FFFFFF)
            cornerRadius = 22f * density
            setStroke((1.5f * density).toInt().coerceAtLeast(2), palette.focus)
        }
        val normal = GradientDrawable().apply {
            setColor(0x00FFFFFF)
            cornerRadius = 22f * density
            setStroke((1f * density).toInt().coerceAtLeast(1), palette.border)
        }
        val states = android.graphics.drawable.StateListDrawable().apply {
            addState(intArrayOf(android.R.attr.state_focused), focused)
            addState(intArrayOf(), normal)
        }
        field.background = states
    }

    private fun tintImage(view: ImageView, color: Int) {
        view.imageTintList = ColorStateList.valueOf(color)
    }
}
