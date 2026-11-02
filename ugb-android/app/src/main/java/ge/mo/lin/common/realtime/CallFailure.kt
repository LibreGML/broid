package ge.mo.lin.common.realtime

/** Vendor descriptions may contain credentials. Keep only bounded classifications. */
internal fun callFailureCategory(code: Int, description: String): String {
    val detail = description.take(2048).lowercase(java.util.Locale.ROOT)
    return when {
        detail.contains("activate trtc") || detail.contains("trtc service is not enabled") -> "activation"
        detail.contains("region") || detail.contains("地区") -> "region"
        code == -3320 || code == -100018 || detail.contains("usersig") -> "signature"
        code == -3301 -> "room_entry"
        else -> "vendor"
    }
}

internal fun callFailureMessage(code: Int, description: String): String =
    when (callFailureCategory(code, description)) {
        "activation" -> "音视频服务暂不可用，请检查当前应用的服务配置（错误 $code）"
        "region" -> "当前应用的音视频服务地区不可用（错误 $code）"
        "signature" -> "音视频身份验证失败，请稍后重试（错误 $code）"
        else -> when (code) {
            -3301 -> "加入通话失败，请稍后重试（错误 -3301）"
            -3308 -> "加入通话超时，请检查网络后重试"
            6017 -> "对方 IM 账号未就绪或不存在，请先互发一条消息后再拨打"
            6014 -> "IM 未登录，请重新进入聊天页后再拨打"
            8021 -> "对方当前未登录 IM，无法接通"
            else -> "通话暂不可用，请稍后重试（错误 $code）"
        }
    }
