package ge.mo.lin.feature.mine

import android.content.Context
import android.graphics.Canvas
import android.graphics.Paint
import android.graphics.Path
import android.graphics.RectF
import android.graphics.Typeface
import android.text.TextUtils
import android.util.AttributeSet
import android.util.TypedValue
import android.widget.LinearLayout
import android.widget.TextView
import androidx.core.graphics.ColorUtils

/**
 * Telegram 风格链接摘要卡：圆角底 + 左侧竖向强调条 + 标题/站点/描述。
 */
class ChatLinkPreviewView @JvmOverloads constructor(
    context: Context,
    attrs: AttributeSet? = null,
) : LinearLayout(context, attrs) {

    private val density = resources.displayMetrics.density
    private val radius = 12f * density
    private val accentW = 3f * density
    private val bgPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply { style = Paint.Style.FILL }
    private val accentPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply { style = Paint.Style.FILL }
    private val bgPath = Path()
    private val accentRect = RectF()

    private val titleView: TextView
    private val siteView: TextView
    private val descView: TextView

    var previewUrl: String = ""
        private set

    init {
        orientation = HORIZONTAL
        setWillNotDraw(false)
        val padH = (10 * density).toInt()
        val padV = (9 * density).toInt()
        // 左侧留给强调条 + 间距
        setPadding((accentW + 10f * density).toInt(), padV, padH, padV)
        minimumWidth = (200 * density).toInt()

        val textMax = (236 * density).toInt()
        val col = LinearLayout(context).apply {
            orientation = VERTICAL
            layoutParams = LayoutParams(LayoutParams.WRAP_CONTENT, LayoutParams.WRAP_CONTENT)
        }
        titleView = TextView(context).apply {
            setTextSize(TypedValue.COMPLEX_UNIT_SP, 14f)
            typeface = Typeface.create(Typeface.DEFAULT, Typeface.BOLD)
            maxLines = 2
            ellipsize = TextUtils.TruncateAt.END
            includeFontPadding = false
            maxWidth = textMax
        }
        siteView = TextView(context).apply {
            setTextSize(TypedValue.COMPLEX_UNIT_SP, 12f)
            maxLines = 1
            ellipsize = TextUtils.TruncateAt.END
            includeFontPadding = false
            maxWidth = textMax
            val lp = LayoutParams(LayoutParams.WRAP_CONTENT, LayoutParams.WRAP_CONTENT)
            lp.topMargin = (3 * density).toInt()
            layoutParams = lp
        }
        descView = TextView(context).apply {
            setTextSize(TypedValue.COMPLEX_UNIT_SP, 13f)
            maxLines = 3
            ellipsize = TextUtils.TruncateAt.END
            includeFontPadding = false
            maxWidth = textMax
            val lp = LayoutParams(LayoutParams.WRAP_CONTENT, LayoutParams.WRAP_CONTENT)
            lp.topMargin = (4 * density).toInt()
            layoutParams = lp
        }
        col.addView(titleView)
        col.addView(siteView)
        col.addView(descView)
        addView(col)
    }

    fun bind(
        data: ChatLinkPreviewData,
        outgoing: Boolean,
        accent: Int = 0xFF7A5AF8.toInt(),
    ) {
        previewUrl = data.url
        applyChrome(outgoing, accent)
        val title = data.title.ifBlank { data.siteName }.ifBlank { hostFallback(data.url) }
        titleView.text = title
        titleView.visibility = if (title.isNotBlank()) VISIBLE else GONE

        val site = when {
            data.siteName.isBlank() -> ""
            data.siteName.equals(title, ignoreCase = true) -> ""
            title.contains(data.siteName) -> ""
            else -> data.siteName
        }
        siteView.text = site
        siteView.visibility = if (site.isNotBlank()) VISIBLE else GONE

        val desc = data.description
        descView.text = desc
        descView.visibility = if (desc.isNotBlank()) VISIBLE else GONE
        invalidate()
    }

    fun applyChrome(outgoing: Boolean, accent: Int = 0xFF7A5AF8.toInt()) {
        if (outgoing) {
            bgPaint.color = ColorUtils.setAlphaComponent(0xFFFFFFFF.toInt(), 40)
            accentPaint.color = 0xE6FFFFFF.toInt()
            titleView.setTextColor(0xFFFFFFFF.toInt())
            siteView.setTextColor(0xD9FFFFFF.toInt())
            descView.setTextColor(0xCCFFFFFF.toInt())
        } else {
            bgPaint.color = ColorUtils.setAlphaComponent(accent, 22)
            accentPaint.color = accent
            titleView.setTextColor(0xFF1A1A1A.toInt())
            siteView.setTextColor(ColorUtils.setAlphaComponent(accent, 220))
            descView.setTextColor(0xFF4A4A55.toInt())
        }
        invalidate()
    }

    override fun onSizeChanged(w: Int, h: Int, oldw: Int, oldh: Int) {
        super.onSizeChanged(w, h, oldw, oldh)
        bgPath.reset()
        bgPath.addRoundRect(0f, 0f, w.toFloat(), h.toFloat(), radius, radius, Path.Direction.CW)
        val inset = 7f * density
        accentRect.set(
            6f * density,
            inset,
            6f * density + accentW,
            h - inset,
        )
    }

    override fun dispatchDraw(canvas: Canvas) {
        canvas.drawPath(bgPath, bgPaint)
        val barR = accentW / 2f
        canvas.drawRoundRect(accentRect, barR, barR, accentPaint)
        super.dispatchDraw(canvas)
    }

    private fun hostFallback(url: String): String =
        runCatching { java.net.URI(url).host.orEmpty().removePrefix("www.") }.getOrDefault(url)

    companion object {
        const val VIEW_TAG = "chat_link_preview"
    }
}
