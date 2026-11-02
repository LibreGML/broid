package ge.mo.lin.feature.trend

import android.content.Context
import android.graphics.Canvas
import android.graphics.Paint
import android.util.AttributeSet
import android.view.Gravity
import android.widget.ImageButton
import android.widget.LinearLayout
import android.widget.TextView
import androidx.core.content.ContextCompat
import ge.mo.lin.R
import java.util.Locale

/** Record levels come from MediaRecorder; playback fill comes from MediaPlayer. */
class CommentVoiceWaveView @JvmOverloads constructor(context: Context, attrs: AttributeSet? = null) : android.view.View(context, attrs) {
    private val paint = Paint(Paint.ANTI_ALIAS_FLAG).apply { strokeCap = Paint.Cap.ROUND }
    private var levels = listOf(.25f,.5f,.35f,.8f,.55f,.95f,.4f,.65f,.35f,.8f,.5f,.3f)
    private var progress = 0f
    var canceling = false
        set(value) { field = value; invalidate() }
    fun setLevels(values: List<Float>) { if (values.isNotEmpty()) levels = values.takeLast(40); invalidate() }
    fun setProgress(value: Float) { progress = value.coerceIn(0f,1f); invalidate() }
    override fun onDraw(canvas: Canvas) {
        super.onDraw(canvas)
        paint.strokeWidth = 2.5f * resources.displayMetrics.density
        val count = levels.size; val step = width.toFloat()/count
        levels.forEachIndexed { index, level ->
            paint.color = if (canceling) 0xFFD65A77.toInt() else if (index.toFloat()/count <= progress) 0xFF237FA5.toInt() else 0xFFC5E4F1.toInt()
            val x = (index+.5f)*step
            val half = (height*.42f*level.coerceIn(.12f,1f)).coerceAtLeast(paint.strokeWidth/2)
            canvas.drawLine(x,height/2f-half,x,height/2f+half,paint)
        }
    }
}

internal fun voiceTime(seconds: Int): String = String.format(Locale.ROOT,"%02d:%02d",seconds/60,seconds%60)

internal class CommentVoiceMessageView(context: Context, seconds: Int) : LinearLayout(context) {
    private fun dp(n: Int) = (n*resources.displayMetrics.density).toInt()
    private val play = ImageButton(context).apply {
        background = ContextCompat.getDrawable(context,R.drawable.bg_comment_voice_button)
        setPadding(dp(9),dp(9),dp(9),dp(9));setImageResource(R.drawable.ic_comment_play)
        contentDescription="播放语音"
    }
    val wave = CommentVoiceWaveView(context)
    private val duration = TextView(context).apply { text=voiceTime(seconds);textSize=12f;setTextColor(0xFF237FA5.toInt());gravity=Gravity.CENTER }
    var onToggle: (() -> Unit)? = null
    init {
        orientation=HORIZONTAL;gravity=Gravity.CENTER_VERTICAL
        background=ContextCompat.getDrawable(context,R.drawable.bg_trend_comment_input)
        setPadding(dp(8),dp(7),dp(12),dp(7))
        addView(play,LayoutParams(dp(36),dp(36)))
        addView(wave,LayoutParams(dp(82),dp(28)).apply { marginStart=dp(10);marginEnd=dp(10) })
        addView(duration,LayoutParams(dp(38),dp(32)))
        play.setOnClickListener { onToggle?.invoke() };setOnClickListener { onToggle?.invoke() }
        contentDescription="语音，${seconds}秒"
    }
    fun setSeconds(value: Int) {
        val sec = value.coerceIn(1, 60)
        duration.text = voiceTime(sec)
        contentDescription = "语音，${sec}秒"
    }
    fun update(loading: Boolean, playing: Boolean, progress: Float) {
        play.setImageResource(if (playing) R.drawable.ic_comment_pause else R.drawable.ic_comment_play)
        play.alpha=if (loading) .45f else 1f
        play.contentDescription=if (loading) "正在加载语音" else if (playing) "暂停语音" else "播放语音"
        wave.setProgress(progress)
    }
}
