<!--
AI-USAGE-INSTRUCTIONS
=====================
本文件是 **Material 3 (Material Components for Android) 组件与 XML 属性权威参考**，
由 Google 官方仓库 material-components/material-components-android（master 分支）
全部模块的 `res/values/attrs.xml` 逐条解析生成。

与平台属性的关键区别（务必遵守）：

1. Material 属性使用 **`app:` 命名空间**，不是 `android:`。
   必须在布局根元素声明 `xmlns:app="http://schemas.android.com/apk/res-auto"`。
2. **必须先应用 Material 主题**：Activity/Application 的 theme 需继承自
   `Theme.Material3.*`（如 `Theme.Material3.DayNight`），否则组件初始化会抛
   "This component requires that you specify a valid TextAppearance attribute" 类错误。
3. **样式与属性是两回事**：M3 中同一组件的不同视觉变体由 **style** 决定，而非属性。
   例如 MaterialButton 的 Filled / Tonal / Outlined / Elevated / Text 五种类型，
   通过 `style="@style/Widget.Material3.Button.*"` 指定；
   TabLayout、Chip、TextInputLayout（outlined/filled）同理。
   不要试图用属性去"拼出"某个变体。
4. **颜色用主题属性引用**，不写死值：`?attr/colorPrimary`、`?attr/colorSurface`、
   `?attr/colorOnPrimary` 等。这是 M3 支持动态配色（Material You）的前提。
5. 主题属性（§4 的颜色/字体/动效/形状）用 `?attr/xxx` 或 `?xxx` 引用，
   定义在主题中，写在控件上时通常作为默认值来源。
6. `layout_*` 前缀属性写在子视图上，由父容器解析。
7. **本文件仅覆盖 Material Components (MDC-Android) 的属性**。
   组件运行所需的平台属性（layout_width/height、padding 等）见平台属性文档。
=====================
-->

# Material 3 组件与 XML 属性参考（官方 MDC-Android 源）

> **来源**：Google 官方仓库 `material-components/material-components-android`（`master` 分支），覆盖全部 **47 个模块**的 `res/values/attrs.xml`。

> **统计**：913 个属性定义、78 个属性组（declare-styleable）、197 个 enum 取值、45 个 flag 取值。

> **命名空间为 `app:`**，需在根元素声明 `xmlns:app="http://schemas.android.com/apk/res-auto"`。


---


## 0. 使用总则


### 最小可用布局

```xml
<LinearLayout xmlns:android="http://schemas.android.com/apk/res/android"
    xmlns:app="http://schemas.android.com/apk/res-auto"
    android:layout_width="match_parent"
    android:layout_height="wrap_content"
    android:orientation="vertical">

    <com.google.android.material.button.MaterialButton
        android:layout_width="wrap_content"
        android:layout_height="wrap_content"
        android:text="确认"
        app:icon="@drawable/ic_check" />

    <com.google.android.material.textfield.TextInputLayout
        android:layout_width="match_parent"
        android:layout_height="wrap_content"
        android:hint="用户名"
        style="@style/Widget.Material3.TextInputLayout.OutlinedBox">

        <com.google.android.material.textfield.TextInputEditText
            android:layout_width="match_parent"
            android:layout_height="wrap_content" />
    </com.google.android.material.textfield.TextInputLayout>
</LinearLayout>
```

### 三条铁律

1. **必须有 Material 主题**。Application/Activity 的 `android:theme` 需继承 `Theme.Material3.*`。
2. **视觉变体靠 style，不靠属性**。按钮类型、输入框外形（outlined/filled）、
   芯片类型、标签样式，都由 `style="@style/Widget.Material3...."` 决定。
3. **颜色引用主题属性**。写 `?attr/colorPrimary` 而不是 `#6750A4`，
   才能跟随动态配色与深色模式。

### 依赖

```gradle
implementation 'com.google.android.material:material:<version>'
```

### 主题属性引用写法

| 场景 | 写法 |
|------|------|
| XML 中引用主题属性 | `?attr/colorPrimary` 或简写 `?colorPrimary` |
| 引用平台主题属性 | `?android:attr/textColorPrimary` |
| 代码中解析 | `MaterialColors.getColor(view, R.attr.colorPrimary)` |


---


## 1. 组件总览


| 模块 | 主要类 | 属性组 | 属性数 |
|------|--------|--------|--------|
| `button` | `MaterialButton`、`MaterialButtonGroup`、`MaterialButtonToggleGroup`、`MaterialSplitButton` | 4 | 72 |
| `textfield` | `TextInputLayout`、`TextInputEditText`、`MaterialAutoCompleteTextView` | 3 | 90 |
| `card` | `MaterialCardView` | 1 | 17 |
| `chip` | `Chip`、`ChipGroup` | 2 | 54 |
| `appbar` | `AppBarLayout`、`MaterialToolbar`、`CollapsingToolbarLayout` | 7 | 71 |
| `navigation` | `NavigationBarView`、`NavigationView` | 3 | 66 |
| `navigationrail` | `NavigationRailView` | 1 | 19 |
| `bottomnavigation` | `BottomNavigationView` | 1 | 6 |
| `tabs` | `TabLayout`、`TabItem` | 2 | 32 |
| `floatingactionbutton` | `FloatingActionButton`、`ExtendedFloatingActionButton` | 4 | 47 |
| `snackbar` | `Snackbar`、`SnackbarLayout` | 2 | 14 |
| `progressindicator` | `LinearProgressIndicator`、`CircularProgressIndicator`、`BaseProgressIndicator` | 3 | 30 |
| `slider` | `Slider`、`RangeSlider` | 2 | 45 |
| `materialswitch` | `MaterialSwitch` | 1 | 9 |
| `switchmaterial` | `SwitchMaterial` | 1 | 1 |
| `checkbox` | `MaterialCheckBox` | 2 | 14 |
| `radiobutton` | `MaterialRadioButton` | 1 | 3 |
| `bottomappbar` | `BottomAppBar` | 1 | 18 |
| `bottomsheet` | `BottomSheetBehavior`、`BottomSheetDialog`、`BottomSheetDialogFragment` | 1 | 31 |
| `sidesheet` | `SideSheetBehavior`、`SideSheetDialog` | 1 | 10 |
| `carousel` | `Carousel`、`CarouselLayoutManager`、`MaskableFrameLayout` | 1 | 1 |
| `search` | `SearchBar`、`SearchView` | 2 | 34 |
| `dialog` | `MaterialAlertDialogBuilder`、`MaterialAlertDialog` | 2 | 11 |
| `datepicker` | `MaterialDatePicker`、`MaterialCalendar`、`MaterialTextInputPicker` | 2 | 36 |
| `timepicker` | `MaterialTimePicker`、`ClockFaceView`、`ClockHandView` | 4 | 13 |
| `divider` | `MaterialDivider`、`MaterialDividerItemDecoration` | 1 | 7 |
| `badge` | `BadgeDrawable` | 1 | 29 |
| `tooltip` | `TooltipDrawable` | 1 | 10 |
| `loadingindicator` | `LoadingIndicator`、`LoadingIndicatorDrawable` | 1 | 8 |
| `imageview` | `ShapeableImageView` | 1 | 11 |
| `textview` | `MaterialTextView` | 1 | 4 |
| `dockedtoolbar` | `DockedToolbarLayout` | 1 | 5 |
| `floatingtoolbar` | `FloatingToolbarLayout` | 1 | 7 |
| `listitem` | `ListItemCardView`、`ListItemRevealLayout`、`ListItemLayout` | 3 | 16 |
| `shape` | `MaterialShapeDrawable`、`ShapeAppearanceModel` | 3 | 33 |


### 内部/辅助模块


| 模块 | 属性数 | 说明 |
|------|--------|------|
| `color` | 59 | **主题属性**：M3 颜色角色（colorPrimary / colorSurface / colorOnSurface…），在主题中定义，用 `?attr/xxx` 引用。 |
| `typography` | 43 | **主题属性**：M3 字体排印比例（textAppearanceDisplayLarge…），用 `?attr/xxx` 引用。 |
| `motion` | 31 | **主题属性**：M3 动效（时长、缓动、弹簧）。 |
| `elevation` | 3 | **主题属性**：高度叠加（elevationOverlay*）。 |
| `resources` | 29 | 共享属性定义（被多个组件复用的公共 attr）。 |
| `ripple` | 1 | 水波纹颜色（被大多数组件复用）。 |
| `animation` | 2 | 显示/隐藏动效 spec（showMotionSpec / hideMotionSpec）。 |
| `menu` | 1 | 弹出菜单背景。 |
| `internal` | 18 | 内部实现用属性，应用开发通常不直接使用。 |
| `overflow` | 6 | 溢出菜单布局。 |
| `focus` | 10 | 焦点环 drawable 属性。 |
| `transition` | 7 | 过渡动画属性。 |


---


## 2. 各组件属性详解


> 组件完整可用属性 = 本节属性 + 平台属性（layout_width/height、padding 等）。


### 2.1 button


**类**：`com.google.android.material.button.MaterialButton`、`com.google.android.material.button.MaterialButtonGroup`、`com.google.android.material.button.MaterialButtonToggleGroup`、`com.google.android.material.button.MaterialSplitButton`


按钮类：MaterialButton 是 M3 主力按钮（Elevated/Filled/Tonal/Outlined/Text 五种样式由 style 决定）。


#### `MaterialButton`（28 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:checked` |  |  | Whether the button can be checked. |
| `android:checkable` |  |  |  |
| `android:insetLeft` |  |  |  |
| `android:insetRight` |  |  |  |
| `android:insetTop` |  |  |  |
| `android:insetBottom` |  |  |  |
| `android:background` |  |  | Background for the MaterialButton. If this is set to a drawable or color, MaterialButton will respect this background and not create its own MaterialShapeDrawable for the background. This means that the insets, shape appearance, and stroke will be ignored. If this attribute is not set or is @empty or @null, a MaterialShapeDrawable will be used for the background based on the insets, shape appearance, and stroke. |
| `app:backgroundTint` |  |  |  |
| `app:backgroundTintMode` |  |  |  |
| `app:elevation` |  |  | Elevation for the MaterialButton. |
| `app:icon` | reference |  | Icon drawable to display at the start of this view. |
| `app:iconSize` | dimension |  | Specifies the width and height to use for the icon drawables. |
| `app:iconPadding` | dimension |  | Padding between icon and button text. |
| `app:iconGravity` | flag | start / textStart / end / textEnd / top / textTop | Specifies how the icon should be positioned on the X axis. |
| `app:iconTint` | color |  | Tint for icon drawable to display. |
| `app:iconTintMode` |  |  | Tint mode for icon drawable to display. |
| `app:secondaryIcon` | reference |  | Secondary drawable to display for this view. |
| `app:secondaryIconGravity` | flag | start / textStart / end / textEnd / top / textTop | Specifies how the secondary icon should be positioned on the X axis. |
| `app:secondaryIconTint` | color |  | Tint for secondary icon drawable to display. |
| `app:secondaryIconTintMode` | enum | src_over / src_in / src_atop / multiply / screen | Tint mode for secondary icon drawable to display. |
| `app:shapeAppearance` |  |  | Shape appearance style reference for MaterialButton. Attribute declaration is in the Shape package. |
| `app:shapeAppearanceOverlay` |  |  | Shape appearance overlay style reference for MaterialButton. To be used to augment attributes declared in the shapeAppearance. Attribute declaration is in the Shape package. |
| `app:strokeColor` |  |  | Specifies the color used to draw the path outline of the button. Attribute type definition is in resources package. |
| `app:strokeWidth` |  |  | Width of the stroke path of the button. Default is 0. Attribute type definition is in resources package. |
| `app:cornerRadius` | dimension |  | Specifies the radius for the corners of the button. Default is 0, for non-rounded corners. |
| `app:rippleColor` |  |  | Ripple color for the button. This may be a color state list, if the desired ripple color should be stateful. Attribute type definition is in resources package. |
| `app:toggleCheckedStateOnClick` | boolean |  | Whether the button toggles the checked state when clicked. |
| `app:opticalCenterEnabled` | boolean |  | Whether to enable optical center. |


#### `MaterialButtonGroup`（8 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:enabled` |  |  | Whether all child buttons are enabled. |
| `app:buttonSizeChange` | reference |  | The reference to the state list of the size change per state of all child buttons. |
| `app:innerCornerSize` | dimension\|fraction\|reference |  | The corner size of inner corners, which are adjacent to neighbor buttons. Can be a dp value as the absolute corner size; a fraction value as the relative corner size; or a reference to a state list corner size. |
| `app:shapeAppearance` |  |  | Shape appearance style reference for MaterialButton. Attribute declaration is in the Shape package. |
| `app:shapeAppearanceOverlay` |  |  | Shape appearance overlay style reference for MaterialButton. To be used to augment attributes declared in the shapeAppearance. Attribute declaration is in the Shape package. |
| `android:spacing` |  |  | The spacing between inclusive buttons. Outlines will overlap, when set to zero or negative. |
| `app:overflowMode` | enum | none / menu / wrap |  |
| `app:overflowButtonIcon` |  |  | The icon of the overflow button of a button group. |


#### `MaterialButtonGroup_Layout`（2 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:layout_overflowIcon` |  |  | The icon of the overflow button of a button group. |
| `app:layout_overflowText` |  |  | The text of the overflow button of a button group. |


#### `MaterialButtonToggleGroup`（8 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:singleSelection` |  |  | Whether only a single button in this group is allowed to be checked at any time. By default, this is false and multiple buttons in this group are allowed to be checked at once. |
| `app:selectionRequired` |  |  | Whether we prevent all child buttons from being deselected. It's false by default. |
| `app:checkedButton` | reference |  | The id of the child button that should be checked by default within this button group. |
| `android:enabled` |  |  | Whether all child buttons are enabled. |
| `app:innerCornerSize` | dimension\|fraction\|reference |  | The corner size of inner corners, which are adjacent to neighbor buttons. Can be a dp value as the absolute corner size; a fraction value as the relative corner size; or a reference to a state list corner size. |
| `app:shapeAppearance` |  |  | Shape appearance style reference for MaterialButton. Attribute declaration is in the Shape package. |
| `app:shapeAppearanceOverlay` |  |  | Shape appearance overlay style reference for MaterialButton. To be used to augment attributes declared in the shapeAppearance. Attribute declaration is in the Shape package. |
| `android:spacing` |  |  | The spacing between inclusive buttons. Outlines will overlap, when set to zero or negative. |


### 2.2 textfield


**类**：`com.google.android.material.textfield.TextInputLayout`、`com.google.android.material.textfield.TextInputEditText`、`com.google.android.material.textfield.MaterialAutoCompleteTextView`


文本框：TextInputLayout 是容器，内部包裹 TextInputEditText。M3 支持 outlined / filled 两种 box 样式。


#### `TextInputLayout`（75 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:enabled` |  |  | Whether the layout is enabled |
| `android:hint` |  |  | The hint to display in the floating label. |
| `android:textColorHint` |  |  | The text color for the hint when the text field is not activated (such as for the resting and disabled states). |
| `android:minEms` |  |  | Makes the text field be at least this many ems wide if its width is set to wrap_content. |
| `android:maxEms` |  |  | Makes the text field be at most this many ems wide if its width is set to wrap_content. |
| `android:minWidth` |  |  | Makes the text field be at least this dimension wide in pixels if its width is set to wrap_content. |
| `android:maxWidth` |  |  | Makes the text field be at most this dimension wide in pixels if its width is set to wrap_content. |
| `app:hintEnabled` | boolean |  | Whether the layout's floating label functionality is enabled. |
| `app:hintAnimationEnabled` | boolean |  | Whether to animate hint state changes. |
| `app:hintTextAppearance` | reference |  | TextAppearance of the hint in the collapsed floating label. |
| `app:hintTextColor` | color |  | Text color of the hint in the collapsed floating label. If set, this takes precedence over hintTextAppearance. |
| `app:expandedHintEnabled` | boolean |  | Whether the hint should occupy the input area when the text field is unpopulated and not focused. |
| `app:helperText` | string |  | The text to display as helper text underneath the text input area. |
| `app:helperTextEnabled` | boolean |  | Whether the layout's helper text functionality is enabled. |
| `app:helperTextTextAppearance` | reference |  | TextAppearance of the helper text displayed underneath the text input area. |
| `app:helperTextTextColor` | color |  | Text color of the helper text displayed underneath the text input area. If set, this takes precedence over helperTextTextAppearance. |
| `app:errorEnabled` | boolean |  | Whether the layout is laid out as if an error will be displayed. |
| `app:errorTextAppearance` | reference |  | TextAppearance of any error message displayed. |
| `app:errorTextColor` | color |  | Text color for any error message displayed. If set, this takes precedence over errorTextAppearance. |
| `app:errorContentDescription` | string |  | Text to set as the content description for the error view. Should be set when the error message has special characters that a screen reader is not able to announce properly. |
| `app:errorAccessibilityLiveRegion` | integer |  | AccessibilityLiveRegion of any error message displayed. |
| `app:errorIconDrawable` | reference |  | End icon to be shown when an error is displayed. |
| `app:errorIconTint` | reference |  | Tint color to use for the error icon. |
| `app:errorIconTintMode` | enum | src_over / src_in / src_atop / multiply / screen | Blending mode used to apply the error icon tint. |
| `app:cursorColor` | color |  | Color for the cursor. If set, this takes precedence over ?attr/colorControlActivated set for the edit text. Note: Only has effect on API levels 28+. |
| `app:cursorErrorColor` | color |  | Error color for the cursor. If null, the cursor color won't change on error. Note: Only has effect on API levels 28+. |
| `app:counterEnabled` | boolean |  | Whether the layout is laid out as if the character counter will be displayed. |
| `app:counterMaxLength` | integer |  | The max length to display in the character counter. |
| `app:counterTextAppearance` | reference |  | TextAppearance of the character counter. |
| `app:counterTextColor` | reference |  | Text color of the character counter. If set, this takes precedence over counterTextAppearance. |
| `app:counterOverflowTextAppearance` | reference |  | TextAppearance of the character counter when the text is longer than the max. |
| `app:counterOverflowTextColor` | reference |  | Text color of the character counter when the text is longer than the max. If set, this takes precedence over counterOverflowTextAppearance. |
| `app:placeholderText` | string |  | The text to display as placeholder text in the text input area. |
| `app:placeholderTextAppearance` | reference |  | TextAppearance of the placeholder text displayed in the text input area. |
| `app:placeholderTextColor` | color |  | Text color of the placeholder text displayed in the text input area. If set, this takes precedence over placeholderTextAppearance. |
| `app:prefixText` | string |  | The text to display as prefix text in the text input area. |
| `app:prefixTextAppearance` | reference |  | TextAppearance of the prefix text displayed in the text input area. |
| `app:prefixTextColor` | color |  | Text color of the prefix text displayed in the text input area. If set, this takes precedence over prefixTextAppearance. |
| `app:suffixText` | string |  | The text to display as suffix text in the text input area. |
| `app:suffixTextAppearance` | reference |  | TextAppearance of the suffix text displayed in the text input area. |
| `app:suffixTextColor` | color |  | Text color of the suffix text displayed in the text input area. If set, this takes precedence over suffixTextAppearance. |
| `app:startIconDrawable` | reference |  | Drawable to use for the start icon. |
| `app:startIconContentDescription` | string |  | Text to set as the content description for the start icon. |
| `app:startIconCheckable` | boolean |  | Whether the start icon is checkable. |
| `app:startIconTint` | color |  | Tint color to use for the start icon. |
| `app:startIconTintMode` | enum | src_over / src_in / src_atop / multiply / screen | Blending mode used to apply the background tint. |
| `app:startIconMinSize` | dimension |  | The minimum size of the start icon. |
| `app:startIconScaleType` | enum | fitXY / fitStart / fitCenter / fitEnd / center / centerCrop / centerInside | The scale type of the start icon. |
| `app:endIconMode` | enum | custom / none / password_toggle / clear_text / dropdown_menu | The end icon mode of the TextInputLayout. It will display one of the end icons detailed below, or no end icon. |
| `app:endIconDrawable` | reference |  | Drawable to use for the end icon. |
| `app:endIconContentDescription` | string |  | Text to set as the content description for the end icon. |
| `app:endIconCheckable` | boolean |  | Whether the end icon is checkable. |
| `app:endIconTint` | color |  | Tint color to use for the end icon. |
| `app:endIconTintMode` | enum | src_over / src_in / src_atop / multiply / screen | Blending mode used to apply the background tint. |
| `app:endIconMinSize` | dimension |  | The minimum size of the end icon |
| `app:endIconScaleType` | enum | fitXY / fitStart / fitCenter / fitEnd / center / centerCrop / centerInside | The scale type of the end icon. |
| `app:boxBackgroundMode` | enum | none / filled / outline | Whether the text input area should be drawn as a filled box, an outline box, or not as a box. |
| `app:boxCollapsedPaddingTop` | dimension |  | Value to use for the EditText's collapsed top padding in box mode. |
| `app:boxCornerRadiusTopStart` | dimension |  | The value to use for the box's top start corner radius when in box mode. |
| `app:boxCornerRadiusTopEnd` | dimension |  | The value to use for the box's top end corner radius when in box mode. |
| `app:boxCornerRadiusBottomStart` | dimension |  | The value to use for the box's bottom start corner radius when in box mode. |
| `app:boxCornerRadiusBottomEnd` | dimension |  | The value to use for the box's bottom end corner radius when in box mode. |
| `app:boxStrokeColor` | color |  | The color to use for the box's stroke when in outline box mode. |
| `app:boxStrokeErrorColor` | color |  | The color to use for the box's stroke in outline box mode when an error is being displayed. If not set, it defaults to errorTextColor if on error state, or to counterOverflowTextColor if on overflow state. |
| `app:boxBackgroundColor` | color |  | The color to use for the box's background color when in filled box mode. If a non-stateful color resource is specified, default colors will be used for the hover and disabled states. |
| `app:boxStrokeWidth` | dimension |  | The value to use for the box's stroke when in outline box mode, or for the underline stroke in filled mode. |
| `app:boxStrokeWidthFocused` | dimension |  | The value to use for the focused box's stroke when in outline box mode, or for the focused underline stroke in filled mode.. |
| `app:shapeAppearance` |  |  | Shape appearance style reference for TextInputLayout. Attribute declaration is in the Shape package. |
| `app:shapeAppearanceOverlay` |  |  | Shape appearance overlay style reference for TextInputLayout. To be used to augment attributes declared in the shapeAppearance. Attribute declaration is in the Shape package. |
| `app:passwordToggleEnabled` | boolean |  | Whether the view will display a toggle when the EditText has a password. Deprecated. The view's end icon should be specified via endIconMode instead. |
| `app:passwordToggleDrawable` | reference |  | Drawable to use as the password input visibility toggle icon. Deprecated. Use endIconDrawable instead. |
| `app:passwordToggleContentDescription` | string |  | Text to set as the content description for the password input visibility toggle. Deprecated. Use endIconContentDescription instead. |
| `app:passwordToggleTint` | color |  | Icon to use for the password input visibility toggle Deprecated. Use endIconTint instead. |
| `app:passwordToggleTintMode` | enum | src_over / src_in / src_atop / multiply / screen | Blending mode used to apply the background tint. Deprecated. Use endIconTintMode instead. |
| `app:hintMaxLines` | integer |  | Max number of lines that can be displayed in the resting and floating hint. |


#### `TextInputEditText`（1 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:textInputLayoutFocusedRectEnabled` | boolean |  | Whether the TextInputEditText should use the TextInputLayout's focused rectangle instead of its own. |


#### `MaterialAutoCompleteTextView`（7 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:inputType` |  |  |  |
| `android:popupElevation` |  |  |  |
| `app:simpleItemLayout` | reference |  | The default layout used to inflate auto-complete items |
| `app:simpleItems` | reference |  | The default auto-completion items in a string array |
| `app:simpleItemSelectedColor` | color |  | The color of the default selected item of the dropdown list. |
| `app:simpleItemSelectedRippleColor` | color |  | The ripple color of the default selected item of the dropdown list. |
| `app:dropDownBackgroundTint` | color |  | The container color of the dropdown menu. |


### 2.3 card


**类**：`com.google.android.material.card.MaterialCardView`


卡片容器。


#### `MaterialCardView`（13 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:checkable` |  |  | Whether the card can be checked. |
| `app:cardForegroundColor` | color |  | Foreground color for CardView. |
| `app:checkedIcon` |  |  | Check icon drawable. |
| `app:checkedIconTint` |  |  | Tint color for the checked icon. |
| `app:checkedIconSize` | dimension |  | Check icon size for Checkable Cards |
| `app:checkedIconMargin` | dimension |  | Check icon margin for Checkable Cards |
| `app:checkedIconGravity` | enum | TOP_END / TOP_START / BOTTOM_END / BOTTOM_START | Specifies how the checked icon should be positioned. |
| `app:rippleColor` |  |  | Ripple color for the Card. |
| `app:state_dragged` | boolean |  | State when a Card is being dragged. |
| `app:strokeColor` |  |  | Specifies the color used to draw the path outline of the card. Attribute type definition is in resources package. |
| `app:strokeWidth` |  |  | Width of the stroke path of the card. Default is 0. Attribute type definition is in resources package. |
| `app:shapeAppearance` |  |  | Shape appearance style reference for MaterialCardView. Attribute declaration is in the shape package. |
| `app:shapeAppearanceOverlay` |  |  | Shape appearance overlay style reference for MaterialCardView. To be used to augment attributes declared in the shapeAppearance. Attribute declaration is in the shape package. |


### 2.4 chip


**类**：`com.google.android.material.chip.Chip`、`com.google.android.material.chip.ChipGroup`


芯片：Action / Filter / Input / Choice 类型由 style 决定。


#### `Chip`（44 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:chipSurfaceColor` | color |  | Surface layer color to apply to the chip. Do not expose publicly because there is no public getter/setter and the user doesn't need to configure this. |
| `app:chipBackgroundColor` | color |  | Background color to apply to the chip. |
| `app:chipMinHeight` | dimension |  | Min height to apply to the chip. Total height includes stroke width. |
| `app:chipCornerRadius` | dimension |  | Corner radius to apply to the chip's shape. |
| `app:chipStrokeColor` | color |  | Stroke color to apply to the chip's outline. |
| `app:chipStrokeWidth` | dimension |  | Stroke width to apply to the chip's outline. |
| `app:rippleColor` |  |  | Ripple color to apply to the chip. |
| `app:chipMinTouchTargetSize` | dimension |  | Minimum size of chip's touch target, by default, Android recommended 48dp. |
| `app:ensureMinTouchTargetSize` |  |  | Whether to extend the bounds of chip to meet chipMinTouchTargetSize. |
| `android:text` |  |  | Text to display on the chip. |
| `android:textAppearance` |  |  | Default appearance of text: color, typeface, size, and style. |
| `app:fontVariationSettings` |  |  | Font variation settings. app namespace takes precedence over android. |
| `android:fontVariationSettings` |  |  |  |
| `android:textColor` |  |  | Text color. Overrides the color set in the textAppearance |
| `android:textSize` |  |  | Text size. Overrides the size set in the textAppearance |
| `android:ellipsize` |  |  | If set, causes words that are longer than the view is wide to be ellipsized instead of truncated at the end. |
| `android:maxWidth` |  |  | Make the Chip to be at most this many pixels wide. |
| `app:chipIconVisible` | boolean |  | Whether to show the chip icon. |
| `app:chipIconEnabled` | boolean |  | Deprecated. Use chipIconVisible instead. |
| `app:chipIcon` | reference |  | Icon drawable to display at the start of the chip. |
| `app:chipIconTint` | color |  | Tint to apply to the chip icon. |
| `app:chipIconSize` | dimension |  | Size of the chip's icon and checked icon. |
| `app:closeIconVisible` | boolean |  | Whether to show the close icon. |
| `app:closeIconEnabled` | boolean |  | Deprecated. Use closeIconVisible instead. |
| `app:closeIcon` | reference |  | Close icon drawable to display at the end of the chip. |
| `app:closeIconTint` | color |  | Tint to apply to the chip's close icon. |
| `app:closeIconSize` | dimension |  | Size of the chip's close icon. |
| `android:checkable` |  |  | Whether the chip can be checked. If false, the chip will act as a button. |
| `app:checkedIconVisible` | boolean |  | Whether to show the checked icon. |
| `app:checkedIconEnabled` | boolean |  | Deprecated. Use checkedIconVisible instead |
| `app:checkedIcon` |  |  | Check icon drawable to overlay the chip's icon. |
| `app:checkedIconTint` |  |  | Tint to apply to the chip's checked icon. |
| `app:showMotionSpec` |  |  | Motion spec for show animation. This should be a MotionSpec resource. |
| `app:hideMotionSpec` |  |  | Motion spec for hide animation. This should be a MotionSpec resource. |
| `app:shapeAppearance` |  |  | Shape appearance style reference for Chip. Attribute declaration is in the Shape package. |
| `app:shapeAppearanceOverlay` |  |  | Shape appearance overlay style reference for Chip. To be used to augment attributes declared in the shapeAppearance. Attribute declaration is in the Shape package. |
| `app:chipStartPadding` | dimension |  | The following attributes are adjustable padding on the chip, listed from start to end. Chip starts here. Padding at the start of the chip, before the icon. |
| `app:iconStartPadding` | dimension |  | Padding at the start of the icon, after the start of the chip. If icon exists. |
| `app:iconEndPadding` | dimension |  | Icon is here. Padding at the end of the icon, before the text. If icon exists. |
| `app:textStartPadding` | dimension |  | Padding at the start of the text, after the icon. |
| `app:textEndPadding` | dimension |  | Text is here. Padding at the end of the text, before the close icon. |
| `app:closeIconStartPadding` | dimension |  | Padding at the start of the close icon, after the text. If close icon exists. |
| `app:closeIconEndPadding` | dimension |  | Close icon is here. Padding at the end of the close icon, before the end of the chip. If close icon exists. |
| `app:chipEndPadding` | dimension |  | Padding at the end of the chip, after the close icon. |


#### `ChipGroup`（7 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:chipSpacing` | dimension |  | Horizontal and vertical spacing between chips in this group. |
| `app:chipSpacingHorizontal` | dimension |  | Horizontal spacing between chips in this group. |
| `app:chipSpacingVertical` | dimension |  | Vertical spacing between chips in this group. |
| `app:singleLine` | boolean |  | Constrains the chips in this group to a single horizontal line. By default, this is false and the chips in this group will reflow to multiple lines. If you set this to true, you'll usually want to wrap this ChipGroup in a HorizontalScrollView. |
| `app:singleSelection` |  |  | Whether only a single chip in this group is allowed to be checked at any time. By default, this is false and multiple chips in this group are allowed to be checked at once. |
| `app:selectionRequired` |  |  | Whether we prevent all child chips from being deselected. It's false by default. |
| `app:checkedChip` | reference |  | The id of the child chip that should be checked by default within this chip group. |


### 2.5 appbar


**类**：`com.google.android.material.appbar.AppBarLayout`、`com.google.android.material.appbar.MaterialToolbar`、`com.google.android.material.appbar.CollapsingToolbarLayout`


顶部应用栏与折叠工具栏。


#### `AppBarLayout`（9 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:elevation` |  |  | Deprecated. Elevation is now controlled via a state list animator. |
| `android:background` |  |  |  |
| `app:expanded` |  |  | The initial expanded state for the AppBarLayout. This only takes effect when this view is a direct child of a CoordinatorLayout. |
| `android:keyboardNavigationCluster` |  |  |  |
| `android:touchscreenBlocksFocus` |  |  |  |
| `app:liftOnScroll` | boolean |  | Whether the AppBarLayout should lift on scroll. If set to true, the AppBarLayout will animate to the lifted, or elevated, state when content is scrolled beneath it. Requires `app:layout_behavior="@string/appbar_scrolling_view_behavior` to be set on the scrolling sibling (e.g., `NestedScrollView`, `RecyclerView`, etc.). Default is false. |
| `app:liftOnScrollTargetViewId` | reference |  | The id of the view that the AppBarLayout should use to determine whether it should be lifted (i.e., only if `liftOnScroll` is set to true). If this id is not set, the AppBarLayout will use the target view provided by nested scrolling to determine whether it should be lifted. |
| `app:liftOnScrollColor` | color |  | The color of the app bar when lifted, if lift on scroll is enabled. If null, the color is determined by the elevation overlay. |
| `app:statusBarForeground` | color |  | The drawable to display in front of the layout's content, but behind the status bar. Only works on Lollipop when used together with android:fitSystemWindows="true". |


#### `AppBarLayoutStates`（4 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:state_collapsed` | boolean |  | @deprecated in favor of `state_lifted`. |
| `app:state_collapsible` | boolean |  | @deprecated in favor of `state_liftable`. |
| `app:state_lifted` | boolean |  | State value for com.google.android.material.appbar.AppBarLayout set when the view is lifted (elevated). |
| `app:state_liftable` | boolean |  | State value for com.google.android.material.appbar.AppBarLayout set when the view is liftable (e.g., elevates on collapse or scroll). |


#### `AppBarLayout_Layout`（3 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:layout_scrollFlags` | flag | noScroll / scroll / exitUntilCollapsed / enterAlways / enterAlwaysCollapsed / snap / snapMargins |  |
| `app:layout_scrollEffect` | enum | none / compress |  |
| `app:layout_scrollInterpolator` | reference |  | An interpolator to use when scrolling this View. Only takes effect when View is scrollable. |


#### `ScrollingViewBehavior_Layout`（1 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:behavior_overlapTop` | dimension |  | The amount that the scrolling view should overlap the bottom of any AppBarLayout |


#### `CollapsingToolbarLayout`（33 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:expandedTitleMargin` | dimension |  | Specifies extra space on the start, top, end and bottom sides of the the expanded title text. Margin values should be positive. |
| `app:expandedTitleMarginStart` | dimension |  | Specifies extra space on the start side of the the expanded title text. Margin values should be positive. |
| `app:expandedTitleMarginTop` | dimension |  | Specifies extra space on the top side of the the expanded title text. Margin values should be positive. |
| `app:expandedTitleMarginEnd` | dimension |  | Specifies extra space on the end side of the the expanded title text. Margin values should be positive. |
| `app:expandedTitleMarginBottom` | dimension |  | Specifies extra space on the bottom side of the the expanded title text. Margin values should be positive. |
| `app:expandedTitleSpacing` | dimension |  | Specifies space between the title and subtitle. |
| `app:expandedTitleTextAppearance` | reference |  | The text appearance of the CollapsingToolbarLayout's title when it is fully 'expanded' |
| `app:collapsedTitleTextAppearance` | reference |  | The text appearance of the CollapsingToolbarLayouts title when it is fully 'collapsed' |
| `app:expandedSubtitleTextAppearance` | reference |  | The text appearance of the CollapsingToolbarLayout's subtitle when it is fully 'expanded' |
| `app:collapsedSubtitleTextAppearance` | reference |  | The text appearance of the CollapsingToolbarLayouts subtitle when it is fully 'collapsed' |
| `app:titleTextEllipsize` | enum | start / middle / end / marquee | The text ellipsize of the collapsedToolbarLayout title |
| `app:expandedTitleTextColor` | color\|reference |  | The text color of the CollapsingToolbarLayout's title when it is fully 'expanded' |
| `app:collapsedTitleTextColor` | color\|reference |  | The text color of the CollapsingToolbarLayouts title when it is fully 'collapsed' |
| `app:expandedSubtitleTextColor` | color\|reference |  | The text color of the CollapsingToolbarLayout's subtitle when it is fully 'expanded' |
| `app:collapsedSubtitleTextColor` | color\|reference |  | The text color of the CollapsingToolbarLayouts subtitle when it is fully 'collapsed' |
| `app:contentScrim` | color |  | The drawable to use as a scrim on top of the CollapsingToolbarLayouts content when it has been scrolled sufficiently off screen. |
| `app:statusBarScrim` | color |  | The drawable to use as a scrim for the status bar content when the CollapsingToolbarLayout has been scrolled sufficiently off screen. Only works on Lollipop when used together with android:fitSystemWindows="true". |
| `app:toolbarId` | reference |  | The id of the primary Toolbar child that you wish to use for the purpose of collapsing. This Toolbar descendant view does not need to be a direct child of the layout. If you do not set this, the first direct Toolbar child found will be used. |
| `app:scrimVisibleHeightTrigger` | dimension |  | Specifies the amount of visible height in pixels used to define when to trigger a scrim visibility change. |
| `app:scrimAnimationDuration` | integer |  | Specifies the duration used for scrim visibility animations. |
| `app:collapsedTitleGravity` | flag | top / bottom / left / right / center_vertical / fill_vertical / center_horizontal / center / start / end | Specifies how the title should be positioned when collapsed. |
| `app:expandedTitleGravity` | flag | top / bottom / left / right / center_vertical / fill_vertical / center_horizontal / center / start / end | Specifies how the title should be positioned when expanded. |
| `app:titleEnabled` | boolean |  | Whether the CollapsingToolbarLayout should draw its own collapsing title. |
| `app:title` |  |  | The title to show when titleEnabled is set to true. |
| `app:subtitle` |  |  | The title to show when titleEnabled is set to true. |
| `app:titleCollapseMode` | enum | scale / fade | Mode to specify the effect used to collapse and expand the title text. |
| `app:maxLines` | integer |  | The maximum number of lines to display the title in the expanded state. Experimental Feature. |
| `app:titleMaxLines` | integer |  |  |
| `app:subtitleMaxLines` | integer |  | The maximum number of lines to display the subtitle in the expanded state. Experimental Feature. |
| `app:forceApplySystemWindowInsetTop` | boolean |  | Whether the system window inset top should be applied regardless of what the layout_height is set to. Experimental Feature. |
| `app:extraMultilineHeightEnabled` | boolean |  | Whether extra height should be added when the title text spans across multiple lines. Experimental Feature. |
| `app:titlePositionInterpolator` | reference |  | The interpolator to use when animating the title position from collapsed to expanded and vice versa. |
| `app:collapsedTitleGravityMode` | enum | entireSpace / availableSpace | The mode in which the gravity of the collapsed title is calculated. |


#### `CollapsingToolbarLayout_Layout`（2 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:layout_collapseMode` | enum | none / pin / parallax |  |
| `app:layout_collapseParallaxMultiplier` | float |  | The multiplier used when layout_collapseMode is set to 'parallax'. The value should be between 0.0 and 1.0. |


#### `MaterialToolbar`（7 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:navigationIconTint` |  |  | The tint color for the navigation button icon drawable corresponding to the "app:navigationIcon" attribute. |
| `app:titleCentered` | boolean |  | Whether the title text corresponding to the "app:title" attribute should be centered horizontally within the toolbar. Default is false. |
| `app:subtitleCentered` | boolean |  | Whether the subtitle text corresponding to the "app:subtitle" attribute should be centered horizontally within the toolbar. Default is false. |
| `app:logoAdjustViewBounds` | boolean |  | adjust view bounds for logo's imageView. |
| `app:logoScaleType` | enum | matrix / fitXY / fitStart / fitCenter / fitEnd / center / centerCrop / centerInside | scale type for logo's imageView. |
| `app:shapeAppearance` |  |  | Shape appearance style reference for MaterialToolbar. Attribute declaration is in the Shape package. |
| `app:shapeAppearanceOverlay` |  |  | Shape appearance overlay style reference for MaterialToolbar. To be used to augment attributes declared in the shapeAppearance. Attribute declaration is in the Shape package. |


### 2.6 navigation


**类**：`com.google.android.material.navigation.NavigationBarView`、`com.google.android.material.navigation.NavigationView`


底部导航栏与侧边导航。NavigationBarView 是 BottomNavigationView / NavigationRailView 的基类。


#### `NavigationBarView`（24 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:backgroundTint` |  |  | Background tint for the navigation bar. |
| `app:menu` | reference |  | The menu resource to inflate and populate items from. Attribute type definition is in navigation package. |
| `app:labelVisibilityMode` | enum | auto / selected / labeled / unlabeled | Whether navigation items display with a label, without a label, or with a label during selected state. Can also be "auto", which uses the item count to determine whether to show or hide the label. |
| `app:itemBackground` | reference |  | The background for the navigation items. Attribute type definition is in navigation package. |
| `app:itemRippleColor` | color |  | The ColorStateList to use for a ripple background. This only exists because creating ripples in drawable xml based on theme colors is not supported pre-23. This will be ignored if itemBackground is set. |
| `app:itemIconSize` | dimension |  | The size to provide for the navigation item icons. |
| `app:itemIconTint` | color |  | The tint to apply to the navigation item icons. Attribute type definition is in navigation package. |
| `app:itemTextAppearanceInactive` | reference |  | The text appearance to apply to the inactive navigation item labels. Setting android:textColor in itemTextAppearanceInactive will take precedence over android:textColor in itemTextAppearanceActive. Instead, set itemTextColor with a ColorStateList to make the text color stateful. |
| `app:itemTextAppearanceActive` | reference |  | The text appearance to apply to the active navigation item label. You should not set android:textColor in itemTextAppearanceActive. Instead, set itemTextColor to a ColorStateList to make the text color stateful. |
| `app:horizontalItemTextAppearanceInactive` | reference |  | The text appearance to apply to the inactive navigation item label when the item is in the horizontal layout (ie. the start icon gravity configuration). Setting android:textColor in horizontalItemTextAppearanceInactive will take precedence over android:textColor in horizontalItemTextAppearanceActive. Instead, set itemTextColor with a ColorStateList to make the text color stateful. This attr takes precedence over itemTextAppearanceInactive for horizontal items. |
| `app:horizontalItemTextAppearanceActive` | reference |  | The text appearance to apply to the active navigation item label when the item is in the horizontal layout (ie. the start icon gravity configuration). You should not set android:textColor in horizontalItemTextAppearanceActive. Instead, set itemTextColor to a ColorStateList to make the text color stateful. This attr takes precedence over itemTextAppearanceActive for horizontal items. |
| `app:itemTextAppearanceActiveBoldEnabled` | boolean |  | Whether the active navigation item is bold. Attribute type definition is in navigation package. |
| `app:itemTextColor` |  |  | The color to apply to the navigation items' text. Setting itemTextColor will take precedence over android:textColor in itemTextAppearanceInactive or itemTextAppearanceActive. Attribute type definition is in navigation package. |
| `app:itemPaddingTop` | dimension |  | The distance from the top of the icon/active indicator to the top of the navigation bar item. |
| `app:itemPaddingBottom` | dimension |  | The distance from the bottom of the label to the bottom of the navigation bar item. |
| `app:activeIndicatorLabelPadding` | dimension |  | Padding between the active indicator container and label. |
| `app:iconLabelHorizontalSpacing` | dimension |  | The horizontal spacing between the icon and label which will show when the item is in its horizontal configuration (ie. the start icon gravity configuration). |
| `app:itemActiveIndicatorStyle` | reference |  | The style used for each navigation item's active indicator |
| `app:elevation` |  |  | The elevation to use for the navigation bar view |
| `app:itemIconGravity` | enum | top / start | The item's icon gravity which determines the layout configuration of the navigation item. |
| `app:itemGravity` | enum | top_center / center / start_center | The gravity of the item within the Navigation Bar |
| `app:measureBottomPaddingFromLabelBaseline` | boolean |  | Measure the item's bottom padding from the baseline of the label, not the bottom of its view. |
| `app:labelFontScalingEnabled` | boolean |  | Whether or not to scale the label with the font size. |
| `app:labelMaxLines` | integer |  | The maximum number of lines the label can be. |


#### `NavigationBarActiveIndicator`（12 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:color` |  |  | The color to be used for the navigation item's active indicator. |
| `android:width` |  |  | The desired width of the navigation items' active indicator. |
| `android:height` |  |  | The desired height of the navigation items' active indicator. |
| `app:shapeAppearance` |  |  | The shape appearance style to be used for the navigation items' active indicator. |
| `app:marginHorizontal` | dimension |  | The start and end margin used by the navigation items' active indicator. |
| `app:expandedWidth` | dimension | match_parent / wrap_content | The desired width of the navigation items' active indicator when it is expanded to wrap the item content. |
| `app:expandedHeight` | dimension |  | The desired height of the navigation items' active indicator when it is expanded to wrap the item content. |
| `app:expandedMarginHorizontal` | dimension |  | The start and end margin used by the navigation items' active indicator when it is expanded to wrap the item content. |
| `app:expandedActiveIndicatorPaddingStart` | dimension |  | The start padding of an items' active indicator when it is expanded to wrap the item content. |
| `app:expandedActiveIndicatorPaddingEnd` | dimension |  | The end padding of an items' active indicator when it is expanded to wrap the item content. |
| `app:expandedActiveIndicatorPaddingTop` | dimension |  | The top padding of an items' active indicator when it is expanded to wrap the item content. |
| `app:expandedActiveIndicatorPaddingBottom` | dimension |  | The bottom padding of an items' active indicator when it is expanded to wrap the item content. |


#### `NavigationView`（38 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:background` |  |  |  |
| `android:fitsSystemWindows` |  |  |  |
| `android:layout_gravity` |  |  |  |
| `android:maxWidth` |  |  |  |
| `app:elevation` |  |  | The elevation to use for the navigation bar view |
| `app:menu` | reference |  | The menu resource to inflate and populate items from. Attribute type definition is in navigation package. |
| `app:subheaderColor` | reference\|color |  |  |
| `app:subheaderTextAppearance` | reference |  |  |
| `app:itemIconTint` | color |  | The tint to apply to the navigation item icons. Attribute type definition is in navigation package. |
| `app:itemTextColor` |  |  | The color to apply to the navigation items' text. Setting itemTextColor will take precedence over android:textColor in itemTextAppearanceInactive or itemTextAppearanceActive. Attribute type definition is in navigation package. |
| `app:itemBackground` | reference |  | The background for the navigation items. Attribute type definition is in navigation package. |
| `app:itemRippleColor` | color |  | The ColorStateList to use for a ripple background. This only exists because creating ripples in drawable xml based on theme colors is not supported pre-23. This will be ignored if itemBackground is set. |
| `app:itemTextAppearance` | reference |  |  |
| `app:itemTextAppearanceActiveBoldEnabled` | boolean |  | Whether the active navigation item is bold. Attribute type definition is in navigation package. |
| `app:headerLayout` |  |  | Layout resource to inflate as the header |
| `app:itemHorizontalPadding` | dimension |  | Horizontal padding (left and right) of navigation items, around the icon & text |
| `app:itemVerticalPadding` | dimension |  | Vertical padding (top and bottom) of navigation items. |
| `app:itemIconPadding` | dimension |  | Padding between the icon and the text for navigation items that display an icon |
| `app:itemIconSize` | dimension |  | The size to provide for the navigation item icons. |
| `app:itemMaxLines` | integer |  | Makes the TextView of the item text be at most this many lines tall. |
| `app:itemShapeAppearance` |  |  | Shape appearance style reference for the shaped item background. To use the shaped item background, either itemShapeAppearance or itemShapeAppearanceOverlay must be set and itemBackground must be null so that it can be set programmatically. |
| `app:itemShapeAppearanceOverlay` |  |  | Shape appearance overlay style reference for item background. To be used to augment attributes declared in itemShapeAppearance. To use the shaped item background, either itemShapeAppearance or itemShapeAppearanceOverlay must be set and itemBackground must be null so that it can be set programmatically. |
| `app:itemShapeInsetStart` | dimension |  | Inset start margin for the item background shape. Used if itemBackground isn't set and there is an itemShapeAppearance or itemShapeAppearanceOverlay. |
| `app:itemShapeInsetTop` | dimension |  | Inset top margin for the item background shape. Used if itemBackground isn't set and there is an itemShapeAppearance or itemShapeAppearanceOverlay. |
| `app:itemShapeInsetEnd` | dimension |  | Inset end margin for the item background shape. Used if itemBackground isn't set and there and there is an itemShapeAppearance or itemShapeAppearanceOverlay. |
| `app:itemShapeInsetBottom` | dimension |  | Inset bottom margin for the item background shape. Used if itemBackground isn't set and there is an itemShapeAppearance or itemShapeAppearanceOverlay. |
| `app:itemShapeFillColor` | color |  | Fill color for the item background shape. Used if itemBackground isn't set and there is an itemShapeAppearance or itemShapeAppearanceOverlay. |
| `app:shapeAppearance` |  |  | The shape appearance style to be used for the navigation items' active indicator. |
| `app:shapeAppearanceOverlay` |  |  | Shape appearance overlay style reference for NavigationView. To be used to augment attributes declared in the shapeAppearance. Attribute declaration is in the Shape package. |
| `app:topInsetScrimEnabled` | boolean |  | Whether or not the navigation view should draw a scrim behind the top window inset, usually the status bar, when drawing edge to edge. |
| `app:bottomInsetScrimEnabled` | boolean |  | Whether or not the navigation view should draw a scrim behind the bottom window inset, usually the navigation area, when drawing edge to edge. |
| `app:startInsetScrimEnabled` | boolean |  | Whether or not the navigation view should draw a scrim behind the start window inset when drawing edge to edge. |
| `app:endInsetScrimEnabled` | boolean |  | Whether or not the navigation view should draw a scrim behind the end window inset when drawing edge to edge. |
| `app:dividerInsetStart` |  |  | The distance between the start of the navigation view container and a menu divider. |
| `app:dividerInsetEnd` |  |  | The distance between the end of the navigation view container and a menu divider. |
| `app:subheaderInsetStart` | dimension |  | The distance between the start of the navigation view container and a menu group label. |
| `app:subheaderInsetEnd` | dimension |  | The distance between the end of the navigation view container and a menu group label. |
| `app:drawerLayoutCornerSize` | dimension |  | Corner size for the exposed corners (those not attached to the side of the screen) when the navigation view is placed inside a drawer layout. |


### 2.7 navigationrail


**类**：`com.google.android.material.navigationrail.NavigationRailView`


侧边导航栏（宽屏/平板）。


#### `NavigationRailView`（18 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:itemMinHeight` | dimension |  | The minimum height of each menu item when the navigation rail. If not set, the min height will be the same as the width of the rail. |
| `app:collapsedItemMinHeight` | dimension |  | The minimum height of each menu item when the navigation rail is collapsed. If set, this value overrides itemMinHeight when the navigation rail is collapsed. |
| `app:expandedItemMinHeight` | dimension |  | The minimum height of each menu item when the navigation rail is expanded. If set, this value overrides itemMinHeight when the navigation rail is expanded. |
| `app:expandedMinWidth` | dimension |  | The min width of the navigation rail when it is expanded. |
| `app:expandedMaxWidth` | dimension |  | The max width of the navigation rail when it is expanded. |
| `app:headerLayout` |  |  | Specifies the layout that will be used to create the header view, if any |
| `app:headerMarginBottom` | dimension |  | The bottom margin of the header |
| `app:contentMarginTop` | dimension |  | The top margin of the content of the navigation rail. |
| `app:itemSpacing` | dimension |  | The spacing between the navigation rail items. |
| `app:menuGravity` | enum | top / center / bottom | Specifies how the navigation rail destinations should be aligned as a group. |
| `app:paddingTopSystemWindowInsets` |  |  | Whether the navigation rail should apply padding to have its menu items and optional header below the top window insets. |
| `app:paddingBottomSystemWindowInsets` |  |  | Whether the navigation rail should apply padding to have its menu items above the bottom window insets. |
| `app:paddingStartSystemWindowInsets` |  |  | Whether the navigation rail should apply any padding to its start to account for any system window insets. |
| `app:shapeAppearance` |  |  | Shape appearance style reference for NavigationRail. Attribute declaration is in the Shape package. |
| `app:shapeAppearanceOverlay` |  |  | Shape appearance overlay style reference for NavigationRail. To be used to augment attributes declared in the shapeAppearance. Attribute declaration is in the Shape package. |
| `app:expanded` |  |  | Whether or not to start the NavigationRailView in its expanded state. |
| `app:scrollingEnabled` | boolean |  | Whether or not to enable scrolling in the NavigationRail. |
| `app:submenuDividersEnabled` | boolean |  | Whether or not to add a divider between every submenu. |


### 2.8 bottomnavigation


**类**：`com.google.android.material.bottomnavigation.BottomNavigationView`


底部导航（M3 中通常由 NavigationBarView 承担）。


#### `BottomNavigationView`（5 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:itemHorizontalTranslationEnabled` | boolean |  | Whether the items translate horizontally when in "selected" label visibility mode. |
| `android:minHeight` |  |  | The min height this view should maintain. |
| `app:compatShadowEnabled` | boolean |  | Whether or not to add a shadow with a divider that is compatible across pre-21 legacy backgrounds. [已废弃] The attribute has no effect, as the library no longer supports pre-Lollipop. |
| `app:shapeAppearance` |  |  | Shape appearance style reference for BottomNavigationView. Attribute declaration is in the Shape package. |
| `app:shapeAppearanceOverlay` |  |  | Shape appearance overlay style reference for BottomNavigationView. To be used to augment attributes declared in the shapeAppearance. Attribute declaration is in the Shape package. |


### 2.9 tabs


**类**：`com.google.android.material.tabs.TabLayout`、`com.google.android.material.tabs.TabItem`


标签页。


#### `TabLayout`（27 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:tabIndicatorColor` | color |  | Color of the indicator used to show the currently selected tab. |
| `app:tabIndicatorHeight` | dimension |  | [已废弃] Instead, set the intrinsic size of the custom drawable provided to the tabIndicator attribute in order to change the indicator height. For example, this can be done by setting the property in a resource. |
| `app:tabContentStart` | dimension |  | Position in the Y axis from the starting edge that tabs should be positioned from. |
| `app:tabBackground` | reference |  | Reference to a background to be applied to tabs. |
| `app:tabIndicator` | reference |  | Reference to a drawable to use as selection indicator for tabs. If this attribute is not specified, indicator defaults to a line along the bottom of the tab. |
| `app:tabIndicatorGravity` | enum | bottom / center / top / stretch | Gravity constant for tab selection indicator. |
| `app:tabIndicatorAnimationDuration` | integer |  | Duration in milliseconds for the animation of the selection indicator from one tab item to another. |
| `app:tabIndicatorFullWidth` | boolean |  | Whether the selection indicator width should fill the full width of the tab item, or if it should be fitted to the content of the tab text label. If no text label is present, it will be set to the width of the icon or to a minimum width of 24dp. |
| `app:tabIndicatorAnimationMode` | enum | linear / elastic / fade | The animation mode used to animate the selection indicator between destinations. |
| `app:tabMode` | enum | scrollable / fixed / auto | The behavior mode for the Tabs in this layout |
| `app:tabGravity` | enum | fill / center / start | Gravity constant for tabs. |
| `app:tabInlineLabel` | boolean |  | Whether to display tab labels horizontally inline with icons, or underneath icons. |
| `app:tabMinWidth` | dimension |  | The minimum width for tabs. |
| `app:tabMaxWidth` | dimension |  | The maximum width for tabs. |
| `app:tabTextAppearance` | reference |  | A reference to a TextAppearance style to be applied to tabs. |
| `app:tabTextColor` | color |  | The default text color to be applied to tabs. |
| `app:tabSelectedTextColor` | color |  | [已废弃] Instead, provide a ColorStateList to the tabTextColor attribute with a selected color set. |
| `app:tabSelectedTextAppearance` | reference |  | A reference to a TextAppearance style to be applied to selected tab. |
| `app:tabPaddingStart` | dimension |  | The preferred padding along the start edge of tabs. |
| `app:tabPaddingTop` | dimension |  | The preferred padding along the top edge of tabs. |
| `app:tabPaddingEnd` | dimension |  | The preferred padding along the end edge of tabs. |
| `app:tabPaddingBottom` | dimension |  | The preferred padding along the bottom edge of tabs. |
| `app:tabPadding` | dimension |  | The preferred padding along all edges of tabs. |
| `app:tabIconTint` | color |  | Tint to apply to tab icons, if present. This can be a color state list or a color. |
| `app:tabIconTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode to apply to tab icons. |
| `app:tabRippleColor` | color |  | Ripple color for the tabs. This may be a color state list, if the desired ripple color should be stateful. |
| `app:tabUnboundedRipple` | boolean |  | Whether to use unbounded ripple effect for tabs, or if ripple should instead be bound to tab item bounds. |


#### `TabItem`（3 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:text` |  |  | Text to display in the tab. |
| `android:icon` |  |  | Icon to display in the tab. |
| `android:layout` |  |  | A reference to a layout resource to be displayed in the tab. |


### 2.10 floatingactionbutton


**类**：`com.google.android.material.floatingactionbutton.FloatingActionButton`、`com.google.android.material.floatingactionbutton.ExtendedFloatingActionButton`


悬浮操作按钮：普通 FAB 与可展开文字的 Extended FAB。


#### `FloatingActionButton`（17 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:enabled` |  |  | Whether the FloatingActionButton is enabled |
| `app:backgroundTint` |  |  | Background for the FloatingActionButton |
| `app:backgroundTintMode` |  |  |  |
| `app:rippleColor` |  |  | Ripple color for the FAB. |
| `app:fabSize` | enum | auto / normal / mini | Size for the FAB. If fabCustomSize is set, this will be ignored. Deprecated in M3. |
| `app:fabCustomSize` | dimension |  | Custom size for the FAB. If this is set, fabSize will be ignored. |
| `app:elevation` |  |  | Elevation value for the FAB |
| `app:ensureMinTouchTargetSize` |  |  | Whether to extend the bounds of the FloatingActionButton to meet @dimen/mtrl_fab_min_touch_target. |
| `app:hoveredFocusedTranslationZ` | dimension |  | TranslationZ value for the FAB when hovered, focused, or hovered and focused. |
| `app:pressedTranslationZ` | dimension |  | TranslationZ value for the FAB when pressed |
| `app:borderWidth` | dimension |  | The width of the border around the FAB. |
| `app:useCompatPadding` | boolean |  | Enable compat padding. |
| `app:maxImageSize` | dimension |  | Maximum icon image size. |
| `app:showMotionSpec` |  |  | Motion spec for show animation. This should be a MotionSpec resource. If this attr is set to @null, a default animation will be used which respects duration and easing theme values. |
| `app:hideMotionSpec` |  |  | Motion spec for hide animation. This should be a MotionSpec resource. If this attr is set to @null, a default animation will be used which respects duration and easing theme values. |
| `app:shapeAppearance` |  |  | Shape appearance style reference for FloatingActionButton. Attribute declaration is in the shape package. |
| `app:shapeAppearanceOverlay` |  |  | Shape appearance overlay style reference for FloatingActionButton. |


#### `FloatingActionButton_Behavior_Layout`（1 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:behavior_autoHide` | boolean |  | Whether the FAB should automatically hide when there is no space for it. |


#### `ExtendedFloatingActionButton`（7 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:elevation` |  |  | Elevation value for the FAB |
| `app:extendStrategy` | enum | auto / wrap_content / match_parent | Which extend strategy to use to extend the FAB. |
| `app:showMotionSpec` |  |  | Motion spec for show animation. This should be a MotionSpec resource. If this attr is set to @null, a default animation will be used which respects duration and easing theme values. |
| `app:hideMotionSpec` |  |  | Motion spec for hide animation. This should be a MotionSpec resource. If this attr is set to @null, a default animation will be used which respects duration and easing theme values. |
| `app:extendMotionSpec` | reference |  | Motion spec for extend animation. This should be a MotionSpec resource. |
| `app:shrinkMotionSpec` | reference |  | Motion spec for shrink animation. This should be a MotionSpec resource. |
| `app:collapsedSize` | dimension |  | FAB size when collapsed. |


#### `ExtendedFloatingActionButton_Behavior_Layout`（2 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:behavior_autoHide` | boolean |  | Whether the FAB should automatically hide when there is no space for it. |
| `app:behavior_autoShrink` | boolean |  | Whether the extended FAB should automatically shrink when there is no space for it. |


### 2.11 snackbar


**类**：`com.google.android.material.snackbar.Snackbar`、`com.google.android.material.snackbar.SnackbarLayout`


轻提示条。


#### `Snackbar`（4 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:snackbarStyle` | reference |  | Style to use for Snackbars in this theme. |
| `app:snackbarButtonStyle` | reference |  | Style to use for action button within a Snackbar in this theme. |
| `app:snackbarTextViewStyle` | reference |  | Style to use for message text within a Snackbar in this theme. |
| `app:snackbarCloseButtonStyle` | reference |  | Style to use for the close icon within a Snackbar in this theme. |


#### `SnackbarLayout`（10 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:maxWidth` |  |  |  |
| `app:elevation` |  |  |  |
| `app:maxActionInlineWidth` | dimension |  |  |
| `app:animationMode` | enum | slide / fade | Sets the enter and exit animations for a Snackbar. |
| `app:backgroundOverlayColorAlpha` | float |  | Alpha level for the color that is overlaid on top of the background color. Ignored if backgroundTint is set. |
| `app:backgroundTint` |  |  | Background tint used by the Snackbar background drawable. Accepts a ColorStateList or ColorInt. |
| `app:backgroundTintMode` |  |  | Background tint mode used by the Snackbar background drawable. |
| `app:actionTextColorAlpha` | float |  | Alpha level for the action button text, to allow for adjusting the lightness or darkness of the theme color used for Snackbar text buttons (e.g., colorPrimary). |
| `app:shapeAppearance` |  |  | Shape appearance style reference for Snackbar. Attribute declaration is in the shape package. |
| `app:shapeAppearanceOverlay` |  |  | Shape appearance overlay style reference for Snackbar. To be used to augment attributes declared in the shapeAppearance. Attribute declaration is in the shape package. |


### 2.12 progressindicator


**类**：`com.google.android.material.progressindicator.LinearProgressIndicator`、`com.google.android.material.progressindicator.CircularProgressIndicator`、`com.google.android.material.progressindicator.BaseProgressIndicator`


进度指示器：线性与圆形，支持确定/不确定两种模式。


#### `BaseProgressIndicator`（18 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:indeterminate` |  |  | Whether the progress indicator should be indeterminate mode. |
| `app:trackThickness` | dimension |  | The thickness of the progress track and indicator. |
| `app:trackCornerRadius` | dimension\|fraction |  | The radius of each corner of both the indicator and the track. A radius larger than half of the track width will throw exceptions during initialization. Use 50% for fully rounded corners. |
| `app:indicatorColor` |  |  | The indicator color (or colors in an array). By default, it uses theme primary color. |
| `app:trackColor` |  |  | The color used for the progress track. If not defined, it will be set to the indicatorColor and apply the android:disabledAlpha from the theme. |
| `app:showAnimationBehavior` | enum | none / outward / inward | The animation behavior to show the indicator and track. |
| `app:hideAnimationBehavior` | enum | none / outward / inward / escape | The animation behavior to hide the indicator and track. |
| `app:showDelay` |  |  | The time, in milliseconds, that the progress indicator will wait to show once show() is called. If set to zero or negative values (-1 as default), the show action will start immediately. |
| `app:minHideDelay` |  |  | The minimum time, in milliseconds, that the requested hide action will wait to start once show action is started. If set to zero or negative values (-1 as default), the requested hide action will start immediately. This value is capped to a limit defined in ProgressIndicator class. |
| `app:indicatorTrackGapSize` | dimension |  | The size of the gap between the progress indicator and track. |
| `app:wavelength` | dimension |  | Defines the wavelength (in dp) of the wave effect. |
| `app:wavelengthDeterminate` | dimension |  | Defines the wavelength (in dp) of the wave effect in determinate mode. If not specified, the value in wavelength attribute will be used by default. |
| `app:wavelengthIndeterminate` | dimension |  | Defines the wavelength (in dp) of the wave effect in indeterminate mode. If not specified, the value in wavelength attribute will be used by default. |
| `app:waveAmplitude` | dimension |  | Defines the amplitude (in dp) of the wave effect. |
| `app:waveSpeed` | dimension |  | Defines the wave speed (in dp/s) of the wavy effect. If positive, wave moves towards 100%; if negative, wave moves towards 0%. |
| `app:indeterminateAnimatorDurationScale` | float |  | Defines the scale of the animation in indeterminate mode. If not specified, the value is 1.0. If specified < 1.0, the animation is faster. Otherwise, the animation is slower. Doesn't take affect in determinate mode. This doesn't affect the wave speed of the wavy track. This is independent from the animator scale in the System settings. |
| `app:waveAmplitudeRampProgressMin` | float |  | Defines the normalized progress [0, 1], at which the full wave amplitude will be ramped up. When the progress is less than this, the track is shown as flat. |
| `app:waveAmplitudeRampProgressMax` | float |  | Defines the normalized progress [0, 1], at which the full wave amplitude will be ramped down. When the progress is greater than this, the track is shown as flat. |


#### `LinearProgressIndicator`（5 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:indeterminateAnimationType` | enum | contiguous / disjoint | The animation style of the indeterminate mode. |
| `app:indicatorDirectionLinear` | enum | leftToRight / rightToLeft / startToEnd / endToStart | The direction in which the linear indicator progresses, in the determinate mode, and is animated, in the indeterminate mode. |
| `app:trackStopIndicatorSize` |  |  | The size of the stop indicator at the end of the progress track. |
| `app:trackInnerCornerRadius` | dimension\|fraction |  | The radius of corners between the track and the indicator. |
| `app:trackStopIndicatorPadding` | dimension |  | The padding of the stop indicator in the track. |


#### `CircularProgressIndicator`（5 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:indeterminateTrackVisible` | boolean |  | Whether to show the track in the indeterminate mode. |
| `app:indeterminateAnimationTypeCircular` | enum | advance / retreat | The animation style of the indeterminate mode. |
| `app:indicatorSize` |  |  | Defines the size (outer diameter) of the circular progress indicator. |
| `app:indicatorInset` | dimension |  | The extra space from the outer edge of the indicator to the edge of the canvas. |
| `app:indicatorDirectionCircular` | enum | clockwise / counterclockwise | The direction in which the circular indicator progresses, in the determinate mode, and is animated, in the indeterminate mode. |


### 2.13 slider


**类**：`com.google.android.material.slider.Slider`、`com.google.android.material.slider.RangeSlider`


滑块：单值与区间两种。


#### `Slider`（42 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:value` |  |  |  |
| `android:valueFrom` |  |  |  |
| `android:valueTo` |  |  |  |
| `android:stepSize` |  |  |  |
| `android:enabled` |  |  | Whether the Slider is enabled. |
| `android:orientation` |  |  |  |
| `app:centered` | boolean |  |  |
| `app:continuousModeTickCount` | integer |  | The number of purely visual ticks to display in continuous mode. |
| `app:haloColor` | color |  | The color of the slider's halo. |
| `app:haloRadius` | dimension |  | The radius of the halo. |
| `app:labelBehavior` | enum | floating / withinBounds / gone / visible | Determines if Slider should increase its default height to include space for the label. |
| `app:labelStyle` | reference |  | The style used for the label TooltipDrawable. |
| `app:thumbColor` | color |  | The color of the slider's thumb. |
| `app:thumbElevation` | dimension |  | The elevation of the thumb. |
| `app:thumbWidth` | dimension |  | The width of the thumb. |
| `app:thumbHeight` | dimension |  | The height of the thumb. |
| `app:thumbRadius` | dimension |  | The radius of the thumb. |
| `app:thumbStrokeColor` | color |  | The stroke color for the thumb. |
| `app:thumbStrokeWidth` | dimension |  | The stroke width for the thumb. |
| `app:thumbTrackGapSize` | dimension |  | The size of the gap between the thumb and the track. |
| `app:minTouchTargetSize` |  |  | The minimum size of the thumb's touch target. |
| `app:tickColor` | color |  | The color of the slider's tick marks. Only used when the slider is in discrete mode. |
| `app:tickColorActive` | color |  | The color of the slider's tick marks for the active portion of the track. Only used when the slider is in discrete mode. |
| `app:tickColorInactive` | color |  | The color of the slider's tick marks for the inactive portion of the track. Only used when the slider is in discrete mode. |
| `app:tickRadiusActive` | dimension |  | The radius of the active tick. Only used when the slider is in discrete mode. |
| `app:tickRadiusInactive` | dimension |  | The radius of the inactive tick. Only used when the slider is in discrete mode. |
| `app:tickVisible` | boolean |  | Whether to show the tick marks. Only used when the slider is in discrete mode. [已废弃] Use tickVisibilityMode instead. |
| `app:tickVisibilityMode` | enum | autoLimit / autoHide / hidden | Mode to specify the visibility of tick marks. Only used when the slider is in discrete mode. |
| `app:trackColor` |  |  | The color of the track. |
| `app:trackColorActive` | color |  | The color of active portion of the track. |
| `app:trackColorInactive` | color |  | The color of inactive portion of the track. |
| `app:trackHeight` | dimension |  | The height of the track. |
| `app:trackIconActiveStart` | reference |  | The start icon on the active portion of the track. |
| `app:trackIconActiveEnd` | reference |  | The end icon on the active portion of the track. |
| `app:trackIconActiveColor` | color |  | The color of the icon on the active portion of the track. |
| `app:trackIconInactiveStart` | reference |  | The start icon on the inactive portion of the track. |
| `app:trackIconInactiveEnd` | reference |  | The end icon on the inactive portion of the track. |
| `app:trackIconInactiveColor` | color |  | The color of the icon on the inactive portion of the track. |
| `app:trackIconSize` | dimension |  | The size of the icons of the track. |
| `app:trackCornerSize` | dimension |  | The corner size on the outside of the track. |
| `app:trackInsideCornerSize` | dimension |  | The corner size on the inside of the track (visible with gap). |
| `app:trackStopIndicatorSize` |  |  | The size of the stop indicator at the edges of the track. |


#### `RangeSlider`（2 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:values` | reference |  |  |
| `app:minSeparation` | dimension |  | If there is more than one thumb, and the slider is not discrete the thumbs will be separated by this dimen |


### 2.14 materialswitch


**类**：`com.google.android.material.materialswitch.MaterialSwitch`


M3 开关。


#### `MaterialSwitch`（7 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:thumbIcon` | reference |  | Drawable used for the thumb icon that will be drawn upon the thumb. |
| `app:thumbIconTint` | color |  | Tint that will be applied to the thumb icon drawable. |
| `app:thumbIconTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | The blending mode used to apply the tint specified by thumbIconTint to thumbIcon. The default mode is SRC_IN if not specified. |
| `app:thumbIconSize` | dimension |  | Size of the thumb icon. |
| `app:trackDecoration` | reference |  | Drawable used for the track decoration that will be drawn upon the track. By default it will draw an outline on the track in the unchecked state. |
| `app:trackDecorationTint` | color |  | Tint that will be applied to the track decoration drawable.. |
| `app:trackDecorationTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | The blending mode used to apply the tint specified by trackDecorationTint to trackDecoration. The default mode is SRC_IN if not specified. |


### 2.15 switchmaterial


**类**：`com.google.android.material.switchmaterial.SwitchMaterial`


SwitchMaterial（M3 推荐用 MaterialSwitch）。


#### `SwitchMaterial`（1 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:useMaterialThemeColors` |  |  | When set to true, SwitchMaterial will tint itself according to Material Theme colors. When set to false, Material Theme colors will be ignored. This value should be set to false when using custom drawables that should not be tinted. This value is ignored if a buttonTint is set. |


### 2.16 checkbox


**类**：`com.google.android.material.checkbox.MaterialCheckBox`


M3 复选框。


#### `MaterialCheckBox`（12 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:button` |  |  |  |
| `app:buttonCompat` |  |  |  |
| `app:useMaterialThemeColors` |  |  | When set to true, MaterialCheckBox will tint itself according to Material Theme colors. When set to false, Material Theme colors will be ignored. This value should be set to false when using custom drawables that should not be tinted. This value is ignored if a buttonTint is set. |
| `app:buttonTint` |  |  | Tint for the checkbox button. Set to null if using custom drawables that should not be tinted. |
| `app:buttonIcon` | reference |  | Icon of the checkbox button. |
| `app:buttonIconTint` | reference\|color |  | Tint for the icon of the checkbox button, if present. Set to null if using custom drawables that should not be tinted. |
| `app:buttonIconTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | The blending mode used to apply the tint specified by buttonIconTint to buttonIcon. The default mode is SRC_IN if not specified. |
| `app:centerIfNoTextEnabled` | boolean |  | Whether the MaterialCheckBox button drawable (checkbox icon) will be centered when there is no text set for the checkbox. Default is true. |
| `app:errorShown` | boolean |  | Whether the checkbox should be in the error state. If true, it'll be tinted with the error color. |
| `app:errorAccessibilityLabel` | string |  | The error accessibility label that is announced by screen readers when the checkbox is in the error state. |
| `app:checkedState` | enum | unchecked / checked / indeterminate | The state of the checkbox. Can be unchecked, checked, or indeterminate. |
| `app:rippleColor` |  |  | Ripple color for the checkbox. This may be a color state list, if the desired ripple color should be stateful. Attribute type definition is in ripple package. |


#### `MaterialCheckBoxStates`（2 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:state_error` | boolean |  | Error state of the checkbox. Behaves as part of existing states; a checkbox is always one of checked/unchecked/indeterminate and can also be on error or not. |
| `app:state_indeterminate` | boolean |  | Indeterminate state of the checkbox. Behaves as a third state; a checkbox can be checked, unchecked, or indeterminate. |


### 2.17 radiobutton


**类**：`com.google.android.material.radiobutton.MaterialRadioButton`


M3 单选按钮。


#### `MaterialRadioButton`（3 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:useMaterialThemeColors` |  |  | When set to true, MaterialRadioButton will tint itself according to Material Theme colors. When set to false, Material Theme colors will be ignored. This value should be set to false when using custom drawables that should not be tinted. This value is ignored if a buttonTint is set. |
| `app:buttonTint` |  |  | Tint for the radio. |
| `app:rippleColor` |  |  | Ripple color for the radio button. This may be a color state list, if the desired ripple color should be stateful. Attribute type definition is in ripple package. |


### 2.18 bottomappbar


**类**：`com.google.android.material.bottomappbar.BottomAppBar`


底部应用栏，常与 FAB 配合。


#### `BottomAppBar`（17 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:backgroundTint` |  |  | Background for the BottomAppBar. |
| `app:navigationIconTint` |  |  | The tint color for the navigation button icon drawable corresponding to the "app:navigationIcon" attribute. |
| `app:elevation` |  |  | Elevation for the BottomAppBar. |
| `app:fabAlignmentMode` | enum | center / end | The alignment of the fab relative to the BottomAppBar. |
| `app:fabAnchorMode` | enum | embed / cradle | The anchor mode of the fab relative to the BottomAppBar. |
| `app:fabAnimationMode` | enum | scale / slide | The animation mode that should be used when the fab animates between alignment modes. |
| `app:fabCradleMargin` | dimension |  | The margin between the semi-circular cradle for the fab and the fab. |
| `app:fabCradleRoundedCornerRadius` | dimension |  | The radius of the rounded corners on each side of the cradle. |
| `app:fabCradleVerticalOffset` | dimension |  | The vertical offset between the fab from the cradle. |
| `app:fabAlignmentModeEndMargin` | dimension |  | The end margin of the fab when the fab is end-aligned. |
| `app:removeEmbeddedFabElevation` | boolean |  | Whether or not to remove elevation for embedded fabs in the bottom app bar. |
| `app:addElevationShadow` | boolean |  | Whether or not to add shadows for the bottom app bar. |
| `app:hideOnScroll` | boolean |  | Whether the BottomAppBar should hide when a NestedScrollView is scrolled. |
| `app:paddingBottomSystemWindowInsets` |  |  | Whether the BottomAppBar should apply padding to be above the bottom window insets. |
| `app:paddingLeftSystemWindowInsets` |  |  | Whether the BottomAppBar should apply padding to be to the right of the left window insets. |
| `app:paddingRightSystemWindowInsets` |  |  | Whether the BottomAppBar should apply padding to be to the left of the right window insets. |
| `app:menuAlignmentMode` | enum | auto / start | The alignment of the BottomAppBar menu items. |


### 2.19 bottomsheet


**类**：`com.google.android.material.bottomsheet.BottomSheetBehavior`、`com.google.android.material.bottomsheet.BottomSheetDialog`、`com.google.android.material.bottomsheet.BottomSheetDialogFragment`


底部动作条。属性组为子视图使用的 `BottomSheetBehavior_Layout`。


#### `BottomSheetBehavior_Layout`（27 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:behavior_peekHeight` | dimension | auto | The height of the bottom sheet when it is collapsed. |
| `app:behavior_hideable` | boolean |  | Whether this bottom sheet can be hidden by dragging it further downwards |
| `app:behavior_skipCollapsed` | boolean |  | Skip the collapsed state once expanded; no effect unless it is hideable |
| `app:behavior_fitToContents` | boolean |  | Whether height of expanded sheet wraps content or not |
| `app:behavior_draggable` |  |  | Whether this bottom sheet is draggable. If not, the app will have to supply different means to expand and collapse the sheet. Attribute declaration is in the resources package. |
| `app:behavior_draggableOnNestedScroll` | boolean |  | Whether this bottom sheet is draggable when the nested scrolling child view is scrolled. Default is true. |
| `app:behavior_halfExpandedRatio` | reference\|float |  | The ratio to be used to set the height of half-expanded state in proportion to parent, when fitToContents is false. Defaults to true half, 0.5, if not explicitly set. Ratio must be a float value between 0 and 1 and produce a half-expanded state height larger than the peek height for the half-expanded state to be operational |
| `app:behavior_expandedOffset` | reference\|dimension |  | The top offset of the BottomSheet in the expanded-state when fitsToContent is false. The default value is 0, which results in the sheet matching the parent's top. |
| `app:behavior_significantVelocityThreshold` | dimension |  | The vertical velocity threshold considered significant enough to warrant a vertical swipe. |
| `app:behavior_multipleScrollingChildrenSupported` | boolean |  | Whether or not the bottom sheet should support multiple scrolling children. If false, the bottom sheet will only support the first scrolling child. |
| `app:behavior_autoExpandOnRequestChildRectangleOffscreen` | boolean |  | Whether the bottom sheet should automatically expand when one of its children requests to be on screen. For example, if an off-screen child gains focus during input navigation (e.g., using tab or arrow keys) while the bottom sheet is collapsed, the sheet will expand to reveal the focused child, improving accessibility. Internally, the behavior relies on onRequestChildRectangleOnScreen. Only works on Android API level 36+. Default is true. |
| `app:shapeAppearance` |  |  | Shape appearance style reference for BottomSheet. Attribute declaration is in the shape package. |
| `app:shapeAppearanceOverlay` |  |  | Shape appearance overlay style reference for BottomSheet. To be used to augment attributes declared in the shapeAppearance. Attribute declaration is in the shape package. |
| `app:backgroundTint` |  |  | Background color used by the BottomSheetBehavior background drawable when shape theming is enabled. Accepts a ColorStateList or ColorInt. If shape theming is not enabled, android:background should instead be utilized to set the background resource. |
| `app:behavior_saveFlags` | flag | peekHeight / fitToContents / hideable / skipCollapsed / all / none | Behavior properties will be saved and restored by evaluating each flag. usage: app:behavior_saveFlags=”hideable\|skipCollapsed” |
| `app:gestureInsetBottomIgnored` | boolean |  | Sets whether this bottom sheet should adjust it's position based on the system gesture area on Android Q and above. Value is false (insets respected) by default. |
| `app:paddingBottomSystemWindowInsets` |  |  |  |
| `app:paddingLeftSystemWindowInsets` |  |  |  |
| `app:paddingRightSystemWindowInsets` |  |  |  |
| `app:paddingTopSystemWindowInsets` |  |  |  |
| `app:marginLeftSystemWindowInsets` |  |  |  |
| `app:marginRightSystemWindowInsets` |  |  |  |
| `app:marginTopSystemWindowInsets` |  |  |  |
| `app:shouldRemoveExpandedCorners` | boolean |  |  |
| `android:elevation` |  |  |  |
| `android:maxWidth` |  |  |  |
| `android:maxHeight` |  |  |  |


### 2.20 sidesheet


**类**：`com.google.android.material.sidesheet.SideSheetBehavior`、`com.google.android.material.sidesheet.SideSheetDialog`


侧边动作条（宽屏）。


#### `SideSheetBehavior_Layout`（8 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:behavior_draggable` |  |  | Whether this side sheet is draggable. If not, the app will have to supply different means to expand and collapse the sheet. Attribute declaration is in the resources package. |
| `app:shapeAppearance` |  |  | Shape appearance style reference for side sheet. Attribute declaration is in the shape package. |
| `app:shapeAppearanceOverlay` |  |  | Shape appearance overlay style reference for side sheet. To be used to augment attributes declared in the shapeAppearance. Attribute declaration is in the shape package. |
| `app:backgroundTint` |  |  | Background color used by the SideSheetBehavior background drawable when shape theming is enabled. Accepts a ColorStateList or ColorInt. If shape theming is not enabled, android:background should instead be utilized to set the background resource. |
| `android:elevation` |  |  |  |
| `android:maxWidth` |  |  |  |
| `android:maxHeight` |  |  |  |
| `app:coplanarSiblingViewId` | reference |  | Id of the coplanar sibling. |


### 2.21 carousel


**类**：`com.google.android.material.carousel.Carousel`、`com.google.android.material.carousel.CarouselLayoutManager`、`com.google.android.material.carousel.MaskableFrameLayout`


轮播布局。


#### `Carousel`（1 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:carousel_alignment` | enum | start / center | The alignment of where the large items are laid out in the carousel. |


### 2.22 search


**类**：`com.google.android.material.search.SearchBar`、`com.google.android.material.search.SearchView`


M3 搜索栏与搜索视图。


#### `SearchBar`（20 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:textAppearance` |  |  | Text appearance for the main search TextView. |
| `android:text` |  |  | Text for the main search TextView. |
| `android:hint` |  |  | Hint for the main search TextView. |
| `app:backgroundTint` |  |  | Color of the container. |
| `app:elevation` |  |  | Elevation of the SearchBar. |
| `app:defaultMarginsEnabled` | boolean |  | Whether the default margins should be applied to the SearchBar. Default is true. |
| `app:defaultScrollFlagsEnabled` | boolean |  | Whether the default AppBarLayout scroll flags should be applied to the SearchBar. Default is true. |
| `app:hideNavigationIcon` | boolean |  | Attribute to use for hiding the navigation icon in search bar and search view. |
| `app:forceDefaultNavigationOnClickListener` | boolean |  | Whether the default navigation icon click listener should be enforced. This could be useful when setting up the SearchBar as an Activity's ActionBar, which implicitly sets a navigation icon click listener. Default is false. |
| `app:tintNavigationIcon` | boolean |  | Whether the navigation icon should be tinted. Default is true. |
| `app:navigationIconTint` |  |  | The color the navigation icon should be tinted with. Default is null as SearchBar tints programmatically with colorOnSurfaceVariant for default search icon and colorOnSurface for other icons. |
| `app:strokeColor` |  |  | Color of the SearchBar outline stroke. |
| `app:strokeWidth` |  |  | Width of the SearchBar outline stroke. |
| `app:textCentered` | boolean |  | Whether the text corresponding to the `android:text` attribute or `android:hint` attribute should be centered horizontally within the SearchBar. Default is false. |
| `app:liftOnScroll` |  |  | Whether or not the SearchBar is lifted when a parent AppBarLayout is lifted when scrolling. |
| `app:liftOnScrollColor` |  |  | The color of the SearchBar when lifted. If null, the search bar color will not change. |
| `android:maxWidth` |  |  | The max width the SearchBar can be. |
| `app:adaptiveMaxWidthEnabled` | boolean |  | Whether or not to set an adaptive maximum width on the SearchBar based on the available width in the parent view. If the max width is set explicitly, it will take precedence over this attribute. |
| `app:startSiblingViewId` | reference |  | The ID of the view to the start of the SearchBar. This view will be animated out of view when SearchBar expands and animated back in when it collapses. Only used if the containedAnimationEnabled attribute of the SearchView is set to true. |
| `app:endSiblingViewId` | reference |  | The ID of the view to the end of the SearchBar. This view will be animated out of view when SearchBar expands and animated back in when it collapses. Only used if the containedAnimationEnabled attribute of the SearchView is set to true. |


#### `SearchView`（14 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:textAppearance` |  |  | Text appearance for the main search TextView. |
| `android:text` |  |  | Text for the main search TextView. |
| `android:hint` |  |  | Hint for the main search TextView. |
| `app:backgroundTint` |  |  | Color of the container. |
| `app:searchPrefixText` | string |  | Text for the search prefix which appears before the main search EditText. |
| `app:useDrawerArrowDrawable` | boolean |  | Whether a DrawerArrowDrawable should be used for the navigation icon, which provides a "hamburger" menu to back arrow animation when the SearchView expands/collapses. Default is false. Consider setting to true when using a "hamburger" menu icon for the associated SearchBar's navigation icon. |
| `app:animateNavigationIcon` | boolean |  | Whether the navigation icon should be animated from the SearchBar to the SearchView. Default is true. Set to false if using the same navigation icon for both the SearchBar and SearchView. |
| `app:animateMenuItems` | boolean |  | Whether the menu items should be animated from the SearchBar to the SearchView. Default is true. Set to false if inflating the same menu for both the SearchBar and SearchView. |
| `app:hideNavigationIcon` | boolean |  | Attribute to use for hiding the navigation icon in search bar and search view. |
| `app:autoShowKeyboard` | boolean |  | Whether the soft keyboard should be shown when the SearchView is shown. Default is true. |
| `app:headerLayout` |  |  | Layout resource to inflate as the header. |
| `app:backHandlingEnabled` | boolean |  | Whether the automatic back handling behavior should be enabled. Default is true. |
| `app:dividerVisible` | boolean |  | Whether the divider between the toolbar and content is visible. Default is true. |
| `app:containedAnimationEnabled` | boolean |  | Whether to enable the expand / collapse animation for contained style when tapping SearchBar to reveal SearchView. Default is false. |


### 2.23 dialog


**类**：`com.google.android.material.dialog.MaterialAlertDialogBuilder`、`com.google.android.material.dialog.MaterialAlertDialog`


M3 对话框。


#### `MaterialAlertDialogTheme`（6 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:materialAlertDialogTheme` | reference |  |  |
| `app:materialAlertDialogTitlePanelStyle` | reference |  |  |
| `app:materialAlertDialogTitleIconStyle` | reference |  |  |
| `app:materialAlertDialogTitleTextStyle` | reference |  |  |
| `app:materialAlertDialogBodyTextStyle` | reference |  |  |
| `app:materialAlertDialogButtonSpacerVisibility` | integer |  |  |


#### `MaterialAlertDialog`（5 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:backgroundTint` |  |  |  |
| `app:backgroundInsetStart` | dimension |  |  |
| `app:backgroundInsetTop` | dimension |  |  |
| `app:backgroundInsetEnd` | dimension |  |  |
| `app:backgroundInsetBottom` | dimension |  |  |


### 2.24 datepicker


**类**：`com.google.android.material.datepicker.MaterialDatePicker`、`com.google.android.material.datepicker.MaterialCalendar`、`com.google.android.material.datepicker.MaterialTextInputPicker`


日期选择器。属性组为内部日历视图使用。


#### `MaterialCalendar`（11 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:windowFullscreen` |  |  |  |
| `app:backgroundTint` |  |  |  |
| `app:dayStyle` | reference |  |  |
| `app:dayInvalidStyle` | reference |  |  |
| `app:daySelectedStyle` | reference |  |  |
| `app:dayTodayStyle` | reference |  |  |
| `app:yearStyle` | reference |  |  |
| `app:yearSelectedStyle` | reference |  |  |
| `app:yearTodayStyle` | reference |  |  |
| `app:rangeFillColor` | color |  |  |
| `app:nestedScrollable` | boolean |  |  |


#### `MaterialCalendarItem`（10 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:insetLeft` |  |  |  |
| `android:insetTop` |  |  |  |
| `android:insetRight` |  |  |  |
| `android:insetBottom` |  |  |  |
| `app:itemFillColor` | color |  |  |
| `app:itemTextColor` |  |  |  |
| `app:itemStrokeColor` | color |  |  |
| `app:itemStrokeWidth` | dimension |  |  |
| `app:itemShapeAppearance` |  |  |  |
| `app:itemShapeAppearanceOverlay` |  |  |  |


### 2.25 timepicker


**类**：`com.google.android.material.timepicker.MaterialTimePicker`、`com.google.android.material.timepicker.ClockFaceView`、`com.google.android.material.timepicker.ClockHandView`


时间选择器。


#### `RadialViewGroup`（1 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:materialCircleRadius` | dimension |  | Radius indicating how far away from the center of the group the children are positioned |


#### `MaterialTimePicker`（3 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:keyboardIcon` | reference |  |  |
| `app:clockIcon` | reference |  |  |
| `app:backgroundTint` |  |  |  |


#### `ClockHandView`（3 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:clockHandColor` | color |  |  |
| `app:materialCircleRadius` | dimension |  | Radius indicating how far away from the center of the group the children are positioned |
| `app:selectorSize` | dimension |  |  |


#### `ClockFaceView`（2 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:clockNumberTextColor` | color |  |  |
| `app:clockFaceBackgroundColor` | color |  |  |


### 2.26 divider


**类**：`com.google.android.material.divider.MaterialDivider`、`com.google.android.material.divider.MaterialDividerItemDecoration`


分割线。


#### `MaterialDivider`（5 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:dividerColor` | color\|reference |  | Color of the divider. |
| `app:dividerThickness` | dimension |  | Thickness of the divider. |
| `app:dividerInsetEnd` | dimension |  | Start indent of the divider. |
| `app:dividerInsetStart` | dimension |  | End indent of the divider. |
| `app:lastItemDecorated` | boolean |  | Whether the MaterialDividerItemDecoration class should draw a divider after the last item of the recycler view. True by default. |


### 2.27 badge


**类**：`com.google.android.material.badge.BadgeDrawable`


角标（通过 BadgeDrawable 附加到视图，非 XML 控件）。


#### `Badge`（28 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:badgeRadius` | dimension |  | The radius of a badge without text (a "dot"). Deprecated, use badgeWidth and badgeHeight instead. If set, will override badge width/height. |
| `app:badgeWidePadding` | dimension |  | Start and end padding for a badge that is oblong due to long text. |
| `app:badgeVerticalPadding` | dimension |  | Top and bottom padding for a badge that is tall due to large text. |
| `app:badgeWithTextRadius` | dimension |  | Radius of a badge with text. Deprecated, use badgeWithTextWidth and badgeWithTextHeight instead. If set, will override badge with text's width/height. |
| `app:badgeWidth` | dimension |  | Width of the badge without text. |
| `app:badgeWithTextWidth` | dimension |  | Width of the badge with text. |
| `app:badgeHeight` | dimension |  | Height of the badge without text. |
| `app:badgeWithTextHeight` | dimension |  | Height of the badge with text. |
| `app:backgroundColor` | color |  |  |
| `app:badgeTextColor` | color |  |  |
| `app:maxCharacterCount` | integer |  |  |
| `app:maxNumber` | integer |  |  |
| `app:badgeText` | string |  |  |
| `app:number` | integer |  |  |
| `app:badgeGravity` | enum | TOP_END / TOP_START / BOTTOM_END / BOTTOM_START |  |
| `app:badgeTextAppearance` | reference |  | A reference to a TextAppearance style to be applied to badge text. |
| `app:badgeShapeAppearance` | reference |  | Shape appearance style reference for the badge without text (a "dot"). |
| `app:badgeShapeAppearanceOverlay` | reference |  | Shape appearance overlay style reference for the badge without text (a "dot"). To be used to augment attributes declared in the badgeWithTextShapeAppearance. |
| `app:badgeWithTextShapeAppearance` | reference |  | Shape appearance style reference for the badge with text. |
| `app:badgeWithTextShapeAppearanceOverlay` | reference |  | Shape appearance overlay style reference for the badge with text. To be used to augment attributes declared in the badgeWithTextShapeAppearance. |
| `app:offsetAlignmentMode` | enum | edge / legacy | Determines where the badge offsets begin in reference to the anchor. |
| `app:horizontalOffset` | dimension |  | Offsets the badge horizontally towards the center of its anchor when the badge doesn't have text (is a "dot"). Defaults to 0. |
| `app:verticalOffset` | dimension |  | Offsets the badge vertically towards the center of its anchor when the badge doesn't have text (is a "dot"). Defaults to 0. |
| `app:horizontalOffsetWithText` | dimension |  | Offsets the badge horizontally towards the center of its anchor when the badge has text. If this is not defined, it will default to horizontalOffset's value. |
| `app:verticalOffsetWithText` | dimension |  | Offsets the badge vertically towards the center of its anchor when the badge has text. If this is not defined, it will default to verticalOffset's value. |
| `app:largeFontVerticalOffsetAdjustment` | dimension |  | How much to move the verticalOffsetWithText away from the center by when the badge has text and the font is large. When the font is large, we may want to shift the badge away from the center for more readability. This attribute determines how much to shift the normal vertical offset by. |
| `app:autoAdjustToWithinGrandparentBounds` | boolean |  | Automatically move the badge so it is within the anchor view's grandparent's bounds. Deprecated, badges are now automatically moved to within the first ancestor that clips its children. |
| `app:badgeFixedEdge` | enum | start / end | The edge of the badge that is fixed and does not grow along with the badge. |


### 2.28 tooltip


**类**：`com.google.android.material.tooltip.TooltipDrawable`


提示气泡。


#### `Tooltip`（9 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:text` |  |  |  |
| `android:textAppearance` |  |  |  |
| `android:textColor` |  |  |  |
| `android:layout_margin` |  |  |  |
| `android:minWidth` |  |  |  |
| `android:minHeight` |  |  |  |
| `android:padding` |  |  |  |
| `app:backgroundTint` | color |  |  |
| `app:showMarker` | boolean |  |  |


### 2.29 loadingindicator


**类**：`com.google.android.material.loadingindicator.LoadingIndicator`、`com.google.android.material.loadingindicator.LoadingIndicatorDrawable`


M3 加载指示器。


#### `LoadingIndicator`（7 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:indicatorColor` |  |  |  |
| `app:containerColor` | color |  |  |
| `app:indicatorSize` |  |  |  |
| `app:containerWidth` | dimension |  |  |
| `app:containerHeight` | dimension |  |  |
| `app:showDelay` |  |  | The time, in milliseconds, that the loading indicator will wait to show once show() is called. If set to zero or negative values (-1 as default), the show action will start immediately. |
| `app:minHideDelay` |  |  | The minimum time, in milliseconds, that the requested hide action will wait to start once show action is started. If set to zero or negative values (-1 as default), the requested hide action will start immediately. This value is capped to a limit defined in LoadingIndicator class. |


### 2.30 imageview


**类**：`com.google.android.material.imageview.ShapeableImageView`


可塑形图片视图（支持圆角/切角）。


#### `ShapeableImageView`（11 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:strokeWidth` |  |  |  |
| `app:strokeColor` |  |  |  |
| `app:shapeAppearance` |  |  | Shape appearance style reference for ShapeableImageView. Attribute declaration is in the shape package. |
| `app:shapeAppearanceOverlay` |  |  | Shape appearance overlay style reference for ShapeableImageView. To be used to augment attributes declared in the shapeAppearance. Attribute declaration is in the shape package. |
| `app:contentPadding` |  |  | Attributes for padding the image, since android:padding is applied to the background for ShapeableImageView |
| `app:contentPaddingBottom` |  |  |  |
| `app:contentPaddingEnd` | dimension |  |  |
| `app:contentPaddingLeft` |  |  |  |
| `app:contentPaddingRight` |  |  |  |
| `app:contentPaddingStart` | dimension |  |  |
| `app:contentPaddingTop` |  |  |  |


### 2.31 textview


**类**：`com.google.android.material.textview.MaterialTextView`


M3 文本视图，支持 lineHeight / fontVariationSettings。


#### `MaterialTextView`（3 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:textAppearance` |  |  |  |
| `android:lineHeight` |  |  |  |
| `app:lineHeight` |  |  |  |


### 2.32 dockedtoolbar


**类**：`com.google.android.material.dockedtoolbar.DockedToolbarLayout`


停靠工具栏（宽屏）。


#### `DockedToolbar`（3 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:backgroundTint` |  |  | Color of the docked toolbar container. |
| `app:paddingTopSystemWindowInsets` |  |  | Whether or not to add top padding to account for system insets. |
| `app:paddingBottomSystemWindowInsets` |  |  | Whether or not to add bottom padding to account for system insets. |


### 2.33 floatingtoolbar


**类**：`com.google.android.material.floatingtoolbar.FloatingToolbarLayout`


浮动工具栏。


#### `FloatingToolbar`（5 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:backgroundTint` |  |  | Color of the floating toolbar container. |
| `app:marginTopSystemWindowInsets` |  |  | Whether or not to add additional top margin to handle the top inset. |
| `app:marginLeftSystemWindowInsets` |  |  | Whether or not to add additional left margin to handle the left inset. |
| `app:marginRightSystemWindowInsets` |  |  | Whether or not to add additional right margin to handle the top inset. |
| `app:marginBottomSystemWindowInsets` |  |  | Whether or not to add additional bottom margin to handle the top inset. |


### 2.34 listitem


**类**：`com.google.android.material.listitem.ListItemCardView`、`com.google.android.material.listitem.ListItemRevealLayout`、`com.google.android.material.listitem.ListItemLayout`


列表项容器。


#### `ListItemCardView`（1 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:swipeEnabled` | boolean |  | Whether or not to enable swiping, if a sibling RevealableListItem exists. |


#### `ListItemCardViewStates`（1 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:state_swiped` | boolean |  | State when a ListItemCardView is being swiped. |


#### `ListItemRevealLayout`（2 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:minChildWidth` | dimension |  | Minimum width any children are measured as. |
| `app:primaryActionSwipeMode` | enum | disabled / indirect / direct | Defines the behavior when swiping to reveal the primary action of the ListItemRevealLayout. |


### 2.35 shape


**类**：`com.google.android.material.shape.MaterialShapeDrawable`、`com.google.android.material.shape.ShapeAppearanceModel`


形状系统：ShapeAppearance 定义圆角/切角，是 M3 组件外观的基础。


#### `MaterialShape`（2 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:shapeAppearance` | reference |  | Shape appearance style reference to be used to construct a ShapeAppearanceModel. |
| `app:shapeAppearanceOverlay` | reference |  | Shape appearance overlay style reference to be used to modify the shapeAppearance. |


#### `ShapeAppearance`（10 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:cornerSize` | dimension\|fraction |  | Corner size to be used in the ShapeAppearance. All corners default to this value |
| `app:cornerSizeTopLeft` | dimension\|fraction |  | Top left corner size to be used in the ShapeAppearance. |
| `app:cornerSizeTopRight` | dimension\|fraction |  | Top right corner size to be used in the ShapeAppearance. |
| `app:cornerSizeBottomRight` | dimension\|fraction |  | Bottom right corner size to be used in the ShapeAppearance. |
| `app:cornerSizeBottomLeft` | dimension\|fraction |  | Bottom left corner size to be used in the ShapeAppearance. |
| `app:cornerFamily` | enum | rounded / cut | Corner family to be used in the ShapeAppearance. All corners default to this value |
| `app:cornerFamilyTopLeft` | enum | rounded / cut | Top left corner family to be used in the ShapeAppearance. |
| `app:cornerFamilyTopRight` | enum | rounded / cut | Top right corner family to be used in the ShapeAppearance. |
| `app:cornerFamilyBottomRight` | enum | rounded / cut | Bottom right corner family to be used in the ShapeAppearance. |
| `app:cornerFamilyBottomLeft` | enum | rounded / cut | Bottom left corner family to be used in the ShapeAppearance. |


#### `StateListSizeChange`（1 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:widthChange` | dimension\|fraction |  | The change on width. Dimension for absolute value; fraction for relative value. |


### 2.36 motion


**主题属性**：M3 动效（时长、缓动、弹簧）。


#### `MaterialSpring`（2 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:stiffness` | float |  | Float used as the stiffness of a spring animation. The value must be greater than 0. |
| `app:damping` | float |  | Float used as the damping ratio of a spring animation. The value must be greater than or equal to 0 and is typically between 0 and 1, inclusive. |


### 2.37 resources


共享属性定义（被多个组件复用的公共 attr）。


#### `MaterialTextAppearance`（5 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:lineHeight` |  |  |  |
| `app:lineHeight` | dimension |  |  |
| `android:letterSpacing` |  |  |  |
| `android:fontVariationSettings` |  |  |  |
| `app:fontVariationSettings` | string |  |  |


### 2.38 internal


内部实现用属性，应用开发通常不直接使用。


#### `ThemeEnforcement`（3 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:enforceMaterialTheme` | boolean |  | Internal flag used to denote that a style uses new attributes defined by Theme.MaterialComponents, and that the component should check via ThemeEnforcement that the client's app theme inherits from Theme.MaterialComponents. Not all usages of new attributes are problematic in the context of a legacy app theme. You should only use this flag if a particular usage is known to cause a visual glitch or crash. For example, tinting a vector drawable with a non-existent theme attribute is known to crash on pre-21 devices. |
| `app:enforceTextAppearance` | boolean |  | Internal flag used to denote that a style requires that the textAppearance attribute is specified and evaluates to a valid text appearance. |
| `android:textAppearance` |  |  | Attribute used to check that a component has a TextAppearance specified on it. |


#### `ForegroundLinearLayout`（3 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:foreground` |  |  |  |
| `android:foregroundGravity` |  |  |  |
| `app:foregroundInsidePadding` | boolean |  | Do not expose publicly, used by ForegroundLinearLayout but never set by any style. |


#### `ScrimInsetsFrameLayout`（1 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:insetForeground` | color\|reference |  |  |


#### `FlowLayout`（2 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:horizontalItemSpacing` | dimension |  | Horizontal spacing between two items being laid out. |
| `app:lineSpacing` | dimension |  | Vertical Spacing between two lines of items being laid out. |


#### `Insets`（9 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:paddingBottomSystemWindowInsets` | boolean |  | Just adding the parameters that we need for now. We can add others if we need them, but ideally we'll be able to use https://github.com/chrisbanes/insetter once it's ready. |
| `app:paddingLeftSystemWindowInsets` | boolean |  |  |
| `app:paddingRightSystemWindowInsets` | boolean |  |  |
| `app:paddingStartSystemWindowInsets` | boolean |  |  |
| `app:paddingTopSystemWindowInsets` | boolean |  |  |
| `app:marginLeftSystemWindowInsets` | boolean |  |  |
| `app:marginRightSystemWindowInsets` | boolean |  |  |
| `app:marginTopSystemWindowInsets` | boolean |  |  |
| `app:marginBottomSystemWindowInsets` | boolean |  |  |


### 2.39 overflow


溢出菜单布局。


#### `OverflowLinearLayout`（1 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:overflowButtonIcon` |  |  | The icon of the overflow button of an overflow layout. |


#### `OverflowLinearLayout_Layout`（2 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:layout_overflowIcon` |  |  | The icon of an item inside an overflow layout's overflow menu. |
| `app:layout_overflowText` |  |  | The text of an item inside an overflow layout's overflow menu. |


### 2.40 focus


焦点环 drawable 属性。


#### `FocusRingDrawable`（10 个属性）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:focusRingsEnabled` | boolean |  | Whether focus rings are enabled. |
| `app:focusRingsOuterStrokeColor` | color |  | The color of the outer focus ring. |
| `app:focusRingsInnerStrokeColor` | color |  | The color of the inner focus ring. |
| `app:focusRingsOuterStrokeWidth` | dimension |  | The stroke width of the outer focus ring. |
| `app:focusRingsInnerStrokeWidth` | dimension |  | The stroke width of the inner focus ring. |
| `app:focusRingsInset` | dimension |  | The overall inset of the focus ring, applied to both the outer and inner strokes. |
| `app:focusRingsInnerStrokeInset` | dimension |  | The additional inset of the inner focus ring. This inset value will stack on top of focusRingsInset. |
| `app:focusRingsRadius` | dimension |  | The radius of the focus ring. |
| `app:focusRingsShapeAppearance` | reference |  | The shape appearance of the focus ring. |
| `app:focusRingsStateSet` | reference |  | The state set used to determine whether to show the focus ring. |


---


## 3. Material 3 主题属性系统


> 这些属性在**主题**中定义，控件通过 `?attr/xxx` 引用。它们构成 M3 的配色、字体、形状、动效四套体系。


### 3.1 颜色角色（Color Roles）


M3 使用"角色"而非"色值"：每个角色有明确的语义（容器色 / 容器上的内容色）。命名规律：`colorXxx` = 容器色，`colorOnXxx` = 该容器上的内容色，`colorXxxContainer` = 低强调容器色。引用时写 `?attr/colorPrimary`。


| 主题属性 | 类型 | 说明 |
|----------|------|------|
| `?attr/colorOnPrimary` | color | A color that passes accessibility guidelines for text/iconography when drawn on top of primary. |
| `?attr/colorPrimaryInverse` | color | The inverse color of colorPrimary. |
| `?attr/colorPrimaryContainer` | color | A tonal variation of the primary color suitable for background color of container views. |
| `?attr/colorOnPrimaryContainer` | color | A color that passes accessibility guidelines for text/iconography when drawn on top of the primary container color. |
| `?attr/colorPrimaryFixed` | color | A primary branding color for the app, which stays the same between light and dark themes. |
| `?attr/colorPrimaryFixedDim` | color | A stronger, more emphasized variant of the fixed primary branding color. |
| `?attr/colorOnPrimaryFixed` | color | The color text/iconography when drawn on top of the fixed primary branding color. |
| `?attr/colorOnPrimaryFixedVariant` | color | A lower-emphasized variant of the color on the fixed primary branding color. |
| `?attr/colorSecondary` | color | The secondary branding color for the app, usually a bright complement to the primary branding color. |
| `?attr/colorOnSecondary` | color | A color that passes accessibility guidelines for text/iconography when drawn on top of secondary. |
| `?attr/colorSecondaryContainer` | color | A tonal variation of the secondary color suitable for background color of container views. |
| `?attr/colorOnSecondaryContainer` | color | A color that passes accessibility guidelines for text/iconography when drawn on top of the secondary container color. |
| `?attr/colorSecondaryFixed` | color | A secondary branding color for the app, which stays the same between light and dark themes. |
| `?attr/colorSecondaryFixedDim` | color | A stronger, more emphasized variant of the fixed secondary branding color. |
| `?attr/colorOnSecondaryFixed` | color | The color text/iconography when drawn on top of the fixed secondary branding color. |
| `?attr/colorOnSecondaryFixedVariant` | color | A lower-emphasized variant of the color on the fixed secondary branding color. |
| `?attr/colorTertiary` | color | The tertiary branding color for the app, usually a bright complement to the primary branding color. |
| `?attr/colorOnTertiary` | color | A color that passes accessibility guidelines for text/iconography when drawn on top of tertiary. |
| `?attr/colorTertiaryContainer` | color | A tonal variation of the tertiary color suitable for background color of container views. |
| `?attr/colorOnTertiaryContainer` | color | A color that passes accessibility guidelines for text/iconography when drawn on top of the tertiary container color. |
| `?attr/colorTertiaryFixed` | color | A tertiary branding color for the app, which stays the same between light and dark themes. |
| `?attr/colorTertiaryFixedDim` | color | A stronger, more emphasized variant of the fixed tertiary branding color. |
| `?attr/colorOnTertiaryFixed` | color | The color text/iconography when drawn on top of the fixed tertiary branding color. |
| `?attr/colorOnTertiaryFixedVariant` | color | A lower-emphasized variant of the color on the fixed tertiary branding color. |
| `?attr/colorOnBackground` |  | A color that passes accessibility guidelines for text/iconography when drawn on top of background. |
| `?attr/colorSurface` | color | The color of surfaces such as cards, sheets, menus. |
| `?attr/colorOnSurface` | color | A color that passes accessibility guidelines for text/iconography when drawn on top of surface. |
| `?attr/colorSurfaceVariant` | color | A tonal variation of the surface color. |
| `?attr/colorOnSurfaceVariant` | color | A tonal variation of the on surface color that passes accessibility guidelines for text/iconography when drawn on top of surface variant. |
| `?attr/colorSurfaceInverse` | color | The surface inverse color, useful for inverted backgrounds. |
| `?attr/colorOnSurfaceInverse` | color | The "on surface" inverse color, useful for inverted backgrounds. |
| `?attr/colorSurfaceBright` | color | Tonal surface color roles. The surface color which always stay the brightest in either dark or light theme. |
| `?attr/colorSurfaceDim` | color | The surface color which always stay the dimmest in either dark or light theme. |
| `?attr/colorSurfaceContainer` | color | The container color of surface, which replaces the previous surface at elevation level 2. |
| `?attr/colorSurfaceContainerHigh` | color | The container color of surface slightly elevated, which replaces the previous surface at elevation level 3. |
| `?attr/colorSurfaceContainerHighest` | color | The container color of surface the most elevated, which replaces the previous surface variant. |
| `?attr/colorSurfaceContainerLow` | color | The container color of surface slightly lowered, which replaces the previous surface at elevation level 1. |
| `?attr/colorSurfaceContainerLowest` | color | The container color of surface the most lowered. |
| `?attr/colorOutline` | color | A color meant to be used in element outlines. |
| `?attr/colorOutlineVariant` | color | A color meant to be used in element outlines on the surface-variant color. |
| `?attr/colorOnError` | color | A color that passes accessibility guidelines for text/iconography when drawn on top of error. |
| `?attr/colorErrorContainer` | color | A tonal variation of the error color suitable for background color of container views. |
| `?attr/colorOnErrorContainer` | color | A tonal variation of the on error color that passes accessibility guidelines for text/iconography when drawn on top of error container. |
| `?attr/colorPrimarySurface` | color | A color that corresponds to colorPrimary in light themes and colorSurface in dark themes. |
| `?attr/colorOnPrimarySurface` | color | A color that passes accessibility guidelines for text/iconography when drawn on top of colorPrimarySurface. |
| `?attr/colorContainer` | color | Container colors. These container colors are only meant to be used in component-level styles and resources as a means of indirection. They enable remapping to other attrs like primary, secondary, surface, etc. Color to use for background container. |
| `?attr/colorContainerChecked` | color | Color to use for checkable background container in checked state. |
| `?attr/colorContainerUnchecked` | color | Color to use for checkable background container in unchecked state. |
| `?attr/colorOnContainer` | color | Color to use for foreground elements on top of colorContainer. |
| `?attr/colorOnContainerChecked` | color | Color to use for checkable foreground elements in checked state on top of colorContainer. |
| `?attr/colorOnContainerUnchecked` | color | Color to use for checkable foreground elements in unchecked state on top of colorContainer. |
| `?attr/scrimBackground` | color\|reference | The scrim background that appears below modals and expanded navigation menus. The background can either be a color or a bitmap drawable with tileMode set to repeat. |
| `?attr/isMaterialTheme` | boolean | Internal flag used to denote that a theme is a Theme.MaterialComponents theme or a Theme.MaterialComponents.Bridge theme. |
| `?attr/isMaterial3Theme` | boolean | Internal flag used to denote that a theme is a Theme.Material3 theme. |
| `?attr/isMaterial3DynamicColorApplied` | boolean | Internal flag used to denote that dynamic colors have been applied to Theme.Material3 theme. |
| `?attr/useMaterialThemeColors` | boolean | When set to true, the material selection controls will tint themselves according to Material Theme colors. When set to false, Material Theme colors will be ignored. This value should be set to false when using custom drawables that should not be tinted. This value is ignored if a buttonTint is set. Set this attribute on your styles for each selection control. |
| `?attr/dynamicColorThemeOverlay` | reference | The default dynamic color theme overlay to use when applying dynamic colors. |
| `?attr/colorPrimaryVariant` | color | Deprecated. A tonal variation of the primary color. |
| `?attr/colorSecondaryVariant` | color | A tonal variation of the secondary color. |


### 3.2 字体排印（Typography）


M3 定义了 15 个标准文字样式，分 Display / Headline / Title / Body / Label 五档，每档 Large / Medium / Small 三档。带 `Emphasized` 后缀为强调变体。控件中通过 `android:textAppearance="?attr/textAppearanceBodyMedium"` 引用。


| 主题属性 | 类型 | 说明 |
|----------|------|------|
| `?attr/textAppearanceDisplayLarge` | reference | Text appearance for the Display Large style. |
| `?attr/textAppearanceDisplayMedium` | reference | Text appearance for the Display Medium style. |
| `?attr/textAppearanceDisplaySmall` | reference | Text appearance for the Display Small style. |
| `?attr/textAppearanceHeadlineLarge` | reference | Text appearance for the Headline Large style. |
| `?attr/textAppearanceHeadlineMedium` | reference | Text appearance for the Headline Medium style. |
| `?attr/textAppearanceHeadlineSmall` | reference | Text appearance for the Headline Small style. |
| `?attr/textAppearanceTitleLarge` | reference | Text appearance for the Title Large style. |
| `?attr/textAppearanceTitleMedium` | reference | Text appearance for the Title Medium style. |
| `?attr/textAppearanceTitleSmall` | reference | Text appearance for the Title Small style. |
| `?attr/textAppearanceBodyLarge` | reference | Text appearance for the Body Large style. |
| `?attr/textAppearanceBodyMedium` | reference | Text appearance for the Body Medium style. |
| `?attr/textAppearanceBodySmall` | reference | Text appearance for the Body Small style. |
| `?attr/textAppearanceLabelLarge` | reference | Text appearance for the Label Large style. |
| `?attr/textAppearanceLabelMedium` | reference | Text appearance for the Label Medium style. |
| `?attr/textAppearanceLabelSmall` | reference | Text appearance for the Label Small style. |
| `?attr/textAppearanceDisplayLargeEmphasized` | reference | Text appearance for an emphasized Display Large style. |
| `?attr/textAppearanceDisplayMediumEmphasized` | reference | Text appearance for an emphasized Display Medium style. |
| `?attr/textAppearanceDisplaySmallEmphasized` | reference | Text appearance for an emphasized Display Small style. |
| `?attr/textAppearanceHeadlineLargeEmphasized` | reference | Text appearance for an emphasized Headline Large style. |
| `?attr/textAppearanceHeadlineMediumEmphasized` | reference | Text appearance for an emphasized Headline Medium style. |
| `?attr/textAppearanceHeadlineSmallEmphasized` | reference | Text appearance for an emphasized Headline Small style. |
| `?attr/textAppearanceTitleLargeEmphasized` | reference | Text appearance for an emphasized Title Large style. |
| `?attr/textAppearanceTitleMediumEmphasized` | reference | Text appearance for an emphasized Title Medium style. |
| `?attr/textAppearanceTitleSmallEmphasized` | reference | Text appearance for an emphasized Title Small style. |
| `?attr/textAppearanceBodyLargeEmphasized` | reference | Text appearance for an emphasized Body Large style. |
| `?attr/textAppearanceBodyMediumEmphasized` | reference | Text appearance for an emphasized Body Medium style. |
| `?attr/textAppearanceBodySmallEmphasized` | reference | Text appearance for an emphasized Body Small style. |
| `?attr/textAppearanceLabelLargeEmphasized` | reference | Text appearance for an emphasized Label Large style. |
| `?attr/textAppearanceLabelMediumEmphasized` | reference | Text appearance for an emphasized Label Medium style. |
| `?attr/textAppearanceLabelSmallEmphasized` | reference | Text appearance for an emphasized Label Small style. |
| `?attr/textAppearanceHeadline1` | reference | Deprecated. Text appearance for the Headline 1 style. |
| `?attr/textAppearanceHeadline2` | reference | Text appearance for the Headline 2 style. |
| `?attr/textAppearanceHeadline3` | reference | Text appearance for the Headline 3 style. |
| `?attr/textAppearanceHeadline4` | reference | Text appearance for the Headline 4 style. |
| `?attr/textAppearanceHeadline5` | reference | Text appearance for the Headline 5 style. |
| `?attr/textAppearanceHeadline6` | reference | Text appearance for the Headline 6 style. |
| `?attr/textAppearanceSubtitle1` | reference | Text appearance for the Subtitle 1 style. |
| `?attr/textAppearanceSubtitle2` | reference | Text appearance for the Subtitle 2 style. |
| `?attr/textAppearanceBody1` | reference | Text appearance for the Body 1 style. |
| `?attr/textAppearanceBody2` | reference | Text appearance for the Body 2 style. |
| `?attr/textAppearanceCaption` | reference | Text appearance for the Caption style. |
| `?attr/textAppearanceButton` | reference | Text appearance for the Button style. |
| `?attr/textAppearanceOverline` | reference | Text appearance for the Overline style. |


### 3.3 形状（Shape）


`shapeAppearance*` 定义组件圆角/切角风格；`shapeCornerSize*` 定义各档圆角尺寸；`cornerFamily` 取 `rounded`（圆角）或 `cut`（切角）。


| 主题属性 | 类型 | 说明 |
|----------|------|------|
| `?attr/shapeAppearance` | reference | Shape appearance style reference to be used to construct a ShapeAppearanceModel. |
| `?attr/shapeAppearanceOverlay` | reference | Shape appearance overlay style reference to be used to modify the shapeAppearance. |
| `?attr/cornerSize` | dimension\|fraction | Corner size to be used in the ShapeAppearance. All corners default to this value |
| `?attr/cornerSizeTopLeft` | dimension\|fraction | Top left corner size to be used in the ShapeAppearance. |
| `?attr/cornerSizeTopRight` | dimension\|fraction | Top right corner size to be used in the ShapeAppearance. |
| `?attr/cornerSizeBottomRight` | dimension\|fraction | Bottom right corner size to be used in the ShapeAppearance. |
| `?attr/cornerSizeBottomLeft` | dimension\|fraction | Bottom left corner size to be used in the ShapeAppearance. |
| `?attr/cornerFamily` | enum | Corner family to be used in the ShapeAppearance. All corners default to this value |
| `?attr/cornerFamilyTopLeft` | enum | Top left corner family to be used in the ShapeAppearance. |
| `?attr/cornerFamilyTopRight` | enum | Top right corner family to be used in the ShapeAppearance. |
| `?attr/cornerFamilyBottomRight` | enum | Bottom right corner family to be used in the ShapeAppearance. |
| `?attr/cornerFamilyBottomLeft` | enum | Bottom left corner family to be used in the ShapeAppearance. |
| `?attr/shapeCornerFamily` | enum | The corner family for all shape appearance styles. |
| `?attr/widthChange` | dimension\|fraction | The change on width. Dimension for absolute value; fraction for relative value. |
| `?attr/shapeCornerSizeExtraSmall` | dimension\|fraction | The size of extra small corners. |
| `?attr/shapeCornerSizeSmall` | dimension\|fraction | The size of small corners. |
| `?attr/shapeCornerSizeMedium` | dimension\|fraction | The size of medium corners. |
| `?attr/shapeCornerSizeLarge` | dimension\|fraction | The size of large corners. |
| `?attr/shapeCornerSizeLargeIncreased` | dimension\|fraction | The size of corners that are slightly larger than "Large". |
| `?attr/shapeCornerSizeExtraLarge` | dimension\|fraction | The size of extra large corners. |
| `?attr/shapeCornerSizeExtraLargeIncreased` | dimension\|fraction | The size of corners that are slightly larger than "Extra Large". |
| `?attr/shapeCornerSizeExtraExtraLarge` | dimension\|fraction | The size of extra extra large corners. |
| `?attr/shapeAppearanceCornerExtraSmall` | reference | Shape appearance style reference with extra small corners. |
| `?attr/shapeAppearanceCornerSmall` | reference | Shape appearance style reference with small corners. |
| `?attr/shapeAppearanceCornerMedium` | reference | Shape appearance style reference with medium corners. |
| `?attr/shapeAppearanceCornerLarge` | reference | Shape appearance style reference with large corners. |
| `?attr/shapeAppearanceCornerLargeIncreased` | reference | Shape appearance style reference with corners that are slightly larger than "Large". |
| `?attr/shapeAppearanceCornerExtraLarge` | reference | Shape appearance style reference with extra large corners. |
| `?attr/shapeAppearanceCornerExtraLargeIncreased` | reference | Shape appearance style reference with corners that are slightly larger than "Extra Large". |
| `?attr/shapeAppearanceCornerExtraExtraLarge` | reference | Shape appearance style reference with extra extra large corners. |
| `?attr/shapeAppearanceSmallComponent` | reference | Deprecated: Use shapeAppearanceCorner* attributes. Shape appearance style reference for small components. |
| `?attr/shapeAppearanceMediumComponent` | reference | Shape appearance style reference for medium components. |
| `?attr/shapeAppearanceLargeComponent` | reference | Shape appearance style reference for large components. |


### 3.4 动效（Motion）


`motionDuration*` 定义时长档位，`motionEasing*` 定义缓动曲线，`motionSpring*` 定义弹簧参数。


| 主题属性 | 类型 | 说明 |
|----------|------|------|
| `?attr/stiffness` | float | Float used as the stiffness of a spring animation. The value must be greater than 0. |
| `?attr/damping` | float | Float used as the damping ratio of a spring animation. The value must be greater than or equal to 0 and is typically between 0 and 1, inclusive. |
| `?attr/motionSpringFastSpatial` | reference | Spring for small components animations such as switches and buttons. |
| `?attr/motionSpringFastEffects` | reference | Spring for color or opacity change on small components such as a switch's thumb changing color. |
| `?attr/motionSpringDefaultSpatial` | reference | Spring for animations that partially cover the screen such as a bottom sheet sliding or a navigation rail expanding. |
| `?attr/motionSpringDefaultEffects` | reference | Spring for color or opacity changes of animations that partially cover the screen such as the opacity of the navigation rail content as the rail expands. |
| `?attr/motionSpringSlowSpatial` | reference | Spring for full screen movements. |
| `?attr/motionSpringSlowEffects` | reference | Spring for full screen color or opacity changes such as content refreshes. |
| `?attr/motionEasingStandardInterpolator` | reference | Standard easing begins and ends at rest. It speeds up quickly and slows down gradually. This easing is used on elements that remain persistent during a transition. |
| `?attr/motionEasingStandardDecelerateInterpolator` | reference | Standard decelerate easing begins at peak velocity and ends at rest. This easing is used when a new element enters the screen. |
| `?attr/motionEasingStandardAccelerateInterpolator` | reference | Standard accelerate starts at rest and ends at peak velocity. This easing is used when an element permanently leaves the screen. |
| `?attr/motionEasingEmphasizedInterpolator` | reference | Emphasized easing begins and ends at rest. It speeds up quickly and slows down very gradually. This easing is used on elements that remain persistent during a transition. |
| `?attr/motionEasingEmphasizedDecelerateInterpolator` | reference | Emphasized decelerate easing begins at peak velocity and ends at rest. This easing is used when a new element enters the screen. |
| `?attr/motionEasingEmphasizedAccelerateInterpolator` | reference | Emphasized accelerate starts at rest and ends at peak velocity. This easing is used when an element permanently leaves the screen. |
| `?attr/motionEasingLinearInterpolator` | reference | Linear is a constant rate of change for simple animations, such as fades. |
| `?attr/motionDurationShort1` | integer | Short durations are used for animations with small transition areas, such as selection controls. |
| `?attr/motionDurationShort2` | integer |  |
| `?attr/motionDurationShort3` | integer |  |
| `?attr/motionDurationShort4` | integer |  |
| `?attr/motionDurationMedium1` | integer | Medium durations are used for animations that cover medium transition areas such as an expanding FAB. |
| `?attr/motionDurationMedium2` | integer |  |
| `?attr/motionDurationMedium3` | integer |  |
| `?attr/motionDurationMedium4` | integer |  |
| `?attr/motionDurationLong1` | integer | Long durations are used for animations that traverse a large portion of the screen. |
| `?attr/motionDurationLong2` | integer |  |
| `?attr/motionDurationLong3` | integer |  |
| `?attr/motionDurationLong4` | integer |  |
| `?attr/motionDurationExtraLong1` | integer | Extra long durations are usually used for ambient transitions that don't involve user input. For example, an auto-advancing carousel. |
| `?attr/motionDurationExtraLong2` | integer |  |
| `?attr/motionDurationExtraLong3` | integer |  |
| `?attr/motionDurationExtraLong4` | integer |  |


### 3.5 高度（Elevation）


控制深色模式下的高度叠加色（elevation overlay）。


| 主题属性 | 类型 | 说明 |
|----------|------|------|
| `?attr/elevationOverlayEnabled` | boolean | Flag that determines whether elevation overlays (translucent overlay based on elevation to provide contrast) are enabled. Default is false in light themes and true in dark themes. |
| `?attr/elevationOverlayColor` | color | The color of the elevation overlay layer, which will be used with an alpha percentage based on elevation. |
| `?attr/elevationOverlayAccentColor` | color | The color of the elevation overlay accent layer, which will be placed on top of the composited background and overlay color. |


---


## 4. enum / flag 完整取值


> enum 只能取其一；flag 可用 `|` 组合。


### button


#### `app:iconGravity` — flag（可 `|` 组合）


Specifies how the icon should be positioned on the X axis.


| 取值 | 位值 |
|------|------|
| `start` | 0x1 |
| `textStart` | 0x2 |
| `end` | 0x3 |
| `textEnd` | 0x4 |
| `top` | 0x10 |
| `textTop` | 0x20 |


#### `app:overflowMode` — enum（取其一）


| 取值 | 常量值 |
|------|--------|
| `none` | 0 |
| `menu` | 1 |
| `wrap` | 2 |


#### `app:secondaryIconGravity` — flag（可 `|` 组合）


Specifies how the secondary icon should be positioned on the X axis.


| 取值 | 位值 |
|------|------|
| `start` | 0x1 |
| `textStart` | 0x2 |
| `end` | 0x3 |
| `textEnd` | 0x4 |
| `top` | 0x10 |
| `textTop` | 0x20 |


#### `app:secondaryIconTintMode` — enum（取其一）


Tint mode for secondary icon drawable to display.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |


### textfield


#### `app:boxBackgroundMode` — enum（取其一）


Whether the text input area should be drawn as a filled box, an outline box, or not as a box.


| 取值 | 常量值 |
|------|--------|
| `none` | 0 |
| `filled` | 1 |
| `outline` | 2 |


#### `app:endIconMode` — enum（取其一）


The end icon mode of the TextInputLayout. It will display one of the end icons detailed below, or no end icon.


| 取值 | 常量值 |
|------|--------|
| `custom` | -1 |
| `none` | 0 |
| `password_toggle` | 1 |
| `clear_text` | 2 |
| `dropdown_menu` | 3 |


#### `app:endIconScaleType` — enum（取其一）


The scale type of the end icon.


| 取值 | 常量值 |
|------|--------|
| `fitXY` | 0 |
| `fitStart` | 1 |
| `fitCenter` | 2 |
| `fitEnd` | 3 |
| `center` | 4 |
| `centerCrop` | 5 |
| `centerInside` | 6 |


#### `app:endIconTintMode` — enum（取其一）


Blending mode used to apply the background tint.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |


#### `app:errorIconTintMode` — enum（取其一）


Blending mode used to apply the error icon tint.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |


#### `app:passwordToggleTintMode` — enum（取其一）


Blending mode used to apply the background tint. Deprecated. Use endIconTintMode instead.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |


#### `app:startIconScaleType` — enum（取其一）


The scale type of the start icon.


| 取值 | 常量值 |
|------|--------|
| `fitXY` | 0 |
| `fitStart` | 1 |
| `fitCenter` | 2 |
| `fitEnd` | 3 |
| `center` | 4 |
| `centerCrop` | 5 |
| `centerInside` | 6 |


#### `app:startIconTintMode` — enum（取其一）


Blending mode used to apply the background tint.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |


### card


#### `app:checkedIconGravity` — enum（取其一）


Specifies how the checked icon should be positioned.


| 取值 | 常量值 |
|------|--------|
| `TOP_END` | 8388661 |
| `TOP_START` | 8388659 |
| `BOTTOM_END` | 8388693 |
| `BOTTOM_START` | 8388691 |


### appbar


#### `app:collapsedTitleGravity` — flag（可 `|` 组合）


Specifies how the title should be positioned when collapsed.


| 取值 | 位值 |
|------|------|
| `top` | 0x30 |
| `bottom` | 0x50 |
| `left` | 0x03 |
| `right` | 0x05 |
| `center_vertical` | 0x10 |
| `fill_vertical` | 0x70 |
| `center_horizontal` | 0x01 |
| `center` | 0x11 |
| `start` | 0x00800003 |
| `end` | 0x00800005 |


#### `app:collapsedTitleGravityMode` — enum（取其一）


The mode in which the gravity of the collapsed title is calculated.


| 取值 | 常量值 |
|------|--------|
| `entireSpace` | 0 |
| `availableSpace` | 1 |


#### `app:expandedTitleGravity` — flag（可 `|` 组合）


Specifies how the title should be positioned when expanded.


| 取值 | 位值 |
|------|------|
| `top` | 0x30 |
| `bottom` | 0x50 |
| `left` | 0x03 |
| `right` | 0x05 |
| `center_vertical` | 0x10 |
| `fill_vertical` | 0x70 |
| `center_horizontal` | 0x01 |
| `center` | 0x11 |
| `start` | 0x00800003 |
| `end` | 0x00800005 |


#### `app:layout_collapseMode` — enum（取其一）


| 取值 | 常量值 |
|------|--------|
| `none` | 0 |
| `pin` | 1 |
| `parallax` | 2 |


#### `app:layout_scrollEffect` — enum（取其一）


| 取值 | 常量值 |
|------|--------|
| `none` | 0 |
| `compress` | 1 |


#### `app:layout_scrollFlags` — flag（可 `|` 组合）


| 取值 | 位值 |
|------|------|
| `noScroll` | 0x0 |
| `scroll` | 0x1 |
| `exitUntilCollapsed` | 0x2 |
| `enterAlways` | 0x4 |
| `enterAlwaysCollapsed` | 0x8 |
| `snap` | 0x10 |
| `snapMargins` | 0x20 |


#### `app:logoScaleType` — enum（取其一）


scale type for logo's imageView.


| 取值 | 常量值 |
|------|--------|
| `matrix` | 0 |
| `fitXY` | 1 |
| `fitStart` | 2 |
| `fitCenter` | 3 |
| `fitEnd` | 4 |
| `center` | 5 |
| `centerCrop` | 6 |
| `centerInside` | 7 |


#### `app:titleCollapseMode` — enum（取其一）


Mode to specify the effect used to collapse and expand the title text.


| 取值 | 常量值 |
|------|--------|
| `scale` | 0 |
| `fade` | 1 |


#### `app:titleTextEllipsize` — enum（取其一）


The text ellipsize of the collapsedToolbarLayout title


| 取值 | 常量值 |
|------|--------|
| `start` | 0 |
| `middle` | 1 |
| `end` | 2 |
| `marquee` | 3 |


### navigation


#### `app:expandedWidth` — enum（取其一）


The desired width of the navigation items' active indicator when it is expanded to wrap the item content.


| 取值 | 常量值 |
|------|--------|
| `match_parent` | -1 |
| `wrap_content` | -2 |


#### `app:itemGravity` — enum（取其一）


The gravity of the item within the Navigation Bar


| 取值 | 常量值 |
|------|--------|
| `top_center` | 49 |
| `center` | 17 |
| `start_center` | 8388627 |


#### `app:itemIconGravity` — enum（取其一）


The item's icon gravity which determines the layout configuration of the navigation item.


| 取值 | 常量值 |
|------|--------|
| `top` | 0 |
| `start` | 1 |


#### `app:labelVisibilityMode` — enum（取其一）


Whether navigation items display with a label, without a label, or with a label during selected state. Can also be "auto", which uses the item count to determine whether to show or hide the label.


| 取值 | 常量值 |
|------|--------|
| `auto` | -1 |
| `selected` | 0 |
| `labeled` | 1 |
| `unlabeled` | 2 |


### navigationrail


#### `app:menuGravity` — enum（取其一）


Specifies how the navigation rail destinations should be aligned as a group.


| 取值 | 常量值 |
|------|--------|
| `top` | 49 |
| `center` | 17 |
| `bottom` | 81 |


### tabs


#### `app:tabGravity` — enum（取其一）


Gravity constant for tabs.


| 取值 | 常量值 |
|------|--------|
| `fill` | 0 |
| `center` | 1 |
| `start` | 2 |


#### `app:tabIconTintMode` — enum（取其一）


Blending mode to apply to tab icons.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |
| `add` | 16 |


#### `app:tabIndicatorAnimationMode` — enum（取其一）


The animation mode used to animate the selection indicator between destinations.


| 取值 | 常量值 |
|------|--------|
| `linear` | 0 |
| `elastic` | 1 |
| `fade` | 2 |


#### `app:tabIndicatorGravity` — enum（取其一）


Gravity constant for tab selection indicator.


| 取值 | 常量值 |
|------|--------|
| `bottom` | 0 |
| `center` | 1 |
| `top` | 2 |
| `stretch` | 3 |


#### `app:tabMode` — enum（取其一）


The behavior mode for the Tabs in this layout


| 取值 | 常量值 |
|------|--------|
| `scrollable` | 0 |
| `fixed` | 1 |
| `auto` | 2 |


### floatingactionbutton


#### `app:extendStrategy` — enum（取其一）


Which extend strategy to use to extend the FAB.


| 取值 | 常量值 |
|------|--------|
| `auto` | 0 |
| `wrap_content` | 1 |
| `match_parent` | 2 |


#### `app:fabSize` — enum（取其一）


Size for the FAB. If fabCustomSize is set, this will be ignored. Deprecated in M3.


| 取值 | 常量值 |
|------|--------|
| `auto` | -1 |
| `normal` | 0 |
| `mini` | 1 |


### snackbar


#### `app:animationMode` — enum（取其一）


Sets the enter and exit animations for a Snackbar.


| 取值 | 常量值 |
|------|--------|
| `slide` | 0 |
| `fade` | 1 |


### progressindicator


#### `app:hideAnimationBehavior` — enum（取其一）


The animation behavior to hide the indicator and track.


| 取值 | 常量值 |
|------|--------|
| `none` | 0 |
| `outward` | 1 |
| `inward` | 2 |
| `escape` | 3 |


#### `app:indeterminateAnimationType` — enum（取其一）


The animation style of the indeterminate mode.


| 取值 | 常量值 |
|------|--------|
| `contiguous` | 0 |
| `disjoint` | 1 |


#### `app:indeterminateAnimationTypeCircular` — enum（取其一）


The animation style of the indeterminate mode.


| 取值 | 常量值 |
|------|--------|
| `advance` | 0 |
| `retreat` | 1 |


#### `app:indicatorDirectionCircular` — enum（取其一）


The direction in which the circular indicator progresses, in the determinate mode, and is animated, in the indeterminate mode.


| 取值 | 常量值 |
|------|--------|
| `clockwise` | 0 |
| `counterclockwise` | 1 |


#### `app:indicatorDirectionLinear` — enum（取其一）


The direction in which the linear indicator progresses, in the determinate mode, and is animated, in the indeterminate mode.


| 取值 | 常量值 |
|------|--------|
| `leftToRight` | 0 |
| `rightToLeft` | 1 |
| `startToEnd` | 2 |
| `endToStart` | 3 |


#### `app:showAnimationBehavior` — enum（取其一）


The animation behavior to show the indicator and track.


| 取值 | 常量值 |
|------|--------|
| `none` | 0 |
| `outward` | 1 |
| `inward` | 2 |


### slider


#### `app:labelBehavior` — enum（取其一）


Determines if Slider should increase its default height to include space for the label.


| 取值 | 常量值 |
|------|--------|
| `floating` | 0 |
| `withinBounds` | 1 |
| `gone` | 2 |
| `visible` | 3 |


#### `app:tickVisibilityMode` — enum（取其一）


Mode to specify the visibility of tick marks. Only used when the slider is in discrete mode.


| 取值 | 常量值 |
|------|--------|
| `autoLimit` | 0 |
| `autoHide` | 1 |
| `hidden` | 2 |


### materialswitch


#### `app:thumbIconTintMode` — enum（取其一）


The blending mode used to apply the tint specified by thumbIconTint to thumbIcon. The default mode is SRC_IN if not specified.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |
| `add` | 16 |


#### `app:trackDecorationTintMode` — enum（取其一）


The blending mode used to apply the tint specified by trackDecorationTint to trackDecoration. The default mode is SRC_IN if not specified.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |
| `add` | 16 |


### checkbox


#### `app:buttonIconTintMode` — enum（取其一）


The blending mode used to apply the tint specified by buttonIconTint to buttonIcon. The default mode is SRC_IN if not specified.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |
| `add` | 16 |


#### `app:checkedState` — enum（取其一）


The state of the checkbox. Can be unchecked, checked, or indeterminate.


| 取值 | 常量值 |
|------|--------|
| `unchecked` | 0 |
| `checked` | 1 |
| `indeterminate` | 2 |


### bottomappbar


#### `app:fabAlignmentMode` — enum（取其一）


The alignment of the fab relative to the BottomAppBar.


| 取值 | 常量值 |
|------|--------|
| `center` | 0 |
| `end` | 1 |


#### `app:fabAnchorMode` — enum（取其一）


The anchor mode of the fab relative to the BottomAppBar.


| 取值 | 常量值 |
|------|--------|
| `embed` | 0 |
| `cradle` | 1 |


#### `app:fabAnimationMode` — enum（取其一）


The animation mode that should be used when the fab animates between alignment modes.


| 取值 | 常量值 |
|------|--------|
| `scale` | 0 |
| `slide` | 1 |


#### `app:menuAlignmentMode` — enum（取其一）


The alignment of the BottomAppBar menu items.


| 取值 | 常量值 |
|------|--------|
| `auto` | 0 |
| `start` | 1 |


### bottomsheet


#### `app:behavior_peekHeight` — enum（取其一）


The height of the bottom sheet when it is collapsed.


| 取值 | 常量值 |
|------|--------|
| `auto` | -1 |


#### `app:behavior_saveFlags` — flag（可 `|` 组合）


Behavior properties will be saved and restored by evaluating each flag. usage: app:behavior_saveFlags=”hideable\|skipCollapsed”


| 取值 | 位值 |
|------|------|
| `peekHeight` | 0x1 |
| `fitToContents` | 0x2 |
| `hideable` | 0x4 |
| `skipCollapsed` | 0x8 |
| `all` | -1 |
| `none` | 0 |


### carousel


#### `app:carousel_alignment` — enum（取其一）


The alignment of where the large items are laid out in the carousel.


| 取值 | 常量值 |
|------|--------|
| `start` | 0 |
| `center` | 1 |


### badge


#### `app:badgeFixedEdge` — enum（取其一）


The edge of the badge that is fixed and does not grow along with the badge.


| 取值 | 常量值 |
|------|--------|
| `start` | 0 |
| `end` | 1 |


#### `app:badgeGravity` — enum（取其一）


| 取值 | 常量值 |
|------|--------|
| `TOP_END` | 8388661 |
| `TOP_START` | 8388659 |
| `BOTTOM_END` | 8388693 |
| `BOTTOM_START` | 8388691 |


#### `app:offsetAlignmentMode` — enum（取其一）


Determines where the badge offsets begin in reference to the anchor.


| 取值 | 常量值 |
|------|--------|
| `edge` | 0 |
| `legacy` | 1 |


### listitem


#### `app:primaryActionSwipeMode` — enum（取其一）


Defines the behavior when swiping to reveal the primary action of the ListItemRevealLayout.


| 取值 | 常量值 |
|------|--------|
| `disabled` | 0 |
| `indirect` | 1 |
| `direct` | 2 |


### shape


#### `app:cornerFamily` — enum（取其一）


Corner family to be used in the ShapeAppearance. All corners default to this value


| 取值 | 常量值 |
|------|--------|
| `rounded` | 0 |
| `cut` | 1 |


#### `app:cornerFamilyBottomLeft` — enum（取其一）


Bottom left corner family to be used in the ShapeAppearance.


| 取值 | 常量值 |
|------|--------|
| `rounded` | 0 |
| `cut` | 1 |


#### `app:cornerFamilyBottomRight` — enum（取其一）


Bottom right corner family to be used in the ShapeAppearance.


| 取值 | 常量值 |
|------|--------|
| `rounded` | 0 |
| `cut` | 1 |


#### `app:cornerFamilyTopLeft` — enum（取其一）


Top left corner family to be used in the ShapeAppearance.


| 取值 | 常量值 |
|------|--------|
| `rounded` | 0 |
| `cut` | 1 |


#### `app:cornerFamilyTopRight` — enum（取其一）


Top right corner family to be used in the ShapeAppearance.


| 取值 | 常量值 |
|------|--------|
| `rounded` | 0 |
| `cut` | 1 |


#### `app:shapeCornerFamily` — enum（取其一）


The corner family for all shape appearance styles.


| 取值 | 常量值 |
|------|--------|
| `rounded` | 0 |
| `cut` | 1 |


### transition


#### `app:motionPath` — enum（取其一）


Defines whether certain transitions such as the Container Transform move along a straight (linear) path or arced path. Can also be in the format of generic path data.


| 取值 | 常量值 |
|------|--------|
| `linear` | 0 |
| `arc` | 1 |


---


## 5. 完整属性字典（全部 913 个）


> Material 3 定义的所有属性，按字母序。"所属模块"列标明属性定义所在的模块。


### A


| 属性 | 类型 | 可选值 | 所属模块 | 说明 |
|------|------|--------|----------|------|
| `app:actionTextColorAlpha` | float |  | snackbar | Alpha level for the action button text, to allow for adjusting the lightness or darkness of the theme color used for Snackbar text buttons (e.g., colorPrimary). |
| `app:activeIndicatorLabelPadding` | dimension |  | navigation | Padding between the active indicator container and label. |
| `app:adaptiveMaxWidthEnabled` | boolean |  | search | Whether or not to set an adaptive maximum width on the SearchBar based on the available width in the parent view. If the max width is set explicitly, it will take precedence over this attribute. |
| `app:addElevationShadow` | boolean |  | bottomappbar | Whether or not to add shadows for the bottom app bar. |
| `android:background` |  |  | button | Background for the MaterialButton. If this is set to a drawable or color, MaterialButton will respect this background and not create its own MaterialShapeDrawable for the background. This means that the insets, shape appearance, and stroke will be ignored. If this attribute is not set or is @empty or @null, a MaterialShapeDrawable will be used for the background based on the insets, shape appearance, and stroke. |
| `android:button` |  |  | checkbox |  |
| `android:checkable` |  |  | button | Whether the card can be checked. |
| `android:checked` |  |  | button | Whether the button can be checked. |
| `android:color` |  |  | navigation | The color to be used for the navigation item's active indicator. |
| `android:elevation` |  |  | bottomsheet |  |
| `android:ellipsize` |  |  | chip | If set, causes words that are longer than the view is wide to be ellipsized instead of truncated at the end. |
| `android:enabled` |  |  | button | Whether all child buttons are enabled. |
| `android:fitsSystemWindows` |  |  | navigation |  |
| `android:fontVariationSettings` |  |  | chip |  |
| `android:foreground` |  |  | internal |  |
| `android:foregroundGravity` |  |  | internal |  |
| `android:height` |  |  | navigation | The desired height of the navigation items' active indicator. |
| `android:hint` |  |  | textfield | The hint to display in the floating label. |
| `android:icon` |  |  | tabs | Icon to display in the tab. |
| `android:indeterminate` |  |  | progressindicator | Whether the progress indicator should be indeterminate mode. |
| `android:inputType` |  |  | textfield |  |
| `android:insetBottom` |  |  | button |  |
| `android:insetLeft` |  |  | button |  |
| `android:insetRight` |  |  | button |  |
| `android:insetTop` |  |  | button |  |
| `android:keyboardNavigationCluster` |  |  | appbar |  |
| `android:layout` |  |  | tabs | A reference to a layout resource to be displayed in the tab. |
| `android:layout_gravity` |  |  | navigation |  |
| `android:layout_margin` |  |  | tooltip |  |
| `android:letterSpacing` |  |  | resources |  |
| `android:lineHeight` |  |  | textview |  |
| `android:maxEms` |  |  | textfield | Makes the text field be at most this many ems wide if its width is set to wrap_content. |
| `android:maxHeight` |  |  | bottomsheet |  |
| `android:maxWidth` |  |  | textfield | Makes the text field be at most this dimension wide in pixels if its width is set to wrap_content. |
| `android:minEms` |  |  | textfield | Makes the text field be at least this many ems wide if its width is set to wrap_content. |
| `android:minHeight` |  |  | bottomnavigation | The min height this view should maintain. |
| `android:minWidth` |  |  | textfield | Makes the text field be at least this dimension wide in pixels if its width is set to wrap_content. |
| `android:orientation` |  |  | slider |  |
| `android:padding` |  |  | tooltip |  |
| `android:popupElevation` |  |  | textfield |  |
| `android:spacing` |  |  | button | The spacing between inclusive buttons. Outlines will overlap, when set to zero or negative. |
| `android:stepSize` |  |  | slider |  |
| `android:text` |  |  | chip | Text to display on the chip. |
| `android:textAppearance` |  |  | chip | Default appearance of text: color, typeface, size, and style. |
| `android:textColor` |  |  | chip | Text color. Overrides the color set in the textAppearance |
| `android:textColorHint` |  |  | textfield | The text color for the hint when the text field is not activated (such as for the resting and disabled states). |
| `android:textSize` |  |  | chip | Text size. Overrides the size set in the textAppearance |
| `android:touchscreenBlocksFocus` |  |  | appbar |  |
| `android:value` |  |  | slider |  |
| `android:valueFrom` |  |  | slider |  |
| `android:valueTo` |  |  | slider |  |
| `android:width` |  |  | navigation | The desired width of the navigation items' active indicator. |
| `android:windowFullscreen` |  |  | datepicker |  |
| `app:animateMenuItems` | boolean |  | search | Whether the menu items should be animated from the SearchBar to the SearchView. Default is true. Set to false if inflating the same menu for both the SearchBar and SearchView. |
| `app:animateNavigationIcon` | boolean |  | search | Whether the navigation icon should be animated from the SearchBar to the SearchView. Default is true. Set to false if using the same navigation icon for both the SearchBar and SearchView. |
| `app:animationMode` | enum | slide / fade | snackbar | Sets the enter and exit animations for a Snackbar. |
| `app:appBarLayoutStyle` | reference |  | appbar | Style to use for AppBarLayouts in this theme. |
| `app:autoAdjustToWithinGrandparentBounds` | boolean |  | badge | Automatically move the badge so it is within the anchor view's grandparent's bounds. Deprecated, badges are now automatically moved to within the first ancestor that clips its children. |
| `app:autoShowKeyboard` | boolean |  | search | Whether the soft keyboard should be shown when the SearchView is shown. Default is true. |


### B


| 属性 | 类型 | 可选值 | 所属模块 | 说明 |
|------|------|--------|----------|------|
| `app:backHandlingEnabled` | boolean |  | search | Whether the automatic back handling behavior should be enabled. Default is true. |
| `app:backgroundColor` | color |  | badge |  |
| `app:backgroundInsetBottom` | dimension |  | dialog |  |
| `app:backgroundInsetEnd` | dimension |  | dialog |  |
| `app:backgroundInsetStart` | dimension |  | dialog |  |
| `app:backgroundInsetTop` | dimension |  | dialog |  |
| `app:backgroundOverlayColorAlpha` | float |  | snackbar | Alpha level for the color that is overlaid on top of the background color. Ignored if backgroundTint is set. |
| `app:backgroundTint` | color |  | button | Background tint for the navigation bar. |
| `app:backgroundTintMode` |  |  | button | Background tint mode used by the Snackbar background drawable. |
| `app:badgeFixedEdge` | enum | start / end | badge | The edge of the badge that is fixed and does not grow along with the badge. |
| `app:badgeGravity` | enum | TOP_END / TOP_START / BOTTOM_END / BOTTOM_START | badge |  |
| `app:badgeHeight` | dimension |  | badge | Height of the badge without text. |
| `app:badgeRadius` | dimension |  | badge | The radius of a badge without text (a "dot"). Deprecated, use badgeWidth and badgeHeight instead. If set, will override badge width/height. |
| `app:badgeShapeAppearance` | reference |  | badge | Shape appearance style reference for the badge without text (a "dot"). |
| `app:badgeShapeAppearanceOverlay` | reference |  | badge | Shape appearance overlay style reference for the badge without text (a "dot"). To be used to augment attributes declared in the badgeWithTextShapeAppearance. |
| `app:badgeStyle` | reference |  | badge | Style to use for Badges in this theme. |
| `app:badgeText` | string |  | badge |  |
| `app:badgeTextAppearance` | reference |  | badge | A reference to a TextAppearance style to be applied to badge text. |
| `app:badgeTextColor` | color |  | badge |  |
| `app:badgeVerticalPadding` | dimension |  | badge | Top and bottom padding for a badge that is tall due to large text. |
| `app:badgeWidePadding` | dimension |  | badge | Start and end padding for a badge that is oblong due to long text. |
| `app:badgeWidth` | dimension |  | badge | Width of the badge without text. |
| `app:badgeWithTextHeight` | dimension |  | badge | Height of the badge with text. |
| `app:badgeWithTextRadius` | dimension |  | badge | Radius of a badge with text. Deprecated, use badgeWithTextWidth and badgeWithTextHeight instead. If set, will override badge with text's width/height. |
| `app:badgeWithTextShapeAppearance` | reference |  | badge | Shape appearance style reference for the badge with text. |
| `app:badgeWithTextShapeAppearanceOverlay` | reference |  | badge | Shape appearance overlay style reference for the badge with text. To be used to augment attributes declared in the badgeWithTextShapeAppearance. |
| `app:badgeWithTextWidth` | dimension |  | badge | Width of the badge with text. |
| `app:behavior_autoExpandOnRequestChildRectangleOffscreen` | boolean |  | bottomsheet | Whether the bottom sheet should automatically expand when one of its children requests to be on screen. For example, if an off-screen child gains focus during input navigation (e.g., using tab or arrow keys) while the bottom sheet is collapsed, the sheet will expand to reveal the focused child, improving accessibility. Internally, the behavior relies on onRequestChildRectangleOnScreen. Only works on Android API level 36+. Default is true. |
| `app:behavior_autoHide` | boolean |  | floatingactionbutton | Whether the FAB should automatically hide when there is no space for it. |
| `app:behavior_autoShrink` | boolean |  | floatingactionbutton | Whether the extended FAB should automatically shrink when there is no space for it. |
| `app:behavior_draggable` | boolean |  | bottomsheet | Whether this bottom sheet is draggable. If not, the app will have to supply different means to expand and collapse the sheet. Attribute declaration is in the resources package. |
| `app:behavior_draggableOnNestedScroll` | boolean |  | bottomsheet | Whether this bottom sheet is draggable when the nested scrolling child view is scrolled. Default is true. |
| `app:behavior_expandedOffset` | reference\|dimension |  | bottomsheet | The top offset of the BottomSheet in the expanded-state when fitsToContent is false. The default value is 0, which results in the sheet matching the parent's top. |
| `app:behavior_fitToContents` | boolean |  | bottomsheet | Whether height of expanded sheet wraps content or not |
| `app:behavior_halfExpandedRatio` | reference\|float |  | bottomsheet | The ratio to be used to set the height of half-expanded state in proportion to parent, when fitToContents is false. Defaults to true half, 0.5, if not explicitly set. Ratio must be a float value between 0 and 1 and produce a half-expanded state height larger than the peek height for the half-expanded state to be operational |
| `app:behavior_hideable` | boolean |  | bottomsheet | Whether this bottom sheet can be hidden by dragging it further downwards |
| `app:behavior_multipleScrollingChildrenSupported` | boolean |  | bottomsheet | Whether or not the bottom sheet should support multiple scrolling children. If false, the bottom sheet will only support the first scrolling child. |
| `app:behavior_overlapTop` | dimension |  | appbar | The amount that the scrolling view should overlap the bottom of any AppBarLayout |
| `app:behavior_peekHeight` | dimension | auto | bottomsheet | The height of the bottom sheet when it is collapsed. |
| `app:behavior_saveFlags` | flag | peekHeight / fitToContents / hideable / skipCollapsed / all / none | bottomsheet | Behavior properties will be saved and restored by evaluating each flag. usage: app:behavior_saveFlags=”hideable\|skipCollapsed” |
| `app:behavior_significantVelocityThreshold` | dimension |  | bottomsheet | The vertical velocity threshold considered significant enough to warrant a vertical swipe. |
| `app:behavior_skipCollapsed` | boolean |  | bottomsheet | Skip the collapsed state once expanded; no effect unless it is hideable |
| `app:borderWidth` | dimension |  | floatingactionbutton | The width of the border around the FAB. |
| `app:bottomAppBarStyle` | reference |  | bottomappbar | Style to use for BottomAppBar in this theme. |
| `app:bottomInsetScrimEnabled` | boolean |  | navigation | Whether or not the navigation view should draw a scrim behind the bottom window inset, usually the navigation area, when drawing edge to edge. |
| `app:bottomNavigationStyle` | reference |  | bottomnavigation | Style to use for BottomNavigationViews in the theme. |
| `app:bottomSheetDialogTheme` | reference |  | bottomsheet | Theme to use for modal bottom sheet dialogs spawned from this theme. |
| `app:bottomSheetDragHandleStyle` | reference |  | bottomsheet | Style of drag handle views when being used with bottom sheets. |
| `app:bottomSheetStyle` | reference |  | bottomsheet | Style to use for modal bottom sheets in this theme. |
| `app:boxBackgroundColor` | color |  | textfield | The color to use for the box's background color when in filled box mode. If a non-stateful color resource is specified, default colors will be used for the hover and disabled states. |
| `app:boxBackgroundMode` | enum | none / filled / outline | textfield | Whether the text input area should be drawn as a filled box, an outline box, or not as a box. |
| `app:boxCollapsedPaddingTop` | dimension |  | textfield | Value to use for the EditText's collapsed top padding in box mode. |
| `app:boxCornerRadiusBottomEnd` | dimension |  | textfield | The value to use for the box's bottom end corner radius when in box mode. |
| `app:boxCornerRadiusBottomStart` | dimension |  | textfield | The value to use for the box's bottom start corner radius when in box mode. |
| `app:boxCornerRadiusTopEnd` | dimension |  | textfield | The value to use for the box's top end corner radius when in box mode. |
| `app:boxCornerRadiusTopStart` | dimension |  | textfield | The value to use for the box's top start corner radius when in box mode. |
| `app:boxStrokeColor` | color |  | textfield | The color to use for the box's stroke when in outline box mode. |
| `app:boxStrokeErrorColor` | color |  | textfield | The color to use for the box's stroke in outline box mode when an error is being displayed. If not set, it defaults to errorTextColor if on error state, or to counterOverflowTextColor if on overflow state. |
| `app:boxStrokeWidth` | dimension |  | textfield | The value to use for the box's stroke when in outline box mode, or for the underline stroke in filled mode. |
| `app:boxStrokeWidthFocused` | dimension |  | textfield | The value to use for the focused box's stroke when in outline box mode, or for the focused underline stroke in filled mode.. |
| `app:buttonCompat` |  |  | checkbox |  |
| `app:buttonIcon` | reference |  | checkbox | Icon of the checkbox button. |
| `app:buttonIconTint` | reference\|color |  | checkbox | Tint for the icon of the checkbox button, if present. Set to null if using custom drawables that should not be tinted. |
| `app:buttonIconTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | checkbox | The blending mode used to apply the tint specified by buttonIconTint to buttonIcon. The default mode is SRC_IN if not specified. |
| `app:buttonSizeChange` | reference |  | button | The reference to the state list of the size change per state of all child buttons. |
| `app:buttonTint` |  |  | checkbox | Tint for the checkbox button. Set to null if using custom drawables that should not be tinted. |


### C


| 属性 | 类型 | 可选值 | 所属模块 | 说明 |
|------|------|--------|----------|------|
| `app:cardForegroundColor` | color |  | card | Foreground color for CardView. |
| `app:carousel_alignment` | enum | start / center | carousel | The alignment of where the large items are laid out in the carousel. |
| `app:centerIfNoTextEnabled` | boolean |  | checkbox | Whether the MaterialCheckBox button drawable (checkbox icon) will be centered when there is no text set for the checkbox. Default is true. |
| `app:centered` | boolean |  | slider |  |
| `app:checkedButton` | reference |  | button | The id of the child button that should be checked by default within this button group. |
| `app:checkedChip` | reference |  | chip | The id of the child chip that should be checked by default within this chip group. |
| `app:checkedIcon` | reference |  | card | Check icon drawable. |
| `app:checkedIconEnabled` | boolean |  | chip | Deprecated. Use checkedIconVisible instead |
| `app:checkedIconGravity` | enum | TOP_END / TOP_START / BOTTOM_END / BOTTOM_START | card | Specifies how the checked icon should be positioned. |
| `app:checkedIconMargin` | dimension |  | card | Check icon margin for Checkable Cards |
| `app:checkedIconSize` | dimension |  | card | Check icon size for Checkable Cards |
| `app:checkedIconTint` | color |  | card | Tint color for the checked icon. |
| `app:checkedIconVisible` | boolean |  | chip | Whether to show the checked icon. |
| `app:checkedState` | enum | unchecked / checked / indeterminate | checkbox | The state of the checkbox. Can be unchecked, checked, or indeterminate. |
| `app:chipBackgroundColor` | color |  | chip | Background color to apply to the chip. |
| `app:chipCornerRadius` | dimension |  | chip | Corner radius to apply to the chip's shape. |
| `app:chipEndPadding` | dimension |  | chip | Padding at the end of the chip, after the close icon. |
| `app:chipGroupStyle` | reference |  | chip | Style to use for ChipGroups in this theme. |
| `app:chipIcon` | reference |  | chip | Icon drawable to display at the start of the chip. |
| `app:chipIconEnabled` | boolean |  | chip | Deprecated. Use chipIconVisible instead. |
| `app:chipIconSize` | dimension |  | chip | Size of the chip's icon and checked icon. |
| `app:chipIconTint` | color |  | chip | Tint to apply to the chip icon. |
| `app:chipIconVisible` | boolean |  | chip | Whether to show the chip icon. |
| `app:chipMinHeight` | dimension |  | chip | Min height to apply to the chip. Total height includes stroke width. |
| `app:chipMinTouchTargetSize` | dimension |  | chip | Minimum size of chip's touch target, by default, Android recommended 48dp. |
| `app:chipSpacing` | dimension |  | chip | Horizontal and vertical spacing between chips in this group. |
| `app:chipSpacingHorizontal` | dimension |  | chip | Horizontal spacing between chips in this group. |
| `app:chipSpacingVertical` | dimension |  | chip | Vertical spacing between chips in this group. |
| `app:chipStandaloneStyle` | reference |  | chip | Style to use for standalone Chips in this theme, usually to be used in an EditText. |
| `app:chipStartPadding` | dimension |  | chip | The following attributes are adjustable padding on the chip, listed from start to end. Chip starts here. Padding at the start of the chip, before the icon. |
| `app:chipStrokeColor` | color |  | chip | Stroke color to apply to the chip's outline. |
| `app:chipStrokeWidth` | dimension |  | chip | Stroke width to apply to the chip's outline. |
| `app:chipStyle` | reference |  | chip | Style to use for Chips in this theme, usually to be used as a view. |
| `app:chipSurfaceColor` | color |  | chip | Surface layer color to apply to the chip. Do not expose publicly because there is no public getter/setter and the user doesn't need to configure this. |
| `app:circularProgressIndicatorStyle` | reference |  | progressindicator | Style to use for CircularProgressIndicator in this theme. |
| `app:clockFaceBackgroundColor` | color |  | timepicker |  |
| `app:clockHandColor` | color |  | timepicker |  |
| `app:clockIcon` | reference |  | timepicker |  |
| `app:clockNumberTextColor` | color |  | timepicker |  |
| `app:closeIcon` | reference |  | chip | Close icon drawable to display at the end of the chip. |
| `app:closeIconEnabled` | boolean |  | chip | Deprecated. Use closeIconVisible instead. |
| `app:closeIconEndPadding` | dimension |  | chip | Close icon is here. Padding at the end of the close icon, before the end of the chip. If close icon exists. |
| `app:closeIconSize` | dimension |  | chip | Size of the chip's close icon. |
| `app:closeIconStartPadding` | dimension |  | chip | Padding at the start of the close icon, after the text. If close icon exists. |
| `app:closeIconTint` | color |  | chip | Tint to apply to the chip's close icon. |
| `app:closeIconVisible` | boolean |  | chip | Whether to show the close icon. |
| `app:collapsedItemMinHeight` | dimension |  | navigationrail | The minimum height of each menu item when the navigation rail is collapsed. If set, this value overrides itemMinHeight when the navigation rail is collapsed. |
| `app:collapsedSize` | dimension |  | floatingactionbutton | FAB size when collapsed. |
| `app:collapsedSubtitleTextAppearance` | reference |  | appbar | The text appearance of the CollapsingToolbarLayouts subtitle when it is fully 'collapsed' |
| `app:collapsedSubtitleTextColor` | color\|reference |  | appbar | The text color of the CollapsingToolbarLayouts subtitle when it is fully 'collapsed' |
| `app:collapsedTitleGravity` | flag | top / bottom / left / right / center_vertical / fill_vertical / center_horizontal / center / start / end | appbar | Specifies how the title should be positioned when collapsed. |
| `app:collapsedTitleGravityMode` | enum | entireSpace / availableSpace | appbar | The mode in which the gravity of the collapsed title is calculated. |
| `app:collapsedTitleTextAppearance` | reference |  | appbar | The text appearance of the CollapsingToolbarLayouts title when it is fully 'collapsed' |
| `app:collapsedTitleTextColor` | color\|reference |  | appbar | The text color of the CollapsingToolbarLayouts title when it is fully 'collapsed' |
| `app:collapsingToolbarLayoutLargeSize` | reference |  | appbar | Size to use for Large CollapsingToolbarLayouts in this theme. |
| `app:collapsingToolbarLayoutLargeStyle` | reference |  | appbar | Style to use for Large CollapsingToolbarLayouts in this theme. |
| `app:collapsingToolbarLayoutMediumSize` | reference |  | appbar | Size to use for Medium CollapsingToolbarLayouts in this theme. |
| `app:collapsingToolbarLayoutMediumStyle` | reference |  | appbar | Style to use for Medium CollapsingToolbarLayouts in this theme. |
| `app:collapsingToolbarLayoutStyle` | reference |  | appbar | Style to use for CollapsingToolbarLayouts in this theme. |
| `app:colorContainer` | color |  | color | Container colors. These container colors are only meant to be used in component-level styles and resources as a means of indirection. They enable remapping to other attrs like primary, secondary, surface, etc. Color to use for background container. |
| `app:colorContainerChecked` | color |  | color | Color to use for checkable background container in checked state. |
| `app:colorContainerUnchecked` | color |  | color | Color to use for checkable background container in unchecked state. |
| `app:colorErrorContainer` | color |  | color | A tonal variation of the error color suitable for background color of container views. |
| `app:colorOnBackground` |  |  | color | A color that passes accessibility guidelines for text/iconography when drawn on top of background. |
| `app:colorOnContainer` | color |  | color | Color to use for foreground elements on top of colorContainer. |
| `app:colorOnContainerChecked` | color |  | color | Color to use for checkable foreground elements in checked state on top of colorContainer. |
| `app:colorOnContainerUnchecked` | color |  | color | Color to use for checkable foreground elements in unchecked state on top of colorContainer. |
| `app:colorOnError` | color |  | color | A color that passes accessibility guidelines for text/iconography when drawn on top of error. |
| `app:colorOnErrorContainer` | color |  | color | A tonal variation of the on error color that passes accessibility guidelines for text/iconography when drawn on top of error container. |
| `app:colorOnPrimary` | color |  | color | A color that passes accessibility guidelines for text/iconography when drawn on top of primary. |
| `app:colorOnPrimaryContainer` | color |  | color | A color that passes accessibility guidelines for text/iconography when drawn on top of the primary container color. |
| `app:colorOnPrimaryFixed` | color |  | color | The color text/iconography when drawn on top of the fixed primary branding color. |
| `app:colorOnPrimaryFixedVariant` | color |  | color | A lower-emphasized variant of the color on the fixed primary branding color. |
| `app:colorOnPrimarySurface` | color |  | color | A color that passes accessibility guidelines for text/iconography when drawn on top of colorPrimarySurface. |
| `app:colorOnSecondary` | color |  | color | A color that passes accessibility guidelines for text/iconography when drawn on top of secondary. |
| `app:colorOnSecondaryContainer` | color |  | color | A color that passes accessibility guidelines for text/iconography when drawn on top of the secondary container color. |
| `app:colorOnSecondaryFixed` | color |  | color | The color text/iconography when drawn on top of the fixed secondary branding color. |
| `app:colorOnSecondaryFixedVariant` | color |  | color | A lower-emphasized variant of the color on the fixed secondary branding color. |
| `app:colorOnSurface` | color |  | color | A color that passes accessibility guidelines for text/iconography when drawn on top of surface. |
| `app:colorOnSurfaceInverse` | color |  | color | The "on surface" inverse color, useful for inverted backgrounds. |
| `app:colorOnSurfaceVariant` | color |  | color | A tonal variation of the on surface color that passes accessibility guidelines for text/iconography when drawn on top of surface variant. |
| `app:colorOnTertiary` | color |  | color | A color that passes accessibility guidelines for text/iconography when drawn on top of tertiary. |
| `app:colorOnTertiaryContainer` | color |  | color | A color that passes accessibility guidelines for text/iconography when drawn on top of the tertiary container color. |
| `app:colorOnTertiaryFixed` | color |  | color | The color text/iconography when drawn on top of the fixed tertiary branding color. |
| `app:colorOnTertiaryFixedVariant` | color |  | color | A lower-emphasized variant of the color on the fixed tertiary branding color. |
| `app:colorOutline` | color |  | color | A color meant to be used in element outlines. |
| `app:colorOutlineVariant` | color |  | color | A color meant to be used in element outlines on the surface-variant color. |
| `app:colorPrimaryContainer` | color |  | color | A tonal variation of the primary color suitable for background color of container views. |
| `app:colorPrimaryFixed` | color |  | color | A primary branding color for the app, which stays the same between light and dark themes. |
| `app:colorPrimaryFixedDim` | color |  | color | A stronger, more emphasized variant of the fixed primary branding color. |
| `app:colorPrimaryInverse` | color |  | color | The inverse color of colorPrimary. |
| `app:colorPrimarySurface` | color |  | color | A color that corresponds to colorPrimary in light themes and colorSurface in dark themes. |
| `app:colorPrimaryVariant` | color |  | color | Deprecated. A tonal variation of the primary color. |
| `app:colorSecondary` | color |  | color | The secondary branding color for the app, usually a bright complement to the primary branding color. |
| `app:colorSecondaryContainer` | color |  | color | A tonal variation of the secondary color suitable for background color of container views. |
| `app:colorSecondaryFixed` | color |  | color | A secondary branding color for the app, which stays the same between light and dark themes. |
| `app:colorSecondaryFixedDim` | color |  | color | A stronger, more emphasized variant of the fixed secondary branding color. |
| `app:colorSecondaryVariant` | color |  | color | A tonal variation of the secondary color. |
| `app:colorSurface` | color |  | color | The color of surfaces such as cards, sheets, menus. |
| `app:colorSurfaceBright` | color |  | color | Tonal surface color roles. The surface color which always stay the brightest in either dark or light theme. |
| `app:colorSurfaceContainer` | color |  | color | The container color of surface, which replaces the previous surface at elevation level 2. |
| `app:colorSurfaceContainerHigh` | color |  | color | The container color of surface slightly elevated, which replaces the previous surface at elevation level 3. |
| `app:colorSurfaceContainerHighest` | color |  | color | The container color of surface the most elevated, which replaces the previous surface variant. |
| `app:colorSurfaceContainerLow` | color |  | color | The container color of surface slightly lowered, which replaces the previous surface at elevation level 1. |
| `app:colorSurfaceContainerLowest` | color |  | color | The container color of surface the most lowered. |
| `app:colorSurfaceDim` | color |  | color | The surface color which always stay the dimmest in either dark or light theme. |
| `app:colorSurfaceInverse` | color |  | color | The surface inverse color, useful for inverted backgrounds. |
| `app:colorSurfaceVariant` | color |  | color | A tonal variation of the surface color. |
| `app:colorTertiary` | color |  | color | The tertiary branding color for the app, usually a bright complement to the primary branding color. |
| `app:colorTertiaryContainer` | color |  | color | A tonal variation of the tertiary color suitable for background color of container views. |
| `app:colorTertiaryFixed` | color |  | color | A tertiary branding color for the app, which stays the same between light and dark themes. |
| `app:colorTertiaryFixedDim` | color |  | color | A stronger, more emphasized variant of the fixed tertiary branding color. |
| `app:compatShadowEnabled` | boolean |  | bottomnavigation | Whether or not to add a shadow with a divider that is compatible across pre-21 legacy backgrounds. [已废弃] The attribute has no effect, as the library no longer supports pre-Lollipop. |
| `app:containedAnimationEnabled` | boolean |  | search | Whether to enable the expand / collapse animation for contained style when tapping SearchBar to reveal SearchView. Default is false. |
| `app:containerColor` | color |  | loadingindicator |  |
| `app:containerHeight` | dimension |  | loadingindicator |  |
| `app:containerIconPadding` | dimension |  | button | Container icon padding. |
| `app:containerIconSize` | dimension |  | button | Container icon size. |
| `app:containerInsetBottom` | dimension |  | button | Container bottom inset. |
| `app:containerInsetLeft` | dimension |  | button | Container left inset. Aligned with the InsetDrawable API. |
| `app:containerInsetRight` | dimension |  | button | Container right inset. Aligned with the InsetDrawable API. |
| `app:containerInsetTop` | dimension |  | button | Container top inset. |
| `app:containerPaddingBottom` | dimension |  | button | Container bottom padding. |
| `app:containerPaddingEnd` | dimension |  | button | Container end padding. |
| `app:containerPaddingStart` | dimension |  | button | Container sizes. These container sizes are only meant to be used in component-level styles and resources as a means of indirection. They enable remapping to different values for different size variants. Container start padding. |
| `app:containerPaddingTop` | dimension |  | button | Container top padding. |
| `app:containerShapeChecked` | reference |  | button | Container shape appearance in checked state. |
| `app:containerShapeDefault` | reference |  | button | Container shape appearance in default state. |
| `app:containerShapePressed` | reference |  | button | Container shape appearance in pressed state. |
| `app:containerStrokeWidth` | dimension |  | button | Container stroke width. |
| `app:containerWidth` | dimension |  | loadingindicator |  |
| `app:contentMarginTop` | dimension |  | navigationrail | The top margin of the content of the navigation rail. |
| `app:contentPadding` |  |  | imageview | Attributes for padding the image, since android:padding is applied to the background for ShapeableImageView |
| `app:contentPaddingBottom` |  |  | imageview |  |
| `app:contentPaddingEnd` | dimension |  | imageview |  |
| `app:contentPaddingLeft` |  |  | imageview |  |
| `app:contentPaddingRight` |  |  | imageview |  |
| `app:contentPaddingStart` | dimension |  | imageview |  |
| `app:contentPaddingTop` |  |  | imageview |  |
| `app:contentScrim` | color |  | appbar | The drawable to use as a scrim on top of the CollapsingToolbarLayouts content when it has been scrolled sufficiently off screen. |
| `app:continuousModeTickCount` | integer |  | slider | The number of purely visual ticks to display in continuous mode. |
| `app:coplanarSiblingViewId` | reference |  | sidesheet | Id of the coplanar sibling. |
| `app:cornerFamily` | enum | rounded / cut | shape | Corner family to be used in the ShapeAppearance. All corners default to this value |
| `app:cornerFamilyBottomLeft` | enum | rounded / cut | shape | Bottom left corner family to be used in the ShapeAppearance. |
| `app:cornerFamilyBottomRight` | enum | rounded / cut | shape | Bottom right corner family to be used in the ShapeAppearance. |
| `app:cornerFamilyTopLeft` | enum | rounded / cut | shape | Top left corner family to be used in the ShapeAppearance. |
| `app:cornerFamilyTopRight` | enum | rounded / cut | shape | Top right corner family to be used in the ShapeAppearance. |
| `app:cornerRadius` | dimension |  | button | Specifies the radius for the corners of the button. Default is 0, for non-rounded corners. |
| `app:cornerSize` | dimension\|fraction |  | shape | Corner size to be used in the ShapeAppearance. All corners default to this value |
| `app:cornerSizeBottomLeft` | dimension\|fraction |  | shape | Bottom left corner size to be used in the ShapeAppearance. |
| `app:cornerSizeBottomRight` | dimension\|fraction |  | shape | Bottom right corner size to be used in the ShapeAppearance. |
| `app:cornerSizeTopLeft` | dimension\|fraction |  | shape | Top left corner size to be used in the ShapeAppearance. |
| `app:cornerSizeTopRight` | dimension\|fraction |  | shape | Top right corner size to be used in the ShapeAppearance. |
| `app:counterEnabled` | boolean |  | textfield | Whether the layout is laid out as if the character counter will be displayed. |
| `app:counterMaxLength` | integer |  | textfield | The max length to display in the character counter. |
| `app:counterOverflowTextAppearance` | reference |  | textfield | TextAppearance of the character counter when the text is longer than the max. |
| `app:counterOverflowTextColor` | reference |  | textfield | Text color of the character counter when the text is longer than the max. If set, this takes precedence over counterOverflowTextAppearance. |
| `app:counterTextAppearance` | reference |  | textfield | TextAppearance of the character counter. |
| `app:counterTextColor` | reference |  | textfield | Text color of the character counter. If set, this takes precedence over counterTextAppearance. |
| `app:cursorColor` | color |  | textfield | Color for the cursor. If set, this takes precedence over ?attr/colorControlActivated set for the edit text. Note: Only has effect on API levels 28+. |
| `app:cursorErrorColor` | color |  | textfield | Error color for the cursor. If null, the cursor color won't change on error. Note: Only has effect on API levels 28+. |


### D


| 属性 | 类型 | 可选值 | 所属模块 | 说明 |
|------|------|--------|----------|------|
| `app:damping` | float |  | motion | Float used as the damping ratio of a spring animation. The value must be greater than or equal to 0 and is typically between 0 and 1, inclusive. |
| `app:dayInvalidStyle` | reference |  | datepicker |  |
| `app:daySelectedStyle` | reference |  | datepicker |  |
| `app:dayStyle` | reference |  | datepicker |  |
| `app:dayTodayStyle` | reference |  | datepicker |  |
| `app:defaultMarginsEnabled` | boolean |  | search | Whether the default margins should be applied to the SearchBar. Default is true. |
| `app:defaultScrollFlagsEnabled` | boolean |  | search | Whether the default AppBarLayout scroll flags should be applied to the SearchBar. Default is true. |
| `app:dividerColor` | color\|reference |  | divider | Color of the divider. |
| `app:dividerInsetEnd` | dimension |  | navigation | The distance between the end of the navigation view container and a menu divider. |
| `app:dividerInsetStart` | dimension |  | navigation | The distance between the start of the navigation view container and a menu divider. |
| `app:dividerThickness` | dimension |  | divider | Thickness of the divider. |
| `app:dividerVisible` | boolean |  | search | Whether the divider between the toolbar and content is visible. Default is true. |
| `app:dockedToolbarStyle` | reference |  | dockedtoolbar | Style to use for DockedToolbars in this theme. |
| `app:dockedToolbarVibrantStyle` | reference |  | dockedtoolbar |  |
| `app:drawerLayoutCornerSize` | dimension |  | navigation | Corner size for the exposed corners (those not attached to the side of the screen) when the navigation view is placed inside a drawer layout. |
| `app:dropDownBackgroundTint` | color |  | textfield | The container color of the dropdown menu. |
| `app:dynamicColorThemeOverlay` | reference |  | color | The default dynamic color theme overlay to use when applying dynamic colors. |


### E


| 属性 | 类型 | 可选值 | 所属模块 | 说明 |
|------|------|--------|----------|------|
| `app:elevation` |  |  | button | Elevation for the MaterialButton. |
| `app:elevationOverlayAccentColor` | color |  | elevation | The color of the elevation overlay accent layer, which will be placed on top of the composited background and overlay color. |
| `app:elevationOverlayColor` | color |  | elevation | The color of the elevation overlay layer, which will be used with an alpha percentage based on elevation. |
| `app:elevationOverlayEnabled` | boolean |  | elevation | Flag that determines whether elevation overlays (translucent overlay based on elevation to provide contrast) are enabled. Default is false in light themes and true in dark themes. |
| `app:enableEdgeToEdge` | boolean |  | bottomsheet | Determines if the BottomSheetDialog should be shown in edge to edge mode. |
| `app:endIconCheckable` | boolean |  | textfield | Whether the end icon is checkable. |
| `app:endIconContentDescription` | string |  | textfield | Text to set as the content description for the end icon. |
| `app:endIconDrawable` | reference |  | textfield | Drawable to use for the end icon. |
| `app:endIconMinSize` | dimension |  | textfield | The minimum size of the end icon |
| `app:endIconMode` | enum | custom / none / password_toggle / clear_text / dropdown_menu | textfield | The end icon mode of the TextInputLayout. It will display one of the end icons detailed below, or no end icon. |
| `app:endIconScaleType` | enum | fitXY / fitStart / fitCenter / fitEnd / center / centerCrop / centerInside | textfield | The scale type of the end icon. |
| `app:endIconTint` | color |  | textfield | Tint color to use for the end icon. |
| `app:endIconTintMode` | enum | src_over / src_in / src_atop / multiply / screen | textfield | Blending mode used to apply the background tint. |
| `app:endInsetScrimEnabled` | boolean |  | navigation | Whether or not the navigation view should draw a scrim behind the end window inset when drawing edge to edge. |
| `app:endSiblingViewId` | reference |  | search | The ID of the view to the end of the SearchBar. This view will be animated out of view when SearchBar expands and animated back in when it collapses. Only used if the containedAnimationEnabled attribute of the SearchView is set to true. |
| `app:enforceMaterialTheme` | boolean |  | internal | Internal flag used to denote that a style uses new attributes defined by Theme.MaterialComponents, and that the component should check via ThemeEnforcement that the client's app theme inherits from Theme.MaterialComponents. Not all usages of new attributes are problematic in the context of a legacy app theme. You should only use this flag if a particular usage is known to cause a visual glitch or crash. For example, tinting a vector drawable with a non-existent theme attribute is known to crash on pre-21 devices. |
| `app:enforceTextAppearance` | boolean |  | internal | Internal flag used to denote that a style requires that the textAppearance attribute is specified and evaluates to a valid text appearance. |
| `app:ensureMinTouchTargetSize` | boolean |  | chip | Whether to extend the bounds of chip to meet chipMinTouchTargetSize. |
| `app:errorAccessibilityLabel` | string |  | checkbox | The error accessibility label that is announced by screen readers when the checkbox is in the error state. |
| `app:errorAccessibilityLiveRegion` | integer |  | textfield | AccessibilityLiveRegion of any error message displayed. |
| `app:errorContentDescription` | string |  | textfield | Text to set as the content description for the error view. Should be set when the error message has special characters that a screen reader is not able to announce properly. |
| `app:errorEnabled` | boolean |  | textfield | Whether the layout is laid out as if an error will be displayed. |
| `app:errorIconDrawable` | reference |  | textfield | End icon to be shown when an error is displayed. |
| `app:errorIconTint` | reference |  | textfield | Tint color to use for the error icon. |
| `app:errorIconTintMode` | enum | src_over / src_in / src_atop / multiply / screen | textfield | Blending mode used to apply the error icon tint. |
| `app:errorShown` | boolean |  | checkbox | Whether the checkbox should be in the error state. If true, it'll be tinted with the error color. |
| `app:errorTextAppearance` | reference |  | textfield | TextAppearance of any error message displayed. |
| `app:errorTextColor` | color |  | textfield | Text color for any error message displayed. If set, this takes precedence over errorTextAppearance. |
| `app:expanded` | boolean |  | appbar | The initial expanded state for the AppBarLayout. This only takes effect when this view is a direct child of a CoordinatorLayout. |
| `app:expandedActiveIndicatorPaddingBottom` | dimension |  | navigation | The bottom padding of an items' active indicator when it is expanded to wrap the item content. |
| `app:expandedActiveIndicatorPaddingEnd` | dimension |  | navigation | The end padding of an items' active indicator when it is expanded to wrap the item content. |
| `app:expandedActiveIndicatorPaddingStart` | dimension |  | navigation | The start padding of an items' active indicator when it is expanded to wrap the item content. |
| `app:expandedActiveIndicatorPaddingTop` | dimension |  | navigation | The top padding of an items' active indicator when it is expanded to wrap the item content. |
| `app:expandedHeight` | dimension |  | navigation | The desired height of the navigation items' active indicator when it is expanded to wrap the item content. |
| `app:expandedHintEnabled` | boolean |  | textfield | Whether the hint should occupy the input area when the text field is unpopulated and not focused. |
| `app:expandedItemMinHeight` | dimension |  | navigationrail | The minimum height of each menu item when the navigation rail is expanded. If set, this value overrides itemMinHeight when the navigation rail is expanded. |
| `app:expandedMarginHorizontal` | dimension |  | navigation | The start and end margin used by the navigation items' active indicator when it is expanded to wrap the item content. |
| `app:expandedMaxWidth` | dimension |  | navigationrail | The max width of the navigation rail when it is expanded. |
| `app:expandedMinWidth` | dimension |  | navigationrail | The min width of the navigation rail when it is expanded. |
| `app:expandedSubtitleTextAppearance` | reference |  | appbar | The text appearance of the CollapsingToolbarLayout's subtitle when it is fully 'expanded' |
| `app:expandedSubtitleTextColor` | color\|reference |  | appbar | The text color of the CollapsingToolbarLayout's subtitle when it is fully 'expanded' |
| `app:expandedTitleGravity` | flag | top / bottom / left / right / center_vertical / fill_vertical / center_horizontal / center / start / end | appbar | Specifies how the title should be positioned when expanded. |
| `app:expandedTitleMargin` | dimension |  | appbar | Specifies extra space on the start, top, end and bottom sides of the the expanded title text. Margin values should be positive. |
| `app:expandedTitleMarginBottom` | dimension |  | appbar | Specifies extra space on the bottom side of the the expanded title text. Margin values should be positive. |
| `app:expandedTitleMarginEnd` | dimension |  | appbar | Specifies extra space on the end side of the the expanded title text. Margin values should be positive. |
| `app:expandedTitleMarginStart` | dimension |  | appbar | Specifies extra space on the start side of the the expanded title text. Margin values should be positive. |
| `app:expandedTitleMarginTop` | dimension |  | appbar | Specifies extra space on the top side of the the expanded title text. Margin values should be positive. |
| `app:expandedTitleSpacing` | dimension |  | appbar | Specifies space between the title and subtitle. |
| `app:expandedTitleTextAppearance` | reference |  | appbar | The text appearance of the CollapsingToolbarLayout's title when it is fully 'expanded' |
| `app:expandedTitleTextColor` | color\|reference |  | appbar | The text color of the CollapsingToolbarLayout's title when it is fully 'expanded' |
| `app:expandedWidth` | dimension | match_parent / wrap_content | navigation | The desired width of the navigation items' active indicator when it is expanded to wrap the item content. |
| `app:extendMotionSpec` | reference |  | floatingactionbutton | Motion spec for extend animation. This should be a MotionSpec resource. |
| `app:extendStrategy` | enum | auto / wrap_content / match_parent | floatingactionbutton | Which extend strategy to use to extend the FAB. |
| `app:extendedFloatingActionButtonLargeStyle` | reference |  | floatingactionbutton | Styles to use for Large ExtendedFloatingActionButtons in this theme. |
| `app:extendedFloatingActionButtonMediumStyle` | reference |  | floatingactionbutton | Styles to use for Medium ExtendedFloatingActionButtons in this theme. |
| `app:extendedFloatingActionButtonPrimaryStyle` | reference |  | floatingactionbutton | Style to use for Primary ExtendedFloatingActionButtons in this theme. |
| `app:extendedFloatingActionButtonSecondaryStyle` | reference |  | floatingactionbutton | Style to use for Secondary ExtendedFloatingActionButtons in this theme. |
| `app:extendedFloatingActionButtonSmallStyle` | reference |  | floatingactionbutton | Styles to use for Small ExtendedFloatingActionButtons in this theme. |
| `app:extendedFloatingActionButtonStyle` | reference |  | floatingactionbutton | Style to use for ExtendedFloatingActionButtons in this theme. |
| `app:extendedFloatingActionButtonSurfaceStyle` | reference |  | floatingactionbutton | Style to use for Surface ExtendedFloatingActionButtons in this theme. |
| `app:extendedFloatingActionButtonTertiaryStyle` | reference |  | floatingactionbutton | Style to use for Tertiary ExtendedFloatingActionButtons in this theme. |
| `app:extraMultilineHeightEnabled` | boolean |  | appbar | Whether extra height should be added when the title text spans across multiple lines. Experimental Feature. |


### F


| 属性 | 类型 | 可选值 | 所属模块 | 说明 |
|------|------|--------|----------|------|
| `app:fabAlignmentMode` | enum | center / end | bottomappbar | The alignment of the fab relative to the BottomAppBar. |
| `app:fabAlignmentModeEndMargin` | dimension |  | bottomappbar | The end margin of the fab when the fab is end-aligned. |
| `app:fabAnchorMode` | enum | embed / cradle | bottomappbar | The anchor mode of the fab relative to the BottomAppBar. |
| `app:fabAnimationMode` | enum | scale / slide | bottomappbar | The animation mode that should be used when the fab animates between alignment modes. |
| `app:fabCradleMargin` | dimension |  | bottomappbar | The margin between the semi-circular cradle for the fab and the fab. |
| `app:fabCradleRoundedCornerRadius` | dimension |  | bottomappbar | The radius of the rounded corners on each side of the cradle. |
| `app:fabCradleVerticalOffset` | dimension |  | bottomappbar | The vertical offset between the fab from the cradle. |
| `app:fabCustomSize` | dimension |  | floatingactionbutton | Custom size for the FAB. If this is set, fabSize will be ignored. |
| `app:fabSize` | enum | auto / normal / mini | floatingactionbutton | Size for the FAB. If fabCustomSize is set, this will be ignored. Deprecated in M3. |
| `app:floatingActionButtonLargePrimaryStyle` | reference |  | floatingactionbutton | Style to use for Large Primary color FloatingActionButtons in this theme. |
| `app:floatingActionButtonLargeSecondaryStyle` | reference |  | floatingactionbutton | Style to use for Large Secondary color FloatingActionButtons in this theme. |
| `app:floatingActionButtonLargeStyle` | reference |  | floatingactionbutton | Style to use for Large FloatingActionButtons in this theme. |
| `app:floatingActionButtonLargeSurfaceStyle` | reference |  | floatingactionbutton | Style to use for Large Surface color FloatingActionButtons in this theme. |
| `app:floatingActionButtonLargeTertiaryStyle` | reference |  | floatingactionbutton | Style to use for Large Tertiary color FloatingActionButtons in this theme. |
| `app:floatingActionButtonMediumStyle` | reference |  | floatingactionbutton | Style to use for default FloatingActionButtons in this theme. |
| `app:floatingActionButtonPrimaryStyle` | reference |  | floatingactionbutton | Style to use for Primary FloatingActionButtons in this theme. |
| `app:floatingActionButtonSecondaryStyle` | reference |  | floatingactionbutton | Style to use for Secondary FloatingActionButtons in this theme. |
| `app:floatingActionButtonSmallPrimaryStyle` | reference |  | floatingactionbutton | Style to use for Small Primary color FloatingActionButtons in this theme. |
| `app:floatingActionButtonSmallSecondaryStyle` | reference |  | floatingactionbutton | Style to use for Small Secondary color FloatingActionButtons in this theme. |
| `app:floatingActionButtonSmallStyle` | reference |  | floatingactionbutton | Style to use for Small FloatingActionButtons in this theme. |
| `app:floatingActionButtonSmallSurfaceStyle` | reference |  | floatingactionbutton | Style to use for Small Surface color FloatingActionButtons in this theme. |
| `app:floatingActionButtonSmallTertiaryStyle` | reference |  | floatingactionbutton | Style to use for Small Tertiary color FloatingActionButtons in this theme. |
| `app:floatingActionButtonStyle` | reference |  | floatingactionbutton | Style to use for FloatingActionButtons in this theme. |
| `app:floatingActionButtonSurfaceStyle` | reference |  | floatingactionbutton | Style to use for Surface FloatingActionButtons in this theme. |
| `app:floatingActionButtonTertiaryStyle` | reference |  | floatingactionbutton | Style to use for Tertiary FloatingActionButtons in this theme. |
| `app:floatingToolbarStyle` | reference |  | floatingtoolbar | Style to use for standard FloatingToolbars in this theme. |
| `app:floatingToolbarVibrantStyle` | reference |  | floatingtoolbar | Style to use for vibrant FloatingToolbars in this theme. |
| `app:focusRingsEnabled` | boolean |  | focus | Whether focus rings are enabled. |
| `app:focusRingsInnerStrokeColor` | color |  | focus | The color of the inner focus ring. |
| `app:focusRingsInnerStrokeInset` | dimension |  | focus | The additional inset of the inner focus ring. This inset value will stack on top of focusRingsInset. |
| `app:focusRingsInnerStrokeWidth` | dimension |  | focus | The stroke width of the inner focus ring. |
| `app:focusRingsInset` | dimension |  | focus | The overall inset of the focus ring, applied to both the outer and inner strokes. |
| `app:focusRingsOuterStrokeColor` | color |  | focus | The color of the outer focus ring. |
| `app:focusRingsOuterStrokeWidth` | dimension |  | focus | The stroke width of the outer focus ring. |
| `app:focusRingsRadius` | dimension |  | focus | The radius of the focus ring. |
| `app:focusRingsShapeAppearance` | reference |  | focus | The shape appearance of the focus ring. |
| `app:focusRingsStateSet` | reference |  | focus | The state set used to determine whether to show the focus ring. |
| `app:fontVariationSettings` | string |  | chip | Font variation settings. app namespace takes precedence over android. |
| `app:forceApplySystemWindowInsetTop` | boolean |  | appbar | Whether the system window inset top should be applied regardless of what the layout_height is set to. Experimental Feature. |
| `app:forceDefaultNavigationOnClickListener` | boolean |  | search | Whether the default navigation icon click listener should be enforced. This could be useful when setting up the SearchBar as an Activity's ActionBar, which implicitly sets a navigation icon click listener. Default is false. |
| `app:foregroundInsidePadding` | boolean |  | internal | Do not expose publicly, used by ForegroundLinearLayout but never set by any style. |


### G


| 属性 | 类型 | 可选值 | 所属模块 | 说明 |
|------|------|--------|----------|------|
| `app:gestureInsetBottomIgnored` | boolean |  | bottomsheet | Sets whether this bottom sheet should adjust it's position based on the system gesture area on Android Q and above. Value is false (insets respected) by default. |


### H


| 属性 | 类型 | 可选值 | 所属模块 | 说明 |
|------|------|--------|----------|------|
| `app:haloColor` | color |  | slider | The color of the slider's halo. |
| `app:haloRadius` | dimension |  | slider | The radius of the halo. |
| `app:headerLayout` | reference |  | navigation | Layout resource to inflate as the header |
| `app:headerMarginBottom` | dimension |  | navigationrail | The bottom margin of the header |
| `app:helperText` | string |  | textfield | The text to display as helper text underneath the text input area. |
| `app:helperTextEnabled` | boolean |  | textfield | Whether the layout's helper text functionality is enabled. |
| `app:helperTextTextAppearance` | reference |  | textfield | TextAppearance of the helper text displayed underneath the text input area. |
| `app:helperTextTextColor` | color |  | textfield | Text color of the helper text displayed underneath the text input area. If set, this takes precedence over helperTextTextAppearance. |
| `app:hideAnimationBehavior` | enum | none / outward / inward / escape | progressindicator | The animation behavior to hide the indicator and track. |
| `app:hideMotionSpec` | reference |  | chip | Motion spec for hide animation. This should be a MotionSpec resource. |
| `app:hideNavigationIcon` | boolean |  | search | Attribute to use for hiding the navigation icon in search bar and search view. |
| `app:hideOnScroll` | boolean |  | bottomappbar | Whether the BottomAppBar should hide when a NestedScrollView is scrolled. |
| `app:hintAnimationEnabled` | boolean |  | textfield | Whether to animate hint state changes. |
| `app:hintEnabled` | boolean |  | textfield | Whether the layout's floating label functionality is enabled. |
| `app:hintMaxLines` | integer |  | textfield | Max number of lines that can be displayed in the resting and floating hint. |
| `app:hintTextAppearance` | reference |  | textfield | TextAppearance of the hint in the collapsed floating label. |
| `app:hintTextColor` | color |  | textfield | Text color of the hint in the collapsed floating label. If set, this takes precedence over hintTextAppearance. |
| `app:horizontalItemSpacing` | dimension |  | internal | Horizontal spacing between two items being laid out. |
| `app:horizontalItemTextAppearanceActive` | reference |  | navigation | The text appearance to apply to the active navigation item label when the item is in the horizontal layout (ie. the start icon gravity configuration). You should not set android:textColor in horizontalItemTextAppearanceActive. Instead, set itemTextColor to a ColorStateList to make the text color stateful. This attr takes precedence over itemTextAppearanceActive for horizontal items. |
| `app:horizontalItemTextAppearanceInactive` | reference |  | navigation | The text appearance to apply to the inactive navigation item label when the item is in the horizontal layout (ie. the start icon gravity configuration). Setting android:textColor in horizontalItemTextAppearanceInactive will take precedence over android:textColor in horizontalItemTextAppearanceActive. Instead, set itemTextColor with a ColorStateList to make the text color stateful. This attr takes precedence over itemTextAppearanceInactive for horizontal items. |
| `app:horizontalOffset` | dimension |  | badge | Offsets the badge horizontally towards the center of its anchor when the badge doesn't have text (is a "dot"). Defaults to 0. |
| `app:horizontalOffsetWithText` | dimension |  | badge | Offsets the badge horizontally towards the center of its anchor when the badge has text. If this is not defined, it will default to horizontalOffset's value. |
| `app:hoveredFocusedTranslationZ` | dimension |  | floatingactionbutton | TranslationZ value for the FAB when hovered, focused, or hovered and focused. |


### I


| 属性 | 类型 | 可选值 | 所属模块 | 说明 |
|------|------|--------|----------|------|
| `app:icon` | reference |  | button | Icon drawable to display at the start of this view. |
| `app:iconEndPadding` | dimension |  | chip | Icon is here. Padding at the end of the icon, before the text. If icon exists. |
| `app:iconGravity` | flag | start / textStart / end / textEnd / top / textTop | button | Specifies how the icon should be positioned on the X axis. |
| `app:iconLabelHorizontalSpacing` | dimension |  | navigation | The horizontal spacing between the icon and label which will show when the item is in its horizontal configuration (ie. the start icon gravity configuration). |
| `app:iconPadding` | dimension |  | button | Padding between icon and button text. |
| `app:iconSize` | dimension |  | button | Specifies the width and height to use for the icon drawables. |
| `app:iconStartPadding` | dimension |  | chip | Padding at the start of the icon, after the start of the chip. If icon exists. |
| `app:iconTint` | color |  | button | Tint for icon drawable to display. |
| `app:iconTintMode` |  |  | button | Tint mode for icon drawable to display. |
| `app:indeterminateAnimationType` | enum | contiguous / disjoint | progressindicator | The animation style of the indeterminate mode. |
| `app:indeterminateAnimationTypeCircular` | enum | advance / retreat | progressindicator | The animation style of the indeterminate mode. |
| `app:indeterminateAnimatorDurationScale` | float |  | progressindicator | Defines the scale of the animation in indeterminate mode. If not specified, the value is 1.0. If specified < 1.0, the animation is faster. Otherwise, the animation is slower. Doesn't take affect in determinate mode. This doesn't affect the wave speed of the wavy track. This is independent from the animator scale in the System settings. |
| `app:indeterminateTrackVisible` | boolean |  | progressindicator | Whether to show the track in the indeterminate mode. |
| `app:indicatorColor` | color\|reference |  | progressindicator | The indicator color (or colors in an array). By default, it uses theme primary color. |
| `app:indicatorDirectionCircular` | enum | clockwise / counterclockwise | progressindicator | The direction in which the circular indicator progresses, in the determinate mode, and is animated, in the indeterminate mode. |
| `app:indicatorDirectionLinear` | enum | leftToRight / rightToLeft / startToEnd / endToStart | progressindicator | The direction in which the linear indicator progresses, in the determinate mode, and is animated, in the indeterminate mode. |
| `app:indicatorInset` | dimension |  | progressindicator | The extra space from the outer edge of the indicator to the edge of the canvas. |
| `app:indicatorSize` | dimension |  | progressindicator | Defines the size (outer diameter) of the circular progress indicator. |
| `app:indicatorTrackGapSize` | dimension |  | progressindicator | The size of the gap between the progress indicator and track. |
| `app:innerCornerSize` | dimension\|fraction\|reference |  | button | The corner size of inner corners, which are adjacent to neighbor buttons. Can be a dp value as the absolute corner size; a fraction value as the relative corner size; or a reference to a state list corner size. |
| `app:insetForeground` | color\|reference |  | internal |  |
| `app:isMaterial3DynamicColorApplied` | boolean |  | color | Internal flag used to denote that dynamic colors have been applied to Theme.Material3 theme. |
| `app:isMaterial3Theme` | boolean |  | color | Internal flag used to denote that a theme is a Theme.Material3 theme. |
| `app:isMaterialTheme` | boolean |  | color | Internal flag used to denote that a theme is a Theme.MaterialComponents theme or a Theme.MaterialComponents.Bridge theme. |
| `app:itemActiveIndicatorStyle` | reference |  | navigation | The style used for each navigation item's active indicator |
| `app:itemBackground` | reference |  | navigation | The background for the navigation items. Attribute type definition is in navigation package. |
| `app:itemFillColor` | color |  | datepicker |  |
| `app:itemGravity` | enum | top_center / center / start_center | navigation | The gravity of the item within the Navigation Bar |
| `app:itemHorizontalPadding` | dimension |  | navigation | Horizontal padding (left and right) of navigation items, around the icon & text |
| `app:itemHorizontalTranslationEnabled` | boolean |  | bottomnavigation | Whether the items translate horizontally when in "selected" label visibility mode. |
| `app:itemIconGravity` | enum | top / start | navigation | The item's icon gravity which determines the layout configuration of the navigation item. |
| `app:itemIconPadding` | dimension |  | navigation | Padding between the icon and the text for navigation items that display an icon |
| `app:itemIconSize` | dimension |  | navigation | The size to provide for the navigation item icons. |
| `app:itemIconTint` | color |  | navigation | The tint to apply to the navigation item icons. Attribute type definition is in navigation package. |
| `app:itemMaxLines` | integer |  | navigation | Makes the TextView of the item text be at most this many lines tall. |
| `app:itemMinHeight` | dimension |  | navigationrail | The minimum height of each menu item when the navigation rail. If not set, the min height will be the same as the width of the rail. |
| `app:itemPaddingBottom` | dimension |  | navigation | The distance from the bottom of the label to the bottom of the navigation bar item. |
| `app:itemPaddingTop` | dimension |  | navigation | The distance from the top of the icon/active indicator to the top of the navigation bar item. |
| `app:itemRippleColor` | color |  | navigation | The ColorStateList to use for a ripple background. This only exists because creating ripples in drawable xml based on theme colors is not supported pre-23. This will be ignored if itemBackground is set. |
| `app:itemShapeAppearance` | reference |  | navigation | Shape appearance style reference for the shaped item background. To use the shaped item background, either itemShapeAppearance or itemShapeAppearanceOverlay must be set and itemBackground must be null so that it can be set programmatically. |
| `app:itemShapeAppearanceOverlay` | reference |  | navigation | Shape appearance overlay style reference for item background. To be used to augment attributes declared in itemShapeAppearance. To use the shaped item background, either itemShapeAppearance or itemShapeAppearanceOverlay must be set and itemBackground must be null so that it can be set programmatically. |
| `app:itemShapeFillColor` | color |  | navigation | Fill color for the item background shape. Used if itemBackground isn't set and there is an itemShapeAppearance or itemShapeAppearanceOverlay. |
| `app:itemShapeInsetBottom` | dimension |  | navigation | Inset bottom margin for the item background shape. Used if itemBackground isn't set and there is an itemShapeAppearance or itemShapeAppearanceOverlay. |
| `app:itemShapeInsetEnd` | dimension |  | navigation | Inset end margin for the item background shape. Used if itemBackground isn't set and there and there is an itemShapeAppearance or itemShapeAppearanceOverlay. |
| `app:itemShapeInsetStart` | dimension |  | navigation | Inset start margin for the item background shape. Used if itemBackground isn't set and there is an itemShapeAppearance or itemShapeAppearanceOverlay. |
| `app:itemShapeInsetTop` | dimension |  | navigation | Inset top margin for the item background shape. Used if itemBackground isn't set and there is an itemShapeAppearance or itemShapeAppearanceOverlay. |
| `app:itemSpacing` | dimension |  | navigationrail | The spacing between the navigation rail items. |
| `app:itemStrokeColor` | color |  | datepicker |  |
| `app:itemStrokeWidth` | dimension |  | datepicker |  |
| `app:itemTextAppearance` | reference |  | navigation |  |
| `app:itemTextAppearanceActive` | reference |  | navigation | The text appearance to apply to the active navigation item label. You should not set android:textColor in itemTextAppearanceActive. Instead, set itemTextColor to a ColorStateList to make the text color stateful. |
| `app:itemTextAppearanceActiveBoldEnabled` | boolean |  | navigation | Whether the active navigation item is bold. Attribute type definition is in navigation package. |
| `app:itemTextAppearanceInactive` | reference |  | navigation | The text appearance to apply to the inactive navigation item labels. Setting android:textColor in itemTextAppearanceInactive will take precedence over android:textColor in itemTextAppearanceActive. Instead, set itemTextColor with a ColorStateList to make the text color stateful. |
| `app:itemTextColor` | color |  | navigation | The color to apply to the navigation items' text. Setting itemTextColor will take precedence over android:textColor in itemTextAppearanceInactive or itemTextAppearanceActive. Attribute type definition is in navigation package. |
| `app:itemVerticalPadding` | dimension |  | navigation | Vertical padding (top and bottom) of navigation items. |


### K


| 属性 | 类型 | 可选值 | 所属模块 | 说明 |
|------|------|--------|----------|------|
| `app:keyboardIcon` | reference |  | timepicker |  |


### L


| 属性 | 类型 | 可选值 | 所属模块 | 说明 |
|------|------|--------|----------|------|
| `app:labelBehavior` | enum | floating / withinBounds / gone / visible | slider | Determines if Slider should increase its default height to include space for the label. |
| `app:labelFontScalingEnabled` | boolean |  | navigation | Whether or not to scale the label with the font size. |
| `app:labelMaxLines` | integer |  | navigation | The maximum number of lines the label can be. |
| `app:labelStyle` | reference |  | slider | The style used for the label TooltipDrawable. |
| `app:labelTextAppearance` | reference |  | button | Container label text appearance. |
| `app:labelVisibilityMode` | enum | auto / selected / labeled / unlabeled | navigation | Whether navigation items display with a label, without a label, or with a label during selected state. Can also be "auto", which uses the item count to determine whether to show or hide the label. |
| `app:largeFontVerticalOffsetAdjustment` | dimension |  | badge | How much to move the verticalOffsetWithText away from the center by when the badge has text and the font is large. When the font is large, we may want to shift the badge away from the center for more readability. This attribute determines how much to shift the normal vertical offset by. |
| `app:lastItemDecorated` | boolean |  | divider | Whether the MaterialDividerItemDecoration class should draw a divider after the last item of the recycler view. True by default. |
| `app:layout_collapseMode` | enum | none / pin / parallax | appbar |  |
| `app:layout_collapseParallaxMultiplier` | float |  | appbar | The multiplier used when layout_collapseMode is set to 'parallax'. The value should be between 0.0 and 1.0. |
| `app:layout_overflowIcon` |  |  | button | The icon of the overflow button of a button group. |
| `app:layout_overflowText` |  |  | button | The text of the overflow button of a button group. |
| `app:layout_scrollEffect` | enum | none / compress | appbar |  |
| `app:layout_scrollFlags` | flag | noScroll / scroll / exitUntilCollapsed / enterAlways / enterAlwaysCollapsed / snap / snapMargins | appbar |  |
| `app:layout_scrollInterpolator` | reference |  | appbar | An interpolator to use when scrolling this View. Only takes effect when View is scrollable. |
| `app:liftOnScroll` | boolean |  | appbar | Whether the AppBarLayout should lift on scroll. If set to true, the AppBarLayout will animate to the lifted, or elevated, state when content is scrolled beneath it. Requires `app:layout_behavior="@string/appbar_scrolling_view_behavior` to be set on the scrolling sibling (e.g., `NestedScrollView`, `RecyclerView`, etc.). Default is false. |
| `app:liftOnScrollColor` | color |  | appbar | The color of the app bar when lifted, if lift on scroll is enabled. If null, the color is determined by the elevation overlay. |
| `app:liftOnScrollTargetViewId` | reference |  | appbar | The id of the view that the AppBarLayout should use to determine whether it should be lifted (i.e., only if `liftOnScroll` is set to true). If this id is not set, the AppBarLayout will use the target view provided by nested scrolling to determine whether it should be lifted. |
| `app:lineHeight` | dimension |  | textview |  |
| `app:lineSpacing` | dimension |  | internal | Vertical Spacing between two lines of items being laid out. |
| `app:linearProgressIndicatorStyle` | reference |  | progressindicator | Style to use for LinearProgressIndicator in this theme. |
| `app:listItemCardViewSegmentedStyle` | reference |  | listitem | Style to use for segmented ListItemCardView. |
| `app:listItemCardViewStyle` | reference |  | listitem | Style to use for ListItemCardView. |
| `app:listItemLayoutStyle` | reference |  | listitem | Style to use for ListItemLayouts. |
| `app:listItemRevealLayoutStyle` | reference |  | listitem | Style to use for the ListitemRevealLayout |
| `app:listItemShapeAppearanceChecked` | reference |  | listitem | Shape appearance of a checked item in the list. |
| `app:listItemShapeAppearanceFirst` | reference |  | listitem | Shape appearance of the first item in the list. |
| `app:listItemShapeAppearanceFocused` | reference |  | listitem | Shape appearance of a focused item in the list. |
| `app:listItemShapeAppearanceHovered` | reference |  | listitem | Shape appearance of a hovered item in the list. |
| `app:listItemShapeAppearanceLast` | reference |  | listitem | Shape appearance of the last item in the list. |
| `app:listItemShapeAppearanceMiddle` | reference |  | listitem | Shape appearance of middle item in the list. |
| `app:listItemShapeAppearancePressed` | reference |  | listitem | Shape appearance of a pressed item in the list. |
| `app:listItemShapeAppearanceSingle` | reference |  | listitem | Shape appearance of a single item in the list. |
| `app:loadingIndicatorStyle` | reference |  | loadingindicator |  |
| `app:logoAdjustViewBounds` | boolean |  | appbar | adjust view bounds for logo's imageView. |
| `app:logoScaleType` | enum | matrix / fitXY / fitStart / fitCenter / fitEnd / center / centerCrop / centerInside | appbar | scale type for logo's imageView. |


### M


| 属性 | 类型 | 可选值 | 所属模块 | 说明 |
|------|------|--------|----------|------|
| `app:marginBottomSystemWindowInsets` | boolean |  | floatingtoolbar | Whether or not to add additional bottom margin to handle the top inset. |
| `app:marginHorizontal` | dimension |  | navigation | The start and end margin used by the navigation items' active indicator. |
| `app:marginLeftSystemWindowInsets` | boolean |  | bottomsheet | Whether or not to add additional left margin to handle the left inset. |
| `app:marginRightSystemWindowInsets` | boolean |  | bottomsheet | Whether or not to add additional right margin to handle the top inset. |
| `app:marginTopSystemWindowInsets` | boolean |  | bottomsheet | Whether or not to add additional top margin to handle the top inset. |
| `app:materialAlertDialogBodyTextStyle` | reference |  | dialog |  |
| `app:materialAlertDialogButtonSpacerVisibility` | integer |  | dialog |  |
| `app:materialAlertDialogTheme` | reference |  | dialog |  |
| `app:materialAlertDialogTitleIconStyle` | reference |  | dialog |  |
| `app:materialAlertDialogTitlePanelStyle` | reference |  | dialog |  |
| `app:materialAlertDialogTitleTextStyle` | reference |  | dialog |  |
| `app:materialButtonElevatedStyle` | reference |  | button | Style to use for Material Elevated Buttons in this theme. |
| `app:materialButtonGroupOverflowButtonStyle` | reference |  | button | Style for the overflow button of a button group in this theme. |
| `app:materialButtonGroupPopupMenuStyle` | reference |  | button | Style for the overflow menu of a button group in this theme. |
| `app:materialButtonGroupStyle` | reference |  | button | Style to use for MaterialButtonGroups in this theme. |
| `app:materialButtonOutlinedStyle` | reference |  | button | Style to use for Material Outlined Buttons in this theme. |
| `app:materialButtonStyle` | reference |  | button | Style to use for MaterialButtons in this theme. |
| `app:materialButtonToggleGroupStyle` | reference |  | button | Style to use for MaterialButtonToggleGroups in this theme. |
| `app:materialButtonTonalStyle` | reference |  | button | Style to use for Material Tonal Buttons in this theme. |
| `app:materialCalendarDay` | reference |  | datepicker |  |
| `app:materialCalendarDayOfWeekLabel` | reference |  | datepicker | Grid Styles |
| `app:materialCalendarFullscreenTheme` | reference |  | datepicker |  |
| `app:materialCalendarHeaderCancelButton` | reference |  | datepicker |  |
| `app:materialCalendarHeaderConfirmButton` | reference |  | datepicker |  |
| `app:materialCalendarHeaderDivider` | reference |  | datepicker |  |
| `app:materialCalendarHeaderLayout` | reference |  | datepicker | Header Styles |
| `app:materialCalendarHeaderSelection` | reference |  | datepicker |  |
| `app:materialCalendarHeaderTitle` | reference |  | datepicker |  |
| `app:materialCalendarHeaderToggleButton` | reference |  | datepicker |  |
| `app:materialCalendarMonth` | reference |  | datepicker |  |
| `app:materialCalendarMonthNavigationButton` | reference |  | datepicker |  |
| `app:materialCalendarStyle` | reference |  | datepicker |  |
| `app:materialCalendarTheme` | reference |  | datepicker |  |
| `app:materialCalendarYearNavigationButton` | reference |  | datepicker | Navigation Styles |
| `app:materialCardViewElevatedStyle` | reference |  | card | Style to use for elevated MaterialCardView. |
| `app:materialCardViewFilledStyle` | reference |  | card | Style to use for filled MaterialCardView. |
| `app:materialCardViewOutlinedStyle` | reference |  | card | Style to use for outlined MaterialCardView. |
| `app:materialCardViewStyle` | reference |  | card | Style to use for MaterialCardView in this theme. This explicitly defines a new attribute and does not use cardViewStyle from the attribute in the v7 Support Library. We do this so that CardView and MaterialCardView can be used side-by-side in the same app. This attribute name may change in the future if that usage restriction changes. |
| `app:materialCircleRadius` | dimension |  | timepicker | Radius indicating how far away from the center of the group the children are positioned |
| `app:materialClockStyle` | reference |  | timepicker |  |
| `app:materialDisplayDividerStyle` | reference |  | timepicker |  |
| `app:materialDividerHeavyStyle` |  |  | divider | Style to use for the heavy variation of the MaterialDivider in the theme. |
| `app:materialDividerStyle` |  |  | divider | Style to use for MaterialDivider in the theme. |
| `app:materialIconButtonFilledStyle` | reference |  | button | Style to use for Filled Material Icon Only Buttons in this theme. |
| `app:materialIconButtonFilledTonalStyle` | reference |  | button | Style to use for Filled Tonal Material Icon Only Buttons in this theme. |
| `app:materialIconButtonOutlinedStyle` | reference |  | button | Style to use for Outlined Material Icon Only Buttons in this theme. |
| `app:materialIconButtonStyle` | reference |  | button | Style to use for Material Icon Only Buttons in this theme. |
| `app:materialSearchBarStyle` | reference |  | search | Style to use for SearchBars in this theme. |
| `app:materialSearchViewPrefixStyle` | reference |  | search | Style to use for SearchView prefixes in this theme. |
| `app:materialSearchViewStyle` | reference |  | search | Style to use for SearchViews in this theme. |
| `app:materialSearchViewToolbarHeight` | dimension |  | search | Attribute to use for setting the search toolbar height. |
| `app:materialSearchViewToolbarStyle` | reference |  | search | Style to use for SearchView Toolbar in this theme. |
| `app:materialSizeOverlay` | reference |  | button |  |
| `app:materialSplitButtonIconFilledStyle` | reference |  | button | Style to use for Filled Material Icon Only Split Buttons in this theme. |
| `app:materialSplitButtonIconFilledTonalStyle` | reference |  | button | Style to use for Filled Tonal Material Icon Only Split Buttons in this theme. |
| `app:materialSplitButtonLeadingFilledStyle` | reference |  | button | Style to use for leading Filled Button in Split Buttons in this theme. |
| `app:materialSplitButtonLeadingFilledTonalStyle` | reference |  | button | Style to use for leading Filled Tonal Button in Split Buttons in this theme. |
| `app:materialSplitButtonStyle` | reference |  | button | Style to use for MaterialSplitButtons in this theme. |
| `app:materialSwitchStyle` |  |  | materialswitch | Style to use for MaterialSwitch in the theme. |
| `app:materialTimePickerStyle` | reference |  | timepicker |  |
| `app:materialTimePickerTheme` | reference |  | timepicker |  |
| `app:materialTimePickerTitleStyle` | reference |  | timepicker |  |
| `app:materialToolbarActionBarItemBackground` | reference |  | appbar | The actionBarItemBackground drawable used by MaterialToolbars in M3+. |
| `app:materialToolbarSelectableItemBackground` | reference |  | appbar | The selectableItemBackground drawable used by MaterialToolbars in M3+. |
| `app:materialToolbarSelectableItemBackgroundBorderless` | reference |  | appbar | The selectableItemBackgroundBorderless drawable used by MaterialToolbars in M3+. |
| `app:maxActionInlineWidth` | dimension |  | snackbar |  |
| `app:maxCharacterCount` | integer |  | badge |  |
| `app:maxImageSize` | dimension |  | floatingactionbutton | Maximum icon image size. |
| `app:maxLines` | integer |  | appbar | The maximum number of lines to display the title in the expanded state. Experimental Feature. |
| `app:maxNumber` | integer |  | badge |  |
| `app:measureBottomPaddingFromLabelBaseline` | boolean |  | navigation | Measure the item's bottom padding from the baseline of the label, not the bottom of its view. |
| `app:menu` | reference |  | navigation | The menu resource to inflate and populate items from. Attribute type definition is in navigation package. |
| `app:menuAlignmentMode` | enum | auto / start | bottomappbar | The alignment of the BottomAppBar menu items. |
| `app:menuGravity` | enum | top / center / bottom | navigationrail | Specifies how the navigation rail destinations should be aligned as a group. |
| `app:minChildWidth` | dimension |  | listitem | Minimum width any children are measured as. |
| `app:minHideDelay` | integer |  | progressindicator | The minimum time, in milliseconds, that the requested hide action will wait to start once show action is started. If set to zero or negative values (-1 as default), the requested hide action will start immediately. This value is capped to a limit defined in ProgressIndicator class. |
| `app:minSeparation` | dimension |  | slider | If there is more than one thumb, and the slider is not discrete the thumbs will be separated by this dimen |
| `app:minTouchTargetSize` | dimension |  | slider | The minimum size of the thumb's touch target. |
| `app:motionDurationExtraLong1` | integer |  | motion | Extra long durations are usually used for ambient transitions that don't involve user input. For example, an auto-advancing carousel. |
| `app:motionDurationExtraLong2` | integer |  | motion |  |
| `app:motionDurationExtraLong3` | integer |  | motion |  |
| `app:motionDurationExtraLong4` | integer |  | motion |  |
| `app:motionDurationLong1` | integer |  | motion | Long durations are used for animations that traverse a large portion of the screen. |
| `app:motionDurationLong2` | integer |  | motion |  |
| `app:motionDurationLong3` | integer |  | motion |  |
| `app:motionDurationLong4` | integer |  | motion |  |
| `app:motionDurationMedium1` | integer |  | motion | Medium durations are used for animations that cover medium transition areas such as an expanding FAB. |
| `app:motionDurationMedium2` | integer |  | motion |  |
| `app:motionDurationMedium3` | integer |  | motion |  |
| `app:motionDurationMedium4` | integer |  | motion |  |
| `app:motionDurationShort1` | integer |  | motion | Short durations are used for animations with small transition areas, such as selection controls. |
| `app:motionDurationShort2` | integer |  | motion |  |
| `app:motionDurationShort3` | integer |  | motion |  |
| `app:motionDurationShort4` | integer |  | motion |  |
| `app:motionEasingAccelerated` | string |  | transition | Elements exiting a screen use accelerated easing, a transition in which the element starts at rest and ends at peak velocity. Can either be in the format "cubic-bezier(x1, y1, x2, y2)" or "path()". |
| `app:motionEasingDecelerated` | string |  | transition | Incoming elements are animated using decelerated easing, in which transitions begin at peak velocity and end at rest. Can either be in the format "cubic-bezier(x1, y1, x2, y2)" or "path()". |
| `app:motionEasingEmphasized` | string |  | transition | In comparison to standard easing, emphasized easing draws extra attention at the end of an animation. Can either be in the format "cubic-bezier(x1, y1, x2, y2)" or "path()". |
| `app:motionEasingEmphasizedAccelerateInterpolator` | reference |  | motion | Emphasized accelerate starts at rest and ends at peak velocity. This easing is used when an element permanently leaves the screen. |
| `app:motionEasingEmphasizedDecelerateInterpolator` | reference |  | motion | Emphasized decelerate easing begins at peak velocity and ends at rest. This easing is used when a new element enters the screen. |
| `app:motionEasingEmphasizedInterpolator` | reference |  | motion | Emphasized easing begins and ends at rest. It speeds up quickly and slows down very gradually. This easing is used on elements that remain persistent during a transition. |
| `app:motionEasingLinear` | string |  | transition | Linear easing is often used for simple fade animations. Can either be in the format "cubic-bezier(x1, y1, x2, y2)" or "path()". |
| `app:motionEasingLinearInterpolator` | reference |  | motion | Linear is a constant rate of change for simple animations, such as fades. |
| `app:motionEasingStandard` | string |  | transition | Deprecated. Prefer using ?attr/motionEasing*Interpolator attributes. Elements that begin and end at rest use standard easing. Can either be in the format "cubic-bezier(x1, y1, x2, y2)" or "path()". |
| `app:motionEasingStandardAccelerateInterpolator` | reference |  | motion | Standard accelerate starts at rest and ends at peak velocity. This easing is used when an element permanently leaves the screen. |
| `app:motionEasingStandardDecelerateInterpolator` | reference |  | motion | Standard decelerate easing begins at peak velocity and ends at rest. This easing is used when a new element enters the screen. |
| `app:motionEasingStandardInterpolator` | reference |  | motion | Standard easing begins and ends at rest. It speeds up quickly and slows down gradually. This easing is used on elements that remain persistent during a transition. |
| `app:motionPath` | enum\|string | linear / arc | transition | Defines whether certain transitions such as the Container Transform move along a straight (linear) path or arced path. Can also be in the format of generic path data. |
| `app:motionSpringDefaultEffects` | reference |  | motion | Spring for color or opacity changes of animations that partially cover the screen such as the opacity of the navigation rail content as the rail expands. |
| `app:motionSpringDefaultSpatial` | reference |  | motion | Spring for animations that partially cover the screen such as a bottom sheet sliding or a navigation rail expanding. |
| `app:motionSpringFastEffects` | reference |  | motion | Spring for color or opacity change on small components such as a switch's thumb changing color. |
| `app:motionSpringFastSpatial` | reference |  | motion | Spring for small components animations such as switches and buttons. |
| `app:motionSpringSlowEffects` | reference |  | motion | Spring for full screen color or opacity changes such as content refreshes. |
| `app:motionSpringSlowSpatial` | reference |  | motion | Spring for full screen movements. |


### N


| 属性 | 类型 | 可选值 | 所属模块 | 说明 |
|------|------|--------|----------|------|
| `app:navigationIconTint` | color |  | appbar | The tint color for the navigation button icon drawable corresponding to the "app:navigationIcon" attribute. |
| `app:navigationRailStyle` | reference |  | navigationrail | Style to use for NavigationRailViews in the theme. |
| `app:navigationViewStyle` | reference |  | navigation |  |
| `app:nestedScrollable` | boolean |  | datepicker |  |
| `app:number` | integer |  | badge |  |


### O


| 属性 | 类型 | 可选值 | 所属模块 | 说明 |
|------|------|--------|----------|------|
| `app:offsetAlignmentMode` | enum | edge / legacy | badge | Determines where the badge offsets begin in reference to the anchor. |
| `app:opticalCenterEnabled` | boolean |  | button | Whether to enable optical center. |
| `app:overflowButtonIcon` |  |  | button | The icon of the overflow button of a button group. |
| `app:overflowLinearLayoutOverflowButtonStyle` | reference |  | overflow | Style for the overflow button of an overflow layout in this theme. |
| `app:overflowLinearLayoutPopupMenuStyle` | reference |  | overflow | Style for the overflow menu of an overflow layout in this theme. |
| `app:overflowLinearLayoutStyle` | reference |  | overflow | Style to use for OverflowLayoutStyle in this theme. |
| `app:overflowMode` | enum | none / menu / wrap | button |  |


### P


| 属性 | 类型 | 可选值 | 所属模块 | 说明 |
|------|------|--------|----------|------|
| `app:paddingBottomSystemWindowInsets` | boolean |  | navigationrail | Whether the navigation rail should apply padding to have its menu items above the bottom window insets. |
| `app:paddingLeftSystemWindowInsets` | boolean |  | bottomappbar | Whether the BottomAppBar should apply padding to be to the right of the left window insets. |
| `app:paddingRightSystemWindowInsets` | boolean |  | bottomappbar | Whether the BottomAppBar should apply padding to be to the left of the right window insets. |
| `app:paddingStartSystemWindowInsets` | boolean |  | navigationrail | Whether the navigation rail should apply any padding to its start to account for any system window insets. |
| `app:paddingTopSystemWindowInsets` | boolean |  | navigationrail | Whether the navigation rail should apply padding to have its menu items and optional header below the top window insets. |
| `app:passwordToggleContentDescription` | string |  | textfield | Text to set as the content description for the password input visibility toggle. Deprecated. Use endIconContentDescription instead. |
| `app:passwordToggleDrawable` | reference |  | textfield | Drawable to use as the password input visibility toggle icon. Deprecated. Use endIconDrawable instead. |
| `app:passwordToggleEnabled` | boolean |  | textfield | Whether the view will display a toggle when the EditText has a password. Deprecated. The view's end icon should be specified via endIconMode instead. |
| `app:passwordToggleTint` | color |  | textfield | Icon to use for the password input visibility toggle Deprecated. Use endIconTint instead. |
| `app:passwordToggleTintMode` | enum | src_over / src_in / src_atop / multiply / screen | textfield | Blending mode used to apply the background tint. Deprecated. Use endIconTintMode instead. |
| `app:placeholderText` | string |  | textfield | The text to display as placeholder text in the text input area. |
| `app:placeholderTextAppearance` | reference |  | textfield | TextAppearance of the placeholder text displayed in the text input area. |
| `app:placeholderTextColor` | color |  | textfield | Text color of the placeholder text displayed in the text input area. If set, this takes precedence over placeholderTextAppearance. |
| `app:popupMenuBackground` | reference |  | menu | Background for PopupMenus. |
| `app:prefixText` | string |  | textfield | The text to display as prefix text in the text input area. |
| `app:prefixTextAppearance` | reference |  | textfield | TextAppearance of the prefix text displayed in the text input area. |
| `app:prefixTextColor` | color |  | textfield | Text color of the prefix text displayed in the text input area. If set, this takes precedence over prefixTextAppearance. |
| `app:pressedTranslationZ` | dimension |  | floatingactionbutton | TranslationZ value for the FAB when pressed |
| `app:primaryActionSwipeMode` | enum | disabled / indirect / direct | listitem | Defines the behavior when swiping to reveal the primary action of the ListItemRevealLayout. |


### R


| 属性 | 类型 | 可选值 | 所属模块 | 说明 |
|------|------|--------|----------|------|
| `app:rangeFillColor` | color |  | datepicker |  |
| `app:removeEmbeddedFabElevation` | boolean |  | bottomappbar | Whether or not to remove elevation for embedded fabs in the bottom app bar. |
| `app:rippleColor` | color |  | button | Ripple color for the button. This may be a color state list, if the desired ripple color should be stateful. Attribute type definition is in resources package. |


### S


| 属性 | 类型 | 可选值 | 所属模块 | 说明 |
|------|------|--------|----------|------|
| `app:scrimAnimationDuration` | integer |  | appbar | Specifies the duration used for scrim visibility animations. |
| `app:scrimBackground` | color\|reference |  | color | The scrim background that appears below modals and expanded navigation menus. The background can either be a color or a bitmap drawable with tileMode set to repeat. |
| `app:scrimVisibleHeightTrigger` | dimension |  | appbar | Specifies the amount of visible height in pixels used to define when to trigger a scrim visibility change. |
| `app:scrollingEnabled` | boolean |  | navigationrail | Whether or not to enable scrolling in the NavigationRail. |
| `app:searchPrefixText` | string |  | search | Text for the search prefix which appears before the main search EditText. |
| `app:secondaryIcon` | reference |  | button | Secondary drawable to display for this view. |
| `app:secondaryIconGravity` | flag | start / textStart / end / textEnd / top / textTop | button | Specifies how the secondary icon should be positioned on the X axis. |
| `app:secondaryIconTint` | color |  | button | Tint for secondary icon drawable to display. |
| `app:secondaryIconTintMode` | enum | src_over / src_in / src_atop / multiply / screen | button | Tint mode for secondary icon drawable to display. |
| `app:selectionRequired` | boolean |  | button | Whether we prevent all child buttons from being deselected. It's false by default. |
| `app:selectorSize` | dimension |  | timepicker |  |
| `app:shapeAppearance` | reference |  | button | Shape appearance style reference for MaterialButton. Attribute declaration is in the Shape package. |
| `app:shapeAppearanceCornerExtraExtraLarge` | reference |  | shape | Shape appearance style reference with extra extra large corners. |
| `app:shapeAppearanceCornerExtraLarge` | reference |  | shape | Shape appearance style reference with extra large corners. |
| `app:shapeAppearanceCornerExtraLargeIncreased` | reference |  | shape | Shape appearance style reference with corners that are slightly larger than "Extra Large". |
| `app:shapeAppearanceCornerExtraSmall` | reference |  | shape | Shape appearance style reference with extra small corners. |
| `app:shapeAppearanceCornerLarge` | reference |  | shape | Shape appearance style reference with large corners. |
| `app:shapeAppearanceCornerLargeIncreased` | reference |  | shape | Shape appearance style reference with corners that are slightly larger than "Large". |
| `app:shapeAppearanceCornerMedium` | reference |  | shape | Shape appearance style reference with medium corners. |
| `app:shapeAppearanceCornerSmall` | reference |  | shape | Shape appearance style reference with small corners. |
| `app:shapeAppearanceLargeComponent` | reference |  | shape | Shape appearance style reference for large components. |
| `app:shapeAppearanceMediumComponent` | reference |  | shape | Shape appearance style reference for medium components. |
| `app:shapeAppearanceOverlay` | reference |  | button | Shape appearance overlay style reference for MaterialButton. To be used to augment attributes declared in the shapeAppearance. Attribute declaration is in the Shape package. |
| `app:shapeAppearanceSmallComponent` | reference |  | shape | Deprecated: Use shapeAppearanceCorner* attributes. Shape appearance style reference for small components. |
| `app:shapeCornerFamily` | enum | rounded / cut | shape | The corner family for all shape appearance styles. |
| `app:shapeCornerSizeExtraExtraLarge` | dimension\|fraction |  | shape | The size of extra extra large corners. |
| `app:shapeCornerSizeExtraLarge` | dimension\|fraction |  | shape | The size of extra large corners. |
| `app:shapeCornerSizeExtraLargeIncreased` | dimension\|fraction |  | shape | The size of corners that are slightly larger than "Extra Large". |
| `app:shapeCornerSizeExtraSmall` | dimension\|fraction |  | shape | The size of extra small corners. |
| `app:shapeCornerSizeLarge` | dimension\|fraction |  | shape | The size of large corners. |
| `app:shapeCornerSizeLargeIncreased` | dimension\|fraction |  | shape | The size of corners that are slightly larger than "Large". |
| `app:shapeCornerSizeMedium` | dimension\|fraction |  | shape | The size of medium corners. |
| `app:shapeCornerSizeSmall` | dimension\|fraction |  | shape | The size of small corners. |
| `app:shouldRemoveExpandedCorners` | boolean |  | bottomsheet |  |
| `app:showAnimationBehavior` | enum | none / outward / inward | progressindicator | The animation behavior to show the indicator and track. |
| `app:showDelay` | integer |  | progressindicator | The time, in milliseconds, that the progress indicator will wait to show once show() is called. If set to zero or negative values (-1 as default), the show action will start immediately. |
| `app:showMarker` | boolean |  | tooltip |  |
| `app:showMotionSpec` | reference |  | chip | Motion spec for show animation. This should be a MotionSpec resource. |
| `app:shrinkMotionSpec` | reference |  | floatingactionbutton | Motion spec for shrink animation. This should be a MotionSpec resource. |
| `app:sideSheetDialogTheme` | reference |  | sidesheet | Theme to use for modal side sheet dialogs spawned from this theme. |
| `app:sideSheetModalStyle` | reference |  | sidesheet | Style to use for modal side sheets in the theme. |
| `app:simpleItemLayout` | reference |  | textfield | The default layout used to inflate auto-complete items |
| `app:simpleItemSelectedColor` | color |  | textfield | The color of the default selected item of the dropdown list. |
| `app:simpleItemSelectedRippleColor` | color |  | textfield | The ripple color of the default selected item of the dropdown list. |
| `app:simpleItems` | reference |  | textfield | The default auto-completion items in a string array |
| `app:singleLine` | boolean |  | chip | Constrains the chips in this group to a single horizontal line. By default, this is false and the chips in this group will reflow to multiple lines. If you set this to true, you'll usually want to wrap this ChipGroup in a HorizontalScrollView. |
| `app:singleSelection` | boolean |  | button | Whether only a single button in this group is allowed to be checked at any time. By default, this is false and multiple buttons in this group are allowed to be checked at once. |
| `app:sliderStyle` | reference |  | slider | Style to use for Slider in this theme. |
| `app:snackbarButtonStyle` | reference |  | snackbar | Style to use for action button within a Snackbar in this theme. |
| `app:snackbarCloseButtonStyle` | reference |  | snackbar | Style to use for the close icon within a Snackbar in this theme. |
| `app:snackbarStyle` | reference |  | snackbar | Style to use for Snackbars in this theme. |
| `app:snackbarTextViewStyle` | reference |  | snackbar | Style to use for message text within a Snackbar in this theme. |
| `app:startIconCheckable` | boolean |  | textfield | Whether the start icon is checkable. |
| `app:startIconContentDescription` | string |  | textfield | Text to set as the content description for the start icon. |
| `app:startIconDrawable` | reference |  | textfield | Drawable to use for the start icon. |
| `app:startIconMinSize` | dimension |  | textfield | The minimum size of the start icon. |
| `app:startIconScaleType` | enum | fitXY / fitStart / fitCenter / fitEnd / center / centerCrop / centerInside | textfield | The scale type of the start icon. |
| `app:startIconTint` | color |  | textfield | Tint color to use for the start icon. |
| `app:startIconTintMode` | enum | src_over / src_in / src_atop / multiply / screen | textfield | Blending mode used to apply the background tint. |
| `app:startInsetScrimEnabled` | boolean |  | navigation | Whether or not the navigation view should draw a scrim behind the start window inset when drawing edge to edge. |
| `app:startSiblingViewId` | reference |  | search | The ID of the view to the start of the SearchBar. This view will be animated out of view when SearchBar expands and animated back in when it collapses. Only used if the containedAnimationEnabled attribute of the SearchView is set to true. |
| `app:state_collapsed` | boolean |  | appbar | @deprecated in favor of `state_lifted`. |
| `app:state_collapsible` | boolean |  | appbar | @deprecated in favor of `state_liftable`. |
| `app:state_dragged` | boolean |  | card | State when a Card is being dragged. |
| `app:state_error` | boolean |  | checkbox | Error state of the checkbox. Behaves as part of existing states; a checkbox is always one of checked/unchecked/indeterminate and can also be on error or not. |
| `app:state_indeterminate` | boolean |  | checkbox | Indeterminate state of the checkbox. Behaves as a third state; a checkbox can be checked, unchecked, or indeterminate. |
| `app:state_liftable` | boolean |  | appbar | State value for com.google.android.material.appbar.AppBarLayout set when the view is liftable (e.g., elevates on collapse or scroll). |
| `app:state_lifted` | boolean |  | appbar | State value for com.google.android.material.appbar.AppBarLayout set when the view is lifted (elevated). |
| `app:state_swiped` | boolean |  | listitem | State when a ListItemCardView is being swiped. |
| `app:state_with_icon` | boolean |  | materialswitch | MaterialSwitch-specific state to represent presence of a thumb icon. |
| `app:statusBarForeground` | color |  | appbar | The drawable to display in front of the layout's content, but behind the status bar. Only works on Lollipop when used together with android:fitSystemWindows="true". |
| `app:statusBarScrim` | color |  | appbar | The drawable to use as a scrim for the status bar content when the CollapsingToolbarLayout has been scrolled sufficiently off screen. Only works on Lollipop when used together with android:fitSystemWindows="true". |
| `app:stiffness` | float |  | motion | Float used as the stiffness of a spring animation. The value must be greater than 0. |
| `app:strokeColor` | color |  | button | Specifies the color used to draw the path outline of the button. Attribute type definition is in resources package. |
| `app:strokeWidth` | dimension |  | button | Width of the stroke path of the button. Default is 0. Attribute type definition is in resources package. |
| `app:subheaderColor` | reference\|color |  | navigation |  |
| `app:subheaderInsetEnd` | dimension |  | navigation | The distance between the end of the navigation view container and a menu group label. |
| `app:subheaderInsetStart` | dimension |  | navigation | The distance between the start of the navigation view container and a menu group label. |
| `app:subheaderTextAppearance` | reference |  | navigation |  |
| `app:submenuDividersEnabled` | boolean |  | navigationrail | Whether or not to add a divider between every submenu. |
| `app:subtitle` |  |  | appbar | The title to show when titleEnabled is set to true. |
| `app:subtitleCentered` | boolean |  | appbar | Whether the subtitle text corresponding to the "app:subtitle" attribute should be centered horizontally within the toolbar. Default is false. |
| `app:subtitleMaxLines` | integer |  | appbar | The maximum number of lines to display the subtitle in the expanded state. Experimental Feature. |
| `app:suffixText` | string |  | textfield | The text to display as suffix text in the text input area. |
| `app:suffixTextAppearance` | reference |  | textfield | TextAppearance of the suffix text displayed in the text input area. |
| `app:suffixTextColor` | color |  | textfield | Text color of the suffix text displayed in the text input area. If set, this takes precedence over suffixTextAppearance. |
| `app:swipeEnabled` | boolean |  | listitem | Whether or not to enable swiping, if a sibling RevealableListItem exists. |


### T


| 属性 | 类型 | 可选值 | 所属模块 | 说明 |
|------|------|--------|----------|------|
| `app:tabBackground` | reference |  | tabs | Reference to a background to be applied to tabs. |
| `app:tabContentStart` | dimension |  | tabs | Position in the Y axis from the starting edge that tabs should be positioned from. |
| `app:tabGravity` | enum | fill / center / start | tabs | Gravity constant for tabs. |
| `app:tabIconTint` | color |  | tabs | Tint to apply to tab icons, if present. This can be a color state list or a color. |
| `app:tabIconTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | tabs | Blending mode to apply to tab icons. |
| `app:tabIndicator` | reference |  | tabs | Reference to a drawable to use as selection indicator for tabs. If this attribute is not specified, indicator defaults to a line along the bottom of the tab. |
| `app:tabIndicatorAnimationDuration` | integer |  | tabs | Duration in milliseconds for the animation of the selection indicator from one tab item to another. |
| `app:tabIndicatorAnimationMode` | enum | linear / elastic / fade | tabs | The animation mode used to animate the selection indicator between destinations. |
| `app:tabIndicatorColor` | color |  | tabs | Color of the indicator used to show the currently selected tab. |
| `app:tabIndicatorFullWidth` | boolean |  | tabs | Whether the selection indicator width should fill the full width of the tab item, or if it should be fitted to the content of the tab text label. If no text label is present, it will be set to the width of the icon or to a minimum width of 24dp. |
| `app:tabIndicatorGravity` | enum | bottom / center / top / stretch | tabs | Gravity constant for tab selection indicator. |
| `app:tabIndicatorHeight` | dimension |  | tabs | [已废弃] Instead, set the intrinsic size of the custom drawable provided to the tabIndicator attribute in order to change the indicator height. For example, this can be done by setting the property in a resource. |
| `app:tabInlineLabel` | boolean |  | tabs | Whether to display tab labels horizontally inline with icons, or underneath icons. |
| `app:tabMaxWidth` | dimension |  | tabs | The maximum width for tabs. |
| `app:tabMinWidth` | dimension |  | tabs | The minimum width for tabs. |
| `app:tabMode` | enum | scrollable / fixed / auto | tabs | The behavior mode for the Tabs in this layout |
| `app:tabPadding` | dimension |  | tabs | The preferred padding along all edges of tabs. |
| `app:tabPaddingBottom` | dimension |  | tabs | The preferred padding along the bottom edge of tabs. |
| `app:tabPaddingEnd` | dimension |  | tabs | The preferred padding along the end edge of tabs. |
| `app:tabPaddingStart` | dimension |  | tabs | The preferred padding along the start edge of tabs. |
| `app:tabPaddingTop` | dimension |  | tabs | The preferred padding along the top edge of tabs. |
| `app:tabRippleColor` | color |  | tabs | Ripple color for the tabs. This may be a color state list, if the desired ripple color should be stateful. |
| `app:tabSecondaryStyle` | reference |  | tabs | Style to use for Secondary TabLayout in the theme. |
| `app:tabSelectedTextAppearance` | reference |  | tabs | A reference to a TextAppearance style to be applied to selected tab. |
| `app:tabSelectedTextColor` | color |  | tabs | [已废弃] Instead, provide a ColorStateList to the tabTextColor attribute with a selected color set. |
| `app:tabStyle` | reference |  | tabs | Style to use for TabLayout in the theme. |
| `app:tabTextAppearance` | reference |  | tabs | A reference to a TextAppearance style to be applied to tabs. |
| `app:tabTextColor` | color |  | tabs | The default text color to be applied to tabs. |
| `app:tabUnboundedRipple` | boolean |  | tabs | Whether to use unbounded ripple effect for tabs, or if ripple should instead be bound to tab item bounds. |
| `app:textAppearanceBody1` | reference |  | typography | Text appearance for the Body 1 style. |
| `app:textAppearanceBody2` | reference |  | typography | Text appearance for the Body 2 style. |
| `app:textAppearanceBodyLarge` | reference |  | typography | Text appearance for the Body Large style. |
| `app:textAppearanceBodyLargeEmphasized` | reference |  | typography | Text appearance for an emphasized Body Large style. |
| `app:textAppearanceBodyMedium` | reference |  | typography | Text appearance for the Body Medium style. |
| `app:textAppearanceBodyMediumEmphasized` | reference |  | typography | Text appearance for an emphasized Body Medium style. |
| `app:textAppearanceBodySmall` | reference |  | typography | Text appearance for the Body Small style. |
| `app:textAppearanceBodySmallEmphasized` | reference |  | typography | Text appearance for an emphasized Body Small style. |
| `app:textAppearanceButton` | reference |  | typography | Text appearance for the Button style. |
| `app:textAppearanceCaption` | reference |  | typography | Text appearance for the Caption style. |
| `app:textAppearanceDisplayLarge` | reference |  | typography | Text appearance for the Display Large style. |
| `app:textAppearanceDisplayLargeEmphasized` | reference |  | typography | Text appearance for an emphasized Display Large style. |
| `app:textAppearanceDisplayMedium` | reference |  | typography | Text appearance for the Display Medium style. |
| `app:textAppearanceDisplayMediumEmphasized` | reference |  | typography | Text appearance for an emphasized Display Medium style. |
| `app:textAppearanceDisplaySmall` | reference |  | typography | Text appearance for the Display Small style. |
| `app:textAppearanceDisplaySmallEmphasized` | reference |  | typography | Text appearance for an emphasized Display Small style. |
| `app:textAppearanceHeadline1` | reference |  | typography | Deprecated. Text appearance for the Headline 1 style. |
| `app:textAppearanceHeadline2` | reference |  | typography | Text appearance for the Headline 2 style. |
| `app:textAppearanceHeadline3` | reference |  | typography | Text appearance for the Headline 3 style. |
| `app:textAppearanceHeadline4` | reference |  | typography | Text appearance for the Headline 4 style. |
| `app:textAppearanceHeadline5` | reference |  | typography | Text appearance for the Headline 5 style. |
| `app:textAppearanceHeadline6` | reference |  | typography | Text appearance for the Headline 6 style. |
| `app:textAppearanceHeadlineLarge` | reference |  | typography | Text appearance for the Headline Large style. |
| `app:textAppearanceHeadlineLargeEmphasized` | reference |  | typography | Text appearance for an emphasized Headline Large style. |
| `app:textAppearanceHeadlineMedium` | reference |  | typography | Text appearance for the Headline Medium style. |
| `app:textAppearanceHeadlineMediumEmphasized` | reference |  | typography | Text appearance for an emphasized Headline Medium style. |
| `app:textAppearanceHeadlineSmall` | reference |  | typography | Text appearance for the Headline Small style. |
| `app:textAppearanceHeadlineSmallEmphasized` | reference |  | typography | Text appearance for an emphasized Headline Small style. |
| `app:textAppearanceLabelLarge` | reference |  | typography | Text appearance for the Label Large style. |
| `app:textAppearanceLabelLargeEmphasized` | reference |  | typography | Text appearance for an emphasized Label Large style. |
| `app:textAppearanceLabelMedium` | reference |  | typography | Text appearance for the Label Medium style. |
| `app:textAppearanceLabelMediumEmphasized` | reference |  | typography | Text appearance for an emphasized Label Medium style. |
| `app:textAppearanceLabelSmall` | reference |  | typography | Text appearance for the Label Small style. |
| `app:textAppearanceLabelSmallEmphasized` | reference |  | typography | Text appearance for an emphasized Label Small style. |
| `app:textAppearanceLineHeightEnabled` | boolean |  | textview | Setting this attribute value to false in the theme, will cause the MaterialTextView to ignore line height specified in all text appearance styles. The value is true by default. |
| `app:textAppearanceOverline` | reference |  | typography | Text appearance for the Overline style. |
| `app:textAppearanceSubtitle1` | reference |  | typography | Text appearance for the Subtitle 1 style. |
| `app:textAppearanceSubtitle2` | reference |  | typography | Text appearance for the Subtitle 2 style. |
| `app:textAppearanceTitleLarge` | reference |  | typography | Text appearance for the Title Large style. |
| `app:textAppearanceTitleLargeEmphasized` | reference |  | typography | Text appearance for an emphasized Title Large style. |
| `app:textAppearanceTitleMedium` | reference |  | typography | Text appearance for the Title Medium style. |
| `app:textAppearanceTitleMediumEmphasized` | reference |  | typography | Text appearance for an emphasized Title Medium style. |
| `app:textAppearanceTitleSmall` | reference |  | typography | Text appearance for the Title Small style. |
| `app:textAppearanceTitleSmallEmphasized` | reference |  | typography | Text appearance for an emphasized Title Small style. |
| `app:textCentered` | boolean |  | search | Whether the text corresponding to the `android:text` attribute or `android:hint` attribute should be centered horizontally within the SearchBar. Default is false. |
| `app:textEndPadding` | dimension |  | chip | Text is here. Padding at the end of the text, before the close icon. |
| `app:textInputFilledDenseStyle` | reference |  | textfield | Style to use for Filled Dense Textfield in this theme. |
| `app:textInputFilledExposedDropdownMenuStyle` | reference |  | textfield | Style to use for Filled Textfield for Exposed Dropdown Menu in this theme. |
| `app:textInputFilledStyle` | reference |  | textfield | Style to use for Filled Textfield in this theme. |
| `app:textInputLayoutFocusedRectEnabled` | boolean |  | textfield | Whether the TextInputEditText should use the TextInputLayout's focused rectangle instead of its own. |
| `app:textInputOutlinedDenseStyle` | reference |  | textfield | Style to use for Outlined Dense Textfield in this theme. |
| `app:textInputOutlinedExposedDropdownMenuStyle` | reference |  | textfield | Style to use for Outlined Textfield for Exposed Dropdown Menu in this theme. |
| `app:textInputOutlinedStyle` | reference |  | textfield | Style to use for Outlined Textfield in this theme. |
| `app:textInputStyle` | reference |  | textfield | Style to use for TextInputLayout in the theme. |
| `app:textStartPadding` | dimension |  | chip | Padding at the start of the text, after the icon. |
| `app:thumbColor` | color |  | slider | The color of the slider's thumb. |
| `app:thumbElevation` | dimension |  | slider | The elevation of the thumb. |
| `app:thumbHeight` | dimension |  | slider | The height of the thumb. |
| `app:thumbIcon` | reference |  | materialswitch | Drawable used for the thumb icon that will be drawn upon the thumb. |
| `app:thumbIconSize` | dimension |  | materialswitch | Size of the thumb icon. |
| `app:thumbIconTint` | color |  | materialswitch | Tint that will be applied to the thumb icon drawable. |
| `app:thumbIconTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | materialswitch | The blending mode used to apply the tint specified by thumbIconTint to thumbIcon. The default mode is SRC_IN if not specified. |
| `app:thumbRadius` | dimension |  | slider | The radius of the thumb. |
| `app:thumbStrokeColor` | color |  | slider | The stroke color for the thumb. |
| `app:thumbStrokeWidth` | dimension |  | slider | The stroke width for the thumb. |
| `app:thumbTrackGapSize` | dimension |  | slider | The size of the gap between the thumb and the track. |
| `app:thumbWidth` | dimension |  | slider | The width of the thumb. |
| `app:tickColor` | color |  | slider | The color of the slider's tick marks. Only used when the slider is in discrete mode. |
| `app:tickColorActive` | color |  | slider | The color of the slider's tick marks for the active portion of the track. Only used when the slider is in discrete mode. |
| `app:tickColorInactive` | color |  | slider | The color of the slider's tick marks for the inactive portion of the track. Only used when the slider is in discrete mode. |
| `app:tickRadiusActive` | dimension |  | slider | The radius of the active tick. Only used when the slider is in discrete mode. |
| `app:tickRadiusInactive` | dimension |  | slider | The radius of the inactive tick. Only used when the slider is in discrete mode. |
| `app:tickVisibilityMode` | enum | autoLimit / autoHide / hidden | slider | Mode to specify the visibility of tick marks. Only used when the slider is in discrete mode. |
| `app:tickVisible` | boolean |  | slider | Whether to show the tick marks. Only used when the slider is in discrete mode. [已废弃] Use tickVisibilityMode instead. |
| `app:tintNavigationIcon` | boolean |  | search | Whether the navigation icon should be tinted. Default is true. |
| `app:title` |  |  | appbar | The title to show when titleEnabled is set to true. |
| `app:titleCentered` | boolean |  | appbar | Whether the title text corresponding to the "app:title" attribute should be centered horizontally within the toolbar. Default is false. |
| `app:titleCollapseMode` | enum | scale / fade | appbar | Mode to specify the effect used to collapse and expand the title text. |
| `app:titleEnabled` | boolean |  | appbar | Whether the CollapsingToolbarLayout should draw its own collapsing title. |
| `app:titleMaxLines` | integer |  | appbar |  |
| `app:titlePositionInterpolator` | reference |  | appbar | The interpolator to use when animating the title position from collapsed to expanded and vice versa. |
| `app:titleTextEllipsize` | enum | start / middle / end / marquee | appbar | The text ellipsize of the collapsedToolbarLayout title |
| `app:toggleCheckedStateOnClick` | boolean |  | button | Whether the button toggles the checked state when clicked. |
| `app:toolbarId` | reference |  | appbar | The id of the primary Toolbar child that you wish to use for the purpose of collapsing. This Toolbar descendant view does not need to be a direct child of the layout. If you do not set this, the first direct Toolbar child found will be used. |
| `app:toolbarNavigationButtonBackground` | color |  | appbar | The background drawable used by Toolbar and MaterialToolbar navigation buttons in M3+. |
| `app:toolbarNavigationButtonCircleColor` | color |  | appbar | Color of the circle when using ThemeOverlay.Material3.Toolbar.CircleNavigationButton. |
| `app:toolbarSurfaceStyle` | reference |  | appbar | Style to use for Surface Toolbars in this theme. |
| `app:tooltipStyle` | reference |  | tooltip | Style to use for Tooltip in this theme. |
| `app:topInsetScrimEnabled` | boolean |  | navigation | Whether or not the navigation view should draw a scrim behind the top window inset, usually the status bar, when drawing edge to edge. |
| `app:trackColor` | color |  | progressindicator | The color used for the progress track. If not defined, it will be set to the indicatorColor and apply the android:disabledAlpha from the theme. |
| `app:trackColorActive` | color |  | slider | The color of active portion of the track. |
| `app:trackColorInactive` | color |  | slider | The color of inactive portion of the track. |
| `app:trackCornerRadius` | dimension\|fraction |  | progressindicator | The radius of each corner of both the indicator and the track. A radius larger than half of the track width will throw exceptions during initialization. Use 50% for fully rounded corners. |
| `app:trackCornerSize` | dimension |  | slider | The corner size on the outside of the track. |
| `app:trackDecoration` | reference |  | materialswitch | Drawable used for the track decoration that will be drawn upon the track. By default it will draw an outline on the track in the unchecked state. |
| `app:trackDecorationTint` | color |  | materialswitch | Tint that will be applied to the track decoration drawable.. |
| `app:trackDecorationTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | materialswitch | The blending mode used to apply the tint specified by trackDecorationTint to trackDecoration. The default mode is SRC_IN if not specified. |
| `app:trackHeight` | dimension |  | slider | The height of the track. |
| `app:trackIconActiveColor` | color |  | slider | The color of the icon on the active portion of the track. |
| `app:trackIconActiveEnd` | reference |  | slider | The end icon on the active portion of the track. |
| `app:trackIconActiveStart` | reference |  | slider | The start icon on the active portion of the track. |
| `app:trackIconInactiveColor` | color |  | slider | The color of the icon on the inactive portion of the track. |
| `app:trackIconInactiveEnd` | reference |  | slider | The end icon on the inactive portion of the track. |
| `app:trackIconInactiveStart` | reference |  | slider | The start icon on the inactive portion of the track. |
| `app:trackIconSize` | dimension |  | slider | The size of the icons of the track. |
| `app:trackInnerCornerRadius` | dimension\|fraction |  | progressindicator | The radius of corners between the track and the indicator. |
| `app:trackInsideCornerSize` | dimension |  | slider | The corner size on the inside of the track (visible with gap). |
| `app:trackStopIndicatorPadding` | dimension |  | progressindicator | The padding of the stop indicator in the track. |
| `app:trackStopIndicatorSize` | dimension |  | progressindicator | The size of the stop indicator at the end of the progress track. |
| `app:trackThickness` | dimension |  | progressindicator | The thickness of the progress track and indicator. |
| `app:transitionShapeAppearance` | reference |  | transition | Can be used in conjunction with the MaterialContainerTransform transition to provide a shape appearance for any arbitrary view, for the corner morph animation. This attribute should be set in a theme overlay which is then applied to the view. Useful for cases where a view has shaped corners but doesn't implement the Shapeable interface. |


### U


| 属性 | 类型 | 可选值 | 所属模块 | 说明 |
|------|------|--------|----------|------|
| `app:useCompatPadding` | boolean |  | floatingactionbutton | Enable compat padding. |
| `app:useDrawerArrowDrawable` | boolean |  | search | Whether a DrawerArrowDrawable should be used for the navigation icon, which provides a "hamburger" menu to back arrow animation when the SearchView expands/collapses. Default is false. Consider setting to true when using a "hamburger" menu icon for the associated SearchBar's navigation icon. |
| `app:useMaterialThemeColors` | boolean |  | switchmaterial | When set to true, SwitchMaterial will tint itself according to Material Theme colors. When set to false, Material Theme colors will be ignored. This value should be set to false when using custom drawables that should not be tinted. This value is ignored if a buttonTint is set. |


### V


| 属性 | 类型 | 可选值 | 所属模块 | 说明 |
|------|------|--------|----------|------|
| `app:values` | reference |  | slider |  |
| `app:verticalOffset` | dimension |  | badge | Offsets the badge vertically towards the center of its anchor when the badge doesn't have text (is a "dot"). Defaults to 0. |
| `app:verticalOffsetWithText` | dimension |  | badge | Offsets the badge vertically towards the center of its anchor when the badge has text. If this is not defined, it will default to verticalOffset's value. |


### W


| 属性 | 类型 | 可选值 | 所属模块 | 说明 |
|------|------|--------|----------|------|
| `app:waveAmplitude` | dimension |  | progressindicator | Defines the amplitude (in dp) of the wave effect. |
| `app:waveAmplitudeRampProgressMax` | float |  | progressindicator | Defines the normalized progress [0, 1], at which the full wave amplitude will be ramped down. When the progress is greater than this, the track is shown as flat. |
| `app:waveAmplitudeRampProgressMin` | float |  | progressindicator | Defines the normalized progress [0, 1], at which the full wave amplitude will be ramped up. When the progress is less than this, the track is shown as flat. |
| `app:waveSpeed` | dimension |  | progressindicator | Defines the wave speed (in dp/s) of the wavy effect. If positive, wave moves towards 100%; if negative, wave moves towards 0%. |
| `app:wavelength` | dimension |  | progressindicator | Defines the wavelength (in dp) of the wave effect. |
| `app:wavelengthDeterminate` | dimension |  | progressindicator | Defines the wavelength (in dp) of the wave effect in determinate mode. If not specified, the value in wavelength attribute will be used by default. |
| `app:wavelengthIndeterminate` | dimension |  | progressindicator | Defines the wavelength (in dp) of the wave effect in indeterminate mode. If not specified, the value in wavelength attribute will be used by default. |
| `app:widthChange` | dimension\|fraction |  | shape | The change on width. Dimension for absolute value; fraction for relative value. |


### Y


| 属性 | 类型 | 可选值 | 所属模块 | 说明 |
|------|------|--------|----------|------|
| `app:yearSelectedStyle` | reference |  | datepicker |  |
| `app:yearStyle` | reference |  | datepicker |  |
| `app:yearTodayStyle` | reference |  | datepicker |  |


---


## 6. 附录


### 6.1 官方资源

| 资源 | 地址 |
|------|------|
| 官方仓库（本文件数据源） | `github.com/material-components/material-components-android` |
| M3 官方文档 | `m3.material.io` |
| Android 开发者 MDC 指南 | `developer.android.com/reference/com/google/android/material/packages` |
| M3 适配迁移指南 | `github.com/material-components/material-components-android/blob/master/docs/getting-started.md` |

### 6.2 常见易错点

1. **忘记应用 Material3 主题** —— 最常见的崩溃原因，组件会抛
   "This component requires that you specify a valid TextAppearance attribute"。
2. **用属性去实现 style 变体** —— 按钮类型、输入框外形必须用 `style=`，不能靠属性拼。
3. **颜色写死** —— 用 `?attr/colorPrimary` 而非 `#6750A4`，否则动态配色与深色模式失效。
4. **TextInputLayout 用法** —— 它是**容器**，必须包一个 `TextInputEditText`（不是普通 EditText），
   `android:hint` 写在 TextInputLayout 上。
5. **Chip 类型** —— Action/Filter/Input/Choice 由 `style` 决定；
   Filter/Choice 类 Chip 需要放在 `ChipGroup` 中才能实现单选/多选联动。
6. **`MaterialButton` 的 icon 会覆盖 text 空间** —— 用 `app:iconGravity` 与 `app:iconPadding` 调整。
7. **MaterialSwitch 与 SwitchMaterial** —— M3 推荐 `MaterialSwitch`，`SwitchMaterial` 是旧版保留。
8. **Slider 的 `android:value` 与 `app:value`** —— 用 `android:value` 设初值，
   注意 `valueFrom`/`valueTo` 范围。
9. **BottomSheet 的属性写在子视图上** —— `app:layout_behavior` 或 `app:behavior_*`
   是 CoordinatorLayout 的 LayoutParams，不是 BottomSheet 自身属性。
10. **启用 M3 需要正确设置 theme** —— `Theme.Material3.DayNight.NoActionBar` 等，
    并确保 `colorPrimary` 等角色已定义。

### 6.3 组件样式速查（style，非属性）

| 组件 | 常用 style |
|------|-----------|
| MaterialButton | `Widget.Material3.Button` / `.OutlinedButton` / `.TextButton` / `.TonalButton` / `.ElevatedButton` / `.IconButton` |
| TextInputLayout | `Widget.Material3.TextInputLayout.OutlinedBox` / `.FilledBox` |
| MaterialCardView | `Widget.Material3.CardView.Outlined` / `.Filled` / `.Elevated` |
| Chip | `Widget.Material3.Chip.Action` / `.Filter` / `.Input` / `.Choice` / `.Assist` / `.Suggestion` |
| TabLayout | `Widget.Material3.TabLayout` / `.Primary` / `.OnSurface` / `.Secondary` |
| MaterialToolbar | `Widget.Material3.Toolbar` / `.OnSurface` / `.Surface` |
| Snackbar | `Widget.Material3.Snackbar` / `.TextView` |
| MaterialSwitch | `Widget.Material3.CompoundButton.MaterialSwitch` |
| ProgressIndicator | `Widget.Material3.LinearProgressIndicator` / `.CircularProgressIndicator` |
| MaterialAlertDialog | `ThemeOverlay.Material3.MaterialAlertDialog` / `.Centered` |
