package ge.mo.lin.feature.game.guandan

import android.annotation.SuppressLint
import android.content.Context
import android.util.AttributeSet
import android.view.MotionEvent
import android.view.View
import android.view.ViewConfiguration
import android.widget.LinearLayout
import kotlin.math.abs

/**
 * 手牌容器：点一下切换单张；按住横向滑过一串牌 = 批量选中（起点未选）或批量取消（起点已选）。
 * 牌叠得很紧时，靠手指 x 命中最上层（右侧）那张。
 */
class GuandanHandLayout @JvmOverloads constructor(
    context: Context,
    attrs: AttributeSet? = null,
) : LinearLayout(context, attrs) {

    interface Listener {
        fun isCardSelected(id: String): Boolean
        fun onCardsSelected(changes: Map<String, Boolean>)
    }

    var listener: Listener? = null
    var touchEnabled: Boolean = true

    private val slop = ViewConfiguration.get(context).scaledTouchSlop
    private var downX = 0f
    private var anchor = -1
    private var dragging = false
    private var target = true
    private var original: Map<String, Boolean> = emptyMap()

    override fun onInterceptTouchEvent(ev: MotionEvent): Boolean = touchEnabled && childCount > 0

    @SuppressLint("ClickableViewAccessibility")
    override fun onTouchEvent(ev: MotionEvent): Boolean {
        val l = listener ?: return false
        if (!touchEnabled) return false
        when (ev.actionMasked) {
            MotionEvent.ACTION_DOWN -> {
                anchor = indexAt(ev.x)
                if (anchor < 0) return false
                downX = ev.x
                dragging = false
                original = (0 until childCount).mapNotNull { idOf(it) }.associateWith { l.isCardSelected(it) }
                target = !(original[idOf(anchor)] ?: false)
                // 手牌放得下时禁止外层横滑抢事件；放不下仍允许滚动
                val scroller = parent as? View
                if (scroller != null && width <= scroller.width) parent.requestDisallowInterceptTouchEvent(true)
                return true
            }
            MotionEvent.ACTION_MOVE -> {
                if (anchor < 0) return false
                if (!dragging && abs(ev.x - downX) < slop) return true
                dragging = true
                val cur = indexAt(ev.x).takeIf { it >= 0 } ?: return true
                val lo = minOf(anchor, cur)
                val hi = maxOf(anchor, cur)
                val changes = HashMap<String, Boolean>()
                for (i in 0 until childCount) {
                    val id = idOf(i) ?: continue
                    val want = if (i in lo..hi) target else (original[id] ?: false)
                    if (l.isCardSelected(id) != want) changes[id] = want
                }
                if (changes.isNotEmpty()) l.onCardsSelected(changes)
                return true
            }
            MotionEvent.ACTION_UP -> {
                if (anchor >= 0 && !dragging) {
                    idOf(anchor)?.let { l.onCardsSelected(mapOf(it to target)) }
                }
                anchor = -1
                return true
            }
            MotionEvent.ACTION_CANCEL -> {
                anchor = -1
                return true
            }
        }
        return false
    }

    private fun idOf(index: Int): String? = getChildAt(index)?.tag as? String

    /** 从最上层（右侧）往下找第一张覆盖 x 的牌；超出两端时夹到首/末张。 */
    private fun indexAt(x: Float): Int {
        if (childCount == 0) return -1
        for (i in childCount - 1 downTo 0) {
            val c = getChildAt(i)
            if (x >= c.left + c.translationX && x < c.right + c.translationX) return i
        }
        return if (x < getChildAt(0).left) 0 else childCount - 1
    }
}
