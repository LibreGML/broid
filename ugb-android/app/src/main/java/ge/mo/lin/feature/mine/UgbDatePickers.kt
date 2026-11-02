package ge.mo.lin.feature.mine

import android.content.res.ColorStateList
import android.graphics.Color
import android.graphics.drawable.Drawable
import android.graphics.drawable.RippleDrawable
import android.os.Parcel
import android.os.Parcelable
import android.os.SystemClock
import android.view.View
import android.view.ViewGroup
import android.view.ViewTreeObserver
import android.widget.ImageView
import android.widget.TextView
import androidx.core.graphics.ColorUtils
import androidx.core.graphics.drawable.DrawableCompat
import androidx.fragment.app.FragmentActivity
import com.google.android.material.button.MaterialButton
import com.google.android.material.datepicker.CalendarConstraints
import com.google.android.material.datepicker.CompositeDateValidator
import com.google.android.material.datepicker.DateValidatorPointBackward
import com.google.android.material.datepicker.DateValidatorPointForward
import com.google.android.material.datepicker.MaterialDatePicker
import com.google.android.material.shape.MaterialShapeDrawable
import ge.mo.lin.R
import ge.mo.lin.common.prefs.ChatThemePalette
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.common.util.AgeBounds
import java.util.Calendar
import java.util.Locale
import java.util.TimeZone

/**
 * 资料生日选择器：按当前 ChatTheme 选浅色日历 overlay，
 * 再运行时刷选中日 / 月份胶囊 / 导航箭头，保证主题统一。
 * 可选日强制闭区间年龄 [18, 65]：超出日期在控件内不可点。
 */
object UgbDatePickers {

    fun showBirthday(
        activity: FragmentActivity,
        titleRes: Int,
        initialIso: String?,
        onPicked: (iso: String) -> Unit,
    ) {
        val theme = ChatThemePalette.current()
        val softAccent = softAccent(theme)
        val softFill = softFill(theme)
        val utc = TimeZone.getTimeZone("UTC")
        val earliest = AgeBounds.earliestBirthdayMillis(utc)
        val latest = AgeBounds.latestBirthdayMillis(utc)
        val initialRaw = parseIso(initialIso, utc) ?: defaultMillis(utc)
        val initial = initialRaw.coerceIn(earliest, latest)
        val validator = CompositeDateValidator.allOf(
            listOf(
                DateValidatorPointForward.from(earliest),
                DateValidatorPointBackward.before(latest),
                AgeBandValidator(AgeBounds.MIN, AgeBounds.MAX),
            ),
        )
        val constraints = CalendarConstraints.Builder()
            .setStart(earliest)
            .setEnd(latest)
            .setValidator(validator)
            .setOpenAt(initial)
            .build()
        val picker = MaterialDatePicker.Builder.datePicker()
            .setTitleText(titleRes)
            .setSelection(initial)
            .setCalendarConstraints(constraints)
            .setTheme(calendarThemeRes(theme.id))
            .build()
        picker.addOnPositiveButtonClickListener { millis ->
            val age = AgeBounds.ageYearsFromMillis(millis, utc)
            if (!AgeBounds.contains(age)) {
                UgbTip.show(activity.findViewById(android.R.id.content), R.string.birthday_age_range_tip)
                return@addOnPositiveButtonClickListener
            }
            val c = Calendar.getInstance(utc)
            c.timeInMillis = millis
            onPicked(
                "%04d-%02d-%02d".format(
                    Locale.US,
                    c.get(Calendar.YEAR),
                    c.get(Calendar.MONTH) + 1,
                    c.get(Calendar.DAY_OF_MONTH),
                ),
            )
        }
        picker.show(activity.supportFragmentManager, "ugb_birthday")
        activity.supportFragmentManager.executePendingTransactions()
        val root = picker.dialog?.window?.decorView ?: return
        var lastPaintAt = 0L
        fun paint() = polishCalendar(root, softAccent, softFill)
        val layoutListener = ViewTreeObserver.OnGlobalLayoutListener {
            val now = SystemClock.uptimeMillis()
            if (now - lastPaintAt < 40L) return@OnGlobalLayoutListener
            lastPaintAt = now
            paint()
        }
        root.viewTreeObserver.addOnGlobalLayoutListener(layoutListener)
        picker.dialog?.setOnDismissListener {
            if (root.viewTreeObserver.isAlive) {
                root.viewTreeObserver.removeOnGlobalLayoutListener(layoutListener)
            }
        }
        root.post {
            paint()
            root.postDelayed({ paint() }, 80)
            root.postDelayed({ paint() }, 220)
            root.postDelayed({ paint() }, 480)
        }
    }

    /** 双保险：与 start/end 一致，按周岁 [min,max] 禁选。 */
    private class AgeBandValidator(
        private val minAge: Int,
        private val maxAge: Int,
    ) : CalendarConstraints.DateValidator {
        override fun isValid(date: Long): Boolean {
            val age = AgeBounds.ageYearsFromMillis(date)
            return age in minAge..maxAge
        }

        override fun describeContents(): Int = 0

        override fun writeToParcel(dest: Parcel, flags: Int) {
            dest.writeInt(minAge)
            dest.writeInt(maxAge)
        }

        companion object CREATOR : Parcelable.Creator<AgeBandValidator> {
            override fun createFromParcel(source: Parcel): AgeBandValidator =
                AgeBandValidator(source.readInt(), source.readInt())

            override fun newArray(size: Int): Array<AgeBandValidator?> = arrayOfNulls(size)
        }
    }

    private fun calendarThemeRes(themeId: String): Int = when (themeId) {
        "sky" -> R.style.ThemeOverlay_Ugb_CalendarSky
        "slate" -> R.style.ThemeOverlay_Ugb_CalendarSlate
        "dream" -> R.style.ThemeOverlay_Ugb_CalendarDream
        "teal" -> R.style.ThemeOverlay_Ugb_CalendarTeal
        else -> R.style.ThemeOverlay_Ugb_CalendarPurple
    }

    /** 日历强调色：固定浅色，比聊天 accent 更浅。 */
    fun softAccent(theme: ChatThemePalette): Int = when (theme.id) {
        "sky" -> 0xFF6BC4F5.toInt()
        "slate" -> 0xFF8A96A8.toInt()
        "dream" -> 0xFFF0A8C9.toInt()
        "teal" -> 0xFF5DCFBC.toInt()
        else -> 0xFFB39DDB.toInt()
    }

    fun softFill(theme: ChatThemePalette): Int = when (theme.id) {
        "sky" -> 0xFFECF7FD.toInt()
        "slate" -> 0xFFF2F4F7.toInt()
        "dream" -> 0xFFFFF0F6.toInt()
        "teal" -> 0xFFECF9F6.toInt()
        else -> 0xFFF3EEFA.toInt()
    }

    private fun polishCalendar(root: View?, softAccent: Int, softFill: Int) {
        if (root == null) return
        val density = root.resources.displayMetrics.density
        val gap = (8 * density).toInt()
        walk(root) { view ->
            when (view) {
                is MaterialButton -> polishButton(view, softAccent, softFill, gap)
                else -> polishShape(view, softAccent, softFill)
            }
        }
    }

    private fun polishButton(
        view: MaterialButton,
        softAccent: Int,
        softFill: Int,
        gap: Int,
    ) {
        val label = view.text?.toString().orEmpty()
        val iconOnly = label.isBlank() && view.icon != null
        val cancelLike = label.contains("取消") ||
            label.equals("Cancel", ignoreCase = true) ||
            view.id == android.R.id.button2
        val monthDropdown = label.contains("年") || label.contains("月")
        when {
            cancelLike -> {
                view.setTextColor(0xFF6B7280.toInt())
                view.backgroundTintList = ColorStateList.valueOf(Color.TRANSPARENT)
                view.iconTint = ColorStateList.valueOf(0xFF6B7280.toInt())
            }
            iconOnly -> {
                // 左右翻月：浅底 + 同色系深箭头，留缝
                view.backgroundTintList = ColorStateList.valueOf(softFill)
                view.iconTint = ColorStateList.valueOf(
                    ColorUtils.blendARGB(softAccent, Color.BLACK, 0.22f),
                )
                view.rippleColor = ColorStateList.valueOf(
                    ColorUtils.setAlphaComponent(softAccent, 0x28),
                )
                (view.layoutParams as? ViewGroup.MarginLayoutParams)?.let { lp ->
                    lp.marginStart = gap
                    lp.marginEnd = gap
                    view.layoutParams = lp
                }
            }
            monthDropdown -> {
                // 月份胶囊：浅强调色底 + 白字 + 白下拉箭头
                view.backgroundTintList = ColorStateList.valueOf(softAccent)
                view.setTextColor(Color.WHITE)
                view.iconTint = ColorStateList.valueOf(Color.WHITE)
                view.icon?.mutate()?.let { icon ->
                    DrawableCompat.setTint(DrawableCompat.wrap(icon), Color.WHITE)
                    view.icon = icon
                }
                view.rippleColor = ColorStateList.valueOf(
                    ColorUtils.setAlphaComponent(Color.WHITE, 0x33),
                )
            }
            else -> {
                // 确定
                view.backgroundTintList = ColorStateList.valueOf(softAccent)
                view.setTextColor(Color.WHITE)
                view.iconTint = ColorStateList.valueOf(Color.WHITE)
                view.rippleColor = ColorStateList.valueOf(
                    ColorUtils.setAlphaComponent(Color.WHITE, 0x33),
                )
            }
        }
    }

    private fun polishShape(view: View, softAccent: Int, softFill: Int) {
        val selectedDay = view.isSelected || view.isActivated
        retintDrawable(view.background, softAccent, softFill, forceAccent = selectedDay)
        view.backgroundTintList?.defaultColor?.let { c ->
            if (shouldRetintCalendarFill(c) || selectedDay) {
                val target = when {
                    selectedDay -> softAccent
                    ColorUtils.calculateLuminance(c) > 0.75f -> softFill
                    else -> softAccent
                }
                view.backgroundTintList = ColorStateList.valueOf(target)
            }
        }
        if (view is TextView && selectedDay) {
            view.setTextColor(Color.WHITE)
        }
        if (view is ImageView) {
            val parent = view.parent
            if (parent is MaterialButton) {
                val pl = parent.text?.toString().orEmpty()
                if (pl.contains("年") || pl.contains("月")) {
                    view.imageTintList = ColorStateList.valueOf(Color.WHITE)
                    view.setColorFilter(Color.WHITE)
                    return
                }
            }
            view.imageTintList?.defaultColor?.let { c ->
                if (shouldRetintCalendarFill(c) || Color.alpha(c) > 180) {
                    view.imageTintList = ColorStateList.valueOf(
                        ColorUtils.blendARGB(softAccent, Color.BLACK, 0.18f),
                    )
                }
            }
        }
    }

    private fun retintDrawable(
        drawable: Drawable?,
        softAccent: Int,
        softFill: Int,
        forceAccent: Boolean,
    ) {
        when (drawable) {
            is MaterialShapeDrawable -> {
                val fill = drawable.fillColor?.defaultColor
                if (forceAccent || (fill != null && shouldRetintCalendarFill(fill))) {
                    val target = when {
                        forceAccent -> softAccent
                        fill != null && ColorUtils.calculateLuminance(fill) > 0.75f -> softFill
                        else -> softAccent
                    }
                    drawable.fillColor = ColorStateList.valueOf(target)
                }
            }
            is RippleDrawable -> {
                for (i in 0 until drawable.numberOfLayers) {
                    retintDrawable(drawable.getDrawable(i), softAccent, softFill, forceAccent)
                }
            }
            else -> {
                if (drawable == null || !forceAccent) return
                val wrapped = DrawableCompat.wrap(drawable.mutate())
                DrawableCompat.setTint(wrapped, softAccent)
            }
        }
    }

    /** 任意饱和彩填（含默认紫 / 蓝 / 粉）都刷成当前浅主题色。 */
    private fun shouldRetintCalendarFill(color: Int): Boolean {
        if (Color.alpha(color) < 40) return false
        val hsv = FloatArray(3)
        Color.colorToHSV(color, hsv)
        return hsv[1] >= 0.10f && ColorUtils.calculateLuminance(color) < 0.93f
    }

    private fun walk(view: View, block: (View) -> Unit) {
        block(view)
        if (view is ViewGroup) {
            for (i in 0 until view.childCount) walk(view.getChildAt(i), block)
        }
    }

    private fun parseIso(iso: String?, utc: TimeZone): Long? {
        if (iso.isNullOrBlank()) return null
        return runCatching {
            val parts = iso.split("-")
            val c = Calendar.getInstance(utc)
            c.clear()
            c.set(parts[0].toInt(), parts[1].toInt() - 1, parts[2].toInt())
            c.timeInMillis
        }.getOrNull()
    }

    private fun defaultMillis(utc: TimeZone): Long {
        // 默认落在合法区间中部（约 25 岁），避免打开日历落在禁选区。
        val c = Calendar.getInstance(utc)
        c.set(Calendar.HOUR_OF_DAY, 0)
        c.set(Calendar.MINUTE, 0)
        c.set(Calendar.SECOND, 0)
        c.set(Calendar.MILLISECOND, 0)
        c.add(Calendar.YEAR, -25)
        return c.timeInMillis.coerceIn(
            AgeBounds.earliestBirthdayMillis(utc),
            AgeBounds.latestBirthdayMillis(utc),
        )
    }
}
