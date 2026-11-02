package ge.mo.lin.ui

import android.view.LayoutInflater
import android.view.View
import android.widget.ImageView
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import ge.mo.lin.R
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith

@RunWith(AndroidJUnit4::class)
class MineTrendCardLayoutTest {
    @Test
    fun mineTrendCardUsesFitCenterMediaWells() {
        InstrumentationRegistry.getInstrumentation().runOnMainSync {
            val context = InstrumentationRegistry.getInstrumentation().targetContext
            val density = context.resources.displayMetrics.density
            val card = LayoutInflater.from(context).inflate(R.layout.item_mine_trend_card, null)
            val hero = card.findViewById<ImageView>(R.id.trendHero)
            val wide = card.findViewById<ImageView>(R.id.trendHeroWide)
            val thumb = card.findViewById<ImageView>(R.id.trendThumb1)
            assertEquals(ImageView.ScaleType.FIT_CENTER, hero.scaleType)
            assertEquals(ImageView.ScaleType.FIT_CENTER, wide.scaleType)
            assertEquals(ImageView.ScaleType.FIT_CENTER, thumb.scaleType)
            val well = card.findViewById<View>(R.id.trendHeroWell)
            assertEquals((158 * density).toInt(), well.layoutParams.width)
            assertEquals((210 * density).toInt(), well.layoutParams.height)
            assertTrue(card.findViewById<View>(R.id.trendHeroRow) != null)
            assertTrue(card.findViewById<View>(R.id.trendHeroWideFrame) != null)
        }
    }
}
