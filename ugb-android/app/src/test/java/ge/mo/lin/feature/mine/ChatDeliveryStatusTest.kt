package ge.mo.lin.feature.mine

import org.junit.Assert.assertEquals
import org.junit.Test

class ChatDeliveryStatusTest {
    private val created = 1_000_000L

    @Test fun pendingStaysSendingOnlyBeforeTwoMinuteBoundary() {
        assertEquals(ChatDeliveryStatus.SENDING, chatDeliveryStatus("PENDING", null, "$created", created))
        assertEquals(ChatDeliveryStatus.SENDING, chatDeliveryStatus("PENDING", null, "$created", created + 119_999))
        assertEquals(ChatDeliveryStatus.UNCONFIRMED, chatDeliveryStatus("PENDING", null, "$created", created + 120_000))
        assertEquals(ChatDeliveryStatus.UNCONFIRMED, chatDeliveryStatus("pending", null, "$created", created + 999_999))
    }

    @Test fun missingMalformedAndFuturePendingTimesAreUnconfirmed() {
        for (timestamp in listOf(null, "", "not-time", "2026-02-30T03:00:00Z", "2026-10-14T03:00:00Zjunk", "${created + 1}")) {
            assertEquals(timestamp, ChatDeliveryStatus.UNCONFIRMED, chatDeliveryStatus("PENDING", null, timestamp, created))
        }
    }

    @Test fun readOrDeliveredReceiptOverridesPendingAgeAndMissingTime() {
        assertEquals(ChatDeliveryStatus.READ, chatDeliveryStatus("PENDING", "read-time", null, created))
        assertEquals(ChatDeliveryStatus.DELIVERED, chatDeliveryStatus("SENT", null, null, created))
        assertEquals(ChatDeliveryStatus.DELIVERED, chatDeliveryStatus("DELIVERED", null, "not-time", created))
    }

    @Test fun rfc3339NanosecondsAndOffsetsUseTheSameAgeWindow() {
        // 2026-10-14 03:00:00 UTC == 11:00:00 +08:00.
        val now = 1_791_946_800_000L
        assertEquals(ChatDeliveryStatus.SENDING, chatDeliveryStatus("PENDING", null, "2026-10-14T03:00:00.123456789Z", now + 1_000))
        assertEquals(ChatDeliveryStatus.SENDING, chatDeliveryStatus("PENDING", null, "2026-10-14T11:00:00+08:00", now + 119_999))
        assertEquals(ChatDeliveryStatus.UNCONFIRMED, chatDeliveryStatus("PENDING", null, "2026-10-14T03:00:00Z", now + 120_000))
    }
}
