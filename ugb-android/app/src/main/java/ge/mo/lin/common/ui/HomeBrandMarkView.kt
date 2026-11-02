package ge.mo.lin.common.ui

import android.content.Context
import android.graphics.LinearGradient
import android.graphics.Shader
import android.graphics.Typeface
import android.util.AttributeSet
import androidx.appcompat.widget.AppCompatTextView
import androidx.core.content.ContextCompat
import ge.mo.lin.R

/**
 * 首页品牌字标 UGB：嵌于一体搜索玻璃条左侧，粉→品红→靛紫斜渐变。
 */
class HomeBrandMarkView @JvmOverloads constructor(
    context: Context,
    attrs: AttributeSet? = null,
    defStyleAttr: Int = 0,
) : AppCompatTextView(context, attrs, defStyleAttr) {

    private var shaderKey = 0

    init {
        text = context.getString(R.string.home_brand_mark)
        includeFontPadding = false
        letterSpacing = 0.1f
        typeface = Typeface.create("sans-serif-black", Typeface.NORMAL)
            ?: Typeface.create(Typeface.SANS_SERIF, Typeface.BOLD)
        textScaleX = 0.92f
        // Glass bar already lifts the mark; keep shadow whisper-thin.
        val d = resources.displayMetrics.density
        setShadowLayer(1.6f * d, 0f, 0.5f * d, ContextCompat.getColor(context, R.color.ugb_brand_mark_shadow))
        importantForAccessibility = IMPORTANT_FOR_ACCESSIBILITY_NO
        isClickable = false
        isFocusable = false
    }

    override fun onSizeChanged(w: Int, h: Int, oldw: Int, oldh: Int) {
        super.onSizeChanged(w, h, oldw, oldh)
        if (w <= 0 || h <= 0) return
        val key = (w shl 16) or h
        if (key == shaderKey) return
        shaderKey = key
        val start = ContextCompat.getColor(context, R.color.ugb_brand_mark_start)
        val mid = ContextCompat.getColor(context, R.color.ugb_brand_mark_mid)
        val end = ContextCompat.getColor(context, R.color.ugb_brand_mark_end)
        paint.shader = LinearGradient(
            0f,
            0f,
            w.toFloat(),
            h.toFloat(),
            intArrayOf(start, mid, end),
            floatArrayOf(0f, 0.45f, 1f),
            Shader.TileMode.CLAMP,
        )
        invalidate()
    }
}
