package ge.mo.lin.feature.mine

import android.animation.Animator
import android.animation.AnimatorListenerAdapter
import android.animation.ValueAnimator
import android.view.MotionEvent
import android.view.View
import android.view.ViewConfiguration
import android.view.animation.DecelerateInterpolator
import android.view.animation.PathInterpolator
import kotlin.math.abs
import kotlin.math.hypot

/**
 * 钱包余额卡按压：按哪角，哪角侧下沉（刚体倾角），缩放只作极轻辅助。
 * 中心 pivot，避免触点支点造成对角拉伸。
 */
object WalletBalanceTilt {

    /** 略大于 1.5°，否则真机几乎只看出等比缩小 */
    private const val MAX_ROT = 3.2f
    private const val SCALE_EDGE = 0.994f
    private const val SCALE_CENTER = 0.99f
    private const val CENTER = 0.14f
    private const val IN_MS = 180L
    private const val FOLLOW_MS = 100L
    private const val OUT_MS = 280L
    /** 中等透视：倾角可见，又不成梯形拉伸 */
    private const val CAMERA_MUL = 3000f

    fun attach(card: View) {
        val density = card.resources.displayMetrics.density
        card.cameraDistance = CAMERA_MUL * density
        card.setLayerType(View.LAYER_TYPE_HARDWARE, null)
        card.outlineProvider = null
        card.elevation = 0f
        card.translationZ = 0f
        card.stateListAnimator = null
        card.foreground = null
        (card.parent as? android.view.ViewGroup)?.let { host ->
            host.clipChildren = false
            (host.parent as? android.view.ViewGroup)?.clipChildren = false
        }

        val touchSlop = ViewConfiguration.get(card.context).scaledTouchSlop
        val easeIn = PathInterpolator(0.22f, 0.0f, 0.2f, 1f)
        val easeOut = DecelerateInterpolator(1.7f)

        var tracking = false
        var downX = 0f
        var downY = 0f
        var anim: ValueAnimator? = null
        var rx = 0f
        var ry = 0f
        var sc = 1f

        fun pivotCenter() {
            if (card.width > 0) {
                card.pivotX = card.width * 0.5f
                card.pivotY = card.height * 0.5f
            }
        }

        fun paint(nRx: Float, nRy: Float, nSc: Float) {
            pivotCenter()
            rx = nRx
            ry = nRy
            sc = nSc
            card.rotationX = nRx
            card.rotationY = nRy
            card.scaleX = nSc
            card.scaleY = nSc
            card.translationX = 0f
            card.translationY = 0f
            card.translationZ = 0f
            card.elevation = 0f
            card.foreground = null
        }

        fun goal(x: Float, y: Float): FloatArray {
            val w = card.width.toFloat().coerceAtLeast(1f)
            val h = card.height.toFloat().coerceAtLeast(1f)
            val nx = ((x.coerceIn(0f, w) / w) * 2f - 1f).coerceIn(-1f, 1f)
            val ny = ((y.coerceIn(0f, h) / h) * 2f - 1f).coerceIn(-1f, 1f)
            if (abs(nx) < CENTER && abs(ny) < CENTER) {
                return floatArrayOf(0f, 0f, SCALE_CENTER)
            }
            // 按侧下沉：上压 +rotX，下压 -rotX；左压 -rotY，右压 +rotY
            val rotX = (-ny * MAX_ROT).coerceIn(-MAX_ROT, MAX_ROT)
            val rotY = (nx * MAX_ROT).coerceIn(-MAX_ROT, MAX_ROT)
            return floatArrayOf(rotX, rotY, SCALE_EDGE)
        }

        fun go(toRx: Float, toRy: Float, toSc: Float, ms: Long, ease: android.animation.TimeInterpolator) {
            anim?.cancel()
            val a0 = rx
            val b0 = ry
            val s0 = sc
            if (abs(a0 - toRx) < 0.005f && abs(b0 - toRy) < 0.005f && abs(s0 - toSc) < 0.0005f) {
                paint(toRx, toRy, toSc)
                return
            }
            anim = ValueAnimator.ofFloat(0f, 1f).also { va ->
                va.duration = ms
                va.interpolator = ease
                va.addUpdateListener {
                    val t = it.animatedValue as Float
                    paint(a0 + (toRx - a0) * t, b0 + (toRy - b0) * t, s0 + (toSc - s0) * t)
                }
                va.addListener(object : AnimatorListenerAdapter() {
                    override fun onAnimationEnd(animation: Animator) {
                        paint(toRx, toRy, toSc)
                    }
                })
                va.start()
            }
        }

        fun press(x: Float, y: Float, ms: Long) {
            val g = goal(x, y)
            go(g[0], g[1], g[2], ms, easeIn)
        }

        card.isClickable = true
        card.isFocusable = true
        card.post { pivotCenter(); paint(0f, 0f, 1f) }

        card.setOnTouchListener { v, e ->
            when (e.actionMasked) {
                MotionEvent.ACTION_DOWN -> {
                    if (card.width <= 0) return@setOnTouchListener true
                    tracking = true
                    downX = e.x
                    downY = e.y
                    v.parent?.requestDisallowInterceptTouchEvent(true)
                    v.performHapticFeedback(android.view.HapticFeedbackConstants.KEYBOARD_TAP)
                    press(e.x, e.y, IN_MS)
                    true
                }
                MotionEvent.ACTION_MOVE -> {
                    if (!tracking) return@setOnTouchListener false
                    press(e.x, e.y, FOLLOW_MS)
                    true
                }
                MotionEvent.ACTION_UP, MotionEvent.ACTION_CANCEL -> {
                    if (!tracking) return@setOnTouchListener false
                    tracking = false
                    v.parent?.requestDisallowInterceptTouchEvent(false)
                    go(0f, 0f, 1f, OUT_MS, easeOut)
                    if (e.actionMasked == MotionEvent.ACTION_UP &&
                        hypot(e.x - downX, e.y - downY) <= touchSlop
                    ) {
                        v.playSoundEffect(android.view.SoundEffectConstants.CLICK)
                    }
                    true
                }
                else -> false
            }
        }
    }
}
