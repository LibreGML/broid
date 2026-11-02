package ge.mo.lin.feature.message

import android.animation.Animator
import android.animation.AnimatorListenerAdapter
import android.animation.ValueAnimator
import android.content.Context
import android.graphics.*
import android.util.AttributeSet
import android.view.View
import android.view.MotionEvent
import android.view.VelocityTracker
import android.view.ViewConfiguration
import android.view.animation.DecelerateInterpolator
import android.view.animation.LinearInterpolator
import android.widget.FrameLayout
import kotlinx.coroutines.suspendCancellableCoroutine
import kotlin.coroutines.resume
import kotlin.math.*

/** Real avatar nodes projected from a Fibonacci sphere, with depth-sorted rendering. */
class FateWheelView @JvmOverloads constructor(context: Context, attrs: AttributeSet? = null, style: Int = 0) : FrameLayout(context, attrs, style) {
    private data class Point(val x: Float, val y: Float, val z: Float)
    private var yaw = 0f
    private var pitch = .18f
    private var motion: ValueAnimator? = null
    private var autoSpinRequested = false
    private val paint = Paint(Paint.ANTI_ALIAS_FLAG)
    private var glowShader: Shader? = null
    private var surfaceShader: Shader? = null
    private var rimShader: Shader? = null
    private val sphereClip = Path()
    private val sphereGrid = Path()
    private var points = emptyList<Point>()
    private var focus = -1
    private val dp = resources.displayMetrics.density
    private val touchSlop = ViewConfiguration.get(context).scaledTouchSlop
    private var rotationEnabled = true
    private var settling = false
    private var tracking = false
    private var dragging = false
    private var activePointer = MotionEvent.INVALID_POINTER_ID
    private var downX = 0f
    private var downY = 0f
    private var lastX = 0f
    private var lastY = 0f
    private var resumeAutoSpin = false
    private var velocity: VelocityTracker? = null

    init {
        setWillNotDraw(false)
        // 头像不溢出到底栏；星球舞台由外层 FrameLayout 保证完整可见
        clipChildren = true
        clipToPadding = true
    }

    fun startSpin(matching: Boolean = false) {
        stopSpin()
        autoSpinRequested = !matching
        val start = yaw
        motion = ValueAnimator.ofFloat(start, start + (PI * 2).toFloat()).apply {
            duration = if (matching) 2600L else 42000L
            repeatCount = ValueAnimator.INFINITE
            interpolator = LinearInterpolator()
            addUpdateListener { yaw = it.animatedValue as Float; project() }
            start()
        }
    }

    fun stopSpin() { motion?.cancel(); motion = null; autoSpinRequested = false }

    fun setRotationEnabled(enabled: Boolean) {
        rotationEnabled = enabled
        if (!enabled && tracking) finishGesture(allowInertia = false, resume = false)
    }

    private fun beginGesture(event: MotionEvent): Boolean {
        if (!rotationEnabled || settling || childCount == 0) return false
        val radius = min(width, height) * .49f
        if (hypot(event.x - width / 2f, event.y - height / 2f) > radius) return false
        tracking = true
        dragging = false
        activePointer = event.getPointerId(0)
        downX = event.x; downY = event.y
        lastX = downX; lastY = downY
        resumeAutoSpin = autoSpinRequested
        stopSpin()
        velocity?.recycle()
        velocity = VelocityTracker.obtain().also { it.addMovement(event) }
        // Reserve gestures starting on the planet; scrolling outside it remains native.
        parent?.requestDisallowInterceptTouchEvent(true)
        return true
    }

    override fun onInterceptTouchEvent(event: MotionEvent): Boolean {
        when (event.actionMasked) {
            MotionEvent.ACTION_DOWN -> beginGesture(event)
            MotionEvent.ACTION_MOVE -> if (tracking) {
                val index = event.findPointerIndex(activePointer)
                if (index >= 0 && hypot(event.getX(index) - downX, event.getY(index) - downY) > touchSlop) {
                    dragging = true
                    // ViewGroup delivers CANCEL to the avatar that received DOWN.
                    return true
                }
                velocity?.addMovement(event)
            }
            MotionEvent.ACTION_UP, MotionEvent.ACTION_CANCEL -> if (tracking) {
                finishGesture(allowInertia = false)
            }
            MotionEvent.ACTION_POINTER_UP -> if (tracking) replacePointer(event)
        }
        return false
    }

    override fun onTouchEvent(event: MotionEvent): Boolean {
        if (!rotationEnabled || settling) return false
        if (event.actionMasked == MotionEvent.ACTION_DOWN) {
            return tracking || beginGesture(event)
        }
        if (!tracking) return false
        velocity?.addMovement(event)
        when (event.actionMasked) {
            MotionEvent.ACTION_MOVE -> {
                val index = event.findPointerIndex(activePointer)
                if (index < 0) { finishGesture(allowInertia = false); return true }
                val x = event.getX(index)
                val y = event.getY(index)
                if (!dragging && hypot(x - downX, y - downY) > touchSlop) dragging = true
                if (dragging) {
                    val sensitivity = (PI * 2).toFloat() / min(width, height).coerceAtLeast(1)
                    yaw = (yaw + (x - lastX) * sensitivity) % (PI * 2).toFloat()
                    pitch = (pitch - (y - lastY) * sensitivity).coerceIn(-1.45f, 1.45f)
                    lastX = x; lastY = y
                    project()
                }
            }
            MotionEvent.ACTION_POINTER_UP -> {
                replacePointer(event)
            }
            MotionEvent.ACTION_UP -> {
                if (!dragging) performClick()
                finishGesture(allowInertia = dragging)
            }
            MotionEvent.ACTION_CANCEL -> finishGesture(allowInertia = false)
        }
        return true
    }

    override fun performClick(): Boolean { super.performClick(); return true }

    private fun replacePointer(event: MotionEvent) {
        if (event.getPointerId(event.actionIndex) == activePointer && event.pointerCount > 1) {
            val replacement = if (event.actionIndex == 0) 1 else 0
            activePointer = event.getPointerId(replacement)
            lastX = event.getX(replacement); lastY = event.getY(replacement)
            downX = lastX; downY = lastY
            velocity?.clear()
        }
    }

    private fun finishGesture(allowInertia: Boolean, resume: Boolean = true) {
        val auto = resume && resumeAutoSpin
        velocity?.computeCurrentVelocity(1000, 2400f * dp)
        val sensitivity = (PI * 2).toFloat() / min(width, height).coerceAtLeast(1)
        val dx = (velocity?.getXVelocity(activePointer) ?: 0f) * sensitivity * .16f
        val dy = (velocity?.getYVelocity(activePointer) ?: 0f) * sensitivity * .16f
        velocity?.recycle(); velocity = null
        tracking = false; dragging = false
        activePointer = MotionEvent.INVALID_POINTER_ID
        resumeAutoSpin = false
        parent?.requestDisallowInterceptTouchEvent(false)
        if (allowInertia && rotationEnabled && !settling) {
            val fromYaw = yaw
            val fromPitch = pitch
            val animator = ValueAnimator.ofFloat(0f, 1f).apply {
                duration = 650L
                interpolator = DecelerateInterpolator(2f)
                addUpdateListener {
                    val t = it.animatedValue as Float
                    yaw = fromYaw + dx * t
                    pitch = (fromPitch - dy * t).coerceIn(-1.45f, 1.45f)
                    project()
                }
                addListener(object : AnimatorListenerAdapter() {
                    private var cancelled = false
                    override fun onAnimationCancel(animation: Animator) { cancelled = true }
                    override fun onAnimationEnd(animation: Animator) {
                        if (!cancelled && auto && rotationEnabled && !settling && isAttachedToWindow) startSpin()
                    }
                })
            }
            motion = animator
            autoSpinRequested = auto
            animator.start()
        } else if (auto && rotationEnabled && !settling && isAttachedToWindow) startSpin()
    }

    suspend fun settleOn(index: Int) = suspendCancellableCoroutine<Unit> { continuation ->
        stopSpin()
        if (index !in points.indices) { continuation.resume(Unit); return@suspendCancellableCoroutine }
        settling = true
        focus = index
        val p = points[index]
        val turn = (PI * 2).toFloat()
        val desired = atan2(-p.x, p.z)
        val delta = ((desired - yaw) % turn + turn) % turn
        val targetPitch = atan2(p.y, sqrt(p.x * p.x + p.z * p.z))
        val startYaw = yaw
        val startPitch = pitch
        val animator = ValueAnimator.ofFloat(0f, 1f).apply {
            duration = 1800L
            interpolator = DecelerateInterpolator(1.8f)
            addUpdateListener {
                val t = it.animatedValue as Float
                yaw = startYaw + (turn + delta) * t
                pitch = startPitch + (targetPitch - startPitch) * t
                project()
            }
            addListener(object : AnimatorListenerAdapter() {
                override fun onAnimationEnd(animation: Animator) {
                    settling = false
                    if (continuation.isActive) continuation.resume(Unit)
                }
            })
        }
        motion = animator
        continuation.invokeOnCancellation { animator.cancel() }
        animator.start()
    }

    fun select(index: Int) { focus = index; project() }

    override fun onSizeChanged(w: Int, h: Int, oldw: Int, oldh: Int) {
        super.onSizeChanged(w, h, oldw, oldh)
        val cx = w / 2f
        val cy = h / 2f
        val radius = min(w, h) * .37f
        if (radius <= 0f) return
        glowShader = RadialGradient(cx, cy, radius * 1.35f,
            intArrayOf(Color.argb(32, 103, 240, 217), Color.TRANSPARENT), null, Shader.TileMode.CLAMP)
        surfaceShader = RadialGradient(cx - radius * .38f, cy - radius * .42f, radius * 1.68f,
            intArrayOf(Color.argb(155, 50, 112, 124), Color.argb(195, 26, 58, 87), Color.argb(225, 14, 27, 54)),
            floatArrayOf(0f, .46f, 1f), Shader.TileMode.CLAMP)
        rimShader = RadialGradient(cx, cy, radius,
            intArrayOf(Color.TRANSPARENT, Color.argb(4, 113, 241, 220), Color.argb(70, 125, 240, 218)),
            floatArrayOf(0f, .86f, 1f), Shader.TileMode.CLAMP)
        sphereClip.reset()
        sphereClip.addCircle(cx, cy, radius, Path.Direction.CW)
        sphereGrid.reset()
        // Geographic hints stay deliberately quiet behind the real avatar layer.
        for (ratio in floatArrayOf(.25f, .6f, .88f)) {
            sphereGrid.addOval(cx - radius * ratio, cy - radius, cx + radius * ratio, cy + radius, Path.Direction.CW)
        }
        for (latitude in floatArrayOf(-.52f, 0f, .52f)) {
            val halfWidth = radius * sqrt(1f - latitude * latitude)
            val y = cy + radius * latitude
            sphereGrid.addOval(cx - halfWidth, y - radius * .19f, cx + halfWidth, y + radius * .19f, Path.Direction.CW)
        }
    }

    override fun onLayout(changed: Boolean, left: Int, top: Int, right: Int, bottom: Int) {
        for (i in 0 until childCount) {
            val child = getChildAt(i)
            val w = child.measuredWidth
            val h = child.measuredHeight
            child.layout((width-w)/2, (height-h)/2, (width+w)/2, (height+h)/2)
        }
        if (points.size != childCount) {
            points = List(childCount) { i ->
                val y = 1f - 2f * (i + .5f) / childCount
                val radius = sqrt(1f-y*y)
                val angle = i * (PI * (3-sqrt(5.0))).toFloat()
                Point(radius*cos(angle), y, radius*sin(angle))
            }
        }
        project()
    }

    private fun project() {
        // 投影半径按舞台可用空间扣掉头像半径，保证整球+头像不溢出、不被底栏遮盖。
        val dense = childCount >= 24
        val avatarHalf = ((0 until childCount).maxOfOrNull { getChildAt(it)?.measuredWidth ?: 0 } ?: 0) / 2f
        val maxPerspective = 3.6f / 2.6f // depth 逼近 +1 时
        val maxScale = (if (dense) .72f else .62f).let { floor -> (floor + (1f - floor)) * maxPerspective }
        val pad = 4f * dp + avatarHalf * maxScale
        val fit = (min(width, height) / 2f - pad).coerceAtLeast(48f * dp)
        val wish = min(width, height) * if (dense) .38f else .35f
        val radius = min(wish, fit)
        val alphaFloor = if (dense) .55f else .38f
        val scaleFloor = if (dense) .72f else .62f
        for (i in points.indices) {
            val p = points[i]
            val x = p.x*cos(yaw)+p.z*sin(yaw)
            val z = -p.x*sin(yaw)+p.z*cos(yaw)
            val y = p.y*cos(pitch)-z*sin(pitch)
            val depth = p.y*sin(pitch)+z*cos(pitch)
            val perspective = 3.6f/(3.6f-depth)
            val child = getChildAt(i) ?: continue
            child.translationX = x*radius*perspective
            child.translationY = y*radius*perspective
            val scale = (scaleFloor + (1f - scaleFloor) * (depth + 1) / 2) * perspective
            child.scaleX = scale
            child.scaleY = scale
            child.alpha = alphaFloor + (1f - alphaFloor) * (depth + 1) / 2
            child.translationZ = (depth+1)*12*dp
            child.isSelected = i == focus
        }
        invalidate()
    }

    override fun onDraw(canvas: Canvas) {
        super.onDraw(canvas)
        val cx = width/2f
        val cy = height/2f
        val radius = min(width,height)*.37f
        paint.style = Paint.Style.FILL
        paint.color = Color.WHITE
        paint.shader = glowShader
        canvas.drawCircle(cx,cy,radius*1.35f,paint)
        paint.shader = surfaceShader
        canvas.drawCircle(cx,cy,radius,paint)
        paint.shader = rimShader
        canvas.drawCircle(cx,cy,radius,paint)
        paint.shader = null
        paint.style = Paint.Style.STROKE
        paint.strokeWidth = .65f * dp
        paint.color = Color.argb(28, 137, 232, 219)
        canvas.save()
        canvas.clipPath(sphereClip)
        canvas.rotate(-14f + sin(yaw) * 4f, cx, cy)
        canvas.drawPath(sphereGrid, paint)
        canvas.restore()
        paint.color = Color.argb(55, 154, 241, 225)
        canvas.drawCircle(cx, cy, radius, paint)
        paint.strokeWidth = dp
        paint.color = Color.argb(42,138,208,231)
        canvas.save()
        canvas.rotate(-24f,cx,cy)
        canvas.drawOval(cx-radius*1.17f,cy-radius*.36f,cx+radius*1.17f,cy+radius*.36f,paint)
        canvas.rotate(68f,cx,cy)
        canvas.drawOval(cx-radius*1.08f,cy-radius*.65f,cx+radius*1.08f,cy+radius*.65f,paint)
        canvas.restore()
        paint.style = Paint.Style.FILL
        for (i in 0..37) {
            val x = ((i*137+29)%997)/997f*width
            val y = ((i*229+71)%991)/991f*height
            paint.color = Color.argb(45+(i%4)*20,174,226,244)
            canvas.drawCircle(x,y,if(i%5==0) 1.5f*dp else .7f*dp,paint)
        }
    }

    override fun onDetachedFromWindow() {
        if (tracking) finishGesture(allowInertia = false, resume = false)
        stopSpin()
        super.onDetachedFromWindow()
    }
}
