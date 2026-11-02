package ge.mo.lin.feature.trend

import android.content.Context
import android.content.Intent
import android.content.res.ColorStateList
import android.graphics.Color
import android.os.Bundle
import android.os.Handler
import android.os.Looper
import android.os.SystemClock
import android.util.Log
import android.view.Gravity
import android.view.View
import android.view.ViewGroup
import android.widget.FrameLayout
import android.widget.ImageView
import android.widget.ProgressBar
import android.widget.TextView
import androidx.appcompat.app.AppCompatActivity
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.updatePadding
import androidx.lifecycle.lifecycleScope
import androidx.media3.common.AudioAttributes
import androidx.media3.common.C
import androidx.media3.common.MediaItem
import androidx.media3.common.PlaybackException
import androidx.media3.common.Player
import androidx.media3.common.util.UnstableApi
import androidx.media3.datasource.DefaultDataSource
import androidx.media3.datasource.HttpDataSource
import androidx.media3.datasource.okhttp.OkHttpDataSource
import androidx.media3.exoplayer.DefaultLoadControl
import androidx.media3.exoplayer.ExoPlayer
import androidx.media3.exoplayer.source.DefaultMediaSourceFactory
import androidx.media3.exoplayer.upstream.DefaultLoadErrorHandlingPolicy
import androidx.media3.ui.AspectRatioFrameLayout
import androidx.media3.ui.PlayerView
import coil.load
import ge.mo.lin.BuildConfig
import ge.mo.lin.R
import ge.mo.lin.common.config.ApiConfig
import ge.mo.lin.common.network.NetworkModule
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import java.util.concurrent.TimeUnit

/** Progressive ranged playback: prepare asynchronously and expose actual buffering/first-frame state. */
@androidx.annotation.OptIn(UnstableApi::class)
class TrendVideoPlayerActivity : AppCompatActivity() {
    private lateinit var video: PlayerView
    private lateinit var poster: ImageView
    private lateinit var loading: ProgressBar
    private lateinit var status: TextView
    private lateinit var message: TextView
    private lateinit var quality: TextView
    private var player: ExoPlayer? = null
    private var source = ""
    private var fallback: String? = null
    private var loadJob: Job? = null
    private var position = 0L
    private var shouldPlay = true
    private var foreground = false
    private var failed = false
    private var rendered = false
    private var allowSelectedContent = false
    private var streaming = true
    private var loadStarted = 0L
    internal var firstFrameElapsedMs: Long? = null
        private set
    private val handler = Handler(Looper.getMainLooper())
    private var watchdogArmed = false
    private val watchdog = Runnable { showError("视频加载超时，请检查网络后点击重试") }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        allowSelectedContent = intent.getBooleanExtra("selected_content_allowed", false)
        source = savedInstanceState?.getString("source") ?: intent.getStringExtra("video_url").orEmpty()
        fallback = intent.getStringExtra("fallback_url")?.takeIf { TrendVideoFrames.source(it)?.scheme == "https" }
        if (TrendVideoFrames.source(source, allowSelectedContent) == null) { finish(); return }
        position = savedInstanceState?.getLong("position") ?: 0L
        shouldPlay = savedInstanceState?.getBoolean("playing") ?: true
        streaming = savedInstanceState?.getBoolean("streaming") ?: true
        val density = resources.displayMetrics.density
        fun dp(value: Int) = (value * density).toInt()
        val root = FrameLayout(this).apply { setBackgroundColor(Color.BLACK) }
        video = PlayerView(this).apply {
            id = R.id.videoPlayerView
            resizeMode = AspectRatioFrameLayout.RESIZE_MODE_FIT
            setShowBuffering(PlayerView.SHOW_BUFFERING_NEVER)
            setKeepContentOnPlayerReset(true)
            controllerAutoShow = false
        }
        root.addView(video, FrameLayout.LayoutParams(-1, -1, Gravity.CENTER))
        poster = ImageView(this).apply { scaleType = ImageView.ScaleType.FIT_CENTER; visibility = View.GONE }
        root.addView(poster, FrameLayout.LayoutParams(-1, -1))
        intent.getStringExtra("poster_url")?.let { TrendMediaSourcePolicy.remote(it, ApiConfig.baseUrl) }?.let {
            poster.visibility = View.VISIBLE
            poster.load(it) { allowHardware(false) }
        }
        loading = ProgressBar(this).apply {
            id = R.id.videoPlayerLoading
            indeterminateTintList = ColorStateList.valueOf(0xFFE1D1FF.toInt())
            contentDescription = "视频正在加载"
        }
        root.addView(loading, FrameLayout.LayoutParams(dp(36), dp(36), Gravity.CENTER))
        status = TextView(this).apply {
            id = R.id.videoPlayerStatus
            setTextColor(Color.WHITE); gravity = Gravity.CENTER; textSize = 14f
            setPadding(dp(16), 0, dp(16), 0)
        }
        root.addView(status, FrameLayout.LayoutParams(-1, dp(40), Gravity.CENTER).apply { topMargin = dp(84) })
        message = TextView(this).apply {
            id = R.id.videoPlayerError
            setTextColor(Color.WHITE); textSize = 16f; gravity = Gravity.CENTER
            setPadding(dp(24), dp(20), dp(24), dp(20)); visibility = View.GONE
        }
        root.addView(message, FrameLayout.LayoutParams(-1, -2, Gravity.CENTER))
        root.addView(TextView(this).apply {
            text = "‹ 返回"; textSize = 18f; setTextColor(Color.WHITE)
            setPadding(dp(20), dp(14), dp(20), dp(14))
            setOnClickListener { finish() }
        }, FrameLayout.LayoutParams(-2, -2, Gravity.TOP or Gravity.START))
        quality = TextView(this).apply {
            id = R.id.videoPlayerQuality
            setTextColor(Color.WHITE); textSize = 14f; gravity = Gravity.CENTER
            setPadding(dp(16), dp(10), dp(16), dp(10))
            background = android.graphics.drawable.GradientDrawable().apply { setColor(0x443D3647); cornerRadius = dp(22).toFloat() }
            setOnClickListener {
                player?.let {
                    position = if (it.playbackState == Player.STATE_ENDED) 0 else it.currentPosition.coerceAtLeast(0)
                    shouldPlay = it.playWhenReady
                }
                streaming = !streaming
                load()
            }
        }
        root.addView(quality, FrameLayout.LayoutParams(-2, -2, Gravity.TOP or Gravity.END).apply { topMargin = dp(10); marginEnd = dp(16) })
        ViewCompat.setOnApplyWindowInsetsListener(root) { view, insets ->
            val bars = insets.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout())
            view.updatePadding(top = bars.top, bottom = bars.bottom)
            insets
        }
        setContentView(root)
        message.setOnClickListener {
            if (fallback != null && source != fallback) { source = fallback!!; position = 0 }
            shouldPlay = true
            load()
        }
    }

    private fun load() {
        loadJob?.cancel(); cancelWatchdog(); releasePlayer()
        failed = false; rendered = false; firstFrameElapsedMs = null
        loadStarted = SystemClock.elapsedRealtime()
        message.visibility = View.GONE; loading.visibility = View.VISIBLE; status.visibility = View.VISIBLE
        poster.visibility = if (poster.drawable != null) View.VISIBLE else View.GONE
        status.text = "正在加载视频…"
        val remoteOriginal = TrendMediaSourcePolicy.original(source, ApiConfig.baseUrl)
        val remoteStream = TrendMediaSourcePolicy.stream(source, ApiConfig.baseUrl)
        quality.visibility = if (remoteOriginal != null && remoteOriginal != remoteStream) View.VISIBLE else View.GONE
        quality.text = if (streaming) "切换原画" else "切换流畅"
        loadJob = lifecycleScope.launch {
            try {
                val playable = TrendVideoFrames.source(source, allowSelectedContent, streaming) ?: error("视频地址无效")
                if (playable.scheme == "content") withContext(Dispatchers.IO) {
                    check(!playable.authority.isNullOrBlank()) { "视频来源无效" }
                    check(contentResolver.getType(playable)?.startsWith("video/") == true) { "所选文件不是视频" }
                    contentResolver.openFileDescriptor(playable, "r")?.use { } ?: error("本地视频不可读")
                }
                // Reuse TLS and private-media origin/session rules. A stream has no whole-file
                // call deadline; socket timeouts and the visible startup watchdog remain bounded.
                val http = NetworkModule.mediaReadClient.newBuilder().followSslRedirects(false)
                    .connectTimeout(8, TimeUnit.SECONDS).readTimeout(12, TimeUnit.SECONDS)
                    .callTimeout(0, TimeUnit.SECONDS).build()
                val data = DefaultDataSource.Factory(this@TrendVideoPlayerActivity, OkHttpDataSource.Factory(http))
                val media = DefaultMediaSourceFactory(data).setLoadErrorHandlingPolicy(DefaultLoadErrorHandlingPolicy(1))
                val buffers = DefaultLoadControl.Builder().setBufferDurationsMs(5_000, 20_000, 400, 900)
                    .setTargetBufferBytes(12 * 1024 * 1024).build()
                val current = ExoPlayer.Builder(this@TrendVideoPlayerActivity).setMediaSourceFactory(media)
                    .setLoadControl(buffers).build()
                player = current
                video.player = current
                current.setAudioAttributes(AudioAttributes.Builder().setUsage(C.USAGE_MEDIA)
                    .setContentType(C.AUDIO_CONTENT_TYPE_MOVIE).build(), true)
                current.addListener(object : Player.Listener {
                    override fun onPlaybackStateChanged(playbackState: Int) {
                        if (player !== current || failed) return
                        if (playbackState == Player.STATE_ENDED) { shouldPlay = false; position = 0 }
                        updateLoading()
                    }
                    override fun onRenderedFirstFrame() {
                        if (player !== current || failed) return
                        if (!rendered) {
                            firstFrameElapsedMs = SystemClock.elapsedRealtime() - loadStarted
                            if (BuildConfig.DEBUG) Log.d("UGBVideoTiming", "firstFrameMs=$firstFrameElapsedMs")
                        }
                        rendered = true; poster.visibility = View.GONE
                        video.contentDescription = "视频已开始播放"
                        updateLoading()
                    }
                    override fun onPlayerError(error: PlaybackException) {
                        if (player !== current) return
                        val unavailable = generateSequence<Throwable>(error) { it.cause }
                            .filterIsInstance<HttpDataSource.InvalidResponseCodeException>().any { it.responseCode == 503 }
                        if (streaming && remoteOriginal != null && remoteOriginal != remoteStream && unavailable) {
                            streaming = false
                            position = current.currentPosition.coerceAtLeast(0)
                            load()
                            return
                        }
                        Log.w("TrendVideoPlayer", "playback_error=${error.errorCodeName}")
                        showError(if (fallback != null && source != fallback) "本地视频暂时无法播放，点击尝试已上传视频"
                            else "视频加载失败，请检查网络后点击重试")
                    }
                })
                current.setMediaItem(MediaItem.fromUri(playable), position)
                current.playWhenReady = shouldPlay && foreground
                current.prepare()
                updateLoading()
            } catch (failure: Throwable) {
                if (failure is CancellationException) throw failure
                showError(if (fallback != null && source != fallback) "本地视频已不可读，点击播放已上传视频"
                    else "视频读取失败，请检查网络后点击重试")
            }
        }
    }

    private fun updateLoading() {
        val current = player ?: return
        if (failed) return
        val waiting = current.playbackState == Player.STATE_BUFFERING ||
            (!rendered && current.playbackState != Player.STATE_ENDED)
        loading.visibility = if (waiting) View.VISIBLE else View.GONE
        status.visibility = if (waiting) View.VISIBLE else View.GONE
        status.text = if (rendered) "正在缓冲视频…" else "正在加载视频…"
        if (waiting && foreground) {
            if (!watchdogArmed) { watchdogArmed = true; handler.postDelayed(watchdog, 20_000) }
        } else cancelWatchdog()
    }

    private fun cancelWatchdog() { handler.removeCallbacks(watchdog); watchdogArmed = false }
    private fun releasePlayer() { video.player = null; player?.release(); player = null }
    private fun showError(text: String) {
        failed = true; cancelWatchdog()
        player?.let { position = it.currentPosition.coerceAtLeast(0); it.stop() }
        loading.visibility = View.GONE; status.visibility = View.GONE
        message.text = text; message.visibility = View.VISIBLE
    }

    override fun onStart() {
        super.onStart()
        if (::video.isInitialized && player == null && !failed) load()
    }
    override fun onResume() {
        super.onResume(); foreground = true
        player?.let { if (shouldPlay && !failed) it.play(); updateLoading() }
    }
    override fun onPause() {
        foreground = false; cancelWatchdog()
        player?.let {
            position = it.currentPosition.coerceAtLeast(0)
            shouldPlay = it.playWhenReady && it.playbackState != Player.STATE_ENDED
            it.pause()
        }
        super.onPause()
    }
    override fun onStop() {
        loadJob?.cancel(); cancelWatchdog()
        if (::video.isInitialized) releasePlayer()
        super.onStop()
    }
    override fun onSaveInstanceState(outState: Bundle) {
        outState.putString("source", source)
        outState.putLong("position", player?.currentPosition?.coerceAtLeast(0) ?: position)
        outState.putBoolean("playing", if (foreground) player?.playWhenReady ?: shouldPlay else shouldPlay)
        outState.putBoolean("streaming", streaming)
        super.onSaveInstanceState(outState)
    }
    override fun onDestroy() {
        loadJob?.cancel(); cancelWatchdog()
        if (::video.isInitialized) releasePlayer()
        super.onDestroy()
    }

    companion object {
        fun start(context: Context, raw: String, poster: String? = null) {
            context.startActivity(Intent(context, TrendVideoPlayerActivity::class.java)
                .putExtra("video_url", raw).putExtra("poster_url", poster))
        }
        fun startSelectedPreview(context: Context, raw: String, fallback: String? = null) {
            val selected = TrendMediaSourcePolicy.selectedContent(raw) != null
            val intent = Intent(context, TrendVideoPlayerActivity::class.java)
                .putExtra("video_url", raw).putExtra("fallback_url", fallback)
                .putExtra("selected_content_allowed", selected)
            if (selected) intent.addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION)
            context.startActivity(intent)
        }
    }
}
