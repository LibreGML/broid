package ge.mo.lin.feature.mine

import android.content.Context
import android.util.AttributeSet
import android.view.Gravity
import androidx.appcompat.widget.AppCompatEditText

/**
 * 客服作曲栏：强制 LTR，并纠正部分 OEM 输入法把光标钉在 0 导致「你好」变成「好你」的问题。
 */
class CsComposerEditText @JvmOverloads constructor(
    context: Context,
    attrs: AttributeSet? = null,
    defStyleAttr: Int = androidx.appcompat.R.attr.editTextStyle,
) : AppCompatEditText(context, attrs, defStyleAttr) {

    private var lastLength = 0
    private var lastSelStart = 0
    private var fixingSelection = false

    init {
        textDirection = TEXT_DIRECTION_LTR
        textAlignment = TEXT_ALIGNMENT_VIEW_START
        layoutDirection = LAYOUT_DIRECTION_LTR
        gravity = Gravity.TOP or Gravity.START
        importantForAutofill = IMPORTANT_FOR_AUTOFILL_NO
    }

    override fun onSelectionChanged(selStart: Int, selEnd: Int) {
        val len = text?.length ?: 0
        // 文本变长且光标仍卡在 0：下一字会前插，表现为倒序。
        if (
            !fixingSelection &&
            hasFocus() &&
            len > lastLength &&
            selStart == 0 &&
            selEnd == 0 &&
            lastSelStart == 0 &&
            len > 0
        ) {
            lastLength = len
            lastSelStart = len
            fixingSelection = true
            try {
                setSelection(len)
            } finally {
                fixingSelection = false
            }
            return
        }
        lastLength = len
        lastSelStart = selStart
        super.onSelectionChanged(selStart, selEnd)
    }
}
