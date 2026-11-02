package ge.mo.lin.feature.mine

import android.content.Context
import android.graphics.Canvas
import android.graphics.Color
import android.graphics.Matrix
import android.graphics.Paint
import android.graphics.Path
import android.graphics.RectF
import android.os.SystemClock
import android.util.AttributeSet
import android.view.Choreographer
import android.view.MotionEvent
import android.view.View
import android.view.accessibility.AccessibilityNodeInfo
import ge.mo.lin.R
import kotlin.math.abs
import kotlin.math.min

/**
 * Planet inside one continuous ring.
 * Horizontal Y-yaw (surface drifts sideways, light stays put) + matching ring spin.
 * Drag horizontally to yaw; on release auto-spin resumes.
 */
class AboutUniverseView @JvmOverloads constructor(
    context: Context,
    attrs: AttributeSet? = null,
) : View(context, attrs) {
    private val blit = Paint(Paint.FILTER_BITMAP_FLAG)
    private val ringPaint = Paint(Paint.FILTER_BITMAP_FLAG)
    private val tmp = RectF()
    private val ringDst = RectF()
    private val ringMatrix = Matrix()
    private val planetClip = Path()
    private val backHalf = Path()
    private val ringXform = Matrix()
    private val choreographer = Choreographer.getInstance()

    private var readyPoll = 0
    private var worldSpin = 0f
    private var frameMs = 0L
    private var spinning = false
    private var dragging = false
    private var lastTouchX = 0f
    private var activePointerId = MotionEvent.INVALID_POINTER_ID

    private val spinFrame = object : Choreographer.FrameCallback {
        override fun doFrame(frameTimeNanos: Long) {
            if (!spinning || !isAttachedToWindow) return
            if (!dragging && AboutPlanetAssets.isReady()) {
                val now = SystemClock.uptimeMillis()
                if (frameMs == 0L) frameMs = now
                val dt = (now - frameMs).coerceAtMost(48L) / 1000f
                frameMs = now
                worldSpin = normalizeDeg(worldSpin + 360f * dt / TURN_SEC)
                AboutPlanetAssets.requestYaw(worldSpin)
                invalidate()
            } else if (dragging) {
                frameMs = 0L
            } else if (readyPoll < 600) {
                AboutPlanetAssets.prefetch()
                readyPoll++
                invalidate()
            }
            choreographer.postFrameCallback(this)
        }
    }

    companion object {
        private const val RING_TILT = -22f
        private const val RING_OUTER = 2.36f
        private const val RING_SQUASH = 0.26f
        private const val RING_ALPHA = 255
        private const val TURN_SEC = 12f
        private const val DRAG_TURNS_PER_WIDTH = 0.55f
    }

    init {
        setBackgroundColor(Color.TRANSPARENT)
        setLayerType(LAYER_TYPE_NONE, null)
        isClickable = true
        isFocusable = true
        importantForAccessibility = IMPORTANT_FOR_ACCESSIBILITY_YES
        contentDescription = context.getString(R.string.about_universe_description)
        AboutPlanetAssets.prefetch()
    }

    override fun onAttachedToWindow() {
        super.onAttachedToWindow()
        AboutPlanetAssets.prefetch()
        setHasTransientState(true)
        startSpin()
        invalidate()
    }

    override fun onDetachedFromWindow() {
        stopSpin()
        setHasTransientState(false)
        readyPoll = 0
        dragging = false
        super.onDetachedFromWindow()
    }

    override fun onSizeChanged(w: Int, h: Int, oldw: Int, oldh: Int) {
        super.onSizeChanged(w, h, oldw, oldh)
        invalidate()
    }

    override fun onTouchEvent(event: MotionEvent): Boolean {
        when (event.actionMasked) {
            MotionEvent.ACTION_DOWN -> {
                activePointerId = event.getPointerId(0)
                lastTouchX = event.x
                dragging = true
                frameMs = 0L
                parent?.requestDisallowInterceptTouchEvent(true)
                return true
            }
            MotionEvent.ACTION_POINTER_DOWN -> return true
            MotionEvent.ACTION_MOVE -> {
                val idx = event.findPointerIndex(activePointerId)
                if (idx < 0) return dragging
                val x = event.getX(idx)
                val dx = x - lastTouchX
                if (abs(dx) > 0.5f && width > 1) {
                    val degPerPx = 360f * DRAG_TURNS_PER_WIDTH / width
                    worldSpin = normalizeDeg(worldSpin - dx * degPerPx)
                    lastTouchX = x
                    AboutPlanetAssets.requestYaw(worldSpin)
                    invalidate()
                }
                return true
            }
            MotionEvent.ACTION_UP, MotionEvent.ACTION_CANCEL -> {
                dragging = false
                activePointerId = MotionEvent.INVALID_POINTER_ID
                frameMs = 0L
                parent?.requestDisallowInterceptTouchEvent(false)
                return true
            }
            MotionEvent.ACTION_POINTER_UP -> {
                val upId = event.getPointerId(event.actionIndex)
                if (upId == activePointerId) {
                    val newIdx = if (event.actionIndex == 0) 1 else 0
                    if (newIdx < event.pointerCount) {
                        activePointerId = event.getPointerId(newIdx)
                        lastTouchX = event.getX(newIdx)
                    }
                }
                return true
            }
        }
        return super.onTouchEvent(event)
    }

    override fun onDraw(canvas: Canvas) {
        if (!AboutPlanetAssets.isReady()) {
            AboutPlanetAssets.prefetch()
            return
        }
        drawLive(canvas, width.toFloat(), height.toFloat())
    }

    private fun startSpin() {
        if (spinning) return
        spinning = true
        frameMs = 0L
        choreographer.removeFrameCallback(spinFrame)
        choreographer.postFrameCallback(spinFrame)
    }

    private fun stopSpin() {
        spinning = false
        frameMs = 0L
        choreographer.removeFrameCallback(spinFrame)
    }

    private fun normalizeDeg(deg: Float): Float {
        var d = deg % 360f
        if (d < 0f) d += 360f
        return d
    }

    private fun drawLive(canvas: Canvas, w: Float, h: Float) {
        if (w < 2f || h < 2f) return
        val cx = w * 0.5f
        val cy = h * 0.50f
        val r = min(w, h) * 0.31f
        val orbBmp = AboutPlanetAssets.currentOrb() ?: return
        val rings = AboutPlanetAssets.rings ?: return
        val outer = r * RING_OUTER
        tmp.set(cx - r, cy - r, cx + r, cy + r)

        // Planet: Y-yaw bitmap (no Z canvas.rotate — that would spin like a wheel).
        canvas.save()
        planetClip.reset()
        planetClip.addCircle(cx, cy, r, Path.Direction.CW)
        canvas.clipPath(planetClip)
        canvas.drawBitmap(orbBmp, null, tmp, blit)
        canvas.restore()

        canvas.save()
        canvas.translate(cx, cy)
        canvas.rotate(RING_TILT)
        ringDst.set(-outer, -outer, outer, outer)
        ringMatrix.reset()
        ringMatrix.setRectToRect(
            RectF(0f, 0f, rings.width.toFloat(), rings.height.toFloat()),
            ringDst,
            Matrix.ScaleToFit.FILL,
        )
        ringMatrix.postRotate(worldSpin)
        ringMatrix.postScale(1f, RING_SQUASH)
        ringPaint.alpha = RING_ALPHA
        canvas.drawBitmap(rings, ringMatrix, ringPaint)
        ringPaint.alpha = 255
        canvas.restore()

        backHalf.reset()
        backHalf.addRect(-outer, -outer, outer, 0f, Path.Direction.CW)
        ringXform.reset()
        ringXform.setRotate(RING_TILT)
        ringXform.postTranslate(cx, cy)
        backHalf.transform(ringXform)

        canvas.save()
        planetClip.reset()
        planetClip.addCircle(cx, cy, r, Path.Direction.CW)
        canvas.clipPath(planetClip)
        canvas.clipPath(backHalf)
        canvas.drawBitmap(orbBmp, null, tmp, blit)
        canvas.restore()
    }

    override fun onInitializeAccessibilityNodeInfo(info: AccessibilityNodeInfo) {
        super.onInitializeAccessibilityNodeInfo(info)
        info.isClickable = true
    }
}
