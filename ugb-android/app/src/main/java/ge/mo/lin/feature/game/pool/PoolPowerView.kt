package ge.mo.lin.feature.game.pool

import android.annotation.SuppressLint
import android.content.Context
import android.graphics.Bitmap
import android.graphics.BitmapFactory
import android.graphics.Canvas
import android.graphics.Color
import android.graphics.LinearGradient
import android.graphics.Paint
import android.graphics.RectF
import android.graphics.Shader
import android.util.AttributeSet
import android.view.HapticFeedbackConstants
import android.view.MotionEvent
import android.view.View
import ge.mo.lin.R
import kotlin.math.max
import kotlin.math.min

/**
 * 竖向力度杆（左手拇指位）：按住往下拉 = 球杆后拉蓄力，松手 = 出杆；拉回顶部松手 = 取消。
 *
 * - 力度条是一道带刻度的凹槽，填充色绿→黄→红；槽里放一根真实球杆贴图，拉得越多杆越往下；
 * - 只负责手势和绘制，力度/出杆通过回调交给 Activity → 仓库。
 */
class PoolPowerView @JvmOverloads constructor(
    context: Context,
    attrs: AttributeSet? = null,
) : View(context, attrs) {

    /** 拖动中力度变化（0..100）。 */
    var onPowerChanged: ((Int) -> Unit)? = null

    /** 松手出杆（力度 0..100）；返回 false 表示没打出去（不在自己回合等），控件回弹。 */
    var onRelease: ((Int) -> Boolean)? = null

    private val density = resources.displayMetrics.density
    private var power = 0f
    private var dragging = false
    private var downY = 0f
    private var lastHapticStep = -1

    private val trackRect = RectF()
    private val fillRect = RectF()
    private val trackPaint = Paint(Paint.ANTI_ALIAS_FLAG)
    private val trackStroke = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        style = Paint.Style.STROKE
        strokeWidth = 1.2f * density
        color = Color.argb(150, 224, 182, 94)
    }
    private val fillPaint = Paint(Paint.ANTI_ALIAS_FLAG)
    private val tickPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        color = Color.argb(90, 255, 240, 210)
        strokeWidth = 1f * density
    }
    private val textPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        color = Color.rgb(240, 222, 186)
        textAlign = Paint.Align.CENTER
        textSize = android.util.TypedValue.applyDimension(android.util.TypedValue.COMPLEX_UNIT_SP, 11f, resources.displayMetrics)
        isFakeBoldText = true
    }
    private val hintPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        color = Color.argb(170, 240, 222, 186)
        textAlign = Paint.Align.CENTER
        textSize = android.util.TypedValue.applyDimension(android.util.TypedValue.COMPLEX_UNIT_SP, 9f, resources.displayMetrics)
    }
    private val cuePaint = Paint(Paint.FILTER_BITMAP_FLAG or Paint.ANTI_ALIAS_FLAG)
    private val cueDst = RectF()
    private var cue: Bitmap? = null

    init {
        isClickable = true
        isHapticFeedbackEnabled = true
        contentDescription = context.getString(R.string.pool_power_desc)
        cue = runCatching {
            BitmapFactory.decodeResource(
                resources,
                R.drawable.pool_cue,
                BitmapFactory.Options().apply { inScaled = false },
            )
        }.getOrNull()
    }

    fun powerPercent(): Int = (power * 100f).toInt()

    override fun setEnabled(enabled: Boolean) {
        super.setEnabled(enabled)
        if (!enabled && dragging) {
            dragging = false
            power = 0f
        }
        alpha = if (enabled) 1f else 0.45f
        invalidate()
    }

    override fun onSizeChanged(w: Int, h: Int, oldw: Int, oldh: Int) {
        val labelH = 30f * density
        val trackW = min(w * 0.62f, 34f * density)
        val left = (w - trackW) / 2f
        trackRect.set(left, labelH, left + trackW, h - 18f * density)
        trackPaint.shader = LinearGradient(
            trackRect.left, 0f, trackRect.right, 0f,
            intArrayOf(Color.rgb(20, 16, 11), Color.rgb(46, 37, 26), Color.rgb(20, 16, 11)),
            null,
            Shader.TileMode.CLAMP,
        )
        fillPaint.shader = LinearGradient(
            0f, trackRect.top, 0f, trackRect.bottom,
            intArrayOf(Color.rgb(87, 198, 91), Color.rgb(232, 212, 77), Color.rgb(224, 82, 82)),
            floatArrayOf(0f, 0.55f, 1f),
            Shader.TileMode.CLAMP,
        )
    }

    override fun onDraw(canvas: Canvas) {
        val r = trackRect.width() / 2f
        canvas.drawRoundRect(trackRect, r, r, trackPaint)
        // 力度填充：从顶部往下长
        if (power > 0f) {
            val bottom = trackRect.top + (trackRect.height()) * power
            fillRect.set(trackRect.left + 3f * density, trackRect.top + 3f * density, trackRect.right - 3f * density, max(trackRect.top + 3f * density + 1f, bottom - 3f * density))
            val fr = fillRect.width() / 2f
            canvas.save()
            canvas.clipRect(fillRect)
            fillPaint.alpha = 210
            canvas.drawRoundRect(fillRect, fr, fr, fillPaint)
            canvas.restore()
        }
        // 刻度：每 10%
        for (i in 1 until 10) {
            val y = trackRect.top + trackRect.height() * i / 10f
            val inset = if (i == 5) 4f * density else 8f * density
            canvas.drawLine(trackRect.left + inset, y, trackRect.right - inset, y, tickPaint)
        }
        canvas.drawRoundRect(trackRect, r, r, trackStroke)
        // 槽内球杆：杆头朝上，随力度往下移
        cue?.let { bmp ->
            val cueW = trackRect.width() * 0.34f
            val scale = cueW / bmp.width
            val cueH = bmp.height * scale
            val top = trackRect.top + 6f * density + trackRect.height() * 0.78f * power
            cueDst.set(trackRect.centerX() - cueW / 2f, top, trackRect.centerX() + cueW / 2f, top + cueH)
            canvas.save()
            canvas.clipRect(trackRect.left, trackRect.top + 2f * density, trackRect.right, trackRect.bottom - 2f * density)
            canvas.drawBitmap(bmp, null, cueDst, cuePaint)
            canvas.restore()
        }
        val label = if (dragging) "${powerPercent()}%" else context.getString(R.string.pool_power_short)
        canvas.drawText(label, width / 2f, 18f * density, textPaint)
        canvas.drawText(context.getString(R.string.pool_power_pull_hint), width / 2f, height - 5f * density, hintPaint)
    }

    @SuppressLint("ClickableViewAccessibility")
    override fun onTouchEvent(event: MotionEvent): Boolean {
        if (!isEnabled) return false
        when (event.actionMasked) {
            MotionEvent.ACTION_DOWN -> {
                dragging = true
                downY = event.y
                lastHapticStep = 0
                parent?.requestDisallowInterceptTouchEvent(true)
                updatePower(event.y)
                return true
            }
            MotionEvent.ACTION_MOVE -> {
                if (!dragging) return false
                updatePower(event.y)
                return true
            }
            MotionEvent.ACTION_UP -> {
                if (!dragging) return false
                dragging = false
                val p = powerPercent()
                if (p >= MIN_SHOOT_PERCENT) {
                    performHapticFeedback(HapticFeedbackConstants.VIRTUAL_KEY)
                    onRelease?.invoke(p)
                }
                power = 0f
                invalidate()
                return true
            }
            MotionEvent.ACTION_CANCEL -> {
                dragging = false
                power = 0f
                invalidate()
                return true
            }
        }
        return false
    }

    /** 手指相对按下点往下拉的距离 → 力度；拉满一整条槽 = 100%。 */
    private fun updatePower(y: Float) {
        val travel = (trackRect.height() * 0.92f).coerceAtLeast(1f)
        power = ((y - downY) / travel).coerceIn(0f, 1f)
        val step = (power * 10f).toInt()
        if (step != lastHapticStep) {
            lastHapticStep = step
            if (step > 0) performHapticFeedback(HapticFeedbackConstants.CLOCK_TICK)
        }
        onPowerChanged?.invoke(powerPercent())
        invalidate()
    }

    override fun onDetachedFromWindow() {
        super.onDetachedFromWindow()
        cue?.recycle()
        cue = null
    }

    companion object {
        /** 低于这个力度松手视为取消（拉回去了）。 */
        private const val MIN_SHOOT_PERCENT = 3
    }
}
