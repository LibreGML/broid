package ge.mo.lin.feature.mine

import android.graphics.Color
import android.graphics.drawable.GradientDrawable
import android.view.Gravity
import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import android.widget.TextView
import androidx.core.graphics.ColorUtils
import com.google.android.flexbox.FlexboxLayout
import ge.mo.lin.R
import ge.mo.lin.common.prefs.ChatThemePalette
import ge.mo.lin.common.ui.UgbTip

/**
 * 白底 MD3 特征标签选择；MBTI 单选，运动/游戏多选；选中色跟随「聊天设置」主题。
 */
class PersonaTagPickerBinder(
    private val root: View,
    initial: PersonaTagCatalog.Selection = PersonaTagCatalog.Selection(),
    private val onChanged: ((PersonaTagCatalog.Selection) -> Unit)? = null,
) {
    private var selection = initial
    private val density = root.resources.displayMetrics.density
    private val theme get() = ChatThemePalette.current()
    private val mbtiGrid: FlexboxLayout = root.findViewById(R.id.mbtiGrid)
    private val sportsGrid: FlexboxLayout = root.findViewById(R.id.sportsGrid)
    private val gamesGrid: FlexboxLayout = root.findViewById(R.id.gamesGrid)

    init {
        bindCategory(mbtiGrid, PersonaTagCatalog.MBTI, single = true)
        bindCategory(sportsGrid, PersonaTagCatalog.SPORTS, single = false)
        bindCategory(gamesGrid, PersonaTagCatalog.GAMES, single = false)
        refreshChips()
    }

    fun current(): PersonaTagCatalog.Selection = selection

    fun setSelection(next: PersonaTagCatalog.Selection) {
        selection = next
        refreshChips()
        onChanged?.invoke(selection)
    }

    private fun bindCategory(grid: FlexboxLayout, tags: List<String>, single: Boolean) {
        grid.removeAllViews()
        val gapH = (8 * density).toInt()
        val gapV = (8 * density).toInt()
        tags.forEach { tag ->
            val chip = TextView(root.context).apply {
                text = tag
                textSize = 13f
                includeFontPadding = false
                gravity = Gravity.CENTER
                setPadding((12 * density).toInt(), (7 * density).toInt(), (12 * density).toInt(), (7 * density).toInt())
                setOnClickListener { toggle(tag, single) }
            }
            val lp = FlexboxLayout.LayoutParams(
                ViewGroup.LayoutParams.WRAP_CONTENT,
                ViewGroup.LayoutParams.WRAP_CONTENT,
            ).apply {
                setMargins(0, 0, gapH, gapV)
            }
            grid.addView(chip, lp)
        }
    }

    private fun toggle(tag: String, single: Boolean) {
        val sports = selection.sports.toMutableSet()
        val games = selection.games.toMutableSet()
        var mbti = selection.mbti
        when {
            PersonaTagCatalog.isMbti(tag) || single -> {
                mbti = if (mbti == tag) null else tag
            }
            PersonaTagCatalog.SPORTS.contains(tag) -> {
                if (sports.contains(tag)) sports.remove(tag)
                else {
                    if (!canAdd()) return
                    sports.add(tag)
                }
            }
            else -> {
                if (games.contains(tag)) games.remove(tag)
                else {
                    if (!canAdd()) return
                    games.add(tag)
                }
            }
        }
        selection = PersonaTagCatalog.Selection(mbti, sports, games)
        refreshChips()
        onChanged?.invoke(selection)
    }

    private fun canAdd(): Boolean {
        if (selection.totalCount() >= PersonaTagCatalog.MAX_TOTAL) {
            UgbTip.show(root, root.context.getString(R.string.persona_picker_limit, PersonaTagCatalog.MAX_TOTAL))
            return false
        }
        return true
    }

    private fun refreshChips() {
        styleGrid(mbtiGrid) { tag -> selection.mbti == tag }
        styleGrid(sportsGrid) { tag -> selection.sports.contains(tag) }
        styleGrid(gamesGrid) { tag -> selection.games.contains(tag) }
    }

    private fun styleGrid(grid: FlexboxLayout, selected: (String) -> Boolean) {
        val accent = theme.accent
        val soft = theme.soft
        for (i in 0 until grid.childCount) {
            val chip = grid.getChildAt(i) as? TextView ?: continue
            val on = selected(chip.text.toString())
            chip.background = GradientDrawable().apply {
                cornerRadius = 14f * density
                if (on) {
                    setColor(soft)
                    setStroke((1.5f * density).toInt(), accent)
                } else {
                    setColor(0xFFF3F4F6.toInt())
                    setStroke((1f * density).toInt(), 0x14000000)
                }
            }
            chip.setTextColor(
                if (on) ColorUtils.blendARGB(accent, Color.BLACK, 0.28f) else 0xFF374151.toInt(),
            )
        }
    }

    companion object {
        fun inflate(parent: ViewGroup): View =
            LayoutInflater.from(parent.context).inflate(R.layout.view_persona_tag_picker, parent, false)
    }
}
