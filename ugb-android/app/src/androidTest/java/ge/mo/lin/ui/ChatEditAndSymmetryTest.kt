package ge.mo.lin.ui

import android.graphics.Bitmap
import android.graphics.Canvas
import android.graphics.Color
import android.view.LayoutInflater
import android.view.View
import android.widget.TextView
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import ge.mo.lin.R
import ge.mo.lin.common.network.ChatMessage
import ge.mo.lin.common.ui.OutgoingBubbleDrawable
import ge.mo.lin.common.ui.OutgoingMessageLayout
import ge.mo.lin.feature.mine.ChatTextEditPolicy
import org.junit.Assert.*
import org.junit.Test
import org.junit.runner.RunWith

@RunWith(AndroidJUnit4::class)
class ChatEditAndSymmetryTest {
    @Test fun editOnlyOwnConfirmedPlainText() {
        val message = ChatMessage(id = "24", senderId = "10", type = "TEXT", content = "hello", deliveryStatus = "SENT")
        assertTrue(ChatTextEditPolicy.canEdit(message, "10"))
        assertFalse(ChatTextEditPolicy.canEdit(message, "20"))
        assertFalse(ChatTextEditPolicy.canEdit(message.copy(id = "local:one"), "10"))
        for (type in listOf("IMAGE", "AUDIO", "VIDEO", "FLASH_IMAGE", "GIFT"))
            assertFalse(ChatTextEditPolicy.canEdit(message.copy(type = type), "10"))
        for (status in listOf("PENDING", "LOCAL_SENDING", "LOCAL_FAILED"))
            assertFalse(ChatTextEditPolicy.canEdit(message.copy(deliveryStatus = status), "10"))
        assertFalse(ChatTextEditPolicy.canEdit(message.copy(content = "ugb_gomoku:123"), "10"))
    }

    @Test fun peerAndOwnSurfacesMeasureEquallyAndMirrorTheirOutline() {
        InstrumentationRegistry.getInstrumentation().runOnMainSync {
            val context = InstrumentationRegistry.getInstrumentation().targetContext
            val inflater = LayoutInflater.from(context)
            val mine = inflater.inflate(R.layout.item_chat_message_mine, null)
            val peer = inflater.inflate(R.layout.item_chat_message_peer, null)
            val d = context.resources.displayMetrics.density
            for (width in listOf(320,390)) for (size in listOf(14f, 16f, 22f)) for (text in listOf("Hi", "相同文字与 emoji 🤩", "Long message wraps onto several lines. ".repeat(8))) {
                val surfaces = listOf(mine,peer).map { row ->
                    row.findViewById<TextView>(R.id.messageText).apply { this.text = text; textSize = size }
                    row.measure(View.MeasureSpec.makeMeasureSpec((width*d).toInt(),View.MeasureSpec.EXACTLY),View.MeasureSpec.makeMeasureSpec(0,View.MeasureSpec.UNSPECIFIED))
                    row.findViewById<OutgoingMessageLayout>(R.id.outgoingBubble)
                }
                assertEquals(surfaces[0].measuredWidth, surfaces[1].measuredWidth)
                assertEquals(surfaces[0].measuredHeight, surfaces[1].measuredHeight)
            }
            val bitmaps = listOf(false,true).map { incoming ->
                Bitmap.createBitmap(240,120,Bitmap.Config.ARGB_8888).also {
                    OutgoingBubbleDrawable(context,incoming).apply { setBounds(0,0,240,120);draw(Canvas(it)) }
                }
            }
            assertEquals(Color.WHITE,bitmaps[1].getPixel(120,60))
            var visible = 0
            var coverageDifference = 0
            var alphaDifference = 0L
            for (y in 0 until 120) for (x in 0 until 240) {
                val a = Color.alpha(bitmaps[0].getPixel(x,y))
                val b = Color.alpha(bitmaps[1].getPixel(239-x,y))
                // Reversing a path changes Skia's subpixel edge quantization, not its geometry.
                // Compare full coverage masks and total alpha error rather than each AA sample.
                if ((a >= 128) != (b >= 128)) coverageDifference++
                alphaDifference += kotlin.math.abs(a-b)
                if (b>0) visible++
            }
            assertTrue("mirror coverage differs by $coverageDifference pixels", coverageDifference<=12)
            assertTrue("mirror alpha total error $alphaDifference", alphaDifference<=14400)
            assertTrue(visible>20000)
            bitmaps.forEach { it.recycle() }
        }
    }
}
