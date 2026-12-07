package ge.mo.lin.feature.mine

import android.annotation.SuppressLint
import android.content.Context
import android.graphics.Canvas
import android.graphics.Color
import android.graphics.Outline
import android.graphics.Paint
import android.graphics.PorterDuff
import android.graphics.PorterDuffXfermode
import android.graphics.RectF
import android.graphics.Typeface
import android.graphics.drawable.GradientDrawable
import android.text.TextPaint
import android.util.AttributeSet
import android.util.TypedValue
import android.view.Gravity
import android.view.MotionEvent
import android.view.View
import android.view.ViewConfiguration
import android.view.ViewOutlineProvider
import android.widget.HorizontalScrollView
import android.widget.LinearLayout
import androidx.core.graphics.ColorUtils
import ge.mo.lin.common.network.ChatMessage
import ge.mo.lin.common.prefs.ChatThemePalette
import kotlin.math.abs
import kotlin.math.ceil
import kotlin.math.max
import kotlin.math.min

/**
 * 私聊气泡内现代表格（跟随 [ChatThemePalette]）：
 * 全主题统一：浅主题色表头 + 白表身；四角圆角；单元格含左右竖线。
 */
class ChatMarkdownTableView @JvmOverloads constructor(
    context: Context,
    attrs: AttributeSet? = null,
) : LinearLayout(context, attrs) {

    private val density = resources.displayMetrics.density
    private var cornerRadiusPx = 16f * density
    private var borderColor: Int = Color.TRANSPARENT
    private var borderWidthPx: Float = 1f
    private val roundRect = RectF()
    private val maskPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        xfermode = PorterDuffXfermode(PorterDuff.Mode.DST_IN)
        style = Paint.Style.FILL
        color = Color.BLACK
    }
    private val borderPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        style = Paint.Style.STROKE
    }
    var boundTableWidthPx: Int = 0
        private set
    private var spoilerOwnerMessage: ChatMessage? = null
    private var spoilerRowIndex = -1

    /** 同一条消息里的第几张表：两张表共用 "td0_0" 会让揭开状态串台。 */
    private var tableIndex = 0

    init {
        orientation = VERTICAL
        clipToPadding = true
        clipChildren = true
        clipToOutline = true
        outlineProvider = object : ViewOutlineProvider() {
            override fun getOutline(view: View, outline: Outline) {
                if (view.width <= 0 || view.height <= 0) {
                    outline.setEmpty()
                    return
                }
                val r = cornerRadiusPx.coerceAtMost(minOf(view.width, view.height) / 2f)
                outline.setRoundRect(0, 0, view.width, view.height, r.coerceAtLeast(0f))
            }
        }
        elevation = 0f
        setWillNotDraw(false)
    }

    /** 圆角裁切 + 外框描边（维持四角圆角）。 */
    override fun draw(canvas: Canvas) {
        if (width <= 0 || height <= 0) {
            super.draw(canvas)
            return
        }
        val r = cornerRadiusPx.coerceAtMost(minOf(width, height) / 2f).coerceAtLeast(0f)
        val layer = canvas.saveLayer(0f, 0f, width.toFloat(), height.toFloat(), null)
        super.draw(canvas)
        roundRect.set(0f, 0f, width.toFloat(), height.toFloat())
        canvas.drawRoundRect(roundRect, r, r, maskPaint)
        canvas.restoreToCount(layer)
        if (borderWidthPx > 0f && Color.alpha(borderColor) > 0) {
            val half = borderWidthPx / 2f
            borderPaint.color = borderColor
            borderPaint.strokeWidth = borderWidthPx
            roundRect.set(half, half, width - half, height - half)
            val br = (r - half).coerceAtLeast(0f)
            canvas.drawRoundRect(roundRect, br, br, borderPaint)
        }
    }

    private data class Style(
        val bg: Int,
        val headerBg: Int,
        val headerBgEnd: Int,
        val text: Int,
        val headerText: Int,
        val divider: Int,
        val stroke: Int,
    )

    @Suppress("UNUSED_PARAMETER")
    private fun resolveStyle(outgoing: Boolean, theme: ChatThemePalette): Style {
        val header = ColorUtils.blendARGB(theme.soft, theme.accent, 0.10f)
        val headerEnd = ColorUtils.blendARGB(theme.soft, theme.button, 0.45f)
        return Style(
            bg = Color.WHITE,
            headerBg = header,
            headerBgEnd = headerEnd,
            text = theme.ink,
            headerText = ColorUtils.blendARGB(theme.onButton, theme.ink, 0.18f),
            divider = theme.border,
            stroke = theme.border,
        )
    }

    fun bind(
        data: ChatLimitedMarkdown.TableData,
        outgoing: Boolean,
        theme: ChatThemePalette = ChatThemePalette.current(),
        maxViewportWidthPx: Int = 0,
        message: ChatMessage? = null,
        tableIndex: Int = 0,
    ) {
        removeAllViews()
        spoilerOwnerMessage = message
        this.tableIndex = tableIndex
        if (data.headers.isEmpty() || data.rows.isEmpty()) return
        val cols = data.headers.size.coerceIn(2, 6)
        val headers = data.headers.take(cols)
        val aligns = (0 until cols).map { data.aligns.getOrElse(it) { ChatLimitedMarkdown.Align.LEFT } }
        val rows = data.rows.map { row ->
            (0 until cols).map { idx -> row.getOrElse(idx) { "" } }
        }

        cornerRadiusPx = 16f * density
        val radius = cornerRadiusPx
        val hairW = (1f * density).toInt().coerceAtLeast(1)
        val style = resolveStyle(outgoing, theme)
        borderColor = style.stroke
        borderWidthPx = hairW.toFloat()
        background = GradientDrawable().apply {
            setColor(style.bg)
            cornerRadius = radius
        }
        setPadding(0, 0, 0, 0)
        clipToOutline = true
        invalidateOutline()

        val padH = (12f * density).toInt()
        val minCol = (68f * density).toInt()
        val maxCol = (108f * density).toInt()
        val bodySp = 13f
        val headerSp = 13f

        val contentDriven = measureMaxContentColWidth(
            headers = headers,
            rows = rows,
            padH = padH,
            minCol = minCol,
            maxCol = maxCol,
            bodySp = bodySp,
            headerSp = headerSp,
        )
        // 竖线：左外框 + 列间 + 右外框 = cols + 1
        val vLineCount = cols + 1
        val hairs = hairW * vLineCount
        val viewport = maxViewportWidthPx.coerceAtLeast(0)
        val uniform = when {
            viewport <= 0 -> contentDriven
            minCol * cols + hairs <= viewport -> {
                val fit = (viewport - hairs) / cols
                min(contentDriven, fit).coerceAtLeast(minCol)
            }
            else -> minCol
        }
        val colWidths = IntArray(cols) { uniform }
        val tableWidth = uniform * cols + hairs
        boundTableWidthPx = tableWidth
        minimumWidth = tableWidth

        spoilerRowIndex = -1
        addDataRow(
            cells = headers,
            aligns = aligns,
            colWidths = colWidths,
            tableWidth = tableWidth,
            header = true,
            style = style,
            hairW = hairW,
            padH = padH,
            textSp = headerSp,
            rowIndex = -1,
        )
        addView(
            View(context).apply { setBackgroundColor(style.divider) },
            LayoutParams(tableWidth, hairW),
        )
        rows.forEachIndexed { index, row ->
            spoilerRowIndex = index
            addDataRow(
                cells = row,
                aligns = aligns,
                colWidths = colWidths,
                tableWidth = tableWidth,
                header = false,
                style = style,
                hairW = hairW,
                padH = padH,
                textSp = bodySp,
                rowIndex = index,
            )
            if (index < rows.lastIndex) {
                addView(
                    View(context).apply { setBackgroundColor(style.divider) },
                    LayoutParams(tableWidth, hairW),
                )
            }
        }
        spoilerRowIndex = -1
    }

    private fun measureMaxContentColWidth(
        headers: List<CharSequence>,
        rows: List<List<CharSequence>>,
        padH: Int,
        minCol: Int,
        maxCol: Int,
        bodySp: Float,
        headerSp: Float,
    ): Int {
        val headerPaint = TextPaint(Paint.ANTI_ALIAS_FLAG).apply {
            textSize = TypedValue.applyDimension(
                TypedValue.COMPLEX_UNIT_SP, headerSp, resources.displayMetrics,
            )
            typeface = Typeface.DEFAULT_BOLD
        }
        val bodyPaint = TextPaint(Paint.ANTI_ALIAS_FLAG).apply {
            textSize = TypedValue.applyDimension(
                TypedValue.COMPLEX_UNIT_SP, bodySp, resources.displayMetrics,
            )
        }
        var maxIdeal = minCol
        fun consider(text: CharSequence, paint: TextPaint) {
            val ideal = ceil(paint.measureText(text.toString())).toInt() + padH * 2
            maxIdeal = max(maxIdeal, ideal.coerceIn(minCol, maxCol))
        }
        headers.forEach { consider(it, headerPaint) }
        rows.forEach { row -> row.forEach { consider(it, bodyPaint) } }
        return maxIdeal
    }

    private fun addDataRow(
        cells: List<CharSequence>,
        aligns: List<ChatLimitedMarkdown.Align>,
        colWidths: IntArray,
        tableWidth: Int,
        header: Boolean,
        style: Style,
        hairW: Int,
        padH: Int,
        textSp: Float,
        rowIndex: Int,
    ) {
        val padV = (10f * density).toInt()
        val row = LinearLayout(context).apply {
            orientation = HORIZONTAL
            gravity = Gravity.CENTER_VERTICAL
            clipToPadding = true
            clipChildren = true
            minimumWidth = tableWidth
            if (header) {
                background = GradientDrawable(
                    GradientDrawable.Orientation.LEFT_RIGHT,
                    intArrayOf(style.headerBg, style.headerBgEnd),
                )
            }
        }
        // 左竖线
        row.addView(
            View(context).apply { setBackgroundColor(style.divider) },
            LayoutParams(hairW, LayoutParams.MATCH_PARENT),
        )
        cells.forEachIndexed { index, cell ->
            if (index > 0) {
                row.addView(
                    View(context).apply { setBackgroundColor(style.divider) },
                    LayoutParams(hairW, LayoutParams.MATCH_PARENT),
                )
            }
            val colW = colWidths.getOrElse(index) { (68f * density).toInt() }
            val tv = ChatMessageTextView(context).apply {
                val owner = spoilerOwnerMessage
                // scope 必须带表序号：同一消息的两张表不能共用同一个持久化 key
                val scope = if (header) {
                    ChatTableSpoilerScope.header(tableIndex, index)
                } else {
                    ChatTableSpoilerScope.cell(tableIndex, rowIndex, index)
                }
                text = if (owner != null) {
                    cell.withSpoilerPersistState(owner, scope)
                } else {
                    cell
                }
                setTextSize(TypedValue.COMPLEX_UNIT_SP, textSp)
                setTextColor(if (header) style.headerText else style.text)
                if (header) {
                    setTypeface(Typeface.create(Typeface.DEFAULT, Typeface.BOLD))
                    letterSpacing = 0.02f
                } else {
                    letterSpacing = 0.01f
                }
                includeFontPadding = false
                maxLines = 3
                setSingleLine(false)
                ellipsize = android.text.TextUtils.TruncateAt.END
                setPadding(padH, padV, padH, padV)
                gravity = when (aligns.getOrNull(index) ?: ChatLimitedMarkdown.Align.LEFT) {
                    ChatLimitedMarkdown.Align.CENTER -> Gravity.CENTER
                    ChatLimitedMarkdown.Align.RIGHT -> Gravity.END or Gravity.CENTER_VERTICAL
                    ChatLimitedMarkdown.Align.LEFT -> Gravity.START or Gravity.CENTER_VERTICAL
                }
            }
            row.addView(tv, LayoutParams(colW, LayoutParams.WRAP_CONTENT))
        }
        // 右竖线
        row.addView(
            View(context).apply { setBackgroundColor(style.divider) },
            LayoutParams(hairW, LayoutParams.MATCH_PARENT),
        )
        addView(row, LayoutParams(tableWidth, LayoutParams.WRAP_CONTENT))
    }

    override fun onSizeChanged(w: Int, h: Int, oldw: Int, oldh: Int) {
        super.onSizeChanged(w, h, oldw, oldh)
        invalidateOutline()
    }

    companion object {
        const val VIEW_TAG = "chat_md_table_scroll"

        fun wrap(
            context: Context,
            data: ChatLimitedMarkdown.TableData,
            outgoing: Boolean,
            theme: ChatThemePalette = ChatThemePalette.current(),
            maxWidthPx: Int,
            message: ChatMessage? = null,
            tableIndex: Int = 0,
        ): HorizontalScrollView {
            val table = ChatMarkdownTableView(context)
            table.bind(
                data = data,
                outgoing = outgoing,
                theme = theme,
                maxViewportWidthPx = maxWidthPx.coerceAtLeast(1),
                message = message,
                tableIndex = tableIndex,
            )
            val tableWidth = table.boundTableWidthPx.coerceAtLeast(1)
            val density = context.resources.displayMetrics.density
            val needScroll = tableWidth > maxWidthPx
            return ChatMarkdownTableScrollView(context).apply {
                tag = VIEW_TAG
                isFillViewport = !needScroll
                // 宽表可横滑，但不显示底部滚动条
                isHorizontalScrollBarEnabled = false
                isVerticalScrollBarEnabled = false
                overScrollMode = if (needScroll) OVER_SCROLL_IF_CONTENT_SCROLLS else OVER_SCROLL_NEVER
                clipToPadding = false
                clipChildren = true
                isClickable = true
                isLongClickable = true
                setPadding(0, (2f * density).toInt(), 0, (2f * density).toInt())
                addView(table, LayoutParams(tableWidth, LayoutParams.WRAP_CONTENT))
                layoutParams = LinearLayout.LayoutParams(
                    (if (needScroll) maxWidthPx else tableWidth).coerceAtLeast(1),
                    LinearLayout.LayoutParams.WRAP_CONTENT,
                )
            }
        }
    }
}

/** 宽表横滑：水平拖动时禁止父 RecyclerView 抢事件，竖直拖动则交还。 */
class ChatMarkdownTableScrollView @JvmOverloads constructor(
    context: Context,
    attrs: AttributeSet? = null,
) : HorizontalScrollView(context, attrs) {

    private val touchSlop = ViewConfiguration.get(context).scaledTouchSlop
    private var downX = 0f
    private var downY = 0f
    private var draggingHoriz = false

    init {
        isHorizontalScrollBarEnabled = false
        isVerticalScrollBarEnabled = false
    }

    @SuppressLint("ClickableViewAccessibility")
    override fun onInterceptTouchEvent(ev: MotionEvent): Boolean {
        when (ev.actionMasked) {
            MotionEvent.ACTION_DOWN -> {
                downX = ev.x
                downY = ev.y
                draggingHoriz = false
                parent?.requestDisallowInterceptTouchEvent(true)
            }
            MotionEvent.ACTION_MOVE -> {
                val dx = abs(ev.x - downX)
                val dy = abs(ev.y - downY)
                if (!draggingHoriz && (dx > touchSlop || dy > touchSlop)) {
                    if (dy > dx) {
                        parent?.requestDisallowInterceptTouchEvent(false)
                    } else {
                        draggingHoriz = true
                        parent?.requestDisallowInterceptTouchEvent(true)
                    }
                }
            }
            MotionEvent.ACTION_UP, MotionEvent.ACTION_CANCEL -> {
                parent?.requestDisallowInterceptTouchEvent(false)
                draggingHoriz = false
            }
        }
        return super.onInterceptTouchEvent(ev)
    }

    override fun onTouchEvent(ev: MotionEvent): Boolean {
        if (ev.actionMasked == MotionEvent.ACTION_UP ||
            ev.actionMasked == MotionEvent.ACTION_CANCEL
        ) {
            parent?.requestDisallowInterceptTouchEvent(false)
            draggingHoriz = false
        }
        return super.onTouchEvent(ev)
    }
}
