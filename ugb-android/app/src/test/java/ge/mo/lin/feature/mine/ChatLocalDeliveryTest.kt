package ge.mo.lin.feature.mine

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class ChatLocalDeliveryTest {

    @Test
    fun `failed image send becomes retryable`() {
        assertEquals(ChatLocalDelivery.FAILED, ChatLocalDelivery.failedForRetry(ChatLocalDelivery.SENDING))
        assertTrue(ChatLocalDelivery.isRetryable(ChatLocalDelivery.FAILED))
    }

    @Test
    fun `confirmed message is never reverted`() {
        assertEquals(ChatLocalDelivery.SENT, ChatLocalDelivery.failedForRetry(ChatLocalDelivery.SENT))
        assertEquals(ChatLocalDelivery.DELIVERED, ChatLocalDelivery.failedForRetry(ChatLocalDelivery.DELIVERED))
        assertFalse(ChatLocalDelivery.isRetryable(ChatLocalDelivery.SENT))
        assertEquals("", ChatLocalDelivery.failedForRetry(null))
    }
}
