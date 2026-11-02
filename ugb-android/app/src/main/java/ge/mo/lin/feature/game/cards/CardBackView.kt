package ge.mo.lin.feature.game.cards

import android.content.Context
import android.graphics.Canvas
import android.graphics.LinearGradient
import android.graphics.Paint
import android.graphics.RectF
import android.graphics.Shader
import android.util.AttributeSet
import android.view.View

/** 对手牌背：深蓝菱格，桌游感。 */
class CardBackView @JvmOverloads constructor(
    context: Context,
    attrs: AttributeSet? = null,
) : View(context, attrs) {

    private val dens = resources.displayMetrics.density
    private val bg = Paint(Paint.ANTI_ALIAS_FLAG)
    private val stroke = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        style = Paint.Style.STROKE
        strokeWidth = 1.5f * dens
        color = 0xFF90CAF9.toInt()
    }
    private val pattern = Paint(Paint.ANTI_ALIAS_FLAG)
    private val tmp = RectF()

    override fun onMeasure(widthMeasureSpec: Int, heightMeasureSpec: Int) {
        setMeasuredDimension((44 * dens).toInt(), (62 * dens).toInt())
    }

    override fun onDraw(canvas: Canvas) {
        val inset = 1.5f * dens
        tmp.set(inset, inset, width - inset, height - inset)
        bg.shader = LinearGradient(
            0f, 0f, width.toFloat(), height.toFloat(),
            0xFF1565C0.toInt(), 0xFF0D47A1.toInt(), Shader.TileMode.CLAMP,
        )
        canvas.drawRoundRect(tmp, 8f * dens, 8f * dens, bg)
        bg.shader = null
        canvas.drawRoundRect(tmp, 8f * dens, 8f * dens, stroke)

        pattern.color = 0x33FFFFFF.toInt()
        pattern.strokeWidth = dens
        pattern.style = Paint.Style.STROKE
        var x = tmp.left + 6f * dens
        while (x < tmp.right) {
            canvas.drawLine(x, tmp.top + 4f * dens, x - 10f * dens, tmp.bottom - 4f * dens, pattern)
            x += 8f * dens
        }
        pattern.style = Paint.Style.FILL
        pattern.color = 0x55FFE082.toInt()
        canvas.drawCircle(width / 2f, height / 2f, 8f * dens, pattern)
    }
}
