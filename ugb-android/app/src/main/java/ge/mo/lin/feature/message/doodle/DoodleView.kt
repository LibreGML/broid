package ge.mo.lin.feature.message.doodle

import android.annotation.SuppressLint
import android.content.Context
import android.graphics.Bitmap
import android.graphics.Canvas
import android.graphics.Color
import android.graphics.Paint
import android.graphics.Path
import android.util.AttributeSet
import android.view.MotionEvent
import android.view.View
import androidx.annotation.ColorInt
import kotlin.math.abs
import kotlin.math.max
import kotlin.math.roundToInt

/**
 * 私聊「随心涂鸦」画板：白底、圆头笔触，支持撤销 / 清空，导出为位图后走私聊图片消息发送。
 * 纯本地绘制，不涉及「你画我猜」的邀请与笔迹同步。
 */
class DoodleView @JvmOverloads constructor(
    context: Context,
    attrs: AttributeSet? = null,
) : View(context, attrs) {

    private class Stroke(val path: Path, @ColorInt val color: Int, val width: Float)

    private val strokes = ArrayList<Stroke>()
    private var current: Stroke? = null
    private var lastX = 0f
    private var lastY = 0f
    private val density = resources.displayMetrics.density
    private val paint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        style = Paint.Style.STROKE
        strokeCap = Paint.Cap.ROUND
        strokeJoin = Paint.Join.ROUND
    }

    /** 当前笔色，默认黑色。 */
    @ColorInt
    var brushColor: Int = Color.BLACK

    var brushWidthDp: Float = 5f

    /** 画布内容变化（用于刷新撤销/发送按钮状态）。 */
    var onChanged: (() -> Unit)? = null

    val isEmpty: Boolean get() = strokes.isEmpty()

    fun undo() {
        if (strokes.isNotEmpty()) {
            strokes.removeAt(strokes.lastIndex)
            invalidate()
            onChanged?.invoke()
        }
    }

    fun clear() {
        if (strokes.isEmpty()) return
        strokes.clear()
        current = null
        invalidate()
        onChanged?.invoke()
    }

    override fun onDraw(canvas: Canvas) {
        super.onDraw(canvas)
        canvas.drawColor(Color.WHITE)
        for (s in strokes) {
            paint.color = s.color
            paint.strokeWidth = s.width
            canvas.drawPath(s.path, paint)
        }
    }

    @SuppressLint("ClickableViewAccessibility")
    override fun onTouchEvent(event: MotionEvent): Boolean {
        val x = event.x
        val y = event.y
        when (event.actionMasked) {
            MotionEvent.ACTION_DOWN -> {
                // 画布内手势不交给外层 BottomSheet 拖拽
                parent?.requestDisallowInterceptTouchEvent(true)
                val path = Path().apply {
                    moveTo(x, y)
                    // 单击也留下一个圆点
                    lineTo(x + 0.1f, y + 0.1f)
                }
                val stroke = Stroke(path, brushColor, brushWidthDp * density)
                strokes.add(stroke)
                current = stroke
                lastX = x
                lastY = y
                invalidate()
                onChanged?.invoke()
            }
            MotionEvent.ACTION_MOVE -> {
                val s = current ?: return true
                for (i in 0 until event.historySize) {
                    quadTo(s.path, event.getHistoricalX(i), event.getHistoricalY(i))
                }
                quadTo(s.path, x, y)
                invalidate()
            }
            MotionEvent.ACTION_UP, MotionEvent.ACTION_CANCEL -> {
                current?.path?.lineTo(x, y)
                current = null
                parent?.requestDisallowInterceptTouchEvent(false)
                invalidate()
            }
        }
        return true
    }

    private fun quadTo(path: Path, x: Float, y: Float) {
        if (abs(x - lastX) < 1f && abs(y - lastY) < 1f) return
        path.quadTo(lastX, lastY, (x + lastX) / 2f, (y + lastY) / 2f)
        lastX = x
        lastY = y
    }

    /**
     * 导出白底位图；长边按 [maxEdgePx] 等比缩放（默认 1280，兼顾清晰度与上传体积）。
     */
    fun export(maxEdgePx: Int = 1280): Bitmap? {
        if (width <= 0 || height <= 0 || strokes.isEmpty()) return null
        val scale = minOf(1f, maxEdgePx.toFloat() / max(width, height))
        val w = max(1, (width * scale).roundToInt())
        val h = max(1, (height * scale).roundToInt())
        val bmp = Bitmap.createBitmap(w, h, Bitmap.Config.ARGB_8888)
        val canvas = Canvas(bmp)
        canvas.scale(scale, scale)
        draw(canvas)
        return bmp
    }
}
