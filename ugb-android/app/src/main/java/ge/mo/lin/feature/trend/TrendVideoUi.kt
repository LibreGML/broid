package ge.mo.lin.feature.trend

import android.graphics.Color
import android.graphics.drawable.GradientDrawable
import android.net.Uri
import android.view.Gravity
import android.view.View
import android.view.ViewGroup
import android.widget.ImageView
import android.widget.FrameLayout
import android.widget.LinearLayout
import android.widget.TextView
import android.widget.ProgressBar
import android.content.res.ColorStateList
import ge.mo.lin.R
import ge.mo.lin.common.ui.ProgressiveFeedImages
import ge.mo.lin.common.config.MediaUrl

/** Keep the existing URL-array media contract and image viewer unchanged. */
internal object TrendVideoUi {
    fun isVideo(url: String): Boolean = TrendMedia.isVideo(url)

    fun bind(parent: LinearLayout, urls: List<String>): Boolean {
        val attachment = TrendMedia.video(urls) ?: return false
        val video = TrendMediaSourcePolicy.remote(attachment.videoUrl, ge.mo.lin.common.config.ApiConfig.baseUrl)
        if (video == null) {
            parent.removeAllViews()
            parent.visibility = View.GONE
            return true // Never fall back to image rendering for a rejected video source.
        }
        val density = parent.resources.displayMetrics.density
        val tile = FrameLayout(parent.context).apply {
            layoutParams = LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, (220 * density).toInt())
            background = GradientDrawable(GradientDrawable.Orientation.TL_BR, intArrayOf(0xFF25304B.toInt(), 0xFF101624.toInt())).apply {
                cornerRadius = 18 * density
            }
            contentDescription = "播放动态视频"
            clipToOutline = true
            setOnClickListener { TrendVideoPlayerActivity.start(context, video, attachment.posterUrl) }
        }
        val cover = ImageView(parent.context).apply { scaleType = ImageView.ScaleType.CENTER_CROP }
        tile.addView(cover, FrameLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT))
        val play = TextView(parent.context).apply {
            id = R.id.videoCoverPlay
            text = "▶"
            textSize = 36f
            setTextColor(Color.WHITE)
            gravity = Gravity.CENTER
            visibility = View.GONE
        }
        tile.addView(play, FrameLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT))
        val loading = ProgressBar(parent.context).apply {
            id = R.id.videoCoverLoading
            indeterminateTintList = ColorStateList.valueOf(0xFFE1D1FF.toInt())
            contentDescription = "视频封面正在加载"
        }
        tile.addView(loading, FrameLayout.LayoutParams((32 * density).toInt(), (32 * density).toInt(), Gravity.CENTER))
        val caption = TextView(parent.context).apply {
            text = "正在加载视频封面…"
            textSize = 12f
            setTextColor(0xCCFFFFFF.toInt())
            setPadding((16 * density).toInt(), 0, 0, (14 * density).toInt())
        }
        tile.addView(caption, FrameLayout.LayoutParams(ViewGroup.LayoutParams.WRAP_CONTENT, ViewGroup.LayoutParams.WRAP_CONTENT, Gravity.BOTTOM or Gravity.START))
        fun ready(failed: Boolean = false) {
            loading.visibility = View.GONE
            play.visibility = View.VISIBLE
            caption.text = if (failed) "封面暂不可用 · 点击播放" else "视频 · 点击播放"
        }
        parent.visibility = View.VISIBLE
        parent.addView(tile)
        // Compatible string-array extension: one video URL followed by its JPEG poster.
        val poster = attachment.posterUrl?.let {
            TrendMediaSourcePolicy.remote(it, ge.mo.lin.common.config.ApiConfig.baseUrl)
        }
        if (poster != null) {
            ProgressiveFeedImages.bind(cover, MediaUrl.resolve(poster), onLoaded = { ready() }, onError = { ready(true) })
        } else {
            // Legacy posts without a poster use native ranged frame extraction, not a full download.
            ProgressiveFeedImages.defer(cover) {
                TrendVideoFrames.bind(cover, video, progressive = true, onLoaded = { ready() }, onFailure = { ready(true) })
            }
        }
        return true
    }
}
