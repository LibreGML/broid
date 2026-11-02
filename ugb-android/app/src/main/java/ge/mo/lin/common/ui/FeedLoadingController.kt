package ge.mo.lin.common.ui

import android.animation.ValueAnimator
import android.graphics.Canvas
import android.graphics.Paint
import android.graphics.RectF
import androidx.recyclerview.widget.GridLayoutManager
import androidx.recyclerview.widget.RecyclerView

/** Loading-only decoration: reserves empty row space, never hides/repositions real data. */
class FeedLoadingController(private val list: RecyclerView, @Suppress("UNUSED_PARAMETER") rowLayout: Int, private val showSkeleton: Boolean = true) {
    private var loading = false
    private var reveal = 0f
    private var animation: ValueAnimator? = null
    private var revealFrame: android.view.ViewTreeObserver.OnPreDrawListener? = null
    private var revealObserver: android.view.ViewTreeObserver? = null
    private var disposed = false
    private val originalMinHeight = list.minimumHeight
    private val paint = Paint(Paint.ANTI_ALIAS_FLAG).apply { color = 0xFFEAE5F0.toInt() }
    private val density = list.resources.displayMetrics.density
    private val bounds = RectF()
    private val skeleton = object : RecyclerView.ItemDecoration() {
        override fun onDrawOver(c: Canvas, parent: RecyclerView, state: RecyclerView.State) {
            val pending = loading && state.itemCount == 0 && showSkeleton
            if (!pending && reveal <= 0f) return
            val opacity = if(pending) 255 else (255*reveal).toInt()
            if(!pending) {
                paint.color = 0xFFFFFFFF.toInt(); paint.alpha = opacity
                val clip = c.clipBounds
                c.drawRect(clip,paint)
            }
            if(!showSkeleton) return
            paint.color = 0xFFEAE5F0.toInt(); paint.alpha = opacity
            val columns = (parent.layoutManager as? GridLayoutManager)?.spanCount ?: 1
            val width = (parent.width - parent.paddingLeft - parent.paddingRight).toFloat() / columns
            val rowHeight = 96 * density
            for (row in 0..3) for (column in 0 until columns) {
                val x = parent.paddingLeft + column * width + 16 * density
                val y = parent.paddingTop + row * rowHeight + 16 * density
                c.drawCircle(x + 23 * density, y + 23 * density, 23 * density, paint)
                bounds.set(x + 60 * density, y + 6 * density, x + width - 40 * density, y + 18 * density)
                c.drawRoundRect(bounds, 6 * density, 6 * density, paint)
                bounds.top += 26 * density; bounds.bottom += 26 * density
                bounds.right -= 24 * density
                c.drawRoundRect(bounds, 6 * density, 6 * density, paint)
            }
        }
    }
    init { list.addItemDecoration(skeleton); list.itemAnimator = null }
    fun setLoading(value: Boolean) {
        if(disposed) return
        revealFrame?.let { listener -> revealObserver?.takeIf { it.isAlive }?.removeOnPreDrawListener(listener) }
        revealFrame = null; revealObserver = null
        animation?.cancel(); animation = null; reveal = 0f
        loading = value && (list.adapter?.itemCount ?: 0) == 0
        // wrap_content lists otherwise have zero height and clip the loading rows.
        val height = if(loading && showSkeleton) maxOf(originalMinHeight,(4*96*density).toInt()) else originalMinHeight
        if(list.minimumHeight != height) list.minimumHeight = height
        list.invalidate()
    }
    fun ready(@Suppress("UNUSED_PARAMETER") ids: List<String> = emptyList(), @Suppress("UNUSED_PARAMETER") refreshing: Boolean = false) {
        if(disposed || !loading) return
        val hadLoading = loading
        setLoading(false)
        if(hadLoading && (list.adapter?.itemCount ?: 0) > 0) {
            reveal = 1f
            // A large initial layout can consume the whole animation before its
            // first draw. Start only when the committed rows are ready to render.
            val observer = list.viewTreeObserver
            val listener = object : android.view.ViewTreeObserver.OnPreDrawListener {
                override fun onPreDraw(): Boolean {
                    if(observer.isAlive) observer.removeOnPreDrawListener(this)
                    revealFrame = null; revealObserver = null
                    if(!disposed) {
                        animation = ValueAnimator.ofFloat(1f,0f).apply {
                            duration = 160
                            interpolator = android.view.animation.PathInterpolator(.2f,0f,0f,1f)
                            addUpdateListener { reveal = it.animatedValue as Float; list.invalidate() }
                            start()
                        }
                    }
                    return true
                }
            }
            revealFrame = listener; revealObserver = observer
            observer.addOnPreDrawListener(listener)
            list.invalidate()
        }
    }
    fun dispose() { setLoading(false); disposed = true; list.removeItemDecoration(skeleton) }
}
