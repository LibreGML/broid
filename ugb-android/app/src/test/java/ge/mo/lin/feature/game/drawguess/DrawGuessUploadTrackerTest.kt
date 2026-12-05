package ge.mo.lin.feature.game.drawguess

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class DrawGuessUploadTrackerTest {

    @Test
    fun `queue empty is not enough while last stroke uploads`() {
        val tracker = DrawGuessUploadTracker()
        tracker.onEnqueued()
        assertFalse(tracker.idle)
        assertEquals(1, tracker.pending)
        tracker.onCompleted()
        assertTrue(tracker.idle)
    }

    @Test
    fun `extra completion never goes negative`() {
        val tracker = DrawGuessUploadTracker()
        tracker.onCompleted()
        assertTrue(tracker.idle)
        assertEquals(0, tracker.pending)
    }

    @Test
    fun `reset drops stale progress`() {
        val tracker = DrawGuessUploadTracker()
        tracker.onEnqueued()
        tracker.onEnqueued()
        tracker.onCompleted()
        assertFalse(tracker.idle)
        tracker.reset()
        assertTrue(tracker.idle)
        assertEquals(0, tracker.pending)
    }
}
