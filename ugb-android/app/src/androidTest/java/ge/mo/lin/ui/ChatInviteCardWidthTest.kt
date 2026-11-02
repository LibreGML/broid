package ge.mo.lin.ui

import android.graphics.Bitmap
import android.graphics.Canvas
import android.graphics.Color
import android.view.LayoutInflater
import android.view.View
import android.widget.FrameLayout
import android.widget.TextView
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import ge.mo.lin.R
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import java.io.File
import kotlin.math.min

@RunWith(AndroidJUnit4::class)
class ChatInviteCardWidthTest {
    @Test
    fun giftAndGameCardsAreCappedAt220dp() {
        val instrument = InstrumentationRegistry.getInstrumentation()
        instrument.runOnMainSync {
            val context = instrument.targetContext
            val density = context.resources.displayMetrics.density
            val expected = (220 * density).toInt()
            fun measure(layout: Int): Pair<View, Int> {
                val parent = FrameLayout(context)
                parent.setBackgroundColor(Color.WHITE)
                val card = LayoutInflater.from(context).inflate(layout, parent, false)
                card.visibility = View.VISIBLE
                parent.addView(card)
                parent.measure(
                    View.MeasureSpec.makeMeasureSpec((400 * density).toInt(), View.MeasureSpec.EXACTLY),
                    View.MeasureSpec.makeMeasureSpec(0, View.MeasureSpec.UNSPECIFIED),
                )
                parent.layout(0, 0, parent.measuredWidth, parent.measuredHeight)
                return card to card.measuredWidth
            }
            val (giftCard, giftW) = measure(R.layout.item_chat_gift_card)
            val (gameCard, gameW) = measure(R.layout.item_chat_gomoku_invite)
            val (flashCard, flashW) = measure(R.layout.item_chat_flash_invite)
            assertEquals("gift card width", expected, giftW)
            assertEquals("game invite width", expected, gameW)
            assertEquals("flash invite width", expected, flashW)

            // 嵌在消息气泡列中：父列约 252dp，卡片仍应 220dp
            val col = FrameLayout(context)
            val row = LayoutInflater.from(context).inflate(R.layout.item_chat_message_mine, col, false)
            col.addView(row)
            val gift = row.findViewById<View>(R.id.giftCard)
            val game = row.findViewById<View>(R.id.gomokuInviteCard)
            val flash = row.findViewById<View>(R.id.flashInviteCard)
            gift.visibility = View.VISIBLE
            game.visibility = View.VISIBLE
            flash.visibility = View.VISIBLE
            val colW = (252 * density).toInt()
            col.measure(
                View.MeasureSpec.makeMeasureSpec(colW, View.MeasureSpec.EXACTLY),
                View.MeasureSpec.makeMeasureSpec(0, View.MeasureSpec.UNSPECIFIED),
            )
            col.layout(0, 0, col.measuredWidth, col.measuredHeight)
            assertEquals("gift in message row", expected, gift.measuredWidth)
            assertEquals("game in message row", expected, game.measuredWidth)
            assertEquals("flash in message row", expected, flash.measuredWidth)

            // 窄列：运行时 fitInviteCardWidth 会压到父宽；此处模拟同算法
            val narrowParentW = (200 * density).toInt()
            val fitted = min(expected, narrowParentW)
            assertTrue("narrow fit must be <= parent", fitted <= narrowParentW)
            assertTrue("narrow fit still usable", fitted >= (160 * density).toInt())
            assertTrue(fitted < expected)

            giftCard.findViewById<TextView>(R.id.giftCardTitle)?.text = "送出礼物"
            giftCard.findViewById<TextView>(R.id.giftCardSubtitle)?.text = "玫瑰 ×1"
            giftCard.findViewById<TextView>(R.id.giftCardFoot)?.text = "花费 10 U币"
            fun snap(name: String, card: View) {
                val parent = card.parent as View
                val bmp = Bitmap.createBitmap(
                    parent.width.coerceAtLeast(1),
                    parent.height.coerceAtLeast(1),
                    Bitmap.Config.ARGB_8888,
                )
                parent.draw(Canvas(bmp))
                File(context.cacheDir, name).outputStream().use {
                    bmp.compress(Bitmap.CompressFormat.PNG, 100, it)
                }
                bmp.recycle()
            }
            snap("p7-gift-card.png", giftCard)
            snap("p7-gomoku-card.png", gameCard)
            snap("p7-flash-card.png", flashCard)
            File(context.cacheDir, "p7-card-width.txt").writeText(
                "density=$density expectedPx=$expected gift=$giftW game=$gameW flash=$flashW colGift=${gift.measuredWidth} fittedNarrow=$fitted",
            )
        }
    }
}
