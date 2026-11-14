package ge.mo.lin.ui

import android.app.Activity
import android.content.Intent
import android.text.Spanned
import android.view.View
import android.view.ViewGroup
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import androidx.test.uiautomator.By
import androidx.test.uiautomator.UiDevice
import androidx.test.uiautomator.Until
import ge.mo.lin.feature.mine.ChatMessageTextView
import ge.mo.lin.feature.mine.ChatSpoilerSpan
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import java.io.File

/**
 * 一句多遮罩：揭开其中一个后，其余仍应保持未揭开（有 Span + 未 fullyRevealed）。
 */
@RunWith(AndroidJUnit4::class)
class ChatSpoilerMultiRevealTest {

    @Test
    fun revealingOneKeepsOthersMasked() {
        val instrumentation = InstrumentationRegistry.getInstrumentation()
        val context = instrumentation.targetContext
        val device = UiDevice.getInstance(instrumentation)
        device.wakeUp()
        val launch = context.packageManager.getLaunchIntentForPackage("ge.mo.lin")!!
        launch.addFlags(Intent.FLAG_ACTIVITY_CLEAR_TOP or Intent.FLAG_ACTIVITY_NEW_TASK)
        context.startActivity(launch)
        assertTrue(device.wait(Until.hasObject(By.pkg("ge.mo.lin").depth(0)), 8_000))
        Thread.sleep(1_000)

        (device.wait(Until.findObject(By.desc("消息")), 5_000) ?: device.findObject(By.text("消息")))!!.click()
        Thread.sleep(800)
        device.wait(Until.findObject(By.text("王莹轩")), 5_000)!!.click()
        assertTrue(device.wait(Until.hasObject(By.res("ge.mo.lin:id/messageInput")), 8_000))
        Thread.sleep(400)

        val a = "多遮A${System.currentTimeMillis() % 10000}"
        val b = "多遮B${System.currentTimeMillis() % 10000}"
        val c = "多遮C${System.currentTimeMillis() % 10000}"
        val input = device.findObject(By.res("ge.mo.lin:id/messageInput"))!!
        input.click()
        input.setText("头 ||$a|| 中 ||$b|| 尾 ||$c||")
        Thread.sleep(300)
        device.findObject(By.res("ge.mo.lin:id/sendButton"))!!.click()
        Thread.sleep(1_400)

        val dir = File("/sdcard/Pictures/ugb-evidence").apply { mkdirs() }
        assertTrue(device.takeScreenshot(File(dir, "spoiler-multi-00-before.png")))

        val nodes = device.findObjects(By.res("ge.mo.lin:id/messageText"))
        assertTrue(nodes.isNotEmpty())
        val target = nodes.last()
        val r = target.visibleBounds
        // 点偏左：优先命中第一个遮罩
        device.click(r.left + r.width() / 5, r.top + r.height() / 2)
        Thread.sleep(450)
        assertTrue(device.takeScreenshot(File(dir, "spoiler-multi-01-after-one.png")))

        var remaining = -1
        var detail = ""
        instrumentation.runOnMainSync {
            val act = findChatActivity()
            val root = act?.window?.decorView ?: return@runOnMainSync
            val tvs = ArrayList<ChatMessageTextView>()
            fun walk(v: View) {
                if (v is ChatMessageTextView) tvs.add(v)
                if (v is ViewGroup) for (i in 0 until v.childCount) walk(v.getChildAt(i))
            }
            walk(root)
            val hit = tvs.lastOrNull { it.text?.toString()?.contains("头") == true }
            if (hit == null) {
                detail = "tv missing"
                return@runOnMainSync
            }
            val sp = hit.text as? Spanned
            if (sp == null) {
                detail = "not spanned"
                return@runOnMainSync
            }
            val spans = sp.getSpans(0, sp.length, ChatSpoilerSpan::class.java)
                .filter { !it.isFullyRevealed }
            remaining = spans.size
            val missingGeom = spans.count { it.regions.isEmpty() || it.particles.isEmpty() }
            detail = "remaining=$remaining missingGeom=$missingGeom plains=${spans.map { it.plainText }}"
            if (missingGeom > 0) remaining = -missingGeom
        }
        // 揭开 1 个后，还应剩 2 个未揭开且有颗粒几何
        assertEquals("other spoilers must stay masked with particles: $detail", 2, remaining)
    }

    private fun findChatActivity(): Activity? {
        return try {
            val at = Class.forName("android.app.ActivityThread")
            val cur = at.getMethod("currentActivityThread").invoke(null)
            val field = at.getDeclaredField("mActivities").apply { isAccessible = true }
            @Suppress("UNCHECKED_CAST")
            val map = field.get(cur) as Map<*, *>
            map.values.mapNotNull { rec ->
                val f = rec!!.javaClass.getDeclaredField("activity").apply { isAccessible = true }
                f.get(rec) as? Activity
            }.firstOrNull { it.javaClass.name.contains("ChatActivity") && !it.isFinishing }
        } catch (_: Throwable) {
            null
        }
    }
}
