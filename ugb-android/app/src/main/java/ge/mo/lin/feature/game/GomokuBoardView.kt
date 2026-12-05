package ge.mo.lin.feature.game

import android.animation.ValueAnimator
import android.content.Context
import android.graphics.Canvas
import android.graphics.LinearGradient
import android.graphics.Matrix
import android.graphics.Paint
import android.graphics.RadialGradient
import android.graphics.Shader
import android.util.AttributeSet
import android.view.MotionEvent
import android.view.View
import android.view.animation.DecelerateInterpolator
import kotlin.math.floor
import kotlin.math.min

/** 15×15 现代木质棋盘，支持高亮最后一手。 */
class GomokuBoardView @JvmOverloads constructor(
    context: Context,
    attrs: AttributeSet? = null,
) : View(context, attrs) {

    interface Listener {
        fun onCellTap(row: Int, col: Int)
    }

    var listener: Listener? = null

    private val size = 15
    private var board: Array<CharArray> = Array(size) { CharArray(size) { '0' } }
    private var lastRow = -1
    private var lastCol = -1
    private var interactive = true
    private var pulse = 0f

    private val woodPaint = Paint(Paint.ANTI_ALIAS_FLAG)
    private val gridPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        color = 0xFF6B4E2E.toInt()
        strokeWidth = dp(1.1f)
        style = Paint.Style.STROKE
    }
    private val starPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        color = 0xFF5A3F24.toInt()
        style = Paint.Style.FILL
    }
    private val markPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        color = 0xE0FF4D8D.toInt()
        style = Paint.Style.STROKE
        strokeWidth = dp(2f)
    }
    private val blackPaint = Paint(Paint.ANTI_ALIAS_FLAG)
    private val whitePaint = Paint(Paint.ANTI_ALIAS_FLAG)
    private val shadowPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        color = 0x33000000
        style = Paint.Style.FILL
    }

    /** 木框与白子描边：原先每帧 new 两个 Paint，改由字段复用。 */
    private val rimPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        style = Paint.Style.STROKE
        color = 0x446B4E2E.toInt()
    }
    private val whiteEdgePaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        style = Paint.Style.STROKE
        color = 0x55A090C0.toInt()
    }

    /** 棋子渐变按半径缓存：19×19 满盘时原先每帧要新建两百多个 shader + Paint。 */
    private var stoneShaderRadius = 0f
    private var blackStoneShader: RadialGradient? = null
    private var whiteStoneShader: RadialGradient? = null
    private val stoneMatrix = Matrix()

    private var cell = 0f
    private var originX = 0f
    private var originY = 0f
    private var boardLeft = 0f
    private var boardTop = 0f
    private var boardRight = 0f
    private var boardBottom = 0f
    private var pulseAnim: ValueAnimator? = null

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
        if (lastR in 0 until size && lastC in 0 until size) startPulse()
        invalidate()
    }

    private fun startPulse() {
        pulseAnim?.cancel()
        pulseAnim = ValueAnimator.ofFloat(0.85f, 1.15f).apply {
            duration = 700
            repeatMode = ValueAnimator.REVERSE
            repeatCount = ValueAnimator.INFINITE
            interpolator = DecelerateInterpolator()
            addUpdateListener {
                pulse = it.animatedValue as Float
                invalidate()
            }
            start()
        }
    }

    override fun onDetachedFromWindow() {
        pulseAnim?.cancel()
        super.onDetachedFromWindow()
    }

    override fun onSizeChanged(w: Int, h: Int, oldw: Int, oldh: Int) {
        super.onSizeChanged(w, h, oldw, oldh)
        val boardPad = dp(8f)
        val stonePad = dp(16f)
        val boardSide = min(w, h) - boardPad * 2
        val gridSide = boardSide - stonePad * 2
        cell = gridSide / (size - 1).toFloat()
        originX = (w - gridSide) / 2f
        originY = (h - gridSide) / 2f
        val left = (w - boardSide) / 2f
        val top = (h - boardSide) / 2f
        woodPaint.shader = LinearGradient(
            left, top, left + boardSide, top + boardSide,
            intArrayOf(0xFFF3D29A.toInt(), 0xFFE8B86A.toInt(), 0xFFD49A48.toInt()),
            floatArrayOf(0f, 0.55f, 1f),
            Shader.TileMode.CLAMP,
        )
        boardLeft = left
        boardTop = top
        boardRight = left + boardSide
        boardBottom = top + boardSide
    }

    override fun onDraw(canvas: Canvas) {
        canvas.drawRect(boardLeft, boardTop, boardRight, boardBottom, woodPaint)
        rimPaint.strokeWidth = dp(1.5f)
        canvas.drawRect(boardLeft, boardTop, boardRight, boardBottom, rimPaint)

        for (i in 0 until size) {
            val x = originX + i * cell
            val y = originY + i * cell
            canvas.drawLine(originX, y, originX + cell * (size - 1), y, gridPaint)
            canvas.drawLine(x, originY, x, originY + cell * (size - 1), gridPaint)
        }
        // star points
        listOf(3, 7, 11).forEach { r ->
            listOf(3, 7, 11).forEach { c ->
                canvas.drawCircle(originX + c * cell, originY + r * cell, dp(3.2f), starPaint)
            }
        }

        val stoneR = cell * 0.42f
        if (stoneR > 0f && (stoneShaderRadius != stoneR || blackStoneShader == null || whiteStoneShader == null)) {
            // 半径变了才重建：同半径下所有棋子共用一个 shader，绘制时只平移 localMatrix。
            blackStoneShader = RadialGradient(
                0f, 0f, stoneR,
                intArrayOf(0xFF6A6278.toInt(), 0xFF1C1428.toInt()),
                floatArrayOf(0f, 1f),
                Shader.TileMode.CLAMP,
            )
            whiteStoneShader = RadialGradient(
                0f, 0f, stoneR,
                intArrayOf(0xFFFFFFFF.toInt(), 0xFFE6E0F2.toInt()),
                floatArrayOf(0f, 1f),
                Shader.TileMode.CLAMP,
            )
            stoneShaderRadius = stoneR
        }
        whiteEdgePaint.strokeWidth = dp(1f)
        val offset = GomokuStonePaints.shaderOffset(stoneR)
        for (r in 0 until size) {
            for (c in 0 until size) {
                val v = board[r][c]
                if (v == '0') continue
                val cx = originX + c * cell
                val cy = originY + r * cell
                canvas.drawCircle(cx + dp(1.2f), cy + dp(1.8f), stoneR, shadowPaint)
                stoneMatrix.setTranslate(cx + offset, cy + offset)
                if (v == '1') {
                    val shader = blackStoneShader ?: continue
                    shader.setLocalMatrix(stoneMatrix)
                    blackPaint.shader = shader
                    canvas.drawCircle(cx, cy, stoneR, blackPaint)
                } else {
                    val shader = whiteStoneShader ?: continue
                    shader.setLocalMatrix(stoneMatrix)
                    whitePaint.shader = shader
                    canvas.drawCircle(cx, cy, stoneR, whitePaint)
                    canvas.drawCircle(cx, cy, stoneR, whiteEdgePaint)
                }
            }
        }
        if (lastRow in 0 until size && lastCol in 0 until size) {
            val cx = originX + lastCol * cell
            val cy = originY + lastRow * cell
            val r = stoneR * (0.35f + 0.15f * pulse.coerceIn(0.85f, 1.15f))
            canvas.drawCircle(cx, cy, r, markPaint)
        }
    }

    override fun onTouchEvent(event: MotionEvent): Boolean {
        if (!interactive || event.action != MotionEvent.ACTION_UP) {
            return interactive
        }
        val col = floor(((event.x - originX) / cell) + 0.5f).toInt()
        val row = floor(((event.y - originY) / cell) + 0.5f).toInt()
        if (row in 0 until size && col in 0 until size && board[row][col] == '0') {
            listener?.onCellTap(row, col)
        }
        return true
    }

    private fun dp(v: Float) = v * resources.displayMetrics.density
}
