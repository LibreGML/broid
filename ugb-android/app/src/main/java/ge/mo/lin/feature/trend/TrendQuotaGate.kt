package ge.mo.lin.feature.trend

import android.app.Activity
import ge.mo.lin.R
import ge.mo.lin.common.network.ApiErrorMapper
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.network.TrendQuota
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.common.ui.VipGate
import ge.mo.lin.feature.mine.UserProfileActivity
import ge.mo.lin.ui.common.UgbDialog

/** 动态发布配额闸门：免费 20 条 / 会员无限 / 过期超额清理. */
object TrendQuotaGate {
    suspend fun fetch(): TrendQuota? =
        runCatching { NetworkModule.api.trendQuota().data }.getOrNull()

    /** @return true 允许继续发布流程；false 已弹窗拦截. */
    suspend fun ensureCanPublish(activity: Activity): Boolean {
        val quota = runCatching { NetworkModule.api.trendQuota().data }
            .onFailure { UgbTip.show(activity, ApiErrorMapper.message(it)) }
            .getOrNull() ?: return false
        return ensureCanPublish(activity, quota)
    }

    fun ensureCanPublish(activity: Activity, quota: TrendQuota): Boolean {
        if (quota.canPublish || quota.unlimited || quota.vipActive) return true
        if (quota.needsCleanup) {
            UgbDialog.confirm(
                context = activity,
                title = activity.getString(R.string.trend_quota_cleanup_title),
                message = activity.getString(R.string.trend_quota_cleanup_body),
                positiveText = activity.getString(R.string.trend_quota_cleanup_action),
                negativeText = activity.getString(R.string.trend_quota_vip_action),
                onPositive = { _ ->
                    val me = NetworkModule.sessions.userId
                    if (me.isNotBlank()) UserProfileActivity.start(activity, me)
                },
                onNegative = { _ -> VipGate.openVip(activity) },
            )
            return false
        }
        UgbDialog.confirm(
            context = activity,
            title = activity.getString(R.string.trend_quota_full_title),
            message = activity.getString(R.string.trend_quota_full_body),
            positiveText = activity.getString(R.string.trend_quota_cleanup_action),
            negativeText = activity.getString(R.string.trend_quota_vip_action),
            onPositive = { _ ->
                val me = NetworkModule.sessions.userId
                if (me.isNotBlank()) UserProfileActivity.start(activity, me)
            },
            onNegative = { _ -> VipGate.openVip(activity) },
        )
        return false
    }

    fun remainingLabel(activity: Activity, quota: TrendQuota): String = when {
        quota.unlimited || quota.vipActive -> activity.getString(R.string.trend_quota_unlimited)
        quota.needsCleanup -> activity.getString(R.string.trend_quota_cleanup_title)
        else -> activity.getString(
            R.string.trend_quota_remaining,
            quota.remaining.coerceAtLeast(0L).toInt(),
        )
    }

    fun handlePublishError(activity: Activity, error: Throwable): Boolean {
        val reason = ApiErrorMapper.reason(error).orEmpty()
        return when (reason) {
            "TREND_LIMIT_REACHED" -> {
                UgbDialog.confirm(
                    context = activity,
                    title = activity.getString(R.string.trend_quota_full_title),
                    message = activity.getString(R.string.trend_quota_full_body),
                    positiveText = activity.getString(R.string.trend_quota_cleanup_action),
                    negativeText = activity.getString(R.string.trend_quota_vip_action),
                    onPositive = { _ ->
                        val me = NetworkModule.sessions.userId
                        if (me.isNotBlank()) UserProfileActivity.start(activity, me)
                    },
                    onNegative = { _ -> VipGate.openVip(activity) },
                )
                true
            }
            "TREND_CLEANUP_REQUIRED" -> {
                UgbDialog.confirm(
                    context = activity,
                    title = activity.getString(R.string.trend_quota_cleanup_title),
                    message = activity.getString(R.string.trend_quota_cleanup_body),
                    positiveText = activity.getString(R.string.trend_quota_cleanup_action),
                    negativeText = activity.getString(R.string.trend_quota_vip_action),
                    onPositive = { _ ->
                        val me = NetworkModule.sessions.userId
                        if (me.isNotBlank()) UserProfileActivity.start(activity, me)
                    },
                    onNegative = { _ -> VipGate.openVip(activity) },
                )
                true
            }
            else -> false
        }
    }
}
