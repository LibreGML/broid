package ge.mo.lin.ui

import android.os.SystemClock
import android.view.View
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import androidx.test.runner.lifecycle.ActivityLifecycleMonitorRegistry
import androidx.test.runner.lifecycle.Stage
import ge.mo.lin.MainActivity
import ge.mo.lin.R
import ge.mo.lin.common.ui.TabContentTransition
import org.junit.Assert.*
import org.junit.Test
import org.junit.runner.RunWith

@RunWith(AndroidJUnit4::class)
class TabSmoothTest {
    private val instrumentation get() = InstrumentationRegistry.getInstrumentation()
    private fun foreground():MainActivity {
        val launch=instrumentation.uiAutomation.executeShellCommand("am start -W -n ge.mo.lin/.SplashActivity")
        android.os.ParcelFileDescriptor.AutoCloseInputStream(launch).use { it.readBytes() }
        var activity:MainActivity?=null
        val deadline=SystemClock.uptimeMillis()+8000
        while(activity==null && SystemClock.uptimeMillis()<deadline) {
            instrumentation.runOnMainSync {
                activity=ActivityLifecycleMonitorRegistry.getInstance().getActivitiesInStage(Stage.RESUMED)
                    .filterIsInstance<MainActivity>().firstOrNull {
                        // RESUMED precedes the real current-user response and shell setup.
                        // Exercise tabs only after the same visible shell a user can tap exists.
                        val content = it.findViewById<View>(R.id.tabContent)
                        content.isShown && content.height > 0 &&
                            it.supportFragmentManager.primaryNavigationFragment != null
                    }
            }
            if(activity==null) Thread.sleep(50)
        }
        assertNotNull(activity)
        return activity!!
    }
    private fun assertSettled(activity:MainActivity, tab:Int) {
        // First layout and real network work can delay the first animation frame.
        // Wait for the actual completion state, never assume a 400 ms wall clock.
        var settled = false
        val deadline = SystemClock.uptimeMillis() + 4000
        while(!settled && SystemClock.uptimeMillis() < deadline) {
            instrumentation.runOnMainSync {
                val target = activity.supportFragmentManager.primaryNavigationFragment
                settled = target?.tag == "main-tab-$tab" && target.view?.alpha == 1f &&
                    activity.supportFragmentManager.fragments.count { it.id == R.id.tabContent && !it.isHidden } == 1
            }
            if(!settled) Thread.sleep(50)
        }
        instrumentation.runOnMainSync {
            val fragments=activity.supportFragmentManager.fragments.filter { it.id==R.id.tabContent }
            assertEquals(fragments.size,fragments.map { it.tag }.distinct().size)
            assertTrue(fragments.size<=5)
            assertEquals(1,fragments.count { !it.isHidden })
            val target=activity.supportFragmentManager.primaryNavigationFragment!!
            assertEquals("main-tab-$tab",target.tag)
            assertTrue(target.requireView().isShown)
            assertEquals(1f,target.requireView().alpha,0f)
            assertEquals(activity.findViewById<View>(R.id.tabContent).height,target.requireView().height)
        }
    }
    @Test fun rapidSwitchesOwnExactlyOneFullHeightPage() {
        val main=foreground()
        instrumentation.runOnMainSync {
            repeat(4) { for(tab in intArrayOf(0,1,3,4,2)) main.selectTab(tab) }
            main.selectTab(3)
        }
        assertSettled(main,3)
    }
    @Test fun interruptedTransitionRestoresOpaquePageAfterResume() {
        val main=foreground()
        instrumentation.runOnMainSync { main.selectTab(0); main.selectTab(3) }
        val home=instrumentation.uiAutomation.executeShellCommand("input keyevent 3")
        android.os.ParcelFileDescriptor.AutoCloseInputStream(home).use { it.readBytes() }
        val resumed=foreground()
        assertSettled(resumed,3)
    }
    @Test fun cancelledFirstFrameRestoresViewAndFinishesOnce() {
        instrumentation.runOnMainSync {
            val view=View(instrumentation.targetContext)
            val transition=TabContentTransition()
            var finishes=0
            transition.enter(view) { finishes++ }
            transition.settle(); transition.settle()
            assertEquals(1f,view.alpha,0f)
            assertEquals(0f,view.translationY,0f)
            assertEquals(1,finishes)
        }
    }
}
