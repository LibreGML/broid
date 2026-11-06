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

/** 桌牌轻扇叠、金色「不出」、牌型角标统一贴在牌面中央（四座同款，无特殊红条）。 */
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
        val dens = ctx.resources.displayMetrics.density * GuandanUiScale.scale(ctx)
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

        // 侧座向桌心收（START/END），避免多牌居中后向头像方向溢出遮挡
        val rowGravity = when (alignGravity and Gravity.RELATIVE_HORIZONTAL_GRAVITY_MASK) {
            Gravity.START -> Gravity.BOTTOM or Gravity.START
            Gravity.END -> Gravity.BOTTOM or Gravity.END
            else -> Gravity.BOTTOM or Gravity.CENTER_HORIZONTAL
        }
        val row = LinearLayout(ctx).apply {
            orientation = LinearLayout.HORIZONTAL
            gravity = rowGravity
            clipChildren = false
            clipToPadding = false
        }
        // 多牌边缘叠收：露出角标即可，缩短条宽避免侧座顶到头像
        val gapDp = when {
            cards.size <= 1 -> 0f
            landscape && cards.size <= 3 -> -12f
            landscape && cards.size <= 5 -> -18f
            landscape && cards.size <= 8 -> -20f
            landscape -> -22f
            else -> -14f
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
            wrap.addView(typeBadge(ctx, label, dens))
        }
        container.addView(wrap)
    }

    /** 四座统一：蓝底白字小角标，居中盖在牌面上（含对大王等，不再竖叠红条）。 */
    private fun typeBadge(ctx: Context, label: String, dens: Float): TextView =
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
                Gravity.CENTER,
            )
            elevation = 18f * dens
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
