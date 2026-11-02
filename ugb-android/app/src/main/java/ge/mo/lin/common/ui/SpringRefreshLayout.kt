package ge.mo.lin.common.ui

import android.animation.ValueAnimator
import android.content.Context
import android.graphics.Canvas
import android.graphics.Paint
import android.os.SystemClock
import android.util.AttributeSet
import android.view.MotionEvent
import android.view.View
import android.view.ViewConfiguration
import android.view.ViewGroup
import android.widget.FrameLayout
import kotlin.math.abs

/** In-page request indicator. Content always keeps its measured position. */
class SpringRefreshLayout @JvmOverloads constructor(context: Context, attrs: AttributeSet? = null) : FrameLayout(context, attrs) {
    private val density = resources.displayMetrics.density
    private val paint = Paint(Paint.ANTI_ALIAS_FLAG)
    private val slop = ViewConfiguration.get(context).scaledTouchSlop
    private var startX = 0f
    private var startY = 0f
    private var dragging = false
    private var offset = 0f
    private var refreshListener: (() -> Unit)? = null
    private var spring: ValueAnimator? = null
    private var spinner: ValueAnimator? = null
    private var spin = 0f
    private var label = "下拉刷新"
    private var accent = 0xFF9871CF.toInt()
    private var detached = false
    private var finishing = false
    private var completionLabel = "已是最新"
    private var active = false
    /** Fixed chrome stays above the refresh gap; supplied in this view's coordinates. */
    var indicatorInsetTopPx: Int = 0
        set(value) {
            val next = value.coerceAtLeast(0)
            if (field != next) { field = next; invalidate() }
        }
    private val settle = Runnable {
        if (!detached) {
            active = false
            finishing = false
            spinner?.cancel(); spinner = null
            label = completionLabel
            animateOffset(0f)
        }
    }
    var isRefreshing: Boolean
        get() = active
        set(value) {
            if (!value) { finishRefresh(); return }
            if (active || detached) return
            active = true
            finishing = false
            removeCallbacks(settle)
            if (value) {
                label = "正在刷新…"
                animateOffset(60 * density)
                spinner?.cancel()
                spinner = ValueAnimator.ofFloat(0f, 360f).apply {
                    duration = 900; repeatCount = ValueAnimator.INFINITE
                    interpolator = android.view.animation.LinearInterpolator()
                    addUpdateListener { spin = it.animatedValue as Float; invalidate() }; start()
                }
            }
        }

    init { setWillNotDraw(false); setBackgroundColor(android.graphics.Color.TRANSPARENT); clipChildren = true }
    fun setOnRefreshListener(listener: () -> Unit) { refreshListener = listener }
    fun setColorSchemeResources(vararg colors: Int) { if (colors.isNotEmpty()) accent = androidx.core.content.ContextCompat.getColor(context, colors[0]) }
    fun finishRefresh(success: Boolean = true, newContent: Boolean = false) {
        if (!active || detached || finishing) return
        finishing = true
        completionLabel = when { !success -> "刷新失败，请重试"; newContent -> "已更新"; else -> "已是最新" }
        removeCallbacks(settle)
        settle.run()
    }
    private fun canScrollUp(view: View): Boolean {
        if (view.visibility != View.VISIBLE) return false
        if (view.canScrollVertically(-1)) return true
        if (view is com.google.android.material.appbar.AppBarLayout && view.top < 0) return true
        return view is ViewGroup && (0 until view.childCount).any { canScrollUp(view.getChildAt(it)) }
    }
    override fun onInterceptTouchEvent(event: MotionEvent): Boolean {
        if (!isEnabled || refreshListener == null || isRefreshing) return false
        when (event.actionMasked) {
            MotionEvent.ACTION_DOWN -> { startX = event.x; startY = event.y; dragging = false }
            MotionEvent.ACTION_MOVE -> {
                val dy = event.y - startY
                if (dy > slop && dy > abs(event.x - startX) * 1.2f && childCount > 0 && !canScrollUp(getChildAt(0))) {
                    spring?.cancel(); returnFrame?.let(::removeCallbacks); returnFrame = null; dragging = true; parent?.requestDisallowInterceptTouchEvent(true); return true
                }
            }
            MotionEvent.ACTION_CANCEL, MotionEvent.ACTION_UP -> dragging = false
        }
        return false
    }
    override fun onTouchEvent(event: MotionEvent): Boolean {
        if (!dragging) return super.onTouchEvent(event)
        when (event.actionMasked) {
            MotionEvent.ACTION_MOVE -> {
                val raw = (event.y - startY).coerceAtLeast(0f)
                applyOffset((raw * .5f / (1f + raw / (height.coerceAtLeast(1) * .8f))).coerceAtMost(150 * density))
                label = if (offset >= 70 * density) "松手刷新" else "下拉刷新"
            }
            MotionEvent.ACTION_UP -> {
                dragging = false
                if (offset >= 70 * density) { isRefreshing = true; refreshListener?.invoke() } else animateOffset(0f)
                parent?.requestDisallowInterceptTouchEvent(false)
            }
            MotionEvent.ACTION_CANCEL, MotionEvent.ACTION_POINTER_DOWN -> {
                dragging = false; animateOffset(0f); parent?.requestDisallowInterceptTouchEvent(false)
            }
        }
        return true
    }
    private fun applyOffset(value: Float) { offset = value.coerceAtLeast(0f); if (childCount > 0) getChildAt(0).translationY = 0f; invalidate() }
    private var returnFrame: Runnable? = null
    private fun animateOffset(target: Float) {
        spring?.cancel()
        returnFrame?.let(::removeCallbacks)
        var velocity = 0f
        var last = SystemClock.uptimeMillis()
        val frame = object : Runnable {
            override fun run() {
                if (detached || dragging) return
                val now = SystemClock.uptimeMillis()
                val dt = ((now-last)/1000f).coerceIn(.001f,.032f); last = now
                velocity += ((target-offset)*240f - velocity*30f)*dt
                applyOffset(offset + velocity*dt)
                if (abs(offset-target) < .25f*density && abs(velocity) < density) {
                    applyOffset(target); returnFrame = null
                } else postOnAnimation(this)
            }
        }
        returnFrame = frame; postOnAnimation(frame)
    }
    override fun dispatchDraw(canvas: Canvas) {
        super.dispatchDraw(canvas)
        if (offset <= 1) return
        val cy = indicatorInsetTopPx + offset / 2
        paint.textSize = 13 * resources.displayMetrics.scaledDensity
        paint.typeface = android.graphics.Typeface.create("sans-serif-medium", android.graphics.Typeface.NORMAL)
        paint.textAlign = Paint.Align.LEFT
        val metrics = paint.fontMetrics
        val iconSize = 24 * density
        val gap = 10 * density
        val contentWidth = iconSize + gap + paint.measureText(label)
        val pillWidth = contentWidth + 36 * density
        val pillHeight = maxOf(44 * density, metrics.descent - metrics.ascent + 20 * density)
        val left = (width - pillWidth) / 2f
        val contentLeft = (width - contentWidth) / 2f
        val cx = contentLeft + iconSize / 2f
        paint.style = Paint.Style.FILL; paint.color = 0xF5FCFAFF.toInt()
        canvas.drawRoundRect(left, cy - pillHeight/2, left + pillWidth, cy + pillHeight/2, pillHeight/2, pillHeight/2, paint)
        paint.style = Paint.Style.STROKE; paint.strokeWidth = density; paint.color = 0xFFE9E3F2.toInt()
        canvas.drawRoundRect(left, cy - pillHeight/2, left + pillWidth, cy + pillHeight/2, pillHeight/2, pillHeight/2, paint)
        paint.color = accent; paint.strokeWidth = 2 * density; paint.style = Paint.Style.STROKE
        paint.strokeCap = Paint.Cap.ROUND
        canvas.save(); canvas.rotate(if (isRefreshing) spin else offset / (70 * density) * 180, cx, cy)
        canvas.drawArc(cx - 10*density, cy - 10*density, cx + 10*density, cy + 10*density, -70f, if (isRefreshing) 260f else 300f, false, paint)
        if (!isRefreshing) { canvas.drawLine(cx + 9*density, cy + 4*density, cx + 12*density, cy - 2*density, paint); canvas.drawLine(cx + 12*density, cy - 2*density, cx + 5*density, cy - 2*density, paint) }
        canvas.restore(); paint.style = Paint.Style.FILL
        canvas.drawText(label, contentLeft + iconSize + gap, cy - (metrics.ascent + metrics.descent)/2, paint)
    }
    override fun onDetachedFromWindow() {
        detached = true
        removeCallbacks(settle); returnFrame?.let(::removeCallbacks); returnFrame = null; spring?.cancel(); spinner?.cancel(); spring = null; spinner = null
        active = false; finishing = false; dragging = false; applyOffset(0f)
        super.onDetachedFromWindow()
    }
    override fun onAttachedToWindow() { super.onAttachedToWindow(); detached = false }
}
