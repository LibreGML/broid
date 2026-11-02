package ge.mo.lin.feature.mine

import android.animation.ValueAnimator
import android.content.Context
import android.graphics.Bitmap
import android.graphics.Canvas
import android.graphics.Color
import android.graphics.Paint
import android.graphics.Rect
import android.util.Log
import android.view.View
import android.view.ViewGroup
import android.view.animation.LinearInterpolator
import kotlin.math.ceil
import kotlin.math.max
import kotlin.math.sqrt
import kotlin.random.Random

/**
 * 气泡同色沙粒：从左向右被风吹散。
 * 叠在 Activity content 上播完；列表可立刻塌陷。
 */
class ChatSandView private constructor(
    context: Context,
    private val snapshot: Bitmap,
    private val source: Rect,
) : View(context) {
    private data class Grain(
        val x: Float,
        val y: Float,
        val color: Int,
        val speed: Float,
        val rise: Float,
        val phase: Float,
    )

    private val paint = Paint(Paint.ANTI_ALIAS_FLAG).apply { style = Paint.Style.FILL }
    private val grains = ArrayList<Grain>(1200)
    private var progress = 0f
    private var animator: ValueAnimator? = null
    private var sweepSent = false
    private var sweepCallback: (() -> Unit)? = null
    private var finishCallback: (() -> Unit)? = null
    private var disposed = false
    private var radius = 2.2f

    init {
        importantForAccessibility = IMPORTANT_FOR_ACCESSIBILITY_NO
        isClickable = false
        isFocusable = false
        // 软件层绘制，避免部分机型硬件合成把自定义 onDraw「吃掉」
        setLayerType(LAYER_TYPE_SOFTWARE, null)
        val columns = max(1, sqrt(1200.0 * snapshot.width / snapshot.height).toInt())
        val rows = max(1, ceil(1200.0 / columns).toInt())
        val random = Random(snapshot.width * 31 + snapshot.height)
        radius = max(2.2f, sqrt(snapshot.width * snapshot.height / 1200f) * .55f)
        repeat(rows) { row ->
            repeat(columns) { column ->
                if (grains.size >= 1200) return@repeat
                val x = (column + .5f) * snapshot.width / columns
                val y = (row + .5f) * snapshot.height / rows
                val px = snapshot.getPixel(
                    x.toInt().coerceIn(0, snapshot.width - 1),
                    y.toInt().coerceIn(0, snapshot.height - 1),
                )
                grains += Grain(
                    x,
                    y,
                    px,
                    random.nextFloat() * 140f + 80f,
                    random.nextFloat() * 90f + 30f,
                    random.nextFloat() * 6.28f,
                )
            }
        }
        Log.i(TAG, "grains=${grains.size} opaque=${grains.count { Color.alpha(it.color) > 24 }} radius=$radius src=$source")
    }

    fun start(onSweepFinished: () -> Unit, onFinished: () -> Unit) {
        sweepCallback = onSweepFinished
        finishCallback = onFinished
        ensureLaidOut()
        bringToFront()
        visibility = VISIBLE
        alpha = 1f
        Log.i(TAG, "start size=${width}x${height} parent=${(parent as? View)?.width}x${(parent as? View)?.height}")
        animator = ValueAnimator.ofFloat(0f, 1.8f).apply {
            duration = 2000L
            interpolator = LinearInterpolator()
            addUpdateListener {
                progress = it.animatedValue as Float
                if (progress >= .8f && !sweepSent) {
                    sweepSent = true
                    sweepCallback?.invoke()
                }
                invalidate()
            }
            addListener(object : android.animation.AnimatorListenerAdapter() {
                override fun onAnimationEnd(animation: android.animation.Animator) {
                    dispose()
                }
            })
            start()
        }
    }

    private fun ensureLaidOut() {
        val parent = parent as? ViewGroup ?: return
        val w = parent.width.takeIf { it > 0 } ?: return
        val h = parent.height.takeIf { it > 0 } ?: return
        if (width == w && height == h) return
        measure(
            MeasureSpec.makeMeasureSpec(w, MeasureSpec.EXACTLY),
            MeasureSpec.makeMeasureSpec(h, MeasureSpec.EXACTLY),
        )
        layout(0, 0, w, h)
    }

    override fun onDraw(canvas: Canvas) {
        if (disposed || snapshot.isRecycled) return
        val boundary = (progress / .8f).coerceIn(0f, 1f) * snapshot.width
        // 未吹散部分：保留气泡残片
        canvas.save()
        canvas.clipRect(
            source.left + boundary,
            source.top.toFloat(),
            source.right.toFloat(),
            source.bottom.toFloat(),
        )
        paint.alpha = 255
        canvas.drawBitmap(snapshot, source.left.toFloat(), source.top.toFloat(), paint)
        canvas.restore()
        val density = resources.displayMetrics.density
        for (grain in grains) {
            val age = progress - .8f * grain.x / snapshot.width
            if (age < 0f || age >= 1f || Color.alpha(grain.color) == 0) continue
            paint.color = grain.color
            paint.alpha = (Color.alpha(grain.color) * (1f - age)).toInt().coerceIn(0, 255)
            val jitter = kotlin.math.sin(age * 22f + grain.phase) * 4f * age * density
            // 向右吹散（从左到右）
            canvas.drawCircle(
                source.left + grain.x + grain.speed * age * density + jitter,
                source.top + grain.y - grain.rise * age * density + jitter * 0.35f,
                radius * (1f - age * 0.65f),
                paint,
            )
        }
    }

    fun dispose() {
        if (disposed) return
        disposed = true
        animator?.removeAllUpdateListeners()
        animator?.removeAllListeners()
        animator?.cancel()
        (parent as? ViewGroup)?.removeView(this)
        if (!snapshot.isRecycled) snapshot.recycle()
        sweepCallback = null
        finishCallback?.invoke()
        finishCallback = null
        Log.i(TAG, "dispose")
    }

    companion object {
        private const val TAG = "UgbSand"

        fun create(host: ViewGroup, bubble: View): ChatSandView? {
            if (bubble.width <= 0 || bubble.height <= 0 ||
                bubble.width.toLong() * bubble.height > 2_000_000L
            ) {
                Log.w(TAG, "create skip bad size ${bubble.width}x${bubble.height}")
                return null
            }
            return try {
                val bitmap = captureBubble(bubble)
                val opaque = countOpaque(bitmap)
                Log.i(TAG, "snapshot ${bitmap.width}x${bitmap.height} opaqueSamples=$opaque")
                if (opaque < 4) {
                    Log.w(TAG, "snapshot nearly empty, abort")
                    bitmap.recycle()
                    return null
                }
                val a = IntArray(2)
                val b = IntArray(2)
                bubble.getLocationInWindow(a)
                host.getLocationInWindow(b)
                val rect = Rect(
                    a[0] - b[0],
                    a[1] - b[1],
                    a[0] - b[0] + bubble.width,
                    a[1] - b[1] + bubble.height,
                )
                ChatSandView(host.context, bitmap, rect).also { effect ->
                    effect.elevation = 120f * host.resources.displayMetrics.density
                    effect.translationZ = 120f * host.resources.displayMetrics.density
                    host.addView(
                        effect,
                        ViewGroup.LayoutParams(
                            ViewGroup.LayoutParams.MATCH_PARENT,
                            ViewGroup.LayoutParams.MATCH_PARENT,
                        ),
                    )
                    val hw = host.width
                    val hh = host.height
                    if (hw > 0 && hh > 0) {
                        effect.measure(
                            View.MeasureSpec.makeMeasureSpec(hw, View.MeasureSpec.EXACTLY),
                            View.MeasureSpec.makeMeasureSpec(hh, View.MeasureSpec.EXACTLY),
                        )
                        effect.layout(0, 0, hw, hh)
                    }
                    effect.bringToFront()
                    Log.i(TAG, "attached host=${hw}x${hh} rect=$rect")
                }
            } catch (t: Throwable) {
                Log.e(TAG, "create failed", t)
                null
            }
        }

        private fun captureBubble(bubble: View): Bitmap {
            val bitmap = Bitmap.createBitmap(bubble.width, bubble.height, Bitmap.Config.ARGB_8888)
            val canvas = Canvas(bitmap)
            val prevLayer = bubble.layerType
            try {
                // NONE：避免 HARDWARE 图层画到软件 Canvas 得到全透明
                bubble.setLayerType(LAYER_TYPE_NONE, null)
                val bg = bubble.background
                if (bg != null) {
                    bg.setBounds(0, 0, bubble.width, bubble.height)
                    bg.draw(canvas)
                }
                bubble.draw(canvas)
            } finally {
                bubble.setLayerType(prevLayer, null)
            }
            if (countOpaque(bitmap) < 4) {
                val fill = fallbackBubbleColor(bubble)
                bitmap.eraseColor(fill)
                bubble.draw(Canvas(bitmap))
                // 仍空则整块填色，保证至少有可见沙粒
                if (countOpaque(bitmap) < 4) {
                    bitmap.eraseColor(fill)
                }
            }
            return bitmap
        }

        private fun countOpaque(bitmap: Bitmap): Int {
            var opaque = 0
            val step = max(1, minOf(bitmap.width, bitmap.height) / 20)
            var y = 0
            while (y < bitmap.height) {
                var x = 0
                while (x < bitmap.width) {
                    if (Color.alpha(bitmap.getPixel(x, y)) > 24) opaque++
                    x += step
                }
                y += step
            }
            return opaque
        }

        private fun fallbackBubbleColor(bubble: View): Int =
            bubble.context.getColor(ge.mo.lin.R.color.chat_outgoing_bubble)
    }
}
