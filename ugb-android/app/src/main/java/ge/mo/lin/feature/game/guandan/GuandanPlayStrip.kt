package ge.mo.lin.feature.game.guandan

import android.content.Context
import android.content.res.Configuration
import android.graphics.Typeface
import android.view.Gravity
import android.view.View
import android.widget.FrameLayout
import android.widget.HorizontalScrollView
import android.widget.LinearLayout
import android.widget.TextView
import ge.mo.lin.common.network.GuandanPlay

/** 参考图风格：桌牌轻扇叠、金色「不出」、牌型角标贴在牌条右下。 */
object GuandanPlayStrip {
    fun bind(
        container: LinearLayout,
        play: GuandanPlay?,
        level: Int,
        passLabel: String,
        alignGravity: Int = Gravity.CENTER,
    ) {
        container.removeAllViews()
        container.gravity = alignGravity
        if (play == null) {
            container.visibility = View.INVISIBLE
            return
        }
        container.visibility = View.VISIBLE
        val ctx = container.context
        val dens = ctx.resources.displayMetrics.density
        val landscape = ctx.resources.configuration.orientation == Configuration.ORIENTATION_LANDSCAPE
        if (play.pass) {
            container.addView(passText(ctx, passLabel, dens, landscape))
            return
        }
        val cards = play.cards.orEmpty()
        if (cards.isEmpty()) {
            container.visibility = View.INVISIBLE
            return
        }

        val combo = play.combo
        val label = combo?.label.orEmpty()
        val showLabel = label.isNotBlank() &&
            !combo!!.type.equals("SINGLE", ignoreCase = true) &&
            (combo.size > 1 || cards.size > 1)

        // 天王炸等：竖向轻叠（贴近参考）
        val allJokers = cards.all { it.suit == "J" }
        if (landscape && allJokers && cards.size >= 2) {
            container.addView(verticalStack(ctx, cards, level, dens, label.takeIf { showLabel }))
            return
        }

        val row = LinearLayout(ctx).apply {
            orientation = LinearLayout.HORIZONTAL
            gravity = Gravity.BOTTOM or Gravity.CENTER_HORIZONTAL
            clipChildren = false
            clipToPadding = false
        }
        // 横屏桌牌：正间距展开，避免邻牌描边/花色视觉糊成一团
        val gapDp = when {
            landscape && cards.size <= 4 -> 6f
            landscape && cards.size <= 8 -> 4f
            landscape -> -2f
            else -> -12f
        }
        cards.forEachIndexed { index, card ->
            val view = GuandanCardView(ctx).apply {
                setSizeMode(GuandanCardView.SizeMode.TABLE)
                bind(card, level)
                val lp = LinearLayout.LayoutParams(
                    LinearLayout.LayoutParams.WRAP_CONTENT,
                    LinearLayout.LayoutParams.WRAP_CONTENT,
                )
                if (index > 0) lp.marginStart = (gapDp * dens).toInt()
                layoutParams = lp
                elevation = (4 + index * 0.6f) * dens
            }
            row.addView(view)
        }

        val wrap = FrameLayout(ctx).apply {
            clipChildren = false
            clipToPadding = false
        }
        if (landscape && cards.size > 8) {
            wrap.addView(
                HorizontalScrollView(ctx).apply {
                    isHorizontalScrollBarEnabled = false
                    overScrollMode = View.OVER_SCROLL_NEVER
                    clipChildren = false
                    addView(row)
                },
            )
        } else {
            wrap.addView(row)
        }
        if (showLabel) {
            wrap.addView(
                TextView(ctx).apply {
                    text = label
                    setTextColor(0xFFFFFFFF.toInt())
                    textSize = 10f
                    typeface = Typeface.DEFAULT_BOLD
                    setBackgroundColor(0xCC1E88E5.toInt())
                    setPadding((6 * dens).toInt(), (2 * dens).toInt(), (6 * dens).toInt(), (2 * dens).toInt())
                    layoutParams = FrameLayout.LayoutParams(
                        FrameLayout.LayoutParams.WRAP_CONTENT,
                        FrameLayout.LayoutParams.WRAP_CONTENT,
                        Gravity.END or Gravity.BOTTOM,
                    ).also {
                        it.setMargins(0, 0, (2 * dens).toInt(), (2 * dens).toInt())
                    }
                    elevation = 12f * dens
                },
            )
        }
        container.addView(wrap)
    }

    private fun verticalStack(
        ctx: Context,
        cards: List<ge.mo.lin.common.network.GuandanCard>,
        level: Int,
        dens: Float,
        badge: String?,
    ): View {
        val col = LinearLayout(ctx).apply {
            orientation = LinearLayout.VERTICAL
            gravity = Gravity.CENTER_HORIZONTAL
            clipChildren = false
        }
        cards.forEachIndexed { index, card ->
            col.addView(
                GuandanCardView(ctx).apply {
                    setSizeMode(GuandanCardView.SizeMode.TABLE)
                    bind(card, level)
                    val lp = LinearLayout.LayoutParams(
                        LinearLayout.LayoutParams.WRAP_CONTENT,
                        LinearLayout.LayoutParams.WRAP_CONTENT,
                    )
                    // 竖叠仍露出上张角标，避免糊成一条
                    if (index > 0) lp.topMargin = (-28 * dens).toInt()
                    layoutParams = lp
                    elevation = (6 + index) * dens
                },
            )
        }
        if (!badge.isNullOrBlank()) {
            col.addView(
                TextView(ctx).apply {
                    text = badge
                    setTextColor(0xFFFFEBEE.toInt())
                    textSize = 11f
                    typeface = Typeface.DEFAULT_BOLD
                    setBackgroundColor(0xCCE53935.toInt())
                    setPadding((8 * dens).toInt(), (3 * dens).toInt(), (8 * dens).toInt(), (3 * dens).toInt())
                    gravity = Gravity.CENTER
                },
            )
        }
        return col
    }

    private fun passText(ctx: Context, label: String, dens: Float, landscape: Boolean): TextView =
        TextView(ctx).apply {
            text = label
            setTextColor(0xFFE8C56A.toInt())
            textSize = if (landscape) 15f else 14f
            typeface = Typeface.create("serif", Typeface.BOLD)
            setShadowLayer(4f * dens, 0f, 1f * dens, 0x88000000.toInt())
            setBackgroundColor(0x00000000)
            setPadding((6 * dens).toInt(), (4 * dens).toInt(), (6 * dens).toInt(), (4 * dens).toInt())
            gravity = Gravity.CENTER
            includeFontPadding = false
        }
}
