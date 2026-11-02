package ge.mo.lin.common.security

import org.junit.Assert.assertEquals
import org.junit.Test

class PaymentConfirmationTest {
    @Test fun onlyServerPaidConfirmsEvenWhenCallbackIsCancelledOrMissing() {
        for (code in listOf(0, -1, -2, null)) assertEquals(PaymentConfirmation.CONFIRMED, paymentConfirmation("PAID", code))
    }
    @Test fun successActivityResultCannotForgePaidState() {
        assertEquals(PaymentConfirmation.PENDING, paymentConfirmation("CREATED", 0))
        assertEquals(PaymentConfirmation.PENDING, paymentConfirmation(null, 0))
        assertEquals(PaymentConfirmation.PENDING, paymentConfirmation(null, -2))
        assertEquals(PaymentConfirmation.NOT_CONFIRMED, paymentConfirmation("CLOSED", 0))
        assertEquals(PaymentConfirmation.CANCELLED, paymentConfirmation("CREATED", -2))
        assertEquals(PaymentConfirmation.NOT_CONFIRMED, paymentConfirmation("CREATED", -1))
    }
}
