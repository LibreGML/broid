package ge.mo.lin.feature.message.doodle

import android.app.Activity
import android.graphics.Bitmap
import android.graphics.Color
import android.graphics.drawable.GradientDrawable
import android.net.Uri
import android.view.Gravity
import android.view.View
import android.view.ViewGroup
import android.widget.FrameLayout
import android.widget.LinearLayout
import android.widget.TextView
import androidx.lifecycle.LifecycleCoroutineScope
import com.google.android.material.bottomsheet.BottomSheetBehavior
import com.google.android.material.bottomsheet.BottomSheetDialog
import ge.mo.lin.R
import ge.mo.lin.common.ui.UgbTip
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import java.io.File

/**
 * 「随心涂鸦」半屏画板：顶部左右圆角，下方调色板（默认黑笔）+ 撤销 / 清空 / 发送。
 * 发送时导出 JPEG 到缓存，交给私聊既有的图片消息链路（上传 + 审核 + 图片消息），对方可查看 / 保存 / 转发。
 */
object DoodleSheet {
    private val PALETTE = intArrayOf(
        Color.BLACK,
        0xFFFF4D4F.toInt(),
        0xFFFF9F1C.toInt(),
        0xFFFFD60A.toInt(),
        0xFF2EC27E.toInt(),
        0xFF3A86FF.toInt(),
        0xFF8B5CF6.toInt(),
        0xFFFF7AB8.toInt(),
        0xFF8D6E63.toInt(),
    )

    fun show(activity: Activity, scope: LifecycleCoroutineScope, onSendImage: (Uri) -> Unit) {
        val sheet = BottomSheetDialog(activity, R.style.Theme_Ugb_GiftSheet)
        val view = activity.layoutInflater.inflate(R.layout.view_chat_doodle_sheet, null)
        val board = view.findViewById<DoodleView>(R.id.doodleBoard)
        val palette = view.findViewById<LinearLayout>(R.id.doodlePalette)
        val undo = view.findViewById<TextView>(R.id.doodleUndo)
        val clear = view.findViewById<TextView>(R.id.doodleClear)
        val send = view.findViewById<TextView>(R.id.doodleSend)
        val close = view.findViewById<View>(R.id.doodleClose)
        val density = activity.resources.displayMetrics.density

        // 半屏：画板高度 ≈ 屏高 42%，整体约半屏
        val boardHost = view.findViewById<FrameLayout>(R.id.doodleBoardHost)
        boardHost.layoutParams = boardHost.layoutParams.apply {
            height = (activity.resources.displayMetrics.heightPixels * 0.42f).toInt()
        }
        boardHost.clipToOutline = true

        fun refreshActions() {
            val empty = board.isEmpty
            undo.isEnabled = !empty
            clear.isEnabled = !empty
            undo.alpha = if (empty) 0.4f else 1f
            clear.alpha = if (empty) 0.4f else 1f
            send.alpha = if (empty) 0.5f else 1f
        }
        board.onChanged = ::refreshActions

        val swatches = ArrayList<View>()
        fun select(color: Int) {
            board.brushColor = color
            swatches.forEach { sw ->
                val selected = sw.tag == color
                sw.scaleX = if (selected) 1.18f else 1f
                sw.scaleY = if (selected) 1.18f else 1f
                (sw.background as? GradientDrawable)?.setStroke(
                    ((if (selected) 3 else 1) * density).toInt(),
                    if (selected) 0xFF7C5CFF.toInt() else 0x33000000,
                )
            }
        }
        val size = (28 * density).toInt()
        val gap = (8 * density).toInt()
        PALETTE.forEach { color ->
            val sw = View(activity).apply {
                tag = color
                layoutParams = LinearLayout.LayoutParams(size, size).apply {
                    marginStart = gap
                    marginEnd = gap
                    gravity = Gravity.CENTER_VERTICAL
                }
                background = GradientDrawable().apply {
                    shape = GradientDrawable.OVAL
                    setColor(color)
                }
                contentDescription = activity.getString(R.string.chat_doodle_color)
                setOnClickListener { select(color) }
            }
            swatches += sw
            palette.addView(sw)
        }
        select(Color.BLACK)
        refreshActions()

        undo.setOnClickListener { board.undo() }
        clear.setOnClickListener { board.clear() }
        close.setOnClickListener { sheet.dismiss() }
        var sending = false
        send.setOnClickListener {
            if (sending) return@setOnClickListener
            val bmp = board.export()
            if (bmp == null) {
                UgbTip.show(activity, R.string.chat_doodle_empty)
                return@setOnClickListener
            }
            sending = true
            scope.launch {
                val file = runCatching { withContext(Dispatchers.IO) { writeJpeg(activity, bmp) } }.getOrNull()
                bmp.recycle()
                sending = false
                if (file == null) {
                    UgbTip.show(activity, R.string.chat_doodle_export_failed)
                    return@launch
                }
                sheet.dismiss()
                onSendImage(Uri.fromFile(file))
            }
        }

        sheet.setContentView(view)
        sheet.behavior.apply {
            isDraggable = false
            skipCollapsed = true
            state = BottomSheetBehavior.STATE_EXPANDED
        }
        (view.parent as? ViewGroup)?.setBackgroundColor(Color.TRANSPARENT)
        sheet.show()
    }

    private fun writeJpeg(activity: Activity, bmp: Bitmap): File {
        val dir = File(activity.cacheDir, "doodle").apply { mkdirs() }
        // 只保留最近几张，避免缓存堆积
        dir.listFiles()?.sortedByDescending { it.lastModified() }?.drop(4)?.forEach { it.delete() }
        val out = File(dir, "doodle_${System.currentTimeMillis()}.jpg")
        out.outputStream().use { bmp.compress(Bitmap.CompressFormat.JPEG, 92, it) }
        return out
    }
}
