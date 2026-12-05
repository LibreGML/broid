package ge.mo.lin.security

import android.app.Activity
import android.content.ComponentName
import android.content.Intent
import android.os.Build
import android.os.Handler
import android.os.Looper
import android.os.SystemClock
import android.view.View
import android.view.ViewGroup
import android.view.WindowManager
import android.webkit.WebView
import android.widget.TextView
import androidx.core.content.FileProvider
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import androidx.test.runner.lifecycle.ActivityLifecycleCallback
import androidx.test.runner.lifecycle.ActivityLifecycleMonitorRegistry
import androidx.test.runner.lifecycle.Stage
import ge.mo.lin.LiveTestEnv
import ge.mo.lin.R
import ge.mo.lin.common.media.ShareableMediaCache
import ge.mo.lin.feature.message.NoticeDetailActivity
import ge.mo.lin.feature.web.WebViewActivity
import org.junit.Assert.*
import org.junit.Test
import org.junit.runner.RunWith
import java.io.File
import java.util.UUID
import java.util.Collections
import java.util.concurrent.ConcurrentHashMap
import java.util.concurrent.CountDownLatch
import java.util.concurrent.TimeUnit
import java.util.concurrent.atomic.AtomicBoolean
import java.util.concurrent.atomic.AtomicReference

/** Run on the selected physical device; no credentials, payments or content writes. */
@RunWith(AndroidJUnit4::class)
class CPlatformSecurityTest {
    companion object {
        // At most one guard per UI test; retained until DESTROYED or test process exit.
        private val pendingGuards = Collections.newSetFromMap(ConcurrentHashMap<ActivityLifecycleCallback, Boolean>())
    }
    private val context get() = InstrumentationRegistry.getInstrumentation().targetContext
    private val mainHandler = if (Build.VERSION.SDK_INT >= 28) {
        Handler.createAsync(Looper.getMainLooper())
    } else {
        Handler(Looper.getMainLooper())
    }

    @Test fun noticeDisplaysLiteralMarkupAndNewlinesWithoutWebView() {
        val literal = "第一行\n<script>window.UGB.walletMeJson()</script>\n<img src=x onerror=alert(1)>"
        val intent = Intent(context, NoticeDetailActivity::class.java)
            .putExtra("noticeTitle", "公告 <b>标题</b>")
            .putExtra("noticeTime", "2026-10-14 16:00")
            .putExtra("noticeContent", literal)
        withActivity(NoticeDetailActivity::class.java, intent) { activity ->
            onMain {
                assertEquals("公告 <b>标题</b>", activity.findViewById<TextView>(R.id.noticeTitle).text.toString())
                assertEquals("2026-10-14 16:00", activity.findViewById<TextView>(R.id.noticeTime).text.toString())
                assertEquals(literal, activity.findViewById<TextView>(R.id.noticeContent).text.toString())
                assertFalse(containsWebView(activity.window.decorView))
                assertEquals(0, activity.window.attributes.flags and WindowManager.LayoutParams.FLAG_SECURE)
            }
        }
    }

    @Test fun actualProviderSharesOnlyDedicatedMediaDirectory() {
        val media = ShareableMediaCache.create(context.cacheDir, "security_smoke", ".jpg")
        val outside = File.createTempFile("security_smoke_outside_", ".jpg", context.cacheDir)
        try {
            assertEquals("ge.mo.lin.fileprovider", FileProvider.getUriForFile(context, "ge.mo.lin.fileprovider", media).authority)
            assertThrows(IllegalArgumentException::class.java) {
                FileProvider.getUriForFile(context, "ge.mo.lin.fileprovider", outside)
            }
        } finally {
            media.delete()
            outside.delete()
        }
    }

    @Test fun installedSdkListsAndNoticeDetailAreNotExported() {
        listOf(
            "com.trtc.uikit.livekit.livestream.VideoLiveListActivity",
            "com.trtc.uikit.livekit.voiceroom.VoiceRoomListActivity",
            NoticeDetailActivity::class.java.name,
        ).forEach { name ->
            @Suppress("DEPRECATION")
            val info = context.packageManager.getActivityInfo(ComponentName(context.packageName, name), 0)
            assertFalse(name, info.exported)
        }
    }

    @Test fun localReadOnlyPageCannotSpendAndSrcdocCannotExecute() {
        val intent = Intent(context, WebViewActivity::class.java)
            .putExtra(WebViewActivity.EXTRA_URL, "file:///android_asset/h5/privacy.html")
        withActivity(WebViewActivity::class.java, intent) { activity ->
            awaitDocument(activity)
            assertEquals("true", javascript(activity,
                "!!document.querySelector('meta[http-equiv=\"Content-Security-Policy\"]')"))
            assertEquals("true", javascript(activity,
                "!!JSON.parse(UGB.walletMeJson()).error && typeof UGB.vipPurchaseJson === 'undefined'"))
            javascript(activity, """
                (function(){
                  window.__securityFramePwn='blocked';
                  var f=document.createElement('iframe');
                  f.srcdoc='<script>parent.__securityFramePwn="executed";</'+'script>';
                  document.body.appendChild(f);
                  return true;
                })()
            """.trimIndent())
            android.os.SystemClock.sleep(1000)
            assertEquals("\"blocked\"", javascript(activity, "window.__securityFramePwn"))
        }
        // A business page must keep its approved scripts while rejecting injected
        // scripts too; a no-script privacy page alone cannot verify that boundary.
        val mallIntent = Intent(context, WebViewActivity::class.java)
            .putExtra(WebViewActivity.EXTRA_URL, "file:///android_asset/h5/mall.html")
        withActivity(WebViewActivity::class.java, mallIntent) { activity ->
            awaitDocument(activity)
            assertEquals("true", javascript(activity,
                "typeof loadCatalog === 'function' && typeof openBuy === 'function'"))
            javascript(activity, """
                (function(){
                  window.__securityInjected='blocked';
                  var s=document.createElement('script');
                  s.textContent='window.__securityInjected="executed";';
                  document.body.appendChild(s);
                  var f=document.createElement('iframe');
                  f.srcdoc='<script>parent.__securityInjected="executed";</'+'script>';
                  document.body.appendChild(f);
                  return true;
                })()
            """.trimIndent())
            SystemClock.sleep(1000)
            assertEquals("\"blocked\"", javascript(activity, "window.__securityInjected"))
        }
    }

    @Test fun remoteHttpsReadinessLoadsWithoutNativeBridge() {
        // 不再写死生产域名：基址来自 staging 参数，缺参数/指向生产直接失败（#41）。
        val base = LiveTestEnv.requireStagingBase()
        val intent = Intent(context, WebViewActivity::class.java)
            .putExtra(WebViewActivity.EXTRA_URL, "$base/ready")
        withActivity(WebViewActivity::class.java, intent) { activity ->
            val deadline = SystemClock.elapsedRealtime() + 25000
            var ready = false
            while (!ready && SystemClock.elapsedRealtime() < deadline) {
                ready = javascript(activity, "(function(){try{return JSON.parse(document.body.innerText).data.status === 'ready';}catch(e){return false;}})()", deadline) == "true"
                if (!ready) SystemClock.sleep(minOf(250L, remaining(deadline)))
            }
            assertTrue("remote HTTPS /ready must actually render", ready)
            assertEquals("\"undefined\"", javascript(activity, "typeof window.UGB"))
        }
    }

    private fun awaitDocument(activity: WebViewActivity) {
        val deadline = SystemClock.elapsedRealtime() + 10000
        while (SystemClock.elapsedRealtime() < deadline) {
            if (javascript(activity, "document.readyState === 'complete' && !!document.body && document.body.innerText.length > 10", deadline) == "true") return
            SystemClock.sleep(minOf(100L, remaining(deadline)))
        }
        fail("local document did not render")
    }

    private fun javascript(
        activity: WebViewActivity,
        script: String,
        deadline: Long = SystemClock.elapsedRealtime() + 5000,
    ): String {
        val latch = CountDownLatch(1)
        val value = AtomicReference("")
        onMain(deadline) {
            activity.findViewById<WebView>(R.id.webView).evaluateJavascript(script) {
                value.set(it)
                latch.countDown()
            }
        }
        assertTrue("WebView callback timed out", latch.await(remaining(deadline), TimeUnit.MILLISECONDS))
        return value.get()
    }

    /** Never wait for global UI idle: live blur/video may render continuously. */
    private fun <T> onMain(deadline: Long = SystemClock.elapsedRealtime() + 5000, block: () -> T): T {
        check(Looper.myLooper() != Looper.getMainLooper()) { "Test must run off the main thread" }
        val done = CountDownLatch(1)
        val expired = AtomicBoolean(false)
        val result = AtomicReference<Result<T>>()
        val work = Runnable {
            if (!expired.get()) {
                try {
                    result.set(runCatching(block))
                } finally {
                    done.countDown()
                }
            }
        }
        check(mainHandler.post(work)) { "Main looper rejected test action" }
        if (!done.await(minOf(5000L, remaining(deadline)), TimeUnit.MILLISECONDS)) {
            expired.set(true)
            mainHandler.removeCallbacks(work)
            throw AssertionError("Main-thread test action timed out")
        }
        return result.get().getOrThrow()
    }

    private fun remaining(deadline: Long): Long = (deadline - SystemClock.elapsedRealtime()).coerceAtLeast(0)

    private fun <T : Activity> withActivity(type: Class<T>, intent: Intent, block: (T) -> Unit) {
        val marker = UUID.randomUUID().toString()
        val markerKey = "ge.mo.lin.security.TEST_INSTANCE"
        val resumed = CountDownLatch(1)
        val destroyed = CountDownLatch(1)
        val instance = AtomicReference<T>()
        val closing = AtomicBoolean(false)
        val launchRequested = AtomicBoolean(false)
        val monitor = ActivityLifecycleMonitorRegistry.getInstance()
        lateinit var callback: ActivityLifecycleCallback
        callback = ActivityLifecycleCallback { activity, stage ->
            if (activity.javaClass == type && activity.intent.getStringExtra(markerKey) == marker) {
                instance.set(type.cast(activity))
                if (closing.get() && stage != Stage.DESTROYED) activity.finish()
                if (stage == Stage.RESUMED && !activity.isFinishing && !activity.isDestroyed) resumed.countDown()
                if (stage == Stage.DESTROYED) {
                    destroyed.countDown()
                    if (closing.get()) {
                        instance.set(null)
                        mainHandler.post {
                            monitor.removeLifecycleCallback(callback)
                            pendingGuards.remove(callback)
                        }
                    }
                }
            }
        }
        var failure: Throwable? = null
        try {
            onMain {
                pendingGuards.add(callback)
                monitor.addLifecycleCallback(callback)
                launchRequested.set(true)
                context.startActivity(Intent(intent).putExtra(markerKey, marker).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK))
            }
            assertTrue("Target Activity did not resume within 10 seconds", resumed.await(10, TimeUnit.SECONDS))
            block(checkNotNull(instance.get()))
        } catch (error: Throwable) {
            failure = error
            throw error
        } finally {
            closing.set(true)
            try {
                onMain { instance.get()?.takeUnless { it.isDestroyed }?.finish() }
                if (instance.get() != null) {
                    assertTrue("Target Activity did not finish within 5 seconds", destroyed.await(5, TimeUnit.SECONDS))
                }
            } catch (cleanup: Throwable) {
                if (failure != null) failure.addSuppressed(cleanup) else {
                    failure = cleanup
                    throw cleanup
                }
            } finally {
                try {
                    onMain {
                        // Keep the closing guard for a delayed launch until its real
                        // DESTROYED event (or instrumentation process termination).
                        if (!launchRequested.get() || destroyed.count == 0L) {
                            monitor.removeLifecycleCallback(callback)
                            pendingGuards.remove(callback)
                            instance.set(null)
                        }
                    }
                } catch (cleanup: Throwable) {
                    if (failure != null) failure.addSuppressed(cleanup) else throw cleanup
                }
            }
        }
    }

    private fun containsWebView(view: View): Boolean = view is WebView ||
        (view is ViewGroup && (0 until view.childCount).any { containsWebView(view.getChildAt(it)) })
}
