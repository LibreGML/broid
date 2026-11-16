package ge.mo.lin.feature.mall

import android.content.res.ColorStateList
import android.graphics.drawable.GradientDrawable
import android.graphics.drawable.LayerDrawable
import android.graphics.drawable.RippleDrawable
import android.view.View
import android.widget.ImageView
import android.widget.TextView
import androidx.core.graphics.ColorUtils
import ge.mo.lin.common.prefs.ChatThemePalette

/**
 * 商城视觉：软拟态 Neumorphism。
 * 浅同色底 + 双影凸起/内凹，主题色只点缀价签 / 选中 / 主按钮。
 */
internal object MallTheme {

    fun current(): ChatThemePalette = ChatThemePalette.current()

    /** 拟态页底：主题 pageBg 向浅灰靠拢，保证阴影可辨。 */
    fun pageColor(palette: ChatThemePalette = current()): Int =
        ColorUtils.blendARGB(palette.pageBg, 0xFFE8ECF3.toInt(), 0.72f)

    fun pageBg(view: View, palette: ChatThemePalette = current()) {
        view.setBackgroundColor(pageColor(palette))
    }

    fun tintBack(button: ImageView, palette: ChatThemePalette = current()) {
        button.imageTintList = ColorStateList.valueOf(palette.ink)
    }

    fun tintBackLight(button: ImageView) = tintBack(button)

    /** 凸起软卡：同色底 + 右下暗影 + 左上亮边。 */
    fun raised(view: View, palette: ChatThemePalette = current(), radiusDp: Float = 22f) {
        val d = view.resources.displayMetrics.density
        val base = pageColor(palette)
        val dark = ColorUtils.blendARGB(base, 0xFF1A1A22.toInt(), 0.18f)
        val light = ColorUtils.blendARGB(base, 0xFFFFFFFF.toInt(), 0.88f)
        val radius = radiusDp * d
        val offset = (5f * d).toInt().coerceAtLeast(2)
        val darkShape = GradientDrawable().apply {
            shape = GradientDrawable.RECTANGLE
            cornerRadius = radius
            setColor(dark)
        }
        val lightShape = GradientDrawable().apply {
            shape = GradientDrawable.RECTANGLE
            cornerRadius = radius
            setColor(light)
        }
        val face = GradientDrawable().apply {
            shape = GradientDrawable.RECTANGLE
            cornerRadius = radius
            setColor(base)
        }
        val layers = LayerDrawable(arrayOf(darkShape, lightShape, face)).apply {
            setLayerInset(0, offset, offset, 0, 0)
            setLayerInset(1, 0, 0, offset, offset)
            setLayerInset(2, offset / 2, offset / 2, offset / 2, offset / 2)
        }
        view.background = layers
    }

    fun card(view: View, palette: ChatThemePalette = current()) {
        raised(view, palette, 22f)
    }

    fun softFill(view: View, palette: ChatThemePalette = current(), radiusDp: Float = 18f) {
        inset(view, palette, radiusDp)
    }

    /** 内凹：用于输入框 / 提示条。 */
    fun inset(view: View, palette: ChatThemePalette = current(), radiusDp: Float = 18f) {
        val d = view.resources.displayMetrics.density
        val base = pageColor(palette)
        val dark = ColorUtils.blendARGB(base, 0xFF1A1A22.toInt(), 0.14f)
        val light = ColorUtils.blendARGB(base, 0xFFFFFFFF.toInt(), 0.75f)
        val radius = radiusDp * d
        val inset = (3f * d).toInt().coerceAtLeast(2)
        val darkShape = GradientDrawable().apply {
            shape = GradientDrawable.RECTANGLE
            cornerRadius = radius
            setColor(dark)
        }
        val lightShape = GradientDrawable().apply {
            shape = GradientDrawable.RECTANGLE
            cornerRadius = radius
            setColor(light)
        }
        val well = GradientDrawable().apply {
            shape = GradientDrawable.RECTANGLE
            cornerRadius = radius
            setColor(ColorUtils.blendARGB(base, 0xFF000000.toInt(), 0.03f))
        }
        view.background = LayerDrawable(arrayOf(lightShape, darkShape, well)).apply {
            setLayerInset(0, inset, inset, 0, 0)
            setLayerInset(1, 0, 0, inset, inset)
            setLayerInset(2, inset, inset, inset, inset)
        }
    }

    fun navAction(view: TextView, palette: ChatThemePalette = current()) {
        raised(view, palette, 980f)
        view.setTextColor(palette.accent)
        view.setTypeface(view.typeface, android.graphics.Typeface.BOLD)
    }

    fun chip(view: TextView, palette: ChatThemePalette = current()) = navAction(view, palette)

    fun glassPill(view: TextView, palette: ChatThemePalette = current()) = navAction(view, palette)

    fun sectionChip(view: TextView, palette: ChatThemePalette = current()) {
        view.background = null
        view.setTextColor(palette.hint)
    }

    fun badge(view: TextView, palette: ChatThemePalette = current()) {
        val d = view.resources.displayMetrics.density
        view.background = GradientDrawable().apply {
            shape = GradientDrawable.RECTANGLE
            cornerRadius = 999f * d
            setColor(ColorUtils.setAlphaComponent(palette.accent, 0x22))
        }
        view.setTextColor(palette.accent)
        view.letterSpacing = 0.12f
    }

    fun badgeOnDark(view: TextView, palette: ChatThemePalette = current()) = badge(view, palette)

    /** 入驻横幅：主题柔渐变凸起卡。 */
    fun heroPanel(view: View, palette: ChatThemePalette = current()) {
        val d = view.resources.displayMetrics.density
        val start = ColorUtils.blendARGB(palette.bubbleStart, pageColor(palette), 0.25f)
        val end = ColorUtils.blendARGB(palette.accent, palette.bubbleEnd, 0.15f)
        val radius = 26f * d
        val face = GradientDrawable(
            GradientDrawable.Orientation.TL_BR,
            intArrayOf(start, end),
        ).apply { cornerRadius = radius }
        val shadow = GradientDrawable().apply {
            shape = GradientDrawable.RECTANGLE
            cornerRadius = radius
            setColor(ColorUtils.setAlphaComponent(palette.accent, 0x40))
        }
        val offset = (6f * d).toInt().coerceAtLeast(3)
        view.background = LayerDrawable(arrayOf(shadow, face)).apply {
            setLayerInset(0, offset, offset, 0, 0)
            setLayerInset(1, 0, 0, offset, offset)
        }
    }

    fun glassCta(view: TextView, palette: ChatThemePalette = current()) {
        val d = view.resources.displayMetrics.density
        val base = pageColor(palette)
        view.background = GradientDrawable().apply {
            shape = GradientDrawable.RECTANGLE
            cornerRadius = 980f * d
            setColor(ColorUtils.blendARGB(base, 0xFFFFFFFF.toInt(), 0.55f))
        }
        view.setTextColor(palette.ink)
    }

    fun buyButton(view: TextView, palette: ChatThemePalette = current()) {
        val d = view.resources.displayMetrics.density
        val base = GradientDrawable().apply {
            shape = GradientDrawable.RECTANGLE
            cornerRadius = 980f * d
            setColor(palette.accent)
        }
        view.background = RippleDrawable(
            ColorStateList.valueOf(ColorUtils.setAlphaComponent(0xFFFFFFFF.toInt(), 0x33)),
            base,
            null,
        )
        view.setTextColor(0xFFFFFFFF.toInt())
    }

    fun tabOn(density: Float, palette: ChatThemePalette = current()): GradientDrawable =
        GradientDrawable().apply {
            shape = GradientDrawable.RECTANGLE
            cornerRadius = 980f * density
            setColor(palette.accent)
        }

    fun tabOff(density: Float, palette: ChatThemePalette = current()): LayerDrawable {
        val base = pageColor(palette)
        val dark = ColorUtils.blendARGB(base, 0xFF1A1A22.toInt(), 0.16f)
        val light = ColorUtils.blendARGB(base, 0xFFFFFFFF.toInt(), 0.85f)
        val radius = 980f * density
        val offset = (3f * density).toInt().coerceAtLeast(2)
        val darkShape = GradientDrawable().apply {
            shape = GradientDrawable.RECTANGLE
            cornerRadius = radius
            setColor(dark)
        }
        val lightShape = GradientDrawable().apply {
            shape = GradientDrawable.RECTANGLE
            cornerRadius = radius
            setColor(light)
        }
        val face = GradientDrawable().apply {
            shape = GradientDrawable.RECTANGLE
            cornerRadius = radius
            setColor(base)
        }
        return LayerDrawable(arrayOf(darkShape, lightShape, face)).apply {
            setLayerInset(0, offset, offset, 0, 0)
            setLayerInset(1, 0, 0, offset, offset)
            setLayerInset(2, offset / 2, offset / 2, offset / 2, offset / 2)
        }
    }

    fun accentText(view: TextView, palette: ChatThemePalette = current()) {
        view.setTextColor(palette.accent)
    }

    fun inkText(view: TextView, palette: ChatThemePalette = current()) {
        view.setTextColor(palette.ink)
    }

    fun mutedText(view: TextView, palette: ChatThemePalette = current()) {
        view.setTextColor(palette.hint)
    }

    fun immersiveHeader(view: View, palette: ChatThemePalette = current()) {
        // 不再使用深色顶栏；兼容旧调用 → 页底同色
        pageBg(view, palette)
    }

    // ── Win11 Fluent Design（仅 UGB 商城货架使用；周边商家 Hub 仍走拟态）──

    /** Mica 倾向页底：#F3F3F3 混主题冷暖。 */
    fun fluentPageColor(palette: ChatThemePalette = current()): Int =
        ColorUtils.blendARGB(0xFFF3F3F3.toInt(), palette.pageBg, 0.22f)

    fun fluentPageBg(view: View, palette: ChatThemePalette = current()) {
        view.setBackgroundColor(fluentPageColor(palette))
    }

    /** Fluent 卡片：白底 + 细描边 + 8dp 圆角（Win11 control corner）。 */
    fun fluentCard(view: View, palette: ChatThemePalette = current(), radiusDp: Float = 8f) {
        val d = view.resources.displayMetrics.density
        view.background = GradientDrawable().apply {
            shape = GradientDrawable.RECTANGLE
            cornerRadius = radiusDp * d
            setColor(0xFFFFFFFF.toInt())
            setStroke(
                (1f * d).toInt().coerceAtLeast(1),
                ColorUtils.setAlphaComponent(0xFF000000.toInt(), 0x0F),
            )
        }
    }

    /** Fluent 次级表面（图井 / 提示条）：#F5F5F5 */
    fun fluentSubtle(view: View, radiusDp: Float = 6f) {
        val d = view.resources.displayMetrics.density
        view.background = GradientDrawable().apply {
            shape = GradientDrawable.RECTANGLE
            cornerRadius = radiusDp * d
            setColor(0xFFF5F5F5.toInt())
        }
    }

    /** Fluent 文字按钮 / 顶栏动作：淡描边胶囊。 */
    fun fluentAction(view: TextView, palette: ChatThemePalette = current()) {
        val d = view.resources.displayMetrics.density
        val base = GradientDrawable().apply {
            shape = GradientDrawable.RECTANGLE
            cornerRadius = 4f * d
            setColor(0x00000000)
            setStroke(
                (1f * d).toInt().coerceAtLeast(1),
                ColorUtils.setAlphaComponent(palette.ink, 0x22),
            )
        }
        view.background = RippleDrawable(
            ColorStateList.valueOf(ColorUtils.setAlphaComponent(palette.accent, 0x28)),
            base,
            null,
        )
        view.setTextColor(palette.accent)
    }

    /** Fluent 主按钮：主题色实心、4dp 圆角。 */
    fun fluentBuyButton(view: TextView, palette: ChatThemePalette = current()) {
        val d = view.resources.displayMetrics.density
        val base = GradientDrawable().apply {
            shape = GradientDrawable.RECTANGLE
            cornerRadius = 4f * d
            setColor(palette.accent)
        }
        view.background = RippleDrawable(
            ColorStateList.valueOf(ColorUtils.setAlphaComponent(0xFFFFFFFF.toInt(), 0x33)),
            base,
            null,
        )
        view.setTextColor(0xFFFFFFFF.toInt())
    }

    // ── Liquid Glass（iOS 26 风格，仅 UGB 商城货架）──

    /** 流体彩雾底：主题色光斑漂在浅底上，供玻璃折射。 */
    fun liquidMesh(view: View, palette: ChatThemePalette = current()) {
        val soft = ColorUtils.blendARGB(palette.pageBg, 0xFFF7F5FA.toInt(), 0.55f)
        val blobA = ColorUtils.setAlphaComponent(palette.accent, 0x66)
        val blobB = ColorUtils.setAlphaComponent(palette.bubbleStart, 0x55)
        val blobC = ColorUtils.setAlphaComponent(palette.bubbleEnd, 0x44)
        val layers = arrayOf(
            GradientDrawable(
                GradientDrawable.Orientation.TL_BR,
                intArrayOf(soft, ColorUtils.blendARGB(soft, palette.pageBg, 0.4f)),
            ),
            GradientDrawable().apply {
                shape = GradientDrawable.OVAL
                setColor(blobA)
            },
            GradientDrawable().apply {
                shape = GradientDrawable.OVAL
                setColor(blobB)
            },
            GradientDrawable().apply {
                shape = GradientDrawable.OVAL
                setColor(blobC)
            },
        )
        val d = view.resources.displayMetrics.density
        view.background = LayerDrawable(layers).apply {
            // 三团光斑错位，模仿液态玻璃下的折射光场
            setLayerInset(1, (-40 * d).toInt(), (-80 * d).toInt(), (80 * d).toInt(), (200 * d).toInt())
            setLayerInset(2, (60 * d).toInt(), (220 * d).toInt(), (-70 * d).toInt(), (-40 * d).toInt())
            setLayerInset(3, (40 * d).toInt(), (80 * d).toInt(), (-30 * d).toInt(), (160 * d).toInt())
        }
    }

    /** Regular Liquid Glass 表面：半透 + 高光描边。 */
    fun liquidGlass(view: View, radiusDp: Float = 26f) {
        val d = view.resources.displayMetrics.density
        val radius = radiusDp * d
        val face = GradientDrawable().apply {
            shape = GradientDrawable.RECTANGLE
            cornerRadius = radius
            setColor(0x99FFFFFF.toInt())
            setStroke((1f * d).toInt().coerceAtLeast(1), 0x66FFFFFF.toInt())
        }
        val sheen = GradientDrawable(
            GradientDrawable.Orientation.TOP_BOTTOM,
            intArrayOf(0x55FFFFFF.toInt(), 0x00FFFFFF),
        ).apply {
            cornerRadii = floatArrayOf(radius, radius, radius, radius, 0f, 0f, 0f, 0f)
        }
        view.background = LayerDrawable(arrayOf(face, sheen)).apply {
            setLayerInset(1, 1, 1, 1, (radiusDp * 0.7f * d).toInt())
        }
    }

    fun liquidGlassPill(view: TextView, palette: ChatThemePalette = current()) {
        val d = view.resources.displayMetrics.density
        val face = GradientDrawable().apply {
            shape = GradientDrawable.RECTANGLE
            cornerRadius = 980f * d
            setColor(0xA8FFFFFF.toInt())
            setStroke((1f * d).toInt().coerceAtLeast(1), 0x73FFFFFF.toInt())
        }
        view.background = RippleDrawable(
            ColorStateList.valueOf(ColorUtils.setAlphaComponent(palette.accent, 0x28)),
            face,
            null,
        )
        view.setTextColor(palette.ink)
    }

    fun liquidCard(view: View, radiusDp: Float = 22f) {
        val d = view.resources.displayMetrics.density
        val radius = radiusDp * d
        view.background = GradientDrawable().apply {
            shape = GradientDrawable.RECTANGLE
            cornerRadius = radius
            setColor(0xD9FFFFFF.toInt())
            setStroke((1f * d).toInt().coerceAtLeast(1), 0x59FFFFFF.toInt())
        }
    }

    fun liquidBuyButton(view: TextView, palette: ChatThemePalette = current()) {
        val d = view.resources.displayMetrics.density
        val base = GradientDrawable().apply {
            shape = GradientDrawable.RECTANGLE
            cornerRadius = 980f * d
            setColor(ColorUtils.setAlphaComponent(palette.accent, 0xE6))
            setStroke((1f * d).toInt().coerceAtLeast(1), 0x88FFFFFF.toInt())
        }
        view.background = RippleDrawable(
            ColorStateList.valueOf(ColorUtils.setAlphaComponent(0xFFFFFFFF.toInt(), 0x40)),
            base,
            null,
        )
        view.setTextColor(0xFFFFFFFF.toInt())
    }
}


