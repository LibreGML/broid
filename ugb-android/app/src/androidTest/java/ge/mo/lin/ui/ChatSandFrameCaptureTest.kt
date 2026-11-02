package ge.mo.lin.ui

import android.graphics.Bitmap
import android.graphics.Color
import android.graphics.drawable.GradientDrawable
import android.os.Environment
import android.os.Handler
import android.os.Looper
import android.view.Gravity
import android.widget.FrameLayout
import android.widget.TextView
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import ge.mo.lin.feature.mine.ChatSandView
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import java.io.File
import java.io.FileOutputStream
import java.util.concurrent.CountDownLatch
import java.util.concurrent.TimeUnit
import java.util.concurrent.atomic.AtomicInteger

/**
 * 真机逐帧：气泡移除后沙粒层仍应画出同色颗粒并向右扩散。
 * 输出 f0/f200/f500/f900/f1400.png 到外部 Pictures。
 */
@RunWith(AndroidJUnit4::class)
class ChatSandFrameCaptureTest {
    @Test
    fun captureWindFramesAfterBubbleRemoved() {
        val done = CountDownLatch(1)
        val midGrains = AtomicInteger(0)
        InstrumentationRegistry.getInstrumentation().runOnMainSync {
            val context = InstrumentationRegistry.getInstrumentation().targetContext
            val host = FrameLayout(context)
            host.measure(
                android.view.View.MeasureSpec.makeMeasureSpec(720, android.view.View.MeasureSpec.EXACTLY),
                android.view.View.MeasureSpec.makeMeasureSpec(1280, android.view.View.MeasureSpec.EXACTLY),
            )
            host.layout(0, 0, 720, 1280)
            val bubble = TextView(context).apply {
                text = "沙粒随风"
                setTextColor(Color.WHITE)
                gravity = Gravity.CENTER
                textSize = 18f
                background = GradientDrawable().apply {
                    setColor(0xFF7B6CFF.toInt())
                    cornerRadius = 28f
                }
            }
            host.addView(bubble, FrameLayout.LayoutParams(320, 120).apply {
                leftMargin = 280
                topMargin = 520
            })
            host.measure(
                android.view.View.MeasureSpec.makeMeasureSpec(720, android.view.View.MeasureSpec.EXACTLY),
                android.view.View.MeasureSpec.makeMeasureSpec(1280, android.view.View.MeasureSpec.EXACTLY),
            )
            host.layout(0, 0, 720, 1280)
            bubble.layout(280, 520, 600, 640)

            val effect = requireNotNull(ChatSandView.create(host, bubble))
            host.removeView(bubble) // 模拟列表立刻塌陷、不占位
            effect.start(onSweepFinished = {}, onFinished = { done.countDown() })

            val dir = context.getExternalFilesDir(Environment.DIRECTORY_PICTURES)!!
            val handler = Handler(Looper.getMainLooper())
            fun snap(name: String, checkGrains: Boolean = false) {
                if (effect.width <= 0 || effect.height <= 0) {
                    effect.measure(
                        android.view.View.MeasureSpec.makeMeasureSpec(720, android.view.View.MeasureSpec.EXACTLY),
                        android.view.View.MeasureSpec.makeMeasureSpec(1280, android.view.View.MeasureSpec.EXACTLY),
                    )
                    effect.layout(0, 0, 720, 1280)
                }
                val w = effect.width.coerceAtLeast(1)
                val h = effect.height.coerceAtLeast(1)
                val bmp = Bitmap.createBitmap(w, h, Bitmap.Config.ARGB_8888)
                effect.draw(android.graphics.Canvas(bmp))
                FileOutputStream(File(dir, name)).use {
                    bmp.compress(Bitmap.CompressFormat.PNG, 100, it)
                }
                if (checkGrains) {
                    var purple = 0
                    var rightish = 0
                    val step = 2
                    var y = 0
                    while (y < h) {
                        var x = 0
                        while (x < w) {
                            val p = bmp.getPixel(x, y)
                            if (Color.alpha(p) > 140) {
                                val r = Color.red(p)
                                val g = Color.green(p)
                                val b = Color.blue(p)
                                // 主题紫 #7B6CFF
                                if (b > 180 && r in 90..160 && g in 80..140) {
                                    purple++
                                    if (x > 600) rightish++
                                }
                            }
                            x += step
                        }
                        y += step
                    }
                    midGrains.set(purple)
                    File(dir, "grain-stats.txt").writeText("purple=$purple rightish=$rightish")
                }
                bmp.recycle()
            }

            snap("sand-f0.png")
            handler.postDelayed({ snap("sand-f200.png") }, 200)
            handler.postDelayed({ snap("sand-f500.png", checkGrains = true) }, 500)
            handler.postDelayed({ snap("sand-f900.png") }, 900)
            handler.postDelayed({ snap("sand-f1400.png") }, 1400)
        }
        assertTrue("animation finished", done.await(5, TimeUnit.SECONDS))
        // 等最后一帧写完
        Thread.sleep(200)
        assertTrue("mid frame must show purple sand grains, got=${midGrains.get()}", midGrains.get() > 30)
    }
}
