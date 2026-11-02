package ge.mo.lin.common.network

import kotlinx.coroutines.flow.first
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.withTimeout
import org.junit.Assert.*
import org.junit.Test

class SessionEventsTest {
    private fun SessionExpiry.redirects(store: RecordTokenStore): Boolean {
        val snapshot = store.snapshot()
        return shouldRedirect(snapshot, snapshot.accessToken.isNotBlank() && snapshot.refreshToken.isNotBlank())
    }

    @Test fun expiredEventReplayedAfterSameAccountLoginCannotRedirectToLogin() = runBlocking {
        val store = RecordTokenStore()
        store.clear()
        val clearedGeneration = store.snapshot().generation
        SessionEvents.notifyExpired(clearedGeneration)
        store.loginAgain()
        val replay = withTimeout(1_000) { SessionEvents.expired.first() }
        assertEquals(clearedGeneration, replay.clearedGeneration)
        assertFalse(replay.redirects(store))
        assertEquals("a-fresh", store.accessToken)
    }

    @Test fun delayedExpiryNotificationAfterAccountSwitchKeepsTheExactClearedGeneration() = runBlocking {
        val store = RecordTokenStore()
        store.clear()
        val clearedGeneration = store.snapshot().generation
        store.switchAccount()
        // This is the old authenticator's delayed notification, not the new account's generation.
        SessionEvents.notifyExpired(clearedGeneration)
        val replay = withTimeout(1_000) { SessionEvents.expired.first() }
        assertFalse(replay.redirects(store))
        assertEquals("a-b", store.accessToken)
        store.clear()
        assertFalse(replay.redirects(store)) // It must not apply to a later logout either.
    }

    @Test fun onlyTheCurrentEmptyTombstoneHandlesExpiryReplay() = runBlocking {
        val store = RecordTokenStore()
        store.clear()
        SessionEvents.notifyExpired(store.snapshot().generation)
        val replay = withTimeout(1_000) { SessionEvents.expired.first() }
        assertTrue(replay.redirects(store))
        assertFalse(replay.shouldRedirect(store.snapshot(), hasSession = true))
    }
}
