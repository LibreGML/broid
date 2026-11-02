package ge.mo.lin.common.security

import android.annotation.SuppressLint
import android.view.View

object TouchObscuration {
    // MotionEvent flags; keeping policy pure makes both cases testable on JVM.
    fun blocked(flags: Int, partial: Boolean) = flags and 1 != 0 || (partial && flags and 2 != 0)
}

/** Only credential/transaction confirmations opt into partial-overlay blocking. */
@SuppressLint("ClickableViewAccessibility")
fun View.protectSensitiveTouch() {
    filterTouchesWhenObscured = true
    setOnTouchListener { _, event -> TouchObscuration.blocked(event.flags, partial = true) }
}
