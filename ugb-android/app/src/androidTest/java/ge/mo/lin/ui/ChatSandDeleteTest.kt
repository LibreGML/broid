package ge.mo.lin.ui

import android.graphics.Color
import android.graphics.drawable.GradientDrawable
import android.view.Gravity
import android.widget.FrameLayout
import android.widget.TextView
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import ge.mo.lin.feature.mine.ChatSandView
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import java.util.concurrent.CountDownLatch
import java.util.concurrent.TimeUnit
import java.util.concurrent.atomic.AtomicBoolean

@RunWith(AndroidJUnit4::class)
class ChatSandDeleteTest {
    /** 沙粒层能创建并播完；气泡同色颗粒会参与绘制。 */
    @Test
    fun sandEffectCreatesAndFinishesOverHost() {
        val latch = CountDownLatch(1)
        val finished = AtomicBoolean(false)
        InstrumentationRegistry.getInstrumentation().runOnMainSync {
            val context = InstrumentationRegistry.getInstrumentation().targetContext
            val host = FrameLayout(context).apply {
                layoutParams = FrameLayout.LayoutParams(720, 1280)
                setBackgroundColor(Color.WHITE)
            }
            // Attach to a window-like hierarchy via activity is heavy; measure/layout manually.
            host.measure(
                android.view.View.MeasureSpec.makeMeasureSpec(720, android.view.View.MeasureSpec.EXACTLY),
                android.view.View.MeasureSpec.makeMeasureSpec(1280, android.view.View.MeasureSpec.EXACTLY),
            )
            host.layout(0, 0, 720, 1280)
            val bubble = TextView(context).apply {
                text = "沙粒删除"
                setTextColor(Color.WHITE)
                gravity = Gravity.CENTER
                background = GradientDrawable().apply {
                    setColor(0xFF2B9FE8.toInt())
                    cornerRadius = 24f
                }
                layoutParams = FrameLayout.LayoutParams(280, 96).apply {
                    gravity = Gravity.CENTER
                }
            }
            host.addView(bubble)
            host.measure(
                android.view.View.MeasureSpec.makeMeasureSpec(720, android.view.View.MeasureSpec.EXACTLY),
                android.view.View.MeasureSpec.makeMeasureSpec(1280, android.view.View.MeasureSpec.EXACTLY),
            )
            host.layout(0, 0, 720, 1280)
            bubble.measure(
                android.view.View.MeasureSpec.makeMeasureSpec(280, android.view.View.MeasureSpec.EXACTLY),
                android.view.View.MeasureSpec.makeMeasureSpec(96, android.view.View.MeasureSpec.EXACTLY),
            )
            bubble.layout(220, 592, 500, 688)
            val effect = ChatSandView.create(host, bubble)
            assertNotNull("ChatSandView must snapshot the bubble", effect)
            effect!!.start(
                onSweepFinished = {},
                onFinished = {
                    finished.set(true)
                    latch.countDown()
                },
            )
        }
        assertTrue("sand animation must finish", latch.await(4, TimeUnit.SECONDS))
        assertTrue(finished.get())
    }
}
