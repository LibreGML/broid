package ge.mo.lin.feature.game.guandan

import android.content.Context
import android.graphics.Canvas
import android.graphics.LinearGradient
import android.graphics.Paint
import android.graphics.RectF
import android.graphics.Shader
import android.graphics.Typeface
import android.util.AttributeSet
import android.view.View
import ge.mo.lin.common.network.GuandanCard

/** 掼蛋手牌：白底圆角；选中上浮；级牌描金，逢人配（红心级牌）标「配」。 */
class GuandanCardView @JvmOverloads constructor(
    context: Context,
    attrs: AttributeSet? = null,
) : View(context, attrs) {

    private val dens = resources.displayMetrics.density
    private val bg = Paint(Paint.ANTI_ALIAS_FLAG)
    private val stroke = Paint(Paint.ANTI_ALIAS_FLAG).apply { style = Paint.Style.STROKE }
    private val text = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        typeface = Typeface.create(Typeface.DEFAULT, Typeface.BOLD)
    }
    private val tmp = RectF()
    private var rankLabel = ""
    private var suitLabel = ""
    private var ink = 0xFF212121.toInt()
    private var levelCard = false
    private var wild = false

    var selectedCard: Boolean = false
        set(value) {
            field = value
            translationY = if (value) -16f * dens else 0f
            invalidate()
        }

    fun bind(card: GuandanCard, level: Int) {
        rankLabel = GuandanText.rank(card.rank)
        suitLabel = GuandanText.suit(card.suit)
        ink = if (GuandanText.isRed(card)) 0xFFD32F2F.toInt() else 0xFF212121.toInt()
        levelCard = card.rank == level && card.suit != "J"
        wild = levelCard && card.suit == "H"
        contentDescription = GuandanText.card(card)
        invalidate()
    }

    override fun onMeasure(widthMeasureSpec: Int, heightMeasureSpec: Int) {
        setMeasuredDimension((56 * dens).toInt(), (84 * dens).toInt())
    }

    override fun onDraw(canvas: Canvas) {
        val inset = 2f * dens
        val radius = 9f * dens
        tmp.set(inset, inset, width - inset, height - inset)
        bg.shader = LinearGradient(
            0f, 0f, 0f, height.toFloat(),
            if (selectedCard) 0xFFFFF8E1.toInt() else 0xFFFFFFFF.toInt(),
            0xFFF3F5F8.toInt(),
            Shader.TileMode.CLAMP,
        )
        canvas.drawRoundRect(tmp, radius, radius, bg)
        bg.shader = null
        stroke.strokeWidth = (if (levelCard || selectedCard) 2.5f else 1.5f) * dens
        stroke.color = when {
            selectedCard -> 0xFFFFA000.toInt()
            levelCard -> 0xFFFFC107.toInt()
            else -> 0xFFCFD8DC.toInt()
        }
        canvas.drawRoundRect(tmp, radius, radius, stroke)

        text.color = ink
        text.textAlign = Paint.Align.LEFT
        text.textSize = (if (rankLabel.length > 2) 11f else 15f) * dens
        canvas.drawText(rankLabel, 7f * dens, 20f * dens, text)
        text.textSize = 13f * dens
        canvas.drawText(suitLabel, 7f * dens, 36f * dens, text)

        text.textAlign = Paint.Align.CENTER
        text.textSize = 24f * dens
        canvas.drawText(suitLabel, width / 2f, height * 0.7f, text)

        if (wild) {
            text.color = 0xFFFF6F00.toInt()
            text.textSize = 11f * dens
            text.textAlign = Paint.Align.RIGHT
            canvas.drawText("配", width - 6f * dens, 18f * dens, text)
        }
    }
}
