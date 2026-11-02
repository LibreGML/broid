package ge.mo.lin.common.widget

import android.app.Activity
import android.app.Dialog
import android.content.Context
import android.content.ContextWrapper
import android.content.res.ColorStateList
import android.graphics.*
import android.graphics.drawable.GradientDrawable
import android.graphics.drawable.RippleDrawable
import android.os.Build
import android.os.Handler
import android.os.Looper
import android.view.*
import android.view.animation.DecelerateInterpolator
import android.view.animation.OvershootInterpolator
import android.widget.*
import androidx.core.graphics.ColorUtils
import androidx.core.view.WindowCompat
import androidx.core.view.doOnLayout
import androidx.lifecycle.DefaultLifecycleObserver
import androidx.lifecycle.LifecycleOwner
import ge.mo.lin.common.prefs.ChatThemePalette
import kotlinx.coroutines.*
import kotlin.math.exp
import kotlin.math.min

/** Ephemeral, in-memory focus preview. Never writes a screenshot or captures a secure window. */
class FocusContextMenu(
    context: Context,
    private val title: String,
    private val items: List<Item>,
    private val previewCornerRadiusDp: Float = 0f,
    /** 非破坏项图标/文案色；null 时沿用默认紫灰。优先 [themePalette]。 */
    private val accentColor: Int? = null,
    private val themePalette: ChatThemePalette? = null,
) : DefaultLifecycleObserver {
    companion object {
        internal fun preparePreview(preview: ImageView, source: View, cornerRadiusDp: Float = 0f) {
            // The captured pixels already contain the real corners. No second backing/clip.
            preview.background = null
            preview.clipToOutline = cornerRadiusDp > 0f
            preview.outlineProvider = object : ViewOutlineProvider() {
                override fun getOutline(view: View, outline: Outline) {
                    if (cornerRadiusDp > 0f) outline.setRoundRect(0, 0, view.width, view.height,
                        cornerRadiusDp * view.resources.displayMetrics.density)
                    else source.background?.getOutline(outline) ?: outline.setEmpty()
                }
            }
        }
    }
    data class Item(val label: String, val icon: Int, val destructive: Boolean = false, val action: () -> Unit)
    private val activity = generateSequence(context) { (it as? ContextWrapper)?.baseContext }
        .filterIsInstance<Activity>().firstOrNull()
    private val density = context.resources.displayMetrics.density
    private fun dp(value: Int) = (value * density).toInt()
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.Main.immediate)
    private val dialog = Dialog(context, ge.mo.lin.R.style.Theme_Ugb_FocusContextMenu)
    private val root = FrameLayout(context).apply { setBackgroundColor(Color.TRANSPARENT) }
    private val backdrop = ImageView(context).apply { scaleType = ImageView.ScaleType.FIT_XY; alpha = 0f }
    private val dim = View(context).apply { setBackgroundColor(0x66312440); alpha = 0f }
    private val preview = ImageView(context).apply {
        scaleType = ImageView.ScaleType.FIT_XY; elevation = dp(18).toFloat(); visibility = View.INVISIBLE
    }
    private val card = LinearLayout(context).apply {
        orientation = LinearLayout.VERTICAL
        background = rounded(0xFFFEFCFF.toInt(), 26)
        elevation = dp(20).toFloat()
        clipToOutline = true
        setPadding(dp(10), dp(6), dp(10), dp(10))
        isClickable = true
        alpha = 0f
    }
    private var anchor: View? = null
    private var originalAlpha = 1f
    private var closed = false
    private var closing = false
    private var sourceX = 0f
    private var sourceY = 0f

    init {
        root.addView(backdrop, FrameLayout.LayoutParams(-1, -1))
        root.addView(dim, FrameLayout.LayoutParams(-1, -1))
        root.addView(preview)
        root.addView(card)
        root.setOnClickListener { closeAnimated() }
        preview.setOnClickListener { closeAnimated() }
        val heading = TextView(context).apply {
            text = title; textSize = 12f; setTextColor(0xFFAA97B9.toInt())
            setPadding(dp(10), dp(9), dp(10), dp(10))
            importantForAccessibility = View.IMPORTANT_FOR_ACCESSIBILITY_NO
        }
        card.addView(heading)
        val scroll = ScrollView(context).apply { isVerticalScrollBarEnabled = false; overScrollMode = View.OVER_SCROLL_NEVER }
        val grid = LinearLayout(context).apply { orientation = LinearLayout.VERTICAL }
        items.chunked(4).forEach { chunk ->
            val row = LinearLayout(context)
            chunk.forEach { item -> row.addView(cell(context, item), LinearLayout.LayoutParams(0, dp(80), 1f)) }
            repeat(4 - chunk.size) { row.addView(View(context), LinearLayout.LayoutParams(0, dp(80), 1f)) }
            grid.addView(row)
        }
        scroll.addView(grid)
        card.addView(scroll, LinearLayout.LayoutParams(-1, -2))
        dialog.setContentView(root)
        dialog.setOnCancelListener { dismiss() }
        dialog.setOnDismissListener { dispose() }
        (activity as? LifecycleOwner)?.lifecycle?.addObserver(this)
    }

    private fun rounded(color: Int, radius: Int) = GradientDrawable().apply {
        setColor(color); cornerRadius = dp(radius).toFloat()
    }

    private fun cell(context: Context, item: Item): View = LinearLayout(context).apply {
        orientation = LinearLayout.VERTICAL; gravity = Gravity.CENTER
        isFocusable = true; contentDescription = item.label
        val palette = themePalette
            ?: accentColor?.let { ChatThemePalette.fromAccent(it) }
        val tint = when {
            item.destructive -> 0xFFD95C79.toInt()
            palette != null -> palette.menuIconTint
            else -> 0xFF76578F.toInt()
        }
        val iconBg = when {
            item.destructive -> 0xFFFFEDF2.toInt()
            palette != null -> palette.menuIconBg
            else -> 0xFFF2EBF9.toInt()
        }
        val ripple = when {
            item.destructive -> 0x22D95C79
            palette != null -> ColorUtils.setAlphaComponent(palette.accent, 0x22)
            else -> 0x227D55B2
        }
        background = RippleDrawable(ColorStateList.valueOf(ripple), null, rounded(Color.WHITE, 18))
        addView(ImageView(context).apply {
            setImageResource(item.icon); imageTintList = ColorStateList.valueOf(tint)
            background = rounded(iconBg, 16)
            setPadding(dp(10), dp(10), dp(10), dp(10))
            importantForAccessibility = View.IMPORTANT_FOR_ACCESSIBILITY_NO
        }, LinearLayout.LayoutParams(dp(42), dp(42)))
        addView(TextView(context).apply {
            text = item.label; textSize = 11f; gravity = Gravity.CENTER; maxLines = 2
            includeFontPadding = false; setTextColor(tint)
            importantForAccessibility = View.IMPORTANT_FOR_ACCESSIBILITY_NO
        }, LinearLayout.LayoutParams(-1, -2).apply { topMargin = dp(6) })
        setOnClickListener { closeAnimated(item.action) }
    }

    fun show(from: View) {
        val owner = activity ?: return dismiss()
        if (owner.isFinishing || owner.isDestroyed || !from.isAttachedToWindow || closed) return dismiss()
        anchor = from; originalAlpha = from.alpha
        val secure = owner.window.attributes.flags and WindowManager.LayoutParams.FLAG_SECURE != 0
        preparePreview(preview, from, previewCornerRadiusDp)
        dialog.window?.apply {
            setBackgroundDrawableResource(android.R.color.transparent)
            clearFlags(WindowManager.LayoutParams.FLAG_DIM_BEHIND)
            addFlags(WindowManager.LayoutParams.FLAG_DRAWS_SYSTEM_BAR_BACKGROUNDS or WindowManager.LayoutParams.FLAG_ALT_FOCUSABLE_IM)
            if (secure) addFlags(WindowManager.LayoutParams.FLAG_SECURE)
            setSoftInputMode(WindowManager.LayoutParams.SOFT_INPUT_ADJUST_NOTHING)
            WindowCompat.setDecorFitsSystemWindows(this, false)
            statusBarColor = Color.TRANSPARENT; navigationBarColor = Color.TRANSPARENT
            if (Build.VERSION.SDK_INT >= 29) { isNavigationBarContrastEnforced = false; isStatusBarContrastEnforced = false }
            WindowCompat.getInsetsController(this, decorView).apply {
                isAppearanceLightStatusBars = true; isAppearanceLightNavigationBars = true
            }
            attributes = attributes.apply {
                if (Build.VERSION.SDK_INT >= 28) layoutInDisplayCutoutMode = WindowManager.LayoutParams.LAYOUT_IN_DISPLAY_CUTOUT_MODE_SHORT_EDGES
                if (Build.VERSION.SDK_INT >= 30) setFitInsetsTypes(0)
            }
        }
        val visible = Rect()
        if (!from.getGlobalVisibleRect(visible)) return dismiss()
        // Software bubble capture retains transparent corners and the original bubble shape.
        val captured = !secure && runCatching {
            val scale = min(1f, 1536f / maxOf(from.width, from.height).coerceAtLeast(1))
            val bitmap = Bitmap.createBitmap((from.width * scale).toInt().coerceAtLeast(1),
                (from.height * scale).toInt().coerceAtLeast(1), Bitmap.Config.ARGB_8888)
            try { from.draw(Canvas(bitmap).apply { scale(scale, scale) }); preview.setImageBitmap(bitmap) }
            catch (e: RuntimeException) { bitmap.recycle(); throw e }
        }.isSuccess
        dialog.show()
        dialog.window?.setLayout(-1, -1)
        dialog.window?.let { WindowCompat.setDecorFitsSystemWindows(it, false) }
        root.doOnLayout {
            if (closed || !from.isAttachedToWindow) return@doOnLayout dismiss()
            position(from, visible)
            preview.visibility = View.VISIBLE
            if (preview.drawable != null) from.alpha = 0f
            if (!secure && !captured) captureHardwarePreview(owner, from)
            dim.animate().alpha(1f).setDuration(220).start()
            preview.animate().scaleX(.97f).scaleY(.97f).setDuration(70).withEndAction {
                if (!closed && !closing) liftPreview(from, visible)
            }.start()
            if (!secure) captureBackdrop(owner)
        }
    }

    private fun captureHardwarePreview(owner: Activity, from: View) {
        if (Build.VERSION.SDK_INT < 26) return
        val loc = IntArray(2); from.getLocationInWindow(loc)
        val rect = Rect(loc[0], loc[1], loc[0] + from.width, loc[1] + from.height)
        if (!rect.intersect(0, 0, owner.window.decorView.width, owner.window.decorView.height)) return
        val scale = min(1f, 1536f / maxOf(rect.width(), rect.height()).coerceAtLeast(1))
        val bitmap = Bitmap.createBitmap((rect.width() * scale).toInt().coerceAtLeast(1),
            (rect.height() * scale).toInt().coerceAtLeast(1), Bitmap.Config.ARGB_8888)
        runCatching {
            PixelCopy.request(owner.window, rect, bitmap, { result ->
                if (closed || result != PixelCopy.SUCCESS) bitmap.recycle()
                else { preview.setImageBitmap(bitmap); from.alpha = 0f }
            }, Handler(Looper.getMainLooper()))
        }.onFailure { bitmap.recycle() }
    }

    private fun position(from: View, visible: Rect) {
        val origin = IntArray(2); root.getLocationOnScreen(origin)
        val loc = IntArray(2); from.getLocationOnScreen(loc)
        sourceX = (loc[0] - origin[0]).toFloat(); sourceY = (loc[1] - origin[1]).toFloat()
        preview.layoutParams = FrameLayout.LayoutParams(from.width, from.height)
        preview.x = sourceX; preview.y = sourceY
        val frame = Rect(); from.getWindowVisibleDisplayFrame(frame)
        val top = (frame.top - origin[1] + dp(14)).coerceAtLeast(dp(14))
        val bottom = min(root.height - dp(24), frame.bottom - origin[1] - dp(12))
        val width = min(dp(320), root.width - dp(28))
        card.measure(View.MeasureSpec.makeMeasureSpec(width, View.MeasureSpec.EXACTLY),
            View.MeasureSpec.makeMeasureSpec((bottom - top - dp(72)).coerceAtLeast(dp(80)), View.MeasureSpec.AT_MOST))
        card.layoutParams = FrameLayout.LayoutParams(width, card.measuredHeight)
        card.x = if (visible.centerX() - origin[0] > root.width / 2) (root.width - width - dp(14)).toFloat() else dp(14).toFloat()
        card.pivotX = width / 2f; card.pivotY = 0f
    }

    private fun liftPreview(from: View, visible: Rect) {
        val origin = IntArray(2); root.getLocationOnScreen(origin)
        val frame = Rect(); from.getWindowVisibleDisplayFrame(frame)
        val top = (frame.top - origin[1] + dp(14)).coerceAtLeast(dp(14)).toFloat()
        val bottom = min(root.height - dp(24), frame.bottom - origin[1] - dp(12)).toFloat()
        val scale = min(1.025f, min((root.width - dp(28)).toFloat() / from.width.coerceAtLeast(1),
            (bottom - top - card.measuredHeight - dp(16)).coerceAtLeast(1f) / from.height.coerceAtLeast(1)))
        val h = from.height * scale
        val target = (sourceY - dp(6)).coerceIn(top, (bottom - card.measuredHeight - dp(12) - h).coerceAtLeast(top))
        val centerX = visible.exactCenterX() - origin[0]
        preview.animate().scaleX(scale).scaleY(scale)
            .x((centerX - from.width / 2f).coerceIn(dp(14) - from.width * (1 - scale) / 2f,
                root.width - dp(14) - from.width + from.width * (1 - scale) / 2f))
            .y(target - from.height * (1 - scale) / 2f).setDuration(280)
            .setInterpolator(OvershootInterpolator(.8f)).start()
        card.y = target + h + dp(12)
        card.translationY += dp(18); card.scaleX = .94f; card.scaleY = .94f
        card.animate().alpha(1f).translationY(card.translationY - dp(18)).scaleX(1f).scaleY(1f)
            .setDuration(340).setInterpolator(OvershootInterpolator(.9f)).start()
    }

    private fun captureBackdrop(owner: Activity) {
        val decor = owner.window.decorView
        val scale = min(1f, min(420f / decor.width.coerceAtLeast(1), 1200f / decor.height.coerceAtLeast(1)))
        val bitmap = Bitmap.createBitmap((decor.width * scale).toInt().coerceAtLeast(1),
            (decor.height * scale).toInt().coerceAtLeast(1), Bitmap.Config.ARGB_8888)
        fun received(success: Boolean) {
            if (closed || !success) { bitmap.recycle(); return }
            scope.launch {
                val result = withContext(Dispatchers.Default) { gaussian(bitmap) }
                if (closed) return@launch
                backdrop.setImageBitmap(result)
                backdrop.animate().alpha(1f).setDuration(180).start()
            }
        }
        if (Build.VERSION.SDK_INT >= 26) runCatching {
            PixelCopy.request(owner.window, bitmap, { received(it == PixelCopy.SUCCESS) }, Handler(Looper.getMainLooper()))
        }.onFailure { bitmap.recycle() }
        else runCatching { decor.draw(Canvas(bitmap).apply { scale(scale, scale) }) }
            .also { received(it.isSuccess) }
    }

    /** Bounded separable Gaussian on the downsampled static frame; no repeating capture loop. */
    private fun gaussian(bitmap: Bitmap): Bitmap {
        val w = bitmap.width; val h = bitmap.height; val input = IntArray(w * h)
        bitmap.getPixels(input, 0, w, 0, 0, w, h)
        val radius = 8; val kernel = FloatArray(radius * 2 + 1) { exp(-((it - radius) * (it - radius)) / 20f) }
        val total = kernel.sum(); kernel.indices.forEach { kernel[it] /= total }
        val temp = IntArray(input.size); val output = IntArray(input.size)
        fun pass(src: IntArray, dst: IntArray, horizontal: Boolean) {
            for (y in 0 until h) for (x in 0 until w) {
                var r = 0f; var g = 0f; var b = 0f
                for (k in -radius..radius) {
                    val p = src[if (horizontal) y * w + (x + k).coerceIn(0, w - 1) else (y + k).coerceIn(0, h - 1) * w + x]
                    val f = kernel[k + radius]; r += (p shr 16 and 255) * f; g += (p shr 8 and 255) * f; b += (p and 255) * f
                }
                dst[y * w + x] = Color.rgb(r.toInt(), g.toInt(), b.toInt())
            }
        }
        pass(input, temp, true); pass(temp, output, false)
        bitmap.setPixels(output, 0, w, 0, 0, w, h)
        return bitmap
    }

    private fun closeAnimated(action: (() -> Unit)? = null) {
        if (closing || closed) return
        closing = true
        preview.animate().cancel(); card.animate().cancel()
        preview.animate().x(sourceX).y(sourceY).scaleX(1f).scaleY(1f).setDuration(150).start()
        card.animate().alpha(0f).translationY(card.translationY + dp(10)).setDuration(120).start()
        root.animate().alpha(0f).setDuration(160).setInterpolator(DecelerateInterpolator()).withEndAction {
            dismiss(); action?.invoke()
        }.start()
    }

    fun dismiss() { dialog.dismiss(); dispose() }
    private fun dispose() {
        if (closed) return
        closed = true; scope.cancel()
        root.animate().cancel(); card.animate().cancel(); preview.animate().cancel(); backdrop.animate().cancel()
        anchor?.alpha = originalAlpha; anchor = null
        preview.setImageDrawable(null); backdrop.setImageDrawable(null)
        preview.outlineProvider = ViewOutlineProvider.BACKGROUND
        (activity as? LifecycleOwner)?.lifecycle?.removeObserver(this)
    }
    override fun onPause(owner: LifecycleOwner) = dismiss()
    override fun onStop(owner: LifecycleOwner) = dismiss()
}
