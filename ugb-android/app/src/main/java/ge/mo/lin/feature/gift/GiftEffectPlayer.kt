package ge.mo.lin.feature.gift

import android.app.Activity
import android.graphics.Color
import android.os.SystemClock
import android.view.Gravity
import android.view.View
import android.view.ViewGroup
import android.widget.FrameLayout
import androidx.lifecycle.DefaultLifecycleObserver
import androidx.lifecycle.LifecycleOwner
import com.opensource.svgaplayer.SVGACallback
import com.opensource.svgaplayer.SVGAImageView
import com.opensource.svgaplayer.SVGAParser
import com.opensource.svgaplayer.SVGAVideoEntity
import java.lang.ref.WeakReference
import java.util.ArrayDeque

/**
 * Fullscreen transparent SVGA overlay on the Activity content root.
 * clickable=false so underlying UI stays interactive.
 * Latest-wins: a new [play] clears the queue and interrupts the current effect.
 */
class GiftEffectPlayer(
    activity: Activity,
    private val lifecycleOwner: LifecycleOwner? = activity as? LifecycleOwner,
) : DefaultLifecycleObserver {

    private val activityRef = WeakReference(activity)
    private val queue = ArrayDeque<Pending>()
    private val seenRecordNos = LinkedHashSet<String>()
    private var overlay: FrameLayout? = null
    private var svgaView: SVGAImageView? = null
    private var playing = false
    private var released = false
    private var playGeneration = 0L
    private var lastEmptyAssetKey: String? = null
    private var lastEmptyAtMs: Long = 0L

    private data class Pending(
        val assets: GiftAssetResolver.Assets,
        val recordNo: String?,
        val generation: Long,
    )

    init {
        lifecycleOwner?.lifecycle?.addObserver(this)
    }

    fun play(
        giftCode: String? = null,
        animationUrl: String? = null,
        giftName: String? = null,
        recordNo: String? = null,
    ) {
        if (released) return
        val assets = GiftAssetResolver.resolve(
            giftCode = giftCode,
            animationUrl = animationUrl,
            giftName = giftName,
        ) ?: return
        val key = recordNo?.trim().orEmpty()
        if (key.isNotEmpty()) {
            if (seenRecordNos.contains(key)) return
            seenRecordNos.add(key)
            trimSeen()
        } else {
            // 空 recordNo 的同资源 800ms 内去重，挡双通道连播；不挡稍后再次正常送礼
            val assetKey = "asset:${assets.svgaAssetPath}"
            val now = SystemClock.uptimeMillis()
            if (assetKey == lastEmptyAssetKey && now - lastEmptyAtMs < 800L) return
            lastEmptyAssetKey = assetKey
            lastEmptyAtMs = now
        }
        // 始终播最新：丢弃排队中的旧礼，打断正在播的
        queue.clear()
        val generation = ++playGeneration
        if (playing) {
            stopCurrent()
        }
        queue.addLast(Pending(assets, key.ifEmpty { null }, generation))
        pump()
    }

    fun release() {
        released = true
        playGeneration++
        queue.clear()
        stopCurrent()
        removeOverlay()
        lifecycleOwner?.lifecycle?.removeObserver(this)
    }

    override fun onDestroy(owner: LifecycleOwner) {
        release()
    }

    private fun pump() {
        if (released || playing) return
        val next = queue.pollFirst() ?: return
        if (next.generation != playGeneration) {
            pump()
            return
        }
        val activity = activityRef.get() ?: return
        if (activity.isFinishing || activity.isDestroyed) return
        ensureOverlay(activity)
        val view = svgaView ?: return
        playing = true
        applyFit(view, next.assets)
        view.isVisibleSafe(true)
        val generation = next.generation
        try {
            val parser = SVGAParser(activity)
            parser.decodeFromAssets(
                next.assets.svgaAssetPath,
                object : SVGAParser.ParseCompletion {
                    override fun onComplete(videoItem: SVGAVideoEntity) {
                        if (released || generation != playGeneration) {
                            videoItem.clear()
                            return
                        }
                        applyFit(view, next.assets)
                        view.loops = 1
                        view.clearsAfterStop = true
                        view.setVideoItem(videoItem)
                        view.callback = object : SVGACallback {
                            override fun onPause() = Unit
                            override fun onFinished() {
                                if (generation != playGeneration) return
                                view.clear()
                                resetFit(view)
                                view.isVisibleSafe(false)
                                playing = false
                                pump()
                            }
                            override fun onRepeat() = Unit
                            override fun onStep(frame: Int, percentage: Double) = Unit
                        }
                        view.startAnimation()
                    }

                    override fun onError() {
                        if (generation != playGeneration) return
                        resetFit(view)
                        view.isVisibleSafe(false)
                        playing = false
                        pump()
                    }
                },
            )
        } catch (_: Throwable) {
            if (generation != playGeneration) return
            resetFit(view)
            view.isVisibleSafe(false)
            playing = false
            pump()
        }
    }

    private fun ensureOverlay(activity: Activity) {
        if (overlay != null) return
        val content = activity.findViewById<ViewGroup>(android.R.id.content) ?: return
        val frame = FrameLayout(activity).apply {
            layoutParams = FrameLayout.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT,
                ViewGroup.LayoutParams.MATCH_PARENT,
            )
            setBackgroundColor(Color.TRANSPARENT)
            isClickable = false
            isFocusable = false
            importantForAccessibility = View.IMPORTANT_FOR_ACCESSIBILITY_NO
        }
        val svga = SVGAImageView(activity).apply {
            layoutParams = FrameLayout.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT,
                ViewGroup.LayoutParams.MATCH_PARENT,
                Gravity.CENTER,
            )
            setBackgroundColor(Color.TRANSPARENT)
            scaleType = android.widget.ImageView.ScaleType.FIT_CENTER
            isClickable = false
            isFocusable = false
            loops = 1
            clearsAfterStop = true
            visibility = View.GONE
        }
        frame.addView(svga)
        content.addView(frame)
        overlay = frame
        svgaView = svga
    }

    private fun applyFit(view: SVGAImageView, assets: GiftAssetResolver.Assets) {
        view.scaleType = assets.scaleType()
        val zoom = assets.contentZoom.coerceIn(1f, 1.8f)
        view.scaleX = zoom
        view.scaleY = zoom
        view.pivotX = view.width / 2f
        view.pivotY = view.height / 2f
        // width may still be 0 before layout; re-apply after measure
        if (view.width == 0 || view.height == 0) {
            view.post {
                view.pivotX = view.width / 2f
                view.pivotY = view.height / 2f
            }
        }
    }

    private fun resetFit(view: SVGAImageView) {
        view.scaleType = android.widget.ImageView.ScaleType.FIT_CENTER
        view.scaleX = 1f
        view.scaleY = 1f
    }

    private fun stopCurrent() {
        playing = false
        svgaView?.let {
            it.callback = null
            runCatching { it.stopAnimation(true) }
            runCatching { it.clear() }
            resetFit(it)
            it.isVisibleSafe(false)
        }
    }

    private fun removeOverlay() {
        val frame = overlay ?: return
        (frame.parent as? ViewGroup)?.removeView(frame)
        overlay = null
        svgaView = null
    }

    private fun trimSeen() {
        while (seenRecordNos.size > 64) {
            val first = seenRecordNos.firstOrNull() ?: break
            seenRecordNos.remove(first)
        }
    }

    private fun View.isVisibleSafe(visible: Boolean) {
        visibility = if (visible) View.VISIBLE else View.GONE
    }
}
