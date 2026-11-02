package ge.mo.lin.ui

import android.app.Activity
import android.graphics.Bitmap
import android.graphics.Canvas
import android.os.SystemClock
import android.view.View
import android.view.ViewGroup
import android.widget.TextView
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import androidx.test.runner.lifecycle.ActivityLifecycleMonitorRegistry
import androidx.test.runner.lifecycle.Stage
import ge.mo.lin.BuildConfig
import ge.mo.lin.MainActivity
import ge.mo.lin.R
import ge.mo.lin.feature.mine.AboutActivity
import ge.mo.lin.feature.mine.AboutUniverseView
import ge.mo.lin.feature.mine.SettingsActivity
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertSame
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import java.io.File

@RunWith(AndroidJUnit4::class)
class AboutUniverseTest {
    private val instrument = InstrumentationRegistry.getInstrumentation()
    private inline fun <reified T : Activity> foreground(): T {
        var activity: T? = null
        val deadline = SystemClock.uptimeMillis() + 12000
        while (activity == null && SystemClock.uptimeMillis() < deadline) {
            instrument.runOnMainSync {
                activity = ActivityLifecycleMonitorRegistry.getInstance().getActivitiesInStage(Stage.RESUMED)
                    .filterIsInstance<T>().firstOrNull { it.window.decorView.width > 0 }
            }
            if (activity == null) Thread.sleep(40)
        }
        assertNotNull("Expected foreground activity", activity)
        return activity!!
    }
    private fun descendants(view: View): List<View> = listOf(view) +
        if (view is ViewGroup) (0 until view.childCount).flatMap { descendants(view.getChildAt(it)) } else emptyList()

    @Test fun settingsProtocolsMovedAndAboutPlanetGlass() {
        val shell = instrument.uiAutomation.executeShellCommand("am start -W -n ge.mo.lin/.SplashActivity")
        android.os.ParcelFileDescriptor.AutoCloseInputStream(shell).use { it.readBytes() }
        val main = foreground<MainActivity>()
        instrument.runOnMainSync { main.startActivity(android.content.Intent(main, SettingsActivity::class.java)) }
        val settings = foreground<SettingsActivity>()
        instrument.runOnMainSync {
            val views = descendants(settings.findViewById(android.R.id.content))
            val labels = views.filterIsInstance<TextView>().map { it.text.toString() }
            assertFalse(labels.any { it == "选择语言" || it.contains("鼓励好评") })
            assertFalse(labels.contains("用户协议"))
            assertFalse(labels.contains("个人信息保护政策"))
            assertFalse(labels.contains("主播入驻协议"))
            assertFalse(labels.contains("常见问题"))
            val logout = settings.findViewById<View>(R.id.rowLogout)
            assertNotNull(logout)
            settings.findViewById<View>(R.id.rowAbout).performClick()
        }
        val about = foreground<AboutActivity>()
        instrument.runOnMainSync {
            val views = descendants(about.findViewById(android.R.id.content))
            val labels = views.filterIsInstance<TextView>().map { it.text.toString() }
            assertTrue(labels.contains("主播入驻协议"))
            assertTrue(labels.contains("用户协议"))
            assertTrue(labels.contains("个人信息保护政策"))
            assertTrue(labels.contains("个人信息收集"))
            assertTrue(labels.contains("第三方信息共享清单"))
            assertFalse(labels.contains("检查更新"))
            assertTrue(about.findViewById<TextView>(R.id.versionText).text.contains(BuildConfig.VERSION_NAME))
            assertNotNull(about.findViewById(R.id.aboutGlassCard))
            assertNotNull(about.findViewById(R.id.aboutUniverse))
            val decor = about.window.decorView
            val pageBmp = Bitmap.createBitmap(decor.width.coerceAtLeast(1), decor.height.coerceAtLeast(1), Bitmap.Config.ARGB_8888)
            decor.draw(Canvas(pageBmp))
            File(about.getExternalFilesDir(null) ?: about.cacheDir, "about-live-page.png").outputStream().use {
                pageBmp.compress(Bitmap.CompressFormat.PNG, 100, it)
            }
            pageBmp.recycle()
            assertTrue("planet assets must bake", ge.mo.lin.feature.mine.AboutPlanetAssets.ensureReady())
            val artwork = AboutUniverseView(about)
            artwork.measure(
                View.MeasureSpec.makeMeasureSpec(390, View.MeasureSpec.EXACTLY),
                View.MeasureSpec.makeMeasureSpec(340, View.MeasureSpec.EXACTLY),
            )
            artwork.layout(0, 0, 390, 340)
            val bitmap = Bitmap.createBitmap(390, 340, Bitmap.Config.ARGB_8888)
            artwork.draw(Canvas(bitmap))
            var bright = 0
            for (y in 80 until 280) for (x in 40 until 350) {
                val c = bitmap.getPixel(x, y)
                if (android.graphics.Color.blue(c) > 140 && android.graphics.Color.green(c) > 80) bright++
            }
            assertTrue("Planet / rings must emit cyan-blue light", bright > 1200)
            File(about.cacheDir, "about-universe-preview.png").outputStream().use {
                bitmap.compress(Bitmap.CompressFormat.PNG, 100, it)
            }
            bitmap.recycle()
        }
    }
}
