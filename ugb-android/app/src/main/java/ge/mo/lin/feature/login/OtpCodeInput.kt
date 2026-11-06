package ge.mo.lin.feature.login

import android.content.Context
import android.graphics.Color
import android.graphics.Rect
import android.graphics.Typeface
import android.graphics.drawable.GradientDrawable
import android.text.Editable
import android.text.InputFilter
import android.text.InputType
import android.text.TextWatcher
import android.util.AttributeSet
import android.view.Gravity
import android.view.View
import android.view.ViewGroup
import android.view.inputmethod.InputMethodManager
import android.widget.FrameLayout
import android.widget.LinearLayout
import android.widget.TextView
import androidx.appcompat.widget.AppCompatEditText

/** Six real visible cells backed by one native editable value for paste, IME and autofill. */
class OtpCodeInput @JvmOverloads constructor(context: Context, attrs: AttributeSet? = null) : FrameLayout(context, attrs) {
    private val density = resources.displayMetrics.density
    /** Absorbs the verified pulse scale so cell edges are not clipped by parents. */
    private val pulsePadH = (5 * density).toInt()
    private val pulsePadV = (3 * density).toInt()
    private val editor = AppCompatEditText(context).apply {
        inputType = InputType.TYPE_CLASS_NUMBER
        filters = arrayOf(InputFilter.LengthFilter(6), android.text.method.DigitsKeyListener.getInstance("0123456789"))
        setSingleLine(true); setBackgroundColor(Color.TRANSPARENT)
        setTextColor(Color.TRANSPARENT); setHintTextColor(Color.TRANSPARENT)
        isCursorVisible = false; alpha = .01f
        imeOptions = android.view.inputmethod.EditorInfo.IME_ACTION_DONE
        if (android.os.Build.VERSION.SDK_INT >= 26) setAutofillHints("smsOTPCode")
        contentDescription = context.getString(ge.mo.lin.R.string.enter_code)
    }
    private val cells = Array(6) { TextView(context).apply {
        gravity = Gravity.CENTER; textSize = 24f; includeFontPadding = false
        setTextColor(0xFF2A3A48.toInt()); typeface = Typeface.create("sans-serif-medium", Typeface.NORMAL)
        importantForAccessibility = View.IMPORTANT_FOR_ACCESSIBILITY_NO
    } }
    private val row = LinearLayout(context).apply {
        orientation = LinearLayout.HORIZONTAL
        clipChildren = false
        clipToPadding = false
    }
    private var previous = ""
    private var verified = false
    private var generation = 0
    private var blink = true
    private val cursor = object : Runnable {
        override fun run() { blink = !blink; render(); if (isAttachedToWindow) postDelayed(this, 500) }
    }
    val text: Editable? get() = editor.text
    fun addTextChangedListener(watcher: TextWatcher) = editor.addTextChangedListener(watcher)

    init {
        setBackgroundColor(Color.TRANSPARENT)
        clipChildren = false
        clipToPadding = false
        descendantFocusability = FOCUS_AFTER_DESCENDANTS
        // Keep layout size; pad content so scaleX/Y pulse stays inside this view.
        setPadding(pulsePadH, pulsePadV, pulsePadH, pulsePadV)
        addView(editor, LayoutParams(LayoutParams.MATCH_PARENT, LayoutParams.MATCH_PARENT))
        cells.forEachIndexed { index, cell ->
            row.addView(cell, LinearLayout.LayoutParams(0, LayoutParams.MATCH_PARENT, 1f).apply {
                if (index > 0) marginStart = (7 * density).toInt()
            })
            cell.setOnClickListener {
                editor.requestFocus(); editor.setSelection(index.coerceAtMost(editor.text?.length ?: 0))
                (context.getSystemService(Context.INPUT_METHOD_SERVICE) as InputMethodManager)
                    .showSoftInput(editor, InputMethodManager.SHOW_IMPLICIT)
                blink = true; render()
            }
        }
        addView(row, LayoutParams(LayoutParams.MATCH_PARENT, LayoutParams.MATCH_PARENT))
        editor.onFocusChangeListener = OnFocusChangeListener { _, _ -> blink = true; render() }
        editor.addTextChangedListener(object : TextWatcher {
            override fun beforeTextChanged(s: CharSequence?, start: Int, count: Int, after: Int) = Unit
            override fun onTextChanged(s: CharSequence?, start: Int, before: Int, count: Int) {
                val value = s.toString(); verified = false; generation++; blink = true
                render()
                cells.forEachIndexed { i, cell ->
                    cell.animate().cancel(); cell.alpha = 1f; cell.translationY = 0f
                    if (i < value.length && previous.getOrNull(i) != value[i]) {
                        cell.alpha = 0f; cell.translationY = 8*density
                        cell.animate().alpha(1f).translationY(0f).setStartDelay(if (count > 1) i*40L else 0).setDuration(180).start()
                    }
                }
                previous = value
            }
            override fun afterTextChanged(s: Editable?) = Unit
        })
        render()
    }
    override fun onRequestFocusInDescendants(direction: Int, previouslyFocusedRect: Rect?): Boolean = editor.requestFocus(direction, previouslyFocusedRect)
    override fun setEnabled(enabled: Boolean) { super.setEnabled(enabled); editor.isEnabled = enabled; cells.forEach { it.isEnabled = enabled } }
    private fun render() {
        val value = editor.text.toString()
        val selected = value.length.coerceIn(0, 5)
        cells.forEachIndexed { i, cell ->
            val active = !verified && editor.hasFocus() && i == selected && value.length < 6
            cell.text = value.getOrNull(i)?.toString() ?: if (active && blink) "│" else ""
            cell.background = backgroundFor(active, verified)
            cell.setTextColor(
                when {
                    verified -> 0xFF208359.toInt()
                    active && i >= value.length -> 0xFF4AA3DC.toInt() // 天蓝光标
                    else -> 0xFF2A3A48.toInt()
                },
            )
        }
    }
    private fun backgroundFor(active: Boolean, success: Boolean) = GradientDrawable().apply {
        cornerRadius = 15 * density
        // 激活框：浅天蓝描边（对齐聊天「天蓝」主题）；成功态仍用绿色反馈
        setColor(
            when {
                success -> 0xFFE8F8EF.toInt()
                active -> 0xFFF0F8FD.toInt()
                else -> 0xFFF3F8FC.toInt()
            },
        )
        setStroke(
            ((if (active || success) 1.6f else 1f) * density).toInt().coerceAtLeast(1),
            when {
                success -> 0xFF2AA875.toInt()
                active -> 0xFF5BB4EB.toInt()
                else -> 0xFFD5E8F5.toInt()
            },
        )
    }
    fun showVerified(done: () -> Unit) {
        editor.isEnabled = false; verified = true; removeCallbacks(cursor); val ticket = ++generation
        allowOverflowDraw()
        cells.forEachIndexed { i, cell ->
            postDelayed({
                if (ticket == generation) {
                    cell.background = backgroundFor(false, true)
                    cell.setTextColor(0xFF208359.toInt())
                }
            }, i * 40L)
        }
        // Pulse the cell row only — outer bounds + padding absorb the scale so edges stay visible.
        postDelayed({
            if (ticket != generation) return@postDelayed
            row.animate().cancel()
            row.pivotX = row.width / 2f
            row.pivotY = row.height / 2f
            row.animate().scaleX(1.04f).scaleY(1.04f).setDuration(140).withEndAction {
                row.animate().scaleX(1f).scaleY(1f).setDuration(160).withEndAction {
                    if (ticket == generation) done()
                }.start()
            }.start()
        }, 240)
    }
    fun resetVerification() {
        generation++
        verified = false
        editor.isEnabled = true
        removeCallbacks(cursor)
        if (isAttachedToWindow) post(cursor)
        animate().cancel()
        row.animate().cancel()
        scaleX = 1f
        scaleY = 1f
        row.scaleX = 1f
        row.scaleY = 1f
        render()
    }
    private fun allowOverflowDraw() {
        clipChildren = false
        clipToPadding = false
        var p = parent
        var depth = 0
        while (p is ViewGroup && depth < 6) {
            p.clipChildren = false
            p.clipToPadding = false
            p = p.parent
            depth++
        }
    }
    override fun onAttachedToWindow() {
        super.onAttachedToWindow()
        allowOverflowDraw()
        removeCallbacks(cursor)
        post(cursor)
    }
    override fun onDetachedFromWindow() {
        removeCallbacks(cursor)
        generation++
        animate().cancel()
        row.animate().cancel()
        cells.forEach { it.animate().cancel() }
        super.onDetachedFromWindow()
    }
}
