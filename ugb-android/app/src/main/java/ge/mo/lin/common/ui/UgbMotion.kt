package ge.mo.lin.common.ui

import android.animation.Animator
import android.animation.AnimatorListenerAdapter
import android.view.MotionEvent
import android.view.View
import android.view.ViewGroup
import android.view.animation.PathInterpolator
import androidx.recyclerview.widget.DefaultItemAnimator
import androidx.recyclerview.widget.RecyclerView
import ge.mo.lin.R

/**
 * 全 App 动效约定：时长/插值/按压反馈/列表动画。
 * Activity 窗体转场走 theme；此处覆盖交互微动效与列表默认动画。
 */
object UgbMotion {
    const val DURATION_MICRO = 140L
    const val DURATION_SHORT = 200L
    const val DURATION_MEDIUM = 280L
    const val DURATION_COMFORT = 360L

    val emphasizedDecelerate = PathInterpolator(0.05f, 0.7f, 0.1f, 1f)
    val standard = PathInterpolator(0.2f, 0f, 0f, 1f)
    val softOvershoot = PathInterpolator(0.34f, 1.56f, 0.64f, 1f)

    /** Animate only the bubble; the reserved delivery row must stay above the composer. */
    fun enterChatBubble(bubble: View) {
        bubble.animate().cancel()
        bubble.alpha = 0f
        bubble.translationY = 8 * bubble.resources.displayMetrics.density
        bubble.animate().alpha(1f).translationY(0f).setDuration(250)
            .setInterpolator(android.view.animation.OvershootInterpolator(.65f)).start()
    }

    /** 列表增删改：短而克制，避免聊天流等高速刷新场景抖动。 */
    fun softItemAnimator(): RecyclerView.ItemAnimator = DefaultItemAnimator().apply {
        addDuration = DURATION_SHORT
        moveDuration = DURATION_MEDIUM
        changeDuration = DURATION_SHORT
        removeDuration = DURATION_MICRO
        supportsChangeAnimations = false
    }

    /**
     * 按压缩放反馈。可重复调用；内部用 tag 防重复挂载。
     * @param scale 按下时的缩放，默认 0.96
     */
    fun bindPressScale(view: View, scale: Float = 0.96f) {
        if (view.getTag(R.id.ugb_press_scale_bound) == true) return
        view.setTag(R.id.ugb_press_scale_bound, true)
        view.isClickable = view.isClickable || view.hasOnClickListeners()
        val listener = View.OnTouchListener { v, event ->
            when (event.actionMasked) {
                MotionEvent.ACTION_DOWN -> {
                    v.animate().cancel()
                    v.animate()
                        .scaleX(scale)
                        .scaleY(scale)
                        .setDuration(DURATION_MICRO)
                        .setInterpolator(standard)
                        .start()
                }
                MotionEvent.ACTION_UP, MotionEvent.ACTION_CANCEL -> {
                    v.animate().cancel()
                    v.animate()
                        .scaleX(1f)
                        .scaleY(1f)
                        .setDuration(DURATION_SHORT)
                        .setInterpolator(softOvershoot)
                        .start()
                }
            }
            false
        }
        view.setOnTouchListener(listener)
    }

    /** 为容器内常见可点控件批量挂按压反馈（跳过 EditText/RecyclerView 等）。 */
    fun bindPressScaleTree(root: View, maxDepth: Int = 4) {
        walk(root, 0, maxDepth) { view ->
            if (view is RecyclerView || view is android.widget.EditText || view is android.widget.ScrollView) {
                return@walk false
            }
            if (view.isClickable && view.hasOnClickListeners()) {
                bindPressScale(view)
            }
            true
        }
    }

    /** 底栏 Tab 选中：图标轻弹 + 标签轻微强调。 */
    fun animateTabSelection(icon: View, label: View, selected: Boolean) {
        icon.animate().cancel()
        label.animate().cancel()
        if (selected) {
            icon.scaleX = 0.86f
            icon.scaleY = 0.86f
            icon.animate()
                .scaleX(1f)
                .scaleY(1f)
                .setDuration(DURATION_MEDIUM)
                .setInterpolator(softOvershoot)
                .start()
            label.animate()
                .alpha(1f)
                .setDuration(DURATION_SHORT)
                .setInterpolator(standard)
                .start()
        } else {
            icon.animate()
                .scaleX(1f)
                .scaleY(1f)
                .setDuration(DURATION_SHORT)
                .setInterpolator(standard)
                .start()
        }
    }

    /** 页面内容首次进入：轻微上浮淡入（避免与 Activity 窗体转场叠太重）。 */
    fun playContentEnter(root: View, delayMs: Long = 0L) {
        if (root.getTag(R.id.ugb_content_enter_played) == true) return
        root.setTag(R.id.ugb_content_enter_played, true)
        val density = root.resources.displayMetrics.density
        root.alpha = 0f
        root.translationY = 10f * density
        root.animate()
            .alpha(1f)
            .translationY(0f)
            .setStartDelay(delayMs)
            .setDuration(DURATION_COMFORT)
            .setInterpolator(emphasizedDecelerate)
            .start()
    }

    fun playDialogCardEnter(card: View) {
        val density = card.resources.displayMetrics.density
        card.alpha = 0f
        card.scaleX = 0.92f
        card.scaleY = 0.92f
        card.translationY = 8f * density
        card.animate()
            .alpha(1f)
            .scaleX(1f)
            .scaleY(1f)
            .translationY(0f)
            .setDuration(DURATION_MEDIUM)
            .setInterpolator(softOvershoot)
            .start()
    }

    fun crossfade(from: View?, to: View, duration: Long = DURATION_SHORT) {
        to.alpha = 0f
        to.visibility = View.VISIBLE
        to.animate()
            .alpha(1f)
            .setDuration(duration)
            .setInterpolator(standard)
            .start()
        from?.animate()
            ?.alpha(0f)
            ?.setDuration(duration)
            ?.setInterpolator(standard)
            ?.setListener(object : AnimatorListenerAdapter() {
                override fun onAnimationEnd(animation: Animator) {
                    from.visibility = View.GONE
                    from.alpha = 1f
                    from.animate().setListener(null)
                }
            })
            ?.start()
    }

    private fun walk(view: View, depth: Int, maxDepth: Int, visitor: (View) -> Boolean) {
        if (depth > maxDepth) return
        if (!visitor(view)) return
        if (view is ViewGroup) {
            for (i in 0 until view.childCount) {
                walk(view.getChildAt(i), depth + 1, maxDepth, visitor)
            }
        }
    }
}
