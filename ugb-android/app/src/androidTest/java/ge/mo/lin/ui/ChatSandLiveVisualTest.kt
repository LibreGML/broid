package ge.mo.lin.ui

import android.graphics.Bitmap
import android.graphics.Color
import android.graphics.drawable.GradientDrawable
import android.os.Environment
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
 * 真机：先抽沙粒再摘掉气泡（不占位），中段帧须含气泡同色颗粒。
 */
@RunWith(AndroidJUnit4::class)
class ChatSandLiveVisualTest {
    @Test
    fun midFlightSandHasBubbleColorAfterBubbleRemoved() {
        val midLatch = CountDownLatch(1)
        val endLatch = CountDownLatch(1)
        val midBlue = AtomicInteger(0)
        InstrumentationRegistry.getInstrumentation().runOnMainSync {
            val context = InstrumentationRegistry.getInstrumentation().targetContext
            val host = FrameLayout(context)
            host.measure(
                android.view.View.MeasureSpec.makeMeasureSpec(720, android.view.View.MeasureSpec.EXACTLY),
                android.view.View.MeasureSpec.makeMeasureSpec(1280, android.view.View.MeasureSpec.EXACTLY),
            )
            host.layout(0, 0, 720, 1280)
            val bubble = TextView(context).apply {
                text = "删除沙粒"
                setTextColor(Color.WHITE)
                gravity = Gravity.CENTER
                background = GradientDrawable().apply {
                    setColor(0xFF2B9FE8.toInt())
                    cornerRadius = 28f
                }
            }
            host.addView(bubble, FrameLayout.LayoutParams(300, 110).apply {
                leftMargin = 200
                topMargin = 520
            })
            host.measure(
                android.view.View.MeasureSpec.makeMeasureSpec(720, android.view.View.MeasureSpec.EXACTLY),
                android.view.View.MeasureSpec.makeMeasureSpec(1280, android.view.View.MeasureSpec.EXACTLY),
            )
            host.layout(0, 0, 720, 1280)
            bubble.layout(200, 520, 500, 630)
            val effect = requireNotNull(ChatSandView.create(host, bubble))
            // 立刻移除气泡 → 列表语义上不占位
            host.removeView(bubble)
            effect.start(onSweepFinished = {}, onFinished = { endLatch.countDown() })
            android.os.Handler(android.os.Looper.getMainLooper()).postDelayed({
                // 未挂窗时 effect 宽高可能为 0，按 source 区域强制量测再画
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
                var blue = 0
                val step = 3
                var y = 0
                while (y < h) {
                    var x = 0
                    while (x < w) {
                        val p = bmp.getPixel(x, y)
                        if (Color.alpha(p) > 160) {
                            val r = Color.red(p)
                            val g = Color.green(p)
                            val b = Color.blue(p)
                            if (b > 150 && b > r + 20 && g in 90..230) blue++
                        }
                        x += step
                    }
                    y += step
                }
                midBlue.set(blue)
                val dir = context.getExternalFilesDir(Environment.DIRECTORY_PICTURES)
                if (dir != null) {
                    FileOutputStream(File(dir, "sand-mid.png")).use {
                        bmp.compress(Bitmap.CompressFormat.PNG, 100, it)
                    }
                }
                bmp.recycle()
                midLatch.countDown()
            }, 500L)
        }
        assertTrue("mid frame", midLatch.await(5, TimeUnit.SECONDS))
        assertTrue("expect blue sand grains, got=${midBlue.get()}", midBlue.get() > 20)
        assertTrue("finished", endLatch.await(4, TimeUnit.SECONDS))
    }
}
