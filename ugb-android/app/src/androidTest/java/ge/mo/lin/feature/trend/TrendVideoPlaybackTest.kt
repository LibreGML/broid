package ge.mo.lin.feature.trend

import android.app.Activity
import android.os.SystemClock
import android.os.Bundle
import android.view.View
import android.view.ViewGroup
import android.widget.FrameLayout
import android.widget.ImageView
import android.widget.LinearLayout
import android.widget.TextView
import androidx.media3.common.Player
import androidx.media3.ui.PlayerView
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import androidx.test.runner.lifecycle.ActivityLifecycleMonitorRegistry
import androidx.test.runner.lifecycle.Stage
import ge.mo.lin.MainActivity
import ge.mo.lin.R
import ge.mo.lin.common.config.ApiConfig
import ge.mo.lin.LiveTestEnv
import ge.mo.lin.common.network.NetworkModule
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.withTimeout
import org.junit.Assert.*
import org.junit.Test
import org.junit.runner.RunWith

/** Real device, real authenticated read-only feed and real public media; never posts content. */
@RunWith(AndroidJUnit4::class)
@androidx.annotation.OptIn(androidx.media3.common.util.UnstableApi::class)
class TrendVideoPlaybackTest {
    private val inst = InstrumentationRegistry.getInstrumentation()
    private fun ui(action: () -> Unit) = inst.runOnMainSync(action)
    private fun metric(key: String, ms: Long) = inst.sendStatus(2, Bundle().apply { putLong(key, ms) })
    private fun waitFor(timeout: Long = 15_000, predicate: () -> Boolean) {
        val end = SystemClock.elapsedRealtime() + timeout
        while (SystemClock.elapsedRealtime() < end) {
            var ready = false
            ui { ready = predicate() }
            if (ready) return
            Thread.sleep(60)
        }
        fail("Real video condition timed out after $timeout ms")
    }
    private inline fun <reified T : Activity> resumed(): T? =
        ActivityLifecycleMonitorRegistry.getInstance().getActivitiesInStage(Stage.RESUMED).filterIsInstance<T>().firstOrNull()

    private fun main(): MainActivity {
        android.os.ParcelFileDescriptor.AutoCloseInputStream(inst.uiAutomation.executeShellCommand(
            "am start -W -n ge.mo.lin/.SplashActivity")).use { it.readBytes() }
        var main: MainActivity? = null
        waitFor(10_000) { main = resumed(); main != null }
        return main!!
    }

    @Test fun realPhoneVideoTransferTiming() {
        LiveTestEnv.requireStagingBase()
        main()
        val attachment = runBlocking { withTimeout(15_000) {
            NetworkModule.api.trends().data.items.asSequence()
                .mapNotNull { TrendMedia.video(TrendMedia.remoteUrls(it.mediaJson, ApiConfig.baseUrl)) }.first { it.posterUrl == null }
        } }
        val url = TrendVideoFrames.source(attachment.videoUrl)!!.toString()
        val start = SystemClock.elapsedRealtime()
        val request = okhttp3.Request.Builder().url(url).header("Range", "bytes=0-1048575").build()
        NetworkModule.mediaReadClient.newCall(request).execute().use { response ->
            assertEquals(206, response.code)
            metric("UGB_VIDEO_RANGE_HEADERS_MS", SystemClock.elapsedRealtime() - start)
            val total = response.header("Content-Range")!!.substringAfterLast('/').toLong()
            val bytes = response.body!!.bytes().size
            assertEquals(minOf(1_048_576L, total).toInt(), bytes)
            metric("UGB_VIDEO_RANGE_BYTES", bytes.toLong())
            metric("UGB_VIDEO_RANGE_BODY_MS", SystemClock.elapsedRealtime() - start)
        }
    }

    @Test fun realLegacyPosterFirstFrameSeekAndRecreation() {
        LiveTestEnv.requireStagingBase()
        val main = main()
        val attachment = runBlocking { withTimeout(15_000) {
            NetworkModule.api.trends().data.items.asSequence()
                .mapNotNull { TrendMedia.video(TrendMedia.remoteUrls(it.mediaJson, ApiConfig.baseUrl)) }.first { it.posterUrl == null }
        } }
        val parent = LinearLayout(main).apply { orientation = LinearLayout.VERTICAL }
        val posterStart = SystemClock.elapsedRealtime()
        ui {
            main.addContentView(parent, FrameLayout.LayoutParams(-1, -2).apply { topMargin = 350 })
            assertTrue(TrendVideoUi.bind(parent, listOfNotNull(attachment.videoUrl, attachment.posterUrl)))
            assertEquals(View.VISIBLE, parent.findViewById<View>(R.id.videoCoverLoading).visibility)
        }
        try {
            waitFor(20_000) { parent.findViewById<View>(R.id.videoCoverLoading).visibility == View.GONE }
            ui {
                assertEquals(View.VISIBLE, parent.findViewById<View>(R.id.videoCoverPlay).visibility)
                val tile = parent.getChildAt(0) as FrameLayout
                assertNotNull((tile.getChildAt(0) as ImageView).drawable)
                assertTrue((tile.getChildAt(tile.childCount - 1) as TextView).text.toString().startsWith("视频 ·"))
            }
            metric("UGB_VIDEO_POSTER_READY_MS", SystemClock.elapsedRealtime() - posterStart)
        } finally { ui { (parent.parent as? ViewGroup)?.removeView(parent) } }

        var activity: TrendVideoPlayerActivity? = null
        val playStart = SystemClock.elapsedRealtime()
        ui { TrendVideoPlayerActivity.start(main, attachment.videoUrl, attachment.posterUrl) }
        waitFor { activity = resumed(); activity?.firstFrameElapsedMs != null }
        val first = activity!!
        waitFor {
            first.findViewById<View>(R.id.videoPlayerLoading).visibility == View.GONE &&
                first.findViewById<PlayerView>(R.id.videoPlayerView).player?.isPlaying == true
        }
        metric("UGB_VIDEO_PLAYING_MS", SystemClock.elapsedRealtime() - playStart)
        var seekTarget = 0L
        ui {
            metric("UGB_VIDEO_FIRST_FRAME_MS", first.firstFrameElapsedMs!!)
            assertEquals(View.GONE, first.findViewById<View>(R.id.videoPlayerLoading).visibility)
            val player = first.findViewById<PlayerView>(R.id.videoPlayerView).player!!
            assertTrue(player.duration > 0)
            // Pause so a sub-two-second real clip cannot finish between polls.
            player.pause()
            seekTarget = (player.duration / 2).coerceAtMost(2_000)
            player.seekTo(seekTarget)
        }
        var seekState = ""
        try {
            waitFor(10_000) {
                val p = first.findViewById<PlayerView>(R.id.videoPlayerView).player!!
                seekState = "target=$seekTarget position=${p.currentPosition} state=${p.playbackState} seekable=${p.isCurrentMediaItemSeekable} duration=${p.duration} buffered=${p.bufferedPosition} loading=${p.isLoading} bufferMs=${p.totalBufferedDuration}"
                p.playbackState == Player.STATE_READY && kotlin.math.abs(p.currentPosition - seekTarget) < 100
            }
        } catch (error: AssertionError) { fail("Seek did not settle: $seekState") }
        ui { first.recreate() }
        waitFor { activity = resumed(); activity !== first && activity?.firstFrameElapsedMs != null }
        val restored = activity!!
        ui {
            val p = restored.findViewById<PlayerView>(R.id.videoPlayerView).player!!
            assertFalse(p.playWhenReady)
            assertTrue(kotlin.math.abs(p.currentPosition - seekTarget) < 100)
            restored.findViewById<View>(R.id.videoPlayerQuality).performClick()
        }
        waitFor {
            val uri = restored.findViewById<PlayerView>(R.id.videoPlayerView).player?.currentMediaItem?.localConfiguration?.uri
            uri != null && uri.getQueryParameter("ugb_stream") == null
        }
        ui { restored.findViewById<View>(R.id.videoPlayerQuality).performClick() }
        waitFor {
            val p = restored.findViewById<PlayerView>(R.id.videoPlayerView).player
            p?.currentMediaItem?.localConfiguration?.uri?.getQueryParameter("ugb_stream") == "1" &&
                p.playbackState == Player.STATE_READY
        }
        ui {
            restored.finish()
        }
        waitFor { restored.isDestroyed }
        ui { assertNull(restored.findViewById<PlayerView>(R.id.videoPlayerView).player) }
    }

    @Test fun missingRemoteVideoStopsSpinnerAndOffersRetry() {
        LiveTestEnv.requireStagingBase()
        val main = main()
        ui { TrendVideoPlayerActivity.start(main, ApiConfig.baseUrl.trimEnd('/') +
            "/api/ugb/media/file/trend/video-smoke-missing.mp4") }
        var activity: TrendVideoPlayerActivity? = null
        waitFor { activity = resumed(); activity?.findViewById<View>(R.id.videoPlayerError)?.visibility == View.VISIBLE }
        ui {
            assertEquals(View.GONE, activity!!.findViewById<View>(R.id.videoPlayerLoading).visibility)
            assertTrue(activity!!.findViewById<TextView>(R.id.videoPlayerError).text.contains("重试"))
            activity!!.finish()
        }
    }
}
