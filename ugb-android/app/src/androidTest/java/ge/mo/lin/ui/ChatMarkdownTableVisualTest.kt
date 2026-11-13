package ge.mo.lin.ui

import android.content.ContentValues
import android.graphics.Bitmap
import android.graphics.Canvas
import android.graphics.Color
import android.graphics.drawable.GradientDrawable
import android.os.Build
import android.os.Environment
import android.provider.MediaStore
import android.view.Gravity
import android.view.View
import android.widget.FrameLayout
import android.widget.LinearLayout
import androidx.core.graphics.ColorUtils
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import ge.mo.lin.common.prefs.ChatThemePalette
import ge.mo.lin.feature.mine.ChatLimitedMarkdown
import ge.mo.lin.feature.mine.ChatMarkdownTableView
import ge.mo.lin.feature.mine.ChatMessageTextView
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import java.io.File
import java.io.FileOutputStream

/**
 * 真机视觉：多形态 GFM 表矩阵 + 主题样张 + 误伤对照。
 * 输出 Pictures/ugb-evidence → evidence/2026-11-13/chat-md-table/
 */
@RunWith(AndroidJUnit4::class)
class ChatMarkdownTableVisualTest {

    @Test
    fun captureValidTableAndFalsePositive() {
        val context = InstrumentationRegistry.getInstrumentation().targetContext
        val density = context.resources.displayMetrics.density
        val maxW = (280f * density).toInt()
        val stamp = System.currentTimeMillis().toString().takeLast(6)
        val theme = ChatThemePalette.current()

        // —— 基础 3 列（出/入 + 五主题）——
        val baseRaw = """
            | 项目 | 进度 | 备注 |
            | :--- | :---: | ---: |
            | 解析 | **完成** | ok |
            | UI | 进行中 | ~~旧~~新 |
            | 横滑 | 这是一段很长很长需要换行的进度说明ABCDEFG | 多列备注也很长会自动折行 |
        """.trimIndent()
        val baseTable = requireTable(baseRaw, density)
        ChatThemePalette.PRESETS.forEach { t ->
            assertTrue(
                publishPng(
                    bareHost(context, density, t, ChatMarkdownTableView.wrap(context, baseTable, true, t, maxW)),
                    "matrix-base-out-${t.id}-$stamp.png", 720, 720,
                ) > 2000,
            )
            assertTrue(
                publishPng(
                    bareHost(context, density, t, ChatMarkdownTableView.wrap(context, baseTable, false, t, maxW)),
                    "matrix-base-in-${t.id}-$stamp.png", 720, 720,
                ) > 2000,
            )
        }

        // —— 多形态矩阵（当前主题）——
        data class Case(val name: String, val raw: String, val expectCols: Int, val expectRows: Int, val h: Int)

        val cases = listOf(
            Case(
                "2col-short",
                """
                | 键 | 值 |
                | --- | --- |
                | 版本 | 1.0 |
                | 状态 | 正常 |
                """.trimIndent(),
                2, 2, 420,
            ),
            Case(
                "2col-wrap",
                """
                | 标题 | 内容 |
                | :--- | :--- |
                | 简介 | 这是很长很长需要自动换行的单元格内容ABCDEFG一二三四五六七八九十 |
                | 空 |  |
                """.trimIndent(),
                2, 2, 520,
            ),
            Case(
                "4col-align",
                """
                | 左 | 中 | 右 | 混 |
                | :--- | :---: | ---: | --- |
                | L1 | C1 | R1 | M1 |
                | 左侧较长文案 | 居中 | 右侧 | **粗** |
                | a | b | c | d |
                """.trimIndent(),
                4, 3, 560,
            ),
            Case(
                "5col-compact",
                """
                | A | B | C | D | E |
                | --- | --- | --- | --- | --- |
                | 1 | 2 | 3 | 4 | 5 |
                | 甲 | 乙 | 丙 | 丁 | 戊 |
                | x | y | z | u | v |
                """.trimIndent(),
                5, 3, 520,
            ),
            Case(
                "6col-scroll",
                """
                | C1 | C2 | C3 | C4 | C5 | C6 |
                | --- | --- | --- | --- | --- | --- |
                | 一 | 二 | 三 | 四 | 五 | 六 |
                | 很长列名内容AAA | 中 | 短 | 很长列名内容BBB | 中 | 尾 |
                | 7 | 8 | 9 | 10 | 11 | 12 |
                """.trimIndent(),
                6, 3, 560,
            ),
            Case(
                "1row-only",
                """
                | 名称 | 数量 |
                | --- | ---: |
                | 唯一行 | 42 |
                """.trimIndent(),
                2, 1, 360,
            ),
            Case(
                "many-rows",
                buildString {
                    appendLine("| # | 任务 | 状态 |")
                    appendLine("| ---: | :--- | :---: |")
                    for (i in 1..12) {
                        appendLine("| $i | 任务项-$i | ${if (i % 2 == 0) "完成" else "进行中"} |")
                    }
                }.trim(),
                3, 12, 1280,
            ),
            Case(
                "numeric",
                """
                | 指标 | Q1 | Q2 | Q3 |
                | :--- | ---: | ---: | ---: |
                | 收入 | 12.5 | 18.0 | 21.3 |
                | 成本 | 8.1 | 9.4 | 10.0 |
                | 利润 | 4.4 | 8.6 | 11.3 |
                """.trimIndent(),
                4, 3, 520,
            ),
            Case(
                "empty-cells",
                """
                | 姓名 | 备注 | 标签 |
                | --- | --- | --- |
                | 张三 |  | 重要 |
                |  | 仅备注 |  |
                | 李四 | 正常 | 普通 |
                """.trimIndent(),
                3, 3, 520,
            ),
            Case(
                "inline-md",
                """
                | 语法 | 效果 |
                | --- | --- |
                | 粗体 | **加粗文本** |
                | 删除 | ~~已废弃~~ |
                | 混合 | **完成** / ~~旧~~新 |
                """.trimIndent(),
                2, 3, 520,
            ),
        )

        cases.forEach { c ->
            val data = requireTable(c.raw, density)
            assertEquals("${c.name} cols", c.expectCols, data.headers.size)
            assertEquals("${c.name} rows", c.expectRows, data.rows.size)
            val host = bareHost(
                context, density, theme,
                ChatMarkdownTableView.wrap(context, data, outgoing = false, theme = theme, maxWidthPx = maxW),
            )
            assertTrue(
                "${c.name} png",
                publishPng(host, "matrix-${c.name}-$stamp.png", 720, c.h) > 1500,
            )
        }

        // —— 误伤对照 ——
        val falseRaw = "进度 3|5，还有 a|b 和单行 |x| 都不要当表"
        assertTrue(ChatLimitedMarkdown.tableBlocks(falseRaw).isEmpty())
        val falseTv = ChatMessageTextView(context).apply {
            maxWidth = maxW
            setTextColor(theme.ink)
            textSize = 16f
            text = ChatLimitedMarkdown.render(falseRaw, outgoing = false, density = density)
        }
        assertTrue(
            publishPng(
                bubbleHost(context, density, false, theme, falseTv),
                "false-positive-plain-$stamp.png", 720, 280,
            ) > 1000,
        )
    }

    private fun requireTable(raw: String, density: Float): ChatLimitedMarkdown.TableData {
        val segs = ChatLimitedMarkdown.segments(raw, outgoing = false, density = density)
        assertTrue("must detect table:\n$raw", segs.any { it is ChatLimitedMarkdown.Segment.Table })
        return (segs.first { it is ChatLimitedMarkdown.Segment.Table } as ChatLimitedMarkdown.Segment.Table).data
    }

    private fun publishPng(root: View, name: String, width: Int, height: Int): Long {
        root.measure(
            View.MeasureSpec.makeMeasureSpec(width, View.MeasureSpec.EXACTLY),
            View.MeasureSpec.makeMeasureSpec(height, View.MeasureSpec.EXACTLY),
        )
        root.layout(0, 0, width, height)
        val bmp = Bitmap.createBitmap(width, height, Bitmap.Config.ARGB_8888)
        root.draw(Canvas(bmp))
        val context = root.context
        val values = ContentValues().apply {
            put(MediaStore.Images.Media.DISPLAY_NAME, name)
            put(MediaStore.Images.Media.MIME_TYPE, "image/png")
            if (Build.VERSION.SDK_INT >= 29) {
                put(MediaStore.Images.Media.RELATIVE_PATH, Environment.DIRECTORY_PICTURES + "/ugb-evidence")
                put(MediaStore.Images.Media.IS_PENDING, 1)
            }
        }
        val resolver = context.contentResolver
        val uri = resolver.insert(MediaStore.Images.Media.EXTERNAL_CONTENT_URI, values)
            ?: error("MediaStore insert failed for $name")
        resolver.openOutputStream(uri).use { stream ->
            requireNotNull(stream)
            bmp.compress(Bitmap.CompressFormat.PNG, 100, stream)
        }
        if (Build.VERSION.SDK_INT >= 29) {
            values.clear()
            values.put(MediaStore.Images.Media.IS_PENDING, 0)
            resolver.update(uri, values, null, null)
        }
        val cache = File(context.cacheDir, name)
        FileOutputStream(cache).use { bmp.compress(Bitmap.CompressFormat.PNG, 100, it) }
        val len = cache.length()
        bmp.recycle()
        return len
    }

    /** 表格消息无大气泡：直接铺在 pageBg 上验收。 */
    private fun bareHost(
        context: android.content.Context,
        density: Float,
        theme: ChatThemePalette,
        content: View,
    ): FrameLayout {
        val pad = (16f * density).toInt()
        return FrameLayout(context).apply {
            setBackgroundColor(theme.pageBg)
            setPadding(pad, pad, pad, pad)
            val lp = FrameLayout.LayoutParams(
                FrameLayout.LayoutParams.WRAP_CONTENT,
                FrameLayout.LayoutParams.WRAP_CONTENT,
            ).apply { gravity = Gravity.CENTER_HORIZONTAL or Gravity.TOP }
            val params = content.layoutParams as? FrameLayout.LayoutParams
                ?: FrameLayout.LayoutParams(
                    content.layoutParams?.width ?: FrameLayout.LayoutParams.WRAP_CONTENT,
                    FrameLayout.LayoutParams.WRAP_CONTENT,
                ).apply { gravity = lp.gravity }
            addView(content, params)
        }
    }

    private fun bubbleHost(
        context: android.content.Context,
        density: Float,
        outgoing: Boolean,
        theme: ChatThemePalette,
        content: View,
    ): FrameLayout {
        val pad = (16f * density).toInt()
        val bubblePadH = (14f * density).toInt()
        val bubblePadV = (14f * density).toInt()
        val column = LinearLayout(context).apply {
            orientation = LinearLayout.VERTICAL
            setPadding(bubblePadH, bubblePadV, bubblePadH, bubblePadV)
            background = GradientDrawable(
                GradientDrawable.Orientation.TL_BR,
                if (outgoing) {
                    intArrayOf(theme.bubbleStart, theme.bubbleEnd)
                } else {
                    intArrayOf(
                        Color.WHITE,
                        ColorUtils.blendARGB(theme.soft, Color.WHITE, 0.55f),
                    )
                },
            ).apply {
                cornerRadius = 24f * density
                if (!outgoing) {
                    setStroke((1f * density).toInt().coerceAtLeast(1), theme.border)
                }
            }
            val lp = content.layoutParams as? LinearLayout.LayoutParams
                ?: LinearLayout.LayoutParams(
                    LinearLayout.LayoutParams.WRAP_CONTENT,
                    LinearLayout.LayoutParams.WRAP_CONTENT,
                )
            addView(content, lp)
        }
        return FrameLayout(context).apply {
            setBackgroundColor(theme.pageBg)
            setPadding(pad, pad, pad, pad)
            val lp = FrameLayout.LayoutParams(
                FrameLayout.LayoutParams.WRAP_CONTENT,
                FrameLayout.LayoutParams.WRAP_CONTENT,
            ).apply {
                gravity = if (outgoing) Gravity.END else Gravity.START
            }
            addView(column, lp)
        }
    }
}
