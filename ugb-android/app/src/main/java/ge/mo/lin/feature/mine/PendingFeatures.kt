package ge.mo.lin.feature.mine

/**
 * 未接上的服务端能力只能提示「暂未开放」。
 * 历史版本会提示「已提交 / 已成功」，用户会以为卡密已兑换、举报已生效、注销已受理，
 * 因此文案集中在此，便于统一校验（见 PendingFeaturesTest）。
 */
object PendingFeatures {
    const val CARD_CODE = "卡密兑换暂未开放，请稍后再试"
    const val REPORT = "举报功能准备中，暂未开放"
    const val CANCEL_ACCOUNT = "注销账号暂未开放，请稍后再试"
    const val FACE_VERIFY = "人脸认证暂未开放，请稍后再试"

    /** 未开放入口的提示必须自报「暂未开放」，否则就是假提交。 */
    fun isPlaceholder(text: String): Boolean = text.contains("暂未开放")
}
