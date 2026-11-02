package ge.mo.lin.common.widget

import android.content.Context
import android.graphics.Canvas
import android.graphics.Color
import android.graphics.Paint
import android.graphics.RenderEffect
import android.graphics.RenderNode
import android.graphics.Shader
import android.os.Build
import android.util.AttributeSet
import android.view.View
import android.view.ViewTreeObserver

/**
 * QQ 风格亚克力底栏背景。
 *
 * 与 [BlurCaptureFrameLayout] 配对：读取其每帧录制的 [RenderNode]，
 * 裁切到本 View 覆盖区域并施加硬件 [RenderEffect] 模糊，再叠半透明白雾。
 */
class AcrylicBlurView @JvmOverloads constructor(
    context: Context,
    attrs: AttributeSet? = null,
) : View(context, attrs) {

    private var blurTarget: BlurCaptureFrameLayout? = null
    private var overlayColor: Int = DEFAULT_OVERLAY
    private var blurRadiusPx: Float = 36f
    private var staticBackdrop = false
    private var staticFrameDirty = true
    private var cachedWidth = -1
    private var cachedHeight = -1
    private var cachedTargetWidth = -1
    private var cachedTargetHeight = -1
    private var cachedDx = Int.MIN_VALUE
    private var cachedDy = Int.MIN_VALUE
    private var staticEffect: RenderEffect? = null

    private val overlayPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply { color = DEFAULT_OVERLAY }
    private val targetLoc = IntArray(2)
    private val selfLoc = IntArray(2)

    private val frostedNode: RenderNode? =
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) RenderNode("ugb-acrylic-frost") else null

    private val preDrawListener = ViewTreeObserver.OnPreDrawListener {
        if (visibility == VISIBLE && isAttachedToWindow && width > 0 && height > 0) {
            if (!staticBackdrop || staticFrameDirty || geometryChanged()) invalidate()
        }
        true
    }

    init {
        setWillNotDraw(false)
        setBackgroundColor(Color.TRANSPARENT)
    }

    fun setupWith(
        target: BlurCaptureFrameLayout,
        overlay: Int = DEFAULT_OVERLAY,
        radiusDp: Float = 24f,
        @Suppress("UNUSED_PARAMETER") downsample: Float = 8f,
        staticBackdrop: Boolean = false,
    ) {
        detachTarget()
        blurTarget = target
        this.staticBackdrop = staticBackdrop
        staticFrameDirty = true
        staticEffect = null
        overlayColor = overlay
        overlayPaint.color = overlayColor
        blurRadiusPx = (radiusDp * resources.displayMetrics.density).coerceIn(12f, 90f)
        if (isAttachedToWindow) {
            attachTarget()
        }
        invalidate()
    }

    /** 兼容旧签名：非 [BlurCaptureFrameLayout] 时仅半透明白雾。 */
    fun setupWith(target: View, overlay: Int = DEFAULT_OVERLAY, radiusDp: Float = 24f, downsample: Float = 8f) {
        val capture = target as? BlurCaptureFrameLayout
        if (capture != null) {
            setupWith(capture, overlay, radiusDp, downsample)
        } else {
            detachTarget()
            blurTarget = null
            staticBackdrop = false
            staticFrameDirty = true
            staticEffect = null
            overlayColor = overlay
            overlayPaint.color = overlayColor
            invalidate()
        }
    }

    /** Static callers explicitly refresh after changing their snapshot; dynamic callers are unchanged. */
    fun invalidateBackdropFrame() {
        staticFrameDirty = true
        invalidate()
    }

    private fun geometryChanged(): Boolean {
        val target = blurTarget ?: return false
        target.getLocationOnScreen(targetLoc)
        getLocationOnScreen(selfLoc)
        return cachedWidth != width || cachedHeight != height ||
            cachedTargetWidth != target.width || cachedTargetHeight != target.height ||
            cachedDx != targetLoc[0] - selfLoc[0] || cachedDy != targetLoc[1] - selfLoc[1]
    }

    private fun rememberGeometry() {
        val target = blurTarget ?: return
        cachedWidth = width; cachedHeight = height
        cachedTargetWidth = target.width; cachedTargetHeight = target.height
        cachedDx = targetLoc[0] - selfLoc[0]; cachedDy = targetLoc[1] - selfLoc[1]
    }

    override fun onAttachedToWindow() {
        super.onAttachedToWindow()
        attachTarget()
    }

    override fun onDetachedFromWindow() {
        detachTarget()
        staticFrameDirty = true
        staticEffect = null
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
            frostedNode?.discardDisplayList()
        }
        super.onDetachedFromWindow()
    }

    override fun onMeasure(widthMeasureSpec: Int, heightMeasureSpec: Int) {
        // match_parent 放在 wrap_content 的 FrameLayout 里时，首轮会收到 AT_MOST(父可用宽)；
        // View 默认会吃满 AT_MOST，把「钱包」胶囊拉成整行黑条。只在 EXACTLY 时占位，
        // 让文案/图标先决定尺寸，FrameLayout 第二轮再给模糊层精确宽高。
        val width = if (MeasureSpec.getMode(widthMeasureSpec) == MeasureSpec.EXACTLY) {
            MeasureSpec.getSize(widthMeasureSpec)
        } else {
            paddingLeft + paddingRight
        }
        val height = if (MeasureSpec.getMode(heightMeasureSpec) == MeasureSpec.EXACTLY) {
            MeasureSpec.getSize(heightMeasureSpec)
        } else {
            paddingTop + paddingBottom
        }
        setMeasuredDimension(width, height)
    }

    override fun onSizeChanged(w: Int, h: Int, oldw: Int, oldh: Int) {
        super.onSizeChanged(w, h, oldw, oldh)
        staticFrameDirty = true
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
            frostedNode?.setPosition(0, 0, w, h)
        }
    }

    override fun onDraw(canvas: Canvas) {
        val target = blurTarget
        val srcNode = target?.renderNode
        val frost = frostedNode
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S &&
            target != null &&
            srcNode != null &&
            frost != null &&
            canvas.isHardwareAccelerated &&
            target.hasBlurFrame() &&
            width > 0 &&
            height > 0
        ) {
            val moved = geometryChanged()
            if (!staticBackdrop || staticFrameDirty || moved || !frost.hasDisplayList()) {
                frost.setPosition(0, 0, width, height)
                val rec = frost.beginRecording(width, height)
                try {
                    rec.translate((targetLoc[0] - selfLoc[0]).toFloat(), (targetLoc[1] - selfLoc[1]).toFloat())
                    rec.drawRenderNode(srcNode)
                } finally {
                    frost.endRecording()
                }
                // Radius changes only in setupWith; reuse the effect across frames.
                val effect = staticEffect ?: RenderEffect.createBlurEffect(blurRadiusPx, blurRadiusPx, Shader.TileMode.CLAMP)
                    .also { staticEffect = it }
                frost.setRenderEffect(effect)
            }
            canvas.drawRenderNode(frost)
        }
        canvas.drawRect(0f, 0f, width.toFloat(), height.toFloat(), overlayPaint)
        // Remember a fallback frame too (pre-S/software), avoiding a permanent invalidation loop.
        geometryChanged()
        rememberGeometry()
        staticFrameDirty = false
    }

    private fun attachTarget() {
        val target = blurTarget ?: return
        val vto = target.viewTreeObserver
        if (vto.isAlive) {
            vto.addOnPreDrawListener(preDrawListener)
        }
    }

    private fun detachTarget() {
        val target = blurTarget ?: return
        val vto = target.viewTreeObserver
        if (vto.isAlive) {
            vto.removeOnPreDrawListener(preDrawListener)
        }
    }

    companion object {
        /** QQ 亚克力：白雾约 38% 不透明，滚动时能明显透出底层色块 */
        const val DEFAULT_OVERLAY = 0x61FFFFFF.toInt()

        /** 聊天顶栏/输入栏：约 66% 白雾，比底栏更不透、仍能透出消息 */
        const val CHROME_OVERLAY = 0xA8FFFFFF.toInt()

        /** 弹层/卡片白色亚克力：约 78% 白雾，偏瓷白质感仍略透底 */
        const val WHITE_PANEL_OVERLAY = 0xC8FFFFFF.toInt()

        /** 黑色亚克力：深色雾约 62% 不透明，透出底层纹理（我的页顶栏胶囊等） */
        const val BLACK_OVERLAY = 0x9E0A0A0C.toInt()
    }
}
