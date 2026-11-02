package ge.mo.lin.feature.mine

import ge.mo.lin.common.util.parseTimestampMillis

internal enum class ChatDeliveryStatus { READ, DELIVERED, SENDING, UNCONFIRMED, SENT }

internal fun chatDeliveryStatus(
    deliveryStatus: String,
    readAt: String?,
    createdAt: String?,
    nowMs: Long = System.currentTimeMillis(),
): ChatDeliveryStatus = when {
    !readAt.isNullOrBlank() -> ChatDeliveryStatus.READ
    deliveryStatus.equals("SENT", true) || deliveryStatus.equals("DELIVERED", true) -> ChatDeliveryStatus.DELIVERED
    deliveryStatus.equals("PENDING", true) -> {
        val created = parseTimestampMillis(createdAt)
        if (created != null && created <= nowMs && nowMs - created < 120_000L) ChatDeliveryStatus.SENDING
        else ChatDeliveryStatus.UNCONFIRMED
    }
    else -> ChatDeliveryStatus.SENT
}
