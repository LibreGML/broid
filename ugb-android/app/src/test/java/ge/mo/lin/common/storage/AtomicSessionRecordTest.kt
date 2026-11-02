package ge.mo.lin.common.storage

import ge.mo.lin.common.network.TokenPair
import kotlinx.serialization.encodeToString
import kotlinx.serialization.json.Json
import org.junit.Assert.*
import org.junit.Test
import java.util.concurrent.Executors
import java.util.concurrent.TimeUnit

class AtomicSessionRecordTest {
    @Test fun sharedStoresNeverObserveMixedTokenPairsAndLogoutPreventsOldCommit() {
        val json = Json
        var encoded = json.encodeToString(SessionRecord("a0", "r0", generation = 1))
        val lock = Any()
        fun store() = AtomicSessionRecord(lock, { json.decodeFromString<SessionRecord>(encoded) }, { encoded = json.encodeToString(it) })
        val writer = store()
        val reader = store()
        val pool = Executors.newFixedThreadPool(2)
        try {
            val writes = pool.submit {
                for (i in 1..500) assertTrue(writer.replace(writer.get().snapshot(), TokenPair("a$i", "r$i")))
            }
            val reads = pool.submit {
                repeat(1_000) {
                    val snapshot = reader.get().snapshot()
                    assertEquals(snapshot.accessToken.drop(1), snapshot.refreshToken.drop(1))
                }
            }
            writes.get(5, TimeUnit.SECONDS)
            reads.get(5, TimeUnit.SECONDS)
            val pending = writer.get().snapshot()
            reader.clear()
            assertFalse(writer.replace(pending, TokenPair("late", "late")))
            assertEquals("", reader.get().accessToken)
            assertEquals(pending.generation + 1, reader.get().generation)
        } finally { pool.shutdownNow() }
    }

    @Test fun requestIdSurvivesSerializedReloadAndClearsAfterSuccessfulRotation() {
        var encoded = Json.encodeToString(SessionRecord("a", "r", generation = 2))
        fun store() = AtomicSessionRecord(this, { Json.decodeFromString<SessionRecord>(encoded) }, { encoded = Json.encodeToString(it) })
        val first = store()
        val before = first.get().snapshot()
        assertEquals("nonce-1", first.requestId(before, 1_000) { "nonce-1" })
        val reloaded = store()
        assertEquals("nonce-1", reloaded.requestId(before, 60_999) { "wrong" })
        assertEquals("nonce-2", reloaded.requestId(before, 61_000) { "nonce-2" })
        assertTrue(reloaded.replace(before, TokenPair("new-a", "new-r")))
        assertEquals("", reloaded.get().refreshRequestId)
        assertNull(reloaded.requestId(before, 62_000) { "stale" })
    }
}
