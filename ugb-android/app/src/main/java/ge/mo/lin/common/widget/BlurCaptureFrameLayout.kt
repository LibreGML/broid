package ge.mo.lin.common.widget

import android.content.Context
import android.graphics.Canvas
import android.graphics.RenderNode
import android.os.Build
import android.util.AttributeSet
import android.widget.FrameLayout
import androidx.annotation.RequiresApi

/**
 * 在正常绘制的同时，把子树录进 [renderNode]，供 [AcrylicBlurView] 做亚克力采样。
 * 仅 API 29+ 有效；更低版本仅作普通 FrameLayout。
 */
class BlurCaptureFrameLayout @JvmOverloads constructor(
    context: Context,
    attrs: AttributeSet? = null,
) : FrameLayout(context, attrs) {

    val renderNode: RenderNode? =
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) RenderNode("ugb-blur-capture") else null

    @RequiresApi(Build.VERSION_CODES.Q)
    fun hasBlurFrame(): Boolean = renderNode?.hasDisplayList() == true

    override fun dispatchDraw(canvas: Canvas) {
        val node = renderNode
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q && node != null && canvas.isHardwareAccelerated && width > 0 && height > 0) {
            node.setPosition(0, 0, width, height)
            val recording = node.beginRecording(width, height)
            try {
                super.dispatchDraw(recording)
            } finally {
                node.endRecording()
            }
            // Present the recorded subtree itself. Traversing children again consumes
            // animation/damage state twice and can leave clipped intermediate frames.
            canvas.drawRenderNode(node)
        } else {
            super.dispatchDraw(canvas)
        }
    }
}
