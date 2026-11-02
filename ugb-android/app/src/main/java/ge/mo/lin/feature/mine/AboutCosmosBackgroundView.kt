package ge.mo.lin.feature.mine

import android.animation.ValueAnimator
import android.content.Context
import android.graphics.Bitmap
import android.graphics.Canvas
import android.graphics.Color
import android.graphics.Paint
import android.graphics.RadialGradient
import android.graphics.Shader
import android.os.Build
import android.os.SystemClock
import android.util.AttributeSet
import android.view.View
import java.util.Random
import kotlin.math.cos
import kotlin.math.max
import kotlin.math.sin

/**
 * Full-screen continuous cosmos behind About content — one field from top through the list.
 * Nebula gradients are cached; stars twinkle at a capped rate for scroll smoothness.
 */
class AboutCosmosBackgroundView @JvmOverloads constructor(
    context: Context,
    attrs: AttributeSet? = null,
) : View(context, attrs) {
    private data class Star(
        val x: Float,
        val y: Float,
        val r: Float,
        val phase: Float,
        val twinkle: Float,
        val swayAmp: Float,
        val swaySpeed: Float,
        val swayPhase: Float,
    )

    private val paint = Paint(Paint.ANTI_ALIAS_FLAG)
    private val starPaint = Paint(Paint.ANTI_ALIAS_FLAG)
    private val stars: List<Star>
    private val epoch = SystemClock.uptimeMillis()
    private var nebulaCache: Bitmap? = null
    private var nebulaW = -1
    private var nebulaH = -1
    private var lastInvalidateAt = 0L

    private val animated: Boolean
        get() = Build.VERSION.SDK_INT < Build.VERSION_CODES.O || ValueAnimator.areAnimatorsEnabled()

    init {
        val rnd = Random(7)
        stars = List(56) {
            Star(
                x = rnd.nextFloat(),
                y = rnd.nextFloat(),
                r = 1.0f + rnd.nextFloat() * 2.4f,
                phase = rnd.nextFloat() * 6.28f,
                twinkle = 0.9f + rnd.nextFloat() * 1.6f,
                swayAmp = 0.002f + rnd.nextFloat() * 0.006f,
                swaySpeed = 0.35f + rnd.nextFloat() * 0.8f,
                swayPhase = rnd.nextFloat() * 6.28f,
            )
        }
    }

    override fun onSizeChanged(w: Int, h: Int, oldw: Int, oldh: Int) {
        super.onSizeChanged(w, h, oldw, oldh)
        nebulaCache?.recycle()
        nebulaCache = null
        nebulaW = -1
        nebulaH = -1
    }

    override fun onDraw(canvas: Canvas) {
        val w = width.toFloat()
        val h = height.toFloat()
        if (w < 2f || h < 2f) return
        ensureNebula(w.toInt(), h.toInt())
        nebulaCache?.let { canvas.drawBitmap(it, 0f, 0f, null) }
            ?: run {
                paint.color = 0xFF05060A.toInt()
                canvas.drawRect(0f, 0f, w, h, paint)
            }

        if (animated) {
            val t = (SystemClock.uptimeMillis() - epoch) / 1000f
            for (s in stars) {
                val pulse = 0.55f + 0.45f * sin(t * s.twinkle + s.phase)
                val a = (28 + 180 * pulse).toInt().coerceIn(16, 220)
                val rr = s.r * (0.82f + 0.35f * pulse)
                val ox = sin(t * s.swaySpeed + s.swayPhase) * s.swayAmp * w
                val oy = cos(t * s.swaySpeed * 0.85f + s.swayPhase * 1.3f) * s.swayAmp * h * 0.9f
                val px = s.x * w + ox
                val py = s.y * h + oy
                starPaint.style = Paint.Style.FILL
                starPaint.color = Color.argb(a, 228, 236, 255)
                canvas.drawCircle(px, py, rr, starPaint)
                if (s.r > 2.0f) {
                    starPaint.color = Color.argb((a * 0.3f).toInt().coerceIn(8, 90), 170, 205, 255)
                    canvas.drawCircle(px, py, rr * 2.1f, starPaint)
                }
            }
        }

        val now = SystemClock.uptimeMillis()
        // ~12fps star field — enough to twinkle, cheap while scrolling
        if (isAttachedToWindow && windowVisibility == VISIBLE && hasWindowFocus() && animated) {
            val gap = 80L
            if (now - lastInvalidateAt >= gap) {
                lastInvalidateAt = now
                postInvalidateOnAnimation()
            } else {
                postInvalidateDelayed(gap - (now - lastInvalidateAt))
            }
        }
    }

    private fun ensureNebula(bw: Int, bh: Int) {
        if (nebulaCache != null && nebulaW == bw && nebulaH == bh) return
        nebulaCache?.recycle()
        val bmp = Bitmap.createBitmap(bw, bh, Bitmap.Config.ARGB_8888)
        val c = Canvas(bmp)
        val w = bw.toFloat()
        val h = bh.toFloat()
        // Soft full-page nebula — no bright blob locked to the planet band.
        paint.style = Paint.Style.FILL
        paint.shader = null
        paint.color = 0xFF05060A.toInt()
        c.drawRect(0f, 0f, w, h, paint)
        paint.shader = RadialGradient(
            w * 0.5f, h * 0.42f, max(w, h) * 0.95f,
            intArrayOf(0x3A241838, 0x22101830, 0x140C1428, 0x00000000),
            floatArrayOf(0f, 0.35f, 0.65f, 1f),
            Shader.TileMode.CLAMP,
        )
        c.drawRect(0f, 0f, w, h, paint)
        paint.shader = RadialGradient(
            w * 0.78f, h * 0.22f, max(w, h) * 0.55f,
            intArrayOf(0x28A86840, 0x00000000), null, Shader.TileMode.CLAMP,
        )
        c.drawRect(0f, 0f, w, h, paint)
        paint.shader = RadialGradient(
            w * 0.2f, h * 0.62f, max(w, h) * 0.5f,
            intArrayOf(0x22284870, 0x00000000), null, Shader.TileMode.CLAMP,
        )
        c.drawRect(0f, 0f, w, h, paint)
        paint.shader = RadialGradient(
            w * 0.55f, h * 0.88f, max(w, h) * 0.45f,
            intArrayOf(0x1A101828, 0x00000000), null, Shader.TileMode.CLAMP,
        )
        c.drawRect(0f, 0f, w, h, paint)
        paint.shader = null
        nebulaCache = bmp
        nebulaW = bw
        nebulaH = bh
    }

    override fun onWindowFocusChanged(hasWindowFocus: Boolean) {
        super.onWindowFocusChanged(hasWindowFocus)
        invalidate()
    }

    override fun onWindowVisibilityChanged(visibility: Int) {
        super.onWindowVisibilityChanged(visibility)
        invalidate()
    }

    override fun onDetachedFromWindow() {
        nebulaCache?.recycle()
        nebulaCache = null
        super.onDetachedFromWindow()
    }
}
