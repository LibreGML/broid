package ge.mo.lin

import android.animation.ValueAnimator
import android.content.Context
import android.graphics.*
import android.graphics.drawable.AnimatedVectorDrawable
import android.graphics.drawable.BitmapDrawable
import android.os.Build
import android.os.SystemClock
import android.view.Gravity
import android.view.View
import android.view.ViewGroup
import android.view.animation.PathInterpolator
import android.widget.FrameLayout
import android.widget.ImageView
import androidx.core.content.ContextCompat
import kotlin.math.max
import kotlin.math.min

/** Startup illustration is a static bitmap; the brand artwork is a native RenderThread vector animation. */
class LaunchPortalView(
    context: Context,
    private val epoch: Long = SystemClock.uptimeMillis(),
    private val showText: Boolean = true,
    private val shareStartupMotion: Boolean = true,
) : FrameLayout(context) {
    private val bitmap = (ContextCompat.getDrawable(context, R.drawable.launch_kitten_background) as BitmapDrawable).bitmap
    private val imagePaint = Paint(Paint.ANTI_ALIAS_FLAG or Paint.FILTER_BITMAP_FLAG)
    private val imageBounds = RectF()
    private val ink = Paint(Paint.ANTI_ALIAS_FLAG)
    private val word = Path()
    private val glyphs = Array(3) { Path() }
    private val initials = arrayOf("U", "G", "B")
    private var lettering: LinearGradient? = null
    private val gradientMatrix = Matrix()
    private var wordCenterY = 0f
    private val bounds = RectF()
    private val brandTypeface = Typeface.create("serif", Typeface.NORMAL)
    private val normal = Typeface.create("sans-serif", Typeface.NORMAL)
    private val subtitle = arrayOf("听", "见", "同", "频", "的", "心", "跳")
    private val subtitleX = FloatArray(subtitle.size)
    private var textScale = 1f
    private var subtitleBaseline = 0f
    private var leaving = false
    private var nativeStarted = false
    private var nativeMotion: AnimatedVectorDrawable? = null
    private val nativeArtwork: ImageView? = if (showText && Build.VERSION.SDK_INT >= Build.VERSION_CODES.N) {
        ImageView(context).apply {
            contentDescription = null
            importantForAccessibility = View.IMPORTANT_FOR_ACCESSIBILITY_NO
            scaleType = ImageView.ScaleType.FIT_XY
            nativeMotion = if (shareStartupMotion) {
                LaunchMotionState.acquire(context, this)
            } else {
                ContextCompat.getDrawable(context, R.drawable.launch_brand_motion) as AnimatedVectorDrawable
            }
            setImageDrawable(nativeMotion)
            visibility = VISIBLE
        }
    } else null

    private val motionEnabled get() = Build.VERSION.SDK_INT < Build.VERSION_CODES.O || ValueAnimator.areAnimatorsEnabled()
    val entranceRemainingMillis: Long
        get() = if (motionEnabled) (1580L - (SystemClock.uptimeMillis() - epoch)).coerceAtLeast(0L) else 0L
    internal val isNativeArtworkRunning: Boolean get() = nativeMotion?.isRunning == true
    internal val nativeArtworkHeight: Int get() = nativeArtwork?.height ?: 0
    internal val nativeArtworkWidth: Int get() = nativeArtwork?.width ?: 0

    init {
        setWillNotDraw(false)
        isClickable = true
        contentDescription = "UGB，听见同频的心跳"
        // Give FrameLayout a bounded initial size before the first parent measure. A default
        // MATCH_PARENT child can otherwise flash stretched across the entire startup window.
        nativeArtwork?.let { addView(it, LayoutParams(390, 160, Gravity.TOP or Gravity.CENTER_HORIZONTAL)) }
    }

    override fun onSizeChanged(w: Int, h: Int, oldw: Int, oldh: Int) {
        super.onSizeChanged(w, h, oldw, oldh)
        val cover = max(w.toFloat() / bitmap.width, h.toFloat() / bitmap.height)
        val imageWidth = bitmap.width * cover
        imageBounds.set((w - imageWidth) / 2, 0f, (w + imageWidth) / 2, bitmap.height * cover)
        textScale = min(w / 390f, h / 600f)
        ink.typeface = brandTypeface
        ink.textSize = 94f * textScale
        word.reset()
        var advance = 0f
        for (i in glyphs.indices) {
            glyphs[i].reset()
            ink.getTextPath(initials[i], 0, 1, advance, 0f, glyphs[i])
            word.addPath(glyphs[i])
            advance += ink.measureText(initials[i]) + .5f * textScale
        }
        word.computeBounds(bounds, true)
        val centerY = h * .375f
        wordCenterY = centerY
        for (glyph in glyphs) glyph.offset(w / 2f - bounds.centerX(), centerY - bounds.centerY())
        lettering = LinearGradient(0f, centerY - bounds.height() / 2, 0f, centerY + bounds.height() / 2,
            intArrayOf(0xFFB4A2E4.toInt(), 0xFFAB80D9.toInt(), 0xFFB263CD.toInt()),
            floatArrayOf(0f, .5f, 1f), Shader.TileMode.CLAMP)
        subtitleBaseline = centerY + bounds.height() / 2 + 45f * textScale
        ink.typeface = normal
        ink.textSize = 20f * textScale
        val spacing = .5f * textScale
        var length = spacing * (subtitle.size - 1)
        for (character in subtitle) length += ink.measureText(character)
        var x = (w - length) / 2
        for (i in subtitle.indices) {
            subtitleX[i] = x
            x += ink.measureText(subtitle[i]) + spacing
        }
    }

    override fun onMeasure(widthMeasureSpec: Int, heightMeasureSpec: Int) {
        // FrameLayout measures children before onSizeChanged. Size the vector from the actual window
        // here so its 390x160 viewport keeps the intended proportions on the first visible frame.
        val w = MeasureSpec.getSize(widthMeasureSpec)
        val h = MeasureSpec.getSize(heightMeasureSpec)
        if (w > 0 && h > 0) {
            val scale = min(w / 390f, h / 600f)
            val artworkWidth = (390f * scale).toInt().coerceAtLeast(1)
            val artworkHeight = (160f * scale).toInt().coerceAtLeast(1)
            val artworkTop = (h * .375f - 50f * scale).toInt()
            (nativeArtwork?.layoutParams as? LayoutParams)?.let { params ->
                if (params.width != artworkWidth || params.height != artworkHeight || params.topMargin != artworkTop) {
                    params.width = artworkWidth
                    params.height = artworkHeight
                    params.topMargin = artworkTop
                    nativeArtwork?.layoutParams = params
                }
            }
        }
        super.onMeasure(widthMeasureSpec, heightMeasureSpec)
    }

    fun reveal(contentReady: () -> Unit) {
        if (leaving) return
        leaving = true
        contentReady()
        if (!motionEnabled) {
            (parent as? ViewGroup)?.removeView(this)
            return
        }
        animate().alpha(0f).scaleX(1.015f).scaleY(1.015f).setDuration(1000)
            .setInterpolator(PathInterpolator(.4f, 0f, .2f, 1f))
            .withEndAction { (parent as? ViewGroup)?.removeView(this) }.start()
    }

    override fun onAttachedToWindow() {
        super.onAttachedToWindow()
        invalidate()
    }

    override fun onWindowFocusChanged(hasWindowFocus: Boolean) {
        super.onWindowFocusChanged(hasWindowFocus)
        if (hasWindowFocus) invalidate()
    }

    override fun onWindowVisibilityChanged(visibility: Int) {
        super.onWindowVisibilityChanged(visibility)
        if (visibility == VISIBLE) invalidate()
    }

    override fun onDetachedFromWindow() {
        animate().cancel()
        super.onDetachedFromWindow()
    }

    override fun onDraw(canvas: Canvas) {
        canvas.drawColor(BACKGROUND)
        canvas.drawBitmap(bitmap, null, imageBounds, imagePaint)

        // AnimatedVectorDrawable animates its VectorDrawable properties on RenderThread (API 25+).
        // Start once after this hardware-backed surface gets its first focused draw. AVD's clock keeps
        // advancing while Main inflates/prepares the real tab fragments on the UI thread.
        val hardwareArtwork = nativeArtwork != null && canvas.isHardwareAccelerated
        if (hardwareArtwork) {
            if (!nativeStarted && isAttachedToWindow && isShown && hasWindowFocus() && !leaving) {
                nativeStarted = if (shareStartupMotion) LaunchMotionState.startIfNeeded() else {
                    nativeMotion?.start()
                    true
                }
            }
            return
        }

        // Software canvas path keeps previews and API < 25 devices legible. It does no perpetual redraw.
        if (!showText) return
        val elapsed = (SystemClock.uptimeMillis() - epoch).coerceAtLeast(0L)
        fun entrance(delay: Long): Float {
            if (!motionEnabled) return 1f
            val t = ((elapsed - delay) / 1400f).coerceIn(0f, 1f)
            return t * t * (3f - 2f * t)
        }
        val brandIn = entrance(0)
        val captionIn = entrance(180)
        ink.style = Paint.Style.FILL
        ink.color = Color.WHITE
        ink.alpha = (255 * brandIn).toInt()
        gradientMatrix.setTranslate(0f, 0f)
        lettering?.setLocalMatrix(gradientMatrix)
        ink.shader = lettering
        canvas.save()
        canvas.translate(0f, 14f * textScale * (1f - brandIn))
        for (glyph in glyphs) canvas.drawPath(glyph, ink)
        canvas.restore()
        ink.shader = null
        ink.typeface = normal
        ink.textSize = 20f * textScale
        ink.color = 0xFF68616E.toInt()
        ink.alpha = (255 * captionIn).toInt()
        val captionY = subtitleBaseline + 10f * textScale * (1f - captionIn)
        for (i in subtitle.indices) canvas.drawText(subtitle[i], subtitleX[i], captionY, ink)
        ink.alpha = 255
        if (nativeArtwork == null && motionEnabled && isAttachedToWindow && isShown && hasWindowFocus() && elapsed < 1580L) {
            postInvalidateOnAnimation()
        }
    }

    private object LaunchMotionState {
        private var drawable: AnimatedVectorDrawable? = null
        private var owner: ImageView? = null
        private var started = false

        fun acquire(context: Context, nextOwner: ImageView): AnimatedVectorDrawable {
            val active = drawable ?: (ContextCompat.getDrawable(context, R.drawable.launch_brand_motion) as AnimatedVectorDrawable)
                .also { drawable = it }
            if (owner !== nextOwner) {
                owner?.setImageDrawable(null)
                owner = nextOwner
            }
            return active
        }

        fun startIfNeeded(): Boolean {
            val active = drawable ?: return false
            if (!started) {
                started = true
                active.start()
            }
            return started
        }
    }

    companion object {
        const val EXTRA_REVEAL = "launch_portal_reveal"
        const val EXTRA_EPOCH = "launch_portal_epoch"
        const val BACKGROUND = Color.WHITE
    }
}
