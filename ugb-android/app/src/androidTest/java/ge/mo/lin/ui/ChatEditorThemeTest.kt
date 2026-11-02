package ge.mo.lin.ui

import android.graphics.Bitmap
import android.graphics.Canvas
import android.graphics.Color
import android.os.Build
import android.view.ContextThemeWrapper
import android.view.LayoutInflater
import android.view.ViewGroup
import android.widget.EditText
import android.widget.FrameLayout
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import ge.mo.lin.R
import org.junit.Assert.*
import org.junit.Test
import org.junit.runner.RunWith

@RunWith(AndroidJUnit4::class)
class ChatEditorThemeTest {
    /** 切天蓝后光标/拖拽柄必须跟主题 indicator，移入展开面板后仍保持。 */
    @Test fun editorHandlesAndCursorFollowSkyThemeWhenMovedToExpandedPanel() {
        InstrumentationRegistry.getInstrumentation().runOnMainSync {
            val context = ContextThemeWrapper(InstrumentationRegistry.getInstrumentation().targetContext, R.style.Theme_Ugbandroid_Chat)
            val page = LayoutInflater.from(context).inflate(R.layout.activity_chat, null)
            val editor = page.findViewById<EditText>(R.id.messageInput)
            val sky = ge.mo.lin.common.prefs.ChatThemePalette.byId("sky")
            ge.mo.lin.common.prefs.ChatThemeUi.applyEditorChrome(editor, sky)
            val indicator = sky.editorIndicator
            editor.setText("Draft \uD83E\uDD29 selection")
            editor.setSelection(6, 8)
            val check = {
                assertEquals(sky.editorSelection, editor.highlightColor)
                if (Build.VERSION.SDK_INT >= 29) {
                    listOf(editor.textCursorDrawable, editor.textSelectHandle, editor.textSelectHandleLeft, editor.textSelectHandleRight).forEach { drawable ->
                        assertNotNull(drawable)
                        val bitmap = Bitmap.createBitmap(96, 96, Bitmap.Config.ARGB_8888)
                        drawable!!.setBounds(0, 0, 96, 96)
                        drawable.draw(Canvas(bitmap))
                        var opaque = 0
                        for (y in 0 until 96) for (x in 0 until 96) {
                            val pixel = bitmap.getPixel(x, y)
                            if (Color.alpha(pixel) == 255) {
                                assertEquals("Editing control must follow chat theme", indicator, pixel)
                                opaque++
                            }
                        }
                        assertTrue("Editing control must be visible", opaque > 96)
                        bitmap.recycle()
                    }
                }
            }
            check()
            val parent = editor.parent as ViewGroup
            val params = editor.layoutParams
            parent.removeView(editor)
            val expanded = page.findViewById<FrameLayout>(R.id.expandedEditor)
            expanded.addView(editor)
            check()
            assertEquals("Draft \uD83E\uDD29 selection", editor.text.toString())
            assertEquals(6, editor.selectionStart)
            assertEquals(8, editor.selectionEnd)
            expanded.removeView(editor)
            parent.addView(editor, 0, params)
            check()
        }
    }
}
