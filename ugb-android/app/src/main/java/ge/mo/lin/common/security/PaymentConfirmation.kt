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
