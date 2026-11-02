package ge.mo.lin.ui

import android.graphics.Bitmap
import android.graphics.Canvas
import android.os.SystemClock
import android.view.View
import android.view.ViewGroup
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import androidx.test.runner.lifecycle.ActivityLifecycleMonitorRegistry
import androidx.test.runner.lifecycle.Stage
import ge.mo.lin.LaunchPortalView
import ge.mo.lin.MainActivity
import org.junit.Assert.*
import org.junit.Test
import org.junit.runner.RunWith
import java.io.File

/** Device-rendered artwork evidence and the touch-blocking overlay's actual dismissal. */
@RunWith(AndroidJUnit4::class)
class LaunchPortalArtworkTest {
    @Test fun artworkAndReadyOverlayReleaseOnce() {
        val instrument = InstrumentationRegistry.getInstrumentation()
        instrument.runOnMainSync {
            for ((w, h) in listOf(390 to 844, 844 to 390)) {
                val view = LaunchPortalView(instrument.targetContext, SystemClock.uptimeMillis() - 2500L)
                view.measure(View.MeasureSpec.makeMeasureSpec(w, View.MeasureSpec.EXACTLY), View.MeasureSpec.makeMeasureSpec(h, View.MeasureSpec.EXACTLY))
                view.layout(0, 0, w, h)
                val bitmap = Bitmap.createBitmap(w, h, Bitmap.Config.ARGB_8888)
                view.draw(Canvas(bitmap))
                if (w == 390) {
                    var purplePixels = 0
                    val shades = HashSet<Int>()
                    for (y in 270 until 355) for (x in 70 until 320) {
                        val c = bitmap.getPixel(x, y)
                        val r = android.graphics.Color.red(c); val g = android.graphics.Color.green(c); val b = android.graphics.Color.blue(c)
                        if (b > g + 25 && r > g + 10 && g in 85..175 && r in 145..195) { purplePixels++; shades.add(c) }
                    }
                    assertTrue("Purple brand lettering must be visible", purplePixels > 1200)
                    assertTrue("Lettering must retain its vertical gradient", shades.size > 25)
                    assertEquals("UGB，听见同频的心跳", view.contentDescription)
                }
                File(instrument.targetContext.cacheDir, "launch-field-$w-$h.png").outputStream().use {
                    bitmap.compress(Bitmap.CompressFormat.PNG, 100, it)
                }
                bitmap.recycle()
            }
        }
        val startedAt = SystemClock.uptimeMillis()
        val launch = instrument.uiAutomation.executeShellCommand("am start -W -n ge.mo.lin/.SplashActivity")
        android.os.ParcelFileDescriptor.AutoCloseInputStream(launch).use { it.readBytes() }
        var main: MainActivity? = null
        val deadline = SystemClock.uptimeMillis() + 12000
        while (main == null && SystemClock.uptimeMillis() < deadline) {
            instrument.runOnMainSync {
                main = ActivityLifecycleMonitorRegistry.getInstance().getActivitiesInStage(Stage.RESUMED)
                    .filterIsInstance<MainActivity>().firstOrNull { it.findViewById<View>(ge.mo.lin.R.id.tabContent)?.isShown == true }
            }
            if (main == null) Thread.sleep(50)
        }
        assertNotNull("Existing session must reach Main without login reset", main)
        var warmTabs = false
        val warmDeadline = SystemClock.uptimeMillis() + 10000L
        while (!warmTabs && SystemClock.uptimeMillis() < warmDeadline) {
            instrument.runOnMainSync {
                warmTabs = (0..3).all { main!!.supportFragmentManager.findFragmentByTag("main-tab-$it")?.view != null }
            }
            if (!warmTabs) Thread.sleep(50)
        }
        assertTrue("All four real feed tabs must be created behind the splash", warmTabs)
        instrument.runOnMainSync {
            val manager = main!!.supportFragmentManager
            assertEquals("Warm-up must preserve the selected tab", manager.primaryNavigationFragment,
                manager.fragments.single { it.isAdded && !it.isHidden && it.id == ge.mo.lin.R.id.tabContent })
            assertTrue("Hidden warm tabs must not resume", manager.fragments.filter { it.isHidden }.all {
                it.lifecycle.currentState <= androidx.lifecycle.Lifecycle.State.STARTED
            })
        }
        fun hasPortal(view: View): Boolean = view is LaunchPortalView ||
            (view is ViewGroup && (0 until view.childCount).any { hasPortal(view.getChildAt(it)) })
        var actualPortalGone = false
        val presentationDeadline = SystemClock.uptimeMillis() + 10000L
        while (!actualPortalGone && SystemClock.uptimeMillis() < presentationDeadline) {
            instrument.runOnMainSync { actualPortalGone = !hasPortal(main!!.window.decorView) }
            if (!actualPortalGone) Thread.sleep(50)
        }
        assertTrue("Bounded real startup must release the live page", actualPortalGone)
        var overlay: LaunchPortalView? = null
        instrument.runOnMainSync {
            overlay = LaunchPortalView(main!!, SystemClock.uptimeMillis(), shareStartupMotion = false)
            main!!.addContentView(overlay, ViewGroup.LayoutParams(-1, -1))
        }
        val animatedOverlay = checkNotNull(overlay)
        val motionDeadline = SystemClock.uptimeMillis() + 3000
        var nativeMotionRunning = false
        while (!nativeMotionRunning && SystemClock.uptimeMillis() < motionDeadline) {
            instrument.runOnMainSync { nativeMotionRunning = animatedOverlay.isNativeArtworkRunning }
            if (!nativeMotionRunning) Thread.sleep(20)
        }
        assertTrue("Hardware-backed vector entrance should be active", nativeMotionRunning)
        instrument.runOnMainSync {
            assertTrue("Brand artwork should keep its 390x160 design bounds", animatedOverlay.nativeArtworkHeight in 1..(animatedOverlay.height / 3))
            assertTrue("Brand artwork should span the design width", animatedOverlay.nativeArtworkWidth >= animatedOverlay.width * .8f)
        }
        val frameBeforeStall = instrument.uiAutomation.takeScreenshot()
        val mainStalled = java.util.concurrent.CountDownLatch(1)
        val stallComplete = java.util.concurrent.CountDownLatch(1)
        instrument.runOnMainSync {
            main!!.window.decorView.post {
                mainStalled.countDown()
                SystemClock.sleep(650)
                stallComplete.countDown()
            }
        }
        assertTrue("The deliberate UI-thread stall should start", mainStalled.await(2, java.util.concurrent.TimeUnit.SECONDS))
        Thread.sleep(220)
        val frameDuringStall = instrument.uiAutomation.takeScreenshot()
        assertEquals("Capture must occur while the UI thread is still stalled", 1L, stallComplete.count)
        var changedArtworkPixels = 0
        val left = (frameBeforeStall.width * .20f).toInt()
        val right = (frameBeforeStall.width * .80f).toInt()
        val top = (frameBeforeStall.height * .30f).toInt()
        val bottom = (frameBeforeStall.height * .52f).toInt()
        for (y in top until bottom) for (x in left until right) {
            if (frameBeforeStall.getPixel(x, y) != frameDuringStall.getPixel(x, y)) changedArtworkPixels++
        }
        frameBeforeStall.recycle()
        frameDuringStall.recycle()
        assertTrue("UGB artwork must advance while Main's UI thread is stalled (changed=$changedArtworkPixels)", changedArtworkPixels > 500)
        assertTrue("The UI stall should finish", stallComplete.await(2, java.util.concurrent.TimeUnit.SECONDS))
        instrument.runOnMainSync { (animatedOverlay.parent as? ViewGroup)?.removeView(animatedOverlay) }
        val presentationMillis = SystemClock.uptimeMillis() - startedAt
        if (android.os.Build.VERSION.SDK_INT < 26 || android.animation.ValueAnimator.areAnimatorsEnabled()) {
            assertTrue("Text entrance and slow dissolve must complete without a static hold", presentationMillis >= 2580L)
        }
        instrument.runOnMainSync {
            val manager = main!!.supportFragmentManager
            val status = org.json.JSONObject().put("presentationMillis", presentationMillis)
            for (index in 0..3) {
                val ready = when (val fragment = manager.findFragmentByTag("main-tab-$index")) {
                    is ge.mo.lin.feature.friend.FriendFragment -> fragment.startupContentReady
                    is ge.mo.lin.feature.trend.TrendFragment -> fragment.startupContentReady
                    is ge.mo.lin.feature.main.VoiceRoomRecommendFragment -> fragment.startupContentReady
                    is ge.mo.lin.feature.message.MessageFragment -> fragment.startupContentReady
                    else -> false
                }
                status.put("tab$index-loadSettled", ready)
            }
            File(instrument.targetContext.cacheDir, "launch-preload-status.json").writeText(status.toString(2))
        }
        lateinit var readyOverlay: LaunchPortalView
        var called = 0
        instrument.runOnMainSync {
            readyOverlay = LaunchPortalView(main!!)
            main!!.addContentView(readyOverlay, ViewGroup.LayoutParams(-1, -1))
            readyOverlay.reveal { called++ }
            readyOverlay.reveal { called++ }
            assertEquals("Readiness callback must run once", 1, called)
        }
        var removed = false
        val removalDeadline = SystemClock.uptimeMillis() + 3000
        while (!removed && SystemClock.uptimeMillis() < removalDeadline) {
            instrument.runOnMainSync { removed = readyOverlay.parent == null }
            if (!removed) Thread.sleep(25)
        }
        assertTrue("A ready page must not be trapped by the splash overlay", removed)
    }
}
