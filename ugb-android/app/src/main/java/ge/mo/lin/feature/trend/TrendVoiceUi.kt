package ge.mo.lin.feature.trend

import android.content.Context
import android.media.MediaMetadataRetriever
import android.media.MediaPlayer
import android.net.Uri
import android.os.Handler
import android.os.Looper
import android.view.View
import android.view.ViewGroup
import android.widget.LinearLayout
import ge.mo.lin.common.config.MediaUrl
import ge.mo.lin.common.ui.UgbTip
import java.util.concurrent.Executors

/** Shared feed/detail voice player so only one bubble plays at a time. */
internal object TrendVoicePlayback {
    private val handler = Handler(Looper.getMainLooper())
    private var player: MediaPlayer? = null
    private var key: String? = null
    private var prepared = false
    private var update: ((Boolean, Boolean, Float) -> Unit)? = null
    private val tick = object : Runnable {
        override fun run() {
            val current = player ?: return
            val duration = current.duration.takeIf { it > 0 } ?: 1
            update?.invoke(false, current.isPlaying, current.currentPosition.toFloat() / duration)
            if (current.isPlaying) handler.postDelayed(this, 40)
        }
    }

    fun stop() {
        handler.removeCallbacks(tick)
        player?.release()
        player = null
        prepared = false
        key = null
        update?.invoke(false, false, 0f)
        update = null
    }

    fun toggle(context: Context, source: String, onUpdate: (Boolean, Boolean, Float) -> Unit) {
        val current = player
        if (key == source && prepared && current != null) {
            if (current.isPlaying) current.pause() else current.start()
            update = onUpdate
            handler.removeCallbacks(tick)
            handler.post(tick)
            return
        }
        stop()
        key = source
        update = onUpdate
        onUpdate(true, false, 0f)
        val next = MediaPlayer()
        player = next
        next.setOnPreparedListener {
            if (player !== it) return@setOnPreparedListener
            prepared = true
            it.start()
            handler.post(tick)
        }
        next.setOnCompletionListener { stop() }
        next.setOnErrorListener { _, _, _ ->
            stop()
            UgbTip.show(context, "播放失败，请重试")
            true
        }
        try {
            next.setDataSource(context, Uri.parse(source))
            next.prepareAsync()
        } catch (_: Exception) {
            stop()
            UgbTip.show(context, "播放失败，请重试")
        }
    }
}

/** Bind a comment-style voice bubble under trend media grids. */
internal object TrendVoiceUi {
    private val probePool = Executors.newSingleThreadExecutor()

    fun bind(slot: ViewGroup, audioUrl: String?, knownSeconds: Int = 0) {
        slot.removeAllViews()
        if (audioUrl.isNullOrBlank()) {
            slot.visibility = View.GONE
            return
        }
        val playable = MediaUrl.resolve(audioUrl) ?: run {
            slot.visibility = View.GONE
            return
        }
        slot.visibility = View.VISIBLE
        val initial = knownSeconds.coerceIn(0, 60).takeIf { it > 0 } ?: 1
        val voice = CommentVoiceMessageView(slot.context, initial)
        voice.onToggle = { TrendVoicePlayback.toggle(slot.context, playable, voice::update) }
        val params = LinearLayout.LayoutParams(
            ViewGroup.LayoutParams.WRAP_CONTENT,
            ViewGroup.LayoutParams.WRAP_CONTENT,
        )
        slot.addView(voice, params)
        if (knownSeconds <= 0) {
            probePool.execute {
                val seconds = probeSeconds(playable)
                slot.post {
                    if (voice.parent === slot) voice.setSeconds(seconds)
                }
            }
        }
    }

    fun probeSeconds(url: String): Int = runCatching {
        // MediaMetadataRetriever 到 API 29 才实现 Closeable：minSdk 24 上 Kotlin 的 use()
        // 依赖 AutoCloseable，真机会 NoSuchMethodError，必须 try/finally。
        val retriever = MediaMetadataRetriever()
        try {
            retriever.setDataSource(url, HashMap())
            VoiceSeconds.fromMetadataMs(
                retriever.extractMetadata(MediaMetadataRetriever.METADATA_KEY_DURATION),
            )
        } finally {
            runCatching { retriever.release() }
        }
    }.getOrDefault(1)
}
