package ge.mo.lin.ui

import android.content.Intent
import android.os.Environment
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import androidx.test.uiautomator.By
import androidx.test.uiautomator.UiDevice
import androidx.test.uiautomator.Until
import ge.mo.lin.LiveTestEnv
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.feature.mine.ChatActivity
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import java.io.File

/**
 * 真机：打开真实会话 → 发送 → 删除，期间 screencap 抽帧，断言出现气泡同色沙粒。
 */
@RunWith(AndroidJUnit4::class)
class ChatDeleteSandE2ETest {
    @Test
    fun deleteOwnMessageShowsSandFrames() = runBlocking {
        LiveTestEnv.requireStagingBase()
        val instr = InstrumentationRegistry.getInstrumentation()
        val context = instr.targetContext
        val device = UiDevice.getInstance(instr)
        val api = NetworkModule.api
        val list = api.conversations().data.items
        assertTrue("need at least one conversation", list.isNotEmpty())
        val conv = list.firstOrNull { it.type.equals("DIRECT", true) && it.conversationId.isNotBlank() }
            ?: list.first { it.conversationId.isNotBlank() }
        val peerName = conv.otherNickname.ifBlank { conv.title }.ifBlank { "游伴" }
        val intent = Intent(context, ChatActivity::class.java)
            .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK or Intent.FLAG_ACTIVITY_CLEAR_TOP)
            .putExtra(ChatActivity.EXTRA_CONVERSATION_ID, conv.conversationId)
            .putExtra(ChatActivity.EXTRA_PEER_NAME, peerName)
            .putExtra(ChatActivity.EXTRA_PEER_ID, conv.otherUserId)
            .putExtra(ChatActivity.EXTRA_PEER_AVATAR, conv.otherAvatarUrl.orEmpty())
            .putExtra(ChatActivity.EXTRA_CONV_TYPE, conv.type)
        context.startActivity(intent)
        assertTrue(device.wait(Until.hasObject(By.res("ge.mo.lin:id/messageList")), 8_000))

        val marker = "SandE2E${System.currentTimeMillis() % 100000}"
        val editor = device.wait(Until.findObject(By.res("ge.mo.lin:id/messageInput")), 8_000)
        assertTrue("messageInput", editor != null)
        editor!!.click()
        editor.text = marker
        val send = device.findObject(By.res("ge.mo.lin:id/sendButton"))
        assertTrue("sendButton", send != null)
        send!!.click()
        assertTrue(device.wait(Until.hasObject(By.text(marker)), 10_000))

        val bubble = device.findObject(By.text(marker))
        assertTrue(bubble != null)
        val b = bubble!!.visibleBounds
        // long-press center of bubble
        device.swipe(b.centerX(), b.centerY(), b.centerX(), b.centerY(), 80)
        Thread.sleep(600)
        val delete = device.wait(Until.findObject(By.text("删除")), 4_000)
            ?: device.findObject(By.textContains("删"))
        assertTrue("delete menu", delete != null)

        val dir = context.getExternalFilesDir(Environment.DIRECTORY_PICTURES)!!
        val frameDir = File(dir, "sand-e2e").also { it.mkdirs() }
        frameDir.listFiles()?.forEach { it.delete() }

        val grabber = Thread {
            for (i in 0 until 22) {
                device.takeScreenshot(File(frameDir, "e2e-${i.toString().padStart(2, '0')}.png"))
                Thread.sleep(90)
            }
        }.also { it.start() }
        Thread.sleep(50)
        delete!!.click()
        grabber.join(6_000)

        Thread.sleep(200)
        // 逐帧检查：删除过程中必须出现「非整块气泡」的同色碎点（沙粒）
        var sandFrames = 0
        frameDir.listFiles()?.filter { it.name.startsWith("e2e-") && it.extension == "png" && it.length() > 50_000 }
            ?.sortedBy { it.name }
            ?.forEach { f ->
                val bmp = android.graphics.BitmapFactory.decodeFile(f.absolutePath) ?: return@forEach
                var solid = 0
                var speck = 0
                val step = 3
                var y = bmp.height / 3
                while (y < bmp.height * 9 / 10) {
                    var x = bmp.width / 3
                    while (x < bmp.width) {
                        val p = bmp.getPixel(x, y)
                        if (android.graphics.Color.alpha(p) < 160) {
                            x += step
                            continue
                        }
                        val r = android.graphics.Color.red(p)
                        val g = android.graphics.Color.green(p)
                        val b = android.graphics.Color.blue(p)
                        // 出站紫气泡色带
                        val purple = b > 160 && r in 70..180 && g in 60..150 && (b - g) > 30
                        if (purple) {
                            // 邻域连通：孤立点更像沙粒
                            var neighbors = 0
                            for (dx in intArrayOf(-step, 0, step)) {
                                for (dy in intArrayOf(-step, 0, step)) {
                                    if (dx == 0 && dy == 0) continue
                                    val nx = x + dx
                                    val ny = y + dy
                                    if (nx !in 0 until bmp.width || ny !in 0 until bmp.height) continue
                                    val q = bmp.getPixel(nx, ny)
                                    val qr = android.graphics.Color.red(q)
                                    val qg = android.graphics.Color.green(q)
                                    val qb = android.graphics.Color.blue(q)
                                    if (android.graphics.Color.alpha(q) > 160 && qb > 160 && qr in 70..180) neighbors++
                                }
                            }
                            if (neighbors >= 6) solid++ else speck++
                        }
                        x += step
                    }
                    y += step
                }
                bmp.recycle()
                File(frameDir, "grain-scan.txt").appendText("${f.name} solid=$solid speck=$speck\n")
                if (speck > 80 && speck > solid / 4) sandFrames++
            }
        assertTrue("expect sand-grain frames, got=$sandFrames (see grain-scan.txt)", sandFrames >= 1)
    }
}
