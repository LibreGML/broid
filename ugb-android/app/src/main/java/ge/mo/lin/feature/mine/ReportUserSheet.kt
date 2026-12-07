package ge.mo.lin.feature.mine

import android.app.Activity
import android.view.LayoutInflater
import android.view.View
import android.widget.TextView
import com.google.android.material.bottomsheet.BottomSheetDialog
import ge.mo.lin.R
import ge.mo.lin.common.ui.UgbTip

/** 用户举报 BottomSheet（对齐 CUCU ReportDialog 原因选择）。 */
object ReportUserSheet {
    fun show(activity: Activity) {
        val sheet = BottomSheetDialog(
            activity,
            R.style.Theme_Ugb_BottomSheet,
        )
        val panel = LayoutInflater.from(activity).inflate(R.layout.bottom_sheet_voice_room_report, null)
        val chips = listOf(
            panel.findViewById<TextView>(R.id.reportChipPorn),
            panel.findViewById<TextView>(R.id.reportChipAd),
            panel.findViewById<TextView>(R.id.reportChipAbuse),
            panel.findViewById<TextView>(R.id.reportChipOther),
        )
        var selected: TextView? = null
        chips.forEach { chip ->
            chip.setOnClickListener {
                selected?.isSelected = false
                chip.isSelected = true
                selected = chip
            }
        }
        panel.findViewById<View>(R.id.reportClose).setOnClickListener { sheet.dismiss() }
        panel.findViewById<View>(R.id.reportSubmit).setOnClickListener {
            if (selected == null) {
                UgbTip.show(activity, R.string.voice_room_report_pick_reason)
                return@setOnClickListener
            }
            // 举报提交接口还没接：不能提示「已提交」，否则用户以为已经举报成功。
            UgbTip.show(activity, PendingFeatures.REPORT)
            sheet.dismiss()
        }
        sheet.setContentView(panel)
        sheet.show()
    }
}
