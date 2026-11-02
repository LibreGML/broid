package ge.mo.lin.ui

import android.graphics.Bitmap
import android.graphics.Canvas
import android.graphics.Color
import android.graphics.drawable.GradientDrawable
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import ge.mo.lin.common.prefs.ChatThemePalette
import ge.mo.lin.common.prefs.ChatThemeUi
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith

@RunWith(AndroidJUnit4::class)
class ChatReactionThemeTest {
    @Test
    fun reactedChipFillFollowsSkyAccentNotPurple() {
        val sky = ChatThemePalette.byId("sky")
        val density = InstrumentationRegistry.getInstrumentation().targetContext.resources.displayMetrics.density
        val mine = ChatThemeUi.reactionChipBackground(sky, reactedByMe = true, density) as GradientDrawable
        val bmp = Bitmap.createBitmap(48, 48, Bitmap.Config.ARGB_8888)
        mine.setBounds(0, 0, 48, 48)
        mine.draw(Canvas(bmp))
        val center = bmp.getPixel(24, 24)
        bmp.recycle()
        // 半透明 accent 叠在默认透明底上 → 采样 RGB 应接近天蓝，远离幻紫 #A78BFF
        val r = Color.red(center)
        val g = Color.green(center)
        val b = Color.blue(center)
        assertTrue("sky chip should be bluish, got #$center", b > r && b > 100)
        assertTrue("must not stay purple A78BFF-ish", !(r > 140 && b > 200 && g in 100..180 && r > g))
        val purpleLegacy = ChatThemeUi.reactionChipBackground(
            ChatThemePalette.byId("purple"),
            reactedByMe = true,
            density,
        )
        assertEquals(sky.accent and 0x00FFFFFF, ChatThemePalette.byId("sky").accent and 0x00FFFFFF)
        // 不同主题 fill 颜色应不同
        val purpleBmp = Bitmap.createBitmap(48, 48, Bitmap.Config.ARGB_8888)
        purpleLegacy.setBounds(0, 0, 48, 48)
        purpleLegacy.draw(Canvas(purpleBmp))
        val purpleCenter = purpleBmp.getPixel(24, 24)
        purpleBmp.recycle()
        assertTrue("sky vs purple reaction chips must differ", center != purpleCenter)
    }
}
