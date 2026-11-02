package ge.mo.lin.feature.game.mines

import android.content.Context
import android.graphics.Canvas
import android.graphics.LinearGradient
import android.graphics.Paint
import android.graphics.RadialGradient
import android.graphics.RectF
import android.graphics.Shader
import android.graphics.Typeface
import android.util.AttributeSet
import android.view.MotionEvent
import android.view.View
import android.view.ViewConfiguration
import androidx.core.content.ContextCompat
import ge.mo.lin.R
import ge.mo.lin.common.network.MinesCellView
import kotlin.math.floor
import kotlin.math.min

/** 双人扫雷棋盘：浅紫靛现代格面；短按翻开/展开，长按插旗。 */
class MineBoardView @JvmOverloads constructor(
    context: Context,
    attrs: AttributeSet? = null,
) : View(context, attrs) {

    interface Listener {
        fun onCellTap(row: Int, col: Int)
        fun onCellLongPress(row: Int, col: Int)
    }

    var listener: Listener? = null

    private val size = 9
    private var cells: List<MinesCellView> = emptyList()
    private var canReveal = false
    private var canFlag = false

    private val dens = resources.displayMetrics.density
    private val fill = Paint(Paint.ANTI_ALIAS_FLAG)
    private val stroke = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        style = Paint.Style.STROKE
        strokeWidth = 1.2f * dens
    }
    private val textPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        typeface = Typeface.create(Typeface.DEFAULT, Typeface.BOLD)
        textAlign = Paint.Align.CENTER
    }
    private val glow = Paint(Paint.ANTI_ALIAS_FLAG)
    private val tmp = RectF()
    private var cell = 0f
    private var originX = 0f
    private var originY = 0f
    private var pressed = -1
    private var longPressFired = false
    private val longPressTimeout = ViewConfiguration.getLongPressTimeout().toLong()
    private val longPressRunnable = Runnable {
        val idx = pressed
        if (idx < 0 || !canFlag || longPressFired) return@Runnable
        longPressFired = true
        performHapticFeedback(android.view.HapticFeedbackConstants.LONG_PRESS)
        listener?.onCellLongPress(idx / size, idx % size)
        pressed = -1
        invalidate()
    }

    private val colorTileTop = ContextCompat.getColor(context, R.color.mines_tile_top)
    private val colorTileBottom = ContextCompat.getColor(context, R.color.mines_tile_bottom)
    private val colorTilePressed = ContextCompat.getColor(context, R.color.mines_tile_pressed)
    private val colorOpen = ContextCompat.getColor(context, R.color.mines_open)
    private val colorOpenPressed = ContextCompat.getColor(context, R.color.mines_open_pressed)
    private val colorTrayTop = ContextCompat.getColor(context, R.color.mines_tray_top)
    private val colorTrayBottom = ContextCompat.getColor(context, R.color.mines_tray_bottom)
    private val colorStroke = ContextCompat.getColor(context, R.color.mines_stroke)
    private val colorFlag = ContextCompat.getColor(context, R.color.mines_flag)
    private val colorMine = ContextCompat.getColor(context, R.color.mines_mine)
    private val colorMineGlow = ContextCompat.getColor(context, R.color.mines_mine_glow)
    private val numberColors = intArrayOf(
        ContextCompat.getColor(context, R.color.mines_num_1),
        ContextCompat.getColor(context, R.color.mines_num_2),
        ContextCompat.getColor(context, R.color.mines_num_3),
        ContextCompat.getColor(context, R.color.mines_num_4),
        ContextCompat.getColor(context, R.color.mines_num_5),
        ContextCompat.getColor(context, R.color.mines_num_6),
        ContextCompat.getColor(context, R.color.mines_num_7),
        ContextCompat.getColor(context, R.color.mines_num_8),
    )

    fun setGrid(grid: List<MinesCellView>, canReveal: Boolean, canFlag: Boolean) {
        cells = grid
        this.canReveal = canReveal
        this.canFlag = canFlag
        invalidate()
    }

    private fun cellIndex(x: Float, y: Float): Int {
        if (cell <= 0f) return -1
        val c = floor((x - originX) / cell).toInt()
        val r = floor((y - originY) / cell).toInt()
        return if (r in 0 until size && c in 0 until size) r * size + c else -1
    }

    override fun onSizeChanged(w: Int, h: Int, oldw: Int, oldh: Int) {
        val side = min(w - paddingLeft - paddingRight, h - paddingTop - paddingBottom).toFloat()
        cell = side / size
        originX = paddingLeft + (w - paddingLeft - paddingRight - side) / 2f
        originY = paddingTop + (h - paddingTop - paddingBottom - side) / 2f
    }

    override fun onDraw(canvas: Canvas) {
        fill.shader = LinearGradient(
            0f, 0f, 0f, height.toFloat(),
            colorTrayTop, colorTrayBottom, Shader.TileMode.CLAMP,
        )
        tmp.set(
            originX - 10f * dens,
            originY - 10f * dens,
            originX + size * cell + 10f * dens,
            originY + size * cell + 10f * dens,
        )
        canvas.drawRoundRect(tmp, 20f * dens, 20f * dens, fill)
        fill.shader = null
        stroke.color = colorStroke
        stroke.strokeWidth = 1.5f * dens
        canvas.drawRoundRect(tmp, 20f * dens, 20f * dens, stroke)

        if (cells.size != size * size) return
        textPaint.textSize = cell * 0.46f
        for (i in cells.indices) {
            val r = i / size
            val c = i % size
            val left = originX + c * cell
            val top = originY + r * cell
            val inset = 2.4f * dens
            tmp.set(left + inset, top + inset, left + cell - inset, top + cell - inset)
            val data = cells[i]
            val isPressed = i == pressed
            when {
                data.mine && data.revealed -> drawMine(canvas)
                data.revealed -> drawOpen(canvas, data, isPressed)
                data.flagged -> drawFlagged(canvas, isPressed)
                else -> drawCovered(canvas, isPressed)
            }
        }
    }

    private fun drawCovered(canvas: Canvas, isPressed: Boolean) {
        if (isPressed) {
            fill.shader = null
            fill.color = colorTilePressed
        } else {
            fill.shader = LinearGradient(
                tmp.left, tmp.top, tmp.left, tmp.bottom,
                colorTileTop, colorTileBottom, Shader.TileMode.CLAMP,
            )
        }
        canvas.drawRoundRect(tmp, 8f * dens, 8f * dens, fill)
        fill.shader = null
        glow.color = 0x66FFFFFF
        canvas.drawRoundRect(
            RectF(tmp.left + dens, tmp.top + dens, tmp.right - dens, tmp.top + cell * 0.26f),
            5f * dens, 5f * dens, glow,
        )
        stroke.color = 0x33FFFFFF
        stroke.strokeWidth = 1.1f * dens
        canvas.drawRoundRect(tmp, 8f * dens, 8f * dens, stroke)
    }

    private fun drawFlagged(canvas: Canvas, isPressed: Boolean) {
        drawCovered(canvas, isPressed)
        textPaint.color = colorFlag
        textPaint.textSize = cell * 0.42f
        canvas.drawText("⚑", tmp.centerX(), tmp.centerY() + cell * 0.16f, textPaint)
        textPaint.textSize = cell * 0.46f
    }

    private fun drawOpen(canvas: Canvas, data: MinesCellView, isPressed: Boolean) {
        fill.shader = null
        fill.color = if (isPressed) colorOpenPressed else colorOpen
        canvas.drawRoundRect(tmp, 8f * dens, 8f * dens, fill)
        stroke.color = 0x14000000
        stroke.strokeWidth = 1f * dens
        canvas.drawRoundRect(tmp, 8f * dens, 8f * dens, stroke)
        if (data.adjMines > 0) {
            textPaint.color = numberColors[(data.adjMines - 1).coerceIn(0, 7)]
            canvas.drawText(
                data.adjMines.toString(),
                tmp.centerX(),
                tmp.centerY() + cell * 0.17f,
                textPaint,
            )
        }
    }

    private fun drawMine(canvas: Canvas) {
        fill.shader = RadialGradient(
            tmp.centerX(), tmp.centerY(), cell * 0.48f,
            colorMineGlow, colorMine, Shader.TileMode.CLAMP,
        )
        canvas.drawRoundRect(tmp, 8f * dens, 8f * dens, fill)
        fill.shader = null
        textPaint.color = 0xFFFFFFFF.toInt()
        canvas.drawText("✸", tmp.centerX(), tmp.centerY() + cell * 0.17f, textPaint)
    }

    override fun onTouchEvent(event: MotionEvent): Boolean {
        if (!canReveal && !canFlag) return true
        val idx = cellIndex(event.x, event.y)
        when (event.actionMasked) {
            MotionEvent.ACTION_DOWN -> {
                pressed = idx
                longPressFired = false
                removeCallbacks(longPressRunnable)
                if (idx >= 0 && canFlag) {
                    postDelayed(longPressRunnable, longPressTimeout)
                }
                invalidate()
            }
            MotionEvent.ACTION_MOVE -> {
                // 仅格子变了才取消长按，容忍 adb/手指微抖
                if (idx != pressed) {
                    removeCallbacks(longPressRunnable)
                    pressed = idx
                    invalidate()
                }
            }
            MotionEvent.ACTION_UP -> {
                removeCallbacks(longPressRunnable)
                val tap = !longPressFired && idx >= 0 && idx == pressed && canReveal
                pressed = -1
                invalidate()
                if (tap) listener?.onCellTap(idx / size, idx % size)
            }
            MotionEvent.ACTION_CANCEL -> {
                removeCallbacks(longPressRunnable)
                pressed = -1
                longPressFired = false
                invalidate()
            }
        }
        return true
    }

    override fun onDetachedFromWindow() {
        removeCallbacks(longPressRunnable)
        super.onDetachedFromWindow()
    }
}
