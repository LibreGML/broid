package ge.mo.lin.feature.game.dual

import android.content.Context
import android.view.View
import androidx.annotation.StringRes
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import ge.mo.lin.R

fun View.applyDualGameInsets(statusBarSpace: View, bottomBar: View) {
    ViewCompat.setOnApplyWindowInsetsListener(this) { _, insets ->
        val bars = insets.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout())
        statusBarSpace.layoutParams = statusBarSpace.layoutParams.also { it.height = bars.top }
        statusBarSpace.requestLayout()
        bottomBar.setPadding(
            bottomBar.paddingLeft,
            bottomBar.paddingTop,
            bottomBar.paddingRight,
            bars.bottom + (10 * resources.displayMetrics.density).toInt(),
        )
        insets
    }
    ViewCompat.requestApplyInsets(this)
}

fun dualGameEnded(status: String): Boolean = DualGameSession.isTerminal(status)

fun dualOutcomeText(
    context: Context,
    status: String,
    winnerUserId: String?,
    me: String,
    @StringRes winRes: Int,
    @StringRes loseRes: Int,
    @StringRes drawRes: Int,
): String = when (status) {
    "DRAW" -> context.getString(drawRes)
    "FINISHED" -> when (winnerUserId) {
        me -> context.getString(winRes)
        null -> context.getString(drawRes)
        else -> context.getString(loseRes)
    }
    "EXPIRED", "SUPERSEDED" -> context.getString(R.string.dual_game_session_expired)
    "ABANDONED" -> context.getString(R.string.dual_game_session_abandoned)
    else -> status
}
