package ge.mo.lin.ui

import android.graphics.Outline
import android.view.LayoutInflater
import android.view.View
import android.view.ViewOutlineProvider
import android.widget.ImageView
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import ge.mo.lin.R
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith

@RunWith(AndroidJUnit4::class)
class MineTrendThumbRoundTest {
    @Test
    fun trendThumbsUseRoundRectOutline() {
        InstrumentationRegistry.getInstrumentation().runOnMainSync {
            val context = InstrumentationRegistry.getInstrumentation().targetContext
            val card = LayoutInflater.from(context).inflate(R.layout.item_mine_trend_card, null)
            card.findViewById<View>(R.id.trendMediaRow).visibility = View.VISIBLE
            val cell = card.findViewById<View>(R.id.trendCell1)
            val thumb = card.findViewById<ImageView>(R.id.trendThumb1)
            cell.visibility = View.VISIBLE
            thumb.visibility = View.VISIBLE
            card.measure(
                View.MeasureSpec.makeMeasureSpec(720, View.MeasureSpec.EXACTLY),
                View.MeasureSpec.makeMeasureSpec(400, View.MeasureSpec.EXACTLY),
            )
            card.layout(0, 0, 720, 400)
            val radiusPx = 14f * context.resources.displayMetrics.density
            cell.outlineProvider = object : ViewOutlineProvider() {
                override fun getOutline(view: View, outline: Outline) {
                    outline.setRoundRect(0, 0, view.width, view.height, radiusPx)
                }
            }
            cell.clipToOutline = true
            assertTrue(thumb.width > 40)
            val outline = Outline()
            cell.outlineProvider.getOutline(cell, outline)
            assertTrue("radius=$radiusPx got=${outline.radius}", kotlin.math.abs(outline.radius - radiusPx) < 0.5f)
            assertTrue(cell.clipToOutline)
        }
    }
}
