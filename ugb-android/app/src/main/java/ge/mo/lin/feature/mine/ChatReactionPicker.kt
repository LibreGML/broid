package ge.mo.lin.feature.mine

import android.app.Dialog
import android.content.Context
import android.content.res.ColorStateList
import android.graphics.Color
import android.graphics.drawable.GradientDrawable
import android.graphics.drawable.RippleDrawable
import android.view.Gravity
import android.view.MotionEvent
import android.view.View
import android.view.ViewGroup
import android.view.WindowManager
import android.widget.FrameLayout
import android.widget.GridLayout
import android.widget.LinearLayout
import android.widget.TextView
import androidx.core.widget.NestedScrollView
import com.google.android.material.bottomsheet.BottomSheetBehavior
import com.google.android.material.bottomsheet.BottomSheetDialog
import ge.mo.lin.R
import ge.mo.lin.common.prefs.ChatThemePalette
import ge.mo.lin.common.prefs.ChatThemeUi

/**
 * 贴表情快捷面板（MD3）：无标题栏，固定三行六列，末格「…」打开更多 emoji。
 */
class ChatReactionPicker(
    private val context: Context,
    private val onPick: (String) -> Unit,
) {
    companion object {
        val QUICK: List<String> = listOf(
            "👍", "❤️", "😂", "😮", "😢", "🙏",
            "😍", "🔥", "👏", "🎉", "💯", "🌹",
            "🤝", "💪", "✨", "👀", "🤔",
        )
        val MORE: List<String> = listOf(
            "😀", "😃", "😄", "😁", "😆", "😅", "🤣", "😂",
            "🙂", "😉", "😊", "😇", "🥰", "😍", "🤩", "😘",
            "😗", "😚", "😙", "🥲", "😋", "😛", "😜", "🤪",
            "😝", "🤑", "🤗", "🤭", "🤫", "🤔", "🤐", "🤨",
            "😐", "😑", "😶", "😏", "😒", "🙄", "😬", "😮‍💨",
            "😌", "😔", "😪", "🤤", "😴", "😷", "🤒", "🤕",
            "🤢", "🤮", "🤧", "🥵", "🥶", "🥴", "😵", "🤯",
            "🤠", "🥳", "🥸", "😎", "🤓", "🧐", "😕", "😟",
            "🙁", "☹️", "😮", "😯", "😲", "😳", "🥺", "😦",
            "😧", "😨", "😰", "😥", "😢", "😭", "😱", "😖",
            "😣", "😞", "😓", "😩", "😫", "🥱", "😤", "😡",
            "😠", "🤬", "😈", "👿", "💀", "☠️", "💩", "🤡",
            "👻", "👽", "👾", "🤖", "😺", "😸", "😹", "😻",
            "👋", "🤚", "🖐️", "✋", "🖖", "👌", "🤌", "🤏",
            "✌️", "🤞", "🤟", "🤘", "🤙", "👈", "👉", "👆",
            "👇", "☝️", "👍", "👎", "✊", "👊", "🤛", "🤜",
            "👏", "🙌", "👐", "🤲", "🤝", "🙏", "💪", "🦾",
            "❤️", "🧡", "💛", "💚", "💙", "💜", "🖤", "🤍",
            "🤎", "💔", "❣️", "💕", "💞", "💓", "💗", "💖",
            "💘", "💝", "💟", "💋", "💯", "💢", "💥", "💫",
            "💦", "💨", "💣", "💬", "💭", "💤", "🌹", "🥀",
            "🌺", "🌻", "🌼", "🌷", "🌱", "🌲", "🌳", "🌴",
            "🌵", "🌶️", "🍄", "🌰", "🐶", "🐱", "🐭", "🐹",
            "🐰", "🦊", "🐻", "🐼", "🐨", "🐯", "🦁", "🐮",
            "🐷", "🐸", "🐵", "🙈", "🙉", "🙊", "🦄", "🐝",
            "🦋", "🐌", "🐞", "🐜", "🍎", "🍊", "🍋", "🍌",
            "🍉", "🍇", "🍓", "🫐", "🍒", "🍑", "🥭", "🍍",
            "🥥", "🥝", "🍅", "🍆", "⚽", "🏀", "🏈", "⚾",
            "🎾", "🏐", "🏉", "🥏", "🎱", "🏓", "🏸", "🏒",
            "🏑", "🥍", "🏏", "🪃", "🎮", "🕹️", "🎲", "🧩",
            "♟️", "🎯", "🎳", "🎰", "🚗", "🚕", "🚙", "🚌",
            "🚎", "🏎️", "🚓", "🚑", "✈️", "🚀", "🛸", "🚁",
            "🛶", "⛵", "🚢", "⚓", "⭐", "🌟", "✨", "⚡",
            "🔥", "💧", "🌈", "☀️", "🌙", "☁️", "⛅", "🌧️",
            "❄️", "☃️", "💨",
        ).distinct()
    }

    private val density = context.resources.displayMetrics.density
    private fun dp(v: Int) = (v * density).toInt()
    private val theme get() = ChatThemePalette.current()

    fun showNear(anchor: View) {
        val dialog = Dialog(context, R.style.Theme_Ugb_FocusContextMenu)
        val root = LinearLayout(context).apply {
            orientation = LinearLayout.VERTICAL
            background = ChatThemeUi.reactionPickerPanel(theme, density)
            setPadding(dp(10), dp(10), dp(10), dp(10))
            elevation = dp(10).toFloat()
        }
        val cols = 6
        val cellW = dp(44)
        val cellH = dp(44)
        val grid = GridLayout(context).apply {
            columnCount = cols
            rowCount = 3
        }
        QUICK.forEach { emoji ->
            grid.addView(emojiCell(emoji, cellW, cellH) {
                dialog.dismiss()
                onPick(emoji)
            })
        }
        grid.addView(moreCell(cellW, cellH) {
            dialog.dismiss()
            showMoreSheet()
        })
        root.addView(grid)
        dialog.setContentView(root)
        dialog.window?.apply {
            setBackgroundDrawableResource(android.R.color.transparent)
            clearFlags(WindowManager.LayoutParams.FLAG_DIM_BEHIND)
            setDimAmount(0.18f)
            addFlags(WindowManager.LayoutParams.FLAG_DIM_BEHIND)
        }
        dialog.show()
        dialog.window?.let { win ->
            val loc = IntArray(2)
            anchor.getLocationOnScreen(loc)
            val params = win.attributes
            params.width = WindowManager.LayoutParams.WRAP_CONTENT
            params.height = WindowManager.LayoutParams.WRAP_CONTENT
            params.gravity = Gravity.TOP or Gravity.START
            val panelW = cellW * cols + dp(20)
            val x = (loc[0] + anchor.width / 2 - panelW / 2)
                .coerceIn(dp(12), context.resources.displayMetrics.widthPixels - panelW - dp(12))
            val y = (loc[1] - cellH * 3 - dp(36)).coerceAtLeast(dp(48))
            params.x = x
            params.y = y
            win.attributes = params
        }
    }

    private fun showMoreSheet() {
        val sheet = BottomSheetDialog(context, R.style.Theme_Ugb_BottomSheet)
        val pad = dp(16)
        val container = LinearLayout(context).apply {
            orientation = LinearLayout.VERTICAL
            background = context.getDrawable(R.drawable.bg_emoji_sheet_surface)
            setPadding(0, 0, 0, dp(20))
        }
        // 加大拖拽柄热区；仅此处下拉可收起（列表滚动不关面板）
        val handleHit = FrameLayout(context).apply {
            layoutParams = LinearLayout.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT,
                dp(28),
            )
            isClickable = true
            contentDescription = context.getString(android.R.string.cancel)
        }
        val handle = View(context).apply {
            background = context.getDrawable(R.drawable.bg_sheet_drag_handle)
            layoutParams = FrameLayout.LayoutParams(dp(40), dp(4)).apply {
                gravity = Gravity.CENTER
            }
        }
        handleHit.addView(handle)
        container.addView(handleHit)
        val scroll = NestedScrollView(context).apply {
            setBackgroundColor(Color.TRANSPARENT)
            setPadding(pad, 0, pad, pad)
            isVerticalScrollBarEnabled = false
            isHorizontalScrollBarEnabled = false
            overScrollMode = View.OVER_SCROLL_NEVER
            isNestedScrollingEnabled = true
            clipToPadding = false
            layoutParams = LinearLayout.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT,
                (context.resources.displayMetrics.heightPixels * 0.55f).toInt(),
            )
        }
        val cols = 8
        val cell = ((context.resources.displayMetrics.widthPixels - pad * 2) / cols)
        val grid = GridLayout(context).apply { columnCount = cols }
        MORE.forEach { emoji ->
            grid.addView(emojiCell(emoji, cell, cell) {
                sheet.dismiss()
                onPick(emoji)
            })
        }
        scroll.addView(grid)
        container.addView(scroll)
        sheet.setContentView(container)
        sheet.setCanceledOnTouchOutside(true)
        sheet.setCancelable(true)
        // 禁止整页拖拽关 Sheet：滑列表只滚内容；点蒙层 / 拖柄才收起
        sheet.behavior.apply {
            skipCollapsed = true
            isFitToContents = true
            isDraggable = false
            isHideable = true
            state = BottomSheetBehavior.STATE_EXPANDED
        }
        bindHandleDismiss(handleHit, sheet)
        sheet.show()
        sheet.findViewById<View>(com.google.android.material.R.id.design_bottom_sheet)?.apply {
            setBackgroundResource(R.drawable.bg_emoji_sheet_surface)
            backgroundTintList = null
            clipToOutline = true
            outlineProvider = object : android.view.ViewOutlineProvider() {
                override fun getOutline(view: View, outline: android.graphics.Outline) {
                    val r = 32f * density
                    outline.setRoundRect(0, 0, view.width, view.height + r.toInt(), r)
                }
            }
        }
    }

    /** 拖拽柄下拉超过阈值后 dismiss；上滑/轻点不关。 */
    private fun bindHandleDismiss(handleHit: View, sheet: BottomSheetDialog) {
        val dismissSlop = dp(56).toFloat()
        val startSlop = dp(8).toFloat()
        var downY = 0f
        var dragging = false
        handleHit.setOnTouchListener { _, event ->
            val sheetView = sheet.findViewById<View>(com.google.android.material.R.id.design_bottom_sheet)
            when (event.actionMasked) {
                MotionEvent.ACTION_DOWN -> {
                    downY = event.rawY
                    dragging = false
                    true
                }
                MotionEvent.ACTION_MOVE -> {
                    val dy = (event.rawY - downY).coerceAtLeast(0f)
                    if (dy > startSlop) dragging = true
                    if (dragging) sheetView?.translationY = dy
                    true
                }
                MotionEvent.ACTION_UP, MotionEvent.ACTION_CANCEL -> {
                    val dy = (event.rawY - downY).coerceAtLeast(0f)
                    if (dragging && dy >= dismissSlop) {
                        sheet.dismiss()
                    } else {
                        sheetView?.animate()?.translationY(0f)?.setDuration(160L)?.start()
                    }
                    dragging = false
                    true
                }
                else -> false
            }
        }
    }

    private fun emojiCell(emoji: String, w: Int, h: Int, onClick: () -> Unit): TextView =
        TextView(context).apply {
            text = emoji
            textSize = 22f
            gravity = Gravity.CENTER
            includeFontPadding = false
            layoutParams = GridLayout.LayoutParams().apply {
                width = w
                height = h
            }
            background = rippleSoft()
            setOnClickListener { onClick() }
        }

    private fun moreCell(w: Int, h: Int, onClick: () -> Unit): View {
        val wrap = LinearLayout(context).apply {
            gravity = Gravity.CENTER
            layoutParams = GridLayout.LayoutParams().apply {
                width = w
                height = h
            }
            background = rippleSoft()
            setOnClickListener { onClick() }
        }
        val accent = theme.accent
        val soft = theme.soft
        val dot = TextView(context).apply {
            text = "···"
            textSize = 16f
            setTextColor(accent)
            gravity = Gravity.CENTER
            includeFontPadding = false
            background = GradientDrawable().apply {
                shape = GradientDrawable.OVAL
                setColor(soft)
            }
            layoutParams = LinearLayout.LayoutParams(dp(34), dp(34))
        }
        wrap.addView(dot)
        return wrap
    }

    private fun rippleSoft(): RippleDrawable {
        val soft = theme.soft
        val content = GradientDrawable().apply {
            shape = GradientDrawable.RECTANGLE
            cornerRadius = dp(12).toFloat()
            setColor(Color.TRANSPARENT)
        }
        return RippleDrawable(
            ColorStateList.valueOf(soft),
            content,
            GradientDrawable().apply {
                shape = GradientDrawable.RECTANGLE
                cornerRadius = dp(12).toFloat()
                setColor(Color.WHITE)
            },
        )
    }
}
