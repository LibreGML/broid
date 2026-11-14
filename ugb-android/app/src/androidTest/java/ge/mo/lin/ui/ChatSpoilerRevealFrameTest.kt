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

/**
 * 发送遮罩 → 连拍揭开过程。
 * 请先执行：adb shell setprop debug.ugb.spoiler_reveal_ms 3600
 */
@RunWith(AndroidJUnit4::class)
class ChatSpoilerRevealFrameTest {

    @Test
    fun captureRevealFrames() {
        val instrumentation = InstrumentationRegistry.getInstrumentation()
        val context = instrumentation.targetContext
        val device = UiDevice.getInstance(instrumentation)
        device.wakeUp()
        val launch = context.packageManager.getLaunchIntentForPackage("ge.mo.lin")
            ?: error("missing app")
        launch.addFlags(Intent.FLAG_ACTIVITY_CLEAR_TOP or Intent.FLAG_ACTIVITY_NEW_TASK)
        context.startActivity(launch)
        assertTrue(device.wait(Until.hasObject(By.pkg("ge.mo.lin").depth(0)), 8_000))
        Thread.sleep(1_200)

        (device.wait(Until.findObject(By.desc("消息")), 5_000) ?: device.findObject(By.text("消息")))!!.click()
        Thread.sleep(900)
        device.wait(Until.findObject(By.text("王莹轩")), 5_000)!!.click()
        assertTrue(device.wait(Until.hasObject(By.res("ge.mo.lin:id/messageInput")), 8_000))
        Thread.sleep(500)

        val input = device.findObject(By.res("ge.mo.lin:id/messageInput"))!!
        input.click()
        input.setText("行高对照：你好世界 ||遮罩动画测试ABCDEF|| 结尾正常字")
        Thread.sleep(400)
        device.findObject(By.res("ge.mo.lin:id/sendButton"))!!.click()
        Thread.sleep(1_600)

        val dir = File("/sdcard/Pictures/ugb-evidence").apply { mkdirs() }
        assertTrue(device.takeScreenshot(File(dir, "reveal-frame-00-before.png")))

        val nodes = device.findObjects(By.res("ge.mo.lin:id/messageText"))
        assertTrue("no messageText", nodes.isNotEmpty())
        val target = nodes.last()
        val r = target.visibleBounds
        val tapX = r.left + r.width() * 2 / 5
        val tapY = r.top + r.height() * 3 / 4
        device.click(tapX, tapY)

        // 配合 setprop 3600ms：约每 600ms 一帧，应能看到左→右推进
        for (i in 1..5) {
            Thread.sleep(600)
            assertTrue(device.takeScreenshot(File(dir, "reveal-frame-${i.toString().padStart(2, '0')}.png")))
        }
        Thread.sleep(1200)
        assertTrue(device.takeScreenshot(File(dir, "reveal-frame-99-after.png")))
    }
}
