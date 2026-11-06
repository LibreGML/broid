package ge.mo.lin.ui.common

import android.app.Dialog
import android.content.Context
import android.content.res.Configuration
import android.graphics.Color
import android.graphics.drawable.GradientDrawable
import android.view.Gravity
import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import android.view.Window
import android.view.WindowManager
import android.widget.EditText
import android.widget.FrameLayout
import android.widget.ImageView
import android.widget.LinearLayout
import android.widget.ScrollView
import android.widget.TextView
import androidx.annotation.DrawableRes
import androidx.annotation.StringRes
import androidx.core.graphics.ColorUtils
import androidx.core.graphics.drawable.toDrawable
import androidx.core.view.isVisible
import androidx.core.view.updatePadding
import ge.mo.lin.R
import ge.mo.lin.common.prefs.ChatThemePalette
import ge.mo.lin.common.prefs.ChatThemeUi
import kotlin.math.min

/**
 * App-wide modern rounded dialog that replaces Material/system AlertDialog.
 * Pink-teal theme, soft card, pill buttons.
 */
class UgbDialog private constructor(
    private val dialog: Dialog,
    private val titleView: TextView,
    private val messageScroll: ScrollView,
    private val messageView: TextView,
    private val customSlot: FrameLayout,
    private val inputView: EditText,
    private val choicesContainer: LinearLayout,
    private val neutralBtn: TextView,
    private val negativeBtn: TextView,
    private val positiveBtn: TextView,
) {
    fun show(): UgbDialog {
        dialog.show()
        return this
    }

    fun dismiss() {
        dialog.dismiss()
    }

    fun isShowing(): Boolean = dialog.isShowing

    fun getInputText(): String = inputView.text?.toString().orEmpty()

    /** Expose platform Dialog for DialogFragment / legacy adapters. */
    fun asDialog(): Dialog = dialog

    class Builder(private val context: Context) {
        private var title: CharSequence? = null
        private var message: CharSequence? = null
        private var customView: View? = null
        private var inputHint: CharSequence? = null
        private var inputValue: CharSequence? = null
        private var inputType: Int? = null
        private var showInput = false
        private var items: Array<out CharSequence>? = null
        private var itemClick: ((which: Int) -> Unit)? = null
        private var multiItems: Array<out CharSequence>? = null
        private var multiChecked: BooleanArray? = null
        private var multiListener: ((which: Int, isChecked: Boolean) -> Unit)? = null
        private var positiveText: CharSequence? = null
        private var positiveClick: ((UgbDialog) -> Unit)? = null
        private var negativeText: CharSequence? = null
        private var negativeClick: ((UgbDialog) -> Unit)? = null
        private var neutralText: CharSequence? = null
        private var neutralClick: ((UgbDialog) -> Unit)? = null
        private var cancelable = true
        private var dismissOnPositive = true
        private var dismissOnNegative = true
        private var dismissOnNeutral = true
        private var messageMaxHeightDp = 280
        @DrawableRes private var positiveBackgroundRes: Int = R.drawable.bg_ugb_dialog_btn_primary
        private var positiveTextColor: Int? = null
        @DrawableRes private var negativeBackgroundRes: Int = R.drawable.bg_ugb_dialog_btn_secondary
        private var negativeTextColor: Int? = null

        fun setTitle(text: CharSequence?) = apply { title = text }
        fun setTitle(@StringRes resId: Int) = apply { title = context.getString(resId) }
        fun setMessage(text: CharSequence?) = apply { message = text }
        fun setMessage(@StringRes resId: Int) = apply { message = context.getString(resId) }
        fun setView(view: View?) = apply { customView = view }
        fun setCancelable(value: Boolean) = apply { cancelable = value }
        fun setMessageMaxHeightDp(dp: Int) = apply { messageMaxHeightDp = dp }

        fun setInput(
            hint: CharSequence? = null,
            value: CharSequence? = null,
            inputType: Int? = null,
        ) = apply {
            showInput = true
            inputHint = hint
            inputValue = value
            this.inputType = inputType
        }

        fun setItems(items: Array<out CharSequence>, onClick: (which: Int) -> Unit) = apply {
            this.items = items
            this.itemClick = onClick
        }

        fun setMultiChoiceItems(
            items: Array<out CharSequence>,
            checked: BooleanArray,
            listener: (which: Int, isChecked: Boolean) -> Unit,
        ) = apply {
            multiItems = items
            multiChecked = checked
            multiListener = listener
        }

        fun setPositiveButton(text: CharSequence, onClick: ((UgbDialog) -> Unit)? = null) = apply {
            positiveText = text
            positiveClick = onClick
        }

        fun setPositiveButton(@StringRes resId: Int, onClick: ((UgbDialog) -> Unit)? = null) = apply {
            positiveText = context.getString(resId)
            positiveClick = onClick
        }

        fun setNegativeButton(text: CharSequence, onClick: ((UgbDialog) -> Unit)? = null) = apply {
            negativeText = text
            negativeClick = onClick
        }

        fun setNegativeButton(@StringRes resId: Int, onClick: ((UgbDialog) -> Unit)? = null) = apply {
            negativeText = context.getString(resId)
            negativeClick = onClick
        }

        fun setNeutralButton(text: CharSequence, onClick: ((UgbDialog) -> Unit)? = null) = apply {
            neutralText = text
            neutralClick = onClick
        }

        fun setNeutralButton(@StringRes resId: Int, onClick: ((UgbDialog) -> Unit)? = null) = apply {
            neutralText = context.getString(resId)
            neutralClick = onClick
        }

        fun setDismissOnButton(
            positive: Boolean = true,
            negative: Boolean = true,
            neutral: Boolean = true,
        ) = apply {
            dismissOnPositive = positive
            dismissOnNegative = negative
            dismissOnNeutral = neutral
        }

        /** 确定按钮样式；资料编辑等场景可用浅色实心（色值由聊天主题决定）。 */
        fun setPositiveButtonStyle(
            @DrawableRes backgroundRes: Int,
            textColor: Int? = Color.WHITE,
        ) = apply {
            positiveBackgroundRes = backgroundRes
            positiveTextColor = textColor
        }

        fun setNegativeButtonStyle(
            @DrawableRes backgroundRes: Int,
            textColor: Int? = null,
        ) = apply {
            negativeBackgroundRes = backgroundRes
            negativeTextColor = textColor
        }

        /** 确定：主题浅色实心（跟随 ChatTheme）。 */
        fun useSoftPinkPositive() = apply {
            positiveBackgroundRes = R.drawable.bg_ugb_dialog_btn_primary_soft
            positiveTextColor = null // create 时用 theme.onButton
        }

        /** 取消：浅底描边 + 中性字色（禁止粉色字）。 */
        fun useSoftPinkNegative() = apply {
            negativeBackgroundRes = R.drawable.bg_ugb_dialog_btn_soft_outline
            negativeTextColor = null // create 时用中性 ink/hint
        }

        /** 确定浅色实心；取消主题描边。 */
        fun useSoftPinkButtons() = useSoftPinkPositive().useSoftPinkNegative()

        /** 明确跟随聊天主题的软按钮（与 useSoftPink* 等价，语义更准）。 */
        fun useThemeSoftButtons() = useSoftPinkButtons()
        fun useThemeSoftNegative() = useSoftPinkNegative()

        fun create(): UgbDialog {
            val dialog = Dialog(context, R.style.Theme_Ugb_Dialog)
            dialog.requestWindowFeature(Window.FEATURE_NO_TITLE)
            dialog.setCancelable(cancelable)
            dialog.setCanceledOnTouchOutside(cancelable)

            val root = LayoutInflater.from(context).inflate(R.layout.dialog_ugb, null, false)
            val titleView = root.findViewById<TextView>(R.id.dialogTitle)
            val messageScroll = root.findViewById<ScrollView>(R.id.dialogMessageScroll)
            val messageView = root.findViewById<TextView>(R.id.dialogMessage)
            val customSlot = root.findViewById<FrameLayout>(R.id.dialogCustomSlot)
            val inputView = root.findViewById<EditText>(R.id.dialogInput)
            val choicesContainer = root.findViewById<LinearLayout>(R.id.dialogChoices)
            val neutralBtn = root.findViewById<TextView>(R.id.dialogNeutral)
            val negativeBtn = root.findViewById<TextView>(R.id.dialogNegative)
            val positiveBtn = root.findViewById<TextView>(R.id.dialogPositive)
            val dialogCard = root.findViewById<View>(R.id.dialogCard)

            if (!title.isNullOrBlank()) {
                titleView.text = title
                titleView.isVisible = true
            }

            if (!message.isNullOrBlank()) {
                messageView.text = message
                messageScroll.isVisible = true
                val maxPx = (messageMaxHeightDp * context.resources.displayMetrics.density).toInt()
                messageScroll.post {
                    if (messageScroll.height > maxPx) {
                        messageScroll.layoutParams = messageScroll.layoutParams.apply {
                            height = maxPx
                        }
                        messageScroll.requestLayout()
                    }
                }
            }

            customView?.let { view ->
                (view.parent as? ViewGroup)?.removeView(view)
                customSlot.removeAllViews()
                customSlot.addView(
                    view,
                    FrameLayout.LayoutParams(
                        ViewGroup.LayoutParams.MATCH_PARENT,
                        ViewGroup.LayoutParams.WRAP_CONTENT,
                    ),
                )
                customSlot.isVisible = true
            }

            val theme = ChatThemePalette.current()
            val density = ChatThemeUi.density(context)
            dialogCard.background = GradientDrawable().apply {
                setColor(0xFFFFFFF8.toInt())
                cornerRadius = 28f * density
                setStroke(
                    (1f * density).toInt().coerceAtLeast(1),
                    ColorUtils.setAlphaComponent(theme.border, 0xAA),
                )
            }
            dialogCard.elevation = 0f
            titleView.setTextColor(theme.ink)
            messageView.setTextColor(ColorUtils.setAlphaComponent(theme.ink, 0xBF))
            if (showInput) {
                inputView.isVisible = true
                inputView.hint = inputHint
                if (!inputValue.isNullOrEmpty()) {
                    inputView.setText(inputValue)
                    inputView.setSelection(inputView.text?.length ?: 0)
                }
                inputType?.let { inputView.inputType = it }
                inputView.highlightColor = theme.editorSelection
                inputView.setHintTextColor(theme.hint)
                inputView.setTextColor(theme.ink)
                // 输入框浅底+主题描边，禁止残留粉色
                inputView.background = GradientDrawable().apply {
                    setColor(ColorUtils.blendARGB(theme.soft, Color.WHITE, 0.55f))
                    cornerRadius = 14f * density
                    setStroke((1.2f * density).toInt().coerceAtLeast(1), theme.border)
                }
            }

            val singleItems = items
            val onItem = itemClick
            if (singleItems != null && onItem != null) {
                choicesContainer.isVisible = true
                choicesContainer.removeAllViews()
                singleItems.forEachIndexed { index, label ->
                    val row = LayoutInflater.from(context)
                        .inflate(R.layout.item_ugb_dialog_choice, choicesContainer, false)
                    val text = row.findViewById<TextView>(R.id.choiceLabel)
                    text.text = label
                    text.setTextColor(theme.ink)
                    row.background = ChatThemeUi.choiceRowBackground(theme, density, selected = false)
                    row.setOnClickListener {
                        dialog.dismiss()
                        onItem(index)
                    }
                    choicesContainer.addView(row)
                }
            }

            val multi = multiItems
            val checked = multiChecked
            val multiCb = multiListener
            if (multi != null && checked != null && multiCb != null) {
                choicesContainer.isVisible = true
                choicesContainer.removeAllViews()
                multi.forEachIndexed { index, label ->
                    val row = LayoutInflater.from(context)
                        .inflate(R.layout.item_ugb_dialog_choice, choicesContainer, false)
                    val check = row.findViewById<ImageView>(R.id.choiceCheck)
                    val text = row.findViewById<TextView>(R.id.choiceLabel)
                    check.isVisible = true
                    text.setTextColor(theme.ink)
                    fun bindCheck(on: Boolean) {
                        ChatThemeUi.bindCheckbox(check, on, theme)
                        row.background = ChatThemeUi.choiceRowBackground(theme, density, selected = on)
                    }
                    bindCheck(checked.getOrElse(index) { false })
                    text.text = label
                    row.setOnClickListener {
                        val next = !(index < checked.size && checked[index])
                        if (index < checked.size) checked[index] = next
                        bindCheck(next)
                        multiCb(index, next)
                    }
                    choicesContainer.addView(row)
                }
            }

            val hasNegative = !negativeText.isNullOrBlank()
            val hasPositive = !positiveText.isNullOrBlank()
            val dualPrimary = hasNegative && hasPositive
            val cancelInk = negativeTextColor ?: ChatThemeUi.CANCEL_INK

            if (hasPositive) {
                when (positiveBackgroundRes) {
                    R.drawable.bg_ugb_dialog_btn_primary -> {
                        positiveBtn.background = ChatThemeUi.primaryButton(theme, density)
                        positiveBtn.setTextColor(positiveTextColor ?: Color.WHITE)
                    }
                    R.drawable.bg_ugb_dialog_btn_primary_soft -> {
                        positiveBtn.background = ChatThemeUi.softFillButton(theme, density)
                        positiveBtn.setTextColor(positiveTextColor ?: theme.onButton)
                    }
                    else -> {
                        positiveBtn.setBackgroundResource(positiveBackgroundRes)
                        positiveTextColor?.let { positiveBtn.setTextColor(it) }
                    }
                }
            }
            if (hasNegative) {
                when (negativeBackgroundRes) {
                    R.drawable.bg_ugb_dialog_btn_soft_outline,
                    R.drawable.bg_ugb_dialog_btn_secondary,
                    -> {
                        negativeBtn.background = ChatThemeUi.softOutlineButton(theme, density)
                        negativeBtn.setTextColor(cancelInk)
                    }
                    else -> {
                        negativeBtn.setBackgroundResource(negativeBackgroundRes)
                        negativeBtn.setTextColor(cancelInk)
                    }
                }
            }

            if (hasPositive && !hasNegative && neutralText.isNullOrBlank()) {
                positiveBtn.layoutParams = (positiveBtn.layoutParams as LinearLayout.LayoutParams).apply {
                    width = 0
                    weight = 1f
                }
            }

            if (!hasPositive && !hasNegative && neutralText.isNullOrBlank() && singleItems != null) {
                root.findViewById<View>(R.id.dialogButtons).isVisible = false
            }

            // 横屏禁止拉满宽：认输等确认框压到约 240dp，避免宽屏「一条长条」
            val landscape = context.resources.configuration.orientation ==
                Configuration.ORIENTATION_LANDSCAPE
            val dens = context.resources.displayMetrics.density
            val sidePad = ((if (landscape) 16f else 28f) * dens).toInt()
            root.updatePadding(left = sidePad, right = sidePad)
            val dialogWidth = preferredWidthPx(context)

            dialog.setContentView(root)
            dialog.window?.apply {
                setBackgroundDrawable(Color.TRANSPARENT.toDrawable())
                setLayout(dialogWidth, WindowManager.LayoutParams.WRAP_CONTENT)
                setGravity(Gravity.CENTER)
                attributes = attributes.apply {
                    dimAmount = 0.45f
                }
            }

            val ugb = UgbDialog(
                dialog = dialog,
                titleView = titleView,
                messageScroll = messageScroll,
                messageView = messageView,
                customSlot = customSlot,
                inputView = inputView,
                choicesContainer = choicesContainer,
                neutralBtn = neutralBtn,
                negativeBtn = negativeBtn,
                positiveBtn = positiveBtn,
            )

            fun wireButton(
                btn: TextView,
                text: CharSequence?,
                onClick: ((UgbDialog) -> Unit)?,
                dismissOnClick: Boolean,
                stretch: Boolean,
            ) {
                if (text.isNullOrBlank()) {
                    btn.isVisible = false
                    return
                }
                btn.isVisible = true
                btn.text = text
                if (!stretch) {
                    btn.layoutParams = (btn.layoutParams as LinearLayout.LayoutParams).apply {
                        width = ViewGroup.LayoutParams.WRAP_CONTENT
                        weight = 0f
                    }
                }
                btn.setOnClickListener {
                    if (dismissOnClick) dialog.dismiss()
                    onClick?.invoke(ugb)
                }
            }

            // 仅取消：铺满底栏，避免窄高胶囊；双按钮：均分；仅确定：铺满。
            val stretchNegative = dualPrimary || (hasNegative && !hasPositive)
            if (hasNegative && !hasPositive) {
                negativeBtn.layoutParams = (negativeBtn.layoutParams as LinearLayout.LayoutParams).apply {
                    marginEnd = 0
                    width = 0
                    weight = 1f
                }
            }
            wireButton(neutralBtn, neutralText, neutralClick, dismissOnNeutral, stretch = false)
            wireButton(negativeBtn, negativeText, negativeClick, dismissOnNegative, stretch = stretchNegative)
            wireButton(
                positiveBtn,
                positiveText,
                positiveClick,
                dismissOnPositive,
                stretch = dualPrimary || !hasNegative,
            )

            return ugb
        }

        fun show(): UgbDialog = create().also { it.show() }
    }

    companion object {
        fun builder(context: Context): Builder = Builder(context)

        /** 竖屏约 340dp；横屏压到约 240dp，避免宽屏确认框拉成通栏长条。 */
        fun preferredWidthPx(context: Context): Int {
            val dm = context.resources.displayMetrics
            val landscape = context.resources.configuration.orientation ==
                Configuration.ORIENTATION_LANDSCAPE
            val maxDp = if (landscape) 240f else 340f
            val floorDp = if (landscape) 200f else 260f
            val sidePadDp = if (landscape) 16f else 28f
            val avail = dm.widthPixels - (2f * sidePadDp * dm.density).toInt()
            val maxPx = (maxDp * dm.density).toInt()
            return min(avail, maxPx).coerceAtLeast((floorDp * dm.density).toInt())
        }

        fun alert(
            context: Context,
            title: CharSequence? = null,
            message: CharSequence,
            positiveText: CharSequence = "知道了",
            onPositive: ((UgbDialog) -> Unit)? = null,
        ): UgbDialog = Builder(context)
            .setTitle(title)
            .setMessage(message)
            .setPositiveButton(positiveText, onPositive)
            .show()

        fun confirm(
            context: Context,
            title: CharSequence? = null,
            message: CharSequence,
            positiveText: CharSequence = "确定",
            negativeText: CharSequence = "取消",
            onPositive: ((UgbDialog) -> Unit)? = null,
            onNegative: ((UgbDialog) -> Unit)? = null,
        ): UgbDialog = Builder(context)
            .setTitle(title)
            .setMessage(message)
            .setNegativeButton(negativeText, onNegative)
            .setPositiveButton(positiveText, onPositive)
            .show()
    }
}
