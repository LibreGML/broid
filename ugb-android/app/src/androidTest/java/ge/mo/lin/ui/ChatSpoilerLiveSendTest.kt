package ge.mo.lin.ui

import android.content.Intent
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import androidx.test.uiautomator.By
import androidx.test.uiautomator.UiDevice
import androidx.test.uiautomator.Until
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import java.io.File

@RunWith(AndroidJUnit4::class)
class ChatSpoilerLiveSendTest {

    @Test
    fun sendSpoilerOnLiveChat() {
        val instrumentation = InstrumentationRegistry.getInstrumentation()
        val context = instrumentation.targetContext
        val device = UiDevice.getInstance(instrumentation)
        device.wakeUp()
        val launch = context.packageManager.getLaunchIntentForPackage("ge.mo.lin")
            ?: error("ge.mo.lin missing")
        launch.addFlags(Intent.FLAG_ACTIVITY_CLEAR_TOP or Intent.FLAG_ACTIVITY_NEW_TASK)
        context.startActivity(launch)
        assertTrue(device.wait(Until.hasObject(By.pkg("ge.mo.lin").depth(0)), 8_000))
        Thread.sleep(1_200)

        val msgTab = device.wait(Until.findObject(By.desc("消息")), 5_000)
            ?: device.findObject(By.text("消息"))
        assertTrue(msgTab != null)
        msgTab!!.click()
        Thread.sleep(900)

        val peer = device.wait(Until.findObject(By.text("王莹轩")), 5_000)
        assertTrue(peer != null)
        peer!!.click()
        assertTrue(device.wait(Until.hasObject(By.res("ge.mo.lin:id/messageInput")), 8_000))
        Thread.sleep(500)

        val md = "今晚的惊喜是 ||草莓蛋糕||，别提前看～"
        val input = device.findObject(By.res("ge.mo.lin:id/messageInput"))!!
        input.click()
        input.setText(md)
        Thread.sleep(400)
        device.findObject(By.res("ge.mo.lin:id/sendButton"))!!.click()
        Thread.sleep(1_500)

        val shotDir = File("/sdcard/Pictures/ugb-evidence").apply { mkdirs() }
        assertTrue(device.takeScreenshot(File(shotDir, "live-spoiler-hidden.png")))
    }
}
