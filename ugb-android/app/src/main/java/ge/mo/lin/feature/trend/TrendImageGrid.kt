package ge.mo.lin.feature.trend

import android.graphics.Color
import android.graphics.Outline
import android.view.View
import android.view.ViewGroup
import android.view.ViewOutlineProvider
import android.widget.FrameLayout
import android.widget.ImageView
import android.widget.LinearLayout
import ge.mo.lin.common.config.MediaUrl
import ge.mo.lin.common.ui.ProgressiveFeedImages

/** Bind trend image URLs into a grid that can show all attachments (≤9), not only the first 3. */
internal object TrendImageGrid {
    fun bind(
        grid: LinearLayout,
        urls: List<String>,
        likeCount: Int = 0,
        commentCount: Int = 0,
        cellDpForTriple: Int = 106,
    ) {
        grid.removeAllViews()
        if (urls.isEmpty()) {
            grid.visibility = View.GONE
            return
        }
        grid.visibility = View.VISIBLE
        grid.orientation = LinearLayout.VERTICAL
        val density = grid.resources.displayMetrics.density
        val screen = grid.resources.displayMetrics.widthPixels
        val side = (15 * density * 2).toInt()
        val gap = (8 * density).toInt()
        val rows = urls.chunked(3)
        rows.forEachIndexed { rowIndex, row ->
            val rowLayout = LinearLayout(grid.context).apply {
                orientation = LinearLayout.HORIZONTAL
                layoutParams = LinearLayout.LayoutParams(
                    ViewGroup.LayoutParams.MATCH_PARENT,
                    ViewGroup.LayoutParams.WRAP_CONTENT,
                ).apply {
                    if (rowIndex > 0) topMargin = gap
                }
            }
            val cellSize = when {
                urls.size == 1 -> {
                    val w = screen - side
                    // single tall cell handled below via height override
                    w
                }
                urls.size == 2 -> ((screen - side - gap) / 2).coerceAtLeast((80 * density).toInt())
                else -> (cellDpForTriple * density).toInt()
            }
            val cellHeight = if (urls.size == 1) {
                (cellSize * 4f / 3f).toInt().coerceAtMost((420 * density).toInt())
            } else {
                cellSize
            }
            row.forEachIndexed { index, url ->
                val radiusPx = 24f * density
                val frame = FrameLayout(grid.context).apply {
                    layoutParams = LinearLayout.LayoutParams(cellSize, cellHeight).apply {
                        marginEnd = if (index < row.lastIndex) gap else 0
                    }
                    clipToOutline = true
                    outlineProvider = object : ViewOutlineProvider() {
                        override fun getOutline(view: View, outline: Outline) {
                            outline.setRoundRect(0, 0, view.width, view.height, radiusPx)
                        }
                    }
                    setBackgroundColor(Color.TRANSPARENT)
                }
                val image = ImageView(grid.context).apply {
                    layoutParams = FrameLayout.LayoutParams(
                        ViewGroup.LayoutParams.MATCH_PARENT,
                        ViewGroup.LayoutParams.MATCH_PARENT,
                    )
                    scaleType = ImageView.ScaleType.CENTER_CROP
                    background = null
                }
                frame.addView(image)
                ProgressiveFeedImages.bind(image, MediaUrl.resolve(url)) {
                    image.setImageResource(ge.mo.lin.R.drawable.bg_trend_image_placeholder)
                }
                val absoluteIndex = rowIndex * 3 + index
                frame.setOnClickListener { v ->
                    ImageViewerActivity.start(v.context, urls, absoluteIndex, likeCount, commentCount)
                }
                rowLayout.addView(frame)
            }
            grid.addView(rowLayout)
        }
    }
}
