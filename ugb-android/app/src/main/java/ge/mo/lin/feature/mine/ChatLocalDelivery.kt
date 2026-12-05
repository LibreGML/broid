package ge.mo.lin.feature.mine

/**
 * 本地气泡的投递状态收敛。
 *
 * 图片要先上传、再送 TIM：上传或读 URI 失败时，气泡如果不能落到 LOCAL_FAILED，
 * 就会一直停在「发送中」转圈，用户既看不到失败也点不了重试。
 */
object ChatLocalDelivery {
    const val SENDING = "LOCAL_SENDING"
    const val FAILED = "LOCAL_FAILED"
    const val SENT = "SENT"
    const val DELIVERED = "DELIVERED"

    fun isSending(status: String?): Boolean = status == SENDING

    /** 失败收敛：只有还在发送中的气泡才转成可重试的失败态，已发出的不能被改写。 */
    fun failedForRetry(status: String?): String =
        if (isSending(status)) FAILED else status.orEmpty()

    fun isRetryable(status: String?): Boolean = status == FAILED
}
