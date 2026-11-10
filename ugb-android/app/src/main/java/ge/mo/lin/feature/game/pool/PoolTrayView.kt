package ge.mo.lin.feature.game.pool

import android.content.Context
import android.graphics.Canvas
import android.graphics.Color
import android.graphics.Paint
import android.graphics.Path
import android.graphics.RectF
import android.util.AttributeSet
import android.view.View
import kotlin.math.min

/**
 * 记分板里的"球盘"：一行小圆点，颜色和台面上的球一致，
 * 全色实心、花色白底加彩带；已经进袋的点画成半透明（网页版 `.tray-ball.done{opacity:.25}`）。
 *
 * 纯画，不持有业务状态：号码与进袋标记由 [PoolGameActivity] 从
 * [PoolGameView.hudState] 取到后喂进来。
 */
class PoolTrayView @JvmOverloads constructor(
    context: Context,
    attrs: AttributeSet? = null,
) : View(context, attrs) {

    private val density = resources.displayMetrics.density
    private val dotSize = 14f * density
    private val gap = 3f * density

    private var numbers: IntArray = IntArray(0)
    private var potted: BooleanArray = BooleanArray(0)

    private val fillPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply { style = Paint.Style.FILL }
    private val strokePaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        style = Paint.Style.STROKE
        strokeWidth = 1f * density
        color = Color.argb(90, 0, 0, 0)
    }
    private val bandRect = RectF()
    private val clipPath = Path()

    /** 更新这一侧的球号与进袋状态（两个数组等长，短的一侧按未进袋处理）。 */
    fun setBalls(numbers: IntArray, potted: BooleanArray) {
        this.numbers = numbers
        this.potted = potted
        invalidate()
    }

    override fun onMeasure(widthMeasureSpec: Int, heightMeasureSpec: Int) {
        val wantW = if (numbers.isEmpty()) 0 else {
            (numbers.size * dotSize + (numbers.size - 1) * gap).toInt()
        }
        val wantH = dotSize.toInt()
        setMeasuredDimension(
            resolveSize(wantW, widthMeasureSpec),
            resolveSize(wantH, heightMeasureSpec),
        )
    }

    override fun onDraw(canvas: Canvas) {
        val r = min(dotSize, height.toFloat()) / 2f
        val cy = height / 2f
        var cx = r
        for (i in numbers.indices) {
            val number = numbers[i]
            val dim = i < potted.size && potted[i]
            val alpha = if (dim) 64 else 255
            val color = PoolGameView.numberedBallColor(number)

            if (number in 9..15) {
                // 花色：白球底 + 中间一道彩带，和台面上的画法一致
                fillPaint.color = Color.WHITE
                fillPaint.alpha = alpha
                canvas.drawCircle(cx, cy, r, fillPaint)

                clipPath.reset()
                clipPath.addCircle(cx, cy, r, Path.Direction.CW)
                canvas.save()
                canvas.clipPath(clipPath)
                fillPaint.color = color
                fillPaint.alpha = alpha
                val bandHalf = r * 0.58f
                bandRect.set(cx - r, cy - bandHalf, cx + r, cy + bandHalf)
                canvas.drawRect(bandRect, fillPaint)
                canvas.restore()
            } else {
                fillPaint.color = color
                fillPaint.alpha = alpha
                canvas.drawCircle(cx, cy, r, fillPaint)
            }

            strokePaint.alpha = if (dim) 40 else 90
            canvas.drawCircle(cx, cy, r - strokePaint.strokeWidth / 2f, strokePaint)
            cx += dotSize + gap
        }
    }
}
