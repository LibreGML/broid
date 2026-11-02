package ge.mo.lin.common.ui

import android.app.Activity
import android.content.Context
import android.content.ContextWrapper
import android.os.Handler
import android.os.Looper
import android.view.Gravity
import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import android.widget.FrameLayout
import android.widget.TextView
import androidx.annotation.StringRes
import androidx.fragment.app.Fragment
import ge.mo.lin.R
import ge.mo.lin.common.prefs.ChatThemePalette
import ge.mo.lin.common.prefs.ChatThemeUi

/**
 * 全 App 统一轻提示：屏幕中央浮层胶囊，不贴底、不挡底栏/通知引导条。
 * 主题青绿点缀，替代系统 Toast / Material Snackbar。
 */
object UgbTip {
    const val LENGTH_SHORT = 1800L
    const val LENGTH_LONG = 2800L

    enum class Style {
        NEUTRAL,
        SUCCESS,
        ERROR,
    }

    private val mainHandler = Handler(Looper.getMainLooper())
    private var currentHost: ViewGroup? = null
    private var currentTip: View? = null
    private var hideRunnable: Runnable? = null

    fun show(
        context: Context,
        message: CharSequence,
        durationMs: Long = LENGTH_SHORT,
        style: Style = Style.NEUTRAL,
        actionLabel: CharSequence? = null,
        action: (() -> Unit)? = null,
    ) {
        if (message.isBlank()) return
        val activity = context.findActivity() ?: return
        if (activity.isFinishing || activity.isDestroyed) return
        mainHandler.post {
            if (activity.isFinishing || activity.isDestroyed) return@post
            // 优先挂到最顶层窗口（BottomSheet/Dialog），避免提示被挡在 sheet 下面。
            val host = topmostContentHost(activity)
                ?: activity.findViewById(android.R.id.content)
                ?: return@post
            present(host, message.toString(), durationMs, style, actionLabel, action)
        }
    }

    fun show(
        context: Context,
        @StringRes messageRes: Int,
        durationMs: Long = LENGTH_SHORT,
        style: Style = Style.NEUTRAL,
    ) {
        show(context, context.getString(messageRes), durationMs, style)
    }

    fun show(
        view: View,
        message: CharSequence,
        durationMs: Long = LENGTH_SHORT,
        style: Style = Style.NEUTRAL,
        actionLabel: CharSequence? = null,
        action: (() -> Unit)? = null,
    ) = show(view.context, message, durationMs, style, actionLabel, action)

    fun show(
        view: View,
        @StringRes messageRes: Int,
        durationMs: Long = LENGTH_SHORT,
        style: Style = Style.NEUTRAL,
    ) = show(view.context, messageRes, durationMs, style)

    fun show(
        fragment: Fragment,
        message: CharSequence,
        durationMs: Long = LENGTH_SHORT,
        style: Style = Style.NEUTRAL,
        actionLabel: CharSequence? = null,
        action: (() -> Unit)? = null,
    ) {
        val ctx = fragment.context ?: return
        show(ctx, message, durationMs, style, actionLabel, action)
    }

    fun show(
        fragment: Fragment,
        @StringRes messageRes: Int,
        durationMs: Long = LENGTH_SHORT,
        style: Style = Style.NEUTRAL,
    ) {
        val ctx = fragment.context ?: return
        show(ctx, messageRes, durationMs, style)
    }

    fun success(context: Context, message: CharSequence, durationMs: Long = LENGTH_SHORT) =
        show(context, message, durationMs, Style.SUCCESS)

    fun success(context: Context, @StringRes messageRes: Int, durationMs: Long = LENGTH_SHORT) =
        show(context, messageRes, durationMs, Style.SUCCESS)

    fun error(context: Context, message: CharSequence, durationMs: Long = LENGTH_LONG) =
        show(context, message, durationMs, Style.ERROR)

    fun error(context: Context, @StringRes messageRes: Int, durationMs: Long = LENGTH_LONG) =
        show(context, messageRes, durationMs, Style.ERROR)

    private fun present(
        host: ViewGroup,
        message: String,
        durationMs: Long,
        style: Style,
        actionLabel: CharSequence?,
        action: (() -> Unit)?,
    ) {
        dismissInternal(animate = false)
        val tip = LayoutInflater.from(host.context).inflate(R.layout.view_ugb_tip, host, false)
        val text = tip.findViewById<TextView>(R.id.ugbTipText)
        val accent = tip.findViewById<View>(R.id.ugbTipAccent)
        val actionView = tip.findViewById<TextView>(R.id.ugbTipAction)
        text.text = message
        val theme = ChatThemePalette.current()
        val density = host.resources.displayMetrics.density
        when (style) {
            Style.SUCCESS, Style.NEUTRAL -> {
                tip.background = ChatThemeUi.tipCapsule(theme, density)
                accent.setBackgroundColor(theme.accent)
                text.setTextColor(theme.ink)
                actionView.setTextColor(theme.accent)
            }
            Style.ERROR -> {
                tip.background = ChatThemeUi.tipErrorCapsule(density)
                accent.setBackgroundColor(0xFFFF6B8A.toInt())
                text.setTextColor(0xFF5A3048.toInt())
                actionView.setTextColor(0xFFFF4D9A.toInt())
            }
        }
        val hasAction = !actionLabel.isNullOrBlank() && action != null
        if (hasAction) {
            actionView.visibility = View.VISIBLE
            actionView.text = actionLabel
            actionView.setOnClickListener {
                dismissInternal(animate = true)
                action.invoke()
            }
        } else {
            actionView.visibility = View.GONE
        }
        // v1：屏幕正中，不贴底、不挡底栏
        val lp = FrameLayout.LayoutParams(
            ViewGroup.LayoutParams.WRAP_CONTENT,
            ViewGroup.LayoutParams.WRAP_CONTENT,
            Gravity.CENTER,
        )
        tip.alpha = 0f
        tip.scaleX = 0.9f
        tip.scaleY = 0.9f
        tip.translationY = 14f * density
        host.addView(tip, lp)
        currentHost = host
        currentTip = tip
        tip.animate()
            .alpha(1f)
            .scaleX(1f)
            .scaleY(1f)
            .translationY(0f)
            .setDuration(UgbMotion.DURATION_MEDIUM)
            .setInterpolator(UgbMotion.softOvershoot)
            .start()
        val hide = Runnable { dismissInternal(animate = true) }
        hideRunnable = hide
        mainHandler.postDelayed(hide, if (hasAction) maxOf(durationMs, LENGTH_LONG) else durationMs)
    }

    private fun dismissInternal(animate: Boolean) {
        hideRunnable?.let { mainHandler.removeCallbacks(it) }
        hideRunnable = null
        val tip = currentTip ?: return
        val host = currentHost
        currentTip = null
        currentHost = null
        if (!animate || tip.parent == null) {
            (tip.parent as? ViewGroup)?.removeView(tip)
            return
        }
        tip.animate()
            .alpha(0f)
            .scaleX(0.96f)
            .scaleY(0.96f)
            .translationY((-6f) * tip.resources.displayMetrics.density)
            .setDuration(UgbMotion.DURATION_SHORT)
            .setInterpolator(UgbMotion.standard)
            .withEndAction { host?.removeView(tip) }
            .start()
    }

    private fun Context.findActivity(): Activity? {
        var ctx: Context? = this
        while (ctx is ContextWrapper) {
            if (ctx is Activity) return ctx
            ctx = ctx.baseContext
        }
        return ctx as? Activity
    }

    /** 取该 Activity 当前最顶层可见 decor 的 content，使提示盖过 Dialog / BottomSheet。 */
    private fun topmostContentHost(activity: Activity): ViewGroup? {
        return try {
            val wmg = Class.forName("android.view.WindowManagerGlobal")
            val instance = wmg.getMethod("getInstance").invoke(null) ?: return null
            val field = wmg.getDeclaredField("mViews").apply { isAccessible = true }
            @Suppress("UNCHECKED_CAST")
            val views = field.get(instance) as? List<View> ?: return null
            for (i in views.lastIndex downTo 0) {
                val root = views[i]
                if (root.visibility != View.VISIBLE || !root.isShown) continue
                val owner = root.context.findActivity() ?: continue
                if (owner !== activity) continue
                val content = root.findViewById<ViewGroup>(android.R.id.content)
                if (content != null) return content
                if (root is ViewGroup) return root
            }
            null
        } catch (_: Throwable) {
            null
        }
    }
}
