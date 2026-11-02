package ge.mo.lin.feature.trend

import org.junit.Assert.assertEquals
import org.junit.Test

class UploadSelectionOrderTest {
    @Test fun reverseCompletionStillPublishesTheVisibleSelectionOrder() {
        assertEquals(listOf("first", "second", "third"), stableUploadOrder(
            listOf("third", "second", "first"), linkedSetOf("first", "second", "third")) { it })
    }
    @Test fun failedMiddleRetryRetainsItsPositionAcrossStateRestoration() {
        val saved = arrayListOf("first", "failed", "third")
        val restored = linkedSetOf<String>().apply { addAll(saved); add("failed") }
        assertEquals(listOf("first", "failed", "third"), stableUploadOrder(
            listOf("third", "first", "failed"), restored) { it })
    }
    @Test fun removalAndNewSelectionDoNotMoveRemainingItems() {
        val order = linkedSetOf("first", "second", "third").apply { remove("second"); add("fourth") }
        assertEquals(listOf("first", "third", "fourth"), stableUploadOrder(
            listOf("fourth", "third", "first"), order) { it })
    }
    @Test fun legacyUnknownSourcesStayStableAndSingleVideoIsUnchanged() {
        assertEquals(listOf("old-a", "old-b"), stableUploadOrder(listOf("old-a", "old-b"), emptyList()) { it })
        assertEquals(listOf("video"), stableUploadOrder(listOf("video"), listOf("video")) { it })
    }
}
