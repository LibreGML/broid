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
import ge.mo.lin.feature.mine.ChatLimitedMarkdown
import ge.mo.lin.feature.mine.ChatMessageTextView
import ge.mo.lin.feature.mine.ChatSpoilerSpan
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import java.io.File

/**
 * 真机全量遮罩 QA：覆盖常见形态，逐条发送 → 校验 Span/颗粒/几何 → 揭开 → 校验不重排、无空白兄弟。
 */
@RunWith(AndroidJUnit4::class)
class ChatSpoilerFullQaTest {

    private data class Case(
        val id: String,
        val marker: String,
        val md: String,
        val expectSpoilers: Int,
        val revealIndex: Int = 0,
        /** 揭开后仍应保持未揭开的数量 */
        val expectRemainingAfterOne: Int? = null,
    )

    @Test
    fun fullMatrixOnLiveDevice() {
        // 先在设备进程内校验解析形态（含 Span）
        assertParseMatrix()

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

        (device.wait(Until.findObject(By.desc("消息")), 5_000) ?: device.findObject(By.text("消息")))!!.click()
        Thread.sleep(900)
        device.wait(Until.findObject(By.text("王莹轩")), 5_000)!!.click()
        assertTrue(device.wait(Until.hasObject(By.res("ge.mo.lin:id/messageInput")), 8_000))
        Thread.sleep(500)

        val tag = (System.currentTimeMillis() % 100_000).toString()
        val cases = listOf(
            Case(
                id = "01-single",
                marker = "单遮$tag",
                md = "单遮$tag 前 ||草莓蛋糕|| 后",
                expectSpoilers = 1,
            ),
            Case(
                id = "02-long",
                marker = "长遮$tag",
                md = "长遮$tag ||遮罩动画测试ABCDEF一二三四五|| 尾字",
                expectSpoilers = 1,
            ),
            Case(
                id = "03-multi",
                marker = "多遮$tag",
                md = "多遮$tag 头 ||多A$tag|| 中 ||多B$tag|| 尾 ||多C$tag||",
                expectSpoilers = 3,
                revealIndex = 0,
                expectRemainingAfterOne = 2,
            ),
            Case(
                id = "04-adjacent",
                marker = "邻遮$tag",
                md = "邻遮$tag ||左邻$tag|| ||右邻$tag||",
                expectSpoilers = 2,
                revealIndex = 0,
                expectRemainingAfterOne = 1,
            ),
            Case(
                id = "05-whole",
                marker = "整句$tag",
                md = "||整句$tag 全部遮罩内容||",
                expectSpoilers = 1,
            ),
            Case(
                id = "06-bold-in",
                marker = "粗内$tag",
                md = "粗内$tag 见 ||**粗体秘密$tag**|| 完",
                expectSpoilers = 1,
            ),
            Case(
                id = "07-strike-in",
                marker = "删内$tag",
                md = "删内$tag 见 ||~~划掉$tag~~|| 完",
                expectSpoilers = 1,
            ),
            Case(
                id = "08-spoiler-in-bold",
                marker = "粗外$tag",
                md = "粗外$tag **粗 ||内遮$tag|| 体**",
                expectSpoilers = 1,
            ),
            Case(
                id = "09-mixed",
                marker = "混排$tag",
                md = "混排$tag ||Hi世界123!$tag||",
                expectSpoilers = 1,
            ),
            Case(
                id = "10-table-cell",
                marker = "表遮$tag",
                md = """
                    表遮$tag
                    | 键 | 值 |
                    | --- | --- |
                    | 答案 | ||表内$tag|| |
                """.trimIndent(),
                expectSpoilers = 1,
            ),
        )

        val dir = File("/sdcard/Pictures/ugb-evidence").apply { mkdirs() }
        val failures = ArrayList<String>()

        for (c in cases) {
            try {
                runCase(device, instrumentation, dir, c)
            } catch (t: Throwable) {
                failures.add("${c.id}: ${t.message}")
                device.takeScreenshot(File(dir, "spoiler-qa-${c.id}-FAIL.png"))
            }
        }

        // 无效形态：不应崩溃，也不应生成遮罩
        try {
            val invalidMd = "无效$tag 空括号|||| 空白|| || 未闭合||裸尾"
            // 解析层先断言
            val parsed = ChatLimitedMarkdown.render(invalidMd, outgoing = true, density = 3f) as Spanned
            val parsedCount = parsed.getSpans(0, parsed.length, ChatSpoilerSpan::class.java).size
            assertEquals(
                "parse invalid must be 0 plains=" +
                    parsed.getSpans(0, parsed.length, ChatSpoilerSpan::class.java).map { it.plainText },
                0,
                parsedCount,
            )
            sendRaw(device, invalidMd)
            Thread.sleep(1_000)
            var liveCount = -1
            var livePlains = emptyList<String>()
            instrumentation.runOnMainSync {
                val tv = allMessageTvs().lastOrNull { it.text?.toString()?.contains("无效$tag") == true }
                val sp = tv?.text as? Spanned
                val spans = sp?.getSpans(0, sp.length, ChatSpoilerSpan::class.java).orEmpty()
                liveCount = spans.size
                livePlains = spans.map { it.plainText }
            }
            assertEquals("live invalid spoilers plains=$livePlains", 0, liveCount)
            device.takeScreenshot(File(dir, "spoiler-qa-11-invalid-ok.png"))
        } catch (t: Throwable) {
            failures.add("11-invalid: ${t.message}")
        }

        // 连续揭开多遮罩：全部揭开后 Span 仍在（不重排），无空白
        try {
            val m = "连揭$tag"
            sendRaw(device, "$m ||L1$tag|| · ||L2$tag|| · ||L3$tag||")
            Thread.sleep(1_200)
            var widthsBefore = emptyList<Int>()
            instrumentation.runOnMainSync {
                val tv = findMessageTvSync(marker = m) ?: return@runOnMainSync
                val sp = tv.text as Spanned
                val spans = sp.getSpans(0, sp.length, ChatSpoilerSpan::class.java)
                    .sortedBy { sp.getSpanStart(it) }
                widthsBefore = spans.map {
                    it.getSize(tv.paint, sp, sp.getSpanStart(it), sp.getSpanEnd(it), null)
                }
            }
            assertEquals(3, widthsBefore.size)
            for (i in 0 until 3) {
                instrumentation.runOnMainSync {
                    val tv = findMessageTvSync(marker = m) ?: return@runOnMainSync
                    val sp = tv.text as? Spanned ?: return@runOnMainSync
                    val spans = sp.getSpans(0, sp.length, ChatSpoilerSpan::class.java)
                        .sortedBy { sp.getSpanStart(it) }
                    val target = spans.getOrNull(i) ?: return@runOnMainSync
                    tv.revealSpoilerForTest(target)
                }
                Thread.sleep(120)
            }
            device.takeScreenshot(File(dir, "spoiler-qa-12-all-revealed.png"))

            var detail = ""
            var ok = false
            instrumentation.runOnMainSync {
                val tv = findMessageTvSync(marker = m) ?: run {
                    detail = "tv missing"
                    return@runOnMainSync
                }
                val sp = tv.text as? Spanned ?: run {
                    detail = "not spanned"
                    return@runOnMainSync
                }
                val spans = sp.getSpans(0, sp.length, ChatSpoilerSpan::class.java)
                    .sortedBy { sp.getSpanStart(it) }
                if (spans.size != 3) {
                    detail = "spanCount=${spans.size}"
                    return@runOnMainSync
                }
                if (spans.any { !it.isFullyRevealed }) {
                    detail = "not all revealed: ${spans.map { it.isFullyRevealed }}"
                    return@runOnMainSync
                }
                val widthsAfter = spans.map {
                    it.getSize(tv.paint, sp, sp.getSpanStart(it), sp.getSpanEnd(it), null)
                }
                if (widthsAfter != widthsBefore) {
                    detail = "widthChanged before=$widthsBefore after=$widthsAfter"
                    return@runOnMainSync
                }
                ok = true
                detail = "all revealed widths=$widthsAfter"
            }
            assertTrue("sequential reveal: $detail", ok)
        } catch (t: Throwable) {
            failures.add("12-sequential: ${t.message}")
        }

        assertTrue(
            "spoiler full QA failures:\n" + failures.joinToString("\n"),
            failures.isEmpty(),
        )
    }

    private fun runCase(
        device: UiDevice,
        instrumentation: android.app.Instrumentation,
        dir: File,
        c: Case,
    ) {
        sendRaw(device, c.md)
        Thread.sleep(1_400)
        assertTrue(device.takeScreenshot(File(dir, "spoiler-qa-${c.id}-hidden.png")))

        var hiddenDetail = ""
        var hiddenOk = false
        var widths = emptyList<Int>()
        var tapX = 0
        var tapY = 0
        instrumentation.runOnMainSync {
            val tv = findSpoilerHostTv(c) ?: run {
                hiddenDetail = "tv missing for ${c.marker}"
                return@runOnMainSync
            }
            val sp = tv.text as? Spanned ?: run {
                hiddenDetail = "not spanned"
                return@runOnMainSync
            }
            val spans = sp.getSpans(0, sp.length, ChatSpoilerSpan::class.java)
                .sortedBy { sp.getSpanStart(it) }
            if (spans.size != c.expectSpoilers) {
                hiddenDetail = "expect ${c.expectSpoilers} got ${spans.size} plains=${spans.map { it.plainText }}"
                return@runOnMainSync
            }
            val badGeom = spans.count { it.regions.isEmpty() || it.particles.isEmpty() }
            if (badGeom > 0) {
                hiddenDetail = "missingGeom=$badGeom"
                return@runOnMainSync
            }
            if (spans.any { it.isFullyRevealed }) {
                hiddenDetail = "unexpected revealed"
                return@runOnMainSync
            }
            val ws = spans.map {
                it.getSize(tv.paint, sp, sp.getSpanStart(it), sp.getSpanEnd(it), null)
            }
            if (ws.any { it < 2 }) {
                hiddenDetail = "tiny width $ws"
                return@runOnMainSync
            }
            val dens = tv.resources.displayMetrics.density
            spans.forEachIndexed { idx, span ->
                val rw = span.regions.sumOf { it.width().toDouble() }.toFloat()
                if (kotlin.math.abs(rw - ws[idx]) > 3f * dens) {
                    hiddenDetail = "regionWidth mismatch i=$idx region=$rw size=${ws[idx]}"
                    return@runOnMainSync
                }
            }
            widths = ws
            val target = spans.getOrNull(c.revealIndex.coerceIn(0, spans.lastIndex)) ?: spans.first()
            val region = target.regions.firstOrNull()
            val loc = IntArray(2)
            tv.getLocationOnScreen(loc)
            if (region != null) {
                tapX = (loc[0] + tv.totalPaddingLeft + region.centerX()).toInt()
                tapY = (loc[1] + tv.totalPaddingTop + region.centerY()).toInt()
            } else {
                tapX = loc[0] + tv.width / 2
                tapY = loc[1] + tv.height / 2
            }
            hiddenOk = true
            hiddenDetail = "ok spans=${spans.size} widths=$ws tap=($tapX,$tapY)"
        }
        assertTrue("${c.id} hidden: $hiddenDetail", hiddenOk)

        // 先点按（覆盖触摸路径），再用测试 API 确保揭开完成
        device.click(tapX, tapY)
        Thread.sleep(300)
        instrumentation.runOnMainSync {
            val tv = findSpoilerHostTv(c) ?: return@runOnMainSync
            val sp = tv.text as? Spanned ?: return@runOnMainSync
            val spans = sp.getSpans(0, sp.length, ChatSpoilerSpan::class.java)
                .sortedBy { sp.getSpanStart(it) }
            val target = spans.getOrNull(c.revealIndex.coerceIn(0, spans.lastIndex))
            if (target != null && !target.isFullyRevealed) {
                tv.revealSpoilerForTest(target)
            }
        }
        Thread.sleep(200)
        assertTrue(device.takeScreenshot(File(dir, "spoiler-qa-${c.id}-after-reveal.png")))

        var afterDetail = ""
        var afterOk = false
        instrumentation.runOnMainSync {
            val tv = findSpoilerHostTv(c) ?: run {
                afterDetail = "tv missing"
                return@runOnMainSync
            }
            val sp = tv.text as? Spanned ?: run {
                afterDetail = "not spanned"
                return@runOnMainSync
            }
            val all = sp.getSpans(0, sp.length, ChatSpoilerSpan::class.java)
                .sortedBy { sp.getSpanStart(it) }
            if (all.size != c.expectSpoilers) {
                afterDetail = "span removed/changed count=${all.size}"
                return@runOnMainSync
            }
            val revealed = all.count { it.isFullyRevealed }
            if (revealed < 1) {
                afterDetail = "none revealed plains=${all.map { it.plainText to it.isFullyRevealed }} tap=($tapX,$tapY)"
                return@runOnMainSync
            }
            val remaining = all.count { !it.isFullyRevealed }
            c.expectRemainingAfterOne?.let { exp ->
                if (remaining != exp) {
                    afterDetail = "remaining expect $exp got $remaining"
                    return@runOnMainSync
                }
            }
            val masked = all.filter { !it.isFullyRevealed }
            val missing = masked.count { it.regions.isEmpty() || it.particles.isEmpty() }
            if (missing > 0) {
                afterDetail = "sibling blank missingGeom=$missing"
                return@runOnMainSync
            }
            val ws = all.map {
                it.getSize(tv.paint, sp, sp.getSpanStart(it), sp.getSpanEnd(it), null)
            }
            if (ws != widths) {
                afterDetail = "reflow widths before=$widths after=$ws"
                return@runOnMainSync
            }
            afterOk = true
            afterDetail = "ok revealed=$revealed remaining=$remaining widths=$ws"
        }
        assertTrue("${c.id} after reveal: $afterDetail", afterOk)
    }

    private fun sendRaw(device: UiDevice, md: String) {
        val input = device.findObject(By.res("ge.mo.lin:id/messageInput"))!!
        input.click()
        input.setText(md)
        Thread.sleep(280)
        device.findObject(By.res("ge.mo.lin:id/sendButton"))!!.click()
    }

    private fun findSpoilerHostTv(c: Case): ChatMessageTextView? {
        // 表格遮罩在单元格 ChatMessageTextView；普通气泡在 messageText
        return allMessageTvs().lastOrNull { tv ->
            val sp = tv.text as? Spanned ?: return@lastOrNull false
            val spans = sp.getSpans(0, sp.length, ChatSpoilerSpan::class.java)
            if (spans.isEmpty()) return@lastOrNull false
            val text = tv.text?.toString().orEmpty()
            text.contains(c.marker) ||
                spans.any { span ->
                    span.plainText.contains(c.marker) ||
                        c.md.contains("||${span.plainText}||") ||
                        c.md.contains(span.plainText)
                }
        }
    }

    private fun allMessageTvs(): List<ChatMessageTextView> {
        val act = findChatActivity() ?: return emptyList()
        val root = act.window?.decorView ?: return emptyList()
        val tvs = ArrayList<ChatMessageTextView>()
        fun walk(v: View) {
            if (v is ChatMessageTextView) tvs.add(v)
            if (v is ViewGroup) for (i in 0 until v.childCount) walk(v.getChildAt(i))
        }
        walk(root)
        return tvs
    }

    private fun findMessageTv(
        instrumentation: android.app.Instrumentation,
        pred: (String) -> Boolean,
    ): ChatMessageTextView? {
        var hit: ChatMessageTextView? = null
        instrumentation.runOnMainSync {
            hit = allMessageTvs().lastOrNull { pred(it.text?.toString().orEmpty()) }
        }
        return hit
    }

    private fun findMessageTvSync(marker: String): ChatMessageTextView? =
        allMessageTvs().lastOrNull { it.text?.toString()?.contains(marker) == true }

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

    private fun assertParseMatrix() {
        fun plains(raw: String): List<String> {
            val cs = ChatLimitedMarkdown.render(raw, outgoing = true, density = 3f)
            val sp = cs as Spanned
            return sp.getSpans(0, sp.length, ChatSpoilerSpan::class.java).map { it.plainText }
        }
        assertEquals(listOf("42"), plains("答案是 ||42|| 结束"))
        assertEquals(listOf("A1", "B2", "C3"), plains("头 ||A1|| 中 ||B2|| 尾 ||C3||"))
        assertEquals(listOf("左", "右"), plains("||左|| ||右||"))
        assertEquals(listOf("整句遮罩XYZ"), plains("||整句遮罩XYZ||"))
        assertEquals(listOf("粗体秘密"), plains("见 ||**粗体秘密**||"))
        assertEquals(listOf("划掉秘密"), plains("见 ||~~划掉秘密~~||"))
        assertEquals(listOf("内遮"), plains("**粗 ||内遮|| 体**"))
        assertEquals(listOf("Hi世界123!"), plains("||Hi世界123!||"))
        assertTrue(plains("||||").isEmpty())
        assertTrue(plains("|| ||").isEmpty())
        assertTrue(plains("前 ||未闭合").isEmpty())
        assertTrue(plains("||第一行\n第二行||").isEmpty())

        val md = """
            | 键 | 值 |
            | --- | --- |
            | 答案 | ||赛博|| |
        """.trimIndent()
        val table = ChatLimitedMarkdown.segments(md, outgoing = true, density = 3f)
            .filterIsInstance<ChatLimitedMarkdown.Segment.Table>()
            .single()
        val cell = table.data.rows[0][1] as Spanned
        val cellPlains = cell.getSpans(0, cell.length, ChatSpoilerSpan::class.java).map { it.plainText }
        assertEquals(listOf("赛博"), cellPlains)

        val fenced = plains("外 ||外遮||\n```\n||码内||\n```\n后 ||后遮||")
        assertTrue("fence missing 外遮: $fenced", fenced.contains("外遮"))
        assertTrue("fence missing 后遮: $fenced", fenced.contains("后遮"))
        assertFalse("code fence leaked 码内: $fenced", fenced.contains("码内"))
        val invalid = plains("无效 空括号|||| 空白|| || 未闭合||裸尾")
        assertEquals("invalid markers created spoilers: $invalid", emptyList<String>(), invalid)
    }

}
