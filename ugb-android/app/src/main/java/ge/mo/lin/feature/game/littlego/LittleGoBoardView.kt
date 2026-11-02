package ge.mo.lin.feature.game.littlego

import android.content.Context
import android.graphics.Canvas
import android.graphics.Paint
import android.util.AttributeSet
import android.view.MotionEvent
import android.view.View
import kotlin.math.hypot
import kotlin.math.min

/** 九路小围棋棋盘。 */
class LittleGoBoardView @JvmOverloads constructor(
    context: Context,
    attrs: AttributeSet? = null,
) : View(context, attrs) {

    interface Listener {
        fun onCellTap(row: Int, col: Int)
    }

    var listener: Listener? = null

    private val size = 9
    private var board: Array<CharArray> = Array(size) { CharArray(size) { '0' } }
    private var lastRow = -1
    private var lastCol = -1
    private var interactive = true

    private val gridPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        color = 0xFF6B4E2E.toInt()
        strokeWidth = dp(1f)
    }
    private val blackPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply { color = 0xFF1A1A1A.toInt() }
    private val whitePaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        color = 0xFFF5F5F5.toInt()
        style = Paint.Style.FILL
    }
    private val whiteStroke = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        color = 0xFF333333.toInt()
        style = Paint.Style.STROKE
        strokeWidth = dp(0.8f)
    }
    private val markPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        color = 0xE0FF4D8D.toInt()
        style = Paint.Style.STROKE
        strokeWidth = dp(2f)
    }

    private var cell = 0f
    private var originX = 0f
    private var originY = 0f

    fun setBoard(rows: List<String>, lastR: Int, lastC: Int, canPlay: Boolean) {
        val next = Array(size) { CharArray(size) { '0' } }
        for (r in 0 until size) {
            val line = rows.getOrNull(r).orEmpty()
            for (c in 0 until size) {
                next[r][c] = line.getOrNull(c) ?: '0'
            }
        }
        board = next
        lastRow = lastR
        lastCol = lastC
        interactive = canPlay
        invalidate()
    }

    override fun onSizeChanged(w: Int, h: Int, oldw: Int, oldh: Int) {
        val side = min(w, h) - paddingLeft - paddingRight
        cell = side / (size + 1f)
        originX = paddingLeft + cell
        originY = paddingTop + cell
    }

    override fun onDraw(canvas: Canvas) {
        canvas.drawColor(0xFFE8C88A.toInt())
        for (i in 0 until size) {
            val p = originX + i * cell
            canvas.drawLine(p, originY, p, originY + (size - 1) * cell, gridPaint)
            val q = originY + i * cell
            canvas.drawLine(originX, q, originX + (size - 1) * cell, q, gridPaint)
        }
        val rStone = cell * 0.42f
        for (r in 0 until size) {
            for (c in 0 until size) {
                when (board[r][c]) {
                    '1' -> canvas.drawCircle(cx(c), cy(r), rStone, blackPaint)
                    '2' -> {
                        canvas.drawCircle(cx(c), cy(r), rStone, whitePaint)
                        canvas.drawCircle(cx(c), cy(r), rStone, whiteStroke)
                    }
                }
            }
        }
        if (lastRow in 0 until size && lastCol in 0 until size) {
            canvas.drawCircle(cx(lastCol), cy(lastRow), rStone * 0.55f, markPaint)
        }
    }

    override fun onTouchEvent(event: MotionEvent): Boolean {
        if (!interactive || event.action != MotionEvent.ACTION_UP) return true
        // 命中最近交叉点并设距离阈值，防止误触隔壁点。边界 H49
        var bestR = -1
        var bestC = -1
        var bestDist = Float.MAX_VALUE
        val maxDist = cell * 0.42f
        for (r in 0 until size) {
            for (c in 0 until size) {
                val d = hypot(event.x - cx(c), event.y - cy(r))
                if (d < bestDist) {
                    bestDist = d
                    bestR = r
                    bestC = c
                }
            }
        }
        if (bestR >= 0 && bestDist <= maxDist) {
            listener?.onCellTap(bestR, bestC)
        }
        return true
    }

    private fun cx(c: Int) = originX + c * cell
    private fun cy(r: Int) = originY + r * cell
    private fun dp(v: Float) = v * resources.displayMetrics.density
}
