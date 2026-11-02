package ge.mo.lin.common.ui

import android.animation.Animator
import android.animation.AnimatorListenerAdapter
import android.view.View
import android.view.ViewTreeObserver
import android.view.animation.PathInterpolator

/** Keeps the outgoing page intact until the incoming page has its first measured frame. */
class TabContentTransition {
    private var generation = 0
    private var view: View? = null
    private var observer: ViewTreeObserver? = null
    private var pending: ViewTreeObserver.OnPreDrawListener? = null
    private var finish: (() -> Unit)? = null
    fun settle() {
        generation++
        pending?.let { if(observer?.isAlive == true) observer?.removeOnPreDrawListener(it) }
        pending = null; observer = null
        view?.animate()?.setListener(null)
        view?.animate()?.cancel()
        view?.apply { alpha = 1f; translationY = 0f }
        view = null
        val callback = finish; finish = null; callback?.invoke()
    }
    fun enter(target: View, done: () -> Unit) {
        settle()
        view = target; finish = done
        val ticket = generation
        target.alpha = 0f
        val tree = target.viewTreeObserver
        observer = tree
        val listener = object : ViewTreeObserver.OnPreDrawListener {
            override fun onPreDraw(): Boolean {
                if(tree.isAlive) tree.removeOnPreDrawListener(this)
                pending = null; observer = null
                if(ticket != generation || !target.isAttachedToWindow) return true
                target.animate().alpha(1f).setDuration(180)
                    .setInterpolator(PathInterpolator(.2f,0f,0f,1f))
                    .setListener(object : AnimatorListenerAdapter() {
                        override fun onAnimationEnd(animation: Animator) { if(ticket == generation) settle() }
                    }).start()
                return true
            }
        }
        pending = listener; tree.addOnPreDrawListener(listener)
        target.invalidate()
    }
}
