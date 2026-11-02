package ge.mo.lin.common.ui

import android.view.View
import android.view.ViewTreeObserver
import android.view.animation.PathInterpolator
import androidx.core.widget.NestedScrollView
import androidx.recyclerview.widget.RecyclerView

/**
 * 长列表滚动淡入：首屏直接显示，滚入视口的 item
 * 以 alpha + 轻微上移 + 微缩放缓动出现。
 *
 * 支持两种滚动宿主：
 * - [NestedScrollView] 内嵌 wrap_content RecyclerView（首页/交友/广场/消息）
 * - 独立可滚动 [RecyclerView]（关注列表、公告、访客等）
 *
 * 注意：wrap_content 列表的子项全部挂在树上；误把「屏内」item 藏成 alpha=0
 * 会留下大片空白（消息 Tab 切回时曾复现）。判定必须等 layout 稳定，且双向滚动都揭示。
 */
class ScrollFadeReveal private constructor(
    private val viewport: View,
    private val list: RecyclerView,
    private val scrollYProvider: () -> Int,
    private val attachScroll: (() -> Unit) -> (() -> Unit),
    private val durationMs: Long,
    private val translateDp: Float,
) {
    private val revealed = HashSet<Int>()
    private var lastScrollY = 0
    private var detachScroll: (() -> Unit)? = null
    private val interpolator = PathInterpolator(0.05f, 0.7f, 0.1f, 1f)
    private val slidePx = translateDp * list.resources.displayMetrics.density
    private var pendingRevealPass: Runnable? = null

    private val attachListener = object : RecyclerView.OnChildAttachStateChangeListener {
        override fun onChildViewAttachedToWindow(view: View) {
            val pos = list.getChildAdapterPosition(view)
            if (pos == RecyclerView.NO_POSITION || pos in revealed) return
            // layout 未完成时不要藏：否则 NestedScrollView 内会出现「中间空白」
            if (view.height <= 0 || viewport.height <= 0) {
                showImmediate(view)
                return
            }
            if (!isInViewport(view) && isClearlyBelowViewport(view)) {
                prepareHidden(view)
            } else {
                revealed.add(pos)
                showImmediate(view)
            }
        }

        override fun onChildViewDetachedFromWindow(view: View) = Unit
    }

    /** NestedScrollView 内嵌列表。 */
    constructor(
        scrollView: NestedScrollView,
        list: RecyclerView,
        durationMs: Long = 420L,
        translateDp: Float = 18f,
    ) : this(
        viewport = scrollView,
        list = list,
        scrollYProvider = { scrollView.scrollY },
        attachScroll = { onScroll ->
            val listener = ViewTreeObserver.OnScrollChangedListener { onScroll() }
            scrollView.viewTreeObserver.addOnScrollChangedListener(listener)
            val detach: () -> Unit = {
                if (scrollView.viewTreeObserver.isAlive) {
                    scrollView.viewTreeObserver.removeOnScrollChangedListener(listener)
                }
            }
            detach
        },
        durationMs = durationMs,
        translateDp = translateDp,
    )

    /** 独立可滚动 RecyclerView。 */
    constructor(
        list: RecyclerView,
        durationMs: Long = 420L,
        translateDp: Float = 18f,
    ) : this(
        viewport = list,
        list = list,
        scrollYProvider = { list.computeVerticalScrollOffset() },
        attachScroll = { onScroll ->
            val listener = object : RecyclerView.OnScrollListener() {
                override fun onScrolled(recyclerView: RecyclerView, dx: Int, dy: Int) {
                    onScroll()
                }
            }
            list.addOnScrollListener(listener)
            val detach: () -> Unit = { list.removeOnScrollListener(listener) }
            detach
        },
        durationMs = durationMs,
        translateDp = translateDp,
    )

    fun attach() {
        lastScrollY = scrollYProvider()
        list.addOnChildAttachStateChangeListener(attachListener)
        detachScroll = attachScroll {
            lastScrollY = scrollYProvider()
            // 上滑/下滑都揭示进入视口的 item，避免回顶后中间仍 alpha=0
            revealEntering(animate = true)
        }
    }

    fun detach() {
        pendingRevealPass?.let { list.removeCallbacks(it) }
        pendingRevealPass = null
        runCatching {
            list.removeOnChildAttachStateChangeListener(attachListener)
            detachScroll?.invoke()
        }
        detachScroll = null
        revealed.clear()
    }

    /** 列表数据变更后调用（建议放在 submitList 的 commitCallback）。 */
    fun onDataChanged() {
        revealed.clear()
        // 先全部可见，避免 Diff/layout 过程中留下空白洞
        for (i in 0 until list.childCount) {
            val child = list.getChildAt(i) ?: continue
            child.animate().cancel()
            showImmediate(child)
        }
        scheduleRevealPass()
    }

    /** Tab 切回 / onResume：强制按当前视口纠正可见性。 */
    fun forceRevealVisible() {
        scheduleRevealPass()
    }

    private fun scheduleRevealPass() {
        pendingRevealPass?.let { list.removeCallbacks(it) }
        val pass = Runnable {
            pendingRevealPass = null
            applyRevealPass(animateHiddenBelow = true)
            // 再等一帧：hide→show 后首帧 location 可能仍不准
            list.post {
                applyRevealPass(animateHiddenBelow = true)
            }
        }
        pendingRevealPass = pass
        list.post(pass)
    }

    private fun applyRevealPass(animateHiddenBelow: Boolean) {
        if (viewport.height <= 0) return
        lastScrollY = scrollYProvider()
        for (i in 0 until list.childCount) {
            val child = list.getChildAt(i) ?: continue
            val pos = list.getChildAdapterPosition(child)
            if (pos == RecyclerView.NO_POSITION) continue
            child.animate().cancel()
            when {
                child.height <= 0 -> {
                    revealed.add(pos)
                    showImmediate(child)
                }
                isInViewport(child) || isAboveViewport(child) -> {
                    revealed.add(pos)
                    showImmediate(child)
                }
                isClearlyBelowViewport(child) -> {
                    if (animateHiddenBelow && pos !in revealed) {
                        prepareHidden(child)
                    } else {
                        showImmediate(child)
                    }
                }
                else -> {
                    // 位置存疑：宁可显示，不要留白洞
                    revealed.add(pos)
                    showImmediate(child)
                }
            }
        }
    }

    private fun showImmediate(view: View) {
        view.alpha = 1f
        view.translationY = 0f
        view.scaleX = 1f
        view.scaleY = 1f
    }

    private fun isAboveViewport(child: View): Boolean {
        val vpLoc = IntArray(2)
        val childLoc = IntArray(2)
        viewport.getLocationOnScreen(vpLoc)
        child.getLocationOnScreen(childLoc)
        return childLoc[1] + child.height <= vpLoc[1] + 2
    }

    /** 整项完全在视口底边之下（含容差），才允许预藏。 */
    private fun isClearlyBelowViewport(child: View): Boolean {
        val vpLoc = IntArray(2)
        val childLoc = IntArray(2)
        viewport.getLocationOnScreen(vpLoc)
        child.getLocationOnScreen(childLoc)
        val visibleBottom = vpLoc[1] + viewport.height
        return childLoc[1] >= visibleBottom - 2
    }

    private fun revealEntering(animate: Boolean) {
        for (i in 0 until list.childCount) {
            val child = list.getChildAt(i) ?: continue
            val pos = list.getChildAdapterPosition(child)
            if (pos == RecyclerView.NO_POSITION || pos in revealed) continue
            if (!isInViewport(child)) continue
            revealed.add(pos)
            if (animate) {
                animateIn(child)
            } else {
                child.animate().cancel()
                showImmediate(child)
            }
        }
    }

    private fun prepareHidden(view: View) {
        view.animate().cancel()
        view.alpha = 0f
        view.translationY = slidePx
        view.scaleX = 0.965f
        view.scaleY = 0.965f
    }

    private fun animateIn(view: View) {
        view.animate().cancel()
        if (view.alpha >= 0.99f && kotlin.math.abs(view.translationY) < 0.5f) {
            view.scaleX = 1f
            view.scaleY = 1f
            return
        }
        if (view.alpha > 0.15f) {
            // 尚未按 hidden 预备时，补一次起始态，避免闪一下
            prepareHidden(view)
        }
        view.animate()
            .alpha(1f)
            .translationY(0f)
            .scaleX(1f)
            .scaleY(1f)
            .setDuration(durationMs)
            .setInterpolator(interpolator)
            .start()
    }

    /** 露出约 15% 高度即触发淡入。 */
    private fun isInViewport(child: View): Boolean {
        val vpLoc = IntArray(2)
        val childLoc = IntArray(2)
        viewport.getLocationOnScreen(vpLoc)
        child.getLocationOnScreen(childLoc)
        val visibleTop = vpLoc[1]
        val visibleBottom = vpLoc[1] + viewport.height
        val childTop = childLoc[1]
        val childBottom = childLoc[1] + child.height
        if (childBottom <= visibleTop || childTop >= visibleBottom) return false
        val visibleH = (minOf(childBottom, visibleBottom) - maxOf(childTop, visibleTop)).coerceAtLeast(0)
        val threshold = (child.height * 0.15f).coerceAtLeast(slidePx * 0.5f)
        return visibleH >= threshold
    }
}
