package ge.mo.lin.common.ui

import android.animation.ValueAnimator
import android.content.Context
import android.graphics.Bitmap
import android.graphics.BitmapFactory
import android.graphics.Canvas
import android.graphics.Color
import android.graphics.Paint
import android.graphics.PorterDuff
import android.graphics.PorterDuffColorFilter
import android.graphics.RadialGradient
import android.graphics.RectF
import android.graphics.Shader
import android.util.AttributeSet
import android.view.View
import android.view.animation.LinearInterpolator
import ge.mo.lin.R

/**
 * 精细皇冠素材 + 钻级染色光晕。
 * 蓝/红/金/紫开通后亮起对应颜色。
 */
class VipCrownArtView @JvmOverloads constructor(
    context: Context,
    attrs: AttributeSet? = null,
    defStyleAttr: Int = 0,
) : View(context, attrs, defStyleAttr) {

    private val density = resources.displayMetrics.density
    private val auraPaint = Paint(Paint.ANTI_ALIAS_FLAG)
    private val crownPaint = Paint(Paint.ANTI_ALIAS_FLAG or Paint.FILTER_BITMAP_FLAG)
    private val bloomPaint = Paint(Paint.ANTI_ALIAS_FLAG or Paint.FILTER_BITMAP_FLAG)

    private val crownBitmap: Bitmap? = runCatching {
        BitmapFactory.decodeResource(resources, R.drawable.icon_vip_crown)
            ?: BitmapFactory.decodeResource(resources, R.drawable.icon_vip)
    }.getOrNull()

    private val dst = RectF()
    private var active = false
    private var accent = Color.parseColor("#8E8A84")
    private var pulse = 1f
    private var pulseAnim: ValueAnimator? = null

    init {
        setLayerType(LAYER_TYPE_HARDWARE, null)
        applyTier(false, null)
    }

    fun setMembership(active: Boolean, tier: String?) {
        val next = accentFor(active, tier)
        if (this.active == active && accent == next) return
        this.active = active
        applyTier(active, tier)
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
        val w = width.toFloat()
        val h = height.toFloat()
        if (w < 2f || h < 2f) return
        val cx = w * 0.5f
        val cy = h * 0.52f
        val s = minOf(w, h)

        drawAura(canvas, cx, cy, s)

        val bmp = crownBitmap ?: return
        val size = s * if (active) 0.78f else 0.70f
        dst.set(cx - size / 2f, cy - size / 2f, cx + size / 2f, cy + size / 2f)

        if (active) {
            // 同色柔光描边，增强贵气
            bloomPaint.colorFilter = PorterDuffColorFilter(accent, PorterDuff.Mode.SRC_IN)
            bloomPaint.alpha = (90 + 40 * pulse).toInt().coerceIn(0, 255)
            val grow = 1.04f + 0.02f * pulse
            val bw = size * grow
            val bloom = RectF(cx - bw / 2f, cy - bw / 2f, cx + bw / 2f, cy + bw / 2f)
            canvas.drawBitmap(bmp, null, bloom, bloomPaint)
        }

        // 灰度精细皇冠 × 钻级色
        crownPaint.colorFilter = PorterDuffColorFilter(
            if (active) accent else Color.parseColor("#9A968F"),
            PorterDuff.Mode.MULTIPLY,
        )
        crownPaint.alpha = if (active) 255 else 160
        canvas.drawBitmap(bmp, null, dst, crownPaint)
    }

    private fun drawAura(canvas: Canvas, cx: Float, cy: Float, s: Float) {
        val r = s * 0.48f
        if (active) {
            val breath = 0.88f + 0.12f * pulse
            auraPaint.shader = RadialGradient(
                cx,
                cy - s * 0.04f,
                r * (1.15f + 0.06f * pulse),
                intArrayOf(
                    alpha(accent, 0.58f * breath),
                    alpha(accent, 0.28f * breath),
                    alpha(accent, 0.08f * breath),
                    Color.TRANSPARENT,
                ),
                floatArrayOf(0f, 0.35f, 0.68f, 1f),
                Shader.TileMode.CLAMP,
            )
            canvas.drawCircle(cx, cy - s * 0.04f, r * (1.15f + 0.06f * pulse), auraPaint)
        } else {
            auraPaint.shader = RadialGradient(
                cx, cy, r * 0.9f,
                intArrayOf(0x223A3A42, Color.TRANSPARENT),
                null,
                Shader.TileMode.CLAMP,
            )
            canvas.drawCircle(cx, cy, r * 0.9f, auraPaint)
        }
    }

    private fun syncPulse() {
        pulseAnim?.cancel()
        pulseAnim = null
        if (!active || !isAttachedToWindow) {
            pulse = 1f
            invalidate()
            return
        }
        pulseAnim = ValueAnimator.ofFloat(0f, 1f).apply {
            duration = 2400L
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

    private fun applyTier(active: Boolean, tier: String?) {
        accent = accentFor(active, tier)
    }

    private fun accentFor(active: Boolean, tier: String?): Int {
        if (!active) return Color.parseColor("#8E8A84")
        return when (tier.orEmpty().uppercase()) {
            "PURPLE" -> Color.parseColor("#D8B4FE")
            "GOLD", "SVIP" -> Color.parseColor("#FDE68A")
            "RED", "VIP" -> Color.parseColor("#FDA4AF")
            "BLUE" -> Color.parseColor("#7DD3FC")
            else -> Color.parseColor("#E8D5A8")
        }
    }

    private fun alpha(color: Int, a: Float): Int =
        Color.argb((a * 255).toInt().coerceIn(0, 255), Color.red(color), Color.green(color), Color.blue(color))
}
