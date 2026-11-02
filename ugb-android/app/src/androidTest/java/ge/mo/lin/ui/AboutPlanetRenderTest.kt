package ge.mo.lin.ui

import android.graphics.Bitmap
import android.graphics.Canvas
import android.view.LayoutInflater
import android.view.View
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import ge.mo.lin.R
import ge.mo.lin.feature.mine.AboutPlanetAssets
import ge.mo.lin.feature.mine.AboutUniverseView
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import java.io.File

@RunWith(AndroidJUnit4::class)
class AboutPlanetRenderTest {
    @Test fun renderPlanetAndAboutLayout() {
        val context = InstrumentationRegistry.getInstrumentation().targetContext
        assertTrue("planet assets must bake", AboutPlanetAssets.ensureReady())
        val planet = AboutUniverseView(context)
        planet.measure(
            View.MeasureSpec.makeMeasureSpec(720, View.MeasureSpec.EXACTLY),
            View.MeasureSpec.makeMeasureSpec(680, View.MeasureSpec.EXACTLY),
        )
        planet.layout(0, 0, 720, 680)
        val planetBmp = Bitmap.createBitmap(720, 680, Bitmap.Config.ARGB_8888)
        planet.draw(Canvas(planetBmp))
        var bright = 0
        for (y in 120 until 560) for (x in 80 until 640) {
            val c = planetBmp.getPixel(x, y)
            if (android.graphics.Color.blue(c) > 90) bright++
        }
        assertTrue("energy orb glow expected, bright=$bright", bright > 2000)

        val root = LayoutInflater.from(context).inflate(R.layout.activity_about, null, false)
        val titles = listOf(
            R.id.rowLiveProtocol to R.string.settings_live_protocol,
            R.id.rowUserProtocol to R.string.settings_user_protocol,
            R.id.rowPrivacyPolicy to R.string.settings_privacy_policy,
            R.id.rowInfoCollection to R.string.settings_info_collection,
            R.id.rowSdkShare to R.string.settings_sdk_share,
        )
        titles.forEach { (rowId, title) ->
            val row = root.findViewById<View>(rowId)
            row.findViewById<android.widget.TextView>(R.id.rowTitle).setText(title)
            row.findViewById<android.widget.ImageView>(R.id.rowIcon).setImageResource(R.drawable.ic_about_doc)
        }
        root.findViewById<android.widget.TextView>(R.id.versionText).text =
            context.getString(R.string.about_version_fmt, "1.0.0")
        root.measure(
            View.MeasureSpec.makeMeasureSpec(720, View.MeasureSpec.EXACTLY),
            View.MeasureSpec.makeMeasureSpec(1280, View.MeasureSpec.EXACTLY),
        )
        root.layout(0, 0, 720, 1280)
        val page = Bitmap.createBitmap(720, 1280, Bitmap.Config.ARGB_8888)
        root.draw(Canvas(page))

        val dir = context.getExternalFilesDir(null) ?: context.cacheDir
        File(dir, "about-planet-only.png").outputStream().use {
            planetBmp.compress(Bitmap.CompressFormat.PNG, 100, it)
        }
        File(dir, "about-page-layout.png").outputStream().use {
            page.compress(Bitmap.CompressFormat.PNG, 100, it)
        }
        planetBmp.recycle()
        page.recycle()
    }
}
