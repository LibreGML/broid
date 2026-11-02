package ge.mo.lin.feature.game.cards

import android.content.Context
import android.graphics.Canvas
import android.graphics.LinearGradient
import android.graphics.Paint
import android.graphics.RectF
import android.graphics.Shader
import android.graphics.Typeface
import android.util.AttributeSet
import android.view.View
import ge.mo.lin.common.network.CardsCard

/** 单张扑克视觉：白底圆角 + 花色大字，偏中型桌游手感。 */
class PlayingCardView @JvmOverloads constructor(
    context: Context,
    attrs: AttributeSet? = null,
) : View(context, attrs) {

    private val dens = resources.displayMetrics.density
    private val bg = Paint(Paint.ANTI_ALIAS_FLAG)
    private val stroke = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        style = Paint.Style.STROKE
        strokeWidth = 1.5f * dens
    }
    private val text = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        typeface = Typeface.create(Typeface.DEFAULT, Typeface.BOLD)
        textAlign = Paint.Align.CENTER
    }
    private val tmp = RectF()
    private var rankLabel = ""
    private var suitLabel = ""
    private var ink = 0xFFC62828.toInt()
    private var enabledLook = true

    fun bind(card: CardsCard, enabled: Boolean) {
        rankLabel = when (card.rank) {
            11 -> "J"
            12 -> "Q"
            13 -> "K"
            14 -> "A"
            15 -> "2"
            else -> card.rank.toString()
        }
        suitLabel = when (card.suit) {
            1 -> "♦"
            2 -> "♣"
            3 -> "♥"
            else -> "♠"
        }
        ink = if (card.suit == 1 || card.suit == 3) 0xFFD32F2F.toInt() else 0xFF212121.toInt()
        enabledLook = enabled
        alpha = if (enabled) 1f else 0.55f
        invalidate()
    }

    override fun onMeasure(widthMeasureSpec: Int, heightMeasureSpec: Int) {
        val w = (64 * dens).toInt()
        val h = (92 * dens).toInt()
        setMeasuredDimension(w, h)
    }

    override fun onDraw(canvas: Canvas) {
        val inset = 2f * dens
        tmp.set(inset, inset, width - inset, height - inset)
        bg.shader = LinearGradient(
            0f, 0f, 0f, height.toFloat(),
            0xFFFFFFFF.toInt(), 0xFFF3F5F8.toInt(), Shader.TileMode.CLAMP,
        )
        canvas.drawRoundRect(tmp, 10f * dens, 10f * dens, bg)
        bg.shader = null
        stroke.color = if (enabledLook) 0xFFCFD8DC.toInt() else 0xFFB0BEC5.toInt()
        canvas.drawRoundRect(tmp, 10f * dens, 10f * dens, stroke)

        text.color = ink
        text.textSize = 16f * dens
        text.textAlign = Paint.Align.LEFT
        canvas.drawText(rankLabel, 10f * dens, 22f * dens, text)
        text.textSize = 14f * dens
        canvas.drawText(suitLabel, 10f * dens, 38f * dens, text)

        text.textAlign = Paint.Align.CENTER
        text.textSize = 28f * dens
        canvas.drawText(suitLabel, width / 2f, height * 0.62f, text)

        text.textAlign = Paint.Align.RIGHT
        text.textSize = 16f * dens
        canvas.save()
        canvas.rotate(180f, width / 2f, height / 2f)
        canvas.drawText(rankLabel, width - 10f * dens, 22f * dens, text)
        canvas.restore()
    }
}
