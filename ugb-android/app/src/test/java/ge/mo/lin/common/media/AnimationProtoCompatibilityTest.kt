package ge.mo.lin.common.media

import com.opensource.svgaplayer.proto.MovieEntity
import com.opensource.svgaplayer.proto.ShapeEntity
import com.squareup.wire.ProtoAdapter
import java.io.File
import java.util.zip.InflaterInputStream
import org.junit.Assert.*
import org.junit.Test

class AnimationProtoCompatibilityTest {
    @Test fun existingGiftAnimationRetainsItsContentWithCurrentWire() {
        val fixture = File("src/main/assets/gift_enter_combo_update_bg.svga")
        val bytes = InflaterInputStream(fixture.inputStream()).use { it.readBytes() }
        val animation = MovieEntity.ADAPTER.decode(bytes)
        assertTrue(animation.images.isNotEmpty())
        assertTrue(animation.sprites.any { it.frames.isNotEmpty() })
        assertEquals(animation, MovieEntity.ADAPTER.decode(MovieEntity.ADAPTER.encode(animation)))
        assertEquals(animation, animation.newBuilder().build())
        val redacted = MovieEntity.ADAPTER.redact(animation)
        assertEquals(redacted, MovieEntity.ADAPTER.decode(MovieEntity.ADAPTER.encode(redacted)))
    }

    @Test fun generatedShapeEnumAdaptersRetainTheirBinaryContract() {
        val types = listOf(
            ShapeEntity.ShapeType::class.java,
            ShapeEntity.ShapeStyle.LineCap::class.java,
            ShapeEntity.ShapeStyle.LineJoin::class.java,
        )
        var checked = 0
        types.forEach { type ->
            @Suppress("UNCHECKED_CAST")
            val adapter = type.getField("ADAPTER").get(null) as ProtoAdapter<Any>
            type.enumConstants.forEach { value ->
                assertEquals(value, adapter.decode(adapter.encode(value)))
                checked++
            }
        }
        assertEquals(10, checked)
    }
}
