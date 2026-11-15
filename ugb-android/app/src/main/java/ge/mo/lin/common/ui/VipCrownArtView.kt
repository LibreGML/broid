package ge.mo.lin.common.ui

import android.animation.ValueAnimator
import android.content.Context
import android.graphics.Bitmap
import android.graphics.BitmapFactory
import android.graphics.BlurMaskFilter
import android.graphics.Canvas
import android.graphics.Color
import android.graphics.Paint
import android.graphics.PorterDuff
import android.graphics.PorterDuffColorFilter
import android.graphics.RadialGradient
import android.graphics.Shader
import android.util.AttributeSet
import android.view.View
import android.view.animation.LinearInterpolator
import ge.mo.lin.R

/**
 * 会员皇冠：未开通灰态；开通后按钻级着色，并带同色光晕呼吸。
 */
class VipCrownArtView @JvmOverloads constructor(
    context: Context,
    attrs: AttributeSet? = null,
    defStyleAttr: Int = 0,
) : View(context, attrs, defStyleAttr) {

    private val density = resources.displayMetrics.density
    private val glowPaint = Paint(Paint.ANTI_ALIAS_FLAG)
    private val softGlowPaint = Paint(Paint.ANTI_ALIAS_FLAG)
    private val coreGlowPaint = Paint(Paint.ANTI_ALIAS_FLAG)
    private val crownPaint = Paint(Paint.ANTI_ALIAS_FLAG or Paint.FILTER_BITMAP_FLAG)
    private val crownBloomPaint = Paint(Paint.ANTI_ALIAS_FLAG or Paint.FILTER_BITMAP_FLAG)

    private var crownBitmap: Bitmap? = null
    private var tintedCrown: Bitmap? = null
    private var active = false
    private var glowColor = Color.parseColor("#8E8A84")
    private var pulse = 1f
    private var pulseAnim: ValueAnimator? = null

    init {
        setLayerType(LAYER_TYPE_SOFTWARE, null)
        crownBitmap = runCatching {
            BitmapFactory.decodeResource(resources, R.drawable.icon_vip)
        }.getOrNull()
        softGlowPaint.maskFilter = BlurMaskFilter(14f * density, BlurMaskFilter.Blur.NORMAL)
        coreGlowPaint.maskFilter = BlurMaskFilter(6f * density, BlurMaskFilter.Blur.NORMAL)
        crownBloomPaint.maskFilter = BlurMaskFilter(4f * density, BlurMaskFilter.Blur.NORMAL)
        applyVisual(active = false, tier = "")
    }

    fun setMembership(active: Boolean, tier: String?) {
        val nextActive = active
        val nextColor = tierColor(nextActive, tier)
        if (this.active == nextActive && glowColor == nextColor) return
        this.active = nextActive
        glowColor = nextColor
        rebuildTintedCrown()
        syncPulse()
        invalidate()
    }

    override fun onAttachedToWindow() {
        super.onAttachedToWindow()
        syncPulse()
    }

    override fun onDetachedFromWindow() {
        pulseAnim?.cancel()
        pulseAnim = null
        super.onDetachedFromWindow()
    }

    override fun onDraw(canvas: Canvas) {
        val cx = width / 2f
        val cy = height / 2f
        val radius = minOf(width, height) / 2f

        if (active) {
            val breath = 0.88f + 0.12f * pulse
            val outer = radius * (1.05f + 0.06f * pulse)
            // 外层大光晕
            glowPaint.shader = RadialGradient(
                cx,
                cy,
                outer,
                intArrayOf(
                    Color.argb((230 * breath).toInt().coerceIn(0, 255), Color.red(glowColor), Color.green(glowColor), Color.blue(glowColor)),
                    Color.argb((140 * breath).toInt().coerceIn(0, 255), Color.red(glowColor), Color.green(glowColor), Color.blue(glowColor)),
                    Color.argb((40 * breath).toInt().coerceIn(0, 255), Color.red(glowColor), Color.green(glowColor), Color.blue(glowColor)),
                    Color.TRANSPARENT,
                ),
                floatArrayOf(0f, 0.28f, 0.62f, 1f),
                Shader.TileMode.CLAMP,
            )
            canvas.drawCircle(cx, cy, outer, glowPaint)

            // 内层高光核
            softGlowPaint.color = Color.argb(
                (200 * breath).toInt().coerceIn(0, 255),
                Color.red(glowColor),
                Color.green(glowColor),
                Color.blue(glowColor),
            )
            canvas.drawCircle(cx, cy, radius * 0.48f, softGlowPaint)

            // 更亮的芯
            coreGlowPaint.color = Color.argb(
                (160 * breath).toInt().coerceIn(0, 255),
                minOf(255, Color.red(glowColor) + 40),
                minOf(255, Color.green(glowColor) + 30),
                minOf(255, Color.blue(glowColor) + 40),
            )
            canvas.drawCircle(cx, cy, radius * 0.28f, coreGlowPaint)
        } else {
            glowPaint.shader = RadialGradient(
                cx,
                cy,
                radius * 0.85f,
                intArrayOf(0x332A2A32, Color.TRANSPARENT),
                floatArrayOf(0f, 1f),
                Shader.TileMode.CLAMP,
            )
            canvas.drawCircle(cx, cy, radius * 0.85f, glowPaint)
        }

        val bmp = tintedCrown ?: crownBitmap ?: return
        val size = (minOf(width, height) * if (active) 0.58f else 0.52f).toInt().coerceAtLeast(1)
        val left = cx - size / 2f
        val top = cy - size / 2f
        // 皇冠本体也带一点同色外发光
        if (active) {
            crownBloomPaint.colorFilter = PorterDuffColorFilter(glowColor, PorterDuff.Mode.SRC_IN)
            crownBloomPaint.alpha = 180
            canvas.drawBitmap(bmp, null, android.graphics.RectF(left, top, left + size, top + size), crownBloomPaint)
        }
        crownPaint.alpha = if (active) 255 else 140
        canvas.drawBitmap(
            bmp,
            null,
            android.graphics.RectF(left, top, left + size, top + size),
            crownPaint,
        )
    }

    private fun syncPulse() {
        pulseAnim?.cancel()
        pulseAnim = null
        if (!active || !isAttachedToWindow) {
            pulse = 1f
            return
        }
        pulseAnim = ValueAnimator.ofFloat(0f, 1f).apply {
            duration = 2200L
            repeatCount = ValueAnimator.INFINITE
            repeatMode = ValueAnimator.REVERSE
            interpolator = LinearInterpolator()
            addUpdateListener {
                pulse = it.animatedValue as Float
                invalidate()
            }
            start()
        }
    }

    private fun rebuildTintedCrown() {
        tintedCrown?.takeIf { it !== crownBitmap }?.recycle()
        tintedCrown = null
        val src = crownBitmap ?: return
        val out = src.copy(Bitmap.Config.ARGB_8888, true) ?: return
        val c = Canvas(out)
        val p = Paint(Paint.ANTI_ALIAS_FLAG)
        p.colorFilter = PorterDuffColorFilter(glowColor, PorterDuff.Mode.SRC_IN)
        c.drawBitmap(src, 0f, 0f, p)
        tintedCrown = out
    }

    private fun applyVisual(active: Boolean, tier: String) {
        this.active = active
        glowColor = tierColor(active, tier)
        rebuildTintedCrown()
    }

    private fun tierColor(active: Boolean, tier: String?): Int {
        if (!active) return Color.parseColor("#8E8A84")
        return when (tier.orEmpty().uppercase()) {
            "PURPLE" -> Color.parseColor("#C084FF")
            "GOLD", "SVIP" -> Color.parseColor("#FFD56A")
            "RED", "VIP" -> Color.parseColor("#FF6B6B")
            "BLUE" -> Color.parseColor("#5BA8FF")
            else -> Color.parseColor("#D4B896")
        }
    }
}
