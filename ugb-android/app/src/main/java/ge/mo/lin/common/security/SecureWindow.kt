package ge.mo.lin.common.security

import android.app.Activity
import android.view.WindowManager

/** Prevent screenshots/recents preview on sensitive screens. */
fun Activity.enableSecureFlag() {
    window.setFlags(
        WindowManager.LayoutParams.FLAG_SECURE,
        WindowManager.LayoutParams.FLAG_SECURE,
    )
}
