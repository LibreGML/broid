package ge.mo.lin.common.ui

import android.os.Bundle
import android.view.View
import com.google.android.material.bottomsheet.BottomSheetDialogFragment

abstract class BaseDialogFragment : BottomSheetDialogFragment() {
    protected fun dismissOnClick(view: View) {
        view.setOnClickListener { dismiss() }
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        isCancelable = true
    }
}
