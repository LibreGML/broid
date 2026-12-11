package ge.mo.lin.common.presence

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class PresenceSubscriptionTest {
    @Test fun initialSnapshotDistinguishesOfflineFromUnknown() {
        val subscription = PresenceSubscription()
        val watch = subscription.watch(setOf("71", "72"), self = "4")
        assertTrue(subscription.statuses.isEmpty())
        assertFalse(subscription.apply(PresenceUpdate(watch.revision, false, mapOf("71" to false))))
        assertTrue(subscription.apply(PresenceUpdate(watch.revision, true, mapOf("4" to true, "71" to false))))
        assertEquals(true, subscription.statuses["4"])
        assertEquals(false, subscription.statuses["71"])
        assertNull(subscription.statuses["72"])
    }

    @Test fun previousWatchCannotOverrideNewSnapshot() {
        val subscription = PresenceSubscription()
        val first = subscription.watch(setOf("71", "72"), self = "4")
        subscription.apply(PresenceUpdate(first.revision, true, mapOf("71" to true, "72" to true, "4" to true)))
        val second = subscription.watch(setOf("72", "73"), self = "4")
        assertNull(subscription.statuses["71"])
        assertFalse(subscription.apply(PresenceUpdate(first.revision, true, mapOf("72" to false))))
        assertEquals(true, subscription.statuses["72"])
        assertNull(subscription.statuses["73"])
        assertTrue(subscription.apply(PresenceUpdate(second.revision, true, mapOf("72" to false, "73" to false, "4" to true))))
        assertTrue(subscription.apply(PresenceUpdate(second.revision, false, mapOf("73" to true))))
        assertEquals(mapOf("72" to false, "73" to true, "4" to true), subscription.statuses)
    }
}
