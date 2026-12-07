package ge.mo.lin.common.media

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class YawFramePublisherTest {

    @Test
    fun `front is readable while back is baking`() {
        val publisher = YawFramePublisher<String>()
        publisher.seed(front = "a", back = "b")
        assertEquals("a", publisher.front())
        assertEquals("b", publisher.back())
    }

    @Test
    fun `publish swaps front atomically`() {
        val publisher = YawFramePublisher<String>()
        publisher.seed(front = "a", back = "b")
        publisher.publish()
        assertEquals("b", publisher.front())
        assertEquals("a", publisher.back())
    }

    @Test
    fun `empty publisher exposes no front`() {
        val publisher = YawFramePublisher<String>()
        assertNull(publisher.front())
    }
}
