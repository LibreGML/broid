package ge.mo.lin.common.prefs

import android.content.Context
import android.content.res.ColorStateList
import android.graphics.Color
import android.graphics.drawable.GradientDrawable
import android.graphics.drawable.LayerDrawable
import android.graphics.drawable.RippleDrawable
import android.view.View
import android.view.ViewGroup
import android.widget.ImageView
import android.widget.TextView
import androidx.core.content.ContextCompat
import androidx.core.graphics.ColorUtils
import androidx.core.graphics.drawable.DrawableCompat
import com.google.android.material.button.MaterialButton
import ge.mo.lin.R

/** 由 [ChatThemePalette] 生成对话框 / Tip / 面板控件的运行时 Drawable。 */
object ChatThemeUi {

    fun current(): ChatThemePalette = ChatThemePalette.current()

    fun density(context: Context): Float = context.resources.displayMetrics.density

    fun primaryButton(theme: ChatThemePalette = current(), density: Float): RippleDrawable {
        val shape = GradientDrawable(
            GradientDrawable.Orientation.LEFT_RIGHT,
            intArrayOf(theme.bubbleStart, theme.accent),
        ).apply { cornerRadius = 22f * density }
        return RippleDrawable(
            ColorStateList.valueOf(ColorUtils.setAlphaComponent(Color.WHITE, 0x33)),
            shape,
            null,
        )
    }

    fun softFillButton(theme: ChatThemePalette = current(), density: Float): RippleDrawable {
        // 浅而不艳：多混白，避免浓墨重彩
        val fill = ColorUtils.blendARGB(theme.accent, Color.WHITE, 0.58f)
        val shape = GradientDrawable().apply {
            setColor(fill)
            cornerRadius = 22f * density
        }
        return RippleDrawable(
            ColorStateList.valueOf(ColorUtils.setAlphaComponent(theme.accent, 0x28)),
            shape,
            null,
        )
    }

    /** 取消：固定中性浅灰底+灰描边，绝不跟强调色（避免粉/紫字）。 */
    fun softOutlineButton(theme: ChatThemePalette = current(), density: Float): RippleDrawable {
        val shape = GradientDrawable().apply {
            setColor(0xFFF4F5F7.toInt())
            cornerRadius = 22f * density
            setStroke((1.2f * density).toInt().coerceAtLeast(1), 0xFFD8DCE3.toInt())
        }
        return RippleDrawable(
            ColorStateList.valueOf(0x1A2A2140),
            shape,
            null,
        )
    }

    /** 取消按钮字色：全主题统一中性灰。 */
    val CANCEL_INK: Int = 0xFF6B7280.toInt()

    fun choiceRowBackground(theme: ChatThemePalette = current(), density: Float, selected: Boolean): GradientDrawable =
        GradientDrawable().apply {
            cornerRadius = 14f * density
            setColor(
                if (selected) ColorUtils.setAlphaComponent(theme.accent, 0x18)
                else Color.TRANSPARENT,
            )
        }

    fun pillSolidButton(theme: ChatThemePalette = current(), density: Float): GradientDrawable =
        GradientDrawable().apply {
            setColor(theme.accent)
            cornerRadius = 24f * density
        }

    fun bindCheckbox(image: ImageView, checked: Boolean, theme: ChatThemePalette = current()) {
        val density = image.resources.displayMetrics.density
        image.imageTintList = null
        if (!checked) {
            // 未选：中性灰框，禁止粉描边
            image.setImageDrawable(
                GradientDrawable().apply {
                    setColor(Color.TRANSPARENT)
                    cornerRadius = 5f * density
                    setStroke((1.5f * density).toInt().coerceAtLeast(2), 0xFFC5CAD3.toInt())
                },
            )
            return
        }
        val box = GradientDrawable().apply {
            setColor(theme.accent)
            cornerRadius = 5f * density
        }
        val check = ContextCompat.getDrawable(image.context, R.drawable.ic_check_mark_white)?.mutate()
        if (check != null) {
            // 对勾本身已是白色，切勿再整图 tint（会把勾盖成同色）
            val layer = LayerDrawable(arrayOf(box, check))
            val inset = (2.5f * density).toInt().coerceAtLeast(2)
            layer.setLayerInset(1, inset, inset, inset, inset)
            image.setImageDrawable(layer)
        } else {
            image.setImageDrawable(box)
        }
    }

    /** 消息多选圆圈：选中态主题色底 + 白色对勾，未选中中性空心圆。 */
    fun bindMessageSelectCheck(image: ImageView, selected: Boolean, theme: ChatThemePalette = current()) {
        val density = image.resources.displayMetrics.density
        image.imageTintList = null
        if (!selected) {
            image.setImageResource(R.drawable.ic_chat_select_off)
            return
        }
        val circle = GradientDrawable().apply {
            shape = GradientDrawable.OVAL
            setColor(theme.accent)
        }
        val check = ContextCompat.getDrawable(image.context, R.drawable.ic_check_mark_white)?.mutate()
        if (check != null) {
            val layer = LayerDrawable(arrayOf(circle, check))
            val inset = (3.5f * density).toInt().coerceAtLeast(3)
            layer.setLayerInset(1, inset, inset, inset, inset)
            image.setImageDrawable(layer)
        } else {
            image.setImageDrawable(circle)
        }
    }

    /** 多选操作条：圆角白卡片，贴合输入区圆角语言。 */
    fun multiSelectBarBackground(theme: ChatThemePalette = current(), density: Float): GradientDrawable =
        GradientDrawable().apply {
            setColor(Color.WHITE)
            cornerRadius = 22f * density
            setStroke(
                (1f * density).toInt().coerceAtLeast(1),
                ColorUtils.setAlphaComponent(theme.border, 0xEE),
            )
        }

    /** 取消多选：固定高对比深字 + 浅底，任意主题下可读。 */
    fun multiSelectCancelChip(density: Float): RippleDrawable {
        val shape = GradientDrawable().apply {
            setColor(0xFFF2F3F5.toInt())
            cornerRadius = 16f * density
            setStroke((1f * density).toInt().coerceAtLeast(1), 0xFFD8DCE3.toInt())
        }
        return RippleDrawable(
            ColorStateList.valueOf(0x1A1A1A1A),
            shape,
            null,
        )
    }

    val MULTI_CANCEL_INK: Int = 0xFF1C1C1E.toInt()

    fun multiSelectDeletePill(theme: ChatThemePalette = current(), density: Float): RippleDrawable {
        val shape = GradientDrawable().apply {
            setColor(theme.accent)
            cornerRadius = 16f * density
        }
        return RippleDrawable(
            ColorStateList.valueOf(ColorUtils.setAlphaComponent(Color.WHITE, 0x33)),
            shape,
            null,
        )
    }

    /** 已读双勾：跟主题 accent；未读用中性灰。stroke 矢量 tint 不稳定，改纯色 path。 */
    fun deliveryChecksDrawable(context: Context, color: Int): android.graphics.drawable.Drawable {
        val src = ContextCompat.getDrawable(context, R.drawable.ic_chat_delivered_checks_fill)
            ?: ContextCompat.getDrawable(context, R.drawable.ic_chat_delivered_checks)!!
        return src.mutate().also { DrawableCompat.setTint(it, color) }
    }

    /** 贴表情条 chip：本人反应用主题 accent 半透明，未选中保持浅底。 */
    fun reactionChipBackground(
        theme: ChatThemePalette = current(),
        reactedByMe: Boolean,
        density: Float,
    ): GradientDrawable = GradientDrawable().apply {
        cornerRadius = 14f * density
        if (reactedByMe) {
            setColor(ColorUtils.setAlphaComponent(theme.accent, 0x33))
            setStroke(
                (1f * density).toInt().coerceAtLeast(1),
                ColorUtils.setAlphaComponent(theme.accent, 0x66),
            )
        } else {
            setColor(0xE8FFFFFF.toInt())
            setStroke((1f * density).toInt().coerceAtLeast(1), 0x22000000)
        }
    }

    fun reactionPickerPanel(theme: ChatThemePalette = current(), density: Float): GradientDrawable =
        GradientDrawable().apply {
            setColor(0xFFFFFFFF.toInt())
            cornerRadius = 20f * density
            setStroke(
                (1f * density).toInt().coerceAtLeast(1),
                ColorUtils.setAlphaComponent(theme.accent, 0x28),
            )
        }

    /**
     * 输入框光标 + 选区拖拽柄跟聊天主题。
     * API 29+ 直接 tint 赋值；更低版本依赖主题 [android.R.attr.colorControlActivated]。
     */
    fun applyEditorChrome(edit: android.widget.EditText, theme: ChatThemePalette = current()) {
        edit.highlightColor = theme.editorSelection
        if (android.os.Build.VERSION.SDK_INT < 29) return
        fun tinted(resId: Int): android.graphics.drawable.Drawable {
            val src = requireNotNull(ContextCompat.getDrawable(edit.context, resId))
            return src.mutate().also { DrawableCompat.setTint(it, theme.editorIndicator) }
        }
        // 用 setter：Kotlin stub 里部分属性是只读 val
        edit.setTextCursorDrawable(tinted(R.drawable.chat_editor_cursor))
        edit.setTextSelectHandle(tinted(R.drawable.chat_editor_handle))
        edit.setTextSelectHandleLeft(tinted(R.drawable.chat_editor_handle_left))
        edit.setTextSelectHandleRight(tinted(R.drawable.chat_editor_handle_right))
    }

    /** 遍历视图树，给所有 [android.widget.EditText]（含搜索框 / TextInput）刷主题光标与拖拽柄。 */
    fun applyEditorChromeToTree(root: View?, theme: ChatThemePalette = current()) {
        when (root) {
            null -> return
            is android.widget.EditText -> applyEditorChrome(root, theme)
            is android.webkit.WebView -> return
            is ViewGroup -> {
                for (i in 0 until root.childCount) {
                    applyEditorChromeToTree(root.getChildAt(i), theme)
                }
            }
        }
    }

    fun tipCapsule(theme: ChatThemePalette = current(), density: Float): GradientDrawable =
        GradientDrawable().apply {
            setColor(ColorUtils.setAlphaComponent(theme.soft, 0xF2))
            cornerRadius = 22f * density
            setStroke(
                (1f * density).toInt().coerceAtLeast(1),
                ColorUtils.setAlphaComponent(theme.accent, 0x66),
            )
        }

    fun tipErrorCapsule(density: Float): GradientDrawable =
        GradientDrawable().apply {
            setColor(0xF2FFE8EC.toInt())
            cornerRadius = 22f * density
            setStroke((1f * density).toInt().coerceAtLeast(1), 0x66FF6B8A)
        }

    /** @deprecated 生日日历请走 [ge.mo.lin.feature.mine.UgbDatePickers]；此处仅兼容旧调用并刷浅色。 */
    fun tintMaterialDialogButtons(root: View?, theme: ChatThemePalette = current()) {
        if (root == null) return
        val soft = ge.mo.lin.feature.mine.UgbDatePickers.softAccent(theme)
        val softFill = ge.mo.lin.feature.mine.UgbDatePickers.softFill(theme)
        walk(root) { view ->
            if (view is MaterialButton) {
                val label = view.text?.toString().orEmpty()
                val iconOnly = label.isBlank() && view.icon != null
                val cancelLike = label.contains("取消") ||
                    label.equals("Cancel", ignoreCase = true) ||
                    view.id == android.R.id.button2
                val monthDropdown = label.contains("年") || label.contains("月")
                when {
                    cancelLike -> {
                        view.setTextColor(CANCEL_INK)
                        view.backgroundTintList = ColorStateList.valueOf(Color.TRANSPARENT)
                        view.rippleColor = ColorStateList.valueOf(0x1A2A2140)
                    }
                    iconOnly -> {
                        view.backgroundTintList = ColorStateList.valueOf(softFill)
                        view.iconTint = ColorStateList.valueOf(
                            ColorUtils.blendARGB(soft, Color.BLACK, 0.22f),
                        )
                        view.rippleColor = ColorStateList.valueOf(
                            ColorUtils.setAlphaComponent(soft, 0x28),
                        )
                    }
                    monthDropdown -> {
                        view.backgroundTintList = ColorStateList.valueOf(soft)
                        view.setTextColor(Color.WHITE)
                        view.iconTint = ColorStateList.valueOf(Color.WHITE)
                    }
                    else -> {
                        view.backgroundTintList = ColorStateList.valueOf(soft)
                        view.setTextColor(Color.WHITE)
                        view.rippleColor = ColorStateList.valueOf(ColorUtils.setAlphaComponent(Color.WHITE, 0x33))
                    }
                }
                return@walk
            }
            val bg = view.background
            if (bg is com.google.android.material.shape.MaterialShapeDrawable) {
                val fill = bg.fillColor?.defaultColor
                if (fill != null && looksLikeCalendarAccent(fill)) {
                    val target = if (ColorUtils.calculateLuminance(fill) > 0.75f) softFill else soft
                    bg.fillColor = ColorStateList.valueOf(target)
                    if (view is TextView && target == soft) view.setTextColor(Color.WHITE)
                }
            }
            view.backgroundTintList?.defaultColor?.let { c ->
                if (looksLikeCalendarAccent(c)) {
                    val target = if (ColorUtils.calculateLuminance(c) > 0.75f) softFill else soft
                    view.backgroundTintList = ColorStateList.valueOf(target)
                }
            }
            if (view is ImageView) {
                val parent = view.parent
                if (parent is MaterialButton) {
                    val pl = parent.text?.toString().orEmpty()
                    if (pl.contains("年") || pl.contains("月")) {
                        view.imageTintList = ColorStateList.valueOf(Color.WHITE)
                        return@walk
                    }
                }
                view.imageTintList?.defaultColor?.let { c ->
                    if (looksLikeCalendarAccent(c)) {
                        view.imageTintList = ColorStateList.valueOf(
                            ColorUtils.blendARGB(soft, Color.BLACK, 0.18f),
                        )
                    }
                }
            }
        }
    }

    /** 日历里默认蓝 / 旧粉紫品牌色，需刷成当前 ChatTheme。 */
    private fun looksLikeCalendarAccent(color: Int): Boolean {
        val hsv = FloatArray(3)
        Color.colorToHSV(color, hsv)
        val h = hsv[0]
        val s = hsv[1]
        if (s < 0.15f) return false
        // 粉～紫～品红
        if (h in 270f..360f || h in 0f..20f || h in 280f..330f) return true
        // Material 默认天蓝 / 主题 sky
        if (h in 185f..230f) return true
        return false
    }

    private fun walk(view: View, block: (View) -> Unit) {
        block(view)
        if (view is ViewGroup) {
            for (i in 0 until view.childCount) walk(view.getChildAt(i), block)
        }
    }
}
