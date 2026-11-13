package ge.mo.lin.ui

import android.content.Intent
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import androidx.test.uiautomator.By
import androidx.test.uiautomator.Direction
import androidx.test.uiautomator.UiDevice
import androidx.test.uiautomator.Until
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import java.io.File

/**
 * adb 真机可见：自己打开 App → 消息 → 王莹轩 → 连续发送多组 MD 表。
 * 你对着设备屏幕看即可，截图同时落到 Pictures/ugb-evidence。
 */
@RunWith(AndroidJUnit4::class)
class ChatMarkdownTableLiveSendTest {

    private data class Case(val label: String, val md: String)

    @Test
    fun sendMatrixOnLiveChat() {
        val instrumentation = InstrumentationRegistry.getInstrumentation()
        val context = instrumentation.targetContext
        val device = UiDevice.getInstance(instrumentation)
        device.wakeUp()
        device.pressHome()
        Thread.sleep(400)

        val launch = context.packageManager.getLaunchIntentForPackage("ge.mo.lin")
            ?: error("ge.mo.lin not installed")
        launch.addFlags(Intent.FLAG_ACTIVITY_CLEAR_TOP or Intent.FLAG_ACTIVITY_NEW_TASK)
        context.startActivity(launch)
        assertTrue(
            "MainActivity",
            device.wait(Until.hasObject(By.pkg("ge.mo.lin").depth(0)), 8_000),
        )
        Thread.sleep(1_200)

        // 底部「消息」
        val msgTab = device.wait(Until.findObject(By.desc("消息")), 5_000)
            ?: device.findObject(By.text("消息"))
        assertTrue("消息 tab", msgTab != null)
        msgTab!!.click()
        Thread.sleep(1_000)

        // 会话「王莹轩」
        val peer = device.wait(Until.findObject(By.text("王莹轩")), 5_000)
        assertTrue("会话 王莹轩", peer != null)
        peer!!.click()
        assertTrue(
            "ChatActivity messageInput",
            device.wait(Until.hasObject(By.res("ge.mo.lin:id/messageInput")), 8_000),
        )
        Thread.sleep(600)

        val cases = listOf(
            Case(
                "2列短表",
                """
                | 键 | 值 |
                | --- | --- |
                | 版本 | 1.0 |
                | 状态 | 正常 |
                """.trimIndent(),
            ),
            Case(
                "长文换行",
                """
                | 标题 | 内容 |
                | :--- | :--- |
                | 简介 | 这是很长很长需要自动换行的单元格内容ABCDEFG一二三四五六七八九十 |
                | 空 |  |
                """.trimIndent(),
            ),
            Case(
                "4列对齐",
                """
                | 左 | 中 | 右 | 混 |
                | :--- | :---: | ---: | --- |
                | L1 | C1 | R1 | M1 |
                | 左侧较长文案 | 居中 | 右侧 | **粗** |
                | a | b | c | d |
                """.trimIndent(),
            ),
            Case(
                "数值右对齐",
                """
                | 指标 | Q1 | Q2 | Q3 |
                | :--- | ---: | ---: | ---: |
                | 收入 | 12.5 | 18.0 | 21.3 |
                | 成本 | 8.1 | 9.4 | 10.0 |
                | 利润 | 4.4 | 8.6 | 11.3 |
                """.trimIndent(),
            ),
            Case(
                "空单元格",
                """
                | 姓名 | 备注 | 标签 |
                | --- | --- | --- |
                | 张三 |  | 重要 |
                |  | 仅备注 |  |
                | 李四 | 正常 | 普通 |
                """.trimIndent(),
            ),
            Case(
                "行内格式",
                """
                | 语法 | 效果 |
                | --- | --- |
                | 粗体 | **加粗文本** |
                | 删除 | ~~已废弃~~ |
                | 混合 | **完成** / ~~旧~~新 |
                """.trimIndent(),
            ),
            Case(
                "5列紧凑",
                """
                | A | B | C | D | E |
                | --- | --- | --- | --- | --- |
                | 1 | 2 | 3 | 4 | 5 |
                | 甲 | 乙 | 丙 | 丁 | 戊 |
                | x | y | z | u | v |
                """.trimIndent(),
            ),
            Case(
                "6列横滑",
                """
                | C1 | C2 | C3 | C4 | C5 | C6 |
                | --- | --- | --- | --- | --- | --- |
                | 一 | 二 | 三 | 四 | 五 | 六 |
                | 很长列名内容AAA | 中 | 短 | 很长列名内容BBB | 中 | 尾 |
                | 7 | 8 | 9 | 10 | 11 | 12 |
                """.trimIndent(),
            ),
        )

        val shotDir = File("/sdcard/Pictures/ugb-evidence").apply { mkdirs() }
        cases.forEachIndexed { idx, c ->
            val input = device.findObject(By.res("ge.mo.lin:id/messageInput"))
            assertTrue("messageInput @${c.label}", input != null)
            input!!.click()
            Thread.sleep(300)
            input.setText(c.md)
            Thread.sleep(400)
            val send = device.findObject(By.res("ge.mo.lin:id/sendButton"))
            assertTrue("sendButton @${c.label}", send != null)
            send!!.click()
            Thread.sleep(1_400)
            device.findObject(By.res("ge.mo.lin:id/messageList"))?.runCatching {
                fling(Direction.DOWN)
            }
            Thread.sleep(500)
            val shot = File(shotDir, "live-${idx + 1}-${c.label}.png")
            assertTrue("shot ${c.label}", device.takeScreenshot(shot))
            Thread.sleep(700)
        }
    }
}
