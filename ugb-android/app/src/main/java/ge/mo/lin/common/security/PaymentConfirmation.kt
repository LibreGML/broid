package ge.mo.lin.common.security

enum class PaymentConfirmation { CONFIRMED, PENDING, CANCELLED, NOT_CONFIRMED }

/** A provider activity result can prompt a read, never prove a payment. */
fun paymentConfirmation(serverStatus: String?, callbackCode: Int?): PaymentConfirmation = when {
    serverStatus == "PAID" -> PaymentConfirmation.CONFIRMED
    serverStatus == "CLOSED" -> PaymentConfirmation.NOT_CONFIRMED
    serverStatus == null || callbackCode == null || callbackCode == 0 -> PaymentConfirmation.PENDING
    callbackCode == -2 -> PaymentConfirmation.CANCELLED
    else -> PaymentConfirmation.NOT_CONFIRMED
}

/**
 * 微信回调成功后轮询服务端订单状态的间隔（ms）。微信异步通知常需数秒到十几秒才落库，
 * 原先 4×650ms≈2.6s 太短，用户以为没付成会再下一单（#9）。总时长约 30s，前密后疏。
 */
val PAYMENT_POLL_DELAYS_MS: LongArray = longArrayOf(800, 1000, 1500, 2000, 2500, 3000, 4000, 5000, 5000, 5000)

/** 在途订单未确认时禁止再下新单的窗口；超过后视为放弃，允许重新下单。 */
const val PENDING_ORDER_GUARD_MS: Long = 2 * 60 * 1000L
