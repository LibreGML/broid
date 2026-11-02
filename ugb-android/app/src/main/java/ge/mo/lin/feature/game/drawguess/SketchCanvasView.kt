package ge.mo.lin.feature.game.drawguess

import android.content.Context
import android.graphics.Canvas
import android.graphics.Paint
import android.graphics.Path
import android.util.AttributeSet
import android.view.MotionEvent
import android.view.View
import android.view.ViewConfiguration
import ge.mo.lin.common.network.DrawGuessStroke
import ge.mo.lin.common.network.DrawGuessStrokePoint
import kotlin.math.hypot

class SketchCanvasView @JvmOverloads constructor(
    context: Context,
    attrs: AttributeSet? = null,
) : View(context, attrs) {

    interface Listener {
        fun onStrokeFinished(stroke: DrawGuessStroke)
    }

    var listener: Listener? = null
    var drawable: Boolean = false
        set(value) {
            if (field == value) return
            field = value
            if (!value) {
                current.reset()
                currentPoints.clear()
                invalidate()
            }
        }

    private val strokes = mutableListOf<DrawGuessStroke>()
    private var nextSeq = 1
    private val current = Path()
    private val currentPoints = mutableListOf<DrawGuessStrokePoint>()
    private var inkColor = 0xFF1A237E.toInt()
    private var inkWidthDp = 4.2f
    private val touchSlop = ViewConfiguration.get(context).scaledTouchSlop.toFloat()

    private val strokePaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        style = Paint.Style.STROKE
        strokeJoin = Paint.Join.ROUND
        strokeCap = Paint.Cap.ROUND
    }
    private val bgPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply { color = 0xFFFFFBF7.toInt() }
    private val gridPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        style = Paint.Style.STROKE
        strokeWidth = dp(1f)
        color = 0x147C3AED
    }

    fun setInkColor(color: Int) {
        inkColor = color
    }

    fun setInkWidth(dpWidth: Float) {
        inkWidthDp = dpWidth.coerceIn(2f, 14f)
    }

    fun resetCanvas(clearRemote: Boolean = true) {
        if (clearRemote) strokes.clear()
        current.reset()
        currentPoints.clear()
        nextSeq = 1
        for (s in strokes) {
            if (s.seq >= nextSeq) nextSeq = s.seq + 1
        }
        invalidate()
    }

    fun removeStroke(seq: Int) {
        if (strokes.removeAll { it.seq == seq }) {
            nextSeq = (strokes.maxOfOrNull { it.seq } ?: 0) + 1
            invalidate()
        }
    }

    fun appendRemote(batch: List<DrawGuessStroke>) {
        var changed = false
        for (s in batch) {
            if (strokes.none { it.seq == s.seq }) {
                strokes.add(s)
                if (s.seq >= nextSeq) nextSeq = s.seq + 1
                changed = true
            }
        }
        if (changed) {
            strokes.sortBy { it.seq }
            invalidate()
        }
    }

    fun replaceAll(all: List<DrawGuessStroke>) {
        strokes.clear()
        strokes.addAll(all.sortedBy { it.seq })
        nextSeq = (all.maxOfOrNull { it.seq } ?: 0) + 1
        invalidate()
    }

    override fun onDraw(canvas: Canvas) {
        canvas.drawRect(0f, 0f, width.toFloat(), height.toFloat(), bgPaint)
        val step = dp(28f)
        var x = step
        while (x < width) {
            canvas.drawLine(x, 0f, x, height.toFloat(), gridPaint)
            x += step
        }
        var y = step
        while (y < height) {
            canvas.drawLine(0f, y, width.toFloat(), y, gridPaint)
            y += step
        }
        for (s in strokes) drawStroke(canvas, s)
        if (!current.isEmpty) {
            strokePaint.color = inkColor
            strokePaint.strokeWidth = dp(inkWidthDp)
            canvas.drawPath(current, strokePaint)
        }
    }

    override fun onTouchEvent(event: MotionEvent): Boolean {
        if (!drawable || width <= 0 || height <= 0) return false
        parent?.requestDisallowInterceptTouchEvent(true)
        val nx = (event.x / width).toDouble().coerceIn(0.0, 1.0)
        val ny = (event.y / height).toDouble().coerceIn(0.0, 1.0)
        when (event.actionMasked) {
            MotionEvent.ACTION_DOWN -> {
                current.reset()
                currentPoints.clear()
                current.moveTo(event.x, event.y)
                currentPoints.add(DrawGuessStrokePoint(nx, ny))
                invalidate()
            }
            MotionEvent.ACTION_MOVE -> {
                val last = currentPoints.lastOrNull()
                if (last != null) {
                    val lx = (last.x * width).toFloat()
                    val ly = (last.y * height).toFloat()
                    if (hypot(event.x - lx, event.y - ly) < touchSlop * 0.35f) {
                        return true
                    }
                }
                if (currentPoints.size >= 240) {
                    // Keep last point so stroke still ends cleanly.
                    return true
                }
                current.lineTo(event.x, event.y)
                currentPoints.add(DrawGuessStrokePoint(nx, ny))
                invalidate()
            }
            MotionEvent.ACTION_UP, MotionEvent.ACTION_CANCEL -> {
                parent?.requestDisallowInterceptTouchEvent(false)
                if (event.actionMasked == MotionEvent.ACTION_UP && currentPoints.size >= 2) {
                    val stroke = DrawGuessStroke(
                        seq = nextSeq++,
                        color = inkColor,
                        width = inkWidthDp.toDouble(),
                        points = downsample(currentPoints),
                    )
                    strokes.add(stroke)
                    listener?.onStrokeFinished(stroke)
                }
                current.reset()
                currentPoints.clear()
                invalidate()
            }
        }
        return true
    }

    private fun downsample(src: List<DrawGuessStrokePoint>): List<DrawGuessStrokePoint> {
        if (src.size <= 128) return src.toList()
        val out = ArrayList<DrawGuessStrokePoint>(128)
        val step = (src.size - 1).toFloat() / 127f
        for (i in 0 until 127) {
            out.add(src[(i * step).toInt().coerceIn(0, src.lastIndex)])
        }
        out.add(src.last())
        return out
    }

    private fun drawStroke(canvas: Canvas, stroke: DrawGuessStroke) {
        if (stroke.points.size < 2 || width <= 0 || height <= 0) return
        val path = Path()
        val first = stroke.points.first()
        path.moveTo((first.x * width).toFloat(), (first.y * height).toFloat())
        for (i in 1 until stroke.points.size) {
            val p = stroke.points[i]
            path.lineTo((p.x * width).toFloat(), (p.y * height).toFloat())
        }
        strokePaint.color = if (stroke.color != 0) stroke.color else 0xFF1A237E.toInt()
        val w = stroke.width.takeIf { it > 0 }?.toFloat() ?: 4.2f
        strokePaint.strokeWidth = dp(w.coerceIn(2f, 14f))
        canvas.drawPath(path, strokePaint)
    }

    private fun dp(v: Float) = v * resources.displayMetrics.density
}
