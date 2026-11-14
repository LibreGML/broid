package ge.mo.lin.feature.mine

import android.content.ClipData
import android.content.ClipboardManager
import android.content.Context
import android.graphics.Canvas
import android.graphics.Rect
import android.graphics.RectF
import android.graphics.drawable.Drawable
import android.os.SystemClock
import android.text.Layout
import android.text.Spannable
import android.text.SpannableStringBuilder
import android.text.Spanned
import android.util.AttributeSet
import android.view.Choreographer
import android.view.MotionEvent
import androidx.appcompat.widget.AppCompatTextView
import androidx.core.content.ContextCompat
import androidx.core.graphics.ColorUtils
import ge.mo.lin.R
import ge.mo.lin.common.network.ChatMessage
import ge.mo.lin.common.prefs.ChatSpoilerRevealStore
import ge.mo.lin.common.ui.UgbTip
import kotlin.math.cos
import kotlin.math.max
import kotlin.math.min
import kotlin.math.roundToInt
import kotlin.math.sin

/**
 * 私聊正文：代码块 / 行内代码点按复制 + Telegram 风格剧透。
 */
class ChatMessageTextView @JvmOverloads constructor(
    context: Context,
    attrs: AttributeSet? = null,
    defStyleAttr: Int = android.R.attr.textViewStyle,
) : AppCompatTextView(context, attrs, defStyleAttr) {

    /** 绑定中的消息；揭开后写入 [ChatSpoilerRevealStore] */
    var spoilerOwnerMessage: ChatMessage? = null

    private val fill = android.graphics.Paint(android.graphics.Paint.ANTI_ALIAS_FLAG).apply {
        style = android.graphics.Paint.Style.FILL
    }
    private val blockRect = RectF()
    private val iconDest = Rect()
    private val hotspots = ArrayList<CopyHotspot>(2)
    private val blockDrawList = ArrayList<BlockDraw>(2)
    private val activeSpoilers = ArrayList<ChatSpoilerSpan>(2)
    private var downHotspot: CopyHotspot? = null
    private var downSpoiler: ChatSpoilerSpan? = null

    private var spoilerAnimating = false
    private var frameTimeSec = 0f
    private var lastFrameNs = 0L

    /**
     * 揭开会话挂在 View 上，用 Choreographer 时钟推进（不用 ValueAnimator：
     * cancel() 也会回调 onAnimationEnd，消息重绑 setText 会把擦除掐成「猛的一下」）。
     */
    private var revealSpan: ChatSpoilerSpan? = null
    private var revealRegions: List<RectF> = emptyList()
    private var revealBaselines: FloatArray = FloatArray(0)
    private var revealParticles: FloatArray = ChatSpoilerSpan.Empty
    private var revealRgb: Int = 0
    private var revealProgress: Float = 0f
    private var revealStartElapsedMs: Long = 0L
    private var suppressSetTextCancel = false

    private val frameCallback = object : Choreographer.FrameCallback {
        override fun doFrame(frameTimeNanos: Long) {
            if (!spoilerAnimating) return
            if (lastFrameNs != 0L) {
                val dt = ((frameTimeNanos - lastFrameNs).coerceAtMost(50_000_000L)) / 1_000_000_000f
                frameTimeSec += dt
            }
            lastFrameNs = frameTimeNanos
            advanceRevealClock()
            invalidate()
            if (spoilerAnimating) {
                Choreographer.getInstance().postFrameCallback(this)
            }
        }
    }

    private data class CopyHotspot(val hit: RectF, val code: String)
    private data class BlockDraw(
        val rect: RectF,
        val radius: Float,
        val color: Int,
        val iconTint: Int,
        val iconBounds: Rect,
    )

    override fun onAttachedToWindow() {
        super.onAttachedToWindow()
        syncSpoilerTicker()
    }

    override fun onDetachedFromWindow() {
        stopSpoilerTicker()
        cancelReveal(/* finish = */ false)
        super.onDetachedFromWindow()
    }

    override fun setText(text: CharSequence?, type: BufferType?) {
        if (!suppressSetTextCancel) {
            cancelReveal(finish = false)
        }
        // 含遮罩时保持可变 Spannable，揭开才能 removeSpan，且不影响同句其它遮罩
        val spanned = text as? Spanned
        val hasSpoiler = spanned != null &&
            spanned.getSpans(0, spanned.length, ChatSpoilerSpan::class.java).isNotEmpty()
        if (hasSpoiler) {
            val mutable = text as? SpannableStringBuilder ?: SpannableStringBuilder(text)
            super.setText(mutable, BufferType.SPANNABLE)
        } else {
            super.setText(text, type)
        }
        post {
            recomputeDecor()
            syncSpoilerTicker()
            invalidate()
        }
    }

    override fun onLayout(changed: Boolean, left: Int, top: Int, right: Int, bottom: Int) {
        super.onLayout(changed, left, top, right, bottom)
        recomputeDecor()
        syncSpoilerTicker()
    }

    override fun onDraw(canvas: Canvas) {
        if (blockDrawList.isEmpty() && activeSpoilers.isEmpty() && revealSpan == null) {
            recomputeDecor()
        }
        if (blockDrawList.isNotEmpty()) {
            canvas.save()
            canvas.translate(totalPaddingLeft.toFloat(), totalPaddingTop.toFloat())
            for (block in blockDrawList) {
                fill.color = block.color
                canvas.drawRoundRect(block.rect, block.radius, block.radius, fill)
                val drawable = copyDrawable(block.iconTint) ?: continue
                drawable.bounds = block.iconBounds
                drawable.draw(canvas)
            }
            canvas.restore()
        }
        super.onDraw(canvas)
        canvas.save()
        canvas.translate(totalPaddingLeft.toFloat(), totalPaddingTop.toFloat())
        val dens = resources.displayMetrics.density
        val t = frameTimeSec
        // 仅绘制「正在揭开」的擦除动画；其余未揭开遮罩由 ChatSpoilerSpan.draw 自绘
        // （系统传入的 x/baseline，同句揭开一个时其它不会空白）
        if (revealSpan != null && revealProgress < 1f) {
            drawWipeReveal(
                canvas = canvas,
                span = revealSpan!!,
                regions = revealRegions,
                baselines = revealBaselines,
                parts = revealParticles,
                rgb = revealRgb,
                progress = revealProgress,
                dens = dens,
                timeSec = t,
            )
        }
        canvas.restore()
    }

    /**
     * 从左到右揭开：扫过线左侧露字，右侧只留运动颗粒（无底色），前沿有竖线。
     */
    private fun drawWipeReveal(
        canvas: Canvas,
        span: ChatSpoilerSpan,
        regions: List<RectF>,
        baselines: FloatArray,
        parts: FloatArray,
        rgb: Int,
        progress: Float,
        dens: Float,
        timeSec: Float,
    ) {
        if (regions.isEmpty()) return
        val p = progress.coerceIn(0f, 1f)
        val feather = 8f * dens
        val tp = android.graphics.Paint(paint).apply {
            isAntiAlias = true
            color = currentTextColor
        }
        var textOffset = 0
        for (regionIdx in regions.indices) {
            val region = regions[regionIdx]
            val wipeX = region.left + region.width() * p
            val baseline = if (regionIdx < baselines.size) {
                baselines[regionIdx]
            } else {
                region.top - paint.ascent()
            }

            // 1) 左侧已揭开：裁切后画文字
            if (wipeX > region.left + 0.5f) {
                canvas.save()
                canvas.clipRect(region.left - 1f, region.top - 1f, wipeX, region.bottom + 1f)
                val lineText = if (regions.size == 1) {
                    span.plainText
                } else {
                    val avail = region.width()
                    val full = span.plainText
                    var end = textOffset
                    while (end < full.length && tp.measureText(full, textOffset, end + 1) <= avail) {
                        end++
                    }
                    val piece = full.substring(textOffset, end.coerceAtLeast(textOffset))
                    textOffset = end
                    piece
                }
                canvas.drawText(lineText, region.left, baseline, tp)
                canvas.restore()
            }

            // 2) 右侧未揭开：只画颗粒；不 clip 圆角方框，避免边框感
            if (wipeX < region.right - 0.5f) {
                drawParticlesInRegion(
                    canvas = canvas,
                    region = region,
                    regionIdx = regionIdx,
                    parts = parts,
                    rgb = rgb,
                    dens = dens,
                    timeSec = timeSec,
                    edgeFadeLeft = wipeX,
                    edgeFeather = feather,
                )
            }
        }
    }

    private fun drawIdleParticles(
        canvas: Canvas,
        regions: List<RectF>,
        parts: FloatArray,
        rgb: Int,
        dens: Float,
        timeSec: Float,
    ) {
        if (regions.isEmpty()) return
        for (regionIdx in regions.indices) {
            val region = regions[regionIdx]
            if (region.width() < 1f || region.height() < 1f) continue
            if (parts.isNotEmpty()) {
                drawParticlesInRegion(
                    canvas = canvas,
                    region = region,
                    regionIdx = regionIdx,
                    parts = parts,
                    rgb = rgb,
                    dens = dens,
                    timeSec = timeSec,
                    edgeFadeLeft = null,
                    edgeFeather = 0f,
                )
            }
        }
    }

    private fun drawParticlesInRegion(
        canvas: Canvas,
        region: RectF,
        regionIdx: Int,
        parts: FloatArray,
        rgb: Int,
        dens: Float,
        timeSec: Float,
        edgeFadeLeft: Float?,
        edgeFeather: Float,
    ) {
        if (parts.isEmpty()) return
        val jitterAmp = 0.55f * dens
        val stride = ChatSpoilerSpan.STRIDE
        val rw = region.width().coerceAtLeast(1f)
        val rh = region.height().coerceAtLeast(1f)
        val fadeX = (rw * 0.08f).coerceAtLeast(1.2f * dens)
        val fadeY = (rh * 0.14f).coerceAtLeast(1.0f * dens)
        var i = 0
        while (i + stride <= parts.size) {
            if (parts[i].toInt() != regionIdx) {
                i += stride
                continue
            }
            val nx = parts[i + 1]
            val ny = parts[i + 2]
            val radius = parts[i + 3] * dens
            val phase = parts[i + 4]
            val baseA = parts[i + 7]
            val jx = sin(timeSec * 3.2f + phase) * jitterAmp
            val jy = cos(timeSec * 2.7f + phase * 1.4f) * jitterAmp
            val pulse = 0.82f + 0.18f * (0.5f + 0.5f * sin(timeSec * 4.4f + phase))
            val cx = region.left + nx * rw + jx
            val cy = region.top + ny * rh + jy
            var alphaMul = 0.65f + 0.35f * minOf(
                ((cx - region.left) / fadeX).coerceIn(0f, 1f),
                ((region.right - cx) / fadeX).coerceIn(0f, 1f),
                ((cy - region.top) / fadeY).coerceIn(0f, 1f),
                ((region.bottom - cy) / fadeY).coerceIn(0f, 1f),
            )
            if (edgeFadeLeft != null && edgeFeather > 0f) {
                val d = cx - edgeFadeLeft
                if (d < edgeFeather) {
                    alphaMul *= (d / edgeFeather).coerceIn(0f, 1f)
                }
            }
            val alpha = (baseA * pulse * alphaMul * 255f).toInt().coerceIn(0, 255)
            if (alpha >= 8) {
                fill.color = ColorUtils.setAlphaComponent(rgb, alpha)
                canvas.drawCircle(cx, cy, radius, fill)
            }
            i += stride
        }
    }

    /**
     * 供气泡 [OnTouchListener]/GestureDetector] 优先调用。
     * @return true 表示已消费（遮罩/复制热区），调用方勿再交给 GestureDetector。
     */
    fun onSpoilerTouch(event: MotionEvent): Boolean {
        when (event.actionMasked) {
            MotionEvent.ACTION_DOWN -> {
                if (hotspots.isEmpty() && activeSpoilers.isEmpty() && revealSpan == null) {
                    recomputeDecor()
                }
                // 未揭开剧透优先于复制，避免 ||`code`|| 点到复制
                downSpoiler = spoilerAt(event.x, event.y)
                if (downSpoiler != null && revealSpan == null) {
                    downHotspot = null
                    parent?.requestDisallowInterceptTouchEvent(true)
                    return true
                }
                downSpoiler = null
                downHotspot = hotspotAt(event.x, event.y)
                if (downHotspot != null) {
                    parent?.requestDisallowInterceptTouchEvent(true)
                    return true
                }
                return false
            }
            MotionEvent.ACTION_UP -> {
                val down = downHotspot
                downHotspot = null
                if (down != null) {
                    if (down.hit.contains(event.x, event.y)) copyCode(down.code)
                    return true
                }
                val spoiler = downSpoiler
                downSpoiler = null
                if (spoiler != null) {
                    if (spoilerAt(event.x, event.y) === spoiler || regionHit(spoiler, event.x, event.y)) {
                        startReveal(spoiler)
                    }
                    return true
                }
                return false
            }
            MotionEvent.ACTION_CANCEL -> {
                val consumed = downHotspot != null || downSpoiler != null
                downHotspot = null
                downSpoiler = null
                return consumed
            }
            MotionEvent.ACTION_MOVE -> {
                return downSpoiler != null || downHotspot != null
            }
        }
        return false
    }

    override fun dispatchTouchEvent(event: MotionEvent): Boolean {
        // 无 OnTouchListener 时仍可点开；有 Listener 时由 onSpoilerTouch 优先
        if (onSpoilerTouch(event)) return true
        return super.dispatchTouchEvent(event)
    }

    private fun startReveal(span: ChatSpoilerSpan) {
        if (span.isFullyRevealed) return
        // 若上一段揭开动画未结束（View 复用/连点），先收尾再开新的
        if (revealSpan != null && revealSpan !== span) {
            completeReveal(revealSpan!!)
        }
        if (revealSpan === span) return
        if (span.regions.isEmpty() || span.particles.isEmpty()) {
            recomputeDecor()
        }
        if (span.regions.isEmpty()) return

        revealSpan = span
        revealRegions = span.regions.map { RectF(it) }
        revealBaselines = span.regionBaselines.copyOf()
        revealParticles = span.particles.copyOf()
        revealRgb = span.particleRgb
        revealProgress = 0f
        span.revealProgress = 0f
        revealStartElapsedMs = SystemClock.elapsedRealtime()
        syncSpoilerTicker()
        invalidate()
    }

    /** 仪器测试：强制完成揭开（保留 Span，不重排）。 */
    internal fun revealSpoilerForTest(span: ChatSpoilerSpan) {
        if (span.isFullyRevealed) return
        if (revealSpan != null && revealSpan !== span) {
            completeReveal(revealSpan!!)
        } else if (revealSpan === span) {
            completeReveal(span)
            return
        }
        if (layout != null && (span.regions.isEmpty() || span.particles.isEmpty())) {
            recomputeDecor()
        }
        // 即使尚未 layout 出 regions，也直接标记揭开，避免仪器测试卡在空几何上
        revealSpan = null
        revealRegions = emptyList()
        revealBaselines = FloatArray(0)
        revealParticles = ChatSpoilerSpan.Empty
        revealStartElapsedMs = 0L
        revealProgress = 1f
        span.revealProgress = 1f
        persistRevealed(span)
        recomputeDecor()
        syncSpoilerTicker()
        invalidate()
    }

    /** 每帧按真实时间推进 0→1；走完保留 Span 画正文，避免 removeSpan 触发重排。 */
    private fun advanceRevealClock() {
        val span = revealSpan ?: return
        if (revealStartElapsedMs <= 0L) return
        val elapsed = (SystemClock.elapsedRealtime() - revealStartElapsedMs).coerceAtLeast(0L)
        val dur = revealDurationMs().toFloat().coerceAtLeast(1f)
        val raw = (elapsed.toFloat() / dur).coerceIn(0f, 1f)
        // 轻微缓入缓出，但不依赖 ValueAnimator
        val p = if (raw < 0.5f) {
            2f * raw * raw
        } else {
            val t = -2f * raw + 2f
            1f - t * t / 2f
        }
        revealProgress = p
        span.revealProgress = p
        if (raw >= 1f) {
            completeReveal(span)
        }
    }

    private fun completeReveal(span: ChatSpoilerSpan) {
        if (revealSpan != null && revealSpan !== span) return
        revealStartElapsedMs = 0L
        revealProgress = 1f
        // 保留 ReplacementSpan：宽度不变，正文由 span.draw 绘制，整句不重排
        span.revealProgress = 1f
        persistRevealed(span)
        revealSpan = null
        revealRegions = emptyList()
        revealBaselines = FloatArray(0)
        revealParticles = ChatSpoilerSpan.Empty
        recomputeDecor()
        syncSpoilerTicker()
        invalidate()
    }

    private fun persistRevealed(span: ChatSpoilerSpan) {
        val msg = spoilerOwnerMessage
        if (msg != null) {
            val idx = (text as? Spanned)?.spoilerIndexOf(span)
                ?: span.persistIndex
            if (idx >= 0) {
                ChatSpoilerRevealStore.markRevealed(msg, idx, span.plainText, span.persistScope)
                val primary = ChatSpoilerRevealStore.primaryMessageKey(msg)
                if (primary.isNotEmpty()) {
                    span.persistId = ChatSpoilerRevealStore.spoilerPersistId(
                        primary, idx, span.plainText, span.persistScope,
                    )
                }
                return
            }
        }
        if (span.persistId.isNotBlank()) {
            ChatSpoilerRevealStore.markRevealed(span.persistId)
        }
    }

    /** 其余遮罩若丢失 regions/particles（布局重算间隙），立即补齐，防止空白块。 */
    private fun ensureSpoilerDrawable(span: ChatSpoilerSpan, dens: Float) {
        if (span.regions.isNotEmpty() && span.particles.isNotEmpty()) return
        val layout = layout ?: return
        val spanned = text as? Spanned ?: return
        val start = spanned.getSpanStart(span)
        val end = spanned.getSpanEnd(span)
        if (start < 0 || end <= start) return
        fillSpoilerGeometry(span, layout, spanned, start, end, dens)
    }

    private fun cancelReveal(finish: Boolean) {
        val span = revealSpan
        revealStartElapsedMs = 0L
        if (finish && span != null) {
            completeReveal(span)
        } else {
            // 真正中止：不 removeSpan，遮罩保留（重绑时由新 Span 接管）
            if (span != null && revealProgress > 0f && revealProgress < 1f) {
                span.revealProgress = 0f
            }
            revealSpan = null
            revealProgress = 0f
            revealRegions = emptyList()
            revealBaselines = FloatArray(0)
            revealParticles = ChatSpoilerSpan.Empty
        }
    }

    private fun recomputeDecor() {
        hotspots.clear()
        blockDrawList.clear()
        activeSpoilers.clear()
        val layout = layout ?: return
        val spanned = text as? Spanned ?: return
        if (spanned.isEmpty()) return
        recomputeCodeBlocks(layout, spanned)
        recomputeInlineCodeHotspots(layout, spanned)
        recomputeSpoilers(layout, spanned)
    }

    /** 行内代码整段可点复制（无图标）；未揭开剧透覆盖时不注册，避免抢揭开。 */
    private fun recomputeInlineCodeHotspots(layout: Layout, spanned: Spanned) {
        val spans = spanned.getSpans(0, spanned.length, ChatInlineCodeSpan::class.java)
        if (spans.isEmpty()) return
        val density = resources.displayMetrics.density
        val pad = 3f * density
        for (span in spans) {
            val start = spanned.getSpanStart(span)
            val end = spanned.getSpanEnd(span)
            if (start < 0 || end <= start) continue
            val covering = spanned.getSpans(start, end, ChatSpoilerSpan::class.java)
            if (covering.any { !it.isFullyRevealed }) continue
            val line = layout.getLineForOffset(start)
            val left = layout.getPrimaryHorizontal(start)
            val spanW = span.getSize(paint, spanned, start, end, null).toFloat()
                .coerceAtLeast(2f * density)
            val right = left + spanW
            val baseline = layout.getLineBaseline(line).toFloat()
            val fm = paint.fontMetrics
            // 与 ChatInlineCodeSpan 绘制盒大致对齐（等宽略缩小，此处略放宽便于点按）
            val top = baseline + fm.ascent - pad
            val bottom = baseline + fm.descent + pad
            if (right <= left || bottom <= top) continue
            hotspots.add(
                CopyHotspot(
                    hit = RectF(
                        totalPaddingLeft + left,
                        totalPaddingTop + top,
                        totalPaddingLeft + right,
                        totalPaddingTop + bottom,
                    ),
                    code = span.code,
                ),
            )
        }
    }

    private fun recomputeCodeBlocks(layout: Layout, spanned: Spanned) {
        val spans = spanned.getSpans(0, spanned.length, ChatCodeBlockSpan::class.java)
        if (spans.isEmpty()) return
        val density = resources.displayMetrics.density
        val iconSize = (ICON_DP * density).roundToInt()
        val iconPad = (ICON_PAD_DP * density).roundToInt()
        for (span in spans) {
            val start = spanned.getSpanStart(span)
            val end = spanned.getSpanEnd(span)
            if (start < 0 || end <= start) continue
            val firstLine = layout.getLineForOffset(start)
            val lastLine = layout.getLineForOffset((end - 1).coerceAtLeast(start))
            var top = layout.getLineTop(firstLine).toFloat() - span.padVPx
            var bottom = layout.getLineBottom(lastLine).toFloat() + span.padVPx
            top = top.coerceAtLeast(0f)
            bottom = bottom.coerceAtMost(layout.height.toFloat())
            val left = 0f
            val right = (width - totalPaddingLeft - totalPaddingRight)
                .toFloat()
                .coerceAtLeast(layout.width.toFloat())
            if (right <= left || bottom <= top) continue
            blockRect.set(left, top, right, bottom)
            val radius = span.radiusPx.coerceAtMost(blockRect.height() / 2f).coerceAtLeast(0f)
            val iconLeft = (right - iconPad - iconSize).roundToInt()
            val iconTop = (top + iconPad).roundToInt()
            iconDest.set(iconLeft, iconTop, iconLeft + iconSize, iconTop + iconSize)
            blockDrawList.add(
                BlockDraw(
                    rect = RectF(blockRect),
                    radius = radius,
                    color = span.backgroundColor,
                    iconTint = span.iconTint,
                    iconBounds = Rect(iconDest),
                ),
            )
            val hit = 48f * density
            hotspots.add(
                CopyHotspot(
                    hit = RectF(
                        totalPaddingLeft + right - hit,
                        totalPaddingTop + top,
                        totalPaddingLeft + right,
                        totalPaddingTop + top + hit,
                    ),
                    code = span.code,
                ),
            )
        }
    }

    private fun recomputeSpoilers(layout: Layout, spanned: Spanned) {
        val spans = spanned.getSpans(0, spanned.length, ChatSpoilerSpan::class.java)
        if (spans.isEmpty()) return
        val density = resources.displayMetrics.density
        for (span in spans) {
            if (span.isFullyRevealed) continue
            // 揭开中使用 startReveal 快照，禁止改该 span 的 regions/particles
            if (span === revealSpan) continue
            val start = spanned.getSpanStart(span)
            val end = spanned.getSpanEnd(span)
            if (start < 0 || end <= start) continue
            fillSpoilerGeometry(span, layout, spanned, start, end, density)
            if (span.regions.isNotEmpty()) {
                activeSpoilers.add(span)
            }
        }
    }

    private fun fillSpoilerGeometry(
        span: ChatSpoilerSpan,
        layout: Layout,
        spanned: Spanned,
        start: Int,
        end: Int,
        density: Float,
    ) {
        val regions = ArrayList<RectF>(2)
        val baselines = ArrayList<Float>(2)
        val firstLine = layout.getLineForOffset(start)
        val lastLine = layout.getLineForOffset((end - 1).coerceAtLeast(start))
        for (line in firstLine..lastLine) {
            val lineStart = max(start, layout.getLineStart(line))
            var lineEnd = min(end, layout.getLineEnd(line))
            if (lineEnd <= lineStart) continue
            if (lineEnd > lineStart && spanned[lineEnd - 1] == '\n') lineEnd--
            if (lineEnd <= lineStart) continue
            val left = layout.getPrimaryHorizontal(lineStart)
            // 蒙层宽度严格等于 getSize（= 揭开后正文宽），不再外扩
            val spanW = span.getSize(paint, spanned, lineStart, lineEnd, null).toFloat()
                .coerceAtLeast(2f * density)
            val right = left + spanW
            val baseline = layout.getLineBaseline(line).toFloat()
            val (top, bottom) = spoilerInkBounds(baseline, span.plainText, density)
            if (bottom <= top) continue
            regions.add(RectF(left, top, right, bottom))
            baselines.add(baseline)
        }
        if (regions.isEmpty()) return
        val regionsChanged = span.regions.size != regions.size ||
            span.regions.indices.any { i ->
                val a = span.regions[i]
                val b = regions[i]
                a.left != b.left || a.top != b.top || a.right != b.right || a.bottom != b.bottom
            }
        span.regions = regions
        span.regionBaselines = baselines.toFloatArray()
        if (regionsChanged || span.particles.isEmpty() || span.particleStyle != ChatSpoilerSpan.PARTICLE_STYLE) {
            span.rebuildParticles(density)
        }
    }

    private fun syncSpoilerTicker() {
        val need = isAttachedToWindow && (
            activeSpoilers.any { it.needsAnimation } || (revealSpan != null && revealProgress < 1f)
            )
        if (need && !spoilerAnimating) {
            spoilerAnimating = true
            lastFrameNs = 0L
            Choreographer.getInstance().postFrameCallback(frameCallback)
        } else if (!need && spoilerAnimating) {
            stopSpoilerTicker()
        }
    }

    private fun stopSpoilerTicker() {
        spoilerAnimating = false
        lastFrameNs = 0L
        Choreographer.getInstance().removeFrameCallback(frameCallback)
    }

    /**
     * 遮罩高度与同排汉字墨迹对齐（探测「国」=「结尾正常字」同类字形）。
     * 不用 FontMetrics ascent/descent（含行距外空白，会显高）。
     */
    private fun spoilerInkBounds(baseline: Float, @Suppress("UNUSED_PARAMETER") plain: String, @Suppress("UNUSED_PARAMETER") density: Float): Pair<Float, Float> {
        val ink = android.graphics.Rect()
        paint.getTextBounds("国", 0, 1, ink)
        if (ink.height() <= 0) {
            val size = paint.textSize
            return (baseline - size * 0.92f) to (baseline + size * 0.16f)
        }
        return (baseline + ink.top.toFloat()) to (baseline + ink.bottom.toFloat())
    }

    private fun hotspotAt(x: Float, y: Float): CopyHotspot? =
        hotspots.firstOrNull { it.hit.contains(x, y) }

    private fun regionHit(span: ChatSpoilerSpan, x: Float, y: Float): Boolean {
        val lx = (x - totalPaddingLeft)
        val ly = (y - totalPaddingTop)
        return span.regions.any { it.contains(lx, ly) }
    }

    private fun spoilerAt(x: Float, y: Float): ChatSpoilerSpan? {
        val lx = (x - totalPaddingLeft)
        val ly = (y - totalPaddingTop)
        for (span in activeSpoilers) {
            if (span.isFullyRevealed) continue
            if (span.regions.any { it.contains(lx, ly) }) return span
        }
        val layout = layout ?: return null
        val spanned = text as? Spanned ?: return null
        val line = layout.getLineForVertical(ly.toInt().coerceAtLeast(0))
        val offset = layout.getOffsetForHorizontal(line, lx.coerceAtLeast(0f))
        return spanned.getSpans(
            (offset - 1).coerceAtLeast(0),
            (offset + 1).coerceAtMost(spanned.length),
            ChatSpoilerSpan::class.java,
        ).firstOrNull { !it.isFullyRevealed }
    }

    /** 点按位置上的 HTTPS 链接（供气泡手势打开浏览器）。 */
    fun httpsUrlAt(x: Float, y: Float): String? {
        val layout = layout ?: return null
        val spanned = text as? Spanned ?: return null
        if (spanned.isEmpty()) return null
        val lx = (x - totalPaddingLeft).coerceAtLeast(0f)
        val ly = (y - totalPaddingTop).coerceAtLeast(0f)
        val line = layout.getLineForVertical(ly.toInt())
        if (ly < layout.getLineTop(line) || ly > layout.getLineBottom(line)) return null
        val offset = layout.getOffsetForHorizontal(line, lx).coerceIn(0, spanned.length)
        val spans = spanned.getSpans(
            (offset - 1).coerceAtLeast(0),
            (offset + 1).coerceAtMost(spanned.length),
            ChatHttpsUrlSpan::class.java,
        )
        return spans.firstOrNull()?.url
    }

    private fun copyCode(code: String) {
        val cm = context.getSystemService(Context.CLIPBOARD_SERVICE) as ClipboardManager
        cm.setPrimaryClip(ClipData.newPlainText("code", code))
        UgbTip.show(this, R.string.chat_action_copied)
    }

    private fun copyDrawable(tint: Int): Drawable? {
        val d = ContextCompat.getDrawable(context, R.drawable.ic_chat_code_copy)?.mutate() ?: return null
        d.setTint(tint)
        return d
    }

    companion object {
        private const val ICON_DP = 14f
        private const val ICON_PAD_DP = 6f
        /** 左→右擦除；约 300ms，贴近 Material/常见 IM 微交互时长 */
        const val REVEAL_MS = 300L

        /**
         * 调试拉长：`adb shell setprop debug.ugb.spoiler_reveal_ms 3600`
         * （仪器测试与 App 不同进程，静态字段无效，必须用系统属性。）
         */
        private fun revealDurationMs(): Long {
            val prop = readDebugRevealMs()
            return if (prop > 0L) prop else REVEAL_MS
        }

        private fun readDebugRevealMs(): Long {
            return try {
                val clazz = Class.forName("android.os.SystemProperties")
                val m = clazz.getMethod("getLong", String::class.java, Long::class.javaPrimitiveType)
                (m.invoke(null, "debug.ugb.spoiler_reveal_ms", -1L) as? Long) ?: -1L
            } catch (_: Throwable) {
                -1L
            }
        }
    }
}
