package ge.mo.lin.feature.game.guandan

import android.content.Context
import android.content.res.Configuration
import kotlin.math.max
import kotlin.math.min

/**
 * 掼蛋 UI 分辨率自适应。
 *
 * 基准：短边 ≈ 360dp、横屏长边 ≈ 640dp（720×1280 @320dpi）观感合适。
 * 高分宽屏（如 1440×3200 @560dpi 横屏长边 ~914dp）若仍用固定 48dp 手牌，
 * 相对桌面会显得过小 → 按长边占比放大，并限制上下限。
 */
object GuandanUiScale {
    private const val REF_SHORT_DP = 360f
    private const val REF_LONG_DP = 640f
    private const val REF_HAND_W_DP = 48f
    private const val TARGET_HAND_WIDTH_FRAC = REF_HAND_W_DP / REF_LONG_DP // ≈0.075

    fun scale(context: Context): Float {
        val cfg = context.resources.configuration
        val shortDp = min(cfg.screenWidthDp, cfg.screenHeightDp).toFloat().coerceAtLeast(1f)
        val longDp = max(cfg.screenWidthDp, cfg.screenHeightDp).toFloat().coerceAtLeast(shortDp)
        val byShort = shortDp / REF_SHORT_DP
        val byLong = if (cfg.orientation == Configuration.ORIENTATION_LANDSCAPE) {
            (longDp * TARGET_HAND_WIDTH_FRAC) / REF_HAND_W_DP
        } else {
            byShort
        }
        return max(byShort, byLong).coerceIn(1.0f, 1.55f)
    }

    fun handCardDp(context: Context): Pair<Float, Float> {
        val s = scale(context)
        val landscape = context.resources.configuration.orientation ==
            Configuration.ORIENTATION_LANDSCAPE
        // 横屏再放大候选牌；牌面 + 抬高须落入 handSlot，且不压住己方出牌区
        val base = if (landscape) 54f to 68f else 56f to 82f
        return base.first * s to base.second * s
    }

    fun tableCardDp(context: Context): Pair<Float, Float> {
        val s = scale(context)
        val landscape = context.resources.configuration.orientation ==
            Configuration.ORIENTATION_LANDSCAPE
        // 桌牌略放大，便于看清对家出牌
        val base = if (landscape) 38f to 54f else 42f to 62f
        return base.first * s to base.second * s
    }

    fun px(context: Context, dp: Float): Int =
        (dp * context.resources.displayMetrics.density * scale(context)).toInt()
}
