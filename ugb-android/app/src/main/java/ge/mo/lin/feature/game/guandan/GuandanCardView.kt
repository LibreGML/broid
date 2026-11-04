package ge.mo.lin.feature.game.guandan

import android.content.Context
import android.graphics.Canvas
import android.graphics.LinearGradient
import android.graphics.Paint
import android.graphics.RectF
import android.graphics.Shader
import android.graphics.Typeface
import android.util.AttributeSet
import android.view.View
import ge.mo.lin.common.network.GuandanCard

/**
 * 掼蛋牌面：白底圆角；左上点数+花色；中央大花色；
 * 手牌保留对角倒置；桌牌省略倒置以免小尺寸叠死。
 * 选中描金；级/配右上角小标。分区按 fontMetrics，互不叠压。
 */
class GuandanCardView @JvmOverloads constructor(
    context: Context,
    attrs: AttributeSet? = null,
) : View(context, attrs) {

    enum class SizeMode { HAND, TABLE }

    private val dens = resources.displayMetrics.density
    private val shadow = Paint(Paint.ANTI_ALIAS_FLAG).apply { color = 0x33000000 }
    private val bg = Paint(Paint.ANTI_ALIAS_FLAG)
    private val stroke = Paint(Paint.ANTI_ALIAS_FLAG).apply { style = Paint.Style.STROKE }
    private val text = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        typeface = Typeface.create(Typeface.DEFAULT, Typeface.BOLD)
        isFakeBoldText = true
    }
    private val tmp = RectF()
    private var rankLabel = ""
    private var suitLabel = ""
    private var ink = 0xFF212121.toInt()
    private var levelCard = false
    private var wild = false
    private var joker = false
    private var sizeMode = SizeMode.HAND

    var selectedCard: Boolean = false
        set(value) {
            field = value
            translationY = 0f
            invalidate()
        }

    fun selectionRaisePx(): Int {
        if (sizeMode != SizeMode.HAND) return 0
        val landscape = resources.configuration.orientation ==
            android.content.res.Configuration.ORIENTATION_LANDSCAPE
        return ((if (landscape) 8f else 12f) * dens).toInt()
    }

    fun setSizeMode(mode: SizeMode) {
        sizeMode = mode
        requestLayout()
        invalidate()
    }

    fun bind(card: GuandanCard, level: Int) {
        joker = card.suit == "J"
        rankLabel = GuandanText.rank(card.rank)
        suitLabel = if (joker) "★" else GuandanText.suit(card.suit)
        ink = if (GuandanText.isRed(card)) 0xFFC62828.toInt() else 0xFF1B1B1B.toInt()
        levelCard = !joker && card.rank == level
        wild = levelCard && card.suit == "H"
        contentDescription = GuandanText.card(card)
        invalidate()
    }

    override fun onMeasure(widthMeasureSpec: Int, heightMeasureSpec: Int) {
        val landscape = resources.configuration.orientation ==
            android.content.res.Configuration.ORIENTATION_LANDSCAPE
        val (w, h) = when (sizeMode) {
            // 手牌再略放大，角标/中花更清晰；桌牌保持紧凑
            SizeMode.HAND -> if (landscape) 48f to 68f else 54f to 80f
            SizeMode.TABLE -> if (landscape) 32f to 46f else 38f to 56f
        }
        setMeasuredDimension((w * dens).toInt(), (h * dens).toInt())
    }

    override fun onDraw(canvas: Canvas) {
        val inset = 2f * dens
        // 轻微圆角即可，避免「胶囊牌」观感
        val radius = 3f * dens
        val innerR = (radius - 0.4f * dens).coerceAtLeast(1.2f * dens)
        tmp.set(inset + dens, inset + 1.6f * dens, width - inset + dens * 0.4f, height - inset + dens)
        canvas.drawRoundRect(tmp, radius, radius, shadow)

        tmp.set(inset, inset, width - inset, height - inset)
        bg.shader = LinearGradient(
            0f, 0f, 0f, height.toFloat(),
            when {
                selectedCard -> 0xFFFFFDE7.toInt()
                joker && ink == 0xFFC62828.toInt() -> 0xFFFFEBEE.toInt()
                joker -> 0xFFECEFF1.toInt()
                else -> 0xFFFFFFFF.toInt()
            },
            0xFFF0F4F8.toInt(),
            Shader.TileMode.CLAMP,
        )
        canvas.drawRoundRect(tmp, radius, radius, bg)
        bg.shader = null

        stroke.strokeWidth = 1f * dens
        stroke.color = 0x33FFFFFF
        tmp.inset(0.6f * dens, 0.6f * dens)
        canvas.drawRoundRect(tmp, innerR, innerR, stroke)
        tmp.inset(-0.6f * dens, -0.6f * dens)

        stroke.strokeWidth = (if (selectedCard) 2.2f else 1.3f) * dens
        stroke.color = if (selectedCard) 0xFFFFA000.toInt() else 0xFF90A4AE.toInt()
        canvas.drawRoundRect(tmp, radius, radius, stroke)

        val table = sizeMode == SizeMode.TABLE
        val pad = (if (table) 2.0f else 3.0f) * dens
        val faceL = inset + pad
        val faceT = inset + pad
        val faceR = width - inset - pad
        val faceB = height - inset - pad
        val faceH = (faceB - faceT).coerceAtLeast(1f)

        if (joker) {
            drawJokerFace(canvas, table, faceL, faceT, faceB, faceH)
        } else {
            drawPipFace(canvas, table, faceL, faceT, faceB, faceH)
        }

        if (wild || levelCard) {
            drawLevelBadge(canvas, faceR, faceT, table)
        }
    }

    /**
     * 普通牌分区：
     * - 上带：点数 + 小花色（列）
     * - 中带：唯一大花色（垂直居中，字高吃满中带 ≤78%）
     * - 下带：仅 HAND 画倒置角标；TABLE 留白，避免 32dp 级桌牌三层糊死
     */
    private fun drawPipFace(
        canvas: Canvas,
        table: Boolean,
        faceL: Float,
        faceT: Float,
        faceB: Float,
        faceH: Float,
    ) {
        val drawInvert = !table
        // 角标最多占上带 28%（有倒置时上下各留），保证中带 ≥44%
        val cornerBudget = faceH * (if (drawInvert) 0.26f else 0.24f)
        val rankSp = (cornerBudget * (if (rankLabel.length > 1) 0.52f else 0.58f)).coerceAtLeast(8f * dens * 0.55f)
        val suitSp = (cornerBudget * 0.38f).coerceAtLeast(6f * dens * 0.55f)
        val gap = dens * 0.6f

        text.color = ink
        text.textAlign = Paint.Align.LEFT

        text.textSize = rankSp
        var fm = text.fontMetrics
        val rankBaseline = faceT - fm.ascent
        canvas.drawText(rankLabel, faceL, rankBaseline, text)
        val rankBottom = rankBaseline + fm.descent

        text.textSize = suitSp
        fm = text.fontMetrics
        val suitBaseline = rankBottom + gap - fm.ascent
        canvas.drawText(suitLabel, faceL, suitBaseline, text)
        val cornerBottom = suitBaseline + fm.descent

        val topUsed = cornerBottom - faceT
        val bottomReserve = if (drawInvert) topUsed else faceH * 0.08f
        val midTop = cornerBottom + faceH * 0.04f
        val midBot = faceB - bottomReserve - faceH * 0.04f
        val midH = (midBot - midTop).coerceAtLeast(faceH * 0.40f)

        text.textAlign = Paint.Align.CENTER
        // 中花目标字高：桌牌更克制，避免「胖成一团」
        var centerSp = midH * (if (table) 0.58f else 0.68f)
        text.textSize = centerSp
        fm = text.fontMetrics
        var glyphH = -fm.ascent + fm.descent
        if (glyphH > midH * 0.92f) {
            centerSp *= (midH * 0.92f) / glyphH
            text.textSize = centerSp
            fm = text.fontMetrics
            glyphH = -fm.ascent + fm.descent
        }
        val midCenterY = midTop + midH / 2f
        val centerBaseline = midCenterY - (fm.ascent + fm.descent) / 2f
        // 硬性夹紧：中花顶不低于角标底，底不侵入下带
        val glyphTop = centerBaseline + fm.ascent
        val glyphBot = centerBaseline + fm.descent
        var adjBaseline = centerBaseline
        if (glyphTop < midTop) adjBaseline += (midTop - glyphTop)
        if (glyphBot > midBot) adjBaseline -= (glyphBot - midBot)
        canvas.drawText(suitLabel, width / 2f, adjBaseline, text)

        if (drawInvert) {
            canvas.save()
            canvas.rotate(180f, width / 2f, height / 2f)
            text.textAlign = Paint.Align.LEFT
            text.color = ink
            text.textSize = rankSp
            fm = text.fontMetrics
            val invRankBaseline = faceT - fm.ascent
            canvas.drawText(rankLabel, faceL, invRankBaseline, text)
            val invRankBottom = invRankBaseline + fm.descent
            text.textSize = suitSp
            fm = text.fontMetrics
            canvas.drawText(suitLabel, faceL, invRankBottom + gap - fm.ascent, text)
            canvas.restore()
        }
    }

    private fun drawLevelBadge(canvas: Canvas, faceR: Float, faceT: Float, table: Boolean) {
        val mark = if (wild) "配" else "级"
        text.textSize = (if (table) 7.2f else 8.8f) * dens
        text.textAlign = Paint.Align.RIGHT
        text.color = if (wild) 0xFFE65100.toInt() else 0xFF546E7A.toInt()
        val fm = text.fontMetrics
        canvas.drawText(mark, faceR - 0.4f * dens, faceT - fm.ascent, text)
    }

    private fun drawJokerFace(
        canvas: Canvas,
        table: Boolean,
        faceL: Float,
        faceT: Float,
        faceB: Float,
        faceH: Float,
    ) {
        text.color = ink
        // 角标一律单字，避免与底标「大王/小王」双写叠成一团
        val corner = when (rankLabel) {
            "大王" -> "大"
            "小王" -> "小"
            else -> rankLabel
        }
        text.textAlign = Paint.Align.LEFT
        text.textSize = faceH * (if (table) 0.20f else 0.18f)
        var fm = text.fontMetrics
        val topBaseline = faceT - fm.ascent
        canvas.drawText(corner, faceL, topBaseline, text)
        val topBottom = topBaseline + fm.descent

        text.textAlign = Paint.Align.CENTER
        // 星略小，给角标/底标留空，避免「小+星+小王」糊成一列
        text.textSize = faceH * (if (table) 0.30f else 0.28f)
        fm = text.fontMetrics
        val gap = faceH * 0.10f
        val starHalf = (-fm.ascent + fm.descent) / 2f
        val nameReserve = if (table) faceH * 0.06f else faceH * 0.24f
        val minCenter = topBottom + gap + starHalf
        val maxCenter = faceB - nameReserve - starHalf
        val prefer = faceT + faceH * (if (table) 0.55f else 0.46f)
        val starCenterY = minOf(maxOf(minCenter, prefer), maxCenter)
        val starBaseline = starCenterY - (fm.ascent + fm.descent) / 2f
        canvas.drawText(suitLabel, width / 2f, starBaseline, text)

        if (!table) {
            text.textSize = faceH * 0.14f
            fm = text.fontMetrics
            val belowStar = starCenterY + starHalf + faceH * 0.08f - fm.ascent
            val maxBaseline = faceB + fm.ascent
            canvas.drawText(rankLabel, width / 2f, minOf(belowStar, maxBaseline), text)
        }
    }
}
