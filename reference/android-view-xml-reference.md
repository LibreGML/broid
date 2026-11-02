<!--
AI-USAGE-INSTRUCTIONS
=====================
本文件是 **Android Layout / View 的 XML 属性与控件权威参考**，
由 AOSP 官方源码 `platform_frameworks_base` 的
`core/res/res/values/attrs.xml` 逐条解析生成（Google 官方 GitHub 镜像 aosp-mirror，main 分支）。

该文件是 `android:` 命名空间下所有 XML 属性的**唯一权威定义源**：
属性名、取值类型（format）、枚举/位标志可选值、官方注释均取自此处。

生成 Android layout XML 时必须遵守：

1. 命名空间：平台属性用 `android:`，自定义属性用 `app:`（需在布局根元素声明
   `xmlns:app="http://schemas.android.com/apk/res-auto"`）。
2. `layout_width` 与 `layout_height` 是**每个视图的必需属性**，缺一即编译报错。
   取值为 `match_parent` / `wrap_content` 或具体尺寸（dp 优先，禁止用 px）。
3. 属性只能用于**声明它的控件类型或其子类**。例如 `android:text` 只能用于
   TextView 及其子类（Button、EditText…），不能用于 ImageView 或 LinearLayout。
4. `layout_*` 前缀的属性是 **LayoutParams**，含义由**父容器**决定，不是控件自身属性。
   例如 `layout_gravity` 是子视图告诉父容器自己如何摆放，`gravity` 是控件决定自身内容位置。
5. enum 类型只能取**其中一个**值；flag 类型可用 `|` 组合多个值（如 `gravity="center|bottom"`）。
6. 引用资源的属性（format 含 reference）要写 `@drawable/x`、`@string/x`、`@color/x` 等；
   未定义资源用 `+` 号创建（仅 id 支持：`@+id/my_id`）。
7. 尺寸单位用 dp/sp（文字用 sp），不要用 px；颜色支持 `#RGB` `#ARGB` `#RRGGBB` `#AARRGGBB`。
8. 属性名区分大小写，使用驼峰命名（如 `textColor`、`layout_marginStart`）。
9. **本文件仅覆盖 Android 平台内置（framework）属性**。AndroidX / Material 组件
   （ConstraintLayout、RecyclerView、CardView、TextInputLayout、MaterialButton 等）的属性
   定义在其各自仓库的 attrs.xml 中，不在此文件范围内，不可从本文件推断。
=====================
-->

# Android Layout / View XML 属性与控件参考（AOSP 官方权威源）

> **数据来源**：Android 开源项目官方仓库 `platform_frameworks_base` 的 `core/res/res/values/attrs.xml`（Google 官方 GitHub 镜像 `aosp-mirror`，main 分支）。
> 该文件是 `android:` 命名空间下所有 XML 属性的**唯一权威定义源**——属性名、取值类型、枚举/位标志可选值、以及官方注释均逐条取自此文件。

> 统计：共解析 **1728 个属性定义**、**298 个控件/属性组（declare-styleable）**、**1058 个 enum 可选值**、**291 个 flag 可选值**，其中 1579 个属性带有官方注释。

> **范围说明**：本文件覆盖 Android **平台内置（framework）** 属性。AndroidX / Material 组件（ConstraintLayout、RecyclerView、CardView、TextInputLayout 等）的属性定义在各自独立的仓库中，不在本文件范围内。


---


## 0. 使用总则


### 命名空间

```xml
<LinearLayout xmlns:android="http://schemas.android.com/apk/res/android"
    xmlns:app="http://schemas.android.com/apk/res-auto"
    android:layout_width="match_parent"
    android:layout_height="wrap_content"
    android:orientation="vertical">
</LinearLayout>
```

- `android:` —— 平台内置属性（本文件覆盖的全部属性）
- `app:` —— 自定义属性 / AndroidX 库属性，需在根元素声明 `xmlns:app=".../apk/res-auto"`
- `tools:` —— 仅 IDE 预览用，运行时无效

### 属性取值类型（format）

| format | 含义 | 写法示例 |
|--------|------|----------|
| `string` | 字符串 | `android:text="Hello"`（建议用 `@string/x`） |
| `boolean` | 布尔 | `true` / `false` |
| `integer` | 整数 | `android:maxLines="3"` |
| `float` | 浮点 | `android:alpha="0.5"` |
| `dimension` | 尺寸 | `16dp`、`14sp`、`@dimen/x`（尺寸用 dp，字号用 sp，勿用 px） |
| `color` | 颜色 | `#FF0000`、`#80FF0000`、`@color/x` |
| `reference` | 资源引用 | `@drawable/x`、`@string/x`、`@color/x`、`@+id/x` |
| `fraction` | 百分比 | `50%`、`50%p` |
| `enum` | 枚举，取其中一个 | `android:visibility="gone"` |
| `flag` | 位标志，可用 `\|` 组合 | `android:gravity="center\|bottom"` |

多类型用 `|` 连接，如 `reference|color` 表示既可填资源引用也可直接填颜色。
**注意**：format 中的 `|` 是"类型可选其一"，而属性值中的 `|` 是"位标志组合"，二者含义不同。

### 两条关键规则

1. **`layout_width` 与 `layout_height` 必需**。任何视图都必须声明，否则编译报错。
2. **`layout_*` 是给父容器看的**。`android:layout_gravity` 是子视图向父容器申请位置，
   最终是否生效、如何生效由**父容器类型**决定；`android:gravity` 才是控件决定**自身内容**的位置。

### 常用固定值

| 取值 | 含义 |
|------|------|
| `match_parent` | 撑满父容器（旧名 `fill_parent`，已废弃但等价） |
| `wrap_content` | 刚好包裹内容 |


---


## 1. 常用控件属性速查


> **组织方式**：§1.1 列出 View 基类的全部通用属性——这些对**任何**控件与布局容器都有效；§1.2 起每个控件只列出 **自身新增** 的属性，通用属性不再重复，避免冗余。
>
> 因此：**某控件的完整可用属性 = §1.1 的 View 通用属性 + 该控件自身属性 + 其父容器支持的 `layout_*` 参数**。


### 1.1 View —— 所有控件通用属性（123 个）


> 由 `View` 基类定义，适用于所有控件与布局容器。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:id` | reference |  | Supply an identifier name for this view, to later retrieve it with android.view.View#findViewById View.findViewById() or android.app.Activity#findViewById Activity.findViewById(). This must be a resource reference; typically you set this using the `@+` syntax to create a new ID resources. For example: `android:id="@+id/my_id"` which allows you to later retrieve the view with `findViewById(R.id.my_id)`. |
| `android:tag` | string |  | Supply a tag for this view containing a String, to be retrieved later with android.view.View#getTag View.getTag() or searched for with android.view.View#findViewWithTag View.findViewWithTag(). It is generally preferable to use IDs (through the android:id attribute) instead of tags because they are faster and allow for compile-time type checking. |
| `android:scrollX` | dimension |  | The initial horizontal scroll offset, in pixels. |
| `android:scrollY` | dimension |  | The initial vertical scroll offset, in pixels. |
| `android:background` | reference\|color |  | A drawable to use as the background. This can be either a reference to a full drawable resource (such as a PNG image, 9-patch, XML state list description, etc), or a solid color such as "#ff000000" (black). |
| `android:padding` | dimension |  | Sets the padding, in pixels, of all four edges. Padding is defined as space between the edges of the view and the view's content. This value will take precedence over any of the edge-specific values (paddingLeft, paddingTop, paddingRight, paddingBottom, paddingHorizontal and paddingVertical), but will not override paddingStart or paddingEnd, if set. A view's size will include its padding. If a android.R.attr#background is provided, the padding will initially be set to that (0 if the drawable does not have padding). Explicitly setting a padding value will override the corresponding padding found in the background. |
| `android:paddingHorizontal` | dimension |  | Sets the padding, in pixels, of the left and right edges; see android.R.attr#padding. This value will take precedence over paddingLeft and paddingRight, but not paddingStart or paddingEnd (if set). |
| `android:paddingVertical` | dimension |  | Sets the padding, in pixels, of the top and bottom edges; see android.R.attr#padding. This value will take precedence over paddingTop and paddingBottom, if set. |
| `android:paddingLeft` | dimension |  | Sets the padding, in pixels, of the left edge; see android.R.attr#padding. |
| `android:paddingTop` | dimension |  | Sets the padding, in pixels, of the top edge; see android.R.attr#padding. |
| `android:paddingRight` | dimension |  | Sets the padding, in pixels, of the right edge; see android.R.attr#padding. |
| `android:paddingBottom` | dimension |  | Sets the padding, in pixels, of the bottom edge; see android.R.attr#padding. |
| `android:paddingStart` | dimension |  | Sets the padding, in pixels, of the start edge; see android.R.attr#padding. |
| `android:paddingEnd` | dimension |  | Sets the padding, in pixels, of the end edge; see android.R.attr#padding. |
| `android:focusable` | boolean\|enum | auto | Controls whether a view can take focus. By default, this is "auto" which lets the framework determine whether a user can move focus to a view. By setting this attribute to true the view is allowed to take focus. By setting it to "false" the view will not take focus. This value does not impact the behavior of directly calling android.view.View#requestFocus, which will always request focus regardless of this view. It only impacts where focus navigation will try to move focus. |
| `android:__removed3` |  |  | Removed View attributes without a specified format (b/131100106) |
| `android:__removed4` |  |  |  |
| `android:__removed5` |  |  |  |
| `android:autofillHints` | string\|reference |  | Describes the content of a view so that a autofill service can fill in the appropriate data. Multiple hints can be combined in a comma separated list or an array of strings to mean e.g. emailAddress or postalAddress. |
| `android:importantForAutofill` | flag | auto / yes / no / yesExcludeDescendants / noExcludeDescendants | Hints the Android System whether the view node associated with this View should be included in a view structure used for autofill purposes. |
| `android:importantForContentCapture` | flag | auto / yes / no / yesExcludeDescendants / noExcludeDescendants | Hints the Android System whether the view node associated with this View should be use for content capture purposes. |
| `android:isCredential` | boolean |  | Boolean that hints the Android System that the view is credential and associated with CredentialManager |
| `android:scrollCaptureHint` | flag | auto / include / exclude / excludeDescendants | Hints the Android System whether the this View should be considered a scroll capture target. |
| `android:focusableInTouchMode` | boolean |  | Boolean that controls whether a view can take focus while in touch mode. If this is true for a view, that view can gain focus when clicked on, and can keep focus if another view is clicked on that doesn't have this attribute set to true. |
| `android:visibility` | enum | visible / invisible / gone | Controls the initial visibility of the view. |
| `android:fitsSystemWindows` | boolean |  | Boolean internal attribute to adjust view layout based on system windows such as the status bar. If true, adjusts the padding of this view to leave space for the system windows. Will only take effect if this view is in a non-embedded activity. |
| `android:scrollbars` | flag | none / horizontal / vertical | Defines which scrollbars should be displayed on scrolling or not. |
| `android:scrollbarStyle` | enum | insideOverlay / insideInset / outsideOverlay / outsideInset | Controls the scrollbar style and position. The scrollbars can be overlaid or inset. When inset, they add to the padding of the view. And the scrollbars can be drawn inside the padding area or on the edge of the view. For example, if a view has a background drawable and you want to draw the scrollbars inside the padding specified by the drawable, you can use insideOverlay or insideInset. If you want them to appear at the edge of the view, ignoring the padding, then you can use outsideOverlay or outsideInset. |
| `android:isScrollContainer` | boolean |  | Set this if the view will serve as a scrolling container, meaning that it can be resized to shrink its overall window so that there will be space for an input method. If not set, the default value will be true if "scrollbars" has the vertical scrollbar set, else it will be false. |
| `android:fadeScrollbars` | boolean |  | Defines whether to fade out scrollbars when they are not in use. |
| `android:scrollbarFadeDuration` | integer |  | Defines the delay in milliseconds that a scrollbar takes to fade out. |
| `android:scrollbarDefaultDelayBeforeFade` | integer |  | Defines the delay in milliseconds that a scrollbar waits before fade out. |
| `android:scrollbarSize` | dimension |  | Sets the width of vertical scrollbars and height of horizontal scrollbars. |
| `android:scrollbarThumbHorizontal` | reference |  | Defines the horizontal scrollbar thumb drawable. |
| `android:scrollbarThumbVertical` | reference |  | Defines the vertical scrollbar thumb drawable. |
| `android:scrollbarTrackHorizontal` | reference |  | Defines the horizontal scrollbar track drawable. |
| `android:scrollbarTrackVertical` | reference |  | Defines the vertical scrollbar track drawable. |
| `android:scrollbarAlwaysDrawHorizontalTrack` | boolean |  | Defines whether the horizontal scrollbar track should always be drawn. |
| `android:scrollbarAlwaysDrawVerticalTrack` | boolean |  | Defines whether the vertical scrollbar track should always be drawn. |
| `android:fadingEdge` | flag | none / horizontal / vertical | This attribute is ignored in API level 14 (android.os.Build.VERSION_CODES#ICE_CREAM_SANDWICH) and higher. Using fading edges may introduce noticeable performance degradations and should be used only when required by the application's visual design. To request fading edges with API level 14 and above, use the `android:requiresFadingEdge` attribute instead. |
| `android:requiresFadingEdge` | flag | none / horizontal / vertical | Defines which edges should be faded on scrolling. |
| `android:fadingEdgeLength` | dimension |  | Defines the length of the fading edges. |
| `android:nextFocusLeft` | reference |  | Defines the next view to give focus to when the next focus is android.view.View#FOCUS_LEFT. If the reference refers to a view that does not exist or is part of a hierarchy that is invisible, a java.lang.RuntimeException will result when the reference is accessed. |
| `android:nextFocusRight` | reference |  | Defines the next view to give focus to when the next focus is android.view.View#FOCUS_RIGHT If the reference refers to a view that does not exist or is part of a hierarchy that is invisible, a java.lang.RuntimeException will result when the reference is accessed. |
| `android:nextFocusUp` | reference |  | Defines the next view to give focus to when the next focus is android.view.View#FOCUS_UP If the reference refers to a view that does not exist or is part of a hierarchy that is invisible, a java.lang.RuntimeException will result when the reference is accessed. |
| `android:nextFocusDown` | reference |  | Defines the next view to give focus to when the next focus is android.view.View#FOCUS_DOWN If the reference refers to a view that does not exist or is part of a hierarchy that is invisible, a java.lang.RuntimeException will result when the reference is accessed. |
| `android:nextFocusForward` | reference |  | Defines the next view to give focus to when the next focus is android.view.View#FOCUS_FORWARD If the reference refers to a view that does not exist or is part of a hierarchy that is invisible, a java.lang.RuntimeException will result when the reference is accessed. |
| `android:clickable` | boolean |  | Defines whether this view reacts to click events. |
| `android:longClickable` | boolean |  | Defines whether this view reacts to long click events. |
| `android:contextClickable` | boolean |  | Defines whether this view reacts to context click events. |
| `android:saveEnabled` | boolean |  | If false, no state will be saved for this view when it is being frozen. The default is true, allowing the view to be saved (however it also must have an ID assigned to it for its state to be saved). Setting this to false only disables the state for this view, not for its children which may still be saved. |
| `android:filterTouchesWhenObscured` | boolean |  | Specifies whether to filter touches when the view's window is obscured by another visible window. When set to true, the view will not receive touches whenever a toast, dialog or other window appears above the view's window. Refer to the android.view.View security documentation for more details. |
| `android:drawingCacheQuality` | enum | auto / low / high | Defines the quality of translucent drawing caches. This property is used only when the drawing cache is enabled and translucent. The default value is auto. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:keepScreenOn` | boolean |  | Controls whether the view's window should keep the screen on while visible. |
| `android:duplicateParentState` | boolean |  | When this attribute is set to true, the view gets its drawable state (focused, pressed, etc.) from its direct parent rather than from itself. |
| `android:minHeight` | dimension |  | Defines the minimum height of the view. It is not guaranteed the view will be able to achieve this minimum height (for example, if its parent layout constrains it with less available height). |
| `android:minWidth` | dimension |  | Defines the minimum width of the view. It is not guaranteed the view will be able to achieve this minimum width (for example, if its parent layout constrains it with less available width). |
| `android:soundEffectsEnabled` | boolean |  | Boolean that controls whether a view should have sound effects enabled for events such as clicking and touching. |
| `android:hapticFeedbackEnabled` | boolean |  | Boolean that controls whether a view should have haptic feedback enabled for events such as long presses. |
| `android:contentDescription` | string |  | Defines text that briefly describes content of the view. This property is used primarily for accessibility. Since some views do not have textual representation this attribute can be used for providing such. |
| `android:supplementalDescription` | string |  | Provides brief supplemental information for the view, such as the purpose of the view when that purpose is not conveyed within its textual representation. This property is used primarily for accessibility. @FlaggedApi("android.view.accessibility.supplemental_description") |
| `android:accessibilityTraversalBefore` | integer |  | Sets the id of a view that screen readers are requested to visit after this view. Requests that a screen-reader visits the content of this view before the content of the one it precedes. This does nothing if either view is not important for accessibility. android.view.View#setAccessibilityTraversalBefore(int) |
| `android:accessibilityTraversalAfter` | integer |  | Sets the id of a view that screen readers are requested to visit before this view. Requests that a screen-reader visits the content of the other view before the content of this one. This does nothing if either view is not important for accessibility. android.view.View#setAccessibilityTraversalAfter(int) |
| `android:onClick` | string |  | Name of the method in this View's context to invoke when the view is clicked. This name must correspond to a public method that takes exactly one parameter of type View. For instance, if you specify `android:onClick="sayHello"`, you must declare a `public void sayHello(View v)` method of your context (typically, your Activity). [已废弃] View actually traverses the Context hierarchy looking for the relevant method, which is fragile (an intermediate ContextWrapper adding a same-named method would change behavior) and restricts bytecode optimizers such as R8. Instead, use View.setOnClickListener. |
| `android:overScrollMode` | enum | always / ifContentScrolls / never | Defines over-scrolling behavior. This property is used only if the View is scrollable. Over-scrolling is the ability for the user to receive feedback when attempting to scroll beyond meaningful content. |
| `android:alpha` | float |  | alpha property of the view, as a value between 0 (completely transparent) and 1 (completely opaque). |
| `android:elevation` | dimension |  | base z depth of the view. |
| `android:translationX` | dimension |  | translation in x of the view. This value is added post-layout to the left property of the view, which is set by its layout. |
| `android:translationY` | dimension |  | translation in y of the view. This value is added post-layout to the top property of the view, which is set by its layout. |
| `android:translationZ` | dimension |  | translation in z of the view. This value is added to its elevation. |
| `android:transformPivotX` | dimension |  | x location of the pivot point around which the view will rotate and scale. This xml attribute sets the pivotX property of the View. |
| `android:transformPivotY` | dimension |  | y location of the pivot point around which the view will rotate and scale. This xml attribute sets the pivotY property of the View. |
| `android:rotation` | float |  | rotation of the view, in degrees. |
| `android:rotationX` | float |  | rotation of the view around the x axis, in degrees. |
| `android:rotationY` | float |  | rotation of the view around the y axis, in degrees. |
| `android:scaleX` | float |  | scale of the view in the x direction. |
| `android:scaleY` | float |  | scale of the view in the y direction. |
| `android:verticalScrollbarPosition` | enum | defaultPosition / left / right | Determines which side the vertical scroll bar should be placed on. |
| `android:layerType` | enum | none / software / hardware | Specifies the type of layer backing this view. The default value is none. Refer to android.view.View#setLayerType(int, android.graphics.Paint) for more information. |
| `android:layoutDirection` | enum | ltr / rtl / inherit / locale | Defines the direction of layout drawing. This typically is associated with writing direction of the language script used. The possible values are "ltr" for Left-to-Right, "rtl" for Right-to-Left, "locale", and "inherit" from parent view. If there is nothing to inherit, "locale" is used. "locale" falls back to "en-US". "ltr" is the direction used in "en-US". The default for this attribute is "inherit". |
| `android:textDirection` | integer | inherit / firstStrong / anyRtl / ltr / rtl / locale / firstStrongLtr / firstStrongRtl | Defines the direction of the text. |
| `android:textAlignment` | integer | inherit / gravity / textStart / textEnd / center / viewStart / viewEnd | Defines the alignment of the text. |
| `android:importantForAccessibility` | integer | auto / yes / no / noHideDescendants | Describes whether or not this view is important for accessibility. If it is important, the view fires accessibility events and is reported to accessibility services that query the screen. Note: While not recommended, an accessibility service may decide to ignore this attribute and operate on all views in the view tree. |
| `android:accessibilityDataSensitive` | integer | auto / yes / no | Describes whether this view should allow interactions from AccessibilityServices only if the service sets the isAccessibilityTool property. |
| `android:accessibilityLiveRegion` | integer | none / polite / assertive | Indicates to accessibility services whether the user should be notified when this view changes. |
| `android:labelFor` | reference |  | Specifies the id of a view for which this view serves as a label for accessibility purposes. For example, a TextView before an EditText in the UI usually specifies what information is contained in the EditText. Hence, the TextView is a label for the EditText. |
| `android:theme` |  |  | Specifies a theme override for a view. When a theme override is set, the view will be inflated using a android.content.Context themed with the specified resource. During XML inflation, any child views under the view with a theme override will inherit the themed context. |
| `android:transitionName` | string |  | Names a View such that it can be identified for Transitions. Names should be unique in the View hierarchy. |
| `android:nestedScrollingEnabled` | boolean |  | Specifies that this view should permit nested scrolling within a compatible ancestor view. |
| `android:stateListAnimator` | reference |  | Sets the state-based animator for the View. |
| `android:backgroundTint` | color |  | Tint to apply to the background. |
| `android:backgroundTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the background tint. |
| `android:outlineProvider` | enum | background / none / bounds / paddedBounds | ViewOutlineProvider used to determine the View's Outline. |
| `android:foreground` | reference\|color |  | Defines the drawable to draw over the content. This can be used as an overlay. The foreground drawable participates in the padding of the content if the gravity is set to fill. |
| `android:foregroundGravity` | flag | top / bottom / left / right / center_vertical / fill_vertical / center_horizontal / fill_horizontal / center / fill / clip_vertical / clip_horizontal | Defines the gravity to apply to the foreground drawable. The gravity defaults to fill. |
| `android:foregroundInsidePadding` | boolean |  | Defines whether the foreground drawable should be drawn inside the padding. This property is turned on by default. |
| `android:foregroundTint` | color |  | Tint to apply to the foreground. |
| `android:foregroundTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the foreground tint. |
| `android:scrollIndicators` | flag | none / top / bottom / left / right / start / end | Defines which scroll indicators should be displayed when the view can be scrolled. Multiple values may be combined using logical OR, for example "top\|bottom". |
| `android:pointerIcon` | enum | none / arrow / context_menu / hand / help / wait / cell / crosshair / text / vertical_text / alias / copy / no_drop / all_scroll / horizontal_double_arrow / vertical_double_arrow / top_right_diagonal_double_arrow / top_left_diagonal_double_arrow / zoom_in / zoom_out / grab / grabbing / handwriting |  |
| `android:forceHasOverlappingRendering` | boolean |  | Whether this view has elements that may overlap when drawn. See android.view.View#forceHasOverlappingRendering(boolean). |
| `android:tooltipText` | string |  | Defines text displayed in a small popup window on hover or long press. |
| `android:keyboardNavigationCluster` | boolean |  | Whether this view is a root of a keyboard navigation cluster. See android.view.View#setKeyboardNavigationCluster(boolean). |
| `android:__removed0` | boolean |  |  |
| `android:nextClusterForward` | reference |  | Defines the next keyboard navigation cluster. If the reference refers to a view that does not exist or is part of a hierarchy that is invisible, a java.lang.RuntimeException will result when the reference is accessed. |
| `android:__removed1` | reference |  |  |
| `android:focusedByDefault` | boolean |  | Whether this view is a default-focus view. Only one view per keyboard navigation cluster can have this attribute set to true. See android.view.View#setFocusedByDefault(boolean). |
| `android:defaultFocusHighlightEnabled` | boolean |  | Whether this View should use a default focus highlight when it gets focused but doesn't have android.R.attr#state_focused defined in its background. |
| `android:screenReaderFocusable` | boolean |  | Whether this view should be treated as a focusable unit by screen reader accessibility tools. See android.view.View#setScreenReaderFocusable(boolean). The default value, `false`, leaves the screen reader to consider other signals, such as focusability or the presence of text, to decide what it focus. |
| `android:accessibilityPaneTitle` | string |  | The title this view should present to accessibility as a pane title. See android.view.View#setAccessibilityPaneTitle(CharSequence) |
| `android:accessibilityHeading` | boolean |  | Whether or not this view is a heading for accessibility purposes. |
| `android:allowClickWhenDisabled` | boolean |  | Whether or not allow clicks on disabled view. |
| `android:outlineSpotShadowColor` | color |  | Sets the color of the spot shadow that is drawn when the view has a positive Z or elevation value. By default the shadow color is black. Generally, this color will be opaque so the intensity of the shadow is consistent between different views with different colors. The opacity of the final spot shadow is a function of the shadow caster height, the alpha channel of the outlineSpotShadowColor (typically opaque), and the android.R.attr#spotShadowAlpha theme attribute. |
| `android:outlineAmbientShadowColor` | color |  | Sets the color of the ambient shadow that is drawn when the view has a positive Z or elevation value. By default the shadow color is black. Generally, this color will be opaque so the intensity of the shadow is consistent between different views with different colors. The opacity of the final ambient shadow is a function of the shadow caster height, the alpha channel of the outlineAmbientShadowColor (typically opaque), and the android.R.attr#ambientShadowAlpha theme attribute. |
| `android:forceDarkAllowed` | boolean |  | Whether or not the force dark feature is allowed to be applied to this theme. Setting this to false will disable the auto-dark feature on everything this theme is applied to along with anything drawn by any children of views using this theme. Setting this to true will allow this view to be automatically made dark, however a value of 'true' will not override any 'false' value in its parent chain nor will it prevent any 'false' in any of its children. |
| `android:clipToOutline` | boolean |  | Whether the View's Outline should be used to clip the contents of the View. Only a single non-rectangular clip can be applied on a View at any time. Circular clips from a android.view.ViewAnimationUtils#createCircularReveal(View, int, int, float, float) circular reveal animation take priority over Outline clipping, and child Outline clipping takes priority over Outline clipping done by a parent. Note that this flag will only be respected if the View's Outline returns true from android.graphics.Outline#canClip(). |
| `android:preferKeepClear` | boolean |  | Sets a preference to keep the bounds of this view clear from floating windows above this view's window. This informs the system that the view is considered a vital area for the user and that ideally it should not be covered. Setting this is only appropriate for UI where the user would likely take action to uncover it. The system will try to respect this, but when not possible will ignore it. This is equivalent to android.view.View#setPreferKeepClear. |
| `android:autoHandwritingEnabled` | boolean |  | Whether or not the auto handwriting initiation is enabled in this View. For a view with an active android.view.inputmethod.InputConnection, if auto handwriting initiation is enabled, stylus movement within its view boundary will automatically trigger the handwriting mode. See android.view.View#setAutoHandwritingEnabled. The default value of this flag is configurable by the device manufacturer. |
| `android:handwritingBoundsOffsetLeft` | dimension |  | The amount of offset that is applied to the left edge of the view's stylus handwriting bounds, which by default is the view's visible bounds. This attribute is mainly used to enlarge the view's handwriting bounds for better user experience. Note that a positive offset means the bounds is extended outwards, and vice versa. See android.view.View#setHandwritingBoundsOffsets The default value is 10dp for android.widget.TextView and android.widget.EditText, and 0dp for other views. |
| `android:handwritingBoundsOffsetTop` | dimension |  | The amount of offset that is applied to the top edge of the view's stylus handwriting bounds, which by default is the view's visible bounds. This attribute is mainly used to enlarge the view's handwriting bounds for better user experience. Note that a positive offset means the bounds is extended outwards, and vice versa. See android.view.View#setHandwritingBoundsOffsets The default value is 40dp for android.widget.TextView and android.widget.EditText, and 0dp for other views. |
| `android:handwritingBoundsOffsetRight` | dimension |  | The amount of offset that is applied to the right edge of the view's stylus handwriting bounds, which by default is the view's visible bounds. This attribute is mainly used to enlarge the view's handwriting bounds for better user experience. Note that a positive offset means the bounds is extended outwards, and vice versa. See android.view.View#setHandwritingBoundsOffsets The default value is 10dp for android.widget.TextView and android.widget.EditText, and 0dp for other views. |
| `android:handwritingBoundsOffsetBottom` | dimension |  | The amount of offset that is applied to the bottom edge of the view's stylus handwriting bounds, which by default is the view's visible bounds. This attribute is mainly used to enlarge the view's handwriting bounds for better user experience. Note that a positive offset means the bounds is extended outwards, and vice versa. See android.view.View#setHandwritingBoundsOffsets The default value is 40dp for android.widget.TextView and android.widget.EditText, and 0dp for all other views. |
| `android:contentSensitivity` | enum | auto / sensitive / notSensitive | Sets whether this view renders sensitive content. @FlaggedApi("android.view.flags.sensitive_content_app_protection_api") |


**通用布局参数**：所有视图都必须声明 `android:layout_width` 与 `android:layout_height`；外边距类参数见 §2.2。


### 1.2 ViewGroup


所有布局容器的基类。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:animateLayoutChanges` | boolean |  | Defines whether changes in layout (caused by adding and removing items) should cause a LayoutTransition to run. When this flag is set to true, a default LayoutTransition object will be set on the ViewGroup container and default animations will run when these layout changes occur. |
| `android:clipChildren` | boolean |  | Defines whether a child is limited to draw inside of its bounds or not. This is useful with animations that scale the size of the children to more than 100% for instance. In such a case, this property should be set to false to allow the children to draw outside of their bounds. The default value of this property is true. |
| `android:clipToPadding` | boolean |  | Defines whether the ViewGroup will clip its children and resize (but not clip) any EdgeEffect to its padding, if padding is not zero. This property is set to true by default. |
| `android:layoutAnimation` | reference |  | Defines the layout animation to use the first time the ViewGroup is laid out. Layout animations can also be started manually after the first layout. |
| `android:animationCache` | boolean |  | Defines whether layout animations should create a drawing cache for their children. Enabling the animation cache consumes more memory and requires a longer initialization but provides better performance. The animation cache is enabled by default. |
| `android:persistentDrawingCache` | flag | none / animation / scrolling / all | Defines the persistence of the drawing cache. The drawing cache might be enabled by a ViewGroup for all its children in specific situations (for instance during a scrolling.) This property lets you persist the cache in memory after its initial usage. Persisting the cache consumes more memory but may prevent frequent garbage collection if the cache is created over and over again. By default the persistence is set to scrolling. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:alwaysDrawnWithCache` | boolean |  | Defines whether the ViewGroup should always draw its children using their drawing cache or not. The default value is true. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:addStatesFromChildren` | boolean |  | Sets whether this ViewGroup's drawable states also include its children's drawable states. This is used, for example, to make a group appear to be focused when its child EditText or button is focused. |
| `android:descendantFocusability` | enum | beforeDescendants / afterDescendants / blocksDescendants | Defines the relationship between the ViewGroup and its descendants when looking for a View to take focus. |
| `android:touchscreenBlocksFocus` | boolean |  | Set to true if this ViewGroup blocks focus in the presence of a touchscreen. |
| `android:splitMotionEvents` | boolean |  | Sets whether this ViewGroup should split MotionEvents to separate child views during touch event dispatch. If false (default prior to HONEYCOMB), touch events will be dispatched to the child view where the first pointer went down until the last pointer goes up. If true (default for HONEYCOMB and later), touch events may be dispatched to multiple children. MotionEvents for each pointer will be dispatched to the child view where the initial ACTION_DOWN event happened. See android.view.ViewGroup#setMotionEventSplittingEnabled(boolean) for more information. |
| `android:layoutMode` | enum | clipBounds / opticalBounds | Defines the layout mode of this ViewGroup. |
| `android:transitionGroup` | boolean |  | Sets whether or not this ViewGroup should be treated as a single entity when doing an Activity transition. Typically, the elements inside a ViewGroup are each transitioned from the scene individually. The default for a ViewGroup is false unless it has a background. See android.app.ActivityOptions#makeSceneTransitionAnimation(android.app.Activity, android.view.View, String) for more information. Corresponds to android.view.ViewGroup#setTransitionGroup(boolean). |


### 1.3 TextView


文本显示控件，Button/EditText/CheckBox 等的父类。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:bufferType` | enum | normal / spannable / editable | Determines the minimum type that getText() will return. The default is "normal". Note that EditText and LogTextBox always return Editable, even if you specify something less powerful here. |
| `android:text` | string |  | Text to display. |
| `android:hint` | string |  | Hint text to display when the text is empty. |
| `android:textColor` | reference\|color |  | Color of text (usually same as colorForeground). |
| `android:textColorHighlight` | reference\|color |  | Color of highlighted text. |
| `android:searchResultHighlightColor` | color |  | Color of search results highlight. This color is typically used when TextView/EditText shows search result in-app text search invoked with Ctrl+F. |
| `android:focusedSearchResultHighlightColor` | color |  | Color of focused search result highlight. This color is typically used when TextView/EditText shows search result in-app text search invoked with Ctrl+F. |
| `android:textColorHint` | reference\|color |  | Color of hint text (displayed when the field is empty). |
| `android:textAppearance` | reference |  | Default appearance of text: color, typeface, size, and style. |
| `android:textSize` | dimension |  | Size of text. Recommended dimension type for text is "sp" for scaled-pixels (example: 15sp). Supported values include the following: **px** Pixels **sp** Scaled pixels (scaled to relative pixel size on screen). See android.util.DisplayMetrics for more information. **pt** Points **dip** Device independent pixels. See android.util.DisplayMetrics for more information. |
| `android:textScaleX` | float |  | Sets the horizontal scaling factor for the text. |
| `android:typeface` | enum | normal / sans / serif / monospace | Default text typeface. |
| `android:textStyle` | flag | normal / bold / italic | Default text typeface style. |
| `android:textFontWeight` | integer |  | Weight for the font used in the TextView. |
| `android:fontFamily` | string |  | Default font family. |
| `android:textLocale` | string |  | Specifies the android.os.LocaleList for the text. May be a string value, which is a comma-separated language tag list, such as "ja-JP,zh-CN". When not specified or an empty string is given, it will fallback to the default one. android.os.LocaleList#forLanguageTags(String) |
| `android:textColorLink` | reference\|color |  | Color of link text (URLs). |
| `android:cursorVisible` | boolean |  | Makes the cursor visible (the default) or invisible. |
| `android:maxLines` | integer |  | Makes the TextView be at most this many lines tall. When used on an editable text, the `inputType` attribute's value must be combined with the `textMultiLine` flag for the maxLines attribute to apply. |
| `android:maxHeight` | dimension |  | An optional argument to supply a maximum height for this view. |
| `android:lines` | integer |  | Makes the TextView be exactly this many lines tall. |
| `android:height` | dimension |  | Makes the TextView be exactly this tall. You could get the same effect by specifying this number in the layout parameters. |
| `android:minLines` | integer |  | Makes the TextView be at least this many lines tall. When used on an editable text, the `inputType` attribute's value must be combined with the `textMultiLine` flag for the minLines attribute to apply. |
| `android:maxEms` | integer |  | Makes the TextView be at most this many ems wide. |
| `android:maxWidth` | dimension |  | An optional argument to supply a maximum width for this view. See {see android.widget.ImageView#setMaxWidth} for details. |
| `android:ems` | integer |  | Makes the TextView be exactly this many ems wide. |
| `android:width` | dimension |  | Makes the TextView be exactly this wide. You could get the same effect by specifying this number in the layout parameters. |
| `android:minEms` | integer |  | Makes the TextView be at least this many ems wide. |
| `android:gravity` | flag | top / bottom / left / right / center_vertical / fill_vertical / center_horizontal / fill_horizontal / center / fill / clip_vertical / clip_horizontal / start / end | Specifies how an object should position its content, on both the X and Y axes, within its own bounds. |
| `android:scrollHorizontally` | boolean |  | Whether the text is allowed to be wider than the view (and therefore can be scrolled horizontally). |
| `android:password` | boolean |  | Whether the characters of the field are displayed as password dots instead of themselves. [已废弃] Use inputType instead. |
| `android:singleLine` | boolean |  | Constrains the text to a single horizontally scrolling line instead of letting it wrap onto multiple lines, and advances focus instead of inserting a newline when you press the enter key. The default value is false (multi-line wrapped text mode) for non-editable text, but if you specify any value for inputType, the default is true (single-line input field mode). [已废弃] This attribute is deprecated. Use `maxLines` instead to change the layout of a static text, and use the `textMultiLine` flag in the inputType attribute instead for editable text views (if both singleLine and inputType are supplied, the inputType flags will override the value of singleLine). |
| `android:enabled` | boolean |  | Specifies whether the widget is enabled. The interpretation of the enabled state varies by subclass. For example, a non-enabled EditText prevents the user from editing the contained text, and a non-enabled Button prevents the user from tapping the button. The appearance of enabled and non-enabled widgets may differ, if the drawables referenced from evaluating state_enabled differ. |
| `android:selectAllOnFocus` | boolean |  | If the text is selectable, select it all when the view takes focus. |
| `android:includeFontPadding` | boolean |  | Leave enough room for ascenders and descenders instead of using the font ascent and descent strictly. (Normally true). |
| `android:maxLength` | integer |  | Set an input filter to constrain the text length to the specified number. |
| `android:shadowColor` | color |  | Place a blurred shadow of text underneath the text, drawn with the specified color. The text shadow produced does not interact with properties on View that are responsible for real time shadows, android.R.styleable#View_elevation elevation and android.R.styleable#View_translationZ translationZ. |
| `android:shadowDx` | float |  | Horizontal offset of the text shadow. |
| `android:shadowDy` | float |  | Vertical offset of the text shadow. |
| `android:shadowRadius` | float |  | Blur radius of the text shadow. |
| `android:autoLink` | flag | none / web / email / phone / map / all | Controls whether links such as urls and email addresses are automatically found and converted to clickable links. The default value is "none", disabling this feature. |
| `android:linksClickable` | boolean |  | If set to false, keeps the movement method from being set to the link movement method even if autoLink causes links to be found. |
| `android:numeric` | flag | integer / signed / decimal | If set, specifies that this TextView has a numeric input method. The default is false. [已废弃] Use inputType instead. |
| `android:digits` | string |  | If set, specifies that this TextView has a numeric input method and that these specific characters are the ones that it will accept. If this is set, numeric is implied to be true. The default is false. |
| `android:phoneNumber` | boolean |  | If set, specifies that this TextView has a phone number input method. The default is false. [已废弃] Use inputType instead. |
| `android:inputMethod` | string |  | If set, specifies that this TextView should use the specified input method (specified by fully-qualified class name). [已废弃] Use inputType instead. |
| `android:capitalize` | enum | none / sentences / words / characters | If set, specifies that this TextView has a textual input method and should automatically capitalize what the user types. The default is "none". [已废弃] Use inputType instead. |
| `android:autoText` | boolean |  | If set, specifies that this TextView has a textual input method and automatically corrects some common spelling errors. The default is "false". [已废弃] Use inputType instead. |
| `android:editable` | boolean |  | If set, specifies that this TextView has an input method. It will be a textual one unless it has otherwise been specified. For TextView, this is false by default. For EditText, it is true by default. [已废弃] Use inputType instead. |
| `android:freezesText` | boolean |  | If set, the text view will include its current complete text inside of its frozen icicle in addition to meta-data such as the current cursor position. By default this is disabled; it can be useful when the contents of a text view is not stored in a persistent place such as a content provider. For android.widget.EditText it is always enabled, regardless of the value of the attribute. |
| `android:ellipsize` | enum | none / start / middle / end / marquee | Where to ellipsize text. |
| `android:drawableTop` | reference\|color |  | The drawable to be drawn above the text. |
| `android:drawableBottom` | reference\|color |  | The drawable to be drawn below the text. |
| `android:drawableLeft` | reference\|color |  | The drawable to be drawn to the left of the text. |
| `android:drawableRight` | reference\|color |  | The drawable to be drawn to the right of the text. |
| `android:drawableStart` | reference\|color |  | The drawable to be drawn to the start of the text. |
| `android:drawableEnd` | reference\|color |  | The drawable to be drawn to the end of the text. |
| `android:drawablePadding` | dimension |  | The padding between the drawables and the text. |
| `android:drawableTint` | color |  | Tint to apply to the compound (left, top, etc.) drawables. |
| `android:drawableTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the compound (left, top, etc.) drawables tint. |
| `android:lineSpacingExtra` | dimension |  | Extra spacing between lines of text. The value will not be applied for the last line of text. |
| `android:lineSpacingMultiplier` | float |  | Extra spacing between lines of text, as a multiplier. The value will not be applied for the last line of text. |
| `android:lineHeight` | dimension |  | Explicit height between lines of text. If set, this will override the values set for lineSpacingExtra and lineSpacingMultiplier. |
| `android:firstBaselineToTopHeight` | dimension |  | Distance from the top of the TextView to the first text baseline. If set, this overrides the value set for paddingTop. |
| `android:lastBaselineToBottomHeight` | dimension |  | Distance from the bottom of the TextView to the last text baseline. If set, this overrides the value set for paddingBottom. |
| `android:marqueeRepeatLimit` | integer | marquee_forever | The number of times to repeat the marquee animation. Only applied if the TextView has marquee enabled. |
| `android:inputType` | flag | none / text / textCapCharacters / textCapWords / textCapSentences / textAutoCorrect / textAutoComplete / textMultiLine / textImeMultiLine / textNoSuggestions / textEnableTextConversionSuggestions / textUri / textEmailAddress / textEmailSubject / textShortMessage / textLongMessage / textPersonName / textPostalAddress / textPassword / textVisiblePassword / textWebEditText / textFilter / textPhonetic / textWebEmailAddress / textWebPassword / number / numberSigned / numberDecimal / numberPassword / phone / datetime / date / time | The type of data being placed in a text field, used to help an input method decide how to let the user enter text. The constants here correspond to those defined by android.text.InputType. Generally you can select a single value, though some can be combined together as indicated. Setting this attribute to anything besides none also implies that the text is editable. |
| `android:allowUndo` | boolean |  | Whether undo should be allowed for editable text. Defaults to true. |
| `android:imeOptions` | flag | normal / actionUnspecified / actionNone / actionGo / actionSearch / actionSend / actionNext / actionDone / actionPrevious / flagNoPersonalizedLearning / flagNoFullscreen / flagNavigatePrevious / flagNavigateNext / flagNoExtractUi / flagNoAccessoryAction / flagNoEnterAction / flagForceAscii | Additional features you can enable in an IME associated with an editor to improve the integration with your application. The constants here correspond to those defined by android.view.inputmethod.EditorInfo#imeOptions. |
| `android:privateImeOptions` | string |  | An addition content type description to supply to the input method attached to the text view, which is private to the implementation of the input method. This simply fills in the android.view.inputmethod.EditorInfo#privateImeOptions EditorInfo.privateImeOptions field when the input method is connected. |
| `android:imeActionLabel` | string |  | Supply a value for android.view.inputmethod.EditorInfo#actionLabel EditorInfo.actionLabel used when an input method is connected to the text view. |
| `android:imeActionId` | integer |  | Supply a value for android.view.inputmethod.EditorInfo#actionId EditorInfo.actionId used when an input method is connected to the text view. |
| `android:editorExtras` | reference |  | Reference to an android.R.styleable#InputExtras <input-extras> XML resource containing additional data to supply to an input method, which is private to the implementation of the input method. This simply fills in the android.view.inputmethod.EditorInfo#extras EditorInfo.extras field when the input method is connected. |
| `android:textSelectHandleLeft` | reference |  | Reference to a drawable that will be used to display a text selection anchor on the left side of a selection region. |
| `android:textSelectHandleRight` | reference |  | Reference to a drawable that will be used to display a text selection anchor on the right side of a selection region. |
| `android:textSelectHandle` | reference |  | Reference to a drawable that will be used to display a text selection anchor for positioning the cursor within text. |
| `android:textEditPasteWindowLayout` | reference |  | The layout of the view that is displayed on top of the cursor to paste inside a TextEdit field. |
| `android:textEditNoPasteWindowLayout` | reference |  | Variation of textEditPasteWindowLayout displayed when the clipboard is empty. |
| `android:textEditSidePasteWindowLayout` | reference |  | Used instead of textEditPasteWindowLayout when the window is moved on the side of the insertion cursor because it would be clipped if it were positioned on top. |
| `android:textEditSideNoPasteWindowLayout` | reference |  | Variation of textEditSidePasteWindowLayout displayed when the clipboard is empty. |
| `android:textEditSuggestionItemLayout` | reference |  | Layout of the TextView item that will populate the suggestion popup window. |
| `android:textEditSuggestionContainerLayout` | reference |  | Layout of the container of the suggestion popup window. |
| `android:textEditSuggestionHighlightStyle` | reference |  | Text appearance of the focused words to be replaced by suggested word. |
| `android:textCursorDrawable` | reference |  | Reference to a drawable that will be drawn under the insertion cursor. |
| `android:textIsSelectable` | boolean |  | Indicates that the content of a non-editable TextView can be selected. Default value is false. EditText content is always selectable. |
| `android:textAllCaps` | boolean |  | Present the text in ALL CAPS. This may use a small-caps form when available. |
| `android:elegantTextHeight` | boolean |  | Elegant text height, especially for less compacted complex script text. |
| `android:fallbackLineSpacing` | boolean |  | Whether to respect the ascent and descent of the fallback fonts that are used in displaying the text. When true, fallback fonts that end up getting used can increase the ascent and descent of the lines that they are used on. |
| `android:letterSpacing` | float |  | Text letter-spacing. |
| `android:fontFeatureSettings` | string |  | Font feature settings. |
| `android:fontVariationSettings` | string |  | Font variation settings. |
| `android:breakStrategy` | enum | simple / high_quality / balanced | Break strategy (control over paragraph layout). |
| `android:hyphenationFrequency` | enum | none / normal / full / normalFast / fullFast | Frequency of automatic hyphenation. |
| `android:lineBreakStyle` | enum | none / loose / normal / strict | Specifies the strictness of line-breaking rules applied within an element. |
| `android:lineBreakWordStyle` | enum | none / phrase | Specifies the phrase-based breaking opportunities. |
| `android:autoSizeTextType` | enum | none / uniform | Specify the type of auto-size. Note that this feature is not supported by EditText, works only for TextView. |
| `android:autoSizeStepGranularity` | dimension |  | Specify the auto-size step size if `autoSizeTextType` is set to `uniform`. The default is 1px. Overwrites `autoSizePresetSizes` if set. |
| `android:autoSizePresetSizes` |  |  | Resource array of dimensions to be used in conjunction with `autoSizeTextType` set to `uniform`. Overrides `autoSizeStepGranularity` if set. |
| `android:autoSizeMinTextSize` | dimension |  | The minimum text size constraint to be used when auto-sizing text. |
| `android:autoSizeMaxTextSize` | dimension |  | The maximum text size constraint to be used when auto-sizing text. |
| `android:justificationMode` | enum | none / inter_word / inter_character | Mode for justification. |
| `android:useBoundsForWidth` | boolean |  | Whether to use width of bounding box as a source of automatic line breaking and drawing. If this value is false, the TextView determines the View width, drawing offset and automatic line breaking based on total advances as text widths. By setting true, use glyph bound's as a source of text width. @FlaggedApi("com.android.text.flags.use_bounds_for_width") |
| `android:shiftDrawingOffsetForStartOverhang` | boolean |  | Whether to shift the drawing offset for prevent clipping start drawing offset. This value is ignored when the useBoundsForWidth attribute is false. If this value is false, the TextView draws text from the zero X coordinate. This is useful for aligning multiple TextViews vertically. If this value is true, the TextView shift the drawing offset not to clip the stroke in the region where the X coordinate is negative. @FlaggedApi("com.android.text.flags.use_bounds_for_width") |
| `android:useLocalePreferredLineHeightForMinimum` | boolean |  | Whether to use the locale preferred line height for the minimum line height. This flag is useful for preventing jitter of entering letters into empty EditText. The line height of the text is determined by the font files used for drawing text in a line. However, in case of the empty text case, the line height cannot be determined and the default line height: usually it is came from a font of Latin script. By making this attribute to true, the TextView/EditText uses a line height that is likely used for the locale associated with the widget. For example, if the system locale is Japanese, the height of the EditText will be adjusted to meet the height of the Japanese font even if the text is empty. The default value for EditText is true if targetSdkVersion is android.os.Build.VERSION_CODE#VANILLA_ICE_CREAM or later, otherwise false. For other TextViews, the default value is false. @FlaggedApi("com.android.text.flags.fix_line_height_for_locale") |


**布局参数（`ViewGroup_Layout`）**：`android:layout_width`、`android:layout_height`


**布局参数（`ViewGroup_MarginLayout`）**：`android:layout_width`、`android:layout_height`、`android:layout_margin`、`android:layout_marginLeft`、`android:layout_marginTop`、`android:layout_marginRight`、`android:layout_marginBottom`、`android:layout_marginStart`、`android:layout_marginEnd`、`android:layout_marginHorizontal`、`android:layout_marginVertical`


### 1.4 EditText


可编辑文本框。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:bufferType` | enum | normal / spannable / editable | Determines the minimum type that getText() will return. The default is "normal". Note that EditText and LogTextBox always return Editable, even if you specify something less powerful here. |
| `android:text` | string |  | Text to display. |
| `android:hint` | string |  | Hint text to display when the text is empty. |
| `android:textColor` | reference\|color |  | Color of text (usually same as colorForeground). |
| `android:textColorHighlight` | reference\|color |  | Color of highlighted text. |
| `android:searchResultHighlightColor` | color |  | Color of search results highlight. This color is typically used when TextView/EditText shows search result in-app text search invoked with Ctrl+F. |
| `android:focusedSearchResultHighlightColor` | color |  | Color of focused search result highlight. This color is typically used when TextView/EditText shows search result in-app text search invoked with Ctrl+F. |
| `android:textColorHint` | reference\|color |  | Color of hint text (displayed when the field is empty). |
| `android:textAppearance` | reference |  | Default appearance of text: color, typeface, size, and style. |
| `android:textSize` | dimension |  | Size of text. Recommended dimension type for text is "sp" for scaled-pixels (example: 15sp). Supported values include the following: **px** Pixels **sp** Scaled pixels (scaled to relative pixel size on screen). See android.util.DisplayMetrics for more information. **pt** Points **dip** Device independent pixels. See android.util.DisplayMetrics for more information. |
| `android:textScaleX` | float |  | Sets the horizontal scaling factor for the text. |
| `android:typeface` | enum | normal / sans / serif / monospace | Default text typeface. |
| `android:textStyle` | flag | normal / bold / italic | Default text typeface style. |
| `android:textFontWeight` | integer |  | Weight for the font used in the TextView. |
| `android:fontFamily` | string |  | Default font family. |
| `android:textLocale` | string |  | Specifies the android.os.LocaleList for the text. May be a string value, which is a comma-separated language tag list, such as "ja-JP,zh-CN". When not specified or an empty string is given, it will fallback to the default one. android.os.LocaleList#forLanguageTags(String) |
| `android:textColorLink` | reference\|color |  | Color of link text (URLs). |
| `android:cursorVisible` | boolean |  | Makes the cursor visible (the default) or invisible. |
| `android:maxLines` | integer |  | Makes the TextView be at most this many lines tall. When used on an editable text, the `inputType` attribute's value must be combined with the `textMultiLine` flag for the maxLines attribute to apply. |
| `android:maxHeight` | dimension |  | An optional argument to supply a maximum height for this view. |
| `android:lines` | integer |  | Makes the TextView be exactly this many lines tall. |
| `android:height` | dimension |  | Makes the TextView be exactly this tall. You could get the same effect by specifying this number in the layout parameters. |
| `android:minLines` | integer |  | Makes the TextView be at least this many lines tall. When used on an editable text, the `inputType` attribute's value must be combined with the `textMultiLine` flag for the minLines attribute to apply. |
| `android:maxEms` | integer |  | Makes the TextView be at most this many ems wide. |
| `android:maxWidth` | dimension |  | An optional argument to supply a maximum width for this view. See {see android.widget.ImageView#setMaxWidth} for details. |
| `android:ems` | integer |  | Makes the TextView be exactly this many ems wide. |
| `android:width` | dimension |  | Makes the TextView be exactly this wide. You could get the same effect by specifying this number in the layout parameters. |
| `android:minEms` | integer |  | Makes the TextView be at least this many ems wide. |
| `android:gravity` | flag | top / bottom / left / right / center_vertical / fill_vertical / center_horizontal / fill_horizontal / center / fill / clip_vertical / clip_horizontal / start / end | Specifies how an object should position its content, on both the X and Y axes, within its own bounds. |
| `android:scrollHorizontally` | boolean |  | Whether the text is allowed to be wider than the view (and therefore can be scrolled horizontally). |
| `android:password` | boolean |  | Whether the characters of the field are displayed as password dots instead of themselves. [已废弃] Use inputType instead. |
| `android:singleLine` | boolean |  | Constrains the text to a single horizontally scrolling line instead of letting it wrap onto multiple lines, and advances focus instead of inserting a newline when you press the enter key. The default value is false (multi-line wrapped text mode) for non-editable text, but if you specify any value for inputType, the default is true (single-line input field mode). [已废弃] This attribute is deprecated. Use `maxLines` instead to change the layout of a static text, and use the `textMultiLine` flag in the inputType attribute instead for editable text views (if both singleLine and inputType are supplied, the inputType flags will override the value of singleLine). |
| `android:enabled` | boolean |  | Specifies whether the widget is enabled. The interpretation of the enabled state varies by subclass. For example, a non-enabled EditText prevents the user from editing the contained text, and a non-enabled Button prevents the user from tapping the button. The appearance of enabled and non-enabled widgets may differ, if the drawables referenced from evaluating state_enabled differ. |
| `android:selectAllOnFocus` | boolean |  | If the text is selectable, select it all when the view takes focus. |
| `android:includeFontPadding` | boolean |  | Leave enough room for ascenders and descenders instead of using the font ascent and descent strictly. (Normally true). |
| `android:maxLength` | integer |  | Set an input filter to constrain the text length to the specified number. |
| `android:shadowColor` | color |  | Place a blurred shadow of text underneath the text, drawn with the specified color. The text shadow produced does not interact with properties on View that are responsible for real time shadows, android.R.styleable#View_elevation elevation and android.R.styleable#View_translationZ translationZ. |
| `android:shadowDx` | float |  | Horizontal offset of the text shadow. |
| `android:shadowDy` | float |  | Vertical offset of the text shadow. |
| `android:shadowRadius` | float |  | Blur radius of the text shadow. |
| `android:autoLink` | flag | none / web / email / phone / map / all | Controls whether links such as urls and email addresses are automatically found and converted to clickable links. The default value is "none", disabling this feature. |
| `android:linksClickable` | boolean |  | If set to false, keeps the movement method from being set to the link movement method even if autoLink causes links to be found. |
| `android:numeric` | flag | integer / signed / decimal | If set, specifies that this TextView has a numeric input method. The default is false. [已废弃] Use inputType instead. |
| `android:digits` | string |  | If set, specifies that this TextView has a numeric input method and that these specific characters are the ones that it will accept. If this is set, numeric is implied to be true. The default is false. |
| `android:phoneNumber` | boolean |  | If set, specifies that this TextView has a phone number input method. The default is false. [已废弃] Use inputType instead. |
| `android:inputMethod` | string |  | If set, specifies that this TextView should use the specified input method (specified by fully-qualified class name). [已废弃] Use inputType instead. |
| `android:capitalize` | enum | none / sentences / words / characters | If set, specifies that this TextView has a textual input method and should automatically capitalize what the user types. The default is "none". [已废弃] Use inputType instead. |
| `android:autoText` | boolean |  | If set, specifies that this TextView has a textual input method and automatically corrects some common spelling errors. The default is "false". [已废弃] Use inputType instead. |
| `android:editable` | boolean |  | If set, specifies that this TextView has an input method. It will be a textual one unless it has otherwise been specified. For TextView, this is false by default. For EditText, it is true by default. [已废弃] Use inputType instead. |
| `android:freezesText` | boolean |  | If set, the text view will include its current complete text inside of its frozen icicle in addition to meta-data such as the current cursor position. By default this is disabled; it can be useful when the contents of a text view is not stored in a persistent place such as a content provider. For android.widget.EditText it is always enabled, regardless of the value of the attribute. |
| `android:ellipsize` | enum | none / start / middle / end / marquee | Where to ellipsize text. |
| `android:drawableTop` | reference\|color |  | The drawable to be drawn above the text. |
| `android:drawableBottom` | reference\|color |  | The drawable to be drawn below the text. |
| `android:drawableLeft` | reference\|color |  | The drawable to be drawn to the left of the text. |
| `android:drawableRight` | reference\|color |  | The drawable to be drawn to the right of the text. |
| `android:drawableStart` | reference\|color |  | The drawable to be drawn to the start of the text. |
| `android:drawableEnd` | reference\|color |  | The drawable to be drawn to the end of the text. |
| `android:drawablePadding` | dimension |  | The padding between the drawables and the text. |
| `android:drawableTint` | color |  | Tint to apply to the compound (left, top, etc.) drawables. |
| `android:drawableTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the compound (left, top, etc.) drawables tint. |
| `android:lineSpacingExtra` | dimension |  | Extra spacing between lines of text. The value will not be applied for the last line of text. |
| `android:lineSpacingMultiplier` | float |  | Extra spacing between lines of text, as a multiplier. The value will not be applied for the last line of text. |
| `android:lineHeight` | dimension |  | Explicit height between lines of text. If set, this will override the values set for lineSpacingExtra and lineSpacingMultiplier. |
| `android:firstBaselineToTopHeight` | dimension |  | Distance from the top of the TextView to the first text baseline. If set, this overrides the value set for paddingTop. |
| `android:lastBaselineToBottomHeight` | dimension |  | Distance from the bottom of the TextView to the last text baseline. If set, this overrides the value set for paddingBottom. |
| `android:marqueeRepeatLimit` | integer | marquee_forever | The number of times to repeat the marquee animation. Only applied if the TextView has marquee enabled. |
| `android:inputType` | flag | none / text / textCapCharacters / textCapWords / textCapSentences / textAutoCorrect / textAutoComplete / textMultiLine / textImeMultiLine / textNoSuggestions / textEnableTextConversionSuggestions / textUri / textEmailAddress / textEmailSubject / textShortMessage / textLongMessage / textPersonName / textPostalAddress / textPassword / textVisiblePassword / textWebEditText / textFilter / textPhonetic / textWebEmailAddress / textWebPassword / number / numberSigned / numberDecimal / numberPassword / phone / datetime / date / time | The type of data being placed in a text field, used to help an input method decide how to let the user enter text. The constants here correspond to those defined by android.text.InputType. Generally you can select a single value, though some can be combined together as indicated. Setting this attribute to anything besides none also implies that the text is editable. |
| `android:allowUndo` | boolean |  | Whether undo should be allowed for editable text. Defaults to true. |
| `android:imeOptions` | flag | normal / actionUnspecified / actionNone / actionGo / actionSearch / actionSend / actionNext / actionDone / actionPrevious / flagNoPersonalizedLearning / flagNoFullscreen / flagNavigatePrevious / flagNavigateNext / flagNoExtractUi / flagNoAccessoryAction / flagNoEnterAction / flagForceAscii | Additional features you can enable in an IME associated with an editor to improve the integration with your application. The constants here correspond to those defined by android.view.inputmethod.EditorInfo#imeOptions. |
| `android:privateImeOptions` | string |  | An addition content type description to supply to the input method attached to the text view, which is private to the implementation of the input method. This simply fills in the android.view.inputmethod.EditorInfo#privateImeOptions EditorInfo.privateImeOptions field when the input method is connected. |
| `android:imeActionLabel` | string |  | Supply a value for android.view.inputmethod.EditorInfo#actionLabel EditorInfo.actionLabel used when an input method is connected to the text view. |
| `android:imeActionId` | integer |  | Supply a value for android.view.inputmethod.EditorInfo#actionId EditorInfo.actionId used when an input method is connected to the text view. |
| `android:editorExtras` | reference |  | Reference to an android.R.styleable#InputExtras <input-extras> XML resource containing additional data to supply to an input method, which is private to the implementation of the input method. This simply fills in the android.view.inputmethod.EditorInfo#extras EditorInfo.extras field when the input method is connected. |
| `android:textSelectHandleLeft` | reference |  | Reference to a drawable that will be used to display a text selection anchor on the left side of a selection region. |
| `android:textSelectHandleRight` | reference |  | Reference to a drawable that will be used to display a text selection anchor on the right side of a selection region. |
| `android:textSelectHandle` | reference |  | Reference to a drawable that will be used to display a text selection anchor for positioning the cursor within text. |
| `android:textEditPasteWindowLayout` | reference |  | The layout of the view that is displayed on top of the cursor to paste inside a TextEdit field. |
| `android:textEditNoPasteWindowLayout` | reference |  | Variation of textEditPasteWindowLayout displayed when the clipboard is empty. |
| `android:textEditSidePasteWindowLayout` | reference |  | Used instead of textEditPasteWindowLayout when the window is moved on the side of the insertion cursor because it would be clipped if it were positioned on top. |
| `android:textEditSideNoPasteWindowLayout` | reference |  | Variation of textEditSidePasteWindowLayout displayed when the clipboard is empty. |
| `android:textEditSuggestionItemLayout` | reference |  | Layout of the TextView item that will populate the suggestion popup window. |
| `android:textEditSuggestionContainerLayout` | reference |  | Layout of the container of the suggestion popup window. |
| `android:textEditSuggestionHighlightStyle` | reference |  | Text appearance of the focused words to be replaced by suggested word. |
| `android:textCursorDrawable` | reference |  | Reference to a drawable that will be drawn under the insertion cursor. |
| `android:textIsSelectable` | boolean |  | Indicates that the content of a non-editable TextView can be selected. Default value is false. EditText content is always selectable. |
| `android:textAllCaps` | boolean |  | Present the text in ALL CAPS. This may use a small-caps form when available. |
| `android:elegantTextHeight` | boolean |  | Elegant text height, especially for less compacted complex script text. |
| `android:fallbackLineSpacing` | boolean |  | Whether to respect the ascent and descent of the fallback fonts that are used in displaying the text. When true, fallback fonts that end up getting used can increase the ascent and descent of the lines that they are used on. |
| `android:letterSpacing` | float |  | Text letter-spacing. |
| `android:fontFeatureSettings` | string |  | Font feature settings. |
| `android:fontVariationSettings` | string |  | Font variation settings. |
| `android:breakStrategy` | enum | simple / high_quality / balanced | Break strategy (control over paragraph layout). |
| `android:hyphenationFrequency` | enum | none / normal / full / normalFast / fullFast | Frequency of automatic hyphenation. |
| `android:lineBreakStyle` | enum | none / loose / normal / strict | Specifies the strictness of line-breaking rules applied within an element. |
| `android:lineBreakWordStyle` | enum | none / phrase | Specifies the phrase-based breaking opportunities. |
| `android:autoSizeTextType` | enum | none / uniform | Specify the type of auto-size. Note that this feature is not supported by EditText, works only for TextView. |
| `android:autoSizeStepGranularity` | dimension |  | Specify the auto-size step size if `autoSizeTextType` is set to `uniform`. The default is 1px. Overwrites `autoSizePresetSizes` if set. |
| `android:autoSizePresetSizes` |  |  | Resource array of dimensions to be used in conjunction with `autoSizeTextType` set to `uniform`. Overrides `autoSizeStepGranularity` if set. |
| `android:autoSizeMinTextSize` | dimension |  | The minimum text size constraint to be used when auto-sizing text. |
| `android:autoSizeMaxTextSize` | dimension |  | The maximum text size constraint to be used when auto-sizing text. |
| `android:justificationMode` | enum | none / inter_word / inter_character | Mode for justification. |
| `android:useBoundsForWidth` | boolean |  | Whether to use width of bounding box as a source of automatic line breaking and drawing. If this value is false, the TextView determines the View width, drawing offset and automatic line breaking based on total advances as text widths. By setting true, use glyph bound's as a source of text width. @FlaggedApi("com.android.text.flags.use_bounds_for_width") |
| `android:shiftDrawingOffsetForStartOverhang` | boolean |  | Whether to shift the drawing offset for prevent clipping start drawing offset. This value is ignored when the useBoundsForWidth attribute is false. If this value is false, the TextView draws text from the zero X coordinate. This is useful for aligning multiple TextViews vertically. If this value is true, the TextView shift the drawing offset not to clip the stroke in the region where the X coordinate is negative. @FlaggedApi("com.android.text.flags.use_bounds_for_width") |
| `android:useLocalePreferredLineHeightForMinimum` | boolean |  | Whether to use the locale preferred line height for the minimum line height. This flag is useful for preventing jitter of entering letters into empty EditText. The line height of the text is determined by the font files used for drawing text in a line. However, in case of the empty text case, the line height cannot be determined and the default line height: usually it is came from a font of Latin script. By making this attribute to true, the TextView/EditText uses a line height that is likely used for the locale associated with the widget. For example, if the system locale is Japanese, the height of the EditText will be adjusted to meet the height of the Japanese font even if the text is empty. The default value for EditText is true if targetSdkVersion is android.os.Build.VERSION_CODE#VANILLA_ICE_CREAM or later, otherwise false. For other TextViews, the default value is false. @FlaggedApi("com.android.text.flags.fix_line_height_for_locale") |
| `android:enableTextStylingShortcuts` | boolean |  | Enables styling shortcuts, e.g. Ctrl+B for bold. This is off by default. |


**布局参数（`ViewGroup_Layout`）**：`android:layout_width`、`android:layout_height`


**布局参数（`ViewGroup_MarginLayout`）**：`android:layout_width`、`android:layout_height`、`android:layout_margin`、`android:layout_marginLeft`、`android:layout_marginTop`、`android:layout_marginRight`、`android:layout_marginBottom`、`android:layout_marginStart`、`android:layout_marginEnd`、`android:layout_marginHorizontal`、`android:layout_marginVertical`


### 1.5 AutoCompleteTextView


带自动补全的输入框。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:bufferType` | enum | normal / spannable / editable | Determines the minimum type that getText() will return. The default is "normal". Note that EditText and LogTextBox always return Editable, even if you specify something less powerful here. |
| `android:text` | string |  | Text to display. |
| `android:hint` | string |  | Hint text to display when the text is empty. |
| `android:textColor` | reference\|color |  | Color of text (usually same as colorForeground). |
| `android:textColorHighlight` | reference\|color |  | Color of highlighted text. |
| `android:searchResultHighlightColor` | color |  | Color of search results highlight. This color is typically used when TextView/EditText shows search result in-app text search invoked with Ctrl+F. |
| `android:focusedSearchResultHighlightColor` | color |  | Color of focused search result highlight. This color is typically used when TextView/EditText shows search result in-app text search invoked with Ctrl+F. |
| `android:textColorHint` | reference\|color |  | Color of hint text (displayed when the field is empty). |
| `android:textAppearance` | reference |  | Default appearance of text: color, typeface, size, and style. |
| `android:textSize` | dimension |  | Size of text. Recommended dimension type for text is "sp" for scaled-pixels (example: 15sp). Supported values include the following: **px** Pixels **sp** Scaled pixels (scaled to relative pixel size on screen). See android.util.DisplayMetrics for more information. **pt** Points **dip** Device independent pixels. See android.util.DisplayMetrics for more information. |
| `android:textScaleX` | float |  | Sets the horizontal scaling factor for the text. |
| `android:typeface` | enum | normal / sans / serif / monospace | Default text typeface. |
| `android:textStyle` | flag | normal / bold / italic | Default text typeface style. |
| `android:textFontWeight` | integer |  | Weight for the font used in the TextView. |
| `android:fontFamily` | string |  | Default font family. |
| `android:textLocale` | string |  | Specifies the android.os.LocaleList for the text. May be a string value, which is a comma-separated language tag list, such as "ja-JP,zh-CN". When not specified or an empty string is given, it will fallback to the default one. android.os.LocaleList#forLanguageTags(String) |
| `android:textColorLink` | reference\|color |  | Color of link text (URLs). |
| `android:cursorVisible` | boolean |  | Makes the cursor visible (the default) or invisible. |
| `android:maxLines` | integer |  | Makes the TextView be at most this many lines tall. When used on an editable text, the `inputType` attribute's value must be combined with the `textMultiLine` flag for the maxLines attribute to apply. |
| `android:maxHeight` | dimension |  | An optional argument to supply a maximum height for this view. |
| `android:lines` | integer |  | Makes the TextView be exactly this many lines tall. |
| `android:height` | dimension |  | Makes the TextView be exactly this tall. You could get the same effect by specifying this number in the layout parameters. |
| `android:minLines` | integer |  | Makes the TextView be at least this many lines tall. When used on an editable text, the `inputType` attribute's value must be combined with the `textMultiLine` flag for the minLines attribute to apply. |
| `android:maxEms` | integer |  | Makes the TextView be at most this many ems wide. |
| `android:maxWidth` | dimension |  | An optional argument to supply a maximum width for this view. See {see android.widget.ImageView#setMaxWidth} for details. |
| `android:ems` | integer |  | Makes the TextView be exactly this many ems wide. |
| `android:width` | dimension |  | Makes the TextView be exactly this wide. You could get the same effect by specifying this number in the layout parameters. |
| `android:minEms` | integer |  | Makes the TextView be at least this many ems wide. |
| `android:gravity` | flag | top / bottom / left / right / center_vertical / fill_vertical / center_horizontal / fill_horizontal / center / fill / clip_vertical / clip_horizontal / start / end | Specifies how an object should position its content, on both the X and Y axes, within its own bounds. |
| `android:scrollHorizontally` | boolean |  | Whether the text is allowed to be wider than the view (and therefore can be scrolled horizontally). |
| `android:password` | boolean |  | Whether the characters of the field are displayed as password dots instead of themselves. [已废弃] Use inputType instead. |
| `android:singleLine` | boolean |  | Constrains the text to a single horizontally scrolling line instead of letting it wrap onto multiple lines, and advances focus instead of inserting a newline when you press the enter key. The default value is false (multi-line wrapped text mode) for non-editable text, but if you specify any value for inputType, the default is true (single-line input field mode). [已废弃] This attribute is deprecated. Use `maxLines` instead to change the layout of a static text, and use the `textMultiLine` flag in the inputType attribute instead for editable text views (if both singleLine and inputType are supplied, the inputType flags will override the value of singleLine). |
| `android:enabled` | boolean |  | Specifies whether the widget is enabled. The interpretation of the enabled state varies by subclass. For example, a non-enabled EditText prevents the user from editing the contained text, and a non-enabled Button prevents the user from tapping the button. The appearance of enabled and non-enabled widgets may differ, if the drawables referenced from evaluating state_enabled differ. |
| `android:selectAllOnFocus` | boolean |  | If the text is selectable, select it all when the view takes focus. |
| `android:includeFontPadding` | boolean |  | Leave enough room for ascenders and descenders instead of using the font ascent and descent strictly. (Normally true). |
| `android:maxLength` | integer |  | Set an input filter to constrain the text length to the specified number. |
| `android:shadowColor` | color |  | Place a blurred shadow of text underneath the text, drawn with the specified color. The text shadow produced does not interact with properties on View that are responsible for real time shadows, android.R.styleable#View_elevation elevation and android.R.styleable#View_translationZ translationZ. |
| `android:shadowDx` | float |  | Horizontal offset of the text shadow. |
| `android:shadowDy` | float |  | Vertical offset of the text shadow. |
| `android:shadowRadius` | float |  | Blur radius of the text shadow. |
| `android:autoLink` | flag | none / web / email / phone / map / all | Controls whether links such as urls and email addresses are automatically found and converted to clickable links. The default value is "none", disabling this feature. |
| `android:linksClickable` | boolean |  | If set to false, keeps the movement method from being set to the link movement method even if autoLink causes links to be found. |
| `android:numeric` | flag | integer / signed / decimal | If set, specifies that this TextView has a numeric input method. The default is false. [已废弃] Use inputType instead. |
| `android:digits` | string |  | If set, specifies that this TextView has a numeric input method and that these specific characters are the ones that it will accept. If this is set, numeric is implied to be true. The default is false. |
| `android:phoneNumber` | boolean |  | If set, specifies that this TextView has a phone number input method. The default is false. [已废弃] Use inputType instead. |
| `android:inputMethod` | string |  | If set, specifies that this TextView should use the specified input method (specified by fully-qualified class name). [已废弃] Use inputType instead. |
| `android:capitalize` | enum | none / sentences / words / characters | If set, specifies that this TextView has a textual input method and should automatically capitalize what the user types. The default is "none". [已废弃] Use inputType instead. |
| `android:autoText` | boolean |  | If set, specifies that this TextView has a textual input method and automatically corrects some common spelling errors. The default is "false". [已废弃] Use inputType instead. |
| `android:editable` | boolean |  | If set, specifies that this TextView has an input method. It will be a textual one unless it has otherwise been specified. For TextView, this is false by default. For EditText, it is true by default. [已废弃] Use inputType instead. |
| `android:freezesText` | boolean |  | If set, the text view will include its current complete text inside of its frozen icicle in addition to meta-data such as the current cursor position. By default this is disabled; it can be useful when the contents of a text view is not stored in a persistent place such as a content provider. For android.widget.EditText it is always enabled, regardless of the value of the attribute. |
| `android:ellipsize` | enum | none / start / middle / end / marquee | Where to ellipsize text. |
| `android:drawableTop` | reference\|color |  | The drawable to be drawn above the text. |
| `android:drawableBottom` | reference\|color |  | The drawable to be drawn below the text. |
| `android:drawableLeft` | reference\|color |  | The drawable to be drawn to the left of the text. |
| `android:drawableRight` | reference\|color |  | The drawable to be drawn to the right of the text. |
| `android:drawableStart` | reference\|color |  | The drawable to be drawn to the start of the text. |
| `android:drawableEnd` | reference\|color |  | The drawable to be drawn to the end of the text. |
| `android:drawablePadding` | dimension |  | The padding between the drawables and the text. |
| `android:drawableTint` | color |  | Tint to apply to the compound (left, top, etc.) drawables. |
| `android:drawableTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the compound (left, top, etc.) drawables tint. |
| `android:lineSpacingExtra` | dimension |  | Extra spacing between lines of text. The value will not be applied for the last line of text. |
| `android:lineSpacingMultiplier` | float |  | Extra spacing between lines of text, as a multiplier. The value will not be applied for the last line of text. |
| `android:lineHeight` | dimension |  | Explicit height between lines of text. If set, this will override the values set for lineSpacingExtra and lineSpacingMultiplier. |
| `android:firstBaselineToTopHeight` | dimension |  | Distance from the top of the TextView to the first text baseline. If set, this overrides the value set for paddingTop. |
| `android:lastBaselineToBottomHeight` | dimension |  | Distance from the bottom of the TextView to the last text baseline. If set, this overrides the value set for paddingBottom. |
| `android:marqueeRepeatLimit` | integer | marquee_forever | The number of times to repeat the marquee animation. Only applied if the TextView has marquee enabled. |
| `android:inputType` | flag | none / text / textCapCharacters / textCapWords / textCapSentences / textAutoCorrect / textAutoComplete / textMultiLine / textImeMultiLine / textNoSuggestions / textEnableTextConversionSuggestions / textUri / textEmailAddress / textEmailSubject / textShortMessage / textLongMessage / textPersonName / textPostalAddress / textPassword / textVisiblePassword / textWebEditText / textFilter / textPhonetic / textWebEmailAddress / textWebPassword / number / numberSigned / numberDecimal / numberPassword / phone / datetime / date / time | The type of data being placed in a text field, used to help an input method decide how to let the user enter text. The constants here correspond to those defined by android.text.InputType. Generally you can select a single value, though some can be combined together as indicated. Setting this attribute to anything besides none also implies that the text is editable. |
| `android:allowUndo` | boolean |  | Whether undo should be allowed for editable text. Defaults to true. |
| `android:imeOptions` | flag | normal / actionUnspecified / actionNone / actionGo / actionSearch / actionSend / actionNext / actionDone / actionPrevious / flagNoPersonalizedLearning / flagNoFullscreen / flagNavigatePrevious / flagNavigateNext / flagNoExtractUi / flagNoAccessoryAction / flagNoEnterAction / flagForceAscii | Additional features you can enable in an IME associated with an editor to improve the integration with your application. The constants here correspond to those defined by android.view.inputmethod.EditorInfo#imeOptions. |
| `android:privateImeOptions` | string |  | An addition content type description to supply to the input method attached to the text view, which is private to the implementation of the input method. This simply fills in the android.view.inputmethod.EditorInfo#privateImeOptions EditorInfo.privateImeOptions field when the input method is connected. |
| `android:imeActionLabel` | string |  | Supply a value for android.view.inputmethod.EditorInfo#actionLabel EditorInfo.actionLabel used when an input method is connected to the text view. |
| `android:imeActionId` | integer |  | Supply a value for android.view.inputmethod.EditorInfo#actionId EditorInfo.actionId used when an input method is connected to the text view. |
| `android:editorExtras` | reference |  | Reference to an android.R.styleable#InputExtras <input-extras> XML resource containing additional data to supply to an input method, which is private to the implementation of the input method. This simply fills in the android.view.inputmethod.EditorInfo#extras EditorInfo.extras field when the input method is connected. |
| `android:textSelectHandleLeft` | reference |  | Reference to a drawable that will be used to display a text selection anchor on the left side of a selection region. |
| `android:textSelectHandleRight` | reference |  | Reference to a drawable that will be used to display a text selection anchor on the right side of a selection region. |
| `android:textSelectHandle` | reference |  | Reference to a drawable that will be used to display a text selection anchor for positioning the cursor within text. |
| `android:textEditPasteWindowLayout` | reference |  | The layout of the view that is displayed on top of the cursor to paste inside a TextEdit field. |
| `android:textEditNoPasteWindowLayout` | reference |  | Variation of textEditPasteWindowLayout displayed when the clipboard is empty. |
| `android:textEditSidePasteWindowLayout` | reference |  | Used instead of textEditPasteWindowLayout when the window is moved on the side of the insertion cursor because it would be clipped if it were positioned on top. |
| `android:textEditSideNoPasteWindowLayout` | reference |  | Variation of textEditSidePasteWindowLayout displayed when the clipboard is empty. |
| `android:textEditSuggestionItemLayout` | reference |  | Layout of the TextView item that will populate the suggestion popup window. |
| `android:textEditSuggestionContainerLayout` | reference |  | Layout of the container of the suggestion popup window. |
| `android:textEditSuggestionHighlightStyle` | reference |  | Text appearance of the focused words to be replaced by suggested word. |
| `android:textCursorDrawable` | reference |  | Reference to a drawable that will be drawn under the insertion cursor. |
| `android:textIsSelectable` | boolean |  | Indicates that the content of a non-editable TextView can be selected. Default value is false. EditText content is always selectable. |
| `android:textAllCaps` | boolean |  | Present the text in ALL CAPS. This may use a small-caps form when available. |
| `android:elegantTextHeight` | boolean |  | Elegant text height, especially for less compacted complex script text. |
| `android:fallbackLineSpacing` | boolean |  | Whether to respect the ascent and descent of the fallback fonts that are used in displaying the text. When true, fallback fonts that end up getting used can increase the ascent and descent of the lines that they are used on. |
| `android:letterSpacing` | float |  | Text letter-spacing. |
| `android:fontFeatureSettings` | string |  | Font feature settings. |
| `android:fontVariationSettings` | string |  | Font variation settings. |
| `android:breakStrategy` | enum | simple / high_quality / balanced | Break strategy (control over paragraph layout). |
| `android:hyphenationFrequency` | enum | none / normal / full / normalFast / fullFast | Frequency of automatic hyphenation. |
| `android:lineBreakStyle` | enum | none / loose / normal / strict | Specifies the strictness of line-breaking rules applied within an element. |
| `android:lineBreakWordStyle` | enum | none / phrase | Specifies the phrase-based breaking opportunities. |
| `android:autoSizeTextType` | enum | none / uniform | Specify the type of auto-size. Note that this feature is not supported by EditText, works only for TextView. |
| `android:autoSizeStepGranularity` | dimension |  | Specify the auto-size step size if `autoSizeTextType` is set to `uniform`. The default is 1px. Overwrites `autoSizePresetSizes` if set. |
| `android:autoSizePresetSizes` |  |  | Resource array of dimensions to be used in conjunction with `autoSizeTextType` set to `uniform`. Overrides `autoSizeStepGranularity` if set. |
| `android:autoSizeMinTextSize` | dimension |  | The minimum text size constraint to be used when auto-sizing text. |
| `android:autoSizeMaxTextSize` | dimension |  | The maximum text size constraint to be used when auto-sizing text. |
| `android:justificationMode` | enum | none / inter_word / inter_character | Mode for justification. |
| `android:useBoundsForWidth` | boolean |  | Whether to use width of bounding box as a source of automatic line breaking and drawing. If this value is false, the TextView determines the View width, drawing offset and automatic line breaking based on total advances as text widths. By setting true, use glyph bound's as a source of text width. @FlaggedApi("com.android.text.flags.use_bounds_for_width") |
| `android:shiftDrawingOffsetForStartOverhang` | boolean |  | Whether to shift the drawing offset for prevent clipping start drawing offset. This value is ignored when the useBoundsForWidth attribute is false. If this value is false, the TextView draws text from the zero X coordinate. This is useful for aligning multiple TextViews vertically. If this value is true, the TextView shift the drawing offset not to clip the stroke in the region where the X coordinate is negative. @FlaggedApi("com.android.text.flags.use_bounds_for_width") |
| `android:useLocalePreferredLineHeightForMinimum` | boolean |  | Whether to use the locale preferred line height for the minimum line height. This flag is useful for preventing jitter of entering letters into empty EditText. The line height of the text is determined by the font files used for drawing text in a line. However, in case of the empty text case, the line height cannot be determined and the default line height: usually it is came from a font of Latin script. By making this attribute to true, the TextView/EditText uses a line height that is likely used for the locale associated with the widget. For example, if the system locale is Japanese, the height of the EditText will be adjusted to meet the height of the Japanese font even if the text is empty. The default value for EditText is true if targetSdkVersion is android.os.Build.VERSION_CODE#VANILLA_ICE_CREAM or later, otherwise false. For other TextViews, the default value is false. @FlaggedApi("com.android.text.flags.fix_line_height_for_locale") |
| `android:enableTextStylingShortcuts` | boolean |  | Enables styling shortcuts, e.g. Ctrl+B for bold. This is off by default. |
| `android:completionHint` | string |  | Defines the hint displayed in the drop down menu. |
| `android:completionHintView` | reference |  | Defines the hint view displayed in the drop down menu. |
| `android:completionThreshold` | integer |  | Defines the number of characters that the user must type before completion suggestions are displayed in a drop down menu. |
| `android:dropDownSelector` | reference\|color |  | Selector in a drop down list. |
| `android:dropDownAnchor` | reference |  | View to anchor the auto-complete dropdown to. If not specified, the text view itself is used. |
| `android:dropDownWidth` | dimension | fill_parent / match_parent / wrap_content | Specifies the basic width of the dropdown. Its value may be a dimension (such as "12dip") for a constant width, fill_parent or match_parent to match the width of the screen, or wrap_content to match the width of the anchored view. |
| `android:dropDownHeight` | dimension | fill_parent / match_parent / wrap_content | Specifies the basic height of the dropdown. Its value may be a dimension (such as "12dip") for a constant height, fill_parent or match_parent to fill the height of the screen, or wrap_content to match the height of the content of the drop down. |
| `android:popupTheme` | reference |  | Theme to use for the completion popup window. |


### 1.6 Button


按钮。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:bufferType` | enum | normal / spannable / editable | Determines the minimum type that getText() will return. The default is "normal". Note that EditText and LogTextBox always return Editable, even if you specify something less powerful here. |
| `android:text` | string |  | Text to display. |
| `android:hint` | string |  | Hint text to display when the text is empty. |
| `android:textColor` | reference\|color |  | Color of text (usually same as colorForeground). |
| `android:textColorHighlight` | reference\|color |  | Color of highlighted text. |
| `android:searchResultHighlightColor` | color |  | Color of search results highlight. This color is typically used when TextView/EditText shows search result in-app text search invoked with Ctrl+F. |
| `android:focusedSearchResultHighlightColor` | color |  | Color of focused search result highlight. This color is typically used when TextView/EditText shows search result in-app text search invoked with Ctrl+F. |
| `android:textColorHint` | reference\|color |  | Color of hint text (displayed when the field is empty). |
| `android:textAppearance` | reference |  | Default appearance of text: color, typeface, size, and style. |
| `android:textSize` | dimension |  | Size of text. Recommended dimension type for text is "sp" for scaled-pixels (example: 15sp). Supported values include the following: **px** Pixels **sp** Scaled pixels (scaled to relative pixel size on screen). See android.util.DisplayMetrics for more information. **pt** Points **dip** Device independent pixels. See android.util.DisplayMetrics for more information. |
| `android:textScaleX` | float |  | Sets the horizontal scaling factor for the text. |
| `android:typeface` | enum | normal / sans / serif / monospace | Default text typeface. |
| `android:textStyle` | flag | normal / bold / italic | Default text typeface style. |
| `android:textFontWeight` | integer |  | Weight for the font used in the TextView. |
| `android:fontFamily` | string |  | Default font family. |
| `android:textLocale` | string |  | Specifies the android.os.LocaleList for the text. May be a string value, which is a comma-separated language tag list, such as "ja-JP,zh-CN". When not specified or an empty string is given, it will fallback to the default one. android.os.LocaleList#forLanguageTags(String) |
| `android:textColorLink` | reference\|color |  | Color of link text (URLs). |
| `android:cursorVisible` | boolean |  | Makes the cursor visible (the default) or invisible. |
| `android:maxLines` | integer |  | Makes the TextView be at most this many lines tall. When used on an editable text, the `inputType` attribute's value must be combined with the `textMultiLine` flag for the maxLines attribute to apply. |
| `android:maxHeight` | dimension |  | An optional argument to supply a maximum height for this view. |
| `android:lines` | integer |  | Makes the TextView be exactly this many lines tall. |
| `android:height` | dimension |  | Makes the TextView be exactly this tall. You could get the same effect by specifying this number in the layout parameters. |
| `android:minLines` | integer |  | Makes the TextView be at least this many lines tall. When used on an editable text, the `inputType` attribute's value must be combined with the `textMultiLine` flag for the minLines attribute to apply. |
| `android:maxEms` | integer |  | Makes the TextView be at most this many ems wide. |
| `android:maxWidth` | dimension |  | An optional argument to supply a maximum width for this view. See {see android.widget.ImageView#setMaxWidth} for details. |
| `android:ems` | integer |  | Makes the TextView be exactly this many ems wide. |
| `android:width` | dimension |  | Makes the TextView be exactly this wide. You could get the same effect by specifying this number in the layout parameters. |
| `android:minEms` | integer |  | Makes the TextView be at least this many ems wide. |
| `android:gravity` | flag | top / bottom / left / right / center_vertical / fill_vertical / center_horizontal / fill_horizontal / center / fill / clip_vertical / clip_horizontal / start / end | Specifies how an object should position its content, on both the X and Y axes, within its own bounds. |
| `android:scrollHorizontally` | boolean |  | Whether the text is allowed to be wider than the view (and therefore can be scrolled horizontally). |
| `android:password` | boolean |  | Whether the characters of the field are displayed as password dots instead of themselves. [已废弃] Use inputType instead. |
| `android:singleLine` | boolean |  | Constrains the text to a single horizontally scrolling line instead of letting it wrap onto multiple lines, and advances focus instead of inserting a newline when you press the enter key. The default value is false (multi-line wrapped text mode) for non-editable text, but if you specify any value for inputType, the default is true (single-line input field mode). [已废弃] This attribute is deprecated. Use `maxLines` instead to change the layout of a static text, and use the `textMultiLine` flag in the inputType attribute instead for editable text views (if both singleLine and inputType are supplied, the inputType flags will override the value of singleLine). |
| `android:enabled` | boolean |  | Specifies whether the widget is enabled. The interpretation of the enabled state varies by subclass. For example, a non-enabled EditText prevents the user from editing the contained text, and a non-enabled Button prevents the user from tapping the button. The appearance of enabled and non-enabled widgets may differ, if the drawables referenced from evaluating state_enabled differ. |
| `android:selectAllOnFocus` | boolean |  | If the text is selectable, select it all when the view takes focus. |
| `android:includeFontPadding` | boolean |  | Leave enough room for ascenders and descenders instead of using the font ascent and descent strictly. (Normally true). |
| `android:maxLength` | integer |  | Set an input filter to constrain the text length to the specified number. |
| `android:shadowColor` | color |  | Place a blurred shadow of text underneath the text, drawn with the specified color. The text shadow produced does not interact with properties on View that are responsible for real time shadows, android.R.styleable#View_elevation elevation and android.R.styleable#View_translationZ translationZ. |
| `android:shadowDx` | float |  | Horizontal offset of the text shadow. |
| `android:shadowDy` | float |  | Vertical offset of the text shadow. |
| `android:shadowRadius` | float |  | Blur radius of the text shadow. |
| `android:autoLink` | flag | none / web / email / phone / map / all | Controls whether links such as urls and email addresses are automatically found and converted to clickable links. The default value is "none", disabling this feature. |
| `android:linksClickable` | boolean |  | If set to false, keeps the movement method from being set to the link movement method even if autoLink causes links to be found. |
| `android:numeric` | flag | integer / signed / decimal | If set, specifies that this TextView has a numeric input method. The default is false. [已废弃] Use inputType instead. |
| `android:digits` | string |  | If set, specifies that this TextView has a numeric input method and that these specific characters are the ones that it will accept. If this is set, numeric is implied to be true. The default is false. |
| `android:phoneNumber` | boolean |  | If set, specifies that this TextView has a phone number input method. The default is false. [已废弃] Use inputType instead. |
| `android:inputMethod` | string |  | If set, specifies that this TextView should use the specified input method (specified by fully-qualified class name). [已废弃] Use inputType instead. |
| `android:capitalize` | enum | none / sentences / words / characters | If set, specifies that this TextView has a textual input method and should automatically capitalize what the user types. The default is "none". [已废弃] Use inputType instead. |
| `android:autoText` | boolean |  | If set, specifies that this TextView has a textual input method and automatically corrects some common spelling errors. The default is "false". [已废弃] Use inputType instead. |
| `android:editable` | boolean |  | If set, specifies that this TextView has an input method. It will be a textual one unless it has otherwise been specified. For TextView, this is false by default. For EditText, it is true by default. [已废弃] Use inputType instead. |
| `android:freezesText` | boolean |  | If set, the text view will include its current complete text inside of its frozen icicle in addition to meta-data such as the current cursor position. By default this is disabled; it can be useful when the contents of a text view is not stored in a persistent place such as a content provider. For android.widget.EditText it is always enabled, regardless of the value of the attribute. |
| `android:ellipsize` | enum | none / start / middle / end / marquee | Where to ellipsize text. |
| `android:drawableTop` | reference\|color |  | The drawable to be drawn above the text. |
| `android:drawableBottom` | reference\|color |  | The drawable to be drawn below the text. |
| `android:drawableLeft` | reference\|color |  | The drawable to be drawn to the left of the text. |
| `android:drawableRight` | reference\|color |  | The drawable to be drawn to the right of the text. |
| `android:drawableStart` | reference\|color |  | The drawable to be drawn to the start of the text. |
| `android:drawableEnd` | reference\|color |  | The drawable to be drawn to the end of the text. |
| `android:drawablePadding` | dimension |  | The padding between the drawables and the text. |
| `android:drawableTint` | color |  | Tint to apply to the compound (left, top, etc.) drawables. |
| `android:drawableTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the compound (left, top, etc.) drawables tint. |
| `android:lineSpacingExtra` | dimension |  | Extra spacing between lines of text. The value will not be applied for the last line of text. |
| `android:lineSpacingMultiplier` | float |  | Extra spacing between lines of text, as a multiplier. The value will not be applied for the last line of text. |
| `android:lineHeight` | dimension |  | Explicit height between lines of text. If set, this will override the values set for lineSpacingExtra and lineSpacingMultiplier. |
| `android:firstBaselineToTopHeight` | dimension |  | Distance from the top of the TextView to the first text baseline. If set, this overrides the value set for paddingTop. |
| `android:lastBaselineToBottomHeight` | dimension |  | Distance from the bottom of the TextView to the last text baseline. If set, this overrides the value set for paddingBottom. |
| `android:marqueeRepeatLimit` | integer | marquee_forever | The number of times to repeat the marquee animation. Only applied if the TextView has marquee enabled. |
| `android:inputType` | flag | none / text / textCapCharacters / textCapWords / textCapSentences / textAutoCorrect / textAutoComplete / textMultiLine / textImeMultiLine / textNoSuggestions / textEnableTextConversionSuggestions / textUri / textEmailAddress / textEmailSubject / textShortMessage / textLongMessage / textPersonName / textPostalAddress / textPassword / textVisiblePassword / textWebEditText / textFilter / textPhonetic / textWebEmailAddress / textWebPassword / number / numberSigned / numberDecimal / numberPassword / phone / datetime / date / time | The type of data being placed in a text field, used to help an input method decide how to let the user enter text. The constants here correspond to those defined by android.text.InputType. Generally you can select a single value, though some can be combined together as indicated. Setting this attribute to anything besides none also implies that the text is editable. |
| `android:allowUndo` | boolean |  | Whether undo should be allowed for editable text. Defaults to true. |
| `android:imeOptions` | flag | normal / actionUnspecified / actionNone / actionGo / actionSearch / actionSend / actionNext / actionDone / actionPrevious / flagNoPersonalizedLearning / flagNoFullscreen / flagNavigatePrevious / flagNavigateNext / flagNoExtractUi / flagNoAccessoryAction / flagNoEnterAction / flagForceAscii | Additional features you can enable in an IME associated with an editor to improve the integration with your application. The constants here correspond to those defined by android.view.inputmethod.EditorInfo#imeOptions. |
| `android:privateImeOptions` | string |  | An addition content type description to supply to the input method attached to the text view, which is private to the implementation of the input method. This simply fills in the android.view.inputmethod.EditorInfo#privateImeOptions EditorInfo.privateImeOptions field when the input method is connected. |
| `android:imeActionLabel` | string |  | Supply a value for android.view.inputmethod.EditorInfo#actionLabel EditorInfo.actionLabel used when an input method is connected to the text view. |
| `android:imeActionId` | integer |  | Supply a value for android.view.inputmethod.EditorInfo#actionId EditorInfo.actionId used when an input method is connected to the text view. |
| `android:editorExtras` | reference |  | Reference to an android.R.styleable#InputExtras <input-extras> XML resource containing additional data to supply to an input method, which is private to the implementation of the input method. This simply fills in the android.view.inputmethod.EditorInfo#extras EditorInfo.extras field when the input method is connected. |
| `android:textSelectHandleLeft` | reference |  | Reference to a drawable that will be used to display a text selection anchor on the left side of a selection region. |
| `android:textSelectHandleRight` | reference |  | Reference to a drawable that will be used to display a text selection anchor on the right side of a selection region. |
| `android:textSelectHandle` | reference |  | Reference to a drawable that will be used to display a text selection anchor for positioning the cursor within text. |
| `android:textEditPasteWindowLayout` | reference |  | The layout of the view that is displayed on top of the cursor to paste inside a TextEdit field. |
| `android:textEditNoPasteWindowLayout` | reference |  | Variation of textEditPasteWindowLayout displayed when the clipboard is empty. |
| `android:textEditSidePasteWindowLayout` | reference |  | Used instead of textEditPasteWindowLayout when the window is moved on the side of the insertion cursor because it would be clipped if it were positioned on top. |
| `android:textEditSideNoPasteWindowLayout` | reference |  | Variation of textEditSidePasteWindowLayout displayed when the clipboard is empty. |
| `android:textEditSuggestionItemLayout` | reference |  | Layout of the TextView item that will populate the suggestion popup window. |
| `android:textEditSuggestionContainerLayout` | reference |  | Layout of the container of the suggestion popup window. |
| `android:textEditSuggestionHighlightStyle` | reference |  | Text appearance of the focused words to be replaced by suggested word. |
| `android:textCursorDrawable` | reference |  | Reference to a drawable that will be drawn under the insertion cursor. |
| `android:textIsSelectable` | boolean |  | Indicates that the content of a non-editable TextView can be selected. Default value is false. EditText content is always selectable. |
| `android:textAllCaps` | boolean |  | Present the text in ALL CAPS. This may use a small-caps form when available. |
| `android:elegantTextHeight` | boolean |  | Elegant text height, especially for less compacted complex script text. |
| `android:fallbackLineSpacing` | boolean |  | Whether to respect the ascent and descent of the fallback fonts that are used in displaying the text. When true, fallback fonts that end up getting used can increase the ascent and descent of the lines that they are used on. |
| `android:letterSpacing` | float |  | Text letter-spacing. |
| `android:fontFeatureSettings` | string |  | Font feature settings. |
| `android:fontVariationSettings` | string |  | Font variation settings. |
| `android:breakStrategy` | enum | simple / high_quality / balanced | Break strategy (control over paragraph layout). |
| `android:hyphenationFrequency` | enum | none / normal / full / normalFast / fullFast | Frequency of automatic hyphenation. |
| `android:lineBreakStyle` | enum | none / loose / normal / strict | Specifies the strictness of line-breaking rules applied within an element. |
| `android:lineBreakWordStyle` | enum | none / phrase | Specifies the phrase-based breaking opportunities. |
| `android:autoSizeTextType` | enum | none / uniform | Specify the type of auto-size. Note that this feature is not supported by EditText, works only for TextView. |
| `android:autoSizeStepGranularity` | dimension |  | Specify the auto-size step size if `autoSizeTextType` is set to `uniform`. The default is 1px. Overwrites `autoSizePresetSizes` if set. |
| `android:autoSizePresetSizes` |  |  | Resource array of dimensions to be used in conjunction with `autoSizeTextType` set to `uniform`. Overrides `autoSizeStepGranularity` if set. |
| `android:autoSizeMinTextSize` | dimension |  | The minimum text size constraint to be used when auto-sizing text. |
| `android:autoSizeMaxTextSize` | dimension |  | The maximum text size constraint to be used when auto-sizing text. |
| `android:justificationMode` | enum | none / inter_word / inter_character | Mode for justification. |
| `android:useBoundsForWidth` | boolean |  | Whether to use width of bounding box as a source of automatic line breaking and drawing. If this value is false, the TextView determines the View width, drawing offset and automatic line breaking based on total advances as text widths. By setting true, use glyph bound's as a source of text width. @FlaggedApi("com.android.text.flags.use_bounds_for_width") |
| `android:shiftDrawingOffsetForStartOverhang` | boolean |  | Whether to shift the drawing offset for prevent clipping start drawing offset. This value is ignored when the useBoundsForWidth attribute is false. If this value is false, the TextView draws text from the zero X coordinate. This is useful for aligning multiple TextViews vertically. If this value is true, the TextView shift the drawing offset not to clip the stroke in the region where the X coordinate is negative. @FlaggedApi("com.android.text.flags.use_bounds_for_width") |
| `android:useLocalePreferredLineHeightForMinimum` | boolean |  | Whether to use the locale preferred line height for the minimum line height. This flag is useful for preventing jitter of entering letters into empty EditText. The line height of the text is determined by the font files used for drawing text in a line. However, in case of the empty text case, the line height cannot be determined and the default line height: usually it is came from a font of Latin script. By making this attribute to true, the TextView/EditText uses a line height that is likely used for the locale associated with the widget. For example, if the system locale is Japanese, the height of the EditText will be adjusted to meet the height of the Japanese font even if the text is empty. The default value for EditText is true if targetSdkVersion is android.os.Build.VERSION_CODE#VANILLA_ICE_CREAM or later, otherwise false. For other TextViews, the default value is false. @FlaggedApi("com.android.text.flags.fix_line_height_for_locale") |


**布局参数（`ViewGroup_Layout`）**：`android:layout_width`、`android:layout_height`


**布局参数（`ViewGroup_MarginLayout`）**：`android:layout_width`、`android:layout_height`、`android:layout_margin`、`android:layout_marginLeft`、`android:layout_marginTop`、`android:layout_marginRight`、`android:layout_marginBottom`、`android:layout_marginStart`、`android:layout_marginEnd`、`android:layout_marginHorizontal`、`android:layout_marginVertical`


### 1.7 CompoundButton


可勾选控件基类（CheckBox / RadioButton / Switch / ToggleButton）。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:bufferType` | enum | normal / spannable / editable | Determines the minimum type that getText() will return. The default is "normal". Note that EditText and LogTextBox always return Editable, even if you specify something less powerful here. |
| `android:text` | string |  | Text to display. |
| `android:hint` | string |  | Hint text to display when the text is empty. |
| `android:textColor` | reference\|color |  | Color of text (usually same as colorForeground). |
| `android:textColorHighlight` | reference\|color |  | Color of highlighted text. |
| `android:searchResultHighlightColor` | color |  | Color of search results highlight. This color is typically used when TextView/EditText shows search result in-app text search invoked with Ctrl+F. |
| `android:focusedSearchResultHighlightColor` | color |  | Color of focused search result highlight. This color is typically used when TextView/EditText shows search result in-app text search invoked with Ctrl+F. |
| `android:textColorHint` | reference\|color |  | Color of hint text (displayed when the field is empty). |
| `android:textAppearance` | reference |  | Default appearance of text: color, typeface, size, and style. |
| `android:textSize` | dimension |  | Size of text. Recommended dimension type for text is "sp" for scaled-pixels (example: 15sp). Supported values include the following: **px** Pixels **sp** Scaled pixels (scaled to relative pixel size on screen). See android.util.DisplayMetrics for more information. **pt** Points **dip** Device independent pixels. See android.util.DisplayMetrics for more information. |
| `android:textScaleX` | float |  | Sets the horizontal scaling factor for the text. |
| `android:typeface` | enum | normal / sans / serif / monospace | Default text typeface. |
| `android:textStyle` | flag | normal / bold / italic | Default text typeface style. |
| `android:textFontWeight` | integer |  | Weight for the font used in the TextView. |
| `android:fontFamily` | string |  | Default font family. |
| `android:textLocale` | string |  | Specifies the android.os.LocaleList for the text. May be a string value, which is a comma-separated language tag list, such as "ja-JP,zh-CN". When not specified or an empty string is given, it will fallback to the default one. android.os.LocaleList#forLanguageTags(String) |
| `android:textColorLink` | reference\|color |  | Color of link text (URLs). |
| `android:cursorVisible` | boolean |  | Makes the cursor visible (the default) or invisible. |
| `android:maxLines` | integer |  | Makes the TextView be at most this many lines tall. When used on an editable text, the `inputType` attribute's value must be combined with the `textMultiLine` flag for the maxLines attribute to apply. |
| `android:maxHeight` | dimension |  | An optional argument to supply a maximum height for this view. |
| `android:lines` | integer |  | Makes the TextView be exactly this many lines tall. |
| `android:height` | dimension |  | Makes the TextView be exactly this tall. You could get the same effect by specifying this number in the layout parameters. |
| `android:minLines` | integer |  | Makes the TextView be at least this many lines tall. When used on an editable text, the `inputType` attribute's value must be combined with the `textMultiLine` flag for the minLines attribute to apply. |
| `android:maxEms` | integer |  | Makes the TextView be at most this many ems wide. |
| `android:maxWidth` | dimension |  | An optional argument to supply a maximum width for this view. See {see android.widget.ImageView#setMaxWidth} for details. |
| `android:ems` | integer |  | Makes the TextView be exactly this many ems wide. |
| `android:width` | dimension |  | Makes the TextView be exactly this wide. You could get the same effect by specifying this number in the layout parameters. |
| `android:minEms` | integer |  | Makes the TextView be at least this many ems wide. |
| `android:gravity` | flag | top / bottom / left / right / center_vertical / fill_vertical / center_horizontal / fill_horizontal / center / fill / clip_vertical / clip_horizontal / start / end | Specifies how an object should position its content, on both the X and Y axes, within its own bounds. |
| `android:scrollHorizontally` | boolean |  | Whether the text is allowed to be wider than the view (and therefore can be scrolled horizontally). |
| `android:password` | boolean |  | Whether the characters of the field are displayed as password dots instead of themselves. [已废弃] Use inputType instead. |
| `android:singleLine` | boolean |  | Constrains the text to a single horizontally scrolling line instead of letting it wrap onto multiple lines, and advances focus instead of inserting a newline when you press the enter key. The default value is false (multi-line wrapped text mode) for non-editable text, but if you specify any value for inputType, the default is true (single-line input field mode). [已废弃] This attribute is deprecated. Use `maxLines` instead to change the layout of a static text, and use the `textMultiLine` flag in the inputType attribute instead for editable text views (if both singleLine and inputType are supplied, the inputType flags will override the value of singleLine). |
| `android:enabled` | boolean |  | Specifies whether the widget is enabled. The interpretation of the enabled state varies by subclass. For example, a non-enabled EditText prevents the user from editing the contained text, and a non-enabled Button prevents the user from tapping the button. The appearance of enabled and non-enabled widgets may differ, if the drawables referenced from evaluating state_enabled differ. |
| `android:selectAllOnFocus` | boolean |  | If the text is selectable, select it all when the view takes focus. |
| `android:includeFontPadding` | boolean |  | Leave enough room for ascenders and descenders instead of using the font ascent and descent strictly. (Normally true). |
| `android:maxLength` | integer |  | Set an input filter to constrain the text length to the specified number. |
| `android:shadowColor` | color |  | Place a blurred shadow of text underneath the text, drawn with the specified color. The text shadow produced does not interact with properties on View that are responsible for real time shadows, android.R.styleable#View_elevation elevation and android.R.styleable#View_translationZ translationZ. |
| `android:shadowDx` | float |  | Horizontal offset of the text shadow. |
| `android:shadowDy` | float |  | Vertical offset of the text shadow. |
| `android:shadowRadius` | float |  | Blur radius of the text shadow. |
| `android:autoLink` | flag | none / web / email / phone / map / all | Controls whether links such as urls and email addresses are automatically found and converted to clickable links. The default value is "none", disabling this feature. |
| `android:linksClickable` | boolean |  | If set to false, keeps the movement method from being set to the link movement method even if autoLink causes links to be found. |
| `android:numeric` | flag | integer / signed / decimal | If set, specifies that this TextView has a numeric input method. The default is false. [已废弃] Use inputType instead. |
| `android:digits` | string |  | If set, specifies that this TextView has a numeric input method and that these specific characters are the ones that it will accept. If this is set, numeric is implied to be true. The default is false. |
| `android:phoneNumber` | boolean |  | If set, specifies that this TextView has a phone number input method. The default is false. [已废弃] Use inputType instead. |
| `android:inputMethod` | string |  | If set, specifies that this TextView should use the specified input method (specified by fully-qualified class name). [已废弃] Use inputType instead. |
| `android:capitalize` | enum | none / sentences / words / characters | If set, specifies that this TextView has a textual input method and should automatically capitalize what the user types. The default is "none". [已废弃] Use inputType instead. |
| `android:autoText` | boolean |  | If set, specifies that this TextView has a textual input method and automatically corrects some common spelling errors. The default is "false". [已废弃] Use inputType instead. |
| `android:editable` | boolean |  | If set, specifies that this TextView has an input method. It will be a textual one unless it has otherwise been specified. For TextView, this is false by default. For EditText, it is true by default. [已废弃] Use inputType instead. |
| `android:freezesText` | boolean |  | If set, the text view will include its current complete text inside of its frozen icicle in addition to meta-data such as the current cursor position. By default this is disabled; it can be useful when the contents of a text view is not stored in a persistent place such as a content provider. For android.widget.EditText it is always enabled, regardless of the value of the attribute. |
| `android:ellipsize` | enum | none / start / middle / end / marquee | Where to ellipsize text. |
| `android:drawableTop` | reference\|color |  | The drawable to be drawn above the text. |
| `android:drawableBottom` | reference\|color |  | The drawable to be drawn below the text. |
| `android:drawableLeft` | reference\|color |  | The drawable to be drawn to the left of the text. |
| `android:drawableRight` | reference\|color |  | The drawable to be drawn to the right of the text. |
| `android:drawableStart` | reference\|color |  | The drawable to be drawn to the start of the text. |
| `android:drawableEnd` | reference\|color |  | The drawable to be drawn to the end of the text. |
| `android:drawablePadding` | dimension |  | The padding between the drawables and the text. |
| `android:drawableTint` | color |  | Tint to apply to the compound (left, top, etc.) drawables. |
| `android:drawableTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the compound (left, top, etc.) drawables tint. |
| `android:lineSpacingExtra` | dimension |  | Extra spacing between lines of text. The value will not be applied for the last line of text. |
| `android:lineSpacingMultiplier` | float |  | Extra spacing between lines of text, as a multiplier. The value will not be applied for the last line of text. |
| `android:lineHeight` | dimension |  | Explicit height between lines of text. If set, this will override the values set for lineSpacingExtra and lineSpacingMultiplier. |
| `android:firstBaselineToTopHeight` | dimension |  | Distance from the top of the TextView to the first text baseline. If set, this overrides the value set for paddingTop. |
| `android:lastBaselineToBottomHeight` | dimension |  | Distance from the bottom of the TextView to the last text baseline. If set, this overrides the value set for paddingBottom. |
| `android:marqueeRepeatLimit` | integer | marquee_forever | The number of times to repeat the marquee animation. Only applied if the TextView has marquee enabled. |
| `android:inputType` | flag | none / text / textCapCharacters / textCapWords / textCapSentences / textAutoCorrect / textAutoComplete / textMultiLine / textImeMultiLine / textNoSuggestions / textEnableTextConversionSuggestions / textUri / textEmailAddress / textEmailSubject / textShortMessage / textLongMessage / textPersonName / textPostalAddress / textPassword / textVisiblePassword / textWebEditText / textFilter / textPhonetic / textWebEmailAddress / textWebPassword / number / numberSigned / numberDecimal / numberPassword / phone / datetime / date / time | The type of data being placed in a text field, used to help an input method decide how to let the user enter text. The constants here correspond to those defined by android.text.InputType. Generally you can select a single value, though some can be combined together as indicated. Setting this attribute to anything besides none also implies that the text is editable. |
| `android:allowUndo` | boolean |  | Whether undo should be allowed for editable text. Defaults to true. |
| `android:imeOptions` | flag | normal / actionUnspecified / actionNone / actionGo / actionSearch / actionSend / actionNext / actionDone / actionPrevious / flagNoPersonalizedLearning / flagNoFullscreen / flagNavigatePrevious / flagNavigateNext / flagNoExtractUi / flagNoAccessoryAction / flagNoEnterAction / flagForceAscii | Additional features you can enable in an IME associated with an editor to improve the integration with your application. The constants here correspond to those defined by android.view.inputmethod.EditorInfo#imeOptions. |
| `android:privateImeOptions` | string |  | An addition content type description to supply to the input method attached to the text view, which is private to the implementation of the input method. This simply fills in the android.view.inputmethod.EditorInfo#privateImeOptions EditorInfo.privateImeOptions field when the input method is connected. |
| `android:imeActionLabel` | string |  | Supply a value for android.view.inputmethod.EditorInfo#actionLabel EditorInfo.actionLabel used when an input method is connected to the text view. |
| `android:imeActionId` | integer |  | Supply a value for android.view.inputmethod.EditorInfo#actionId EditorInfo.actionId used when an input method is connected to the text view. |
| `android:editorExtras` | reference |  | Reference to an android.R.styleable#InputExtras <input-extras> XML resource containing additional data to supply to an input method, which is private to the implementation of the input method. This simply fills in the android.view.inputmethod.EditorInfo#extras EditorInfo.extras field when the input method is connected. |
| `android:textSelectHandleLeft` | reference |  | Reference to a drawable that will be used to display a text selection anchor on the left side of a selection region. |
| `android:textSelectHandleRight` | reference |  | Reference to a drawable that will be used to display a text selection anchor on the right side of a selection region. |
| `android:textSelectHandle` | reference |  | Reference to a drawable that will be used to display a text selection anchor for positioning the cursor within text. |
| `android:textEditPasteWindowLayout` | reference |  | The layout of the view that is displayed on top of the cursor to paste inside a TextEdit field. |
| `android:textEditNoPasteWindowLayout` | reference |  | Variation of textEditPasteWindowLayout displayed when the clipboard is empty. |
| `android:textEditSidePasteWindowLayout` | reference |  | Used instead of textEditPasteWindowLayout when the window is moved on the side of the insertion cursor because it would be clipped if it were positioned on top. |
| `android:textEditSideNoPasteWindowLayout` | reference |  | Variation of textEditSidePasteWindowLayout displayed when the clipboard is empty. |
| `android:textEditSuggestionItemLayout` | reference |  | Layout of the TextView item that will populate the suggestion popup window. |
| `android:textEditSuggestionContainerLayout` | reference |  | Layout of the container of the suggestion popup window. |
| `android:textEditSuggestionHighlightStyle` | reference |  | Text appearance of the focused words to be replaced by suggested word. |
| `android:textCursorDrawable` | reference |  | Reference to a drawable that will be drawn under the insertion cursor. |
| `android:textIsSelectable` | boolean |  | Indicates that the content of a non-editable TextView can be selected. Default value is false. EditText content is always selectable. |
| `android:textAllCaps` | boolean |  | Present the text in ALL CAPS. This may use a small-caps form when available. |
| `android:elegantTextHeight` | boolean |  | Elegant text height, especially for less compacted complex script text. |
| `android:fallbackLineSpacing` | boolean |  | Whether to respect the ascent and descent of the fallback fonts that are used in displaying the text. When true, fallback fonts that end up getting used can increase the ascent and descent of the lines that they are used on. |
| `android:letterSpacing` | float |  | Text letter-spacing. |
| `android:fontFeatureSettings` | string |  | Font feature settings. |
| `android:fontVariationSettings` | string |  | Font variation settings. |
| `android:breakStrategy` | enum | simple / high_quality / balanced | Break strategy (control over paragraph layout). |
| `android:hyphenationFrequency` | enum | none / normal / full / normalFast / fullFast | Frequency of automatic hyphenation. |
| `android:lineBreakStyle` | enum | none / loose / normal / strict | Specifies the strictness of line-breaking rules applied within an element. |
| `android:lineBreakWordStyle` | enum | none / phrase | Specifies the phrase-based breaking opportunities. |
| `android:autoSizeTextType` | enum | none / uniform | Specify the type of auto-size. Note that this feature is not supported by EditText, works only for TextView. |
| `android:autoSizeStepGranularity` | dimension |  | Specify the auto-size step size if `autoSizeTextType` is set to `uniform`. The default is 1px. Overwrites `autoSizePresetSizes` if set. |
| `android:autoSizePresetSizes` |  |  | Resource array of dimensions to be used in conjunction with `autoSizeTextType` set to `uniform`. Overrides `autoSizeStepGranularity` if set. |
| `android:autoSizeMinTextSize` | dimension |  | The minimum text size constraint to be used when auto-sizing text. |
| `android:autoSizeMaxTextSize` | dimension |  | The maximum text size constraint to be used when auto-sizing text. |
| `android:justificationMode` | enum | none / inter_word / inter_character | Mode for justification. |
| `android:useBoundsForWidth` | boolean |  | Whether to use width of bounding box as a source of automatic line breaking and drawing. If this value is false, the TextView determines the View width, drawing offset and automatic line breaking based on total advances as text widths. By setting true, use glyph bound's as a source of text width. @FlaggedApi("com.android.text.flags.use_bounds_for_width") |
| `android:shiftDrawingOffsetForStartOverhang` | boolean |  | Whether to shift the drawing offset for prevent clipping start drawing offset. This value is ignored when the useBoundsForWidth attribute is false. If this value is false, the TextView draws text from the zero X coordinate. This is useful for aligning multiple TextViews vertically. If this value is true, the TextView shift the drawing offset not to clip the stroke in the region where the X coordinate is negative. @FlaggedApi("com.android.text.flags.use_bounds_for_width") |
| `android:useLocalePreferredLineHeightForMinimum` | boolean |  | Whether to use the locale preferred line height for the minimum line height. This flag is useful for preventing jitter of entering letters into empty EditText. The line height of the text is determined by the font files used for drawing text in a line. However, in case of the empty text case, the line height cannot be determined and the default line height: usually it is came from a font of Latin script. By making this attribute to true, the TextView/EditText uses a line height that is likely used for the locale associated with the widget. For example, if the system locale is Japanese, the height of the EditText will be adjusted to meet the height of the Japanese font even if the text is empty. The default value for EditText is true if targetSdkVersion is android.os.Build.VERSION_CODE#VANILLA_ICE_CREAM or later, otherwise false. For other TextViews, the default value is false. @FlaggedApi("com.android.text.flags.fix_line_height_for_locale") |
| `android:checked` | boolean |  | Indicates the initial checked state of this button. |
| `android:button` | reference |  | Drawable used for the button graphic (for example, checkbox and radio button). |
| `android:buttonTint` | color |  | Tint to apply to the button graphic. |
| `android:buttonTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the button graphic tint. |


### 1.8 CheckBox


复选框。AOSP 未单独定义 CheckBox 属性，使用 CompoundButton 的。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:bufferType` | enum | normal / spannable / editable | Determines the minimum type that getText() will return. The default is "normal". Note that EditText and LogTextBox always return Editable, even if you specify something less powerful here. |
| `android:text` | string |  | Text to display. |
| `android:hint` | string |  | Hint text to display when the text is empty. |
| `android:textColor` | reference\|color |  | Color of text (usually same as colorForeground). |
| `android:textColorHighlight` | reference\|color |  | Color of highlighted text. |
| `android:searchResultHighlightColor` | color |  | Color of search results highlight. This color is typically used when TextView/EditText shows search result in-app text search invoked with Ctrl+F. |
| `android:focusedSearchResultHighlightColor` | color |  | Color of focused search result highlight. This color is typically used when TextView/EditText shows search result in-app text search invoked with Ctrl+F. |
| `android:textColorHint` | reference\|color |  | Color of hint text (displayed when the field is empty). |
| `android:textAppearance` | reference |  | Default appearance of text: color, typeface, size, and style. |
| `android:textSize` | dimension |  | Size of text. Recommended dimension type for text is "sp" for scaled-pixels (example: 15sp). Supported values include the following: **px** Pixels **sp** Scaled pixels (scaled to relative pixel size on screen). See android.util.DisplayMetrics for more information. **pt** Points **dip** Device independent pixels. See android.util.DisplayMetrics for more information. |
| `android:textScaleX` | float |  | Sets the horizontal scaling factor for the text. |
| `android:typeface` | enum | normal / sans / serif / monospace | Default text typeface. |
| `android:textStyle` | flag | normal / bold / italic | Default text typeface style. |
| `android:textFontWeight` | integer |  | Weight for the font used in the TextView. |
| `android:fontFamily` | string |  | Default font family. |
| `android:textLocale` | string |  | Specifies the android.os.LocaleList for the text. May be a string value, which is a comma-separated language tag list, such as "ja-JP,zh-CN". When not specified or an empty string is given, it will fallback to the default one. android.os.LocaleList#forLanguageTags(String) |
| `android:textColorLink` | reference\|color |  | Color of link text (URLs). |
| `android:cursorVisible` | boolean |  | Makes the cursor visible (the default) or invisible. |
| `android:maxLines` | integer |  | Makes the TextView be at most this many lines tall. When used on an editable text, the `inputType` attribute's value must be combined with the `textMultiLine` flag for the maxLines attribute to apply. |
| `android:maxHeight` | dimension |  | An optional argument to supply a maximum height for this view. |
| `android:lines` | integer |  | Makes the TextView be exactly this many lines tall. |
| `android:height` | dimension |  | Makes the TextView be exactly this tall. You could get the same effect by specifying this number in the layout parameters. |
| `android:minLines` | integer |  | Makes the TextView be at least this many lines tall. When used on an editable text, the `inputType` attribute's value must be combined with the `textMultiLine` flag for the minLines attribute to apply. |
| `android:maxEms` | integer |  | Makes the TextView be at most this many ems wide. |
| `android:maxWidth` | dimension |  | An optional argument to supply a maximum width for this view. See {see android.widget.ImageView#setMaxWidth} for details. |
| `android:ems` | integer |  | Makes the TextView be exactly this many ems wide. |
| `android:width` | dimension |  | Makes the TextView be exactly this wide. You could get the same effect by specifying this number in the layout parameters. |
| `android:minEms` | integer |  | Makes the TextView be at least this many ems wide. |
| `android:gravity` | flag | top / bottom / left / right / center_vertical / fill_vertical / center_horizontal / fill_horizontal / center / fill / clip_vertical / clip_horizontal / start / end | Specifies how an object should position its content, on both the X and Y axes, within its own bounds. |
| `android:scrollHorizontally` | boolean |  | Whether the text is allowed to be wider than the view (and therefore can be scrolled horizontally). |
| `android:password` | boolean |  | Whether the characters of the field are displayed as password dots instead of themselves. [已废弃] Use inputType instead. |
| `android:singleLine` | boolean |  | Constrains the text to a single horizontally scrolling line instead of letting it wrap onto multiple lines, and advances focus instead of inserting a newline when you press the enter key. The default value is false (multi-line wrapped text mode) for non-editable text, but if you specify any value for inputType, the default is true (single-line input field mode). [已废弃] This attribute is deprecated. Use `maxLines` instead to change the layout of a static text, and use the `textMultiLine` flag in the inputType attribute instead for editable text views (if both singleLine and inputType are supplied, the inputType flags will override the value of singleLine). |
| `android:enabled` | boolean |  | Specifies whether the widget is enabled. The interpretation of the enabled state varies by subclass. For example, a non-enabled EditText prevents the user from editing the contained text, and a non-enabled Button prevents the user from tapping the button. The appearance of enabled and non-enabled widgets may differ, if the drawables referenced from evaluating state_enabled differ. |
| `android:selectAllOnFocus` | boolean |  | If the text is selectable, select it all when the view takes focus. |
| `android:includeFontPadding` | boolean |  | Leave enough room for ascenders and descenders instead of using the font ascent and descent strictly. (Normally true). |
| `android:maxLength` | integer |  | Set an input filter to constrain the text length to the specified number. |
| `android:shadowColor` | color |  | Place a blurred shadow of text underneath the text, drawn with the specified color. The text shadow produced does not interact with properties on View that are responsible for real time shadows, android.R.styleable#View_elevation elevation and android.R.styleable#View_translationZ translationZ. |
| `android:shadowDx` | float |  | Horizontal offset of the text shadow. |
| `android:shadowDy` | float |  | Vertical offset of the text shadow. |
| `android:shadowRadius` | float |  | Blur radius of the text shadow. |
| `android:autoLink` | flag | none / web / email / phone / map / all | Controls whether links such as urls and email addresses are automatically found and converted to clickable links. The default value is "none", disabling this feature. |
| `android:linksClickable` | boolean |  | If set to false, keeps the movement method from being set to the link movement method even if autoLink causes links to be found. |
| `android:numeric` | flag | integer / signed / decimal | If set, specifies that this TextView has a numeric input method. The default is false. [已废弃] Use inputType instead. |
| `android:digits` | string |  | If set, specifies that this TextView has a numeric input method and that these specific characters are the ones that it will accept. If this is set, numeric is implied to be true. The default is false. |
| `android:phoneNumber` | boolean |  | If set, specifies that this TextView has a phone number input method. The default is false. [已废弃] Use inputType instead. |
| `android:inputMethod` | string |  | If set, specifies that this TextView should use the specified input method (specified by fully-qualified class name). [已废弃] Use inputType instead. |
| `android:capitalize` | enum | none / sentences / words / characters | If set, specifies that this TextView has a textual input method and should automatically capitalize what the user types. The default is "none". [已废弃] Use inputType instead. |
| `android:autoText` | boolean |  | If set, specifies that this TextView has a textual input method and automatically corrects some common spelling errors. The default is "false". [已废弃] Use inputType instead. |
| `android:editable` | boolean |  | If set, specifies that this TextView has an input method. It will be a textual one unless it has otherwise been specified. For TextView, this is false by default. For EditText, it is true by default. [已废弃] Use inputType instead. |
| `android:freezesText` | boolean |  | If set, the text view will include its current complete text inside of its frozen icicle in addition to meta-data such as the current cursor position. By default this is disabled; it can be useful when the contents of a text view is not stored in a persistent place such as a content provider. For android.widget.EditText it is always enabled, regardless of the value of the attribute. |
| `android:ellipsize` | enum | none / start / middle / end / marquee | Where to ellipsize text. |
| `android:drawableTop` | reference\|color |  | The drawable to be drawn above the text. |
| `android:drawableBottom` | reference\|color |  | The drawable to be drawn below the text. |
| `android:drawableLeft` | reference\|color |  | The drawable to be drawn to the left of the text. |
| `android:drawableRight` | reference\|color |  | The drawable to be drawn to the right of the text. |
| `android:drawableStart` | reference\|color |  | The drawable to be drawn to the start of the text. |
| `android:drawableEnd` | reference\|color |  | The drawable to be drawn to the end of the text. |
| `android:drawablePadding` | dimension |  | The padding between the drawables and the text. |
| `android:drawableTint` | color |  | Tint to apply to the compound (left, top, etc.) drawables. |
| `android:drawableTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the compound (left, top, etc.) drawables tint. |
| `android:lineSpacingExtra` | dimension |  | Extra spacing between lines of text. The value will not be applied for the last line of text. |
| `android:lineSpacingMultiplier` | float |  | Extra spacing between lines of text, as a multiplier. The value will not be applied for the last line of text. |
| `android:lineHeight` | dimension |  | Explicit height between lines of text. If set, this will override the values set for lineSpacingExtra and lineSpacingMultiplier. |
| `android:firstBaselineToTopHeight` | dimension |  | Distance from the top of the TextView to the first text baseline. If set, this overrides the value set for paddingTop. |
| `android:lastBaselineToBottomHeight` | dimension |  | Distance from the bottom of the TextView to the last text baseline. If set, this overrides the value set for paddingBottom. |
| `android:marqueeRepeatLimit` | integer | marquee_forever | The number of times to repeat the marquee animation. Only applied if the TextView has marquee enabled. |
| `android:inputType` | flag | none / text / textCapCharacters / textCapWords / textCapSentences / textAutoCorrect / textAutoComplete / textMultiLine / textImeMultiLine / textNoSuggestions / textEnableTextConversionSuggestions / textUri / textEmailAddress / textEmailSubject / textShortMessage / textLongMessage / textPersonName / textPostalAddress / textPassword / textVisiblePassword / textWebEditText / textFilter / textPhonetic / textWebEmailAddress / textWebPassword / number / numberSigned / numberDecimal / numberPassword / phone / datetime / date / time | The type of data being placed in a text field, used to help an input method decide how to let the user enter text. The constants here correspond to those defined by android.text.InputType. Generally you can select a single value, though some can be combined together as indicated. Setting this attribute to anything besides none also implies that the text is editable. |
| `android:allowUndo` | boolean |  | Whether undo should be allowed for editable text. Defaults to true. |
| `android:imeOptions` | flag | normal / actionUnspecified / actionNone / actionGo / actionSearch / actionSend / actionNext / actionDone / actionPrevious / flagNoPersonalizedLearning / flagNoFullscreen / flagNavigatePrevious / flagNavigateNext / flagNoExtractUi / flagNoAccessoryAction / flagNoEnterAction / flagForceAscii | Additional features you can enable in an IME associated with an editor to improve the integration with your application. The constants here correspond to those defined by android.view.inputmethod.EditorInfo#imeOptions. |
| `android:privateImeOptions` | string |  | An addition content type description to supply to the input method attached to the text view, which is private to the implementation of the input method. This simply fills in the android.view.inputmethod.EditorInfo#privateImeOptions EditorInfo.privateImeOptions field when the input method is connected. |
| `android:imeActionLabel` | string |  | Supply a value for android.view.inputmethod.EditorInfo#actionLabel EditorInfo.actionLabel used when an input method is connected to the text view. |
| `android:imeActionId` | integer |  | Supply a value for android.view.inputmethod.EditorInfo#actionId EditorInfo.actionId used when an input method is connected to the text view. |
| `android:editorExtras` | reference |  | Reference to an android.R.styleable#InputExtras <input-extras> XML resource containing additional data to supply to an input method, which is private to the implementation of the input method. This simply fills in the android.view.inputmethod.EditorInfo#extras EditorInfo.extras field when the input method is connected. |
| `android:textSelectHandleLeft` | reference |  | Reference to a drawable that will be used to display a text selection anchor on the left side of a selection region. |
| `android:textSelectHandleRight` | reference |  | Reference to a drawable that will be used to display a text selection anchor on the right side of a selection region. |
| `android:textSelectHandle` | reference |  | Reference to a drawable that will be used to display a text selection anchor for positioning the cursor within text. |
| `android:textEditPasteWindowLayout` | reference |  | The layout of the view that is displayed on top of the cursor to paste inside a TextEdit field. |
| `android:textEditNoPasteWindowLayout` | reference |  | Variation of textEditPasteWindowLayout displayed when the clipboard is empty. |
| `android:textEditSidePasteWindowLayout` | reference |  | Used instead of textEditPasteWindowLayout when the window is moved on the side of the insertion cursor because it would be clipped if it were positioned on top. |
| `android:textEditSideNoPasteWindowLayout` | reference |  | Variation of textEditSidePasteWindowLayout displayed when the clipboard is empty. |
| `android:textEditSuggestionItemLayout` | reference |  | Layout of the TextView item that will populate the suggestion popup window. |
| `android:textEditSuggestionContainerLayout` | reference |  | Layout of the container of the suggestion popup window. |
| `android:textEditSuggestionHighlightStyle` | reference |  | Text appearance of the focused words to be replaced by suggested word. |
| `android:textCursorDrawable` | reference |  | Reference to a drawable that will be drawn under the insertion cursor. |
| `android:textIsSelectable` | boolean |  | Indicates that the content of a non-editable TextView can be selected. Default value is false. EditText content is always selectable. |
| `android:textAllCaps` | boolean |  | Present the text in ALL CAPS. This may use a small-caps form when available. |
| `android:elegantTextHeight` | boolean |  | Elegant text height, especially for less compacted complex script text. |
| `android:fallbackLineSpacing` | boolean |  | Whether to respect the ascent and descent of the fallback fonts that are used in displaying the text. When true, fallback fonts that end up getting used can increase the ascent and descent of the lines that they are used on. |
| `android:letterSpacing` | float |  | Text letter-spacing. |
| `android:fontFeatureSettings` | string |  | Font feature settings. |
| `android:fontVariationSettings` | string |  | Font variation settings. |
| `android:breakStrategy` | enum | simple / high_quality / balanced | Break strategy (control over paragraph layout). |
| `android:hyphenationFrequency` | enum | none / normal / full / normalFast / fullFast | Frequency of automatic hyphenation. |
| `android:lineBreakStyle` | enum | none / loose / normal / strict | Specifies the strictness of line-breaking rules applied within an element. |
| `android:lineBreakWordStyle` | enum | none / phrase | Specifies the phrase-based breaking opportunities. |
| `android:autoSizeTextType` | enum | none / uniform | Specify the type of auto-size. Note that this feature is not supported by EditText, works only for TextView. |
| `android:autoSizeStepGranularity` | dimension |  | Specify the auto-size step size if `autoSizeTextType` is set to `uniform`. The default is 1px. Overwrites `autoSizePresetSizes` if set. |
| `android:autoSizePresetSizes` |  |  | Resource array of dimensions to be used in conjunction with `autoSizeTextType` set to `uniform`. Overrides `autoSizeStepGranularity` if set. |
| `android:autoSizeMinTextSize` | dimension |  | The minimum text size constraint to be used when auto-sizing text. |
| `android:autoSizeMaxTextSize` | dimension |  | The maximum text size constraint to be used when auto-sizing text. |
| `android:justificationMode` | enum | none / inter_word / inter_character | Mode for justification. |
| `android:useBoundsForWidth` | boolean |  | Whether to use width of bounding box as a source of automatic line breaking and drawing. If this value is false, the TextView determines the View width, drawing offset and automatic line breaking based on total advances as text widths. By setting true, use glyph bound's as a source of text width. @FlaggedApi("com.android.text.flags.use_bounds_for_width") |
| `android:shiftDrawingOffsetForStartOverhang` | boolean |  | Whether to shift the drawing offset for prevent clipping start drawing offset. This value is ignored when the useBoundsForWidth attribute is false. If this value is false, the TextView draws text from the zero X coordinate. This is useful for aligning multiple TextViews vertically. If this value is true, the TextView shift the drawing offset not to clip the stroke in the region where the X coordinate is negative. @FlaggedApi("com.android.text.flags.use_bounds_for_width") |
| `android:useLocalePreferredLineHeightForMinimum` | boolean |  | Whether to use the locale preferred line height for the minimum line height. This flag is useful for preventing jitter of entering letters into empty EditText. The line height of the text is determined by the font files used for drawing text in a line. However, in case of the empty text case, the line height cannot be determined and the default line height: usually it is came from a font of Latin script. By making this attribute to true, the TextView/EditText uses a line height that is likely used for the locale associated with the widget. For example, if the system locale is Japanese, the height of the EditText will be adjusted to meet the height of the Japanese font even if the text is empty. The default value for EditText is true if targetSdkVersion is android.os.Build.VERSION_CODE#VANILLA_ICE_CREAM or later, otherwise false. For other TextViews, the default value is false. @FlaggedApi("com.android.text.flags.fix_line_height_for_locale") |
| `android:checked` | boolean |  | Indicates the initial checked state of this button. |
| `android:button` | reference |  | Drawable used for the button graphic (for example, checkbox and radio button). |
| `android:buttonTint` | color |  | Tint to apply to the button graphic. |
| `android:buttonTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the button graphic tint. |


**布局参数（`ViewGroup_Layout`）**：`android:layout_width`、`android:layout_height`


**布局参数（`ViewGroup_MarginLayout`）**：`android:layout_width`、`android:layout_height`、`android:layout_margin`、`android:layout_marginLeft`、`android:layout_marginTop`、`android:layout_marginRight`、`android:layout_marginBottom`、`android:layout_marginStart`、`android:layout_marginEnd`、`android:layout_marginHorizontal`、`android:layout_marginVertical`


### 1.9 RadioButton


单选按钮。属性同 CompoundButton。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:bufferType` | enum | normal / spannable / editable | Determines the minimum type that getText() will return. The default is "normal". Note that EditText and LogTextBox always return Editable, even if you specify something less powerful here. |
| `android:text` | string |  | Text to display. |
| `android:hint` | string |  | Hint text to display when the text is empty. |
| `android:textColor` | reference\|color |  | Color of text (usually same as colorForeground). |
| `android:textColorHighlight` | reference\|color |  | Color of highlighted text. |
| `android:searchResultHighlightColor` | color |  | Color of search results highlight. This color is typically used when TextView/EditText shows search result in-app text search invoked with Ctrl+F. |
| `android:focusedSearchResultHighlightColor` | color |  | Color of focused search result highlight. This color is typically used when TextView/EditText shows search result in-app text search invoked with Ctrl+F. |
| `android:textColorHint` | reference\|color |  | Color of hint text (displayed when the field is empty). |
| `android:textAppearance` | reference |  | Default appearance of text: color, typeface, size, and style. |
| `android:textSize` | dimension |  | Size of text. Recommended dimension type for text is "sp" for scaled-pixels (example: 15sp). Supported values include the following: **px** Pixels **sp** Scaled pixels (scaled to relative pixel size on screen). See android.util.DisplayMetrics for more information. **pt** Points **dip** Device independent pixels. See android.util.DisplayMetrics for more information. |
| `android:textScaleX` | float |  | Sets the horizontal scaling factor for the text. |
| `android:typeface` | enum | normal / sans / serif / monospace | Default text typeface. |
| `android:textStyle` | flag | normal / bold / italic | Default text typeface style. |
| `android:textFontWeight` | integer |  | Weight for the font used in the TextView. |
| `android:fontFamily` | string |  | Default font family. |
| `android:textLocale` | string |  | Specifies the android.os.LocaleList for the text. May be a string value, which is a comma-separated language tag list, such as "ja-JP,zh-CN". When not specified or an empty string is given, it will fallback to the default one. android.os.LocaleList#forLanguageTags(String) |
| `android:textColorLink` | reference\|color |  | Color of link text (URLs). |
| `android:cursorVisible` | boolean |  | Makes the cursor visible (the default) or invisible. |
| `android:maxLines` | integer |  | Makes the TextView be at most this many lines tall. When used on an editable text, the `inputType` attribute's value must be combined with the `textMultiLine` flag for the maxLines attribute to apply. |
| `android:maxHeight` | dimension |  | An optional argument to supply a maximum height for this view. |
| `android:lines` | integer |  | Makes the TextView be exactly this many lines tall. |
| `android:height` | dimension |  | Makes the TextView be exactly this tall. You could get the same effect by specifying this number in the layout parameters. |
| `android:minLines` | integer |  | Makes the TextView be at least this many lines tall. When used on an editable text, the `inputType` attribute's value must be combined with the `textMultiLine` flag for the minLines attribute to apply. |
| `android:maxEms` | integer |  | Makes the TextView be at most this many ems wide. |
| `android:maxWidth` | dimension |  | An optional argument to supply a maximum width for this view. See {see android.widget.ImageView#setMaxWidth} for details. |
| `android:ems` | integer |  | Makes the TextView be exactly this many ems wide. |
| `android:width` | dimension |  | Makes the TextView be exactly this wide. You could get the same effect by specifying this number in the layout parameters. |
| `android:minEms` | integer |  | Makes the TextView be at least this many ems wide. |
| `android:gravity` | flag | top / bottom / left / right / center_vertical / fill_vertical / center_horizontal / fill_horizontal / center / fill / clip_vertical / clip_horizontal / start / end | Specifies how an object should position its content, on both the X and Y axes, within its own bounds. |
| `android:scrollHorizontally` | boolean |  | Whether the text is allowed to be wider than the view (and therefore can be scrolled horizontally). |
| `android:password` | boolean |  | Whether the characters of the field are displayed as password dots instead of themselves. [已废弃] Use inputType instead. |
| `android:singleLine` | boolean |  | Constrains the text to a single horizontally scrolling line instead of letting it wrap onto multiple lines, and advances focus instead of inserting a newline when you press the enter key. The default value is false (multi-line wrapped text mode) for non-editable text, but if you specify any value for inputType, the default is true (single-line input field mode). [已废弃] This attribute is deprecated. Use `maxLines` instead to change the layout of a static text, and use the `textMultiLine` flag in the inputType attribute instead for editable text views (if both singleLine and inputType are supplied, the inputType flags will override the value of singleLine). |
| `android:enabled` | boolean |  | Specifies whether the widget is enabled. The interpretation of the enabled state varies by subclass. For example, a non-enabled EditText prevents the user from editing the contained text, and a non-enabled Button prevents the user from tapping the button. The appearance of enabled and non-enabled widgets may differ, if the drawables referenced from evaluating state_enabled differ. |
| `android:selectAllOnFocus` | boolean |  | If the text is selectable, select it all when the view takes focus. |
| `android:includeFontPadding` | boolean |  | Leave enough room for ascenders and descenders instead of using the font ascent and descent strictly. (Normally true). |
| `android:maxLength` | integer |  | Set an input filter to constrain the text length to the specified number. |
| `android:shadowColor` | color |  | Place a blurred shadow of text underneath the text, drawn with the specified color. The text shadow produced does not interact with properties on View that are responsible for real time shadows, android.R.styleable#View_elevation elevation and android.R.styleable#View_translationZ translationZ. |
| `android:shadowDx` | float |  | Horizontal offset of the text shadow. |
| `android:shadowDy` | float |  | Vertical offset of the text shadow. |
| `android:shadowRadius` | float |  | Blur radius of the text shadow. |
| `android:autoLink` | flag | none / web / email / phone / map / all | Controls whether links such as urls and email addresses are automatically found and converted to clickable links. The default value is "none", disabling this feature. |
| `android:linksClickable` | boolean |  | If set to false, keeps the movement method from being set to the link movement method even if autoLink causes links to be found. |
| `android:numeric` | flag | integer / signed / decimal | If set, specifies that this TextView has a numeric input method. The default is false. [已废弃] Use inputType instead. |
| `android:digits` | string |  | If set, specifies that this TextView has a numeric input method and that these specific characters are the ones that it will accept. If this is set, numeric is implied to be true. The default is false. |
| `android:phoneNumber` | boolean |  | If set, specifies that this TextView has a phone number input method. The default is false. [已废弃] Use inputType instead. |
| `android:inputMethod` | string |  | If set, specifies that this TextView should use the specified input method (specified by fully-qualified class name). [已废弃] Use inputType instead. |
| `android:capitalize` | enum | none / sentences / words / characters | If set, specifies that this TextView has a textual input method and should automatically capitalize what the user types. The default is "none". [已废弃] Use inputType instead. |
| `android:autoText` | boolean |  | If set, specifies that this TextView has a textual input method and automatically corrects some common spelling errors. The default is "false". [已废弃] Use inputType instead. |
| `android:editable` | boolean |  | If set, specifies that this TextView has an input method. It will be a textual one unless it has otherwise been specified. For TextView, this is false by default. For EditText, it is true by default. [已废弃] Use inputType instead. |
| `android:freezesText` | boolean |  | If set, the text view will include its current complete text inside of its frozen icicle in addition to meta-data such as the current cursor position. By default this is disabled; it can be useful when the contents of a text view is not stored in a persistent place such as a content provider. For android.widget.EditText it is always enabled, regardless of the value of the attribute. |
| `android:ellipsize` | enum | none / start / middle / end / marquee | Where to ellipsize text. |
| `android:drawableTop` | reference\|color |  | The drawable to be drawn above the text. |
| `android:drawableBottom` | reference\|color |  | The drawable to be drawn below the text. |
| `android:drawableLeft` | reference\|color |  | The drawable to be drawn to the left of the text. |
| `android:drawableRight` | reference\|color |  | The drawable to be drawn to the right of the text. |
| `android:drawableStart` | reference\|color |  | The drawable to be drawn to the start of the text. |
| `android:drawableEnd` | reference\|color |  | The drawable to be drawn to the end of the text. |
| `android:drawablePadding` | dimension |  | The padding between the drawables and the text. |
| `android:drawableTint` | color |  | Tint to apply to the compound (left, top, etc.) drawables. |
| `android:drawableTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the compound (left, top, etc.) drawables tint. |
| `android:lineSpacingExtra` | dimension |  | Extra spacing between lines of text. The value will not be applied for the last line of text. |
| `android:lineSpacingMultiplier` | float |  | Extra spacing between lines of text, as a multiplier. The value will not be applied for the last line of text. |
| `android:lineHeight` | dimension |  | Explicit height between lines of text. If set, this will override the values set for lineSpacingExtra and lineSpacingMultiplier. |
| `android:firstBaselineToTopHeight` | dimension |  | Distance from the top of the TextView to the first text baseline. If set, this overrides the value set for paddingTop. |
| `android:lastBaselineToBottomHeight` | dimension |  | Distance from the bottom of the TextView to the last text baseline. If set, this overrides the value set for paddingBottom. |
| `android:marqueeRepeatLimit` | integer | marquee_forever | The number of times to repeat the marquee animation. Only applied if the TextView has marquee enabled. |
| `android:inputType` | flag | none / text / textCapCharacters / textCapWords / textCapSentences / textAutoCorrect / textAutoComplete / textMultiLine / textImeMultiLine / textNoSuggestions / textEnableTextConversionSuggestions / textUri / textEmailAddress / textEmailSubject / textShortMessage / textLongMessage / textPersonName / textPostalAddress / textPassword / textVisiblePassword / textWebEditText / textFilter / textPhonetic / textWebEmailAddress / textWebPassword / number / numberSigned / numberDecimal / numberPassword / phone / datetime / date / time | The type of data being placed in a text field, used to help an input method decide how to let the user enter text. The constants here correspond to those defined by android.text.InputType. Generally you can select a single value, though some can be combined together as indicated. Setting this attribute to anything besides none also implies that the text is editable. |
| `android:allowUndo` | boolean |  | Whether undo should be allowed for editable text. Defaults to true. |
| `android:imeOptions` | flag | normal / actionUnspecified / actionNone / actionGo / actionSearch / actionSend / actionNext / actionDone / actionPrevious / flagNoPersonalizedLearning / flagNoFullscreen / flagNavigatePrevious / flagNavigateNext / flagNoExtractUi / flagNoAccessoryAction / flagNoEnterAction / flagForceAscii | Additional features you can enable in an IME associated with an editor to improve the integration with your application. The constants here correspond to those defined by android.view.inputmethod.EditorInfo#imeOptions. |
| `android:privateImeOptions` | string |  | An addition content type description to supply to the input method attached to the text view, which is private to the implementation of the input method. This simply fills in the android.view.inputmethod.EditorInfo#privateImeOptions EditorInfo.privateImeOptions field when the input method is connected. |
| `android:imeActionLabel` | string |  | Supply a value for android.view.inputmethod.EditorInfo#actionLabel EditorInfo.actionLabel used when an input method is connected to the text view. |
| `android:imeActionId` | integer |  | Supply a value for android.view.inputmethod.EditorInfo#actionId EditorInfo.actionId used when an input method is connected to the text view. |
| `android:editorExtras` | reference |  | Reference to an android.R.styleable#InputExtras <input-extras> XML resource containing additional data to supply to an input method, which is private to the implementation of the input method. This simply fills in the android.view.inputmethod.EditorInfo#extras EditorInfo.extras field when the input method is connected. |
| `android:textSelectHandleLeft` | reference |  | Reference to a drawable that will be used to display a text selection anchor on the left side of a selection region. |
| `android:textSelectHandleRight` | reference |  | Reference to a drawable that will be used to display a text selection anchor on the right side of a selection region. |
| `android:textSelectHandle` | reference |  | Reference to a drawable that will be used to display a text selection anchor for positioning the cursor within text. |
| `android:textEditPasteWindowLayout` | reference |  | The layout of the view that is displayed on top of the cursor to paste inside a TextEdit field. |
| `android:textEditNoPasteWindowLayout` | reference |  | Variation of textEditPasteWindowLayout displayed when the clipboard is empty. |
| `android:textEditSidePasteWindowLayout` | reference |  | Used instead of textEditPasteWindowLayout when the window is moved on the side of the insertion cursor because it would be clipped if it were positioned on top. |
| `android:textEditSideNoPasteWindowLayout` | reference |  | Variation of textEditSidePasteWindowLayout displayed when the clipboard is empty. |
| `android:textEditSuggestionItemLayout` | reference |  | Layout of the TextView item that will populate the suggestion popup window. |
| `android:textEditSuggestionContainerLayout` | reference |  | Layout of the container of the suggestion popup window. |
| `android:textEditSuggestionHighlightStyle` | reference |  | Text appearance of the focused words to be replaced by suggested word. |
| `android:textCursorDrawable` | reference |  | Reference to a drawable that will be drawn under the insertion cursor. |
| `android:textIsSelectable` | boolean |  | Indicates that the content of a non-editable TextView can be selected. Default value is false. EditText content is always selectable. |
| `android:textAllCaps` | boolean |  | Present the text in ALL CAPS. This may use a small-caps form when available. |
| `android:elegantTextHeight` | boolean |  | Elegant text height, especially for less compacted complex script text. |
| `android:fallbackLineSpacing` | boolean |  | Whether to respect the ascent and descent of the fallback fonts that are used in displaying the text. When true, fallback fonts that end up getting used can increase the ascent and descent of the lines that they are used on. |
| `android:letterSpacing` | float |  | Text letter-spacing. |
| `android:fontFeatureSettings` | string |  | Font feature settings. |
| `android:fontVariationSettings` | string |  | Font variation settings. |
| `android:breakStrategy` | enum | simple / high_quality / balanced | Break strategy (control over paragraph layout). |
| `android:hyphenationFrequency` | enum | none / normal / full / normalFast / fullFast | Frequency of automatic hyphenation. |
| `android:lineBreakStyle` | enum | none / loose / normal / strict | Specifies the strictness of line-breaking rules applied within an element. |
| `android:lineBreakWordStyle` | enum | none / phrase | Specifies the phrase-based breaking opportunities. |
| `android:autoSizeTextType` | enum | none / uniform | Specify the type of auto-size. Note that this feature is not supported by EditText, works only for TextView. |
| `android:autoSizeStepGranularity` | dimension |  | Specify the auto-size step size if `autoSizeTextType` is set to `uniform`. The default is 1px. Overwrites `autoSizePresetSizes` if set. |
| `android:autoSizePresetSizes` |  |  | Resource array of dimensions to be used in conjunction with `autoSizeTextType` set to `uniform`. Overrides `autoSizeStepGranularity` if set. |
| `android:autoSizeMinTextSize` | dimension |  | The minimum text size constraint to be used when auto-sizing text. |
| `android:autoSizeMaxTextSize` | dimension |  | The maximum text size constraint to be used when auto-sizing text. |
| `android:justificationMode` | enum | none / inter_word / inter_character | Mode for justification. |
| `android:useBoundsForWidth` | boolean |  | Whether to use width of bounding box as a source of automatic line breaking and drawing. If this value is false, the TextView determines the View width, drawing offset and automatic line breaking based on total advances as text widths. By setting true, use glyph bound's as a source of text width. @FlaggedApi("com.android.text.flags.use_bounds_for_width") |
| `android:shiftDrawingOffsetForStartOverhang` | boolean |  | Whether to shift the drawing offset for prevent clipping start drawing offset. This value is ignored when the useBoundsForWidth attribute is false. If this value is false, the TextView draws text from the zero X coordinate. This is useful for aligning multiple TextViews vertically. If this value is true, the TextView shift the drawing offset not to clip the stroke in the region where the X coordinate is negative. @FlaggedApi("com.android.text.flags.use_bounds_for_width") |
| `android:useLocalePreferredLineHeightForMinimum` | boolean |  | Whether to use the locale preferred line height for the minimum line height. This flag is useful for preventing jitter of entering letters into empty EditText. The line height of the text is determined by the font files used for drawing text in a line. However, in case of the empty text case, the line height cannot be determined and the default line height: usually it is came from a font of Latin script. By making this attribute to true, the TextView/EditText uses a line height that is likely used for the locale associated with the widget. For example, if the system locale is Japanese, the height of the EditText will be adjusted to meet the height of the Japanese font even if the text is empty. The default value for EditText is true if targetSdkVersion is android.os.Build.VERSION_CODE#VANILLA_ICE_CREAM or later, otherwise false. For other TextViews, the default value is false. @FlaggedApi("com.android.text.flags.fix_line_height_for_locale") |
| `android:checked` | boolean |  | Indicates the initial checked state of this button. |
| `android:button` | reference |  | Drawable used for the button graphic (for example, checkbox and radio button). |
| `android:buttonTint` | color |  | Tint to apply to the button graphic. |
| `android:buttonTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the button graphic tint. |


**布局参数（`ViewGroup_Layout`）**：`android:layout_width`、`android:layout_height`


**布局参数（`ViewGroup_MarginLayout`）**：`android:layout_width`、`android:layout_height`、`android:layout_margin`、`android:layout_marginLeft`、`android:layout_marginTop`、`android:layout_marginRight`、`android:layout_marginBottom`、`android:layout_marginStart`、`android:layout_marginEnd`、`android:layout_marginHorizontal`、`android:layout_marginVertical`


### 1.10 Switch


开关控件。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:bufferType` | enum | normal / spannable / editable | Determines the minimum type that getText() will return. The default is "normal". Note that EditText and LogTextBox always return Editable, even if you specify something less powerful here. |
| `android:text` | string |  | Text to display. |
| `android:hint` | string |  | Hint text to display when the text is empty. |
| `android:textColor` | reference\|color |  | Color of text (usually same as colorForeground). |
| `android:textColorHighlight` | reference\|color |  | Color of highlighted text. |
| `android:searchResultHighlightColor` | color |  | Color of search results highlight. This color is typically used when TextView/EditText shows search result in-app text search invoked with Ctrl+F. |
| `android:focusedSearchResultHighlightColor` | color |  | Color of focused search result highlight. This color is typically used when TextView/EditText shows search result in-app text search invoked with Ctrl+F. |
| `android:textColorHint` | reference\|color |  | Color of hint text (displayed when the field is empty). |
| `android:textAppearance` | reference |  | Default appearance of text: color, typeface, size, and style. |
| `android:textSize` | dimension |  | Size of text. Recommended dimension type for text is "sp" for scaled-pixels (example: 15sp). Supported values include the following: **px** Pixels **sp** Scaled pixels (scaled to relative pixel size on screen). See android.util.DisplayMetrics for more information. **pt** Points **dip** Device independent pixels. See android.util.DisplayMetrics for more information. |
| `android:textScaleX` | float |  | Sets the horizontal scaling factor for the text. |
| `android:typeface` | enum | normal / sans / serif / monospace | Default text typeface. |
| `android:textStyle` | flag | normal / bold / italic | Default text typeface style. |
| `android:textFontWeight` | integer |  | Weight for the font used in the TextView. |
| `android:fontFamily` | string |  | Default font family. |
| `android:textLocale` | string |  | Specifies the android.os.LocaleList for the text. May be a string value, which is a comma-separated language tag list, such as "ja-JP,zh-CN". When not specified or an empty string is given, it will fallback to the default one. android.os.LocaleList#forLanguageTags(String) |
| `android:textColorLink` | reference\|color |  | Color of link text (URLs). |
| `android:cursorVisible` | boolean |  | Makes the cursor visible (the default) or invisible. |
| `android:maxLines` | integer |  | Makes the TextView be at most this many lines tall. When used on an editable text, the `inputType` attribute's value must be combined with the `textMultiLine` flag for the maxLines attribute to apply. |
| `android:maxHeight` | dimension |  | An optional argument to supply a maximum height for this view. |
| `android:lines` | integer |  | Makes the TextView be exactly this many lines tall. |
| `android:height` | dimension |  | Makes the TextView be exactly this tall. You could get the same effect by specifying this number in the layout parameters. |
| `android:minLines` | integer |  | Makes the TextView be at least this many lines tall. When used on an editable text, the `inputType` attribute's value must be combined with the `textMultiLine` flag for the minLines attribute to apply. |
| `android:maxEms` | integer |  | Makes the TextView be at most this many ems wide. |
| `android:maxWidth` | dimension |  | An optional argument to supply a maximum width for this view. See {see android.widget.ImageView#setMaxWidth} for details. |
| `android:ems` | integer |  | Makes the TextView be exactly this many ems wide. |
| `android:width` | dimension |  | Makes the TextView be exactly this wide. You could get the same effect by specifying this number in the layout parameters. |
| `android:minEms` | integer |  | Makes the TextView be at least this many ems wide. |
| `android:gravity` | flag | top / bottom / left / right / center_vertical / fill_vertical / center_horizontal / fill_horizontal / center / fill / clip_vertical / clip_horizontal / start / end | Specifies how an object should position its content, on both the X and Y axes, within its own bounds. |
| `android:scrollHorizontally` | boolean |  | Whether the text is allowed to be wider than the view (and therefore can be scrolled horizontally). |
| `android:password` | boolean |  | Whether the characters of the field are displayed as password dots instead of themselves. [已废弃] Use inputType instead. |
| `android:singleLine` | boolean |  | Constrains the text to a single horizontally scrolling line instead of letting it wrap onto multiple lines, and advances focus instead of inserting a newline when you press the enter key. The default value is false (multi-line wrapped text mode) for non-editable text, but if you specify any value for inputType, the default is true (single-line input field mode). [已废弃] This attribute is deprecated. Use `maxLines` instead to change the layout of a static text, and use the `textMultiLine` flag in the inputType attribute instead for editable text views (if both singleLine and inputType are supplied, the inputType flags will override the value of singleLine). |
| `android:enabled` | boolean |  | Specifies whether the widget is enabled. The interpretation of the enabled state varies by subclass. For example, a non-enabled EditText prevents the user from editing the contained text, and a non-enabled Button prevents the user from tapping the button. The appearance of enabled and non-enabled widgets may differ, if the drawables referenced from evaluating state_enabled differ. |
| `android:selectAllOnFocus` | boolean |  | If the text is selectable, select it all when the view takes focus. |
| `android:includeFontPadding` | boolean |  | Leave enough room for ascenders and descenders instead of using the font ascent and descent strictly. (Normally true). |
| `android:maxLength` | integer |  | Set an input filter to constrain the text length to the specified number. |
| `android:shadowColor` | color |  | Place a blurred shadow of text underneath the text, drawn with the specified color. The text shadow produced does not interact with properties on View that are responsible for real time shadows, android.R.styleable#View_elevation elevation and android.R.styleable#View_translationZ translationZ. |
| `android:shadowDx` | float |  | Horizontal offset of the text shadow. |
| `android:shadowDy` | float |  | Vertical offset of the text shadow. |
| `android:shadowRadius` | float |  | Blur radius of the text shadow. |
| `android:autoLink` | flag | none / web / email / phone / map / all | Controls whether links such as urls and email addresses are automatically found and converted to clickable links. The default value is "none", disabling this feature. |
| `android:linksClickable` | boolean |  | If set to false, keeps the movement method from being set to the link movement method even if autoLink causes links to be found. |
| `android:numeric` | flag | integer / signed / decimal | If set, specifies that this TextView has a numeric input method. The default is false. [已废弃] Use inputType instead. |
| `android:digits` | string |  | If set, specifies that this TextView has a numeric input method and that these specific characters are the ones that it will accept. If this is set, numeric is implied to be true. The default is false. |
| `android:phoneNumber` | boolean |  | If set, specifies that this TextView has a phone number input method. The default is false. [已废弃] Use inputType instead. |
| `android:inputMethod` | string |  | If set, specifies that this TextView should use the specified input method (specified by fully-qualified class name). [已废弃] Use inputType instead. |
| `android:capitalize` | enum | none / sentences / words / characters | If set, specifies that this TextView has a textual input method and should automatically capitalize what the user types. The default is "none". [已废弃] Use inputType instead. |
| `android:autoText` | boolean |  | If set, specifies that this TextView has a textual input method and automatically corrects some common spelling errors. The default is "false". [已废弃] Use inputType instead. |
| `android:editable` | boolean |  | If set, specifies that this TextView has an input method. It will be a textual one unless it has otherwise been specified. For TextView, this is false by default. For EditText, it is true by default. [已废弃] Use inputType instead. |
| `android:freezesText` | boolean |  | If set, the text view will include its current complete text inside of its frozen icicle in addition to meta-data such as the current cursor position. By default this is disabled; it can be useful when the contents of a text view is not stored in a persistent place such as a content provider. For android.widget.EditText it is always enabled, regardless of the value of the attribute. |
| `android:ellipsize` | enum | none / start / middle / end / marquee | Where to ellipsize text. |
| `android:drawableTop` | reference\|color |  | The drawable to be drawn above the text. |
| `android:drawableBottom` | reference\|color |  | The drawable to be drawn below the text. |
| `android:drawableLeft` | reference\|color |  | The drawable to be drawn to the left of the text. |
| `android:drawableRight` | reference\|color |  | The drawable to be drawn to the right of the text. |
| `android:drawableStart` | reference\|color |  | The drawable to be drawn to the start of the text. |
| `android:drawableEnd` | reference\|color |  | The drawable to be drawn to the end of the text. |
| `android:drawablePadding` | dimension |  | The padding between the drawables and the text. |
| `android:drawableTint` | color |  | Tint to apply to the compound (left, top, etc.) drawables. |
| `android:drawableTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the compound (left, top, etc.) drawables tint. |
| `android:lineSpacingExtra` | dimension |  | Extra spacing between lines of text. The value will not be applied for the last line of text. |
| `android:lineSpacingMultiplier` | float |  | Extra spacing between lines of text, as a multiplier. The value will not be applied for the last line of text. |
| `android:lineHeight` | dimension |  | Explicit height between lines of text. If set, this will override the values set for lineSpacingExtra and lineSpacingMultiplier. |
| `android:firstBaselineToTopHeight` | dimension |  | Distance from the top of the TextView to the first text baseline. If set, this overrides the value set for paddingTop. |
| `android:lastBaselineToBottomHeight` | dimension |  | Distance from the bottom of the TextView to the last text baseline. If set, this overrides the value set for paddingBottom. |
| `android:marqueeRepeatLimit` | integer | marquee_forever | The number of times to repeat the marquee animation. Only applied if the TextView has marquee enabled. |
| `android:inputType` | flag | none / text / textCapCharacters / textCapWords / textCapSentences / textAutoCorrect / textAutoComplete / textMultiLine / textImeMultiLine / textNoSuggestions / textEnableTextConversionSuggestions / textUri / textEmailAddress / textEmailSubject / textShortMessage / textLongMessage / textPersonName / textPostalAddress / textPassword / textVisiblePassword / textWebEditText / textFilter / textPhonetic / textWebEmailAddress / textWebPassword / number / numberSigned / numberDecimal / numberPassword / phone / datetime / date / time | The type of data being placed in a text field, used to help an input method decide how to let the user enter text. The constants here correspond to those defined by android.text.InputType. Generally you can select a single value, though some can be combined together as indicated. Setting this attribute to anything besides none also implies that the text is editable. |
| `android:allowUndo` | boolean |  | Whether undo should be allowed for editable text. Defaults to true. |
| `android:imeOptions` | flag | normal / actionUnspecified / actionNone / actionGo / actionSearch / actionSend / actionNext / actionDone / actionPrevious / flagNoPersonalizedLearning / flagNoFullscreen / flagNavigatePrevious / flagNavigateNext / flagNoExtractUi / flagNoAccessoryAction / flagNoEnterAction / flagForceAscii | Additional features you can enable in an IME associated with an editor to improve the integration with your application. The constants here correspond to those defined by android.view.inputmethod.EditorInfo#imeOptions. |
| `android:privateImeOptions` | string |  | An addition content type description to supply to the input method attached to the text view, which is private to the implementation of the input method. This simply fills in the android.view.inputmethod.EditorInfo#privateImeOptions EditorInfo.privateImeOptions field when the input method is connected. |
| `android:imeActionLabel` | string |  | Supply a value for android.view.inputmethod.EditorInfo#actionLabel EditorInfo.actionLabel used when an input method is connected to the text view. |
| `android:imeActionId` | integer |  | Supply a value for android.view.inputmethod.EditorInfo#actionId EditorInfo.actionId used when an input method is connected to the text view. |
| `android:editorExtras` | reference |  | Reference to an android.R.styleable#InputExtras <input-extras> XML resource containing additional data to supply to an input method, which is private to the implementation of the input method. This simply fills in the android.view.inputmethod.EditorInfo#extras EditorInfo.extras field when the input method is connected. |
| `android:textSelectHandleLeft` | reference |  | Reference to a drawable that will be used to display a text selection anchor on the left side of a selection region. |
| `android:textSelectHandleRight` | reference |  | Reference to a drawable that will be used to display a text selection anchor on the right side of a selection region. |
| `android:textSelectHandle` | reference |  | Reference to a drawable that will be used to display a text selection anchor for positioning the cursor within text. |
| `android:textEditPasteWindowLayout` | reference |  | The layout of the view that is displayed on top of the cursor to paste inside a TextEdit field. |
| `android:textEditNoPasteWindowLayout` | reference |  | Variation of textEditPasteWindowLayout displayed when the clipboard is empty. |
| `android:textEditSidePasteWindowLayout` | reference |  | Used instead of textEditPasteWindowLayout when the window is moved on the side of the insertion cursor because it would be clipped if it were positioned on top. |
| `android:textEditSideNoPasteWindowLayout` | reference |  | Variation of textEditSidePasteWindowLayout displayed when the clipboard is empty. |
| `android:textEditSuggestionItemLayout` | reference |  | Layout of the TextView item that will populate the suggestion popup window. |
| `android:textEditSuggestionContainerLayout` | reference |  | Layout of the container of the suggestion popup window. |
| `android:textEditSuggestionHighlightStyle` | reference |  | Text appearance of the focused words to be replaced by suggested word. |
| `android:textCursorDrawable` | reference |  | Reference to a drawable that will be drawn under the insertion cursor. |
| `android:textIsSelectable` | boolean |  | Indicates that the content of a non-editable TextView can be selected. Default value is false. EditText content is always selectable. |
| `android:textAllCaps` | boolean |  | Present the text in ALL CAPS. This may use a small-caps form when available. |
| `android:elegantTextHeight` | boolean |  | Elegant text height, especially for less compacted complex script text. |
| `android:fallbackLineSpacing` | boolean |  | Whether to respect the ascent and descent of the fallback fonts that are used in displaying the text. When true, fallback fonts that end up getting used can increase the ascent and descent of the lines that they are used on. |
| `android:letterSpacing` | float |  | Text letter-spacing. |
| `android:fontFeatureSettings` | string |  | Font feature settings. |
| `android:fontVariationSettings` | string |  | Font variation settings. |
| `android:breakStrategy` | enum | simple / high_quality / balanced | Break strategy (control over paragraph layout). |
| `android:hyphenationFrequency` | enum | none / normal / full / normalFast / fullFast | Frequency of automatic hyphenation. |
| `android:lineBreakStyle` | enum | none / loose / normal / strict | Specifies the strictness of line-breaking rules applied within an element. |
| `android:lineBreakWordStyle` | enum | none / phrase | Specifies the phrase-based breaking opportunities. |
| `android:autoSizeTextType` | enum | none / uniform | Specify the type of auto-size. Note that this feature is not supported by EditText, works only for TextView. |
| `android:autoSizeStepGranularity` | dimension |  | Specify the auto-size step size if `autoSizeTextType` is set to `uniform`. The default is 1px. Overwrites `autoSizePresetSizes` if set. |
| `android:autoSizePresetSizes` |  |  | Resource array of dimensions to be used in conjunction with `autoSizeTextType` set to `uniform`. Overrides `autoSizeStepGranularity` if set. |
| `android:autoSizeMinTextSize` | dimension |  | The minimum text size constraint to be used when auto-sizing text. |
| `android:autoSizeMaxTextSize` | dimension |  | The maximum text size constraint to be used when auto-sizing text. |
| `android:justificationMode` | enum | none / inter_word / inter_character | Mode for justification. |
| `android:useBoundsForWidth` | boolean |  | Whether to use width of bounding box as a source of automatic line breaking and drawing. If this value is false, the TextView determines the View width, drawing offset and automatic line breaking based on total advances as text widths. By setting true, use glyph bound's as a source of text width. @FlaggedApi("com.android.text.flags.use_bounds_for_width") |
| `android:shiftDrawingOffsetForStartOverhang` | boolean |  | Whether to shift the drawing offset for prevent clipping start drawing offset. This value is ignored when the useBoundsForWidth attribute is false. If this value is false, the TextView draws text from the zero X coordinate. This is useful for aligning multiple TextViews vertically. If this value is true, the TextView shift the drawing offset not to clip the stroke in the region where the X coordinate is negative. @FlaggedApi("com.android.text.flags.use_bounds_for_width") |
| `android:useLocalePreferredLineHeightForMinimum` | boolean |  | Whether to use the locale preferred line height for the minimum line height. This flag is useful for preventing jitter of entering letters into empty EditText. The line height of the text is determined by the font files used for drawing text in a line. However, in case of the empty text case, the line height cannot be determined and the default line height: usually it is came from a font of Latin script. By making this attribute to true, the TextView/EditText uses a line height that is likely used for the locale associated with the widget. For example, if the system locale is Japanese, the height of the EditText will be adjusted to meet the height of the Japanese font even if the text is empty. The default value for EditText is true if targetSdkVersion is android.os.Build.VERSION_CODE#VANILLA_ICE_CREAM or later, otherwise false. For other TextViews, the default value is false. @FlaggedApi("com.android.text.flags.fix_line_height_for_locale") |
| `android:checked` | boolean |  | Indicates the initial checked state of this button. |
| `android:button` | reference |  | Drawable used for the button graphic (for example, checkbox and radio button). |
| `android:buttonTint` | color |  | Tint to apply to the button graphic. |
| `android:buttonTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the button graphic tint. |
| `android:thumb` | reference |  | Draws the thumb on a seekbar. |
| `android:thumbTint` | color |  | Tint to apply to the thumb drawable. |
| `android:thumbTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the thumb tint. |
| `android:track` | reference |  | Drawable to use as the "track" that the switch thumb slides within. |
| `android:trackTint` | color |  | Tint to apply to the track. |
| `android:trackTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the track tint. |
| `android:textOn` | string |  | The text for the button when it is checked. |
| `android:textOff` | string |  | The text for the button when it is not checked. |
| `android:thumbTextPadding` | dimension |  | Amount of padding on either side of text within the switch thumb. |
| `android:switchTextAppearance` | reference |  | TextAppearance style for text displayed on the switch thumb. |
| `android:switchMinWidth` | dimension |  | Minimum width for the switch component. |
| `android:switchPadding` | dimension |  | Minimum space between the switch and caption text. |
| `android:splitTrack` | boolean |  | Whether to split the track and leave a gap for the thumb drawable. |
| `android:showText` | boolean |  | Whether to draw on/off text. |


**布局参数（`ViewGroup_Layout`）**：`android:layout_width`、`android:layout_height`


**布局参数（`ViewGroup_MarginLayout`）**：`android:layout_width`、`android:layout_height`、`android:layout_margin`、`android:layout_marginLeft`、`android:layout_marginTop`、`android:layout_marginRight`、`android:layout_marginBottom`、`android:layout_marginStart`、`android:layout_marginEnd`、`android:layout_marginHorizontal`、`android:layout_marginVertical`


### 1.11 ToggleButton


切换按钮。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:bufferType` | enum | normal / spannable / editable | Determines the minimum type that getText() will return. The default is "normal". Note that EditText and LogTextBox always return Editable, even if you specify something less powerful here. |
| `android:text` | string |  | Text to display. |
| `android:hint` | string |  | Hint text to display when the text is empty. |
| `android:textColor` | reference\|color |  | Color of text (usually same as colorForeground). |
| `android:textColorHighlight` | reference\|color |  | Color of highlighted text. |
| `android:searchResultHighlightColor` | color |  | Color of search results highlight. This color is typically used when TextView/EditText shows search result in-app text search invoked with Ctrl+F. |
| `android:focusedSearchResultHighlightColor` | color |  | Color of focused search result highlight. This color is typically used when TextView/EditText shows search result in-app text search invoked with Ctrl+F. |
| `android:textColorHint` | reference\|color |  | Color of hint text (displayed when the field is empty). |
| `android:textAppearance` | reference |  | Default appearance of text: color, typeface, size, and style. |
| `android:textSize` | dimension |  | Size of text. Recommended dimension type for text is "sp" for scaled-pixels (example: 15sp). Supported values include the following: **px** Pixels **sp** Scaled pixels (scaled to relative pixel size on screen). See android.util.DisplayMetrics for more information. **pt** Points **dip** Device independent pixels. See android.util.DisplayMetrics for more information. |
| `android:textScaleX` | float |  | Sets the horizontal scaling factor for the text. |
| `android:typeface` | enum | normal / sans / serif / monospace | Default text typeface. |
| `android:textStyle` | flag | normal / bold / italic | Default text typeface style. |
| `android:textFontWeight` | integer |  | Weight for the font used in the TextView. |
| `android:fontFamily` | string |  | Default font family. |
| `android:textLocale` | string |  | Specifies the android.os.LocaleList for the text. May be a string value, which is a comma-separated language tag list, such as "ja-JP,zh-CN". When not specified or an empty string is given, it will fallback to the default one. android.os.LocaleList#forLanguageTags(String) |
| `android:textColorLink` | reference\|color |  | Color of link text (URLs). |
| `android:cursorVisible` | boolean |  | Makes the cursor visible (the default) or invisible. |
| `android:maxLines` | integer |  | Makes the TextView be at most this many lines tall. When used on an editable text, the `inputType` attribute's value must be combined with the `textMultiLine` flag for the maxLines attribute to apply. |
| `android:maxHeight` | dimension |  | An optional argument to supply a maximum height for this view. |
| `android:lines` | integer |  | Makes the TextView be exactly this many lines tall. |
| `android:height` | dimension |  | Makes the TextView be exactly this tall. You could get the same effect by specifying this number in the layout parameters. |
| `android:minLines` | integer |  | Makes the TextView be at least this many lines tall. When used on an editable text, the `inputType` attribute's value must be combined with the `textMultiLine` flag for the minLines attribute to apply. |
| `android:maxEms` | integer |  | Makes the TextView be at most this many ems wide. |
| `android:maxWidth` | dimension |  | An optional argument to supply a maximum width for this view. See {see android.widget.ImageView#setMaxWidth} for details. |
| `android:ems` | integer |  | Makes the TextView be exactly this many ems wide. |
| `android:width` | dimension |  | Makes the TextView be exactly this wide. You could get the same effect by specifying this number in the layout parameters. |
| `android:minEms` | integer |  | Makes the TextView be at least this many ems wide. |
| `android:gravity` | flag | top / bottom / left / right / center_vertical / fill_vertical / center_horizontal / fill_horizontal / center / fill / clip_vertical / clip_horizontal / start / end | Specifies how an object should position its content, on both the X and Y axes, within its own bounds. |
| `android:scrollHorizontally` | boolean |  | Whether the text is allowed to be wider than the view (and therefore can be scrolled horizontally). |
| `android:password` | boolean |  | Whether the characters of the field are displayed as password dots instead of themselves. [已废弃] Use inputType instead. |
| `android:singleLine` | boolean |  | Constrains the text to a single horizontally scrolling line instead of letting it wrap onto multiple lines, and advances focus instead of inserting a newline when you press the enter key. The default value is false (multi-line wrapped text mode) for non-editable text, but if you specify any value for inputType, the default is true (single-line input field mode). [已废弃] This attribute is deprecated. Use `maxLines` instead to change the layout of a static text, and use the `textMultiLine` flag in the inputType attribute instead for editable text views (if both singleLine and inputType are supplied, the inputType flags will override the value of singleLine). |
| `android:enabled` | boolean |  | Specifies whether the widget is enabled. The interpretation of the enabled state varies by subclass. For example, a non-enabled EditText prevents the user from editing the contained text, and a non-enabled Button prevents the user from tapping the button. The appearance of enabled and non-enabled widgets may differ, if the drawables referenced from evaluating state_enabled differ. |
| `android:selectAllOnFocus` | boolean |  | If the text is selectable, select it all when the view takes focus. |
| `android:includeFontPadding` | boolean |  | Leave enough room for ascenders and descenders instead of using the font ascent and descent strictly. (Normally true). |
| `android:maxLength` | integer |  | Set an input filter to constrain the text length to the specified number. |
| `android:shadowColor` | color |  | Place a blurred shadow of text underneath the text, drawn with the specified color. The text shadow produced does not interact with properties on View that are responsible for real time shadows, android.R.styleable#View_elevation elevation and android.R.styleable#View_translationZ translationZ. |
| `android:shadowDx` | float |  | Horizontal offset of the text shadow. |
| `android:shadowDy` | float |  | Vertical offset of the text shadow. |
| `android:shadowRadius` | float |  | Blur radius of the text shadow. |
| `android:autoLink` | flag | none / web / email / phone / map / all | Controls whether links such as urls and email addresses are automatically found and converted to clickable links. The default value is "none", disabling this feature. |
| `android:linksClickable` | boolean |  | If set to false, keeps the movement method from being set to the link movement method even if autoLink causes links to be found. |
| `android:numeric` | flag | integer / signed / decimal | If set, specifies that this TextView has a numeric input method. The default is false. [已废弃] Use inputType instead. |
| `android:digits` | string |  | If set, specifies that this TextView has a numeric input method and that these specific characters are the ones that it will accept. If this is set, numeric is implied to be true. The default is false. |
| `android:phoneNumber` | boolean |  | If set, specifies that this TextView has a phone number input method. The default is false. [已废弃] Use inputType instead. |
| `android:inputMethod` | string |  | If set, specifies that this TextView should use the specified input method (specified by fully-qualified class name). [已废弃] Use inputType instead. |
| `android:capitalize` | enum | none / sentences / words / characters | If set, specifies that this TextView has a textual input method and should automatically capitalize what the user types. The default is "none". [已废弃] Use inputType instead. |
| `android:autoText` | boolean |  | If set, specifies that this TextView has a textual input method and automatically corrects some common spelling errors. The default is "false". [已废弃] Use inputType instead. |
| `android:editable` | boolean |  | If set, specifies that this TextView has an input method. It will be a textual one unless it has otherwise been specified. For TextView, this is false by default. For EditText, it is true by default. [已废弃] Use inputType instead. |
| `android:freezesText` | boolean |  | If set, the text view will include its current complete text inside of its frozen icicle in addition to meta-data such as the current cursor position. By default this is disabled; it can be useful when the contents of a text view is not stored in a persistent place such as a content provider. For android.widget.EditText it is always enabled, regardless of the value of the attribute. |
| `android:ellipsize` | enum | none / start / middle / end / marquee | Where to ellipsize text. |
| `android:drawableTop` | reference\|color |  | The drawable to be drawn above the text. |
| `android:drawableBottom` | reference\|color |  | The drawable to be drawn below the text. |
| `android:drawableLeft` | reference\|color |  | The drawable to be drawn to the left of the text. |
| `android:drawableRight` | reference\|color |  | The drawable to be drawn to the right of the text. |
| `android:drawableStart` | reference\|color |  | The drawable to be drawn to the start of the text. |
| `android:drawableEnd` | reference\|color |  | The drawable to be drawn to the end of the text. |
| `android:drawablePadding` | dimension |  | The padding between the drawables and the text. |
| `android:drawableTint` | color |  | Tint to apply to the compound (left, top, etc.) drawables. |
| `android:drawableTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the compound (left, top, etc.) drawables tint. |
| `android:lineSpacingExtra` | dimension |  | Extra spacing between lines of text. The value will not be applied for the last line of text. |
| `android:lineSpacingMultiplier` | float |  | Extra spacing between lines of text, as a multiplier. The value will not be applied for the last line of text. |
| `android:lineHeight` | dimension |  | Explicit height between lines of text. If set, this will override the values set for lineSpacingExtra and lineSpacingMultiplier. |
| `android:firstBaselineToTopHeight` | dimension |  | Distance from the top of the TextView to the first text baseline. If set, this overrides the value set for paddingTop. |
| `android:lastBaselineToBottomHeight` | dimension |  | Distance from the bottom of the TextView to the last text baseline. If set, this overrides the value set for paddingBottom. |
| `android:marqueeRepeatLimit` | integer | marquee_forever | The number of times to repeat the marquee animation. Only applied if the TextView has marquee enabled. |
| `android:inputType` | flag | none / text / textCapCharacters / textCapWords / textCapSentences / textAutoCorrect / textAutoComplete / textMultiLine / textImeMultiLine / textNoSuggestions / textEnableTextConversionSuggestions / textUri / textEmailAddress / textEmailSubject / textShortMessage / textLongMessage / textPersonName / textPostalAddress / textPassword / textVisiblePassword / textWebEditText / textFilter / textPhonetic / textWebEmailAddress / textWebPassword / number / numberSigned / numberDecimal / numberPassword / phone / datetime / date / time | The type of data being placed in a text field, used to help an input method decide how to let the user enter text. The constants here correspond to those defined by android.text.InputType. Generally you can select a single value, though some can be combined together as indicated. Setting this attribute to anything besides none also implies that the text is editable. |
| `android:allowUndo` | boolean |  | Whether undo should be allowed for editable text. Defaults to true. |
| `android:imeOptions` | flag | normal / actionUnspecified / actionNone / actionGo / actionSearch / actionSend / actionNext / actionDone / actionPrevious / flagNoPersonalizedLearning / flagNoFullscreen / flagNavigatePrevious / flagNavigateNext / flagNoExtractUi / flagNoAccessoryAction / flagNoEnterAction / flagForceAscii | Additional features you can enable in an IME associated with an editor to improve the integration with your application. The constants here correspond to those defined by android.view.inputmethod.EditorInfo#imeOptions. |
| `android:privateImeOptions` | string |  | An addition content type description to supply to the input method attached to the text view, which is private to the implementation of the input method. This simply fills in the android.view.inputmethod.EditorInfo#privateImeOptions EditorInfo.privateImeOptions field when the input method is connected. |
| `android:imeActionLabel` | string |  | Supply a value for android.view.inputmethod.EditorInfo#actionLabel EditorInfo.actionLabel used when an input method is connected to the text view. |
| `android:imeActionId` | integer |  | Supply a value for android.view.inputmethod.EditorInfo#actionId EditorInfo.actionId used when an input method is connected to the text view. |
| `android:editorExtras` | reference |  | Reference to an android.R.styleable#InputExtras <input-extras> XML resource containing additional data to supply to an input method, which is private to the implementation of the input method. This simply fills in the android.view.inputmethod.EditorInfo#extras EditorInfo.extras field when the input method is connected. |
| `android:textSelectHandleLeft` | reference |  | Reference to a drawable that will be used to display a text selection anchor on the left side of a selection region. |
| `android:textSelectHandleRight` | reference |  | Reference to a drawable that will be used to display a text selection anchor on the right side of a selection region. |
| `android:textSelectHandle` | reference |  | Reference to a drawable that will be used to display a text selection anchor for positioning the cursor within text. |
| `android:textEditPasteWindowLayout` | reference |  | The layout of the view that is displayed on top of the cursor to paste inside a TextEdit field. |
| `android:textEditNoPasteWindowLayout` | reference |  | Variation of textEditPasteWindowLayout displayed when the clipboard is empty. |
| `android:textEditSidePasteWindowLayout` | reference |  | Used instead of textEditPasteWindowLayout when the window is moved on the side of the insertion cursor because it would be clipped if it were positioned on top. |
| `android:textEditSideNoPasteWindowLayout` | reference |  | Variation of textEditSidePasteWindowLayout displayed when the clipboard is empty. |
| `android:textEditSuggestionItemLayout` | reference |  | Layout of the TextView item that will populate the suggestion popup window. |
| `android:textEditSuggestionContainerLayout` | reference |  | Layout of the container of the suggestion popup window. |
| `android:textEditSuggestionHighlightStyle` | reference |  | Text appearance of the focused words to be replaced by suggested word. |
| `android:textCursorDrawable` | reference |  | Reference to a drawable that will be drawn under the insertion cursor. |
| `android:textIsSelectable` | boolean |  | Indicates that the content of a non-editable TextView can be selected. Default value is false. EditText content is always selectable. |
| `android:textAllCaps` | boolean |  | Present the text in ALL CAPS. This may use a small-caps form when available. |
| `android:elegantTextHeight` | boolean |  | Elegant text height, especially for less compacted complex script text. |
| `android:fallbackLineSpacing` | boolean |  | Whether to respect the ascent and descent of the fallback fonts that are used in displaying the text. When true, fallback fonts that end up getting used can increase the ascent and descent of the lines that they are used on. |
| `android:letterSpacing` | float |  | Text letter-spacing. |
| `android:fontFeatureSettings` | string |  | Font feature settings. |
| `android:fontVariationSettings` | string |  | Font variation settings. |
| `android:breakStrategy` | enum | simple / high_quality / balanced | Break strategy (control over paragraph layout). |
| `android:hyphenationFrequency` | enum | none / normal / full / normalFast / fullFast | Frequency of automatic hyphenation. |
| `android:lineBreakStyle` | enum | none / loose / normal / strict | Specifies the strictness of line-breaking rules applied within an element. |
| `android:lineBreakWordStyle` | enum | none / phrase | Specifies the phrase-based breaking opportunities. |
| `android:autoSizeTextType` | enum | none / uniform | Specify the type of auto-size. Note that this feature is not supported by EditText, works only for TextView. |
| `android:autoSizeStepGranularity` | dimension |  | Specify the auto-size step size if `autoSizeTextType` is set to `uniform`. The default is 1px. Overwrites `autoSizePresetSizes` if set. |
| `android:autoSizePresetSizes` |  |  | Resource array of dimensions to be used in conjunction with `autoSizeTextType` set to `uniform`. Overrides `autoSizeStepGranularity` if set. |
| `android:autoSizeMinTextSize` | dimension |  | The minimum text size constraint to be used when auto-sizing text. |
| `android:autoSizeMaxTextSize` | dimension |  | The maximum text size constraint to be used when auto-sizing text. |
| `android:justificationMode` | enum | none / inter_word / inter_character | Mode for justification. |
| `android:useBoundsForWidth` | boolean |  | Whether to use width of bounding box as a source of automatic line breaking and drawing. If this value is false, the TextView determines the View width, drawing offset and automatic line breaking based on total advances as text widths. By setting true, use glyph bound's as a source of text width. @FlaggedApi("com.android.text.flags.use_bounds_for_width") |
| `android:shiftDrawingOffsetForStartOverhang` | boolean |  | Whether to shift the drawing offset for prevent clipping start drawing offset. This value is ignored when the useBoundsForWidth attribute is false. If this value is false, the TextView draws text from the zero X coordinate. This is useful for aligning multiple TextViews vertically. If this value is true, the TextView shift the drawing offset not to clip the stroke in the region where the X coordinate is negative. @FlaggedApi("com.android.text.flags.use_bounds_for_width") |
| `android:useLocalePreferredLineHeightForMinimum` | boolean |  | Whether to use the locale preferred line height for the minimum line height. This flag is useful for preventing jitter of entering letters into empty EditText. The line height of the text is determined by the font files used for drawing text in a line. However, in case of the empty text case, the line height cannot be determined and the default line height: usually it is came from a font of Latin script. By making this attribute to true, the TextView/EditText uses a line height that is likely used for the locale associated with the widget. For example, if the system locale is Japanese, the height of the EditText will be adjusted to meet the height of the Japanese font even if the text is empty. The default value for EditText is true if targetSdkVersion is android.os.Build.VERSION_CODE#VANILLA_ICE_CREAM or later, otherwise false. For other TextViews, the default value is false. @FlaggedApi("com.android.text.flags.fix_line_height_for_locale") |
| `android:checked` | boolean |  | Indicates the initial checked state of this button. |
| `android:button` | reference |  | Drawable used for the button graphic (for example, checkbox and radio button). |
| `android:buttonTint` | color |  | Tint to apply to the button graphic. |
| `android:buttonTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the button graphic tint. |
| `android:textOn` | string |  | The text for the button when it is checked. |
| `android:textOff` | string |  | The text for the button when it is not checked. |
| `android:disabledAlpha` | float |  | Default disabled alpha for widgets that set enabled/disabled alpha programmatically. |


### 1.12 ImageView


图片显示控件，ImageButton 的父类。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:src` | reference\|color |  | Sets a drawable as the content of this ImageView. |
| `android:scaleType` | enum | matrix / fitXY / fitStart / fitCenter / fitEnd / center / centerCrop / centerInside | Controls how the image should be resized or moved to match the size of this ImageView. See android.widget.ImageView.ScaleType |
| `android:adjustViewBounds` | boolean |  | Set this to true if you want the ImageView to adjust its bounds to preserve the aspect ratio of its drawable. |
| `android:maxWidth` | dimension |  | An optional argument to supply a maximum width for this view. See {see android.widget.ImageView#setMaxWidth} for details. |
| `android:maxHeight` | dimension |  | An optional argument to supply a maximum height for this view. |
| `android:tint` | color |  | The tinting color for the image. By default, the tint will blend using SRC_ATOP mode. Please note that for compatibility reasons, this is NOT consistent with the default SRC_IN tint mode used by android.widget.ImageView#setImageTintList and by similar tint attributes on other views. |
| `android:baselineAlignBottom` | boolean |  | If true, the image view will be baseline aligned with based on its bottom edge. |
| `android:cropToPadding` | boolean |  | If true, the image will be cropped to fit within its padding. |
| `android:baseline` | dimension |  | The offset of the baseline within this view. See {see android.view.View#getBaseline} for details |
| `android:drawableAlpha` | integer |  | @hide The alpha value (0-255) set on the ImageView's drawable. Equivalent to calling ImageView.setAlpha(int), not the same as View.setAlpha(float). |
| `android:tintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the image tint. |


**布局参数（`ViewGroup_Layout`）**：`android:layout_width`、`android:layout_height`


**布局参数（`ViewGroup_MarginLayout`）**：`android:layout_width`、`android:layout_height`、`android:layout_margin`、`android:layout_marginLeft`、`android:layout_marginTop`、`android:layout_marginRight`、`android:layout_marginBottom`、`android:layout_marginStart`、`android:layout_marginEnd`、`android:layout_marginHorizontal`、`android:layout_marginVertical`


### 1.13 ImageButton


图片按钮。AOSP 未单独定义属性，使用 ImageView 的。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:src` | reference\|color |  | Sets a drawable as the content of this ImageView. |
| `android:scaleType` | enum | matrix / fitXY / fitStart / fitCenter / fitEnd / center / centerCrop / centerInside | Controls how the image should be resized or moved to match the size of this ImageView. See android.widget.ImageView.ScaleType |
| `android:adjustViewBounds` | boolean |  | Set this to true if you want the ImageView to adjust its bounds to preserve the aspect ratio of its drawable. |
| `android:maxWidth` | dimension |  | An optional argument to supply a maximum width for this view. See {see android.widget.ImageView#setMaxWidth} for details. |
| `android:maxHeight` | dimension |  | An optional argument to supply a maximum height for this view. |
| `android:tint` | color |  | The tinting color for the image. By default, the tint will blend using SRC_ATOP mode. Please note that for compatibility reasons, this is NOT consistent with the default SRC_IN tint mode used by android.widget.ImageView#setImageTintList and by similar tint attributes on other views. |
| `android:baselineAlignBottom` | boolean |  | If true, the image view will be baseline aligned with based on its bottom edge. |
| `android:cropToPadding` | boolean |  | If true, the image will be cropped to fit within its padding. |
| `android:baseline` | dimension |  | The offset of the baseline within this view. See {see android.view.View#getBaseline} for details |
| `android:drawableAlpha` | integer |  | @hide The alpha value (0-255) set on the ImageView's drawable. Equivalent to calling ImageView.setAlpha(int), not the same as View.setAlpha(float). |
| `android:tintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the image tint. |


**布局参数（`ViewGroup_Layout`）**：`android:layout_width`、`android:layout_height`


**布局参数（`ViewGroup_MarginLayout`）**：`android:layout_width`、`android:layout_height`、`android:layout_margin`、`android:layout_marginLeft`、`android:layout_marginTop`、`android:layout_marginRight`、`android:layout_marginBottom`、`android:layout_marginStart`、`android:layout_marginEnd`、`android:layout_marginHorizontal`、`android:layout_marginVertical`


### 1.14 LinearLayout


线性布局，子项可用 layout_weight。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:animateLayoutChanges` | boolean |  | Defines whether changes in layout (caused by adding and removing items) should cause a LayoutTransition to run. When this flag is set to true, a default LayoutTransition object will be set on the ViewGroup container and default animations will run when these layout changes occur. |
| `android:clipChildren` | boolean |  | Defines whether a child is limited to draw inside of its bounds or not. This is useful with animations that scale the size of the children to more than 100% for instance. In such a case, this property should be set to false to allow the children to draw outside of their bounds. The default value of this property is true. |
| `android:clipToPadding` | boolean |  | Defines whether the ViewGroup will clip its children and resize (but not clip) any EdgeEffect to its padding, if padding is not zero. This property is set to true by default. |
| `android:layoutAnimation` | reference |  | Defines the layout animation to use the first time the ViewGroup is laid out. Layout animations can also be started manually after the first layout. |
| `android:animationCache` | boolean |  | Defines whether layout animations should create a drawing cache for their children. Enabling the animation cache consumes more memory and requires a longer initialization but provides better performance. The animation cache is enabled by default. |
| `android:persistentDrawingCache` | flag | none / animation / scrolling / all | Defines the persistence of the drawing cache. The drawing cache might be enabled by a ViewGroup for all its children in specific situations (for instance during a scrolling.) This property lets you persist the cache in memory after its initial usage. Persisting the cache consumes more memory but may prevent frequent garbage collection if the cache is created over and over again. By default the persistence is set to scrolling. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:alwaysDrawnWithCache` | boolean |  | Defines whether the ViewGroup should always draw its children using their drawing cache or not. The default value is true. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:addStatesFromChildren` | boolean |  | Sets whether this ViewGroup's drawable states also include its children's drawable states. This is used, for example, to make a group appear to be focused when its child EditText or button is focused. |
| `android:descendantFocusability` | enum | beforeDescendants / afterDescendants / blocksDescendants | Defines the relationship between the ViewGroup and its descendants when looking for a View to take focus. |
| `android:touchscreenBlocksFocus` | boolean |  | Set to true if this ViewGroup blocks focus in the presence of a touchscreen. |
| `android:splitMotionEvents` | boolean |  | Sets whether this ViewGroup should split MotionEvents to separate child views during touch event dispatch. If false (default prior to HONEYCOMB), touch events will be dispatched to the child view where the first pointer went down until the last pointer goes up. If true (default for HONEYCOMB and later), touch events may be dispatched to multiple children. MotionEvents for each pointer will be dispatched to the child view where the initial ACTION_DOWN event happened. See android.view.ViewGroup#setMotionEventSplittingEnabled(boolean) for more information. |
| `android:layoutMode` | enum | clipBounds / opticalBounds | Defines the layout mode of this ViewGroup. |
| `android:transitionGroup` | boolean |  | Sets whether or not this ViewGroup should be treated as a single entity when doing an Activity transition. Typically, the elements inside a ViewGroup are each transitioned from the scene individually. The default for a ViewGroup is false unless it has a background. See android.app.ActivityOptions#makeSceneTransitionAnimation(android.app.Activity, android.view.View, String) for more information. Corresponds to android.view.ViewGroup#setTransitionGroup(boolean). |
| `android:orientation` | enum | horizontal / vertical | Standard orientation constant. |
| `android:gravity` | flag | top / bottom / left / right / center_vertical / fill_vertical / center_horizontal / fill_horizontal / center / fill / clip_vertical / clip_horizontal / start / end | Specifies how an object should position its content, on both the X and Y axes, within its own bounds. |
| `android:baselineAligned` | boolean |  | When set to false, prevents the layout from aligning its children's baselines. This attribute is particularly useful when the children use different values for gravity. The default value is true. |
| `android:baselineAlignedChildIndex` | integer |  | When a linear layout is part of another layout that is baseline aligned, it can specify which of its children to baseline align to (that is, which child TextView). |
| `android:weightSum` | float |  | Defines the maximum weight sum. If unspecified, the sum is computed by adding the layout_weight of all of the children. This can be used for instance to give a single child 50% of the total available space by giving it a layout_weight of 0.5 and setting the weightSum to 1.0. |
| `android:measureWithLargestChild` | boolean |  | When set to true, all children with a weight will be considered having the minimum size of the largest child. If false, all children are measured normally. |
| `android:divider` | reference\|color |  | Drawable to use as a vertical divider between buttons. |
| `android:showDividers` | flag | none / beginning / middle / end | Setting for which dividers to show. |
| `android:dividerPadding` | dimension |  | Size of padding on either end of a divider. |


### 1.15 RelativeLayout


相对布局，子项通过 layout_* 相对定位。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:animateLayoutChanges` | boolean |  | Defines whether changes in layout (caused by adding and removing items) should cause a LayoutTransition to run. When this flag is set to true, a default LayoutTransition object will be set on the ViewGroup container and default animations will run when these layout changes occur. |
| `android:clipChildren` | boolean |  | Defines whether a child is limited to draw inside of its bounds or not. This is useful with animations that scale the size of the children to more than 100% for instance. In such a case, this property should be set to false to allow the children to draw outside of their bounds. The default value of this property is true. |
| `android:clipToPadding` | boolean |  | Defines whether the ViewGroup will clip its children and resize (but not clip) any EdgeEffect to its padding, if padding is not zero. This property is set to true by default. |
| `android:layoutAnimation` | reference |  | Defines the layout animation to use the first time the ViewGroup is laid out. Layout animations can also be started manually after the first layout. |
| `android:animationCache` | boolean |  | Defines whether layout animations should create a drawing cache for their children. Enabling the animation cache consumes more memory and requires a longer initialization but provides better performance. The animation cache is enabled by default. |
| `android:persistentDrawingCache` | flag | none / animation / scrolling / all | Defines the persistence of the drawing cache. The drawing cache might be enabled by a ViewGroup for all its children in specific situations (for instance during a scrolling.) This property lets you persist the cache in memory after its initial usage. Persisting the cache consumes more memory but may prevent frequent garbage collection if the cache is created over and over again. By default the persistence is set to scrolling. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:alwaysDrawnWithCache` | boolean |  | Defines whether the ViewGroup should always draw its children using their drawing cache or not. The default value is true. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:addStatesFromChildren` | boolean |  | Sets whether this ViewGroup's drawable states also include its children's drawable states. This is used, for example, to make a group appear to be focused when its child EditText or button is focused. |
| `android:descendantFocusability` | enum | beforeDescendants / afterDescendants / blocksDescendants | Defines the relationship between the ViewGroup and its descendants when looking for a View to take focus. |
| `android:touchscreenBlocksFocus` | boolean |  | Set to true if this ViewGroup blocks focus in the presence of a touchscreen. |
| `android:splitMotionEvents` | boolean |  | Sets whether this ViewGroup should split MotionEvents to separate child views during touch event dispatch. If false (default prior to HONEYCOMB), touch events will be dispatched to the child view where the first pointer went down until the last pointer goes up. If true (default for HONEYCOMB and later), touch events may be dispatched to multiple children. MotionEvents for each pointer will be dispatched to the child view where the initial ACTION_DOWN event happened. See android.view.ViewGroup#setMotionEventSplittingEnabled(boolean) for more information. |
| `android:layoutMode` | enum | clipBounds / opticalBounds | Defines the layout mode of this ViewGroup. |
| `android:transitionGroup` | boolean |  | Sets whether or not this ViewGroup should be treated as a single entity when doing an Activity transition. Typically, the elements inside a ViewGroup are each transitioned from the scene individually. The default for a ViewGroup is false unless it has a background. See android.app.ActivityOptions#makeSceneTransitionAnimation(android.app.Activity, android.view.View, String) for more information. Corresponds to android.view.ViewGroup#setTransitionGroup(boolean). |
| `android:gravity` | flag | top / bottom / left / right / center_vertical / fill_vertical / center_horizontal / fill_horizontal / center / fill / clip_vertical / clip_horizontal / start / end | Specifies how an object should position its content, on both the X and Y axes, within its own bounds. |
| `android:ignoreGravity` | reference |  | Indicates what view should not be affected by gravity. |


### 1.16 FrameLayout


帧布局，子项层叠。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:animateLayoutChanges` | boolean |  | Defines whether changes in layout (caused by adding and removing items) should cause a LayoutTransition to run. When this flag is set to true, a default LayoutTransition object will be set on the ViewGroup container and default animations will run when these layout changes occur. |
| `android:clipChildren` | boolean |  | Defines whether a child is limited to draw inside of its bounds or not. This is useful with animations that scale the size of the children to more than 100% for instance. In such a case, this property should be set to false to allow the children to draw outside of their bounds. The default value of this property is true. |
| `android:clipToPadding` | boolean |  | Defines whether the ViewGroup will clip its children and resize (but not clip) any EdgeEffect to its padding, if padding is not zero. This property is set to true by default. |
| `android:layoutAnimation` | reference |  | Defines the layout animation to use the first time the ViewGroup is laid out. Layout animations can also be started manually after the first layout. |
| `android:animationCache` | boolean |  | Defines whether layout animations should create a drawing cache for their children. Enabling the animation cache consumes more memory and requires a longer initialization but provides better performance. The animation cache is enabled by default. |
| `android:persistentDrawingCache` | flag | none / animation / scrolling / all | Defines the persistence of the drawing cache. The drawing cache might be enabled by a ViewGroup for all its children in specific situations (for instance during a scrolling.) This property lets you persist the cache in memory after its initial usage. Persisting the cache consumes more memory but may prevent frequent garbage collection if the cache is created over and over again. By default the persistence is set to scrolling. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:alwaysDrawnWithCache` | boolean |  | Defines whether the ViewGroup should always draw its children using their drawing cache or not. The default value is true. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:addStatesFromChildren` | boolean |  | Sets whether this ViewGroup's drawable states also include its children's drawable states. This is used, for example, to make a group appear to be focused when its child EditText or button is focused. |
| `android:descendantFocusability` | enum | beforeDescendants / afterDescendants / blocksDescendants | Defines the relationship between the ViewGroup and its descendants when looking for a View to take focus. |
| `android:touchscreenBlocksFocus` | boolean |  | Set to true if this ViewGroup blocks focus in the presence of a touchscreen. |
| `android:splitMotionEvents` | boolean |  | Sets whether this ViewGroup should split MotionEvents to separate child views during touch event dispatch. If false (default prior to HONEYCOMB), touch events will be dispatched to the child view where the first pointer went down until the last pointer goes up. If true (default for HONEYCOMB and later), touch events may be dispatched to multiple children. MotionEvents for each pointer will be dispatched to the child view where the initial ACTION_DOWN event happened. See android.view.ViewGroup#setMotionEventSplittingEnabled(boolean) for more information. |
| `android:layoutMode` | enum | clipBounds / opticalBounds | Defines the layout mode of this ViewGroup. |
| `android:transitionGroup` | boolean |  | Sets whether or not this ViewGroup should be treated as a single entity when doing an Activity transition. Typically, the elements inside a ViewGroup are each transitioned from the scene individually. The default for a ViewGroup is false unless it has a background. See android.app.ActivityOptions#makeSceneTransitionAnimation(android.app.Activity, android.view.View, String) for more information. Corresponds to android.view.ViewGroup#setTransitionGroup(boolean). |
| `android:measureAllChildren` | boolean |  | Determines whether to measure all children or just those in the VISIBLE or INVISIBLE state when measuring. Defaults to false. |


### 1.17 GridLayout


网格布局。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:animateLayoutChanges` | boolean |  | Defines whether changes in layout (caused by adding and removing items) should cause a LayoutTransition to run. When this flag is set to true, a default LayoutTransition object will be set on the ViewGroup container and default animations will run when these layout changes occur. |
| `android:clipChildren` | boolean |  | Defines whether a child is limited to draw inside of its bounds or not. This is useful with animations that scale the size of the children to more than 100% for instance. In such a case, this property should be set to false to allow the children to draw outside of their bounds. The default value of this property is true. |
| `android:clipToPadding` | boolean |  | Defines whether the ViewGroup will clip its children and resize (but not clip) any EdgeEffect to its padding, if padding is not zero. This property is set to true by default. |
| `android:layoutAnimation` | reference |  | Defines the layout animation to use the first time the ViewGroup is laid out. Layout animations can also be started manually after the first layout. |
| `android:animationCache` | boolean |  | Defines whether layout animations should create a drawing cache for their children. Enabling the animation cache consumes more memory and requires a longer initialization but provides better performance. The animation cache is enabled by default. |
| `android:persistentDrawingCache` | flag | none / animation / scrolling / all | Defines the persistence of the drawing cache. The drawing cache might be enabled by a ViewGroup for all its children in specific situations (for instance during a scrolling.) This property lets you persist the cache in memory after its initial usage. Persisting the cache consumes more memory but may prevent frequent garbage collection if the cache is created over and over again. By default the persistence is set to scrolling. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:alwaysDrawnWithCache` | boolean |  | Defines whether the ViewGroup should always draw its children using their drawing cache or not. The default value is true. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:addStatesFromChildren` | boolean |  | Sets whether this ViewGroup's drawable states also include its children's drawable states. This is used, for example, to make a group appear to be focused when its child EditText or button is focused. |
| `android:descendantFocusability` | enum | beforeDescendants / afterDescendants / blocksDescendants | Defines the relationship between the ViewGroup and its descendants when looking for a View to take focus. |
| `android:touchscreenBlocksFocus` | boolean |  | Set to true if this ViewGroup blocks focus in the presence of a touchscreen. |
| `android:splitMotionEvents` | boolean |  | Sets whether this ViewGroup should split MotionEvents to separate child views during touch event dispatch. If false (default prior to HONEYCOMB), touch events will be dispatched to the child view where the first pointer went down until the last pointer goes up. If true (default for HONEYCOMB and later), touch events may be dispatched to multiple children. MotionEvents for each pointer will be dispatched to the child view where the initial ACTION_DOWN event happened. See android.view.ViewGroup#setMotionEventSplittingEnabled(boolean) for more information. |
| `android:layoutMode` | enum | clipBounds / opticalBounds | Defines the layout mode of this ViewGroup. |
| `android:transitionGroup` | boolean |  | Sets whether or not this ViewGroup should be treated as a single entity when doing an Activity transition. Typically, the elements inside a ViewGroup are each transitioned from the scene individually. The default for a ViewGroup is false unless it has a background. See android.app.ActivityOptions#makeSceneTransitionAnimation(android.app.Activity, android.view.View, String) for more information. Corresponds to android.view.ViewGroup#setTransitionGroup(boolean). |
| `android:orientation` | enum | horizontal / vertical | Standard orientation constant. |
| `android:rowCount` | integer |  | The maximum number of rows to create when automatically positioning children. |
| `android:columnCount` | integer |  | The maximum number of columns to create when automatically positioning children. |
| `android:useDefaultMargins` | boolean |  | When set to true, tells GridLayout to use default margins when none are specified in a view's layout parameters. The default value is false. See android.widget.GridLayout#setUseDefaultMargins(boolean). |
| `android:alignmentMode` | enum | alignBounds / alignMargins | Alignment constants. |
| `android:rowOrderPreserved` | boolean |  | When set to true, forces row boundaries to appear in the same order as row indices. The default is true. See android.widget.GridLayout#setRowOrderPreserved(boolean). |
| `android:columnOrderPreserved` | boolean |  | When set to true, forces column boundaries to appear in the same order as column indices. The default is true. See android.widget.GridLayout#setColumnOrderPreserved(boolean). |


### 1.18 TableLayout


表格布局（继承 LinearLayout）。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:animateLayoutChanges` | boolean |  | Defines whether changes in layout (caused by adding and removing items) should cause a LayoutTransition to run. When this flag is set to true, a default LayoutTransition object will be set on the ViewGroup container and default animations will run when these layout changes occur. |
| `android:clipChildren` | boolean |  | Defines whether a child is limited to draw inside of its bounds or not. This is useful with animations that scale the size of the children to more than 100% for instance. In such a case, this property should be set to false to allow the children to draw outside of their bounds. The default value of this property is true. |
| `android:clipToPadding` | boolean |  | Defines whether the ViewGroup will clip its children and resize (but not clip) any EdgeEffect to its padding, if padding is not zero. This property is set to true by default. |
| `android:layoutAnimation` | reference |  | Defines the layout animation to use the first time the ViewGroup is laid out. Layout animations can also be started manually after the first layout. |
| `android:animationCache` | boolean |  | Defines whether layout animations should create a drawing cache for their children. Enabling the animation cache consumes more memory and requires a longer initialization but provides better performance. The animation cache is enabled by default. |
| `android:persistentDrawingCache` | flag | none / animation / scrolling / all | Defines the persistence of the drawing cache. The drawing cache might be enabled by a ViewGroup for all its children in specific situations (for instance during a scrolling.) This property lets you persist the cache in memory after its initial usage. Persisting the cache consumes more memory but may prevent frequent garbage collection if the cache is created over and over again. By default the persistence is set to scrolling. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:alwaysDrawnWithCache` | boolean |  | Defines whether the ViewGroup should always draw its children using their drawing cache or not. The default value is true. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:addStatesFromChildren` | boolean |  | Sets whether this ViewGroup's drawable states also include its children's drawable states. This is used, for example, to make a group appear to be focused when its child EditText or button is focused. |
| `android:descendantFocusability` | enum | beforeDescendants / afterDescendants / blocksDescendants | Defines the relationship between the ViewGroup and its descendants when looking for a View to take focus. |
| `android:touchscreenBlocksFocus` | boolean |  | Set to true if this ViewGroup blocks focus in the presence of a touchscreen. |
| `android:splitMotionEvents` | boolean |  | Sets whether this ViewGroup should split MotionEvents to separate child views during touch event dispatch. If false (default prior to HONEYCOMB), touch events will be dispatched to the child view where the first pointer went down until the last pointer goes up. If true (default for HONEYCOMB and later), touch events may be dispatched to multiple children. MotionEvents for each pointer will be dispatched to the child view where the initial ACTION_DOWN event happened. See android.view.ViewGroup#setMotionEventSplittingEnabled(boolean) for more information. |
| `android:layoutMode` | enum | clipBounds / opticalBounds | Defines the layout mode of this ViewGroup. |
| `android:transitionGroup` | boolean |  | Sets whether or not this ViewGroup should be treated as a single entity when doing an Activity transition. Typically, the elements inside a ViewGroup are each transitioned from the scene individually. The default for a ViewGroup is false unless it has a background. See android.app.ActivityOptions#makeSceneTransitionAnimation(android.app.Activity, android.view.View, String) for more information. Corresponds to android.view.ViewGroup#setTransitionGroup(boolean). |
| `android:orientation` | enum | horizontal / vertical | Standard orientation constant. |
| `android:gravity` | flag | top / bottom / left / right / center_vertical / fill_vertical / center_horizontal / fill_horizontal / center / fill / clip_vertical / clip_horizontal / start / end | Specifies how an object should position its content, on both the X and Y axes, within its own bounds. |
| `android:baselineAligned` | boolean |  | When set to false, prevents the layout from aligning its children's baselines. This attribute is particularly useful when the children use different values for gravity. The default value is true. |
| `android:baselineAlignedChildIndex` | integer |  | When a linear layout is part of another layout that is baseline aligned, it can specify which of its children to baseline align to (that is, which child TextView). |
| `android:weightSum` | float |  | Defines the maximum weight sum. If unspecified, the sum is computed by adding the layout_weight of all of the children. This can be used for instance to give a single child 50% of the total available space by giving it a layout_weight of 0.5 and setting the weightSum to 1.0. |
| `android:measureWithLargestChild` | boolean |  | When set to true, all children with a weight will be considered having the minimum size of the largest child. If false, all children are measured normally. |
| `android:divider` | reference\|color |  | Drawable to use as a vertical divider between buttons. |
| `android:showDividers` | flag | none / beginning / middle / end | Setting for which dividers to show. |
| `android:dividerPadding` | dimension |  | Size of padding on either end of a divider. |
| `android:stretchColumns` | string |  | The zero-based index of the columns to stretch. The column indices must be separated by a comma: 1, 2, 5. Illegal and duplicate indices are ignored. You can stretch all columns by using the value "*" instead. Note that a column can be marked stretchable and shrinkable at the same time. |
| `android:shrinkColumns` | string |  | The zero-based index of the columns to shrink. The column indices must be separated by a comma: 1, 2, 5. Illegal and duplicate indices are ignored. You can shrink all columns by using the value "*" instead. Note that a column can be marked stretchable and shrinkable at the same time. |
| `android:collapseColumns` | string |  | The zero-based index of the columns to collapse. The column indices must be separated by a comma: 1, 2, 5. Illegal and duplicate indices are ignored. |


### 1.19 TableRow


表格行（继承 LinearLayout）。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:animateLayoutChanges` | boolean |  | Defines whether changes in layout (caused by adding and removing items) should cause a LayoutTransition to run. When this flag is set to true, a default LayoutTransition object will be set on the ViewGroup container and default animations will run when these layout changes occur. |
| `android:clipChildren` | boolean |  | Defines whether a child is limited to draw inside of its bounds or not. This is useful with animations that scale the size of the children to more than 100% for instance. In such a case, this property should be set to false to allow the children to draw outside of their bounds. The default value of this property is true. |
| `android:clipToPadding` | boolean |  | Defines whether the ViewGroup will clip its children and resize (but not clip) any EdgeEffect to its padding, if padding is not zero. This property is set to true by default. |
| `android:layoutAnimation` | reference |  | Defines the layout animation to use the first time the ViewGroup is laid out. Layout animations can also be started manually after the first layout. |
| `android:animationCache` | boolean |  | Defines whether layout animations should create a drawing cache for their children. Enabling the animation cache consumes more memory and requires a longer initialization but provides better performance. The animation cache is enabled by default. |
| `android:persistentDrawingCache` | flag | none / animation / scrolling / all | Defines the persistence of the drawing cache. The drawing cache might be enabled by a ViewGroup for all its children in specific situations (for instance during a scrolling.) This property lets you persist the cache in memory after its initial usage. Persisting the cache consumes more memory but may prevent frequent garbage collection if the cache is created over and over again. By default the persistence is set to scrolling. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:alwaysDrawnWithCache` | boolean |  | Defines whether the ViewGroup should always draw its children using their drawing cache or not. The default value is true. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:addStatesFromChildren` | boolean |  | Sets whether this ViewGroup's drawable states also include its children's drawable states. This is used, for example, to make a group appear to be focused when its child EditText or button is focused. |
| `android:descendantFocusability` | enum | beforeDescendants / afterDescendants / blocksDescendants | Defines the relationship between the ViewGroup and its descendants when looking for a View to take focus. |
| `android:touchscreenBlocksFocus` | boolean |  | Set to true if this ViewGroup blocks focus in the presence of a touchscreen. |
| `android:splitMotionEvents` | boolean |  | Sets whether this ViewGroup should split MotionEvents to separate child views during touch event dispatch. If false (default prior to HONEYCOMB), touch events will be dispatched to the child view where the first pointer went down until the last pointer goes up. If true (default for HONEYCOMB and later), touch events may be dispatched to multiple children. MotionEvents for each pointer will be dispatched to the child view where the initial ACTION_DOWN event happened. See android.view.ViewGroup#setMotionEventSplittingEnabled(boolean) for more information. |
| `android:layoutMode` | enum | clipBounds / opticalBounds | Defines the layout mode of this ViewGroup. |
| `android:transitionGroup` | boolean |  | Sets whether or not this ViewGroup should be treated as a single entity when doing an Activity transition. Typically, the elements inside a ViewGroup are each transitioned from the scene individually. The default for a ViewGroup is false unless it has a background. See android.app.ActivityOptions#makeSceneTransitionAnimation(android.app.Activity, android.view.View, String) for more information. Corresponds to android.view.ViewGroup#setTransitionGroup(boolean). |
| `android:orientation` | enum | horizontal / vertical | Standard orientation constant. |
| `android:gravity` | flag | top / bottom / left / right / center_vertical / fill_vertical / center_horizontal / fill_horizontal / center / fill / clip_vertical / clip_horizontal / start / end | Specifies how an object should position its content, on both the X and Y axes, within its own bounds. |
| `android:baselineAligned` | boolean |  | When set to false, prevents the layout from aligning its children's baselines. This attribute is particularly useful when the children use different values for gravity. The default value is true. |
| `android:baselineAlignedChildIndex` | integer |  | When a linear layout is part of another layout that is baseline aligned, it can specify which of its children to baseline align to (that is, which child TextView). |
| `android:weightSum` | float |  | Defines the maximum weight sum. If unspecified, the sum is computed by adding the layout_weight of all of the children. This can be used for instance to give a single child 50% of the total available space by giving it a layout_weight of 0.5 and setting the weightSum to 1.0. |
| `android:measureWithLargestChild` | boolean |  | When set to true, all children with a weight will be considered having the minimum size of the largest child. If false, all children are measured normally. |
| `android:divider` | reference\|color |  | Drawable to use as a vertical divider between buttons. |
| `android:showDividers` | flag | none / beginning / middle / end | Setting for which dividers to show. |
| `android:dividerPadding` | dimension |  | Size of padding on either end of a divider. |


### 1.20 ScrollView


垂直滚动容器（继承 FrameLayout），只能有一个直接子视图。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:animateLayoutChanges` | boolean |  | Defines whether changes in layout (caused by adding and removing items) should cause a LayoutTransition to run. When this flag is set to true, a default LayoutTransition object will be set on the ViewGroup container and default animations will run when these layout changes occur. |
| `android:clipChildren` | boolean |  | Defines whether a child is limited to draw inside of its bounds or not. This is useful with animations that scale the size of the children to more than 100% for instance. In such a case, this property should be set to false to allow the children to draw outside of their bounds. The default value of this property is true. |
| `android:clipToPadding` | boolean |  | Defines whether the ViewGroup will clip its children and resize (but not clip) any EdgeEffect to its padding, if padding is not zero. This property is set to true by default. |
| `android:layoutAnimation` | reference |  | Defines the layout animation to use the first time the ViewGroup is laid out. Layout animations can also be started manually after the first layout. |
| `android:animationCache` | boolean |  | Defines whether layout animations should create a drawing cache for their children. Enabling the animation cache consumes more memory and requires a longer initialization but provides better performance. The animation cache is enabled by default. |
| `android:persistentDrawingCache` | flag | none / animation / scrolling / all | Defines the persistence of the drawing cache. The drawing cache might be enabled by a ViewGroup for all its children in specific situations (for instance during a scrolling.) This property lets you persist the cache in memory after its initial usage. Persisting the cache consumes more memory but may prevent frequent garbage collection if the cache is created over and over again. By default the persistence is set to scrolling. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:alwaysDrawnWithCache` | boolean |  | Defines whether the ViewGroup should always draw its children using their drawing cache or not. The default value is true. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:addStatesFromChildren` | boolean |  | Sets whether this ViewGroup's drawable states also include its children's drawable states. This is used, for example, to make a group appear to be focused when its child EditText or button is focused. |
| `android:descendantFocusability` | enum | beforeDescendants / afterDescendants / blocksDescendants | Defines the relationship between the ViewGroup and its descendants when looking for a View to take focus. |
| `android:touchscreenBlocksFocus` | boolean |  | Set to true if this ViewGroup blocks focus in the presence of a touchscreen. |
| `android:splitMotionEvents` | boolean |  | Sets whether this ViewGroup should split MotionEvents to separate child views during touch event dispatch. If false (default prior to HONEYCOMB), touch events will be dispatched to the child view where the first pointer went down until the last pointer goes up. If true (default for HONEYCOMB and later), touch events may be dispatched to multiple children. MotionEvents for each pointer will be dispatched to the child view where the initial ACTION_DOWN event happened. See android.view.ViewGroup#setMotionEventSplittingEnabled(boolean) for more information. |
| `android:layoutMode` | enum | clipBounds / opticalBounds | Defines the layout mode of this ViewGroup. |
| `android:transitionGroup` | boolean |  | Sets whether or not this ViewGroup should be treated as a single entity when doing an Activity transition. Typically, the elements inside a ViewGroup are each transitioned from the scene individually. The default for a ViewGroup is false unless it has a background. See android.app.ActivityOptions#makeSceneTransitionAnimation(android.app.Activity, android.view.View, String) for more information. Corresponds to android.view.ViewGroup#setTransitionGroup(boolean). |
| `android:measureAllChildren` | boolean |  | Determines whether to measure all children or just those in the VISIBLE or INVISIBLE state when measuring. Defaults to false. |
| `android:fillViewport` | boolean |  | Defines whether the scrollview should stretch its content to fill the viewport. |


### 1.21 HorizontalScrollView


水平滚动容器。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:animateLayoutChanges` | boolean |  | Defines whether changes in layout (caused by adding and removing items) should cause a LayoutTransition to run. When this flag is set to true, a default LayoutTransition object will be set on the ViewGroup container and default animations will run when these layout changes occur. |
| `android:clipChildren` | boolean |  | Defines whether a child is limited to draw inside of its bounds or not. This is useful with animations that scale the size of the children to more than 100% for instance. In such a case, this property should be set to false to allow the children to draw outside of their bounds. The default value of this property is true. |
| `android:clipToPadding` | boolean |  | Defines whether the ViewGroup will clip its children and resize (but not clip) any EdgeEffect to its padding, if padding is not zero. This property is set to true by default. |
| `android:layoutAnimation` | reference |  | Defines the layout animation to use the first time the ViewGroup is laid out. Layout animations can also be started manually after the first layout. |
| `android:animationCache` | boolean |  | Defines whether layout animations should create a drawing cache for their children. Enabling the animation cache consumes more memory and requires a longer initialization but provides better performance. The animation cache is enabled by default. |
| `android:persistentDrawingCache` | flag | none / animation / scrolling / all | Defines the persistence of the drawing cache. The drawing cache might be enabled by a ViewGroup for all its children in specific situations (for instance during a scrolling.) This property lets you persist the cache in memory after its initial usage. Persisting the cache consumes more memory but may prevent frequent garbage collection if the cache is created over and over again. By default the persistence is set to scrolling. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:alwaysDrawnWithCache` | boolean |  | Defines whether the ViewGroup should always draw its children using their drawing cache or not. The default value is true. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:addStatesFromChildren` | boolean |  | Sets whether this ViewGroup's drawable states also include its children's drawable states. This is used, for example, to make a group appear to be focused when its child EditText or button is focused. |
| `android:descendantFocusability` | enum | beforeDescendants / afterDescendants / blocksDescendants | Defines the relationship between the ViewGroup and its descendants when looking for a View to take focus. |
| `android:touchscreenBlocksFocus` | boolean |  | Set to true if this ViewGroup blocks focus in the presence of a touchscreen. |
| `android:splitMotionEvents` | boolean |  | Sets whether this ViewGroup should split MotionEvents to separate child views during touch event dispatch. If false (default prior to HONEYCOMB), touch events will be dispatched to the child view where the first pointer went down until the last pointer goes up. If true (default for HONEYCOMB and later), touch events may be dispatched to multiple children. MotionEvents for each pointer will be dispatched to the child view where the initial ACTION_DOWN event happened. See android.view.ViewGroup#setMotionEventSplittingEnabled(boolean) for more information. |
| `android:layoutMode` | enum | clipBounds / opticalBounds | Defines the layout mode of this ViewGroup. |
| `android:transitionGroup` | boolean |  | Sets whether or not this ViewGroup should be treated as a single entity when doing an Activity transition. Typically, the elements inside a ViewGroup are each transitioned from the scene individually. The default for a ViewGroup is false unless it has a background. See android.app.ActivityOptions#makeSceneTransitionAnimation(android.app.Activity, android.view.View, String) for more information. Corresponds to android.view.ViewGroup#setTransitionGroup(boolean). |
| `android:measureAllChildren` | boolean |  | Determines whether to measure all children or just those in the VISIBLE or INVISIBLE state when measuring. Defaults to false. |
| `android:fillViewport` | boolean |  | Defines whether the scrollview should stretch its content to fill the viewport. |


### 1.22 ListView


列表视图。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:animateLayoutChanges` | boolean |  | Defines whether changes in layout (caused by adding and removing items) should cause a LayoutTransition to run. When this flag is set to true, a default LayoutTransition object will be set on the ViewGroup container and default animations will run when these layout changes occur. |
| `android:clipChildren` | boolean |  | Defines whether a child is limited to draw inside of its bounds or not. This is useful with animations that scale the size of the children to more than 100% for instance. In such a case, this property should be set to false to allow the children to draw outside of their bounds. The default value of this property is true. |
| `android:clipToPadding` | boolean |  | Defines whether the ViewGroup will clip its children and resize (but not clip) any EdgeEffect to its padding, if padding is not zero. This property is set to true by default. |
| `android:layoutAnimation` | reference |  | Defines the layout animation to use the first time the ViewGroup is laid out. Layout animations can also be started manually after the first layout. |
| `android:animationCache` | boolean |  | Defines whether layout animations should create a drawing cache for their children. Enabling the animation cache consumes more memory and requires a longer initialization but provides better performance. The animation cache is enabled by default. |
| `android:persistentDrawingCache` | flag | none / animation / scrolling / all | Defines the persistence of the drawing cache. The drawing cache might be enabled by a ViewGroup for all its children in specific situations (for instance during a scrolling.) This property lets you persist the cache in memory after its initial usage. Persisting the cache consumes more memory but may prevent frequent garbage collection if the cache is created over and over again. By default the persistence is set to scrolling. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:alwaysDrawnWithCache` | boolean |  | Defines whether the ViewGroup should always draw its children using their drawing cache or not. The default value is true. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:addStatesFromChildren` | boolean |  | Sets whether this ViewGroup's drawable states also include its children's drawable states. This is used, for example, to make a group appear to be focused when its child EditText or button is focused. |
| `android:descendantFocusability` | enum | beforeDescendants / afterDescendants / blocksDescendants | Defines the relationship between the ViewGroup and its descendants when looking for a View to take focus. |
| `android:touchscreenBlocksFocus` | boolean |  | Set to true if this ViewGroup blocks focus in the presence of a touchscreen. |
| `android:splitMotionEvents` | boolean |  | Sets whether this ViewGroup should split MotionEvents to separate child views during touch event dispatch. If false (default prior to HONEYCOMB), touch events will be dispatched to the child view where the first pointer went down until the last pointer goes up. If true (default for HONEYCOMB and later), touch events may be dispatched to multiple children. MotionEvents for each pointer will be dispatched to the child view where the initial ACTION_DOWN event happened. See android.view.ViewGroup#setMotionEventSplittingEnabled(boolean) for more information. |
| `android:layoutMode` | enum | clipBounds / opticalBounds | Defines the layout mode of this ViewGroup. |
| `android:transitionGroup` | boolean |  | Sets whether or not this ViewGroup should be treated as a single entity when doing an Activity transition. Typically, the elements inside a ViewGroup are each transitioned from the scene individually. The default for a ViewGroup is false unless it has a background. See android.app.ActivityOptions#makeSceneTransitionAnimation(android.app.Activity, android.view.View, String) for more information. Corresponds to android.view.ViewGroup#setTransitionGroup(boolean). |
| `android:listSelector` | color\|reference |  | Drawable used to indicate the currently selected item in the list. |
| `android:drawSelectorOnTop` | boolean |  | When set to true, the selector will be drawn over the selected item. Otherwise the selector is drawn behind the selected item. The default value is false. |
| `android:stackFromBottom` | boolean |  | Used by ListView and GridView to stack their content from the bottom. |
| `android:scrollingCache` | boolean |  | When set to true, the list uses a drawing cache during scrolling. This makes the rendering faster but uses more memory. The default value is true. |
| `android:textFilterEnabled` | boolean |  | When set to true, the list will filter results as the user types. The List's adapter must support the Filterable interface for this to work. |
| `android:transcriptMode` | enum | disabled / normal / alwaysScroll | Sets the transcript mode for the list. In transcript mode, the list scrolls to the bottom to make new items visible when they are added. |
| `android:cacheColorHint` | color |  | Indicates that this list will always be drawn on top of solid, single-color opaque background. This allows the list to optimize drawing. |
| `android:fastScrollEnabled` | boolean |  | Enables the fast scroll thumb that can be dragged to quickly scroll through the list. |
| `android:fastScrollStyle` | reference |  | Specifies the style of the fast scroll decorations. |
| `android:smoothScrollbar` | boolean |  | When set to true, the list will use a more refined calculation method based on the pixels height of the items visible on screen. This property is set to true by default but should be set to false if your adapter will display items of varying heights. When this property is set to true and your adapter displays items of varying heights, the scrollbar thumb will change size as the user scrolls through the list. When set to false, the list will use only the number of items in the adapter and the number of items visible on screen to determine the scrollbar's properties. |
| `android:choiceMode` | enum | none / singleChoice / multipleChoice / multipleChoiceModal | Defines the choice behavior for the view. By default, lists do not have any choice behavior. By setting the choiceMode to singleChoice, the list allows up to one item to be in a chosen state. By setting the choiceMode to multipleChoice, the list allows any number of items to be chosen. Finally, by setting the choiceMode to multipleChoiceModal the list allows any number of items to be chosen in a special selection mode. The application will supply a android.widget.AbsListView.MultiChoiceModeListener using android.widget.AbsListView#setMultiChoiceModeListener to control the selection mode. This uses the android.view.ActionMode API. |
| `android:fastScrollAlwaysVisible` | boolean |  | When set to true, the list will always show the fast scroll interface. This setting implies fastScrollEnabled. |
| `android:entries` | reference |  | Reference to an array resource that will populate a list/adapter. |
| `android:divider` | reference\|color |  | Drawable to use as a vertical divider between buttons. |
| `android:dividerHeight` | dimension |  | Height of the divider. Will use the intrinsic height of the divider if this is not specified. |
| `android:headerDividersEnabled` | boolean |  | When set to false, the ListView will not draw the divider after each header view. The default value is true. |
| `android:footerDividersEnabled` | boolean |  | When set to false, the ListView will not draw the divider before each footer view. The default value is true. |
| `android:overScrollHeader` | reference\|color |  | Drawable to draw above list content. |
| `android:overScrollFooter` | reference\|color |  | Drawable to draw below list content. |


### 1.23 GridView


网格列表视图。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:animateLayoutChanges` | boolean |  | Defines whether changes in layout (caused by adding and removing items) should cause a LayoutTransition to run. When this flag is set to true, a default LayoutTransition object will be set on the ViewGroup container and default animations will run when these layout changes occur. |
| `android:clipChildren` | boolean |  | Defines whether a child is limited to draw inside of its bounds or not. This is useful with animations that scale the size of the children to more than 100% for instance. In such a case, this property should be set to false to allow the children to draw outside of their bounds. The default value of this property is true. |
| `android:clipToPadding` | boolean |  | Defines whether the ViewGroup will clip its children and resize (but not clip) any EdgeEffect to its padding, if padding is not zero. This property is set to true by default. |
| `android:layoutAnimation` | reference |  | Defines the layout animation to use the first time the ViewGroup is laid out. Layout animations can also be started manually after the first layout. |
| `android:animationCache` | boolean |  | Defines whether layout animations should create a drawing cache for their children. Enabling the animation cache consumes more memory and requires a longer initialization but provides better performance. The animation cache is enabled by default. |
| `android:persistentDrawingCache` | flag | none / animation / scrolling / all | Defines the persistence of the drawing cache. The drawing cache might be enabled by a ViewGroup for all its children in specific situations (for instance during a scrolling.) This property lets you persist the cache in memory after its initial usage. Persisting the cache consumes more memory but may prevent frequent garbage collection if the cache is created over and over again. By default the persistence is set to scrolling. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:alwaysDrawnWithCache` | boolean |  | Defines whether the ViewGroup should always draw its children using their drawing cache or not. The default value is true. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:addStatesFromChildren` | boolean |  | Sets whether this ViewGroup's drawable states also include its children's drawable states. This is used, for example, to make a group appear to be focused when its child EditText or button is focused. |
| `android:descendantFocusability` | enum | beforeDescendants / afterDescendants / blocksDescendants | Defines the relationship between the ViewGroup and its descendants when looking for a View to take focus. |
| `android:touchscreenBlocksFocus` | boolean |  | Set to true if this ViewGroup blocks focus in the presence of a touchscreen. |
| `android:splitMotionEvents` | boolean |  | Sets whether this ViewGroup should split MotionEvents to separate child views during touch event dispatch. If false (default prior to HONEYCOMB), touch events will be dispatched to the child view where the first pointer went down until the last pointer goes up. If true (default for HONEYCOMB and later), touch events may be dispatched to multiple children. MotionEvents for each pointer will be dispatched to the child view where the initial ACTION_DOWN event happened. See android.view.ViewGroup#setMotionEventSplittingEnabled(boolean) for more information. |
| `android:layoutMode` | enum | clipBounds / opticalBounds | Defines the layout mode of this ViewGroup. |
| `android:transitionGroup` | boolean |  | Sets whether or not this ViewGroup should be treated as a single entity when doing an Activity transition. Typically, the elements inside a ViewGroup are each transitioned from the scene individually. The default for a ViewGroup is false unless it has a background. See android.app.ActivityOptions#makeSceneTransitionAnimation(android.app.Activity, android.view.View, String) for more information. Corresponds to android.view.ViewGroup#setTransitionGroup(boolean). |
| `android:listSelector` | color\|reference |  | Drawable used to indicate the currently selected item in the list. |
| `android:drawSelectorOnTop` | boolean |  | When set to true, the selector will be drawn over the selected item. Otherwise the selector is drawn behind the selected item. The default value is false. |
| `android:stackFromBottom` | boolean |  | Used by ListView and GridView to stack their content from the bottom. |
| `android:scrollingCache` | boolean |  | When set to true, the list uses a drawing cache during scrolling. This makes the rendering faster but uses more memory. The default value is true. |
| `android:textFilterEnabled` | boolean |  | When set to true, the list will filter results as the user types. The List's adapter must support the Filterable interface for this to work. |
| `android:transcriptMode` | enum | disabled / normal / alwaysScroll | Sets the transcript mode for the list. In transcript mode, the list scrolls to the bottom to make new items visible when they are added. |
| `android:cacheColorHint` | color |  | Indicates that this list will always be drawn on top of solid, single-color opaque background. This allows the list to optimize drawing. |
| `android:fastScrollEnabled` | boolean |  | Enables the fast scroll thumb that can be dragged to quickly scroll through the list. |
| `android:fastScrollStyle` | reference |  | Specifies the style of the fast scroll decorations. |
| `android:smoothScrollbar` | boolean |  | When set to true, the list will use a more refined calculation method based on the pixels height of the items visible on screen. This property is set to true by default but should be set to false if your adapter will display items of varying heights. When this property is set to true and your adapter displays items of varying heights, the scrollbar thumb will change size as the user scrolls through the list. When set to false, the list will use only the number of items in the adapter and the number of items visible on screen to determine the scrollbar's properties. |
| `android:choiceMode` | enum | none / singleChoice / multipleChoice / multipleChoiceModal | Defines the choice behavior for the view. By default, lists do not have any choice behavior. By setting the choiceMode to singleChoice, the list allows up to one item to be in a chosen state. By setting the choiceMode to multipleChoice, the list allows any number of items to be chosen. Finally, by setting the choiceMode to multipleChoiceModal the list allows any number of items to be chosen in a special selection mode. The application will supply a android.widget.AbsListView.MultiChoiceModeListener using android.widget.AbsListView#setMultiChoiceModeListener to control the selection mode. This uses the android.view.ActionMode API. |
| `android:fastScrollAlwaysVisible` | boolean |  | When set to true, the list will always show the fast scroll interface. This setting implies fastScrollEnabled. |
| `android:horizontalSpacing` | dimension |  | Defines the default horizontal spacing between columns. |
| `android:verticalSpacing` | dimension |  | Defines the default vertical spacing between rows. |
| `android:stretchMode` | enum | none / spacingWidth / columnWidth / spacingWidthUniform | Defines how columns should stretch to fill the available empty space, if any. |
| `android:columnWidth` | dimension |  | Specifies the fixed width for each column. |
| `android:numColumns` | integer | auto_fit | Defines how many columns to show. |
| `android:gravity` | flag | top / bottom / left / right / center_vertical / fill_vertical / center_horizontal / fill_horizontal / center / fill / clip_vertical / clip_horizontal / start / end | Specifies how an object should position its content, on both the X and Y axes, within its own bounds. |


### 1.24 ExpandableListView


可展开列表。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:animateLayoutChanges` | boolean |  | Defines whether changes in layout (caused by adding and removing items) should cause a LayoutTransition to run. When this flag is set to true, a default LayoutTransition object will be set on the ViewGroup container and default animations will run when these layout changes occur. |
| `android:clipChildren` | boolean |  | Defines whether a child is limited to draw inside of its bounds or not. This is useful with animations that scale the size of the children to more than 100% for instance. In such a case, this property should be set to false to allow the children to draw outside of their bounds. The default value of this property is true. |
| `android:clipToPadding` | boolean |  | Defines whether the ViewGroup will clip its children and resize (but not clip) any EdgeEffect to its padding, if padding is not zero. This property is set to true by default. |
| `android:layoutAnimation` | reference |  | Defines the layout animation to use the first time the ViewGroup is laid out. Layout animations can also be started manually after the first layout. |
| `android:animationCache` | boolean |  | Defines whether layout animations should create a drawing cache for their children. Enabling the animation cache consumes more memory and requires a longer initialization but provides better performance. The animation cache is enabled by default. |
| `android:persistentDrawingCache` | flag | none / animation / scrolling / all | Defines the persistence of the drawing cache. The drawing cache might be enabled by a ViewGroup for all its children in specific situations (for instance during a scrolling.) This property lets you persist the cache in memory after its initial usage. Persisting the cache consumes more memory but may prevent frequent garbage collection if the cache is created over and over again. By default the persistence is set to scrolling. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:alwaysDrawnWithCache` | boolean |  | Defines whether the ViewGroup should always draw its children using their drawing cache or not. The default value is true. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:addStatesFromChildren` | boolean |  | Sets whether this ViewGroup's drawable states also include its children's drawable states. This is used, for example, to make a group appear to be focused when its child EditText or button is focused. |
| `android:descendantFocusability` | enum | beforeDescendants / afterDescendants / blocksDescendants | Defines the relationship between the ViewGroup and its descendants when looking for a View to take focus. |
| `android:touchscreenBlocksFocus` | boolean |  | Set to true if this ViewGroup blocks focus in the presence of a touchscreen. |
| `android:splitMotionEvents` | boolean |  | Sets whether this ViewGroup should split MotionEvents to separate child views during touch event dispatch. If false (default prior to HONEYCOMB), touch events will be dispatched to the child view where the first pointer went down until the last pointer goes up. If true (default for HONEYCOMB and later), touch events may be dispatched to multiple children. MotionEvents for each pointer will be dispatched to the child view where the initial ACTION_DOWN event happened. See android.view.ViewGroup#setMotionEventSplittingEnabled(boolean) for more information. |
| `android:layoutMode` | enum | clipBounds / opticalBounds | Defines the layout mode of this ViewGroup. |
| `android:transitionGroup` | boolean |  | Sets whether or not this ViewGroup should be treated as a single entity when doing an Activity transition. Typically, the elements inside a ViewGroup are each transitioned from the scene individually. The default for a ViewGroup is false unless it has a background. See android.app.ActivityOptions#makeSceneTransitionAnimation(android.app.Activity, android.view.View, String) for more information. Corresponds to android.view.ViewGroup#setTransitionGroup(boolean). |
| `android:listSelector` | color\|reference |  | Drawable used to indicate the currently selected item in the list. |
| `android:drawSelectorOnTop` | boolean |  | When set to true, the selector will be drawn over the selected item. Otherwise the selector is drawn behind the selected item. The default value is false. |
| `android:stackFromBottom` | boolean |  | Used by ListView and GridView to stack their content from the bottom. |
| `android:scrollingCache` | boolean |  | When set to true, the list uses a drawing cache during scrolling. This makes the rendering faster but uses more memory. The default value is true. |
| `android:textFilterEnabled` | boolean |  | When set to true, the list will filter results as the user types. The List's adapter must support the Filterable interface for this to work. |
| `android:transcriptMode` | enum | disabled / normal / alwaysScroll | Sets the transcript mode for the list. In transcript mode, the list scrolls to the bottom to make new items visible when they are added. |
| `android:cacheColorHint` | color |  | Indicates that this list will always be drawn on top of solid, single-color opaque background. This allows the list to optimize drawing. |
| `android:fastScrollEnabled` | boolean |  | Enables the fast scroll thumb that can be dragged to quickly scroll through the list. |
| `android:fastScrollStyle` | reference |  | Specifies the style of the fast scroll decorations. |
| `android:smoothScrollbar` | boolean |  | When set to true, the list will use a more refined calculation method based on the pixels height of the items visible on screen. This property is set to true by default but should be set to false if your adapter will display items of varying heights. When this property is set to true and your adapter displays items of varying heights, the scrollbar thumb will change size as the user scrolls through the list. When set to false, the list will use only the number of items in the adapter and the number of items visible on screen to determine the scrollbar's properties. |
| `android:choiceMode` | enum | none / singleChoice / multipleChoice / multipleChoiceModal | Defines the choice behavior for the view. By default, lists do not have any choice behavior. By setting the choiceMode to singleChoice, the list allows up to one item to be in a chosen state. By setting the choiceMode to multipleChoice, the list allows any number of items to be chosen. Finally, by setting the choiceMode to multipleChoiceModal the list allows any number of items to be chosen in a special selection mode. The application will supply a android.widget.AbsListView.MultiChoiceModeListener using android.widget.AbsListView#setMultiChoiceModeListener to control the selection mode. This uses the android.view.ActionMode API. |
| `android:fastScrollAlwaysVisible` | boolean |  | When set to true, the list will always show the fast scroll interface. This setting implies fastScrollEnabled. |
| `android:groupIndicator` | reference |  | Indicator shown beside the group View. This can be a stateful Drawable. |
| `android:childIndicator` | reference |  | Indicator shown beside the child View. This can be a stateful Drawable. |
| `android:indicatorLeft` | dimension |  | The left bound for an item's indicator. To specify a left bound specific to children, use childIndicatorLeft. |
| `android:indicatorRight` | dimension |  | The right bound for an item's indicator. To specify a right bound specific to children, use childIndicatorRight. |
| `android:childIndicatorLeft` | dimension |  | The left bound for a child's indicator. |
| `android:childIndicatorRight` | dimension |  | The right bound for a child's indicator. |
| `android:childDivider` | reference\|color |  | Drawable or color that is used as a divider for children. (It will drawn below and above child items.) The height of this will be the same as the height of the normal list item divider. |
| `android:indicatorStart` | dimension |  | The start bound for an item's indicator. To specify a start bound specific to children, use childIndicatorStart. |
| `android:indicatorEnd` | dimension |  | The end bound for an item's indicator. To specify a right bound specific to children, use childIndicatorEnd. |
| `android:childIndicatorStart` | dimension |  | The start bound for a child's indicator. |
| `android:childIndicatorEnd` | dimension |  | The end bound for a child's indicator. |


### 1.25 Spinner


下拉选择框。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:animateLayoutChanges` | boolean |  | Defines whether changes in layout (caused by adding and removing items) should cause a LayoutTransition to run. When this flag is set to true, a default LayoutTransition object will be set on the ViewGroup container and default animations will run when these layout changes occur. |
| `android:clipChildren` | boolean |  | Defines whether a child is limited to draw inside of its bounds or not. This is useful with animations that scale the size of the children to more than 100% for instance. In such a case, this property should be set to false to allow the children to draw outside of their bounds. The default value of this property is true. |
| `android:clipToPadding` | boolean |  | Defines whether the ViewGroup will clip its children and resize (but not clip) any EdgeEffect to its padding, if padding is not zero. This property is set to true by default. |
| `android:layoutAnimation` | reference |  | Defines the layout animation to use the first time the ViewGroup is laid out. Layout animations can also be started manually after the first layout. |
| `android:animationCache` | boolean |  | Defines whether layout animations should create a drawing cache for their children. Enabling the animation cache consumes more memory and requires a longer initialization but provides better performance. The animation cache is enabled by default. |
| `android:persistentDrawingCache` | flag | none / animation / scrolling / all | Defines the persistence of the drawing cache. The drawing cache might be enabled by a ViewGroup for all its children in specific situations (for instance during a scrolling.) This property lets you persist the cache in memory after its initial usage. Persisting the cache consumes more memory but may prevent frequent garbage collection if the cache is created over and over again. By default the persistence is set to scrolling. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:alwaysDrawnWithCache` | boolean |  | Defines whether the ViewGroup should always draw its children using their drawing cache or not. The default value is true. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:addStatesFromChildren` | boolean |  | Sets whether this ViewGroup's drawable states also include its children's drawable states. This is used, for example, to make a group appear to be focused when its child EditText or button is focused. |
| `android:descendantFocusability` | enum | beforeDescendants / afterDescendants / blocksDescendants | Defines the relationship between the ViewGroup and its descendants when looking for a View to take focus. |
| `android:touchscreenBlocksFocus` | boolean |  | Set to true if this ViewGroup blocks focus in the presence of a touchscreen. |
| `android:splitMotionEvents` | boolean |  | Sets whether this ViewGroup should split MotionEvents to separate child views during touch event dispatch. If false (default prior to HONEYCOMB), touch events will be dispatched to the child view where the first pointer went down until the last pointer goes up. If true (default for HONEYCOMB and later), touch events may be dispatched to multiple children. MotionEvents for each pointer will be dispatched to the child view where the initial ACTION_DOWN event happened. See android.view.ViewGroup#setMotionEventSplittingEnabled(boolean) for more information. |
| `android:layoutMode` | enum | clipBounds / opticalBounds | Defines the layout mode of this ViewGroup. |
| `android:transitionGroup` | boolean |  | Sets whether or not this ViewGroup should be treated as a single entity when doing an Activity transition. Typically, the elements inside a ViewGroup are each transitioned from the scene individually. The default for a ViewGroup is false unless it has a background. See android.app.ActivityOptions#makeSceneTransitionAnimation(android.app.Activity, android.view.View, String) for more information. Corresponds to android.view.ViewGroup#setTransitionGroup(boolean). |
| `android:entries` | reference |  | Reference to an array resource that will populate a list/adapter. |
| `android:prompt` | reference |  | The prompt to display when the spinner's dialog is shown. |
| `android:spinnerMode` | enum | dialog / dropdown | Display mode for spinner options. |
| `android:dropDownSelector` | reference\|color |  | Selector in a drop down list. |
| `android:popupTheme` | reference |  | Theme to use for the completion popup window. |
| `android:popupBackground` | reference\|color |  | The background to use for the popup window. |
| `android:popupElevation` | dimension |  | Window elevation to use for the popup window. |
| `android:dropDownWidth` | dimension | fill_parent / match_parent / wrap_content | Specifies the basic width of the dropdown. Its value may be a dimension (such as "12dip") for a constant width, fill_parent or match_parent to match the width of the screen, or wrap_content to match the width of the anchored view. |
| `android:popupPromptView` | reference |  | Reference to a layout to use for displaying a prompt in the dropdown for spinnerMode="dropdown". This layout must contain a TextView with the id `@android:id/text1` to be populated with the prompt text. |
| `android:gravity` | flag | top / bottom / left / right / center_vertical / fill_vertical / center_horizontal / fill_horizontal / center / fill / clip_vertical / clip_horizontal / start / end | Specifies how an object should position its content, on both the X and Y axes, within its own bounds. |
| `android:disableChildrenWhenDisabled` | boolean |  | Whether this spinner should mark child views as enabled/disabled when the spinner itself is enabled/disabled. |


### 1.26 ProgressBar


进度条。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:min` | integer |  | Defines the minimum value. |
| `android:max` | integer |  | Defines the maximum value. |
| `android:progress` | integer |  | Defines the default progress value, between 0 and max. |
| `android:secondaryProgress` | integer |  | Defines the secondary progress value, between 0 and max. This progress is drawn between the primary progress and the background. It can be ideal for media scenarios such as showing the buffering progress while the default progress shows the play progress. |
| `android:indeterminate` | boolean |  | Allows to enable the indeterminate mode. In this mode the progress bar plays an infinite looping animation. |
| `android:indeterminateOnly` | boolean |  | Restricts to ONLY indeterminate mode (state-keeping progress mode will not work). |
| `android:indeterminateDrawable` | reference |  | Drawable used for the indeterminate mode. One that implements Animatable offers more control over the animation. |
| `android:progressDrawable` | reference |  | Drawable used for the progress mode. |
| `android:indeterminateDuration` | integer |  | Duration of the indeterminate animation. Only affects the indeterminate animation if the indeterminate Drawable does not implement android.graphics.drawable.Animatable. |
| `android:indeterminateBehavior` | enum | repeat / cycle | Defines how the indeterminate mode should behave when the progress reaches max. Only affects the indeterminate animation if the indeterminate Drawable does not implement android.graphics.drawable.Animatable. |
| `android:maxWidth` | dimension |  | An optional argument to supply a maximum width for this view. See {see android.widget.ImageView#setMaxWidth} for details. |
| `android:maxHeight` | dimension |  | An optional argument to supply a maximum height for this view. |
| `android:interpolator` | reference |  | Sets the acceleration curve for the indeterminate animation. Defaults to a linear interpolation. Only affects the indeterminate animation if the indeterminate Drawable does not implement android.graphics.drawable.Animatable. |
| `android:animationResolution` | integer |  | Timeout between frames of animation in milliseconds. [已废弃] Not used by the framework. |
| `android:mirrorForRtl` | boolean |  | Defines if the associated drawables need to be mirrored when in RTL mode. Default is false. |
| `android:progressTint` | color |  | Tint to apply to the progress indicator. |
| `android:progressTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the progress indicator tint. |
| `android:progressBackgroundTint` | color |  | Tint to apply to the progress indicator background. |
| `android:progressBackgroundTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the progress indicator background tint. |
| `android:secondaryProgressTint` | color |  | Tint to apply to the secondary progress indicator. |
| `android:secondaryProgressTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the secondary progress indicator tint. |
| `android:indeterminateTint` | color |  | Tint to apply to the indeterminate progress indicator. |
| `android:indeterminateTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the indeterminate progress indicator tint. |


**布局参数（`ViewGroup_Layout`）**：`android:layout_width`、`android:layout_height`


**布局参数（`ViewGroup_MarginLayout`）**：`android:layout_width`、`android:layout_height`、`android:layout_margin`、`android:layout_marginLeft`、`android:layout_marginTop`、`android:layout_marginRight`、`android:layout_marginBottom`、`android:layout_marginStart`、`android:layout_marginEnd`、`android:layout_marginHorizontal`、`android:layout_marginVertical`


### 1.27 SeekBar


可拖动进度条。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:min` | integer |  | Defines the minimum value. |
| `android:max` | integer |  | Defines the maximum value. |
| `android:progress` | integer |  | Defines the default progress value, between 0 and max. |
| `android:secondaryProgress` | integer |  | Defines the secondary progress value, between 0 and max. This progress is drawn between the primary progress and the background. It can be ideal for media scenarios such as showing the buffering progress while the default progress shows the play progress. |
| `android:indeterminate` | boolean |  | Allows to enable the indeterminate mode. In this mode the progress bar plays an infinite looping animation. |
| `android:indeterminateOnly` | boolean |  | Restricts to ONLY indeterminate mode (state-keeping progress mode will not work). |
| `android:indeterminateDrawable` | reference |  | Drawable used for the indeterminate mode. One that implements Animatable offers more control over the animation. |
| `android:progressDrawable` | reference |  | Drawable used for the progress mode. |
| `android:indeterminateDuration` | integer |  | Duration of the indeterminate animation. Only affects the indeterminate animation if the indeterminate Drawable does not implement android.graphics.drawable.Animatable. |
| `android:indeterminateBehavior` | enum | repeat / cycle | Defines how the indeterminate mode should behave when the progress reaches max. Only affects the indeterminate animation if the indeterminate Drawable does not implement android.graphics.drawable.Animatable. |
| `android:maxWidth` | dimension |  | An optional argument to supply a maximum width for this view. See {see android.widget.ImageView#setMaxWidth} for details. |
| `android:maxHeight` | dimension |  | An optional argument to supply a maximum height for this view. |
| `android:interpolator` | reference |  | Sets the acceleration curve for the indeterminate animation. Defaults to a linear interpolation. Only affects the indeterminate animation if the indeterminate Drawable does not implement android.graphics.drawable.Animatable. |
| `android:animationResolution` | integer |  | Timeout between frames of animation in milliseconds. [已废弃] Not used by the framework. |
| `android:mirrorForRtl` | boolean |  | Defines if the associated drawables need to be mirrored when in RTL mode. Default is false. |
| `android:progressTint` | color |  | Tint to apply to the progress indicator. |
| `android:progressTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the progress indicator tint. |
| `android:progressBackgroundTint` | color |  | Tint to apply to the progress indicator background. |
| `android:progressBackgroundTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the progress indicator background tint. |
| `android:secondaryProgressTint` | color |  | Tint to apply to the secondary progress indicator. |
| `android:secondaryProgressTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the secondary progress indicator tint. |
| `android:indeterminateTint` | color |  | Tint to apply to the indeterminate progress indicator. |
| `android:indeterminateTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the indeterminate progress indicator tint. |
| `android:thumb` | reference |  | Draws the thumb on a seekbar. |
| `android:thumbOffset` | dimension |  | An offset for the thumb that allows it to extend out of the range of the track. |
| `android:splitTrack` | boolean |  | Whether to split the track and leave a gap for the thumb drawable. |
| `android:useDisabledAlpha` | boolean |  | Whether to force the track's alpha to ?android:attr/disabledAlpha when disabled. This is required for Holo and Gingerbread, but should always be false for Material and beyond. @hide Developers shouldn't need to change this. |
| `android:thumbTint` | color |  | Tint to apply to the thumb drawable. |
| `android:thumbTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the thumb tint. |
| `android:tickMark` | reference |  | Drawable displayed at each progress position on a seekbar. |
| `android:tickMarkTint` | color |  | Tint to apply to the tick mark drawable. |
| `android:tickMarkTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the tick mark tint. |


### 1.28 RatingBar


评分条。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:min` | integer |  | Defines the minimum value. |
| `android:max` | integer |  | Defines the maximum value. |
| `android:progress` | integer |  | Defines the default progress value, between 0 and max. |
| `android:secondaryProgress` | integer |  | Defines the secondary progress value, between 0 and max. This progress is drawn between the primary progress and the background. It can be ideal for media scenarios such as showing the buffering progress while the default progress shows the play progress. |
| `android:indeterminate` | boolean |  | Allows to enable the indeterminate mode. In this mode the progress bar plays an infinite looping animation. |
| `android:indeterminateOnly` | boolean |  | Restricts to ONLY indeterminate mode (state-keeping progress mode will not work). |
| `android:indeterminateDrawable` | reference |  | Drawable used for the indeterminate mode. One that implements Animatable offers more control over the animation. |
| `android:progressDrawable` | reference |  | Drawable used for the progress mode. |
| `android:indeterminateDuration` | integer |  | Duration of the indeterminate animation. Only affects the indeterminate animation if the indeterminate Drawable does not implement android.graphics.drawable.Animatable. |
| `android:indeterminateBehavior` | enum | repeat / cycle | Defines how the indeterminate mode should behave when the progress reaches max. Only affects the indeterminate animation if the indeterminate Drawable does not implement android.graphics.drawable.Animatable. |
| `android:maxWidth` | dimension |  | An optional argument to supply a maximum width for this view. See {see android.widget.ImageView#setMaxWidth} for details. |
| `android:maxHeight` | dimension |  | An optional argument to supply a maximum height for this view. |
| `android:interpolator` | reference |  | Sets the acceleration curve for the indeterminate animation. Defaults to a linear interpolation. Only affects the indeterminate animation if the indeterminate Drawable does not implement android.graphics.drawable.Animatable. |
| `android:animationResolution` | integer |  | Timeout between frames of animation in milliseconds. [已废弃] Not used by the framework. |
| `android:mirrorForRtl` | boolean |  | Defines if the associated drawables need to be mirrored when in RTL mode. Default is false. |
| `android:progressTint` | color |  | Tint to apply to the progress indicator. |
| `android:progressTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the progress indicator tint. |
| `android:progressBackgroundTint` | color |  | Tint to apply to the progress indicator background. |
| `android:progressBackgroundTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the progress indicator background tint. |
| `android:secondaryProgressTint` | color |  | Tint to apply to the secondary progress indicator. |
| `android:secondaryProgressTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the secondary progress indicator tint. |
| `android:indeterminateTint` | color |  | Tint to apply to the indeterminate progress indicator. |
| `android:indeterminateTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the indeterminate progress indicator tint. |
| `android:numStars` | integer |  | The number of stars (or rating items) to show. |
| `android:rating` | float |  | The rating to set by default. |
| `android:stepSize` | float |  | The step size of the rating. |
| `android:isIndicator` | boolean |  | Whether this rating bar is an indicator (and non-changeable by the user). |


### 1.29 Chronometer


计时器。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:bufferType` | enum | normal / spannable / editable | Determines the minimum type that getText() will return. The default is "normal". Note that EditText and LogTextBox always return Editable, even if you specify something less powerful here. |
| `android:text` | string |  | Text to display. |
| `android:hint` | string |  | Hint text to display when the text is empty. |
| `android:textColor` | reference\|color |  | Color of text (usually same as colorForeground). |
| `android:textColorHighlight` | reference\|color |  | Color of highlighted text. |
| `android:searchResultHighlightColor` | color |  | Color of search results highlight. This color is typically used when TextView/EditText shows search result in-app text search invoked with Ctrl+F. |
| `android:focusedSearchResultHighlightColor` | color |  | Color of focused search result highlight. This color is typically used when TextView/EditText shows search result in-app text search invoked with Ctrl+F. |
| `android:textColorHint` | reference\|color |  | Color of hint text (displayed when the field is empty). |
| `android:textAppearance` | reference |  | Default appearance of text: color, typeface, size, and style. |
| `android:textSize` | dimension |  | Size of text. Recommended dimension type for text is "sp" for scaled-pixels (example: 15sp). Supported values include the following: **px** Pixels **sp** Scaled pixels (scaled to relative pixel size on screen). See android.util.DisplayMetrics for more information. **pt** Points **dip** Device independent pixels. See android.util.DisplayMetrics for more information. |
| `android:textScaleX` | float |  | Sets the horizontal scaling factor for the text. |
| `android:typeface` | enum | normal / sans / serif / monospace | Default text typeface. |
| `android:textStyle` | flag | normal / bold / italic | Default text typeface style. |
| `android:textFontWeight` | integer |  | Weight for the font used in the TextView. |
| `android:fontFamily` | string |  | Default font family. |
| `android:textLocale` | string |  | Specifies the android.os.LocaleList for the text. May be a string value, which is a comma-separated language tag list, such as "ja-JP,zh-CN". When not specified or an empty string is given, it will fallback to the default one. android.os.LocaleList#forLanguageTags(String) |
| `android:textColorLink` | reference\|color |  | Color of link text (URLs). |
| `android:cursorVisible` | boolean |  | Makes the cursor visible (the default) or invisible. |
| `android:maxLines` | integer |  | Makes the TextView be at most this many lines tall. When used on an editable text, the `inputType` attribute's value must be combined with the `textMultiLine` flag for the maxLines attribute to apply. |
| `android:maxHeight` | dimension |  | An optional argument to supply a maximum height for this view. |
| `android:lines` | integer |  | Makes the TextView be exactly this many lines tall. |
| `android:height` | dimension |  | Makes the TextView be exactly this tall. You could get the same effect by specifying this number in the layout parameters. |
| `android:minLines` | integer |  | Makes the TextView be at least this many lines tall. When used on an editable text, the `inputType` attribute's value must be combined with the `textMultiLine` flag for the minLines attribute to apply. |
| `android:maxEms` | integer |  | Makes the TextView be at most this many ems wide. |
| `android:maxWidth` | dimension |  | An optional argument to supply a maximum width for this view. See {see android.widget.ImageView#setMaxWidth} for details. |
| `android:ems` | integer |  | Makes the TextView be exactly this many ems wide. |
| `android:width` | dimension |  | Makes the TextView be exactly this wide. You could get the same effect by specifying this number in the layout parameters. |
| `android:minEms` | integer |  | Makes the TextView be at least this many ems wide. |
| `android:gravity` | flag | top / bottom / left / right / center_vertical / fill_vertical / center_horizontal / fill_horizontal / center / fill / clip_vertical / clip_horizontal / start / end | Specifies how an object should position its content, on both the X and Y axes, within its own bounds. |
| `android:scrollHorizontally` | boolean |  | Whether the text is allowed to be wider than the view (and therefore can be scrolled horizontally). |
| `android:password` | boolean |  | Whether the characters of the field are displayed as password dots instead of themselves. [已废弃] Use inputType instead. |
| `android:singleLine` | boolean |  | Constrains the text to a single horizontally scrolling line instead of letting it wrap onto multiple lines, and advances focus instead of inserting a newline when you press the enter key. The default value is false (multi-line wrapped text mode) for non-editable text, but if you specify any value for inputType, the default is true (single-line input field mode). [已废弃] This attribute is deprecated. Use `maxLines` instead to change the layout of a static text, and use the `textMultiLine` flag in the inputType attribute instead for editable text views (if both singleLine and inputType are supplied, the inputType flags will override the value of singleLine). |
| `android:enabled` | boolean |  | Specifies whether the widget is enabled. The interpretation of the enabled state varies by subclass. For example, a non-enabled EditText prevents the user from editing the contained text, and a non-enabled Button prevents the user from tapping the button. The appearance of enabled and non-enabled widgets may differ, if the drawables referenced from evaluating state_enabled differ. |
| `android:selectAllOnFocus` | boolean |  | If the text is selectable, select it all when the view takes focus. |
| `android:includeFontPadding` | boolean |  | Leave enough room for ascenders and descenders instead of using the font ascent and descent strictly. (Normally true). |
| `android:maxLength` | integer |  | Set an input filter to constrain the text length to the specified number. |
| `android:shadowColor` | color |  | Place a blurred shadow of text underneath the text, drawn with the specified color. The text shadow produced does not interact with properties on View that are responsible for real time shadows, android.R.styleable#View_elevation elevation and android.R.styleable#View_translationZ translationZ. |
| `android:shadowDx` | float |  | Horizontal offset of the text shadow. |
| `android:shadowDy` | float |  | Vertical offset of the text shadow. |
| `android:shadowRadius` | float |  | Blur radius of the text shadow. |
| `android:autoLink` | flag | none / web / email / phone / map / all | Controls whether links such as urls and email addresses are automatically found and converted to clickable links. The default value is "none", disabling this feature. |
| `android:linksClickable` | boolean |  | If set to false, keeps the movement method from being set to the link movement method even if autoLink causes links to be found. |
| `android:numeric` | flag | integer / signed / decimal | If set, specifies that this TextView has a numeric input method. The default is false. [已废弃] Use inputType instead. |
| `android:digits` | string |  | If set, specifies that this TextView has a numeric input method and that these specific characters are the ones that it will accept. If this is set, numeric is implied to be true. The default is false. |
| `android:phoneNumber` | boolean |  | If set, specifies that this TextView has a phone number input method. The default is false. [已废弃] Use inputType instead. |
| `android:inputMethod` | string |  | If set, specifies that this TextView should use the specified input method (specified by fully-qualified class name). [已废弃] Use inputType instead. |
| `android:capitalize` | enum | none / sentences / words / characters | If set, specifies that this TextView has a textual input method and should automatically capitalize what the user types. The default is "none". [已废弃] Use inputType instead. |
| `android:autoText` | boolean |  | If set, specifies that this TextView has a textual input method and automatically corrects some common spelling errors. The default is "false". [已废弃] Use inputType instead. |
| `android:editable` | boolean |  | If set, specifies that this TextView has an input method. It will be a textual one unless it has otherwise been specified. For TextView, this is false by default. For EditText, it is true by default. [已废弃] Use inputType instead. |
| `android:freezesText` | boolean |  | If set, the text view will include its current complete text inside of its frozen icicle in addition to meta-data such as the current cursor position. By default this is disabled; it can be useful when the contents of a text view is not stored in a persistent place such as a content provider. For android.widget.EditText it is always enabled, regardless of the value of the attribute. |
| `android:ellipsize` | enum | none / start / middle / end / marquee | Where to ellipsize text. |
| `android:drawableTop` | reference\|color |  | The drawable to be drawn above the text. |
| `android:drawableBottom` | reference\|color |  | The drawable to be drawn below the text. |
| `android:drawableLeft` | reference\|color |  | The drawable to be drawn to the left of the text. |
| `android:drawableRight` | reference\|color |  | The drawable to be drawn to the right of the text. |
| `android:drawableStart` | reference\|color |  | The drawable to be drawn to the start of the text. |
| `android:drawableEnd` | reference\|color |  | The drawable to be drawn to the end of the text. |
| `android:drawablePadding` | dimension |  | The padding between the drawables and the text. |
| `android:drawableTint` | color |  | Tint to apply to the compound (left, top, etc.) drawables. |
| `android:drawableTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the compound (left, top, etc.) drawables tint. |
| `android:lineSpacingExtra` | dimension |  | Extra spacing between lines of text. The value will not be applied for the last line of text. |
| `android:lineSpacingMultiplier` | float |  | Extra spacing between lines of text, as a multiplier. The value will not be applied for the last line of text. |
| `android:lineHeight` | dimension |  | Explicit height between lines of text. If set, this will override the values set for lineSpacingExtra and lineSpacingMultiplier. |
| `android:firstBaselineToTopHeight` | dimension |  | Distance from the top of the TextView to the first text baseline. If set, this overrides the value set for paddingTop. |
| `android:lastBaselineToBottomHeight` | dimension |  | Distance from the bottom of the TextView to the last text baseline. If set, this overrides the value set for paddingBottom. |
| `android:marqueeRepeatLimit` | integer | marquee_forever | The number of times to repeat the marquee animation. Only applied if the TextView has marquee enabled. |
| `android:inputType` | flag | none / text / textCapCharacters / textCapWords / textCapSentences / textAutoCorrect / textAutoComplete / textMultiLine / textImeMultiLine / textNoSuggestions / textEnableTextConversionSuggestions / textUri / textEmailAddress / textEmailSubject / textShortMessage / textLongMessage / textPersonName / textPostalAddress / textPassword / textVisiblePassword / textWebEditText / textFilter / textPhonetic / textWebEmailAddress / textWebPassword / number / numberSigned / numberDecimal / numberPassword / phone / datetime / date / time | The type of data being placed in a text field, used to help an input method decide how to let the user enter text. The constants here correspond to those defined by android.text.InputType. Generally you can select a single value, though some can be combined together as indicated. Setting this attribute to anything besides none also implies that the text is editable. |
| `android:allowUndo` | boolean |  | Whether undo should be allowed for editable text. Defaults to true. |
| `android:imeOptions` | flag | normal / actionUnspecified / actionNone / actionGo / actionSearch / actionSend / actionNext / actionDone / actionPrevious / flagNoPersonalizedLearning / flagNoFullscreen / flagNavigatePrevious / flagNavigateNext / flagNoExtractUi / flagNoAccessoryAction / flagNoEnterAction / flagForceAscii | Additional features you can enable in an IME associated with an editor to improve the integration with your application. The constants here correspond to those defined by android.view.inputmethod.EditorInfo#imeOptions. |
| `android:privateImeOptions` | string |  | An addition content type description to supply to the input method attached to the text view, which is private to the implementation of the input method. This simply fills in the android.view.inputmethod.EditorInfo#privateImeOptions EditorInfo.privateImeOptions field when the input method is connected. |
| `android:imeActionLabel` | string |  | Supply a value for android.view.inputmethod.EditorInfo#actionLabel EditorInfo.actionLabel used when an input method is connected to the text view. |
| `android:imeActionId` | integer |  | Supply a value for android.view.inputmethod.EditorInfo#actionId EditorInfo.actionId used when an input method is connected to the text view. |
| `android:editorExtras` | reference |  | Reference to an android.R.styleable#InputExtras <input-extras> XML resource containing additional data to supply to an input method, which is private to the implementation of the input method. This simply fills in the android.view.inputmethod.EditorInfo#extras EditorInfo.extras field when the input method is connected. |
| `android:textSelectHandleLeft` | reference |  | Reference to a drawable that will be used to display a text selection anchor on the left side of a selection region. |
| `android:textSelectHandleRight` | reference |  | Reference to a drawable that will be used to display a text selection anchor on the right side of a selection region. |
| `android:textSelectHandle` | reference |  | Reference to a drawable that will be used to display a text selection anchor for positioning the cursor within text. |
| `android:textEditPasteWindowLayout` | reference |  | The layout of the view that is displayed on top of the cursor to paste inside a TextEdit field. |
| `android:textEditNoPasteWindowLayout` | reference |  | Variation of textEditPasteWindowLayout displayed when the clipboard is empty. |
| `android:textEditSidePasteWindowLayout` | reference |  | Used instead of textEditPasteWindowLayout when the window is moved on the side of the insertion cursor because it would be clipped if it were positioned on top. |
| `android:textEditSideNoPasteWindowLayout` | reference |  | Variation of textEditSidePasteWindowLayout displayed when the clipboard is empty. |
| `android:textEditSuggestionItemLayout` | reference |  | Layout of the TextView item that will populate the suggestion popup window. |
| `android:textEditSuggestionContainerLayout` | reference |  | Layout of the container of the suggestion popup window. |
| `android:textEditSuggestionHighlightStyle` | reference |  | Text appearance of the focused words to be replaced by suggested word. |
| `android:textCursorDrawable` | reference |  | Reference to a drawable that will be drawn under the insertion cursor. |
| `android:textIsSelectable` | boolean |  | Indicates that the content of a non-editable TextView can be selected. Default value is false. EditText content is always selectable. |
| `android:textAllCaps` | boolean |  | Present the text in ALL CAPS. This may use a small-caps form when available. |
| `android:elegantTextHeight` | boolean |  | Elegant text height, especially for less compacted complex script text. |
| `android:fallbackLineSpacing` | boolean |  | Whether to respect the ascent and descent of the fallback fonts that are used in displaying the text. When true, fallback fonts that end up getting used can increase the ascent and descent of the lines that they are used on. |
| `android:letterSpacing` | float |  | Text letter-spacing. |
| `android:fontFeatureSettings` | string |  | Font feature settings. |
| `android:fontVariationSettings` | string |  | Font variation settings. |
| `android:breakStrategy` | enum | simple / high_quality / balanced | Break strategy (control over paragraph layout). |
| `android:hyphenationFrequency` | enum | none / normal / full / normalFast / fullFast | Frequency of automatic hyphenation. |
| `android:lineBreakStyle` | enum | none / loose / normal / strict | Specifies the strictness of line-breaking rules applied within an element. |
| `android:lineBreakWordStyle` | enum | none / phrase | Specifies the phrase-based breaking opportunities. |
| `android:autoSizeTextType` | enum | none / uniform | Specify the type of auto-size. Note that this feature is not supported by EditText, works only for TextView. |
| `android:autoSizeStepGranularity` | dimension |  | Specify the auto-size step size if `autoSizeTextType` is set to `uniform`. The default is 1px. Overwrites `autoSizePresetSizes` if set. |
| `android:autoSizePresetSizes` |  |  | Resource array of dimensions to be used in conjunction with `autoSizeTextType` set to `uniform`. Overrides `autoSizeStepGranularity` if set. |
| `android:autoSizeMinTextSize` | dimension |  | The minimum text size constraint to be used when auto-sizing text. |
| `android:autoSizeMaxTextSize` | dimension |  | The maximum text size constraint to be used when auto-sizing text. |
| `android:justificationMode` | enum | none / inter_word / inter_character | Mode for justification. |
| `android:useBoundsForWidth` | boolean |  | Whether to use width of bounding box as a source of automatic line breaking and drawing. If this value is false, the TextView determines the View width, drawing offset and automatic line breaking based on total advances as text widths. By setting true, use glyph bound's as a source of text width. @FlaggedApi("com.android.text.flags.use_bounds_for_width") |
| `android:shiftDrawingOffsetForStartOverhang` | boolean |  | Whether to shift the drawing offset for prevent clipping start drawing offset. This value is ignored when the useBoundsForWidth attribute is false. If this value is false, the TextView draws text from the zero X coordinate. This is useful for aligning multiple TextViews vertically. If this value is true, the TextView shift the drawing offset not to clip the stroke in the region where the X coordinate is negative. @FlaggedApi("com.android.text.flags.use_bounds_for_width") |
| `android:useLocalePreferredLineHeightForMinimum` | boolean |  | Whether to use the locale preferred line height for the minimum line height. This flag is useful for preventing jitter of entering letters into empty EditText. The line height of the text is determined by the font files used for drawing text in a line. However, in case of the empty text case, the line height cannot be determined and the default line height: usually it is came from a font of Latin script. By making this attribute to true, the TextView/EditText uses a line height that is likely used for the locale associated with the widget. For example, if the system locale is Japanese, the height of the EditText will be adjusted to meet the height of the Japanese font even if the text is empty. The default value for EditText is true if targetSdkVersion is android.os.Build.VERSION_CODE#VANILLA_ICE_CREAM or later, otherwise false. For other TextViews, the default value is false. @FlaggedApi("com.android.text.flags.fix_line_height_for_locale") |
| `android:format` | string |  | Format string: if specified, the Chronometer will display this string, with the first "%s" replaced by the current timer value in "MM:SS" or "H:MM:SS" form. If no format string is specified, the Chronometer will simply display "MM:SS" or "H:MM:SS". |
| `android:countDown` | boolean |  | Specifies whether this Chronometer counts down or counts up from the base. If not specified this is false and the Chronometer counts up. |


### 1.30 TextClock


显示时间的文本控件。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:bufferType` | enum | normal / spannable / editable | Determines the minimum type that getText() will return. The default is "normal". Note that EditText and LogTextBox always return Editable, even if you specify something less powerful here. |
| `android:text` | string |  | Text to display. |
| `android:hint` | string |  | Hint text to display when the text is empty. |
| `android:textColor` | reference\|color |  | Color of text (usually same as colorForeground). |
| `android:textColorHighlight` | reference\|color |  | Color of highlighted text. |
| `android:searchResultHighlightColor` | color |  | Color of search results highlight. This color is typically used when TextView/EditText shows search result in-app text search invoked with Ctrl+F. |
| `android:focusedSearchResultHighlightColor` | color |  | Color of focused search result highlight. This color is typically used when TextView/EditText shows search result in-app text search invoked with Ctrl+F. |
| `android:textColorHint` | reference\|color |  | Color of hint text (displayed when the field is empty). |
| `android:textAppearance` | reference |  | Default appearance of text: color, typeface, size, and style. |
| `android:textSize` | dimension |  | Size of text. Recommended dimension type for text is "sp" for scaled-pixels (example: 15sp). Supported values include the following: **px** Pixels **sp** Scaled pixels (scaled to relative pixel size on screen). See android.util.DisplayMetrics for more information. **pt** Points **dip** Device independent pixels. See android.util.DisplayMetrics for more information. |
| `android:textScaleX` | float |  | Sets the horizontal scaling factor for the text. |
| `android:typeface` | enum | normal / sans / serif / monospace | Default text typeface. |
| `android:textStyle` | flag | normal / bold / italic | Default text typeface style. |
| `android:textFontWeight` | integer |  | Weight for the font used in the TextView. |
| `android:fontFamily` | string |  | Default font family. |
| `android:textLocale` | string |  | Specifies the android.os.LocaleList for the text. May be a string value, which is a comma-separated language tag list, such as "ja-JP,zh-CN". When not specified or an empty string is given, it will fallback to the default one. android.os.LocaleList#forLanguageTags(String) |
| `android:textColorLink` | reference\|color |  | Color of link text (URLs). |
| `android:cursorVisible` | boolean |  | Makes the cursor visible (the default) or invisible. |
| `android:maxLines` | integer |  | Makes the TextView be at most this many lines tall. When used on an editable text, the `inputType` attribute's value must be combined with the `textMultiLine` flag for the maxLines attribute to apply. |
| `android:maxHeight` | dimension |  | An optional argument to supply a maximum height for this view. |
| `android:lines` | integer |  | Makes the TextView be exactly this many lines tall. |
| `android:height` | dimension |  | Makes the TextView be exactly this tall. You could get the same effect by specifying this number in the layout parameters. |
| `android:minLines` | integer |  | Makes the TextView be at least this many lines tall. When used on an editable text, the `inputType` attribute's value must be combined with the `textMultiLine` flag for the minLines attribute to apply. |
| `android:maxEms` | integer |  | Makes the TextView be at most this many ems wide. |
| `android:maxWidth` | dimension |  | An optional argument to supply a maximum width for this view. See {see android.widget.ImageView#setMaxWidth} for details. |
| `android:ems` | integer |  | Makes the TextView be exactly this many ems wide. |
| `android:width` | dimension |  | Makes the TextView be exactly this wide. You could get the same effect by specifying this number in the layout parameters. |
| `android:minEms` | integer |  | Makes the TextView be at least this many ems wide. |
| `android:gravity` | flag | top / bottom / left / right / center_vertical / fill_vertical / center_horizontal / fill_horizontal / center / fill / clip_vertical / clip_horizontal / start / end | Specifies how an object should position its content, on both the X and Y axes, within its own bounds. |
| `android:scrollHorizontally` | boolean |  | Whether the text is allowed to be wider than the view (and therefore can be scrolled horizontally). |
| `android:password` | boolean |  | Whether the characters of the field are displayed as password dots instead of themselves. [已废弃] Use inputType instead. |
| `android:singleLine` | boolean |  | Constrains the text to a single horizontally scrolling line instead of letting it wrap onto multiple lines, and advances focus instead of inserting a newline when you press the enter key. The default value is false (multi-line wrapped text mode) for non-editable text, but if you specify any value for inputType, the default is true (single-line input field mode). [已废弃] This attribute is deprecated. Use `maxLines` instead to change the layout of a static text, and use the `textMultiLine` flag in the inputType attribute instead for editable text views (if both singleLine and inputType are supplied, the inputType flags will override the value of singleLine). |
| `android:enabled` | boolean |  | Specifies whether the widget is enabled. The interpretation of the enabled state varies by subclass. For example, a non-enabled EditText prevents the user from editing the contained text, and a non-enabled Button prevents the user from tapping the button. The appearance of enabled and non-enabled widgets may differ, if the drawables referenced from evaluating state_enabled differ. |
| `android:selectAllOnFocus` | boolean |  | If the text is selectable, select it all when the view takes focus. |
| `android:includeFontPadding` | boolean |  | Leave enough room for ascenders and descenders instead of using the font ascent and descent strictly. (Normally true). |
| `android:maxLength` | integer |  | Set an input filter to constrain the text length to the specified number. |
| `android:shadowColor` | color |  | Place a blurred shadow of text underneath the text, drawn with the specified color. The text shadow produced does not interact with properties on View that are responsible for real time shadows, android.R.styleable#View_elevation elevation and android.R.styleable#View_translationZ translationZ. |
| `android:shadowDx` | float |  | Horizontal offset of the text shadow. |
| `android:shadowDy` | float |  | Vertical offset of the text shadow. |
| `android:shadowRadius` | float |  | Blur radius of the text shadow. |
| `android:autoLink` | flag | none / web / email / phone / map / all | Controls whether links such as urls and email addresses are automatically found and converted to clickable links. The default value is "none", disabling this feature. |
| `android:linksClickable` | boolean |  | If set to false, keeps the movement method from being set to the link movement method even if autoLink causes links to be found. |
| `android:numeric` | flag | integer / signed / decimal | If set, specifies that this TextView has a numeric input method. The default is false. [已废弃] Use inputType instead. |
| `android:digits` | string |  | If set, specifies that this TextView has a numeric input method and that these specific characters are the ones that it will accept. If this is set, numeric is implied to be true. The default is false. |
| `android:phoneNumber` | boolean |  | If set, specifies that this TextView has a phone number input method. The default is false. [已废弃] Use inputType instead. |
| `android:inputMethod` | string |  | If set, specifies that this TextView should use the specified input method (specified by fully-qualified class name). [已废弃] Use inputType instead. |
| `android:capitalize` | enum | none / sentences / words / characters | If set, specifies that this TextView has a textual input method and should automatically capitalize what the user types. The default is "none". [已废弃] Use inputType instead. |
| `android:autoText` | boolean |  | If set, specifies that this TextView has a textual input method and automatically corrects some common spelling errors. The default is "false". [已废弃] Use inputType instead. |
| `android:editable` | boolean |  | If set, specifies that this TextView has an input method. It will be a textual one unless it has otherwise been specified. For TextView, this is false by default. For EditText, it is true by default. [已废弃] Use inputType instead. |
| `android:freezesText` | boolean |  | If set, the text view will include its current complete text inside of its frozen icicle in addition to meta-data such as the current cursor position. By default this is disabled; it can be useful when the contents of a text view is not stored in a persistent place such as a content provider. For android.widget.EditText it is always enabled, regardless of the value of the attribute. |
| `android:ellipsize` | enum | none / start / middle / end / marquee | Where to ellipsize text. |
| `android:drawableTop` | reference\|color |  | The drawable to be drawn above the text. |
| `android:drawableBottom` | reference\|color |  | The drawable to be drawn below the text. |
| `android:drawableLeft` | reference\|color |  | The drawable to be drawn to the left of the text. |
| `android:drawableRight` | reference\|color |  | The drawable to be drawn to the right of the text. |
| `android:drawableStart` | reference\|color |  | The drawable to be drawn to the start of the text. |
| `android:drawableEnd` | reference\|color |  | The drawable to be drawn to the end of the text. |
| `android:drawablePadding` | dimension |  | The padding between the drawables and the text. |
| `android:drawableTint` | color |  | Tint to apply to the compound (left, top, etc.) drawables. |
| `android:drawableTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the compound (left, top, etc.) drawables tint. |
| `android:lineSpacingExtra` | dimension |  | Extra spacing between lines of text. The value will not be applied for the last line of text. |
| `android:lineSpacingMultiplier` | float |  | Extra spacing between lines of text, as a multiplier. The value will not be applied for the last line of text. |
| `android:lineHeight` | dimension |  | Explicit height between lines of text. If set, this will override the values set for lineSpacingExtra and lineSpacingMultiplier. |
| `android:firstBaselineToTopHeight` | dimension |  | Distance from the top of the TextView to the first text baseline. If set, this overrides the value set for paddingTop. |
| `android:lastBaselineToBottomHeight` | dimension |  | Distance from the bottom of the TextView to the last text baseline. If set, this overrides the value set for paddingBottom. |
| `android:marqueeRepeatLimit` | integer | marquee_forever | The number of times to repeat the marquee animation. Only applied if the TextView has marquee enabled. |
| `android:inputType` | flag | none / text / textCapCharacters / textCapWords / textCapSentences / textAutoCorrect / textAutoComplete / textMultiLine / textImeMultiLine / textNoSuggestions / textEnableTextConversionSuggestions / textUri / textEmailAddress / textEmailSubject / textShortMessage / textLongMessage / textPersonName / textPostalAddress / textPassword / textVisiblePassword / textWebEditText / textFilter / textPhonetic / textWebEmailAddress / textWebPassword / number / numberSigned / numberDecimal / numberPassword / phone / datetime / date / time | The type of data being placed in a text field, used to help an input method decide how to let the user enter text. The constants here correspond to those defined by android.text.InputType. Generally you can select a single value, though some can be combined together as indicated. Setting this attribute to anything besides none also implies that the text is editable. |
| `android:allowUndo` | boolean |  | Whether undo should be allowed for editable text. Defaults to true. |
| `android:imeOptions` | flag | normal / actionUnspecified / actionNone / actionGo / actionSearch / actionSend / actionNext / actionDone / actionPrevious / flagNoPersonalizedLearning / flagNoFullscreen / flagNavigatePrevious / flagNavigateNext / flagNoExtractUi / flagNoAccessoryAction / flagNoEnterAction / flagForceAscii | Additional features you can enable in an IME associated with an editor to improve the integration with your application. The constants here correspond to those defined by android.view.inputmethod.EditorInfo#imeOptions. |
| `android:privateImeOptions` | string |  | An addition content type description to supply to the input method attached to the text view, which is private to the implementation of the input method. This simply fills in the android.view.inputmethod.EditorInfo#privateImeOptions EditorInfo.privateImeOptions field when the input method is connected. |
| `android:imeActionLabel` | string |  | Supply a value for android.view.inputmethod.EditorInfo#actionLabel EditorInfo.actionLabel used when an input method is connected to the text view. |
| `android:imeActionId` | integer |  | Supply a value for android.view.inputmethod.EditorInfo#actionId EditorInfo.actionId used when an input method is connected to the text view. |
| `android:editorExtras` | reference |  | Reference to an android.R.styleable#InputExtras <input-extras> XML resource containing additional data to supply to an input method, which is private to the implementation of the input method. This simply fills in the android.view.inputmethod.EditorInfo#extras EditorInfo.extras field when the input method is connected. |
| `android:textSelectHandleLeft` | reference |  | Reference to a drawable that will be used to display a text selection anchor on the left side of a selection region. |
| `android:textSelectHandleRight` | reference |  | Reference to a drawable that will be used to display a text selection anchor on the right side of a selection region. |
| `android:textSelectHandle` | reference |  | Reference to a drawable that will be used to display a text selection anchor for positioning the cursor within text. |
| `android:textEditPasteWindowLayout` | reference |  | The layout of the view that is displayed on top of the cursor to paste inside a TextEdit field. |
| `android:textEditNoPasteWindowLayout` | reference |  | Variation of textEditPasteWindowLayout displayed when the clipboard is empty. |
| `android:textEditSidePasteWindowLayout` | reference |  | Used instead of textEditPasteWindowLayout when the window is moved on the side of the insertion cursor because it would be clipped if it were positioned on top. |
| `android:textEditSideNoPasteWindowLayout` | reference |  | Variation of textEditSidePasteWindowLayout displayed when the clipboard is empty. |
| `android:textEditSuggestionItemLayout` | reference |  | Layout of the TextView item that will populate the suggestion popup window. |
| `android:textEditSuggestionContainerLayout` | reference |  | Layout of the container of the suggestion popup window. |
| `android:textEditSuggestionHighlightStyle` | reference |  | Text appearance of the focused words to be replaced by suggested word. |
| `android:textCursorDrawable` | reference |  | Reference to a drawable that will be drawn under the insertion cursor. |
| `android:textIsSelectable` | boolean |  | Indicates that the content of a non-editable TextView can be selected. Default value is false. EditText content is always selectable. |
| `android:textAllCaps` | boolean |  | Present the text in ALL CAPS. This may use a small-caps form when available. |
| `android:elegantTextHeight` | boolean |  | Elegant text height, especially for less compacted complex script text. |
| `android:fallbackLineSpacing` | boolean |  | Whether to respect the ascent and descent of the fallback fonts that are used in displaying the text. When true, fallback fonts that end up getting used can increase the ascent and descent of the lines that they are used on. |
| `android:letterSpacing` | float |  | Text letter-spacing. |
| `android:fontFeatureSettings` | string |  | Font feature settings. |
| `android:fontVariationSettings` | string |  | Font variation settings. |
| `android:breakStrategy` | enum | simple / high_quality / balanced | Break strategy (control over paragraph layout). |
| `android:hyphenationFrequency` | enum | none / normal / full / normalFast / fullFast | Frequency of automatic hyphenation. |
| `android:lineBreakStyle` | enum | none / loose / normal / strict | Specifies the strictness of line-breaking rules applied within an element. |
| `android:lineBreakWordStyle` | enum | none / phrase | Specifies the phrase-based breaking opportunities. |
| `android:autoSizeTextType` | enum | none / uniform | Specify the type of auto-size. Note that this feature is not supported by EditText, works only for TextView. |
| `android:autoSizeStepGranularity` | dimension |  | Specify the auto-size step size if `autoSizeTextType` is set to `uniform`. The default is 1px. Overwrites `autoSizePresetSizes` if set. |
| `android:autoSizePresetSizes` |  |  | Resource array of dimensions to be used in conjunction with `autoSizeTextType` set to `uniform`. Overrides `autoSizeStepGranularity` if set. |
| `android:autoSizeMinTextSize` | dimension |  | The minimum text size constraint to be used when auto-sizing text. |
| `android:autoSizeMaxTextSize` | dimension |  | The maximum text size constraint to be used when auto-sizing text. |
| `android:justificationMode` | enum | none / inter_word / inter_character | Mode for justification. |
| `android:useBoundsForWidth` | boolean |  | Whether to use width of bounding box as a source of automatic line breaking and drawing. If this value is false, the TextView determines the View width, drawing offset and automatic line breaking based on total advances as text widths. By setting true, use glyph bound's as a source of text width. @FlaggedApi("com.android.text.flags.use_bounds_for_width") |
| `android:shiftDrawingOffsetForStartOverhang` | boolean |  | Whether to shift the drawing offset for prevent clipping start drawing offset. This value is ignored when the useBoundsForWidth attribute is false. If this value is false, the TextView draws text from the zero X coordinate. This is useful for aligning multiple TextViews vertically. If this value is true, the TextView shift the drawing offset not to clip the stroke in the region where the X coordinate is negative. @FlaggedApi("com.android.text.flags.use_bounds_for_width") |
| `android:useLocalePreferredLineHeightForMinimum` | boolean |  | Whether to use the locale preferred line height for the minimum line height. This flag is useful for preventing jitter of entering letters into empty EditText. The line height of the text is determined by the font files used for drawing text in a line. However, in case of the empty text case, the line height cannot be determined and the default line height: usually it is came from a font of Latin script. By making this attribute to true, the TextView/EditText uses a line height that is likely used for the locale associated with the widget. For example, if the system locale is Japanese, the height of the EditText will be adjusted to meet the height of the Japanese font even if the text is empty. The default value for EditText is true if targetSdkVersion is android.os.Build.VERSION_CODE#VANILLA_ICE_CREAM or later, otherwise false. For other TextViews, the default value is false. @FlaggedApi("com.android.text.flags.fix_line_height_for_locale") |
| `android:format12Hour` | string |  | Specifies the formatting pattern used to show the time and/or date in 12-hour mode. Please refer to android.text.format.DateFormat for a complete description of accepted formatting patterns. The default pattern is a locale-appropriate equivalent of "h:mm a". |
| `android:format24Hour` | string |  | Specifies the formatting pattern used to show the time and/or date in 24-hour mode. Please refer to android.text.format.DateFormat for a complete description of accepted formatting patterns. The default pattern is a locale-appropriate equivalent of "H:mm". |
| `android:timeZone` | string |  | Specifies the time zone to use. When this attribute is specified, the TextClock will ignore the time zone of the system. To use the user's time zone, do not specify this attribute. The default value is the user's time zone. Please refer to java.util.TimeZone for more information about time zone ids. |


### 1.31 AnalogClock


模拟时钟。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:dial` | reference |  |  |
| `android:hand_hour` | reference |  |  |
| `android:hand_minute` | reference |  |  |
| `android:hand_second` | reference |  |  |
| `android:timeZone` | string |  | Specifies the time zone to use. When this attribute is specified, the TextClock will ignore the time zone of the system. To use the user's time zone, do not specify this attribute. The default value is the user's time zone. Please refer to java.util.TimeZone for more information about time zone ids. |
| `android:dialTint` | color |  | Tint to apply to the dial graphic. |
| `android:dialTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the dial graphic tint. |
| `android:hand_hourTint` | color |  | Tint to apply to the hour hand graphic. |
| `android:hand_hourTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the hour hand graphic tint. |
| `android:hand_minuteTint` | color |  | Tint to apply to the minute hand graphic. |
| `android:hand_minuteTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the minute hand graphic tint. |
| `android:hand_secondTint` | color |  | Tint to apply to the second hand graphic. |
| `android:hand_secondTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the second hand graphic tint. |


### 1.32 CalendarView


日历视图。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:animateLayoutChanges` | boolean |  | Defines whether changes in layout (caused by adding and removing items) should cause a LayoutTransition to run. When this flag is set to true, a default LayoutTransition object will be set on the ViewGroup container and default animations will run when these layout changes occur. |
| `android:clipChildren` | boolean |  | Defines whether a child is limited to draw inside of its bounds or not. This is useful with animations that scale the size of the children to more than 100% for instance. In such a case, this property should be set to false to allow the children to draw outside of their bounds. The default value of this property is true. |
| `android:clipToPadding` | boolean |  | Defines whether the ViewGroup will clip its children and resize (but not clip) any EdgeEffect to its padding, if padding is not zero. This property is set to true by default. |
| `android:layoutAnimation` | reference |  | Defines the layout animation to use the first time the ViewGroup is laid out. Layout animations can also be started manually after the first layout. |
| `android:animationCache` | boolean |  | Defines whether layout animations should create a drawing cache for their children. Enabling the animation cache consumes more memory and requires a longer initialization but provides better performance. The animation cache is enabled by default. |
| `android:persistentDrawingCache` | flag | none / animation / scrolling / all | Defines the persistence of the drawing cache. The drawing cache might be enabled by a ViewGroup for all its children in specific situations (for instance during a scrolling.) This property lets you persist the cache in memory after its initial usage. Persisting the cache consumes more memory but may prevent frequent garbage collection if the cache is created over and over again. By default the persistence is set to scrolling. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:alwaysDrawnWithCache` | boolean |  | Defines whether the ViewGroup should always draw its children using their drawing cache or not. The default value is true. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:addStatesFromChildren` | boolean |  | Sets whether this ViewGroup's drawable states also include its children's drawable states. This is used, for example, to make a group appear to be focused when its child EditText or button is focused. |
| `android:descendantFocusability` | enum | beforeDescendants / afterDescendants / blocksDescendants | Defines the relationship between the ViewGroup and its descendants when looking for a View to take focus. |
| `android:touchscreenBlocksFocus` | boolean |  | Set to true if this ViewGroup blocks focus in the presence of a touchscreen. |
| `android:splitMotionEvents` | boolean |  | Sets whether this ViewGroup should split MotionEvents to separate child views during touch event dispatch. If false (default prior to HONEYCOMB), touch events will be dispatched to the child view where the first pointer went down until the last pointer goes up. If true (default for HONEYCOMB and later), touch events may be dispatched to multiple children. MotionEvents for each pointer will be dispatched to the child view where the initial ACTION_DOWN event happened. See android.view.ViewGroup#setMotionEventSplittingEnabled(boolean) for more information. |
| `android:layoutMode` | enum | clipBounds / opticalBounds | Defines the layout mode of this ViewGroup. |
| `android:transitionGroup` | boolean |  | Sets whether or not this ViewGroup should be treated as a single entity when doing an Activity transition. Typically, the elements inside a ViewGroup are each transitioned from the scene individually. The default for a ViewGroup is false unless it has a background. See android.app.ActivityOptions#makeSceneTransitionAnimation(android.app.Activity, android.view.View, String) for more information. Corresponds to android.view.ViewGroup#setTransitionGroup(boolean). |
| `android:firstDayOfWeek` | integer |  | The first day of week according to java.util.Calendar. |
| `android:minDate` | string |  | The minimal date shown by this calendar view in mm/dd/yyyy format. |
| `android:maxDate` | string |  | The maximal date shown by this calendar view in mm/dd/yyyy format. |
| `android:monthTextAppearance` | reference |  | The text appearance for the month and year in the calendar header. |
| `android:weekDayTextAppearance` | reference |  | The text appearance for the week day abbreviation in the calendar header. |
| `android:dateTextAppearance` | reference |  | The text appearance for the day numbers in the calendar grid. |
| `android:daySelectorColor` | color |  | @hide The background color used for the day selection indicator. |
| `android:dayHighlightColor` | color |  | @hide The background color used for the day highlight indicator. |
| `android:calendarViewMode` | enum | holo / material | @hide Which style of calendar delegate to use. |
| `android:showWeekNumber` | boolean |  | @deprecated Whether do show week numbers. |
| `android:shownWeekCount` | integer |  | @deprecated The number of weeks to be shown. |
| `android:selectedWeekBackgroundColor` | color\|reference |  | @deprecated The background color for the selected week. |
| `android:focusedMonthDateColor` | color\|reference |  | @deprecated The color for the dates of the focused month. |
| `android:unfocusedMonthDateColor` | color\|reference |  | @deprecated The color for the dates of an unfocused month. |
| `android:weekNumberColor` | color\|reference |  | @deprecated The color for the week numbers. |
| `android:weekSeparatorLineColor` | color\|reference |  | @deprecated The color for the separator line between weeks. |
| `android:selectedDateVerticalBar` | reference |  | @deprecated Drawable for the vertical bar shown at the beginning and at the end of the selected date. |


### 1.33 NumberPicker


数字选择器。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:animateLayoutChanges` | boolean |  | Defines whether changes in layout (caused by adding and removing items) should cause a LayoutTransition to run. When this flag is set to true, a default LayoutTransition object will be set on the ViewGroup container and default animations will run when these layout changes occur. |
| `android:clipChildren` | boolean |  | Defines whether a child is limited to draw inside of its bounds or not. This is useful with animations that scale the size of the children to more than 100% for instance. In such a case, this property should be set to false to allow the children to draw outside of their bounds. The default value of this property is true. |
| `android:clipToPadding` | boolean |  | Defines whether the ViewGroup will clip its children and resize (but not clip) any EdgeEffect to its padding, if padding is not zero. This property is set to true by default. |
| `android:layoutAnimation` | reference |  | Defines the layout animation to use the first time the ViewGroup is laid out. Layout animations can also be started manually after the first layout. |
| `android:animationCache` | boolean |  | Defines whether layout animations should create a drawing cache for their children. Enabling the animation cache consumes more memory and requires a longer initialization but provides better performance. The animation cache is enabled by default. |
| `android:persistentDrawingCache` | flag | none / animation / scrolling / all | Defines the persistence of the drawing cache. The drawing cache might be enabled by a ViewGroup for all its children in specific situations (for instance during a scrolling.) This property lets you persist the cache in memory after its initial usage. Persisting the cache consumes more memory but may prevent frequent garbage collection if the cache is created over and over again. By default the persistence is set to scrolling. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:alwaysDrawnWithCache` | boolean |  | Defines whether the ViewGroup should always draw its children using their drawing cache or not. The default value is true. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:addStatesFromChildren` | boolean |  | Sets whether this ViewGroup's drawable states also include its children's drawable states. This is used, for example, to make a group appear to be focused when its child EditText or button is focused. |
| `android:descendantFocusability` | enum | beforeDescendants / afterDescendants / blocksDescendants | Defines the relationship between the ViewGroup and its descendants when looking for a View to take focus. |
| `android:touchscreenBlocksFocus` | boolean |  | Set to true if this ViewGroup blocks focus in the presence of a touchscreen. |
| `android:splitMotionEvents` | boolean |  | Sets whether this ViewGroup should split MotionEvents to separate child views during touch event dispatch. If false (default prior to HONEYCOMB), touch events will be dispatched to the child view where the first pointer went down until the last pointer goes up. If true (default for HONEYCOMB and later), touch events may be dispatched to multiple children. MotionEvents for each pointer will be dispatched to the child view where the initial ACTION_DOWN event happened. See android.view.ViewGroup#setMotionEventSplittingEnabled(boolean) for more information. |
| `android:layoutMode` | enum | clipBounds / opticalBounds | Defines the layout mode of this ViewGroup. |
| `android:transitionGroup` | boolean |  | Sets whether or not this ViewGroup should be treated as a single entity when doing an Activity transition. Typically, the elements inside a ViewGroup are each transitioned from the scene individually. The default for a ViewGroup is false unless it has a background. See android.app.ActivityOptions#makeSceneTransitionAnimation(android.app.Activity, android.view.View, String) for more information. Corresponds to android.view.ViewGroup#setTransitionGroup(boolean). |
| `android:solidColor` | color\|reference |  | @hide Color for the solid color background if such for optimized rendering. |
| `android:selectionDivider` | reference |  | @hide The divider for making the selection area. |
| `android:selectionDividerHeight` | dimension |  | The height of the selection divider. |
| `android:selectionDividersDistance` | dimension |  | @hide The distance between the two selection dividers. |
| `android:internalMinHeight` | dimension |  | @hide The min height of the NumberPicker. |
| `android:internalMaxHeight` | dimension |  | @hide The max height of the NumberPicker. |
| `android:internalMinWidth` | dimension |  | @hide The min width of the NumberPicker. |
| `android:internalMaxWidth` | dimension |  | @hide The max width of the NumberPicker. |
| `android:internalLayout` | reference |  | @hide The layout of the date picker. |
| `android:virtualButtonPressedDrawable` | reference |  | @hide The drawable for pressed virtual (increment/decrement) buttons. |
| `android:hideWheelUntilFocused` | boolean |  | @hide If true then the selector wheel is hidden until the picker has focus. |


### 1.34 DatePicker


日期选择器。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:animateLayoutChanges` | boolean |  | Defines whether changes in layout (caused by adding and removing items) should cause a LayoutTransition to run. When this flag is set to true, a default LayoutTransition object will be set on the ViewGroup container and default animations will run when these layout changes occur. |
| `android:clipChildren` | boolean |  | Defines whether a child is limited to draw inside of its bounds or not. This is useful with animations that scale the size of the children to more than 100% for instance. In such a case, this property should be set to false to allow the children to draw outside of their bounds. The default value of this property is true. |
| `android:clipToPadding` | boolean |  | Defines whether the ViewGroup will clip its children and resize (but not clip) any EdgeEffect to its padding, if padding is not zero. This property is set to true by default. |
| `android:layoutAnimation` | reference |  | Defines the layout animation to use the first time the ViewGroup is laid out. Layout animations can also be started manually after the first layout. |
| `android:animationCache` | boolean |  | Defines whether layout animations should create a drawing cache for their children. Enabling the animation cache consumes more memory and requires a longer initialization but provides better performance. The animation cache is enabled by default. |
| `android:persistentDrawingCache` | flag | none / animation / scrolling / all | Defines the persistence of the drawing cache. The drawing cache might be enabled by a ViewGroup for all its children in specific situations (for instance during a scrolling.) This property lets you persist the cache in memory after its initial usage. Persisting the cache consumes more memory but may prevent frequent garbage collection if the cache is created over and over again. By default the persistence is set to scrolling. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:alwaysDrawnWithCache` | boolean |  | Defines whether the ViewGroup should always draw its children using their drawing cache or not. The default value is true. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:addStatesFromChildren` | boolean |  | Sets whether this ViewGroup's drawable states also include its children's drawable states. This is used, for example, to make a group appear to be focused when its child EditText or button is focused. |
| `android:descendantFocusability` | enum | beforeDescendants / afterDescendants / blocksDescendants | Defines the relationship between the ViewGroup and its descendants when looking for a View to take focus. |
| `android:touchscreenBlocksFocus` | boolean |  | Set to true if this ViewGroup blocks focus in the presence of a touchscreen. |
| `android:splitMotionEvents` | boolean |  | Sets whether this ViewGroup should split MotionEvents to separate child views during touch event dispatch. If false (default prior to HONEYCOMB), touch events will be dispatched to the child view where the first pointer went down until the last pointer goes up. If true (default for HONEYCOMB and later), touch events may be dispatched to multiple children. MotionEvents for each pointer will be dispatched to the child view where the initial ACTION_DOWN event happened. See android.view.ViewGroup#setMotionEventSplittingEnabled(boolean) for more information. |
| `android:layoutMode` | enum | clipBounds / opticalBounds | Defines the layout mode of this ViewGroup. |
| `android:transitionGroup` | boolean |  | Sets whether or not this ViewGroup should be treated as a single entity when doing an Activity transition. Typically, the elements inside a ViewGroup are each transitioned from the scene individually. The default for a ViewGroup is false unless it has a background. See android.app.ActivityOptions#makeSceneTransitionAnimation(android.app.Activity, android.view.View, String) for more information. Corresponds to android.view.ViewGroup#setTransitionGroup(boolean). |
| `android:firstDayOfWeek` | integer |  | The first day of week according to java.util.Calendar. |
| `android:minDate` | string |  | The minimal date shown by this calendar view in mm/dd/yyyy format. |
| `android:maxDate` | string |  | The maximal date shown by this calendar view in mm/dd/yyyy format. |
| `android:spinnersShown` | boolean |  | Whether the spinners are shown. Only valid for "spinner" mode. |
| `android:calendarViewShown` | boolean |  | Whether the calendar view is shown. Only valid for "spinner" mode. |
| `android:internalLayout` | reference |  | @hide The layout of the date picker. |
| `android:legacyLayout` | reference |  | @hide The layout of the legacy DatePicker. |
| `android:headerTextColor` | color |  | The text color for the selected date header text, ex. "2014" or "Tue, Mar 18". This should be a color state list where the activated state will be used when the year picker or day picker is active. |
| `android:headerBackground` | color\|reference |  | Default background for the menu header. |
| `android:yearListItemTextAppearance` | reference |  | The list year's text appearance in the list. [已废弃] Use yearListTextColor. |
| `android:yearListItemActivatedTextAppearance` | reference |  | @hide The list year's text appearance in the list when activated. |
| `android:calendarTextColor` | color |  | The text color list of the calendar. |
| `android:datePickerMode` | enum | spinner / calendar | Defines the look of the widget. Prior to the L release, the only choice was spinner. As of L, with the Material theme selected, the default layout is calendar, but this attribute can be used to force spinner to be used instead. |
| `android:startYear` | integer |  | The first year (inclusive), for example "1940". [已废弃] Use minDate instead. |
| `android:endYear` | integer |  | The last year (inclusive), for example "2010". [已废弃] Use maxDate instead. |
| `android:headerMonthTextAppearance` | reference |  | The text appearance for the month (ex. May) in the selected date header. [已废弃] Use headerTextColor instead. |
| `android:headerDayOfMonthTextAppearance` | reference |  | The text appearance for the day of month (ex. 28) in the selected date header. [已废弃] Use headerTextColor instead. |
| `android:headerYearTextAppearance` | reference |  | The text appearance for the year (ex. 2014) in the selected date header. [已废弃] Use headerTextColor instead. |
| `android:dayOfWeekBackground` | color |  | The background color for the header's day of week. [已废弃] No longer displayed. |
| `android:dayOfWeekTextAppearance` | reference |  | The text color for the header's day of week. [已废弃] No longer displayed. |
| `android:yearListSelectorColor` | color |  | The list year's selected circle color in the list. [已废弃] No longer displayed. |
| `android:dialogMode` | boolean |  | @hide Whether this time picker is being displayed within a dialog, in which case it may ignore the requested time picker mode due to space considerations. |


### 1.35 TimePicker


时间选择器。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:animateLayoutChanges` | boolean |  | Defines whether changes in layout (caused by adding and removing items) should cause a LayoutTransition to run. When this flag is set to true, a default LayoutTransition object will be set on the ViewGroup container and default animations will run when these layout changes occur. |
| `android:clipChildren` | boolean |  | Defines whether a child is limited to draw inside of its bounds or not. This is useful with animations that scale the size of the children to more than 100% for instance. In such a case, this property should be set to false to allow the children to draw outside of their bounds. The default value of this property is true. |
| `android:clipToPadding` | boolean |  | Defines whether the ViewGroup will clip its children and resize (but not clip) any EdgeEffect to its padding, if padding is not zero. This property is set to true by default. |
| `android:layoutAnimation` | reference |  | Defines the layout animation to use the first time the ViewGroup is laid out. Layout animations can also be started manually after the first layout. |
| `android:animationCache` | boolean |  | Defines whether layout animations should create a drawing cache for their children. Enabling the animation cache consumes more memory and requires a longer initialization but provides better performance. The animation cache is enabled by default. |
| `android:persistentDrawingCache` | flag | none / animation / scrolling / all | Defines the persistence of the drawing cache. The drawing cache might be enabled by a ViewGroup for all its children in specific situations (for instance during a scrolling.) This property lets you persist the cache in memory after its initial usage. Persisting the cache consumes more memory but may prevent frequent garbage collection if the cache is created over and over again. By default the persistence is set to scrolling. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:alwaysDrawnWithCache` | boolean |  | Defines whether the ViewGroup should always draw its children using their drawing cache or not. The default value is true. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:addStatesFromChildren` | boolean |  | Sets whether this ViewGroup's drawable states also include its children's drawable states. This is used, for example, to make a group appear to be focused when its child EditText or button is focused. |
| `android:descendantFocusability` | enum | beforeDescendants / afterDescendants / blocksDescendants | Defines the relationship between the ViewGroup and its descendants when looking for a View to take focus. |
| `android:touchscreenBlocksFocus` | boolean |  | Set to true if this ViewGroup blocks focus in the presence of a touchscreen. |
| `android:splitMotionEvents` | boolean |  | Sets whether this ViewGroup should split MotionEvents to separate child views during touch event dispatch. If false (default prior to HONEYCOMB), touch events will be dispatched to the child view where the first pointer went down until the last pointer goes up. If true (default for HONEYCOMB and later), touch events may be dispatched to multiple children. MotionEvents for each pointer will be dispatched to the child view where the initial ACTION_DOWN event happened. See android.view.ViewGroup#setMotionEventSplittingEnabled(boolean) for more information. |
| `android:layoutMode` | enum | clipBounds / opticalBounds | Defines the layout mode of this ViewGroup. |
| `android:transitionGroup` | boolean |  | Sets whether or not this ViewGroup should be treated as a single entity when doing an Activity transition. Typically, the elements inside a ViewGroup are each transitioned from the scene individually. The default for a ViewGroup is false unless it has a background. See android.app.ActivityOptions#makeSceneTransitionAnimation(android.app.Activity, android.view.View, String) for more information. Corresponds to android.view.ViewGroup#setTransitionGroup(boolean). |
| `android:legacyLayout` | reference |  | @hide The layout of the legacy DatePicker. |
| `android:internalLayout` | reference |  | @hide The layout of the date picker. |
| `android:headerTextColor` | color |  | The text color for the selected date header text, ex. "2014" or "Tue, Mar 18". This should be a color state list where the activated state will be used when the year picker or day picker is active. |
| `android:headerBackground` | color\|reference |  | Default background for the menu header. |
| `android:numbersTextColor` | color |  | The color for the hours/minutes numbers. This should be a color state list where the activated state will be used when the number is active. |
| `android:numbersInnerTextColor` | color |  | The color for the inner hours numbers used in 24-hour mode. This should be a color state list where the activated state will be used when the number is active. |
| `android:numbersBackgroundColor` | color |  | The background color for the hours/minutes numbers. |
| `android:numbersSelectorColor` | color |  | The color for the hours/minutes selector. |
| `android:timePickerMode` | enum | spinner / clock | Defines the look of the widget. Prior to the L release, the only choice was spinner. As of L, with the Material theme selected, the default layout is clock, but this attribute can be used to force spinner to be used instead. |
| `android:headerAmPmTextAppearance` | reference |  | The text appearance for the AM/PM header. @deprecated Use headerTextColor instead. |
| `android:headerTimeTextAppearance` | reference |  | The text appearance for the time header. @deprecated Use headerTextColor instead. |
| `android:amPmTextColor` | color |  | The color for the AM/PM selectors. [已废弃] Use headerTextColor instead. |
| `android:amPmBackgroundColor` | color |  | The background color state list for the AM/PM selectors. [已废弃] Use headerBackground instead. |
| `android:dialogMode` | boolean |  | @hide Whether this time picker is being displayed within a dialog, in which case it may ignore the requested time picker mode due to space considerations. |


### 1.36 SearchView


搜索框控件。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:animateLayoutChanges` | boolean |  | Defines whether changes in layout (caused by adding and removing items) should cause a LayoutTransition to run. When this flag is set to true, a default LayoutTransition object will be set on the ViewGroup container and default animations will run when these layout changes occur. |
| `android:clipChildren` | boolean |  | Defines whether a child is limited to draw inside of its bounds or not. This is useful with animations that scale the size of the children to more than 100% for instance. In such a case, this property should be set to false to allow the children to draw outside of their bounds. The default value of this property is true. |
| `android:clipToPadding` | boolean |  | Defines whether the ViewGroup will clip its children and resize (but not clip) any EdgeEffect to its padding, if padding is not zero. This property is set to true by default. |
| `android:layoutAnimation` | reference |  | Defines the layout animation to use the first time the ViewGroup is laid out. Layout animations can also be started manually after the first layout. |
| `android:animationCache` | boolean |  | Defines whether layout animations should create a drawing cache for their children. Enabling the animation cache consumes more memory and requires a longer initialization but provides better performance. The animation cache is enabled by default. |
| `android:persistentDrawingCache` | flag | none / animation / scrolling / all | Defines the persistence of the drawing cache. The drawing cache might be enabled by a ViewGroup for all its children in specific situations (for instance during a scrolling.) This property lets you persist the cache in memory after its initial usage. Persisting the cache consumes more memory but may prevent frequent garbage collection if the cache is created over and over again. By default the persistence is set to scrolling. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:alwaysDrawnWithCache` | boolean |  | Defines whether the ViewGroup should always draw its children using their drawing cache or not. The default value is true. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:addStatesFromChildren` | boolean |  | Sets whether this ViewGroup's drawable states also include its children's drawable states. This is used, for example, to make a group appear to be focused when its child EditText or button is focused. |
| `android:descendantFocusability` | enum | beforeDescendants / afterDescendants / blocksDescendants | Defines the relationship between the ViewGroup and its descendants when looking for a View to take focus. |
| `android:touchscreenBlocksFocus` | boolean |  | Set to true if this ViewGroup blocks focus in the presence of a touchscreen. |
| `android:splitMotionEvents` | boolean |  | Sets whether this ViewGroup should split MotionEvents to separate child views during touch event dispatch. If false (default prior to HONEYCOMB), touch events will be dispatched to the child view where the first pointer went down until the last pointer goes up. If true (default for HONEYCOMB and later), touch events may be dispatched to multiple children. MotionEvents for each pointer will be dispatched to the child view where the initial ACTION_DOWN event happened. See android.view.ViewGroup#setMotionEventSplittingEnabled(boolean) for more information. |
| `android:layoutMode` | enum | clipBounds / opticalBounds | Defines the layout mode of this ViewGroup. |
| `android:transitionGroup` | boolean |  | Sets whether or not this ViewGroup should be treated as a single entity when doing an Activity transition. Typically, the elements inside a ViewGroup are each transitioned from the scene individually. The default for a ViewGroup is false unless it has a background. See android.app.ActivityOptions#makeSceneTransitionAnimation(android.app.Activity, android.view.View, String) for more information. Corresponds to android.view.ViewGroup#setTransitionGroup(boolean). |
| `android:layout` | reference |  | Supply an identifier for the layout resource to inflate when the ViewStub becomes visible or when forced to do so. The layout resource must be a valid reference to a layout. |
| `android:iconifiedByDefault` | boolean |  | The default state of the SearchView. If true, it will be iconified when not in use and expanded when clicked. |
| `android:maxWidth` | dimension |  | An optional argument to supply a maximum width for this view. See {see android.widget.ImageView#setMaxWidth} for details. |
| `android:queryHint` | string |  | An optional query hint string to be displayed in the empty query field. |
| `android:defaultQueryHint` | string |  | Default query hint used when `queryHint` is undefined and the search view's `SearchableInfo` does not provide a hint. @hide |
| `android:imeOptions` | flag | normal / actionUnspecified / actionNone / actionGo / actionSearch / actionSend / actionNext / actionDone / actionPrevious / flagNoPersonalizedLearning / flagNoFullscreen / flagNavigatePrevious / flagNavigateNext / flagNoExtractUi / flagNoAccessoryAction / flagNoEnterAction / flagForceAscii | Additional features you can enable in an IME associated with an editor to improve the integration with your application. The constants here correspond to those defined by android.view.inputmethod.EditorInfo#imeOptions. |
| `android:inputType` | flag | none / text / textCapCharacters / textCapWords / textCapSentences / textAutoCorrect / textAutoComplete / textMultiLine / textImeMultiLine / textNoSuggestions / textEnableTextConversionSuggestions / textUri / textEmailAddress / textEmailSubject / textShortMessage / textLongMessage / textPersonName / textPostalAddress / textPassword / textVisiblePassword / textWebEditText / textFilter / textPhonetic / textWebEmailAddress / textWebPassword / number / numberSigned / numberDecimal / numberPassword / phone / datetime / date / time | The type of data being placed in a text field, used to help an input method decide how to let the user enter text. The constants here correspond to those defined by android.text.InputType. Generally you can select a single value, though some can be combined together as indicated. Setting this attribute to anything besides none also implies that the text is editable. |
| `android:closeIcon` | reference |  | Close button icon. |
| `android:goIcon` | reference |  | Go button icon. |
| `android:searchIcon` | reference |  | Search icon. |
| `android:searchHintIcon` | reference |  | Search icon displayed as a text field hint. |
| `android:voiceIcon` | reference |  | Voice button icon. |
| `android:commitIcon` | reference |  | Commit icon shown in the query suggestion row. |
| `android:suggestionRowLayout` | reference |  | Layout for query suggestion rows. |
| `android:queryBackground` | reference |  | Background for the section containing the search query. |
| `android:submitBackground` | reference |  | Background for the section containing the action (for example, voice search). |


### 1.37 Toolbar


工具栏（AOSP 版本；app 开发通常用 androidx.appcompat.widget.Toolbar）。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:animateLayoutChanges` | boolean |  | Defines whether changes in layout (caused by adding and removing items) should cause a LayoutTransition to run. When this flag is set to true, a default LayoutTransition object will be set on the ViewGroup container and default animations will run when these layout changes occur. |
| `android:clipChildren` | boolean |  | Defines whether a child is limited to draw inside of its bounds or not. This is useful with animations that scale the size of the children to more than 100% for instance. In such a case, this property should be set to false to allow the children to draw outside of their bounds. The default value of this property is true. |
| `android:clipToPadding` | boolean |  | Defines whether the ViewGroup will clip its children and resize (but not clip) any EdgeEffect to its padding, if padding is not zero. This property is set to true by default. |
| `android:layoutAnimation` | reference |  | Defines the layout animation to use the first time the ViewGroup is laid out. Layout animations can also be started manually after the first layout. |
| `android:animationCache` | boolean |  | Defines whether layout animations should create a drawing cache for their children. Enabling the animation cache consumes more memory and requires a longer initialization but provides better performance. The animation cache is enabled by default. |
| `android:persistentDrawingCache` | flag | none / animation / scrolling / all | Defines the persistence of the drawing cache. The drawing cache might be enabled by a ViewGroup for all its children in specific situations (for instance during a scrolling.) This property lets you persist the cache in memory after its initial usage. Persisting the cache consumes more memory but may prevent frequent garbage collection if the cache is created over and over again. By default the persistence is set to scrolling. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:alwaysDrawnWithCache` | boolean |  | Defines whether the ViewGroup should always draw its children using their drawing cache or not. The default value is true. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:addStatesFromChildren` | boolean |  | Sets whether this ViewGroup's drawable states also include its children's drawable states. This is used, for example, to make a group appear to be focused when its child EditText or button is focused. |
| `android:descendantFocusability` | enum | beforeDescendants / afterDescendants / blocksDescendants | Defines the relationship between the ViewGroup and its descendants when looking for a View to take focus. |
| `android:touchscreenBlocksFocus` | boolean |  | Set to true if this ViewGroup blocks focus in the presence of a touchscreen. |
| `android:splitMotionEvents` | boolean |  | Sets whether this ViewGroup should split MotionEvents to separate child views during touch event dispatch. If false (default prior to HONEYCOMB), touch events will be dispatched to the child view where the first pointer went down until the last pointer goes up. If true (default for HONEYCOMB and later), touch events may be dispatched to multiple children. MotionEvents for each pointer will be dispatched to the child view where the initial ACTION_DOWN event happened. See android.view.ViewGroup#setMotionEventSplittingEnabled(boolean) for more information. |
| `android:layoutMode` | enum | clipBounds / opticalBounds | Defines the layout mode of this ViewGroup. |
| `android:transitionGroup` | boolean |  | Sets whether or not this ViewGroup should be treated as a single entity when doing an Activity transition. Typically, the elements inside a ViewGroup are each transitioned from the scene individually. The default for a ViewGroup is false unless it has a background. See android.app.ActivityOptions#makeSceneTransitionAnimation(android.app.Activity, android.view.View, String) for more information. Corresponds to android.view.ViewGroup#setTransitionGroup(boolean). |
| `android:titleTextAppearance` | reference |  |  |
| `android:subtitleTextAppearance` | reference |  |  |
| `android:title` | string |  | The title associated with the item. |
| `android:subtitle` | string |  | Specifies subtitle text used for navigationMode="normal". |
| `android:gravity` | flag | top / bottom / left / right / center_vertical / fill_vertical / center_horizontal / fill_horizontal / center / fill / clip_vertical / clip_horizontal / start / end | Specifies how an object should position its content, on both the X and Y axes, within its own bounds. |
| `android:titleMargin` | dimension |  | Specifies extra space on the left, start, right and end sides of the toolbar's title. Margin values should be positive. |
| `android:titleMarginStart` | dimension |  | Specifies extra space on the start side of the toolbar's title. If both this attribute and titleMargin are specified, then this attribute takes precedence. Margin values should be positive. |
| `android:titleMarginEnd` | dimension |  | Specifies extra space on the end side of the toolbar's title. If both this attribute and titleMargin are specified, then this attribute takes precedence. Margin values should be positive. |
| `android:titleMarginTop` | dimension |  | Specifies extra space on the top side of the toolbar's title. If both this attribute and titleMargin are specified, then this attribute takes precedence. Margin values should be positive. |
| `android:titleMarginBottom` | dimension |  | Specifies extra space on the bottom side of the toolbar's title. If both this attribute and titleMargin are specified, then this attribute takes precedence. Margin values should be positive. |
| `android:contentInsetStart` | dimension |  | Minimum inset for content views within a bar. Navigation buttons and menu views are excepted. Only valid for some themes and configurations. |
| `android:contentInsetEnd` | dimension |  | Minimum inset for content views within a bar. Navigation buttons and menu views are excepted. Only valid for some themes and configurations. |
| `android:contentInsetLeft` | dimension |  | Minimum inset for content views within a bar. Navigation buttons and menu views are excepted. Only valid for some themes and configurations. |
| `android:contentInsetRight` | dimension |  | Minimum inset for content views within a bar. Navigation buttons and menu views are excepted. Only valid for some themes and configurations. |
| `android:contentInsetStartWithNavigation` | dimension |  | Minimum inset for content views within a bar when a navigation button is present, such as the Up button. Only valid for some themes and configurations. |
| `android:contentInsetEndWithActions` | dimension |  | Minimum inset for content views within a bar when actions from a menu are present. Only valid for some themes and configurations. |
| `android:maxButtonHeight` | dimension |  |  |
| `android:navigationButtonStyle` | reference |  |  |
| `android:buttonGravity` | flag | top / bottom |  |
| `android:collapseIcon` | reference |  | Icon drawable to use for the collapse button. |
| `android:collapseContentDescription` | string |  | Text to set as the content description for the collapse button. |
| `android:popupTheme` | reference |  | Theme to use for the completion popup window. |
| `android:navigationIcon` | reference |  | Icon drawable to use for the navigation button located at the start of the toolbar. |
| `android:navigationContentDescription` | string |  | Text to set as the content description for the navigation button located at the start of the toolbar. |
| `android:logo` |  |  | Specifies the drawable used for the application logo. |
| `android:logoDescription` | string |  | A content description string to describe the appearance of the associated logo image. |
| `android:titleTextColor` | color |  | A color to apply to the title string. |
| `android:subtitleTextColor` | color |  | A color to apply to the subtitle string. |


**布局参数（`Toolbar_LayoutParams`）**：`android:layout_gravity`


### 1.38 ViewStub


惰性加载占位视图。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:layout` | reference |  | Supply an identifier for the layout resource to inflate when the ViewStub becomes visible or when forced to do so. The layout resource must be a valid reference to a layout. |
| `android:inflatedId` | reference |  | Overrides the id of the inflated View with this value. |


### 1.39 SurfaceView


独立绘图表面的视图，AOSP 未定义专属属性。


> 无专属属性，仅可使用 §1.1 的 View 通用属性。


**布局参数（`ViewGroup_Layout`）**：`android:layout_width`、`android:layout_height`


**布局参数（`ViewGroup_MarginLayout`）**：`android:layout_width`、`android:layout_height`、`android:layout_margin`、`android:layout_marginLeft`、`android:layout_marginTop`、`android:layout_marginRight`、`android:layout_marginBottom`、`android:layout_marginStart`、`android:layout_marginEnd`、`android:layout_marginHorizontal`、`android:layout_marginVertical`


### 1.40 TextureView


可用于显示内容流的视图，AOSP 未定义专属属性。


> 无专属属性，仅可使用 §1.1 的 View 通用属性。


**布局参数（`ViewGroup_Layout`）**：`android:layout_width`、`android:layout_height`


**布局参数（`ViewGroup_MarginLayout`）**：`android:layout_width`、`android:layout_height`、`android:layout_margin`、`android:layout_marginLeft`、`android:layout_marginTop`、`android:layout_marginRight`、`android:layout_marginBottom`、`android:layout_marginStart`、`android:layout_marginEnd`、`android:layout_marginHorizontal`、`android:layout_marginVertical`


### 1.41 Space


轻量空白间隔视图，AOSP 未定义专属属性。


> 无专属属性，仅可使用 §1.1 的 View 通用属性。


**布局参数（`ViewGroup_Layout`）**：`android:layout_width`、`android:layout_height`


**布局参数（`ViewGroup_MarginLayout`）**：`android:layout_width`、`android:layout_height`、`android:layout_margin`、`android:layout_marginLeft`、`android:layout_marginTop`、`android:layout_marginRight`、`android:layout_marginBottom`、`android:layout_marginStart`、`android:layout_marginEnd`、`android:layout_marginHorizontal`、`android:layout_marginVertical`


### 1.42 ViewFlipper


可切换子视图的容器。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:animateLayoutChanges` | boolean |  | Defines whether changes in layout (caused by adding and removing items) should cause a LayoutTransition to run. When this flag is set to true, a default LayoutTransition object will be set on the ViewGroup container and default animations will run when these layout changes occur. |
| `android:clipChildren` | boolean |  | Defines whether a child is limited to draw inside of its bounds or not. This is useful with animations that scale the size of the children to more than 100% for instance. In such a case, this property should be set to false to allow the children to draw outside of their bounds. The default value of this property is true. |
| `android:clipToPadding` | boolean |  | Defines whether the ViewGroup will clip its children and resize (but not clip) any EdgeEffect to its padding, if padding is not zero. This property is set to true by default. |
| `android:layoutAnimation` | reference |  | Defines the layout animation to use the first time the ViewGroup is laid out. Layout animations can also be started manually after the first layout. |
| `android:animationCache` | boolean |  | Defines whether layout animations should create a drawing cache for their children. Enabling the animation cache consumes more memory and requires a longer initialization but provides better performance. The animation cache is enabled by default. |
| `android:persistentDrawingCache` | flag | none / animation / scrolling / all | Defines the persistence of the drawing cache. The drawing cache might be enabled by a ViewGroup for all its children in specific situations (for instance during a scrolling.) This property lets you persist the cache in memory after its initial usage. Persisting the cache consumes more memory but may prevent frequent garbage collection if the cache is created over and over again. By default the persistence is set to scrolling. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:alwaysDrawnWithCache` | boolean |  | Defines whether the ViewGroup should always draw its children using their drawing cache or not. The default value is true. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:addStatesFromChildren` | boolean |  | Sets whether this ViewGroup's drawable states also include its children's drawable states. This is used, for example, to make a group appear to be focused when its child EditText or button is focused. |
| `android:descendantFocusability` | enum | beforeDescendants / afterDescendants / blocksDescendants | Defines the relationship between the ViewGroup and its descendants when looking for a View to take focus. |
| `android:touchscreenBlocksFocus` | boolean |  | Set to true if this ViewGroup blocks focus in the presence of a touchscreen. |
| `android:splitMotionEvents` | boolean |  | Sets whether this ViewGroup should split MotionEvents to separate child views during touch event dispatch. If false (default prior to HONEYCOMB), touch events will be dispatched to the child view where the first pointer went down until the last pointer goes up. If true (default for HONEYCOMB and later), touch events may be dispatched to multiple children. MotionEvents for each pointer will be dispatched to the child view where the initial ACTION_DOWN event happened. See android.view.ViewGroup#setMotionEventSplittingEnabled(boolean) for more information. |
| `android:layoutMode` | enum | clipBounds / opticalBounds | Defines the layout mode of this ViewGroup. |
| `android:transitionGroup` | boolean |  | Sets whether or not this ViewGroup should be treated as a single entity when doing an Activity transition. Typically, the elements inside a ViewGroup are each transitioned from the scene individually. The default for a ViewGroup is false unless it has a background. See android.app.ActivityOptions#makeSceneTransitionAnimation(android.app.Activity, android.view.View, String) for more information. Corresponds to android.view.ViewGroup#setTransitionGroup(boolean). |
| `android:inAnimation` | reference |  | Identifier for the animation to use when a view is shown. |
| `android:outAnimation` | reference |  | Identifier for the animation to use when a view is hidden. |
| `android:animateFirstView` | boolean |  | Defines whether to animate the current View when the ViewAnimation is first displayed. |
| `android:flipInterval` | integer |  |  |
| `android:autoStart` | boolean |  | When true, automatically start animating. |


### 1.43 ViewSwitcher


两视图切换器。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:animateLayoutChanges` | boolean |  | Defines whether changes in layout (caused by adding and removing items) should cause a LayoutTransition to run. When this flag is set to true, a default LayoutTransition object will be set on the ViewGroup container and default animations will run when these layout changes occur. |
| `android:clipChildren` | boolean |  | Defines whether a child is limited to draw inside of its bounds or not. This is useful with animations that scale the size of the children to more than 100% for instance. In such a case, this property should be set to false to allow the children to draw outside of their bounds. The default value of this property is true. |
| `android:clipToPadding` | boolean |  | Defines whether the ViewGroup will clip its children and resize (but not clip) any EdgeEffect to its padding, if padding is not zero. This property is set to true by default. |
| `android:layoutAnimation` | reference |  | Defines the layout animation to use the first time the ViewGroup is laid out. Layout animations can also be started manually after the first layout. |
| `android:animationCache` | boolean |  | Defines whether layout animations should create a drawing cache for their children. Enabling the animation cache consumes more memory and requires a longer initialization but provides better performance. The animation cache is enabled by default. |
| `android:persistentDrawingCache` | flag | none / animation / scrolling / all | Defines the persistence of the drawing cache. The drawing cache might be enabled by a ViewGroup for all its children in specific situations (for instance during a scrolling.) This property lets you persist the cache in memory after its initial usage. Persisting the cache consumes more memory but may prevent frequent garbage collection if the cache is created over and over again. By default the persistence is set to scrolling. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:alwaysDrawnWithCache` | boolean |  | Defines whether the ViewGroup should always draw its children using their drawing cache or not. The default value is true. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:addStatesFromChildren` | boolean |  | Sets whether this ViewGroup's drawable states also include its children's drawable states. This is used, for example, to make a group appear to be focused when its child EditText or button is focused. |
| `android:descendantFocusability` | enum | beforeDescendants / afterDescendants / blocksDescendants | Defines the relationship between the ViewGroup and its descendants when looking for a View to take focus. |
| `android:touchscreenBlocksFocus` | boolean |  | Set to true if this ViewGroup blocks focus in the presence of a touchscreen. |
| `android:splitMotionEvents` | boolean |  | Sets whether this ViewGroup should split MotionEvents to separate child views during touch event dispatch. If false (default prior to HONEYCOMB), touch events will be dispatched to the child view where the first pointer went down until the last pointer goes up. If true (default for HONEYCOMB and later), touch events may be dispatched to multiple children. MotionEvents for each pointer will be dispatched to the child view where the initial ACTION_DOWN event happened. See android.view.ViewGroup#setMotionEventSplittingEnabled(boolean) for more information. |
| `android:layoutMode` | enum | clipBounds / opticalBounds | Defines the layout mode of this ViewGroup. |
| `android:transitionGroup` | boolean |  | Sets whether or not this ViewGroup should be treated as a single entity when doing an Activity transition. Typically, the elements inside a ViewGroup are each transitioned from the scene individually. The default for a ViewGroup is false unless it has a background. See android.app.ActivityOptions#makeSceneTransitionAnimation(android.app.Activity, android.view.View, String) for more information. Corresponds to android.view.ViewGroup#setTransitionGroup(boolean). |
| `android:inAnimation` | reference |  | Identifier for the animation to use when a view is shown. |
| `android:outAnimation` | reference |  | Identifier for the animation to use when a view is hidden. |
| `android:animateFirstView` | boolean |  | Defines whether to animate the current View when the ViewAnimation is first displayed. |


### 1.44 TextSwitcher


文本切换器。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:animateLayoutChanges` | boolean |  | Defines whether changes in layout (caused by adding and removing items) should cause a LayoutTransition to run. When this flag is set to true, a default LayoutTransition object will be set on the ViewGroup container and default animations will run when these layout changes occur. |
| `android:clipChildren` | boolean |  | Defines whether a child is limited to draw inside of its bounds or not. This is useful with animations that scale the size of the children to more than 100% for instance. In such a case, this property should be set to false to allow the children to draw outside of their bounds. The default value of this property is true. |
| `android:clipToPadding` | boolean |  | Defines whether the ViewGroup will clip its children and resize (but not clip) any EdgeEffect to its padding, if padding is not zero. This property is set to true by default. |
| `android:layoutAnimation` | reference |  | Defines the layout animation to use the first time the ViewGroup is laid out. Layout animations can also be started manually after the first layout. |
| `android:animationCache` | boolean |  | Defines whether layout animations should create a drawing cache for their children. Enabling the animation cache consumes more memory and requires a longer initialization but provides better performance. The animation cache is enabled by default. |
| `android:persistentDrawingCache` | flag | none / animation / scrolling / all | Defines the persistence of the drawing cache. The drawing cache might be enabled by a ViewGroup for all its children in specific situations (for instance during a scrolling.) This property lets you persist the cache in memory after its initial usage. Persisting the cache consumes more memory but may prevent frequent garbage collection if the cache is created over and over again. By default the persistence is set to scrolling. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:alwaysDrawnWithCache` | boolean |  | Defines whether the ViewGroup should always draw its children using their drawing cache or not. The default value is true. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:addStatesFromChildren` | boolean |  | Sets whether this ViewGroup's drawable states also include its children's drawable states. This is used, for example, to make a group appear to be focused when its child EditText or button is focused. |
| `android:descendantFocusability` | enum | beforeDescendants / afterDescendants / blocksDescendants | Defines the relationship between the ViewGroup and its descendants when looking for a View to take focus. |
| `android:touchscreenBlocksFocus` | boolean |  | Set to true if this ViewGroup blocks focus in the presence of a touchscreen. |
| `android:splitMotionEvents` | boolean |  | Sets whether this ViewGroup should split MotionEvents to separate child views during touch event dispatch. If false (default prior to HONEYCOMB), touch events will be dispatched to the child view where the first pointer went down until the last pointer goes up. If true (default for HONEYCOMB and later), touch events may be dispatched to multiple children. MotionEvents for each pointer will be dispatched to the child view where the initial ACTION_DOWN event happened. See android.view.ViewGroup#setMotionEventSplittingEnabled(boolean) for more information. |
| `android:layoutMode` | enum | clipBounds / opticalBounds | Defines the layout mode of this ViewGroup. |
| `android:transitionGroup` | boolean |  | Sets whether or not this ViewGroup should be treated as a single entity when doing an Activity transition. Typically, the elements inside a ViewGroup are each transitioned from the scene individually. The default for a ViewGroup is false unless it has a background. See android.app.ActivityOptions#makeSceneTransitionAnimation(android.app.Activity, android.view.View, String) for more information. Corresponds to android.view.ViewGroup#setTransitionGroup(boolean). |
| `android:inAnimation` | reference |  | Identifier for the animation to use when a view is shown. |
| `android:outAnimation` | reference |  | Identifier for the animation to use when a view is hidden. |
| `android:animateFirstView` | boolean |  | Defines whether to animate the current View when the ViewAnimation is first displayed. |


### 1.45 ImageSwitcher


图片切换器。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:animateLayoutChanges` | boolean |  | Defines whether changes in layout (caused by adding and removing items) should cause a LayoutTransition to run. When this flag is set to true, a default LayoutTransition object will be set on the ViewGroup container and default animations will run when these layout changes occur. |
| `android:clipChildren` | boolean |  | Defines whether a child is limited to draw inside of its bounds or not. This is useful with animations that scale the size of the children to more than 100% for instance. In such a case, this property should be set to false to allow the children to draw outside of their bounds. The default value of this property is true. |
| `android:clipToPadding` | boolean |  | Defines whether the ViewGroup will clip its children and resize (but not clip) any EdgeEffect to its padding, if padding is not zero. This property is set to true by default. |
| `android:layoutAnimation` | reference |  | Defines the layout animation to use the first time the ViewGroup is laid out. Layout animations can also be started manually after the first layout. |
| `android:animationCache` | boolean |  | Defines whether layout animations should create a drawing cache for their children. Enabling the animation cache consumes more memory and requires a longer initialization but provides better performance. The animation cache is enabled by default. |
| `android:persistentDrawingCache` | flag | none / animation / scrolling / all | Defines the persistence of the drawing cache. The drawing cache might be enabled by a ViewGroup for all its children in specific situations (for instance during a scrolling.) This property lets you persist the cache in memory after its initial usage. Persisting the cache consumes more memory but may prevent frequent garbage collection if the cache is created over and over again. By default the persistence is set to scrolling. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:alwaysDrawnWithCache` | boolean |  | Defines whether the ViewGroup should always draw its children using their drawing cache or not. The default value is true. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:addStatesFromChildren` | boolean |  | Sets whether this ViewGroup's drawable states also include its children's drawable states. This is used, for example, to make a group appear to be focused when its child EditText or button is focused. |
| `android:descendantFocusability` | enum | beforeDescendants / afterDescendants / blocksDescendants | Defines the relationship between the ViewGroup and its descendants when looking for a View to take focus. |
| `android:touchscreenBlocksFocus` | boolean |  | Set to true if this ViewGroup blocks focus in the presence of a touchscreen. |
| `android:splitMotionEvents` | boolean |  | Sets whether this ViewGroup should split MotionEvents to separate child views during touch event dispatch. If false (default prior to HONEYCOMB), touch events will be dispatched to the child view where the first pointer went down until the last pointer goes up. If true (default for HONEYCOMB and later), touch events may be dispatched to multiple children. MotionEvents for each pointer will be dispatched to the child view where the initial ACTION_DOWN event happened. See android.view.ViewGroup#setMotionEventSplittingEnabled(boolean) for more information. |
| `android:layoutMode` | enum | clipBounds / opticalBounds | Defines the layout mode of this ViewGroup. |
| `android:transitionGroup` | boolean |  | Sets whether or not this ViewGroup should be treated as a single entity when doing an Activity transition. Typically, the elements inside a ViewGroup are each transitioned from the scene individually. The default for a ViewGroup is false unless it has a background. See android.app.ActivityOptions#makeSceneTransitionAnimation(android.app.Activity, android.view.View, String) for more information. Corresponds to android.view.ViewGroup#setTransitionGroup(boolean). |
| `android:inAnimation` | reference |  | Identifier for the animation to use when a view is shown. |
| `android:outAnimation` | reference |  | Identifier for the animation to use when a view is hidden. |
| `android:animateFirstView` | boolean |  | Defines whether to animate the current View when the ViewAnimation is first displayed. |


### 1.46 StackView


堆叠卡片视图。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:animateLayoutChanges` | boolean |  | Defines whether changes in layout (caused by adding and removing items) should cause a LayoutTransition to run. When this flag is set to true, a default LayoutTransition object will be set on the ViewGroup container and default animations will run when these layout changes occur. |
| `android:clipChildren` | boolean |  | Defines whether a child is limited to draw inside of its bounds or not. This is useful with animations that scale the size of the children to more than 100% for instance. In such a case, this property should be set to false to allow the children to draw outside of their bounds. The default value of this property is true. |
| `android:clipToPadding` | boolean |  | Defines whether the ViewGroup will clip its children and resize (but not clip) any EdgeEffect to its padding, if padding is not zero. This property is set to true by default. |
| `android:layoutAnimation` | reference |  | Defines the layout animation to use the first time the ViewGroup is laid out. Layout animations can also be started manually after the first layout. |
| `android:animationCache` | boolean |  | Defines whether layout animations should create a drawing cache for their children. Enabling the animation cache consumes more memory and requires a longer initialization but provides better performance. The animation cache is enabled by default. |
| `android:persistentDrawingCache` | flag | none / animation / scrolling / all | Defines the persistence of the drawing cache. The drawing cache might be enabled by a ViewGroup for all its children in specific situations (for instance during a scrolling.) This property lets you persist the cache in memory after its initial usage. Persisting the cache consumes more memory but may prevent frequent garbage collection if the cache is created over and over again. By default the persistence is set to scrolling. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:alwaysDrawnWithCache` | boolean |  | Defines whether the ViewGroup should always draw its children using their drawing cache or not. The default value is true. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:addStatesFromChildren` | boolean |  | Sets whether this ViewGroup's drawable states also include its children's drawable states. This is used, for example, to make a group appear to be focused when its child EditText or button is focused. |
| `android:descendantFocusability` | enum | beforeDescendants / afterDescendants / blocksDescendants | Defines the relationship between the ViewGroup and its descendants when looking for a View to take focus. |
| `android:touchscreenBlocksFocus` | boolean |  | Set to true if this ViewGroup blocks focus in the presence of a touchscreen. |
| `android:splitMotionEvents` | boolean |  | Sets whether this ViewGroup should split MotionEvents to separate child views during touch event dispatch. If false (default prior to HONEYCOMB), touch events will be dispatched to the child view where the first pointer went down until the last pointer goes up. If true (default for HONEYCOMB and later), touch events may be dispatched to multiple children. MotionEvents for each pointer will be dispatched to the child view where the initial ACTION_DOWN event happened. See android.view.ViewGroup#setMotionEventSplittingEnabled(boolean) for more information. |
| `android:layoutMode` | enum | clipBounds / opticalBounds | Defines the layout mode of this ViewGroup. |
| `android:transitionGroup` | boolean |  | Sets whether or not this ViewGroup should be treated as a single entity when doing an Activity transition. Typically, the elements inside a ViewGroup are each transitioned from the scene individually. The default for a ViewGroup is false unless it has a background. See android.app.ActivityOptions#makeSceneTransitionAnimation(android.app.Activity, android.view.View, String) for more information. Corresponds to android.view.ViewGroup#setTransitionGroup(boolean). |
| `android:inAnimation` | reference |  | Identifier for the animation to use when a view is shown. |
| `android:outAnimation` | reference |  | Identifier for the animation to use when a view is hidden. |
| `android:loopViews` | boolean |  | Defines whether the animator loops to the first view once it has reached the end of the list. |
| `android:animateFirstView` | boolean |  | Defines whether to animate the current View when the ViewAnimation is first displayed. |
| `android:resOutColor` | color |  | Color of the res-out outline. |
| `android:clickColor` | color |  | Color of the outline of click feedback. |


### 1.47 AdapterViewFlipper


适配器驱动的自动切换视图。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:animateLayoutChanges` | boolean |  | Defines whether changes in layout (caused by adding and removing items) should cause a LayoutTransition to run. When this flag is set to true, a default LayoutTransition object will be set on the ViewGroup container and default animations will run when these layout changes occur. |
| `android:clipChildren` | boolean |  | Defines whether a child is limited to draw inside of its bounds or not. This is useful with animations that scale the size of the children to more than 100% for instance. In such a case, this property should be set to false to allow the children to draw outside of their bounds. The default value of this property is true. |
| `android:clipToPadding` | boolean |  | Defines whether the ViewGroup will clip its children and resize (but not clip) any EdgeEffect to its padding, if padding is not zero. This property is set to true by default. |
| `android:layoutAnimation` | reference |  | Defines the layout animation to use the first time the ViewGroup is laid out. Layout animations can also be started manually after the first layout. |
| `android:animationCache` | boolean |  | Defines whether layout animations should create a drawing cache for their children. Enabling the animation cache consumes more memory and requires a longer initialization but provides better performance. The animation cache is enabled by default. |
| `android:persistentDrawingCache` | flag | none / animation / scrolling / all | Defines the persistence of the drawing cache. The drawing cache might be enabled by a ViewGroup for all its children in specific situations (for instance during a scrolling.) This property lets you persist the cache in memory after its initial usage. Persisting the cache consumes more memory but may prevent frequent garbage collection if the cache is created over and over again. By default the persistence is set to scrolling. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:alwaysDrawnWithCache` | boolean |  | Defines whether the ViewGroup should always draw its children using their drawing cache or not. The default value is true. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:addStatesFromChildren` | boolean |  | Sets whether this ViewGroup's drawable states also include its children's drawable states. This is used, for example, to make a group appear to be focused when its child EditText or button is focused. |
| `android:descendantFocusability` | enum | beforeDescendants / afterDescendants / blocksDescendants | Defines the relationship between the ViewGroup and its descendants when looking for a View to take focus. |
| `android:touchscreenBlocksFocus` | boolean |  | Set to true if this ViewGroup blocks focus in the presence of a touchscreen. |
| `android:splitMotionEvents` | boolean |  | Sets whether this ViewGroup should split MotionEvents to separate child views during touch event dispatch. If false (default prior to HONEYCOMB), touch events will be dispatched to the child view where the first pointer went down until the last pointer goes up. If true (default for HONEYCOMB and later), touch events may be dispatched to multiple children. MotionEvents for each pointer will be dispatched to the child view where the initial ACTION_DOWN event happened. See android.view.ViewGroup#setMotionEventSplittingEnabled(boolean) for more information. |
| `android:layoutMode` | enum | clipBounds / opticalBounds | Defines the layout mode of this ViewGroup. |
| `android:transitionGroup` | boolean |  | Sets whether or not this ViewGroup should be treated as a single entity when doing an Activity transition. Typically, the elements inside a ViewGroup are each transitioned from the scene individually. The default for a ViewGroup is false unless it has a background. See android.app.ActivityOptions#makeSceneTransitionAnimation(android.app.Activity, android.view.View, String) for more information. Corresponds to android.view.ViewGroup#setTransitionGroup(boolean). |
| `android:inAnimation` | reference |  | Identifier for the animation to use when a view is shown. |
| `android:outAnimation` | reference |  | Identifier for the animation to use when a view is hidden. |
| `android:loopViews` | boolean |  | Defines whether the animator loops to the first view once it has reached the end of the list. |
| `android:animateFirstView` | boolean |  | Defines whether to animate the current View when the ViewAnimation is first displayed. |
| `android:flipInterval` | integer |  |  |
| `android:autoStart` | boolean |  | When true, automatically start animating. |


### 1.48 CheckedTextView


带勾选状态的文本视图。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:bufferType` | enum | normal / spannable / editable | Determines the minimum type that getText() will return. The default is "normal". Note that EditText and LogTextBox always return Editable, even if you specify something less powerful here. |
| `android:text` | string |  | Text to display. |
| `android:hint` | string |  | Hint text to display when the text is empty. |
| `android:textColor` | reference\|color |  | Color of text (usually same as colorForeground). |
| `android:textColorHighlight` | reference\|color |  | Color of highlighted text. |
| `android:searchResultHighlightColor` | color |  | Color of search results highlight. This color is typically used when TextView/EditText shows search result in-app text search invoked with Ctrl+F. |
| `android:focusedSearchResultHighlightColor` | color |  | Color of focused search result highlight. This color is typically used when TextView/EditText shows search result in-app text search invoked with Ctrl+F. |
| `android:textColorHint` | reference\|color |  | Color of hint text (displayed when the field is empty). |
| `android:textAppearance` | reference |  | Default appearance of text: color, typeface, size, and style. |
| `android:textSize` | dimension |  | Size of text. Recommended dimension type for text is "sp" for scaled-pixels (example: 15sp). Supported values include the following: **px** Pixels **sp** Scaled pixels (scaled to relative pixel size on screen). See android.util.DisplayMetrics for more information. **pt** Points **dip** Device independent pixels. See android.util.DisplayMetrics for more information. |
| `android:textScaleX` | float |  | Sets the horizontal scaling factor for the text. |
| `android:typeface` | enum | normal / sans / serif / monospace | Default text typeface. |
| `android:textStyle` | flag | normal / bold / italic | Default text typeface style. |
| `android:textFontWeight` | integer |  | Weight for the font used in the TextView. |
| `android:fontFamily` | string |  | Default font family. |
| `android:textLocale` | string |  | Specifies the android.os.LocaleList for the text. May be a string value, which is a comma-separated language tag list, such as "ja-JP,zh-CN". When not specified or an empty string is given, it will fallback to the default one. android.os.LocaleList#forLanguageTags(String) |
| `android:textColorLink` | reference\|color |  | Color of link text (URLs). |
| `android:cursorVisible` | boolean |  | Makes the cursor visible (the default) or invisible. |
| `android:maxLines` | integer |  | Makes the TextView be at most this many lines tall. When used on an editable text, the `inputType` attribute's value must be combined with the `textMultiLine` flag for the maxLines attribute to apply. |
| `android:maxHeight` | dimension |  | An optional argument to supply a maximum height for this view. |
| `android:lines` | integer |  | Makes the TextView be exactly this many lines tall. |
| `android:height` | dimension |  | Makes the TextView be exactly this tall. You could get the same effect by specifying this number in the layout parameters. |
| `android:minLines` | integer |  | Makes the TextView be at least this many lines tall. When used on an editable text, the `inputType` attribute's value must be combined with the `textMultiLine` flag for the minLines attribute to apply. |
| `android:maxEms` | integer |  | Makes the TextView be at most this many ems wide. |
| `android:maxWidth` | dimension |  | An optional argument to supply a maximum width for this view. See {see android.widget.ImageView#setMaxWidth} for details. |
| `android:ems` | integer |  | Makes the TextView be exactly this many ems wide. |
| `android:width` | dimension |  | Makes the TextView be exactly this wide. You could get the same effect by specifying this number in the layout parameters. |
| `android:minEms` | integer |  | Makes the TextView be at least this many ems wide. |
| `android:gravity` | flag | top / bottom / left / right / center_vertical / fill_vertical / center_horizontal / fill_horizontal / center / fill / clip_vertical / clip_horizontal / start / end | Specifies how an object should position its content, on both the X and Y axes, within its own bounds. |
| `android:scrollHorizontally` | boolean |  | Whether the text is allowed to be wider than the view (and therefore can be scrolled horizontally). |
| `android:password` | boolean |  | Whether the characters of the field are displayed as password dots instead of themselves. [已废弃] Use inputType instead. |
| `android:singleLine` | boolean |  | Constrains the text to a single horizontally scrolling line instead of letting it wrap onto multiple lines, and advances focus instead of inserting a newline when you press the enter key. The default value is false (multi-line wrapped text mode) for non-editable text, but if you specify any value for inputType, the default is true (single-line input field mode). [已废弃] This attribute is deprecated. Use `maxLines` instead to change the layout of a static text, and use the `textMultiLine` flag in the inputType attribute instead for editable text views (if both singleLine and inputType are supplied, the inputType flags will override the value of singleLine). |
| `android:enabled` | boolean |  | Specifies whether the widget is enabled. The interpretation of the enabled state varies by subclass. For example, a non-enabled EditText prevents the user from editing the contained text, and a non-enabled Button prevents the user from tapping the button. The appearance of enabled and non-enabled widgets may differ, if the drawables referenced from evaluating state_enabled differ. |
| `android:selectAllOnFocus` | boolean |  | If the text is selectable, select it all when the view takes focus. |
| `android:includeFontPadding` | boolean |  | Leave enough room for ascenders and descenders instead of using the font ascent and descent strictly. (Normally true). |
| `android:maxLength` | integer |  | Set an input filter to constrain the text length to the specified number. |
| `android:shadowColor` | color |  | Place a blurred shadow of text underneath the text, drawn with the specified color. The text shadow produced does not interact with properties on View that are responsible for real time shadows, android.R.styleable#View_elevation elevation and android.R.styleable#View_translationZ translationZ. |
| `android:shadowDx` | float |  | Horizontal offset of the text shadow. |
| `android:shadowDy` | float |  | Vertical offset of the text shadow. |
| `android:shadowRadius` | float |  | Blur radius of the text shadow. |
| `android:autoLink` | flag | none / web / email / phone / map / all | Controls whether links such as urls and email addresses are automatically found and converted to clickable links. The default value is "none", disabling this feature. |
| `android:linksClickable` | boolean |  | If set to false, keeps the movement method from being set to the link movement method even if autoLink causes links to be found. |
| `android:numeric` | flag | integer / signed / decimal | If set, specifies that this TextView has a numeric input method. The default is false. [已废弃] Use inputType instead. |
| `android:digits` | string |  | If set, specifies that this TextView has a numeric input method and that these specific characters are the ones that it will accept. If this is set, numeric is implied to be true. The default is false. |
| `android:phoneNumber` | boolean |  | If set, specifies that this TextView has a phone number input method. The default is false. [已废弃] Use inputType instead. |
| `android:inputMethod` | string |  | If set, specifies that this TextView should use the specified input method (specified by fully-qualified class name). [已废弃] Use inputType instead. |
| `android:capitalize` | enum | none / sentences / words / characters | If set, specifies that this TextView has a textual input method and should automatically capitalize what the user types. The default is "none". [已废弃] Use inputType instead. |
| `android:autoText` | boolean |  | If set, specifies that this TextView has a textual input method and automatically corrects some common spelling errors. The default is "false". [已废弃] Use inputType instead. |
| `android:editable` | boolean |  | If set, specifies that this TextView has an input method. It will be a textual one unless it has otherwise been specified. For TextView, this is false by default. For EditText, it is true by default. [已废弃] Use inputType instead. |
| `android:freezesText` | boolean |  | If set, the text view will include its current complete text inside of its frozen icicle in addition to meta-data such as the current cursor position. By default this is disabled; it can be useful when the contents of a text view is not stored in a persistent place such as a content provider. For android.widget.EditText it is always enabled, regardless of the value of the attribute. |
| `android:ellipsize` | enum | none / start / middle / end / marquee | Where to ellipsize text. |
| `android:drawableTop` | reference\|color |  | The drawable to be drawn above the text. |
| `android:drawableBottom` | reference\|color |  | The drawable to be drawn below the text. |
| `android:drawableLeft` | reference\|color |  | The drawable to be drawn to the left of the text. |
| `android:drawableRight` | reference\|color |  | The drawable to be drawn to the right of the text. |
| `android:drawableStart` | reference\|color |  | The drawable to be drawn to the start of the text. |
| `android:drawableEnd` | reference\|color |  | The drawable to be drawn to the end of the text. |
| `android:drawablePadding` | dimension |  | The padding between the drawables and the text. |
| `android:drawableTint` | color |  | Tint to apply to the compound (left, top, etc.) drawables. |
| `android:drawableTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the compound (left, top, etc.) drawables tint. |
| `android:lineSpacingExtra` | dimension |  | Extra spacing between lines of text. The value will not be applied for the last line of text. |
| `android:lineSpacingMultiplier` | float |  | Extra spacing between lines of text, as a multiplier. The value will not be applied for the last line of text. |
| `android:lineHeight` | dimension |  | Explicit height between lines of text. If set, this will override the values set for lineSpacingExtra and lineSpacingMultiplier. |
| `android:firstBaselineToTopHeight` | dimension |  | Distance from the top of the TextView to the first text baseline. If set, this overrides the value set for paddingTop. |
| `android:lastBaselineToBottomHeight` | dimension |  | Distance from the bottom of the TextView to the last text baseline. If set, this overrides the value set for paddingBottom. |
| `android:marqueeRepeatLimit` | integer | marquee_forever | The number of times to repeat the marquee animation. Only applied if the TextView has marquee enabled. |
| `android:inputType` | flag | none / text / textCapCharacters / textCapWords / textCapSentences / textAutoCorrect / textAutoComplete / textMultiLine / textImeMultiLine / textNoSuggestions / textEnableTextConversionSuggestions / textUri / textEmailAddress / textEmailSubject / textShortMessage / textLongMessage / textPersonName / textPostalAddress / textPassword / textVisiblePassword / textWebEditText / textFilter / textPhonetic / textWebEmailAddress / textWebPassword / number / numberSigned / numberDecimal / numberPassword / phone / datetime / date / time | The type of data being placed in a text field, used to help an input method decide how to let the user enter text. The constants here correspond to those defined by android.text.InputType. Generally you can select a single value, though some can be combined together as indicated. Setting this attribute to anything besides none also implies that the text is editable. |
| `android:allowUndo` | boolean |  | Whether undo should be allowed for editable text. Defaults to true. |
| `android:imeOptions` | flag | normal / actionUnspecified / actionNone / actionGo / actionSearch / actionSend / actionNext / actionDone / actionPrevious / flagNoPersonalizedLearning / flagNoFullscreen / flagNavigatePrevious / flagNavigateNext / flagNoExtractUi / flagNoAccessoryAction / flagNoEnterAction / flagForceAscii | Additional features you can enable in an IME associated with an editor to improve the integration with your application. The constants here correspond to those defined by android.view.inputmethod.EditorInfo#imeOptions. |
| `android:privateImeOptions` | string |  | An addition content type description to supply to the input method attached to the text view, which is private to the implementation of the input method. This simply fills in the android.view.inputmethod.EditorInfo#privateImeOptions EditorInfo.privateImeOptions field when the input method is connected. |
| `android:imeActionLabel` | string |  | Supply a value for android.view.inputmethod.EditorInfo#actionLabel EditorInfo.actionLabel used when an input method is connected to the text view. |
| `android:imeActionId` | integer |  | Supply a value for android.view.inputmethod.EditorInfo#actionId EditorInfo.actionId used when an input method is connected to the text view. |
| `android:editorExtras` | reference |  | Reference to an android.R.styleable#InputExtras <input-extras> XML resource containing additional data to supply to an input method, which is private to the implementation of the input method. This simply fills in the android.view.inputmethod.EditorInfo#extras EditorInfo.extras field when the input method is connected. |
| `android:textSelectHandleLeft` | reference |  | Reference to a drawable that will be used to display a text selection anchor on the left side of a selection region. |
| `android:textSelectHandleRight` | reference |  | Reference to a drawable that will be used to display a text selection anchor on the right side of a selection region. |
| `android:textSelectHandle` | reference |  | Reference to a drawable that will be used to display a text selection anchor for positioning the cursor within text. |
| `android:textEditPasteWindowLayout` | reference |  | The layout of the view that is displayed on top of the cursor to paste inside a TextEdit field. |
| `android:textEditNoPasteWindowLayout` | reference |  | Variation of textEditPasteWindowLayout displayed when the clipboard is empty. |
| `android:textEditSidePasteWindowLayout` | reference |  | Used instead of textEditPasteWindowLayout when the window is moved on the side of the insertion cursor because it would be clipped if it were positioned on top. |
| `android:textEditSideNoPasteWindowLayout` | reference |  | Variation of textEditSidePasteWindowLayout displayed when the clipboard is empty. |
| `android:textEditSuggestionItemLayout` | reference |  | Layout of the TextView item that will populate the suggestion popup window. |
| `android:textEditSuggestionContainerLayout` | reference |  | Layout of the container of the suggestion popup window. |
| `android:textEditSuggestionHighlightStyle` | reference |  | Text appearance of the focused words to be replaced by suggested word. |
| `android:textCursorDrawable` | reference |  | Reference to a drawable that will be drawn under the insertion cursor. |
| `android:textIsSelectable` | boolean |  | Indicates that the content of a non-editable TextView can be selected. Default value is false. EditText content is always selectable. |
| `android:textAllCaps` | boolean |  | Present the text in ALL CAPS. This may use a small-caps form when available. |
| `android:elegantTextHeight` | boolean |  | Elegant text height, especially for less compacted complex script text. |
| `android:fallbackLineSpacing` | boolean |  | Whether to respect the ascent and descent of the fallback fonts that are used in displaying the text. When true, fallback fonts that end up getting used can increase the ascent and descent of the lines that they are used on. |
| `android:letterSpacing` | float |  | Text letter-spacing. |
| `android:fontFeatureSettings` | string |  | Font feature settings. |
| `android:fontVariationSettings` | string |  | Font variation settings. |
| `android:breakStrategy` | enum | simple / high_quality / balanced | Break strategy (control over paragraph layout). |
| `android:hyphenationFrequency` | enum | none / normal / full / normalFast / fullFast | Frequency of automatic hyphenation. |
| `android:lineBreakStyle` | enum | none / loose / normal / strict | Specifies the strictness of line-breaking rules applied within an element. |
| `android:lineBreakWordStyle` | enum | none / phrase | Specifies the phrase-based breaking opportunities. |
| `android:autoSizeTextType` | enum | none / uniform | Specify the type of auto-size. Note that this feature is not supported by EditText, works only for TextView. |
| `android:autoSizeStepGranularity` | dimension |  | Specify the auto-size step size if `autoSizeTextType` is set to `uniform`. The default is 1px. Overwrites `autoSizePresetSizes` if set. |
| `android:autoSizePresetSizes` |  |  | Resource array of dimensions to be used in conjunction with `autoSizeTextType` set to `uniform`. Overrides `autoSizeStepGranularity` if set. |
| `android:autoSizeMinTextSize` | dimension |  | The minimum text size constraint to be used when auto-sizing text. |
| `android:autoSizeMaxTextSize` | dimension |  | The maximum text size constraint to be used when auto-sizing text. |
| `android:justificationMode` | enum | none / inter_word / inter_character | Mode for justification. |
| `android:useBoundsForWidth` | boolean |  | Whether to use width of bounding box as a source of automatic line breaking and drawing. If this value is false, the TextView determines the View width, drawing offset and automatic line breaking based on total advances as text widths. By setting true, use glyph bound's as a source of text width. @FlaggedApi("com.android.text.flags.use_bounds_for_width") |
| `android:shiftDrawingOffsetForStartOverhang` | boolean |  | Whether to shift the drawing offset for prevent clipping start drawing offset. This value is ignored when the useBoundsForWidth attribute is false. If this value is false, the TextView draws text from the zero X coordinate. This is useful for aligning multiple TextViews vertically. If this value is true, the TextView shift the drawing offset not to clip the stroke in the region where the X coordinate is negative. @FlaggedApi("com.android.text.flags.use_bounds_for_width") |
| `android:useLocalePreferredLineHeightForMinimum` | boolean |  | Whether to use the locale preferred line height for the minimum line height. This flag is useful for preventing jitter of entering letters into empty EditText. The line height of the text is determined by the font files used for drawing text in a line. However, in case of the empty text case, the line height cannot be determined and the default line height: usually it is came from a font of Latin script. By making this attribute to true, the TextView/EditText uses a line height that is likely used for the locale associated with the widget. For example, if the system locale is Japanese, the height of the EditText will be adjusted to meet the height of the Japanese font even if the text is empty. The default value for EditText is true if targetSdkVersion is android.os.Build.VERSION_CODE#VANILLA_ICE_CREAM or later, otherwise false. For other TextViews, the default value is false. @FlaggedApi("com.android.text.flags.fix_line_height_for_locale") |
| `android:checked` | boolean |  | Indicates the initial checked state of this button. |
| `android:checkMark` | reference |  | Drawable used for the check mark graphic. |
| `android:checkMarkTint` | color |  | Tint to apply to the check mark. |
| `android:checkMarkTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the check mark tint. |
| `android:checkMarkGravity` | flag | left / right / start / end | Gravity for aligning a CheckedTextView's checkmark to one side or the other. |


### 1.49 QuickContactBadge


联系人快捷徽章。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:src` | reference\|color |  | Sets a drawable as the content of this ImageView. |
| `android:scaleType` | enum | matrix / fitXY / fitStart / fitCenter / fitEnd / center / centerCrop / centerInside | Controls how the image should be resized or moved to match the size of this ImageView. See android.widget.ImageView.ScaleType |
| `android:adjustViewBounds` | boolean |  | Set this to true if you want the ImageView to adjust its bounds to preserve the aspect ratio of its drawable. |
| `android:maxWidth` | dimension |  | An optional argument to supply a maximum width for this view. See {see android.widget.ImageView#setMaxWidth} for details. |
| `android:maxHeight` | dimension |  | An optional argument to supply a maximum height for this view. |
| `android:tint` | color |  | The tinting color for the image. By default, the tint will blend using SRC_ATOP mode. Please note that for compatibility reasons, this is NOT consistent with the default SRC_IN tint mode used by android.widget.ImageView#setImageTintList and by similar tint attributes on other views. |
| `android:baselineAlignBottom` | boolean |  | If true, the image view will be baseline aligned with based on its bottom edge. |
| `android:cropToPadding` | boolean |  | If true, the image will be cropped to fit within its padding. |
| `android:baseline` | dimension |  | The offset of the baseline within this view. See {see android.view.View#getBaseline} for details |
| `android:drawableAlpha` | integer |  | @hide The alpha value (0-255) set on the ImageView's drawable. Equivalent to calling ImageView.setAlpha(int), not the same as View.setAlpha(float). |
| `android:tintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the image tint. |
| `android:quickContactWindowSize` | enum | modeSmall / modeMedium / modeLarge |  |


### 1.50 TwoLineListItem


两行列表项（继承 RelativeLayout）。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:animateLayoutChanges` | boolean |  | Defines whether changes in layout (caused by adding and removing items) should cause a LayoutTransition to run. When this flag is set to true, a default LayoutTransition object will be set on the ViewGroup container and default animations will run when these layout changes occur. |
| `android:clipChildren` | boolean |  | Defines whether a child is limited to draw inside of its bounds or not. This is useful with animations that scale the size of the children to more than 100% for instance. In such a case, this property should be set to false to allow the children to draw outside of their bounds. The default value of this property is true. |
| `android:clipToPadding` | boolean |  | Defines whether the ViewGroup will clip its children and resize (but not clip) any EdgeEffect to its padding, if padding is not zero. This property is set to true by default. |
| `android:layoutAnimation` | reference |  | Defines the layout animation to use the first time the ViewGroup is laid out. Layout animations can also be started manually after the first layout. |
| `android:animationCache` | boolean |  | Defines whether layout animations should create a drawing cache for their children. Enabling the animation cache consumes more memory and requires a longer initialization but provides better performance. The animation cache is enabled by default. |
| `android:persistentDrawingCache` | flag | none / animation / scrolling / all | Defines the persistence of the drawing cache. The drawing cache might be enabled by a ViewGroup for all its children in specific situations (for instance during a scrolling.) This property lets you persist the cache in memory after its initial usage. Persisting the cache consumes more memory but may prevent frequent garbage collection if the cache is created over and over again. By default the persistence is set to scrolling. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:alwaysDrawnWithCache` | boolean |  | Defines whether the ViewGroup should always draw its children using their drawing cache or not. The default value is true. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:addStatesFromChildren` | boolean |  | Sets whether this ViewGroup's drawable states also include its children's drawable states. This is used, for example, to make a group appear to be focused when its child EditText or button is focused. |
| `android:descendantFocusability` | enum | beforeDescendants / afterDescendants / blocksDescendants | Defines the relationship between the ViewGroup and its descendants when looking for a View to take focus. |
| `android:touchscreenBlocksFocus` | boolean |  | Set to true if this ViewGroup blocks focus in the presence of a touchscreen. |
| `android:splitMotionEvents` | boolean |  | Sets whether this ViewGroup should split MotionEvents to separate child views during touch event dispatch. If false (default prior to HONEYCOMB), touch events will be dispatched to the child view where the first pointer went down until the last pointer goes up. If true (default for HONEYCOMB and later), touch events may be dispatched to multiple children. MotionEvents for each pointer will be dispatched to the child view where the initial ACTION_DOWN event happened. See android.view.ViewGroup#setMotionEventSplittingEnabled(boolean) for more information. |
| `android:layoutMode` | enum | clipBounds / opticalBounds | Defines the layout mode of this ViewGroup. |
| `android:transitionGroup` | boolean |  | Sets whether or not this ViewGroup should be treated as a single entity when doing an Activity transition. Typically, the elements inside a ViewGroup are each transitioned from the scene individually. The default for a ViewGroup is false unless it has a background. See android.app.ActivityOptions#makeSceneTransitionAnimation(android.app.Activity, android.view.View, String) for more information. Corresponds to android.view.ViewGroup#setTransitionGroup(boolean). |
| `android:gravity` | flag | top / bottom / left / right / center_vertical / fill_vertical / center_horizontal / fill_horizontal / center / fill / clip_vertical / clip_horizontal / start / end | Specifies how an object should position its content, on both the X and Y axes, within its own bounds. |
| `android:ignoreGravity` | reference |  | Indicates what view should not be affected by gravity. |
| `android:mode` | enum | oneLine / collapsing / twoLine |  |


### 1.51 SlidingDrawer


抽屉控件（已废弃）。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:animateLayoutChanges` | boolean |  | Defines whether changes in layout (caused by adding and removing items) should cause a LayoutTransition to run. When this flag is set to true, a default LayoutTransition object will be set on the ViewGroup container and default animations will run when these layout changes occur. |
| `android:clipChildren` | boolean |  | Defines whether a child is limited to draw inside of its bounds or not. This is useful with animations that scale the size of the children to more than 100% for instance. In such a case, this property should be set to false to allow the children to draw outside of their bounds. The default value of this property is true. |
| `android:clipToPadding` | boolean |  | Defines whether the ViewGroup will clip its children and resize (but not clip) any EdgeEffect to its padding, if padding is not zero. This property is set to true by default. |
| `android:layoutAnimation` | reference |  | Defines the layout animation to use the first time the ViewGroup is laid out. Layout animations can also be started manually after the first layout. |
| `android:animationCache` | boolean |  | Defines whether layout animations should create a drawing cache for their children. Enabling the animation cache consumes more memory and requires a longer initialization but provides better performance. The animation cache is enabled by default. |
| `android:persistentDrawingCache` | flag | none / animation / scrolling / all | Defines the persistence of the drawing cache. The drawing cache might be enabled by a ViewGroup for all its children in specific situations (for instance during a scrolling.) This property lets you persist the cache in memory after its initial usage. Persisting the cache consumes more memory but may prevent frequent garbage collection if the cache is created over and over again. By default the persistence is set to scrolling. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:alwaysDrawnWithCache` | boolean |  | Defines whether the ViewGroup should always draw its children using their drawing cache or not. The default value is true. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:addStatesFromChildren` | boolean |  | Sets whether this ViewGroup's drawable states also include its children's drawable states. This is used, for example, to make a group appear to be focused when its child EditText or button is focused. |
| `android:descendantFocusability` | enum | beforeDescendants / afterDescendants / blocksDescendants | Defines the relationship between the ViewGroup and its descendants when looking for a View to take focus. |
| `android:touchscreenBlocksFocus` | boolean |  | Set to true if this ViewGroup blocks focus in the presence of a touchscreen. |
| `android:splitMotionEvents` | boolean |  | Sets whether this ViewGroup should split MotionEvents to separate child views during touch event dispatch. If false (default prior to HONEYCOMB), touch events will be dispatched to the child view where the first pointer went down until the last pointer goes up. If true (default for HONEYCOMB and later), touch events may be dispatched to multiple children. MotionEvents for each pointer will be dispatched to the child view where the initial ACTION_DOWN event happened. See android.view.ViewGroup#setMotionEventSplittingEnabled(boolean) for more information. |
| `android:layoutMode` | enum | clipBounds / opticalBounds | Defines the layout mode of this ViewGroup. |
| `android:transitionGroup` | boolean |  | Sets whether or not this ViewGroup should be treated as a single entity when doing an Activity transition. Typically, the elements inside a ViewGroup are each transitioned from the scene individually. The default for a ViewGroup is false unless it has a background. See android.app.ActivityOptions#makeSceneTransitionAnimation(android.app.Activity, android.view.View, String) for more information. Corresponds to android.view.ViewGroup#setTransitionGroup(boolean). |
| `android:handle` | reference |  | Identifier for the child that represents the drawer's handle. |
| `android:content` | reference |  | Identifier for the child that represents the drawer's content. |
| `android:orientation` | enum | horizontal / vertical | Standard orientation constant. |
| `android:bottomOffset` | dimension |  | Extra offset for the handle at the bottom of the SlidingDrawer. |
| `android:topOffset` | dimension |  | Extra offset for the handle at the top of the SlidingDrawer. |
| `android:allowSingleTap` | boolean |  | Indicates whether the drawer can be opened/closed by a single tap on the handle. (If false, the user must drag or fling, or click using the trackball, to open/close the drawer.) Default is true. |
| `android:animateOnClick` | boolean |  | Indicates whether the drawer should be opened/closed with an animation when the user clicks the handle. Default is true. |


### 1.52 GestureOverlayView


手势绘制覆盖层。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:animateLayoutChanges` | boolean |  | Defines whether changes in layout (caused by adding and removing items) should cause a LayoutTransition to run. When this flag is set to true, a default LayoutTransition object will be set on the ViewGroup container and default animations will run when these layout changes occur. |
| `android:clipChildren` | boolean |  | Defines whether a child is limited to draw inside of its bounds or not. This is useful with animations that scale the size of the children to more than 100% for instance. In such a case, this property should be set to false to allow the children to draw outside of their bounds. The default value of this property is true. |
| `android:clipToPadding` | boolean |  | Defines whether the ViewGroup will clip its children and resize (but not clip) any EdgeEffect to its padding, if padding is not zero. This property is set to true by default. |
| `android:layoutAnimation` | reference |  | Defines the layout animation to use the first time the ViewGroup is laid out. Layout animations can also be started manually after the first layout. |
| `android:animationCache` | boolean |  | Defines whether layout animations should create a drawing cache for their children. Enabling the animation cache consumes more memory and requires a longer initialization but provides better performance. The animation cache is enabled by default. |
| `android:persistentDrawingCache` | flag | none / animation / scrolling / all | Defines the persistence of the drawing cache. The drawing cache might be enabled by a ViewGroup for all its children in specific situations (for instance during a scrolling.) This property lets you persist the cache in memory after its initial usage. Persisting the cache consumes more memory but may prevent frequent garbage collection if the cache is created over and over again. By default the persistence is set to scrolling. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:alwaysDrawnWithCache` | boolean |  | Defines whether the ViewGroup should always draw its children using their drawing cache or not. The default value is true. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:addStatesFromChildren` | boolean |  | Sets whether this ViewGroup's drawable states also include its children's drawable states. This is used, for example, to make a group appear to be focused when its child EditText or button is focused. |
| `android:descendantFocusability` | enum | beforeDescendants / afterDescendants / blocksDescendants | Defines the relationship between the ViewGroup and its descendants when looking for a View to take focus. |
| `android:touchscreenBlocksFocus` | boolean |  | Set to true if this ViewGroup blocks focus in the presence of a touchscreen. |
| `android:splitMotionEvents` | boolean |  | Sets whether this ViewGroup should split MotionEvents to separate child views during touch event dispatch. If false (default prior to HONEYCOMB), touch events will be dispatched to the child view where the first pointer went down until the last pointer goes up. If true (default for HONEYCOMB and later), touch events may be dispatched to multiple children. MotionEvents for each pointer will be dispatched to the child view where the initial ACTION_DOWN event happened. See android.view.ViewGroup#setMotionEventSplittingEnabled(boolean) for more information. |
| `android:layoutMode` | enum | clipBounds / opticalBounds | Defines the layout mode of this ViewGroup. |
| `android:transitionGroup` | boolean |  | Sets whether or not this ViewGroup should be treated as a single entity when doing an Activity transition. Typically, the elements inside a ViewGroup are each transitioned from the scene individually. The default for a ViewGroup is false unless it has a background. See android.app.ActivityOptions#makeSceneTransitionAnimation(android.app.Activity, android.view.View, String) for more information. Corresponds to android.view.ViewGroup#setTransitionGroup(boolean). |
| `android:gestureStrokeWidth` | float |  | Width of the stroke used to draw the gesture. |
| `android:gestureColor` | color |  | Color used to draw a gesture. |
| `android:uncertainGestureColor` | color |  | Color used to draw the user's strokes until we are sure it's a gesture. |
| `android:fadeOffset` | integer |  | Time, in milliseconds, to wait before the gesture fades out after the user is done drawing it. |
| `android:fadeDuration` | integer |  | Duration, in milliseconds, of the fade out effect after the user is done drawing a gesture. |
| `android:gestureStrokeType` | enum | single / multiple | Defines the type of strokes that define a gesture. |
| `android:gestureStrokeLengthThreshold` | float |  | Minimum length of a stroke before it is recognized as a gesture. |
| `android:gestureStrokeSquarenessThreshold` | float |  | Squareness threshold of a stroke before it is recognized as a gesture. |
| `android:gestureStrokeAngleThreshold` | float |  | Minimum curve angle a stroke must contain before it is recognized as a gesture. |
| `android:eventsInterceptionEnabled` | boolean |  | Defines whether the overlay should intercept the motion events when a gesture is recognized. |
| `android:fadeEnabled` | boolean |  | Defines whether the gesture will automatically fade out after being recognized. |
| `android:orientation` | enum | horizontal / vertical | Standard orientation constant. |


### 1.53 RadioGroup


单选按钮组（继承 LinearLayout）。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:animateLayoutChanges` | boolean |  | Defines whether changes in layout (caused by adding and removing items) should cause a LayoutTransition to run. When this flag is set to true, a default LayoutTransition object will be set on the ViewGroup container and default animations will run when these layout changes occur. |
| `android:clipChildren` | boolean |  | Defines whether a child is limited to draw inside of its bounds or not. This is useful with animations that scale the size of the children to more than 100% for instance. In such a case, this property should be set to false to allow the children to draw outside of their bounds. The default value of this property is true. |
| `android:clipToPadding` | boolean |  | Defines whether the ViewGroup will clip its children and resize (but not clip) any EdgeEffect to its padding, if padding is not zero. This property is set to true by default. |
| `android:layoutAnimation` | reference |  | Defines the layout animation to use the first time the ViewGroup is laid out. Layout animations can also be started manually after the first layout. |
| `android:animationCache` | boolean |  | Defines whether layout animations should create a drawing cache for their children. Enabling the animation cache consumes more memory and requires a longer initialization but provides better performance. The animation cache is enabled by default. |
| `android:persistentDrawingCache` | flag | none / animation / scrolling / all | Defines the persistence of the drawing cache. The drawing cache might be enabled by a ViewGroup for all its children in specific situations (for instance during a scrolling.) This property lets you persist the cache in memory after its initial usage. Persisting the cache consumes more memory but may prevent frequent garbage collection if the cache is created over and over again. By default the persistence is set to scrolling. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:alwaysDrawnWithCache` | boolean |  | Defines whether the ViewGroup should always draw its children using their drawing cache or not. The default value is true. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:addStatesFromChildren` | boolean |  | Sets whether this ViewGroup's drawable states also include its children's drawable states. This is used, for example, to make a group appear to be focused when its child EditText or button is focused. |
| `android:descendantFocusability` | enum | beforeDescendants / afterDescendants / blocksDescendants | Defines the relationship between the ViewGroup and its descendants when looking for a View to take focus. |
| `android:touchscreenBlocksFocus` | boolean |  | Set to true if this ViewGroup blocks focus in the presence of a touchscreen. |
| `android:splitMotionEvents` | boolean |  | Sets whether this ViewGroup should split MotionEvents to separate child views during touch event dispatch. If false (default prior to HONEYCOMB), touch events will be dispatched to the child view where the first pointer went down until the last pointer goes up. If true (default for HONEYCOMB and later), touch events may be dispatched to multiple children. MotionEvents for each pointer will be dispatched to the child view where the initial ACTION_DOWN event happened. See android.view.ViewGroup#setMotionEventSplittingEnabled(boolean) for more information. |
| `android:layoutMode` | enum | clipBounds / opticalBounds | Defines the layout mode of this ViewGroup. |
| `android:transitionGroup` | boolean |  | Sets whether or not this ViewGroup should be treated as a single entity when doing an Activity transition. Typically, the elements inside a ViewGroup are each transitioned from the scene individually. The default for a ViewGroup is false unless it has a background. See android.app.ActivityOptions#makeSceneTransitionAnimation(android.app.Activity, android.view.View, String) for more information. Corresponds to android.view.ViewGroup#setTransitionGroup(boolean). |
| `android:orientation` | enum | horizontal / vertical | Standard orientation constant. |
| `android:gravity` | flag | top / bottom / left / right / center_vertical / fill_vertical / center_horizontal / fill_horizontal / center / fill / clip_vertical / clip_horizontal / start / end | Specifies how an object should position its content, on both the X and Y axes, within its own bounds. |
| `android:baselineAligned` | boolean |  | When set to false, prevents the layout from aligning its children's baselines. This attribute is particularly useful when the children use different values for gravity. The default value is true. |
| `android:baselineAlignedChildIndex` | integer |  | When a linear layout is part of another layout that is baseline aligned, it can specify which of its children to baseline align to (that is, which child TextView). |
| `android:weightSum` | float |  | Defines the maximum weight sum. If unspecified, the sum is computed by adding the layout_weight of all of the children. This can be used for instance to give a single child 50% of the total available space by giving it a layout_weight of 0.5 and setting the weightSum to 1.0. |
| `android:measureWithLargestChild` | boolean |  | When set to true, all children with a weight will be considered having the minimum size of the largest child. If false, all children are measured normally. |
| `android:divider` | reference\|color |  | Drawable to use as a vertical divider between buttons. |
| `android:showDividers` | flag | none / beginning / middle / end | Setting for which dividers to show. |
| `android:dividerPadding` | dimension |  | Size of padding on either end of a divider. |
| `android:checkedButton` | integer |  | The id of the child radio button that should be checked by default within this radio group. |


---


## 2. 布局参数（LayoutParams）详解


> 以下属性以 `layout_` 开头，写在**子视图**上，由**父容器**解析。用错父容器会导致属性被忽略。


### ViewGroup_Layout


通用布局参数：任何父容器都支持的宽高设置。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:layout_width` | dimension | fill_parent / match_parent / wrap_content | Specifies the basic width of the view. This is a required attribute for any view inside of a containing layout manager. Its value may be a dimension (such as "12dip") for a constant width or one of the special constants. |
| `android:layout_height` | dimension | fill_parent / match_parent / wrap_content | Specifies the basic height of the view. This is a required attribute for any view inside of a containing layout manager. Its value may be a dimension (such as "12dip") for a constant height or one of the special constants. |


### ViewGroup_MarginLayout


通用外边距参数：大多数 ViewGroup（LinearLayout、RelativeLayout、FrameLayout…）都支持。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:layout_width` | dimension | fill_parent / match_parent / wrap_content | Specifies the basic width of the view. This is a required attribute for any view inside of a containing layout manager. Its value may be a dimension (such as "12dip") for a constant width or one of the special constants. |
| `android:layout_height` | dimension | fill_parent / match_parent / wrap_content | Specifies the basic height of the view. This is a required attribute for any view inside of a containing layout manager. Its value may be a dimension (such as "12dip") for a constant height or one of the special constants. |
| `android:layout_margin` | dimension |  | Specifies extra space on the left, top, right and bottom sides of this view. If both layout_margin and any of layout_marginLeft, layout_marginRight, layout_marginStart, layout_marginEnd, layout_marginTop, and layout_marginBottom are also specified, the layout_margin value will take precedence over the edge-specific values. This space is outside this view's bounds. Margin values should be positive. |
| `android:layout_marginLeft` | dimension |  | Specifies extra space on the left side of this view. This space is outside this view's bounds. Margin values should be positive. |
| `android:layout_marginTop` | dimension |  | Specifies extra space on the top side of this view. This space is outside this view's bounds. Margin values should be positive. |
| `android:layout_marginRight` | dimension |  | Specifies extra space on the right side of this view. This space is outside this view's bounds. Margin values should be positive. |
| `android:layout_marginBottom` | dimension |  | Specifies extra space on the bottom side of this view. This space is outside this view's bounds. Margin values should be positive. |
| `android:layout_marginStart` | dimension |  | Specifies extra space on the start side of this view. This space is outside this view's bounds. Margin values should be positive. |
| `android:layout_marginEnd` | dimension |  | Specifies extra space on the end side of this view. This space is outside this view's bounds. Margin values should be positive. |
| `android:layout_marginHorizontal` | dimension |  | Specifies extra space on the left and right sides of this view. Specifying layout_marginHorizontal is equivalent to specifying layout_marginLeft and layout_marginRight. If both layout_marginHorizontal and either/both of layout_marginLeft and layout_marginRight are also specified, the layout_marginHorizontal value will take precedence over the edge-specific values. Also, layout_margin will always take precedence over any of these values, including layout_marginHorizontal. This space is outside this view's bounds. Margin values should be positive. |
| `android:layout_marginVertical` | dimension |  | Specifies extra space on the top and bottom sides of this view. Specifying layout_marginVertical is equivalent to specifying layout_marginTop and layout_marginBottom with that same value. If both layout_marginVertical and either/both of layout_marginTop and layout_marginBottom are also specified, the layout_marginVertical value will take precedence over the edge-specific values. Also, layout_margin will always take precedence over any of these values, including layout_marginVertical. This space is outside this view's bounds. Margin values should be positive. |


### LinearLayout_Layout


LinearLayout 子项专属：权重与对齐。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:layout_width` | dimension | fill_parent / match_parent / wrap_content | Specifies the basic width of the view. This is a required attribute for any view inside of a containing layout manager. Its value may be a dimension (such as "12dip") for a constant width or one of the special constants. |
| `android:layout_height` | dimension | fill_parent / match_parent / wrap_content | Specifies the basic height of the view. This is a required attribute for any view inside of a containing layout manager. Its value may be a dimension (such as "12dip") for a constant height or one of the special constants. |
| `android:layout_weight` | float |  | Indicates how much of the extra space in the LinearLayout is allocated to the view associated with these LayoutParams. Specify 0 if the view should not be stretched. Otherwise the extra pixels will be pro-rated among all views whose weight is greater than 0. |
| `android:layout_gravity` | flag | top / bottom / left / right / center_vertical / fill_vertical / center_horizontal / fill_horizontal / center / fill / clip_vertical / clip_horizontal / start / end | Standard gravity constant that a child supplies to its parent. Defines how the child view should be positioned, on both the X and Y axes, within its enclosing layout. |


### RelativeLayout_Layout


RelativeLayout 子项专属：相对定位规则。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:layout_toLeftOf` | reference |  | Positions the right edge of this view to the left of the given anchor view ID. Accommodates right margin of this view and left margin of anchor view. |
| `android:layout_toRightOf` | reference |  | Positions the left edge of this view to the right of the given anchor view ID. Accommodates left margin of this view and right margin of anchor view. |
| `android:layout_above` | reference |  | Positions the bottom edge of this view above the given anchor view ID. Accommodates bottom margin of this view and top margin of anchor view. |
| `android:layout_below` | reference |  | Positions the top edge of this view below the given anchor view ID. Accommodates top margin of this view and bottom margin of anchor view. |
| `android:layout_alignBaseline` | reference |  | Positions the baseline of this view on the baseline of the given anchor view ID. |
| `android:layout_alignLeft` | reference |  | Makes the left edge of this view match the left edge of the given anchor view ID. Accommodates left margin. |
| `android:layout_alignTop` | reference |  | Makes the top edge of this view match the top edge of the given anchor view ID. Accommodates top margin. |
| `android:layout_alignRight` | reference |  | Makes the right edge of this view match the right edge of the given anchor view ID. Accommodates right margin. |
| `android:layout_alignBottom` | reference |  | Makes the bottom edge of this view match the bottom edge of the given anchor view ID. Accommodates bottom margin. |
| `android:layout_alignParentLeft` | boolean |  | If true, makes the left edge of this view match the left edge of the parent. Accommodates left margin. |
| `android:layout_alignParentTop` | boolean |  | If true, makes the top edge of this view match the top edge of the parent. Accommodates top margin. |
| `android:layout_alignParentRight` | boolean |  | If true, makes the right edge of this view match the right edge of the parent. Accommodates right margin. |
| `android:layout_alignParentBottom` | boolean |  | If true, makes the bottom edge of this view match the bottom edge of the parent. Accommodates bottom margin. |
| `android:layout_centerInParent` | boolean |  | If true, centers this child horizontally and vertically within its parent. |
| `android:layout_centerHorizontal` | boolean |  | If true, centers this child horizontally within its parent. |
| `android:layout_centerVertical` | boolean |  | If true, centers this child vertically within its parent. |
| `android:layout_alignWithParentIfMissing` | boolean |  | If set to true, the parent will be used as the anchor when the anchor cannot be be found for layout_toLeftOf, layout_toRightOf, etc. |
| `android:layout_toStartOf` | reference |  | Positions the end edge of this view to the start of the given anchor view ID. Accommodates end margin of this view and start margin of anchor view. |
| `android:layout_toEndOf` | reference |  | Positions the start edge of this view to the end of the given anchor view ID. Accommodates start margin of this view and end margin of anchor view. |
| `android:layout_alignStart` | reference |  | Makes the start edge of this view match the start edge of the given anchor view ID. Accommodates start margin. |
| `android:layout_alignEnd` | reference |  | Makes the end edge of this view match the end edge of the given anchor view ID. Accommodates end margin. |
| `android:layout_alignParentStart` | boolean |  | If true, makes the start edge of this view match the start edge of the parent. Accommodates start margin. |
| `android:layout_alignParentEnd` | boolean |  | If true, makes the end edge of this view match the end edge of the parent. Accommodates end margin. |


### FrameLayout_Layout


FrameLayout 子项专属：子项自身对齐。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:layout_gravity` | flag | top / bottom / left / right / center_vertical / fill_vertical / center_horizontal / fill_horizontal / center / fill / clip_vertical / clip_horizontal / start / end | Standard gravity constant that a child supplies to its parent. Defines how the child view should be positioned, on both the X and Y axes, within its enclosing layout. |


### GridLayout_Layout


GridLayout 子项专属：行列与跨度。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:layout_row` | integer |  | The row boundary delimiting the top of the group of cells occupied by this view. |
| `android:layout_rowSpan` | integer |  | The row span: the difference between the top and bottom boundaries delimiting the group of cells occupied by this view. The default is one. See android.widget.GridLayout.Spec. |
| `android:layout_rowWeight` | float |  | The relative proportion of vertical space that should be allocated to this view during excess space distribution. |
| `android:layout_column` | integer |  | The index of the column in which this child should be. |
| `android:layout_columnSpan` | integer |  | The column span: the difference between the right and left boundaries delimiting the group of cells occupied by this view. The default is one. See android.widget.GridLayout.Spec. |
| `android:layout_columnWeight` | float |  | The relative proportion of horizontal space that should be allocated to this view during excess space distribution. |
| `android:layout_gravity` | flag | top / bottom / left / right / center_vertical / fill_vertical / center_horizontal / fill_horizontal / center / fill / clip_vertical / clip_horizontal / start / end | Standard gravity constant that a child supplies to its parent. Defines how the child view should be positioned, on both the X and Y axes, within its enclosing layout. |


### Toolbar_LayoutParams


Toolbar 子项专属：对齐与折叠模式。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:layout_gravity` | flag | top / bottom / left / right / center_vertical / fill_vertical / center_horizontal / fill_horizontal / center / fill / clip_vertical / clip_horizontal / start / end | Standard gravity constant that a child supplies to its parent. Defines how the child view should be positioned, on both the X and Y axes, within its enclosing layout. |


### ActionBar_LayoutParams


ActionBar 自定义视图的布局参数。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:layout_gravity` | flag | top / bottom / left / right / center_vertical / fill_vertical / center_horizontal / fill_horizontal / center / fill / clip_vertical / clip_horizontal / start / end | Standard gravity constant that a child supplies to its parent. Defines how the child view should be positioned, on both the X and Y axes, within its enclosing layout. |


---


## 3. 枚举与位标志属性完整取值表


> 这些属性只能填下表列出的值（enum 取其一，flag 可用 `|` 组合）。


#### `android:ellipsize`  — enum（只能取其一）


Where to ellipsize text.


| 取值 | 常量值 |
|------|--------|
| `none` | 0 |
| `start` | 1 |
| `middle` | 2 |
| `end` | 3 |
| `marquee` | 4 |


#### `android:gravity`  — flag（可用 `|` 组合）


Specifies how an object should position its content, on both the X and Y axes, within its own bounds.


| 取值 | 位值 |
|------|------|
| `top` | 0x30 |
| `bottom` | 0x50 |
| `left` | 0x03 |
| `right` | 0x05 |
| `center_vertical` | 0x10 |
| `fill_vertical` | 0x70 |
| `center_horizontal` | 0x01 |
| `fill_horizontal` | 0x07 |
| `center` | 0x11 |
| `fill` | 0x77 |
| `clip_vertical` | 0x80 |
| `clip_horizontal` | 0x08 |
| `start` | 0x00800003 |
| `end` | 0x00800005 |


#### `android:inputType`  — flag（可用 `|` 组合）


The type of data being placed in a text field, used to help an input method decide how to let the user enter text. The constants here correspond to those defined by android.text.InputType. Generally you can select a single value, though some can be combined together as indicated. Setting this attribute to anything besides none also implies that the text is editable.


| 取值 | 位值 |
|------|------|
| `none` | 0x00000000 |
| `text` | 0x00000001 |
| `textCapCharacters` | 0x00001001 |
| `textCapWords` | 0x00002001 |
| `textCapSentences` | 0x00004001 |
| `textAutoCorrect` | 0x00008001 |
| `textAutoComplete` | 0x00010001 |
| `textMultiLine` | 0x00020001 |
| `textImeMultiLine` | 0x00040001 |
| `textNoSuggestions` | 0x00080001 |
| `textEnableTextConversionSuggestions` | 0x00100001 |
| `textUri` | 0x00000011 |
| `textEmailAddress` | 0x00000021 |
| `textEmailSubject` | 0x00000031 |
| `textShortMessage` | 0x00000041 |
| `textLongMessage` | 0x00000051 |
| `textPersonName` | 0x00000061 |
| `textPostalAddress` | 0x00000071 |
| `textPassword` | 0x00000081 |
| `textVisiblePassword` | 0x00000091 |
| `textWebEditText` | 0x000000a1 |
| `textFilter` | 0x000000b1 |
| `textPhonetic` | 0x000000c1 |
| `textWebEmailAddress` | 0x000000d1 |
| `textWebPassword` | 0x000000e1 |
| `number` | 0x00000002 |
| `numberSigned` | 0x00001002 |
| `numberDecimal` | 0x00002002 |
| `numberPassword` | 0x00000012 |
| `phone` | 0x00000003 |
| `datetime` | 0x00000004 |
| `date` | 0x00000014 |
| `time` | 0x00000024 |


#### `android:layout_childType`  — enum（只能取其一）


Some child types have special behavior.


| 取值 | 常量值 |
|------|--------|
| `none` | 0 |
| `widget` | 1 |
| `challenge` | 2 |
| `userSwitcher` | 3 |
| `scrim` | 4 |
| `widgets` | 5 |
| `expandChallengeHandle` | 6 |
| `pageDeleteDropTarget` | 7 |


#### `android:layout_gravity`  — flag（可用 `|` 组合）


Standard gravity constant that a child supplies to its parent. Defines how the child view should be positioned, on both the X and Y axes, within its enclosing layout.


| 取值 | 位值 |
|------|------|
| `top` | 0x30 |
| `bottom` | 0x50 |
| `left` | 0x03 |
| `right` | 0x05 |
| `center_vertical` | 0x10 |
| `fill_vertical` | 0x70 |
| `center_horizontal` | 0x01 |
| `fill_horizontal` | 0x07 |
| `center` | 0x11 |
| `fill` | 0x77 |
| `clip_vertical` | 0x80 |
| `clip_horizontal` | 0x08 |
| `start` | 0x00800003 |
| `end` | 0x00800005 |


#### `android:layout_height`  — enum（只能取其一）


Specifies the basic height of the view. This is a required attribute for any view inside of a containing layout manager. Its value may be a dimension (such as "12dip") for a constant height or one of the special constants.


| 取值 | 常量值 |
|------|--------|
| `fill_parent` | -1 |
| `match_parent` | -1 |
| `wrap_content` | -2 |


#### `android:layout_width`  — enum（只能取其一）


Specifies the basic width of the view. This is a required attribute for any view inside of a containing layout manager. Its value may be a dimension (such as "12dip") for a constant width or one of the special constants.


| 取值 | 常量值 |
|------|--------|
| `fill_parent` | -1 |
| `match_parent` | -1 |
| `wrap_content` | -2 |


#### `android:orientation`  — enum（只能取其一）


Standard orientation constant.


| 取值 | 常量值 |
|------|--------|
| `horizontal` | 0 |
| `vertical` | 1 |


#### `android:scaleType`  — enum（只能取其一）


Controls how the image should be resized or moved to match the size of this ImageView. See android.widget.ImageView.ScaleType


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


#### `android:textAlignment`  — enum（只能取其一）


Defines the alignment of the text.


| 取值 | 常量值 |
|------|--------|
| `inherit` | 0 |
| `gravity` | 1 |
| `textStart` | 2 |
| `textEnd` | 3 |
| `center` | 4 |
| `viewStart` | 5 |
| `viewEnd` | 6 |


#### `android:visibility`  — enum（只能取其一）


Controls the initial visibility of the view.


| 取值 | 常量值 |
|------|--------|
| `visible` | 0 |
| `invisible` | 1 |
| `gone` | 2 |


#### `android:accessibilityDataSensitive`  — enum（只能取其一）


Describes whether this view should allow interactions from AccessibilityServices only if the service sets the isAccessibilityTool property.


| 取值 | 常量值 |
|------|--------|
| `auto` | 0 |
| `yes` | 1 |
| `no` | 2 |


#### `android:accessibilityEventTypes`  — flag（可用 `|` 组合）


The event types this service would like to receive as specified in android.view.accessibility.AccessibilityEvent. This setting can be changed at runtime by calling android.accessibilityservice.AccessibilityService#setServiceInfo(android.accessibilityservice.AccessibilityServiceInfo) android.accessibilityservice.AccessibilityService.setServiceInfo(android.accessibilityservice.AccessibilityServiceInfo).


| 取值 | 位值 |
|------|------|
| `typeViewClicked` | 0x00000001 |
| `typeViewLongClicked` | 0x00000002 |
| `typeViewSelected` | 0x00000004 |
| `typeViewFocused` | 0x00000008 |
| `typeViewTextChanged` | 0x00000010 |
| `typeWindowStateChanged` | 0x00000020 |
| `typeNotificationStateChanged` | 0x00000040 |
| `typeViewHoverEnter` | 0x00000080 |
| `typeViewHoverExit` | 0x00000100 |
| `typeTouchExplorationGestureStart` | 0x00000200 |
| `typeTouchExplorationGestureEnd` | 0x00000400 |
| `typeWindowContentChanged` | 0x00000800 |
| `typeViewScrolled` | 0x000001000 |
| `typeViewTextSelectionChanged` | 0x000002000 |
| `typeAnnouncement` | 0x00004000 |
| `typeViewAccessibilityFocused` | 0x00008000 |
| `typeViewAccessibilityFocusCleared` | 0x00010000 |
| `typeViewTextTraversedAtMovementGranularity` | 0x00020000 |
| `typeGestureDetectionStart` | 0x00040000 |
| `typeGestureDetectionEnd` | 0x00080000 |
| `typeTouchInteractionStart` | 0x00100000 |
| `typeTouchInteractionEnd` | 0x00200000 |
| `typeWindowsChanged` | 0x00400000 |
| `typeContextClicked` | 0x00800000 |
| `typeAssistReadingContext` | 0x01000000 |
| `typeAllMask` | 0xffffffff |


#### `android:accessibilityFeedbackType`  — flag（可用 `|` 组合）


The feedback types this service provides as specified in android.accessibilityservice.AccessibilityServiceInfo. This setting can be changed at runtime by calling android.accessibilityservice.AccessibilityService#setServiceInfo(android.accessibilityservice.AccessibilityServiceInfo) android.accessibilityservice.AccessibilityService.setServiceInfo(android.accessibilityservice.AccessibilityServiceInfo).


| 取值 | 位值 |
|------|------|
| `feedbackSpoken` | 0x00000001 |
| `feedbackHaptic` | 0x00000002 |
| `feedbackAudible` | 0x00000004 |
| `feedbackVisual` | 0x00000008 |
| `feedbackGeneric` | 0x00000010 |
| `feedbackAllMask` | 0xffffffff |


#### `android:accessibilityFlags`  — flag（可用 `|` 组合）


Additional flags as specified in android.accessibilityservice.AccessibilityServiceInfo. This setting can be changed at runtime by calling android.accessibilityservice.AccessibilityService#setServiceInfo(android.accessibilityservice.AccessibilityServiceInfo) android.accessibilityservice.AccessibilityService.setServiceInfo(android.accessibilityservice.AccessibilityServiceInfo).


| 取值 | 位值 |
|------|------|
| `flagDefault` | 0x00000001 |
| `flagIncludeNotImportantViews` | 0x00000002 |
| `flagRequestTouchExplorationMode` | 0x00000004 |
| `flagRequestEnhancedWebAccessibility` | 0x00000008 |
| `flagReportViewIds` | 0x00000010 |
| `flagRequestFilterKeyEvents` | 0x00000020 |
| `flagRetrieveInteractiveWindows` | 0x00000040 |
| `flagEnableAccessibilityVolume` | 0x00000080 |
| `flagRequestAccessibilityButton` | 0x00000100 |
| `flagRequestFingerprintGestures` | 0x00000200 |
| `flagRequestShortcutWarningDialogSpokenFeedback` | 0x00000400 |
| `flagServiceHandlesDoubleTap` | 0x00000800 |
| `flagRequestMultiFingerGestures` | 0x00001000 |
| `flagSendMotionEvents` | 0x0004000 |
| `flagInputMethodEditor` | 0x0008000 |


#### `android:accessibilityLiveRegion`  — enum（只能取其一）


Indicates to accessibility services whether the user should be notified when this view changes.


| 取值 | 常量值 |
|------|--------|
| `none` | 0 |
| `polite` | 1 |
| `assertive` | 2 |


#### `android:actionBarSize`  — enum（只能取其一）


Size of the Action Bar, including the contextual bar used to present Action Modes.


| 取值 | 常量值 |
|------|--------|
| `wrap_content` | 0 |


#### `android:alignmentMode`  — enum（只能取其一）


Alignment constants.


| 取值 | 常量值 |
|------|--------|
| `alignBounds` | 0 |
| `alignMargins` | 1 |


#### `android:alphabeticModifiers`  — flag（可用 `|` 组合）


The alphabetic modifier key. This is the modifier when using a keyboard with alphabetic keys. The values should be kept in sync with KeyEvent


| 取值 | 位值 |
|------|------|
| `META` | 0x10000 |
| `CTRL` | 0x1000 |
| `ALT` | 0x02 |
| `SHIFT` | 0x1 |
| `SYM` | 0x4 |
| `FUNCTION` | 0x8 |


#### `android:animationOrder`  — enum（只能取其一）


The order in which the animations will be started.


| 取值 | 常量值 |
|------|--------|
| `normal` | 0 |
| `reverse` | 1 |
| `random` | 2 |


#### `android:autoLink`  — flag（可用 `|` 组合）


Controls whether links such as urls and email addresses are automatically found and converted to clickable links. The default value is "none", disabling this feature.


| 取值 | 位值 |
|------|------|
| `none` | 0x00 |
| `web` | 0x01 |
| `email` | 0x02 |
| `phone` | 0x04 |
| `map` | 0x08 |
| `all` | 0x0f |


#### `android:autoSizeTextType`  — enum（只能取其一）


Specify the type of auto-size. Note that this feature is not supported by EditText, works only for TextView.


| 取值 | 常量值 |
|------|--------|
| `none` | 0 |
| `uniform` | 1 |


#### `android:backgroundTintMode`  — enum（只能取其一）


Blending mode used to apply the background tint.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |
| `add` | 16 |


#### `android:breakStrategy`  — enum（只能取其一）


Break strategy (control over paragraph layout).


| 取值 | 常量值 |
|------|--------|
| `simple` | 0 |
| `high_quality` | 1 |
| `balanced` | 2 |


#### `android:bufferType`  — enum（只能取其一）


Determines the minimum type that getText() will return. The default is "normal". Note that EditText and LogTextBox always return Editable, even if you specify something less powerful here.


| 取值 | 常量值 |
|------|--------|
| `normal` | 0 |
| `spannable` | 1 |
| `editable` | 2 |


#### `android:buttonGravity`  — flag（可用 `|` 组合）


| 取值 | 位值 |
|------|------|
| `top` | 0x30 |
| `bottom` | 0x50 |


#### `android:buttonTintMode`  — enum（只能取其一）


Blending mode used to apply the button graphic tint.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |
| `add` | 16 |


#### `android:calendarViewMode`  — enum（只能取其一）


@hide Which style of calendar delegate to use.


| 取值 | 常量值 |
|------|--------|
| `holo` | 0 |
| `material` | 1 |


#### `android:capitalize`  — enum（只能取其一）


If set, specifies that this TextView has a textual input method and should automatically capitalize what the user types. The default is "none". [已废弃] Use inputType instead.


| 取值 | 常量值 |
|------|--------|
| `none` | 0 |
| `sentences` | 1 |
| `words` | 2 |
| `characters` | 3 |


#### `android:checkMarkGravity`  — flag（可用 `|` 组合）


Gravity for aligning a CheckedTextView's checkmark to one side or the other.


| 取值 | 位值 |
|------|------|
| `left` | 0x03 |
| `right` | 0x05 |
| `start` | 0x00800003 |
| `end` | 0x00800005 |


#### `android:checkMarkTintMode`  — enum（只能取其一）


Blending mode used to apply the check mark tint.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |
| `add` | 16 |


#### `android:checkableBehavior`  — enum（只能取其一）


Whether the items are capable of displaying a check mark.


| 取值 | 常量值 |
|------|--------|
| `none` | 0 |
| `all` | 1 |
| `single` | 2 |


#### `android:choiceMode`  — enum（只能取其一）


Defines the choice behavior for the view. By default, lists do not have any choice behavior. By setting the choiceMode to singleChoice, the list allows up to one item to be in a chosen state. By setting the choiceMode to multipleChoice, the list allows any number of items to be chosen. Finally, by setting the choiceMode to multipleChoiceModal the list allows any number of items to be chosen in a special selection mode. The application will supply a android.widget.AbsListView.MultiChoiceModeListener using android.widget.AbsListView#setMultiChoiceModeListener to control the selection mode. This uses the android.view.ActionMode API.


| 取值 | 常量值 |
|------|--------|
| `none` | 0 |
| `singleChoice` | 1 |
| `multipleChoice` | 2 |
| `multipleChoiceModal` | 3 |


#### `android:clipOrientation`  — flag（可用 `|` 组合）


The orientation for the clip.


| 取值 | 位值 |
|------|------|
| `horizontal` | 1 |
| `vertical` | 2 |


#### `android:contentSensitivity`  — enum（只能取其一）


Sets whether this view renders sensitive content. @FlaggedApi("android.view.flags.sensitive_content_app_protection_api")


| 取值 | 常量值 |
|------|--------|
| `auto` | 0 |
| `sensitive` | 0x1 |
| `notSensitive` | 0x2 |


#### `android:controllerType`  — enum（只能取其一）


@hide Workaround until we replace AlertController with custom layout.


| 取值 | 常量值 |
|------|--------|
| `normal` | 0 |
| `micro` | 1 |


#### `android:datePickerMode`  — enum（只能取其一）


Defines the look of the widget. Prior to the L release, the only choice was spinner. As of L, with the Material theme selected, the default layout is calendar, but this attribute can be used to force spinner to be used instead.


| 取值 | 常量值 |
|------|--------|
| `spinner` | 1 |
| `calendar` | 2 |


#### `android:descendantFocusability`  — enum（只能取其一）


Defines the relationship between the ViewGroup and its descendants when looking for a View to take focus.


| 取值 | 常量值 |
|------|--------|
| `beforeDescendants` | 0 |
| `afterDescendants` | 1 |
| `blocksDescendants` | 2 |


#### `android:dialTintMode`  — enum（只能取其一）


Blending mode used to apply the dial graphic tint.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |
| `add` | 16 |


#### `android:direction`  — flag（可用 `|` 组合）


Direction of the animation in the grid.


| 取值 | 位值 |
|------|------|
| `left_to_right` | 0x0 |
| `right_to_left` | 0x1 |
| `top_to_bottom` | 0x0 |
| `bottom_to_top` | 0x2 |


#### `android:directionPriority`  — enum（只能取其一）


Priority of the rows and columns. When the priority is none, both rows and columns have the same priority. When the priority is column, the animations will be applied on the columns first. The same goes for rows.


| 取值 | 常量值 |
|------|--------|
| `none` | 0 |
| `column` | 1 |
| `row` | 2 |


#### `android:displayOptions`  — flag（可用 `|` 组合）


Options affecting how the action bar is displayed.


| 取值 | 位值 |
|------|------|
| `none` | 0 |
| `useLogo` | 0x1 |
| `showHome` | 0x2 |
| `homeAsUp` | 0x4 |
| `showTitle` | 0x8 |
| `showCustom` | 0x10 |
| `disableHome` | 0x20 |


#### `android:drawableTintMode`  — enum（只能取其一）


Blending mode used to apply the compound (left, top, etc.) drawables tint.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |
| `add` | 16 |


#### `android:drawingCacheQuality`  — enum（只能取其一）


Defines the quality of translucent drawing caches. This property is used only when the drawing cache is enabled and translucent. The default value is auto. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11.


| 取值 | 常量值 |
|------|--------|
| `auto` | 0 |
| `low` | 1 |
| `high` | 2 |


#### `android:dreamCategory`  — flag（可用 `|` 组合）


Dream Category to determine the type of dream. Default to default. @hide


| 取值 | 位值 |
|------|------|
| `none` | 0x0 |
| `low_light` | 0x1 |
| `home_panel` | 0x2 |


#### `android:dropDownHeight`  — enum（只能取其一）


Specifies the basic height of the dropdown. Its value may be a dimension (such as "12dip") for a constant height, fill_parent or match_parent to fill the height of the screen, or wrap_content to match the height of the content of the drop down.


| 取值 | 常量值 |
|------|--------|
| `fill_parent` | -1 |
| `match_parent` | -1 |
| `wrap_content` | -2 |


#### `android:dropDownWidth`  — enum（只能取其一）


Specifies the basic width of the dropdown. Its value may be a dimension (such as "12dip") for a constant width, fill_parent or match_parent to match the width of the screen, or wrap_content to match the width of the anchored view.


| 取值 | 常量值 |
|------|--------|
| `fill_parent` | -1 |
| `match_parent` | -1 |
| `wrap_content` | -2 |


#### `android:fadingEdge`  — flag（可用 `|` 组合）


This attribute is ignored in API level 14 (android.os.Build.VERSION_CODES#ICE_CREAM_SANDWICH) and higher. Using fading edges may introduce noticeable performance degradations and should be used only when required by the application's visual design. To request fading edges with API level 14 and above, use the `android:requiresFadingEdge` attribute instead.


| 取值 | 位值 |
|------|------|
| `none` | 0x00000000 |
| `horizontal` | 0x00001000 |
| `vertical` | 0x00002000 |


#### `android:fadingMode`  — enum（只能取其一）


Equivalent to `transitionVisibilityMode`, fadingMode works only with the Fade transition.


| 取值 | 常量值 |
|------|--------|
| `fade_in` | 1 |
| `fade_out` | 2 |
| `fade_in_out` | 3 |


#### `android:fastScrollOverlayPosition`  — enum（只能取其一）


Position of the fast scroll index overlay window.


| 取值 | 常量值 |
|------|--------|
| `floating` | 0 |
| `atThumb` | 1 |
| `aboveThumb` | 2 |


#### `android:fillType`  — enum（只能取其一）


sets the fillType for a path. It is the same as SVG's "fill-rule" properties. For more details, see https://www.w3.org/TR/SVG/painting.html#FillRuleProperty.


| 取值 | 常量值 |
|------|--------|
| `nonZero` | 0 |
| `evenOdd` | 1 |


#### `android:focusable`  — enum（只能取其一）


Controls whether a view can take focus. By default, this is "auto" which lets the framework determine whether a user can move focus to a view. By setting this attribute to true the view is allowed to take focus. By setting it to "false" the view will not take focus. This value does not impact the behavior of directly calling android.view.View#requestFocus, which will always request focus regardless of this view. It only impacts where focus navigation will try to move focus.


| 取值 | 常量值 |
|------|--------|
| `auto` | 0x00000010 |


#### `android:fontStyle`  — enum（只能取其一）


The style of the given font file. This will be used when the font is being loaded into the font stack and will override any style information in the font's header tables. If unspecified, the value in the font's header tables will be used.


| 取值 | 常量值 |
|------|--------|
| `normal` | 0 |
| `italic` | 1 |


#### `android:foregroundGravity`  — flag（可用 `|` 组合）


Defines the gravity to apply to the foreground drawable. The gravity defaults to fill.


| 取值 | 位值 |
|------|------|
| `top` | 0x30 |
| `bottom` | 0x50 |
| `left` | 0x03 |
| `right` | 0x05 |
| `center_vertical` | 0x10 |
| `fill_vertical` | 0x70 |
| `center_horizontal` | 0x01 |
| `fill_horizontal` | 0x07 |
| `center` | 0x11 |
| `fill` | 0x77 |
| `clip_vertical` | 0x80 |
| `clip_horizontal` | 0x08 |


#### `android:foregroundTintMode`  — enum（只能取其一）


Blending mode used to apply the foreground tint.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |
| `add` | 16 |


#### `android:gestureStrokeType`  — enum（只能取其一）


Defines the type of strokes that define a gesture.


| 取值 | 常量值 |
|------|--------|
| `single` | 0 |
| `multiple` | 1 |


#### `android:hand_hourTintMode`  — enum（只能取其一）


Blending mode used to apply the hour hand graphic tint.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |
| `add` | 16 |


#### `android:hand_minuteTintMode`  — enum（只能取其一）


Blending mode used to apply the minute hand graphic tint.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |
| `add` | 16 |


#### `android:hand_secondTintMode`  — enum（只能取其一）


Blending mode used to apply the second hand graphic tint.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |
| `add` | 16 |


#### `android:hyphenationFrequency`  — enum（只能取其一）


Frequency of automatic hyphenation.


| 取值 | 常量值 |
|------|--------|
| `none` | 0 |
| `normal` | 1 |
| `full` | 2 |
| `normalFast` | 3 |
| `fullFast` | 4 |


#### `android:iconTintMode`  — enum（只能取其一）


Blending mode used to apply the icon tint.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |
| `add` | 16 |


#### `android:imeOptions`  — flag（可用 `|` 组合）


Additional features you can enable in an IME associated with an editor to improve the integration with your application. The constants here correspond to those defined by android.view.inputmethod.EditorInfo#imeOptions.


| 取值 | 位值 |
|------|------|
| `normal` | 0x00000000 |
| `actionUnspecified` | 0x00000000 |
| `actionNone` | 0x00000001 |
| `actionGo` | 0x00000002 |
| `actionSearch` | 0x00000003 |
| `actionSend` | 0x00000004 |
| `actionNext` | 0x00000005 |
| `actionDone` | 0x00000006 |
| `actionPrevious` | 0x00000007 |
| `flagNoPersonalizedLearning` | 0x1000000 |
| `flagNoFullscreen` | 0x2000000 |
| `flagNavigatePrevious` | 0x4000000 |
| `flagNavigateNext` | 0x8000000 |
| `flagNoExtractUi` | 0x10000000 |
| `flagNoAccessoryAction` | 0x20000000 |
| `flagNoEnterAction` | 0x40000000 |
| `flagForceAscii` | 0x80000000 |


#### `android:importantForAccessibility`  — enum（只能取其一）


Describes whether or not this view is important for accessibility. If it is important, the view fires accessibility events and is reported to accessibility services that query the screen. Note: While not recommended, an accessibility service may decide to ignore this attribute and operate on all views in the view tree.


| 取值 | 常量值 |
|------|--------|
| `auto` | 0 |
| `yes` | 1 |
| `no` | 2 |
| `noHideDescendants` | 4 |


#### `android:importantForAutofill`  — flag（可用 `|` 组合）


Hints the Android System whether the view node associated with this View should be included in a view structure used for autofill purposes.


| 取值 | 位值 |
|------|------|
| `auto` | 0 |
| `yes` | 0x1 |
| `no` | 0x2 |
| `yesExcludeDescendants` | 0x4 |
| `noExcludeDescendants` | 0x8 |


#### `android:importantForContentCapture`  — flag（可用 `|` 组合）


Hints the Android System whether the view node associated with this View should be use for content capture purposes.


| 取值 | 位值 |
|------|------|
| `auto` | 0 |
| `yes` | 0x1 |
| `no` | 0x2 |
| `yesExcludeDescendants` | 0x4 |
| `noExcludeDescendants` | 0x8 |


#### `android:indeterminateBehavior`  — enum（只能取其一）


Defines how the indeterminate mode should behave when the progress reaches max. Only affects the indeterminate animation if the indeterminate Drawable does not implement android.graphics.drawable.Animatable.


| 取值 | 常量值 |
|------|--------|
| `repeat` | 1 |
| `cycle` | 2 |


#### `android:indeterminateTintMode`  — enum（只能取其一）


Blending mode used to apply the indeterminate progress indicator tint.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |
| `add` | 16 |


#### `android:justificationMode`  — enum（只能取其一）


Mode for justification.


| 取值 | 常量值 |
|------|--------|
| `none` | 0 |
| `inter_word` | 1 |
| `inter_character` | 2 |


#### `android:keyEdgeFlags`  — flag（可用 `|` 组合）


Key edge flags. [已废弃] Copy this definition into your own application project.


| 取值 | 位值 |
|------|------|
| `left` | 1 |
| `right` | 2 |


#### `android:keyboardLayoutType`  — enum（只能取其一）


The layout type of the given keyboardLayout. NOTE: The enum to int value mapping must remain stable


| 取值 | 常量值 |
|------|--------|
| `qwerty` | 1 |
| `qwertz` | 2 |
| `azerty` | 3 |
| `dvorak` | 4 |
| `colemak` | 5 |
| `workman` | 6 |
| `turkish_q` | 7 |
| `turkish_f` | 8 |
| `extended` | 9 |


#### `android:keycode`  — enum（只能取其一）


This enum provides the same keycode values as can be found in android.view.KeyEvent.


| 取值 | 常量值 |
|------|--------|
| `KEYCODE_UNKNOWN` | 0 |
| `KEYCODE_SOFT_LEFT` | 1 |
| `KEYCODE_SOFT_RIGHT` | 2 |
| `KEYCODE_HOME` | 3 |
| `KEYCODE_BACK` | 4 |
| `KEYCODE_CALL` | 5 |
| `KEYCODE_ENDCALL` | 6 |
| `KEYCODE_0` | 7 |
| `KEYCODE_1` | 8 |
| `KEYCODE_2` | 9 |
| `KEYCODE_3` | 10 |
| `KEYCODE_4` | 11 |
| `KEYCODE_5` | 12 |
| `KEYCODE_6` | 13 |
| `KEYCODE_7` | 14 |
| `KEYCODE_8` | 15 |
| `KEYCODE_9` | 16 |
| `KEYCODE_STAR` | 17 |
| `KEYCODE_POUND` | 18 |
| `KEYCODE_DPAD_UP` | 19 |
| `KEYCODE_DPAD_DOWN` | 20 |
| `KEYCODE_DPAD_LEFT` | 21 |
| `KEYCODE_DPAD_RIGHT` | 22 |
| `KEYCODE_DPAD_CENTER` | 23 |
| `KEYCODE_VOLUME_UP` | 24 |
| `KEYCODE_VOLUME_DOWN` | 25 |
| `KEYCODE_POWER` | 26 |
| `KEYCODE_CAMERA` | 27 |
| `KEYCODE_CLEAR` | 28 |
| `KEYCODE_A` | 29 |
| `KEYCODE_B` | 30 |
| `KEYCODE_C` | 31 |
| `KEYCODE_D` | 32 |
| `KEYCODE_E` | 33 |
| `KEYCODE_F` | 34 |
| `KEYCODE_G` | 35 |
| `KEYCODE_H` | 36 |
| `KEYCODE_I` | 37 |
| `KEYCODE_J` | 38 |
| `KEYCODE_K` | 39 |
| `KEYCODE_L` | 40 |
| `KEYCODE_M` | 41 |
| `KEYCODE_N` | 42 |
| `KEYCODE_O` | 43 |
| `KEYCODE_P` | 44 |
| `KEYCODE_Q` | 45 |
| `KEYCODE_R` | 46 |
| `KEYCODE_S` | 47 |
| `KEYCODE_T` | 48 |
| `KEYCODE_U` | 49 |
| `KEYCODE_V` | 50 |
| `KEYCODE_W` | 51 |
| `KEYCODE_X` | 52 |
| `KEYCODE_Y` | 53 |
| `KEYCODE_Z` | 54 |
| `KEYCODE_COMMA` | 55 |
| `KEYCODE_PERIOD` | 56 |
| `KEYCODE_ALT_LEFT` | 57 |
| `KEYCODE_ALT_RIGHT` | 58 |
| `KEYCODE_SHIFT_LEFT` | 59 |
| `KEYCODE_SHIFT_RIGHT` | 60 |
| `KEYCODE_TAB` | 61 |
| `KEYCODE_SPACE` | 62 |
| `KEYCODE_SYM` | 63 |
| `KEYCODE_EXPLORER` | 64 |
| `KEYCODE_ENVELOPE` | 65 |
| `KEYCODE_ENTER` | 66 |
| `KEYCODE_DEL` | 67 |
| `KEYCODE_GRAVE` | 68 |
| `KEYCODE_MINUS` | 69 |
| `KEYCODE_EQUALS` | 70 |
| `KEYCODE_LEFT_BRACKET` | 71 |
| `KEYCODE_RIGHT_BRACKET` | 72 |
| `KEYCODE_BACKSLASH` | 73 |
| `KEYCODE_SEMICOLON` | 74 |
| `KEYCODE_APOSTROPHE` | 75 |
| `KEYCODE_SLASH` | 76 |
| `KEYCODE_AT` | 77 |
| `KEYCODE_NUM` | 78 |
| `KEYCODE_HEADSETHOOK` | 79 |
| `KEYCODE_FOCUS` | 80 |
| `KEYCODE_PLUS` | 81 |
| `KEYCODE_MENU` | 82 |
| `KEYCODE_NOTIFICATION` | 83 |
| `KEYCODE_SEARCH` | 84 |
| `KEYCODE_MEDIA_PLAY_PAUSE` | 85 |
| `KEYCODE_MEDIA_STOP` | 86 |
| `KEYCODE_MEDIA_NEXT` | 87 |
| `KEYCODE_MEDIA_PREVIOUS` | 88 |
| `KEYCODE_MEDIA_REWIND` | 89 |
| `KEYCODE_MEDIA_FAST_FORWARD` | 90 |
| `KEYCODE_MUTE` | 91 |
| `KEYCODE_PAGE_UP` | 92 |
| `KEYCODE_PAGE_DOWN` | 93 |
| `KEYCODE_PICTSYMBOLS` | 94 |
| `KEYCODE_SWITCH_CHARSET` | 95 |
| `KEYCODE_BUTTON_A` | 96 |
| `KEYCODE_BUTTON_B` | 97 |
| `KEYCODE_BUTTON_C` | 98 |
| `KEYCODE_BUTTON_X` | 99 |
| `KEYCODE_BUTTON_Y` | 100 |
| `KEYCODE_BUTTON_Z` | 101 |
| `KEYCODE_BUTTON_L1` | 102 |
| `KEYCODE_BUTTON_R1` | 103 |
| `KEYCODE_BUTTON_L2` | 104 |
| `KEYCODE_BUTTON_R2` | 105 |
| `KEYCODE_BUTTON_THUMBL` | 106 |
| `KEYCODE_BUTTON_THUMBR` | 107 |
| `KEYCODE_BUTTON_START` | 108 |
| `KEYCODE_BUTTON_SELECT` | 109 |
| `KEYCODE_BUTTON_MODE` | 110 |
| `KEYCODE_ESCAPE` | 111 |
| `KEYCODE_FORWARD_DEL` | 112 |
| `KEYCODE_CTRL_LEFT` | 113 |
| `KEYCODE_CTRL_RIGHT` | 114 |
| `KEYCODE_CAPS_LOCK` | 115 |
| `KEYCODE_SCROLL_LOCK` | 116 |
| `KEYCODE_META_LEFT` | 117 |
| `KEYCODE_META_RIGHT` | 118 |
| `KEYCODE_FUNCTION` | 119 |
| `KEYCODE_SYSRQ` | 120 |
| `KEYCODE_BREAK` | 121 |
| `KEYCODE_MOVE_HOME` | 122 |
| `KEYCODE_MOVE_END` | 123 |
| `KEYCODE_INSERT` | 124 |
| `KEYCODE_FORWARD` | 125 |
| `KEYCODE_MEDIA_PLAY` | 126 |
| `KEYCODE_MEDIA_PAUSE` | 127 |
| `KEYCODE_MEDIA_CLOSE` | 128 |
| `KEYCODE_MEDIA_EJECT` | 129 |
| `KEYCODE_MEDIA_RECORD` | 130 |
| `KEYCODE_F1` | 131 |
| `KEYCODE_F2` | 132 |
| `KEYCODE_F3` | 133 |
| `KEYCODE_F4` | 134 |
| `KEYCODE_F5` | 135 |
| `KEYCODE_F6` | 136 |
| `KEYCODE_F7` | 137 |
| `KEYCODE_F8` | 138 |
| `KEYCODE_F9` | 139 |
| `KEYCODE_F10` | 140 |
| `KEYCODE_F11` | 141 |
| `KEYCODE_F12` | 142 |
| `KEYCODE_NUM_LOCK` | 143 |
| `KEYCODE_NUMPAD_0` | 144 |
| `KEYCODE_NUMPAD_1` | 145 |
| `KEYCODE_NUMPAD_2` | 146 |
| `KEYCODE_NUMPAD_3` | 147 |
| `KEYCODE_NUMPAD_4` | 148 |
| `KEYCODE_NUMPAD_5` | 149 |
| `KEYCODE_NUMPAD_6` | 150 |
| `KEYCODE_NUMPAD_7` | 151 |
| `KEYCODE_NUMPAD_8` | 152 |
| `KEYCODE_NUMPAD_9` | 153 |
| `KEYCODE_NUMPAD_DIVIDE` | 154 |
| `KEYCODE_NUMPAD_MULTIPLY` | 155 |
| `KEYCODE_NUMPAD_SUBTRACT` | 156 |
| `KEYCODE_NUMPAD_ADD` | 157 |
| `KEYCODE_NUMPAD_DOT` | 158 |
| `KEYCODE_NUMPAD_COMMA` | 159 |
| `KEYCODE_NUMPAD_ENTER` | 160 |
| `KEYCODE_NUMPAD_EQUALS` | 161 |
| `KEYCODE_NUMPAD_LEFT_PAREN` | 162 |
| `KEYCODE_NUMPAD_RIGHT_PAREN` | 163 |
| `KEYCODE_VOLUME_MUTE` | 164 |
| `KEYCODE_INFO` | 165 |
| `KEYCODE_CHANNEL_UP` | 166 |
| `KEYCODE_CHANNEL_DOWN` | 167 |
| `KEYCODE_ZOOM_IN` | 168 |
| `KEYCODE_ZOOM_OUT` | 169 |
| `KEYCODE_TV` | 170 |
| `KEYCODE_WINDOW` | 171 |
| `KEYCODE_GUIDE` | 172 |
| `KEYCODE_DVR` | 173 |
| `KEYCODE_BOOKMARK` | 174 |
| `KEYCODE_CAPTIONS` | 175 |
| `KEYCODE_SETTINGS` | 176 |
| `KEYCODE_TV_POWER` | 177 |
| `KEYCODE_TV_INPUT` | 178 |
| `KEYCODE_STB_POWER` | 179 |
| `KEYCODE_STB_INPUT` | 180 |
| `KEYCODE_AVR_POWER` | 181 |
| `KEYCODE_AVR_INPUT` | 182 |
| `KEYCODE_PROG_GRED` | 183 |
| `KEYCODE_PROG_GREEN` | 184 |
| `KEYCODE_PROG_YELLOW` | 185 |
| `KEYCODE_PROG_BLUE` | 186 |
| `KEYCODE_APP_SWITCH` | 187 |
| `KEYCODE_BUTTON_1` | 188 |
| `KEYCODE_BUTTON_2` | 189 |
| `KEYCODE_BUTTON_3` | 190 |
| `KEYCODE_BUTTON_4` | 191 |
| `KEYCODE_BUTTON_5` | 192 |
| `KEYCODE_BUTTON_6` | 193 |
| `KEYCODE_BUTTON_7` | 194 |
| `KEYCODE_BUTTON_8` | 195 |
| `KEYCODE_BUTTON_9` | 196 |
| `KEYCODE_BUTTON_10` | 197 |
| `KEYCODE_BUTTON_11` | 198 |
| `KEYCODE_BUTTON_12` | 199 |
| `KEYCODE_BUTTON_13` | 200 |
| `KEYCODE_BUTTON_14` | 201 |
| `KEYCODE_BUTTON_15` | 202 |
| `KEYCODE_BUTTON_16` | 203 |
| `KEYCODE_LANGUAGE_SWITCH` | 204 |
| `KEYCODE_MANNER_MODE` | 205 |
| `KEYCODE_3D_MODE` | 206 |
| `KEYCODE_CONTACTS` | 207 |
| `KEYCODE_CALENDAR` | 208 |
| `KEYCODE_MUSIC` | 209 |
| `KEYCODE_CALCULATOR` | 210 |
| `KEYCODE_ZENKAKU_HANKAKU` | 211 |
| `KEYCODE_EISU` | 212 |
| `KEYCODE_MUHENKAN` | 213 |
| `KEYCODE_HENKAN` | 214 |
| `KEYCODE_KATAKANA_HIRAGANA` | 215 |
| `KEYCODE_YEN` | 216 |
| `KEYCODE_RO` | 217 |
| `KEYCODE_KANA` | 218 |
| `KEYCODE_ASSIST` | 219 |
| `KEYCODE_BRIGHTNESS_DOWN` | 220 |
| `KEYCODE_BRIGHTNESS_UP` | 221 |
| `KEYCODE_MEDIA_AUDIO_TRACK` | 222 |
| `KEYCODE_MEDIA_SLEEP` | 223 |
| `KEYCODE_MEDIA_WAKEUP` | 224 |
| `KEYCODE_PAIRING` | 225 |
| `KEYCODE_MEDIA_TOP_MENU` | 226 |
| `KEYCODE_11` | 227 |
| `KEYCODE_12` | 228 |
| `KEYCODE_LAST_CHANNEL` | 229 |
| `KEYCODE_TV_DATA_SERVICE` | 230 |
| `KEYCODE_VOICE_ASSIST` | 231 |
| `KEYCODE_TV_RADIO_SERVICE` | 232 |
| `KEYCODE_TV_TELETEXT` | 233 |
| `KEYCODE_TV_NUMBER_ENTRY` | 234 |
| `KEYCODE_TV_TERRESTRIAL_ANALOG` | 235 |
| `KEYCODE_TV_TERRESTRIAL_DIGITAL` | 236 |
| `KEYCODE_TV_SATELLITE` | 237 |
| `KEYCODE_TV_SATELLITE_BS` | 238 |
| `KEYCODE_TV_SATELLITE_CS` | 239 |
| `KEYCODE_TV_SATELLITE_SERVICE` | 240 |
| `KEYCODE_TV_NETWORK` | 241 |
| `KEYCODE_TV_ANTENNA_CABLE` | 242 |
| `KEYCODE_TV_INPUT_HDMI_1` | 243 |
| `KEYCODE_TV_INPUT_HDMI_2` | 244 |
| `KEYCODE_TV_INPUT_HDMI_3` | 245 |
| `KEYCODE_TV_INPUT_HDMI_4` | 246 |
| `KEYCODE_TV_INPUT_COMPOSITE_1` | 247 |
| `KEYCODE_TV_INPUT_COMPOSITE_2` | 248 |
| `KEYCODE_TV_INPUT_COMPONENT_1` | 249 |
| `KEYCODE_TV_INPUT_COMPONENT_2` | 250 |
| `KEYCODE_TV_INPUT_VGA_1` | 251 |
| `KEYCODE_TV_AUDIO_DESCRIPTION` | 252 |
| `KEYCODE_TV_AUDIO_DESCRIPTION_MIX_UP` | 253 |
| `KEYCODE_TV_AUDIO_DESCRIPTION_MIX_DOWN` | 254 |
| `KEYCODE_TV_ZOOM_MODE` | 255 |
| `KEYCODE_TV_CONTENTS_MENU` | 256 |
| `KEYCODE_TV_MEDIA_CONTEXT_MENU` | 257 |
| `KEYCODE_TV_TIMER_PROGRAMMING` | 258 |
| `KEYCODE_HELP` | 259 |
| `KEYCODE_NAVIGATE_PREVIOUS` | 260 |
| `KEYCODE_NAVIGATE_NEXT` | 261 |
| `KEYCODE_NAVIGATE_IN` | 262 |
| `KEYCODE_NAVIGATE_OUT` | 263 |
| `KEYCODE_STEM_PRIMARY` | 264 |
| `KEYCODE_STEM_1` | 265 |
| `KEYCODE_STEM_2` | 266 |
| `KEYCODE_STEM_3` | 267 |
| `KEYCODE_DPAD_UP_LEFT` | 268 |
| `KEYCODE_DPAD_DOWN_LEFT` | 269 |
| `KEYCODE_DPAD_UP_RIGHT` | 270 |
| `KEYCODE_DPAD_DOWN_RIGHT` | 271 |
| `KEYCODE_MEDIA_SKIP_FORWARD` | 272 |
| `KEYCODE_MEDIA_SKIP_BACKWARD` | 273 |
| `KEYCODE_MEDIA_STEP_FORWARD` | 274 |
| `KEYCODE_MEDIA_STEP_BACKWARD` | 275 |
| `KEYCODE_SOFT_SLEEP` | 276 |
| `KEYCODE_CUT` | 277 |
| `KEYCODE_COPY` | 278 |
| `KEYCODE_PASTE` | 279 |
| `KEYCODE_SYSTEM_NAVIGATION_UP` | 280 |
| `KEYCODE_SYSTEM_NAVIGATION_DOWN` | 281 |
| `KEYCODE_SYSTEM_NAVIGATION_LEFT` | 282 |
| `KEYCODE_SYSTEM_NAVIGATION_RIGHT` | 283 |
| `KEYCODE_ALL_APPS` | 284 |
| `KEYCODE_REFRESH` | 285 |
| `KEYCODE_THUMBS_UP` | 286 |
| `KEYCODE_THUMBS_DOWN` | 287 |
| `KEYCODE_PROFILE_SWITCH` | 288 |
| `KEYCODE_VIDEO_APP_1` | 289 |
| `KEYCODE_VIDEO_APP_2` | 290 |
| `KEYCODE_VIDEO_APP_3` | 291 |
| `KEYCODE_VIDEO_APP_4` | 292 |
| `KEYCODE_VIDEO_APP_5` | 293 |
| `KEYCODE_VIDEO_APP_6` | 294 |
| `KEYCODE_VIDEO_APP_7` | 295 |
| `KEYCODE_VIDEO_APP_8` | 296 |
| `KEYCODE_FEATURED_APP_1` | 297 |
| `KEYCODE_FEATURED_APP_2` | 298 |
| `KEYCODE_FEATURED_APP_3` | 299 |
| `KEYCODE_FEATURED_APP_4` | 300 |
| `KEYCODE_DEMO_APP_1` | 301 |
| `KEYCODE_DEMO_APP_2` | 302 |
| `KEYCODE_DEMO_APP_3` | 303 |
| `KEYCODE_DEMO_APP_4` | 304 |
| `KEYCODE_KEYBOARD_BACKLIGHT_DOWN` | 305 |
| `KEYCODE_KEYBOARD_BACKLIGHT_UP` | 306 |
| `KEYCODE_KEYBOARD_BACKLIGHT_TOGGLE` | 307 |
| `KEYCODE_STYLUS_BUTTON_PRIMARY` | 308 |
| `KEYCODE_STYLUS_BUTTON_SECONDARY` | 309 |
| `KEYCODE_STYLUS_BUTTON_TERTIARY` | 310 |
| `KEYCODE_STYLUS_BUTTON_TAIL` | 311 |
| `KEYCODE_RECENT_APPS` | 312 |
| `KEYCODE_MACRO_1` | 313 |
| `KEYCODE_MACRO_2` | 314 |
| `KEYCODE_MACRO_3` | 315 |
| `KEYCODE_MACRO_4` | 316 |
| `KEYCODE_EMOJI_PICKER` | 317 |
| `KEYCODE_SCREENSHOT` | 318 |


#### `android:layerType`  — enum（只能取其一）


Specifies the type of layer backing this view. The default value is none. Refer to android.view.View#setLayerType(int, android.graphics.Paint) for more information.


| 取值 | 常量值 |
|------|--------|
| `none` | 0 |
| `software` | 1 |
| `hardware` | 2 |


#### `android:layoutDirection`  — enum（只能取其一）


Defines the direction of layout drawing. This typically is associated with writing direction of the language script used. The possible values are "ltr" for Left-to-Right, "rtl" for Right-to-Left, "locale", and "inherit" from parent view. If there is nothing to inherit, "locale" is used. "locale" falls back to "en-US". "ltr" is the direction used in "en-US". The default for this attribute is "inherit".


| 取值 | 常量值 |
|------|--------|
| `ltr` | 0 |
| `rtl` | 1 |
| `inherit` | 2 |
| `locale` | 3 |


#### `android:layoutMode`  — enum（只能取其一）


Defines the layout mode of this ViewGroup.


| 取值 | 常量值 |
|------|--------|
| `clipBounds` | 0 |
| `opticalBounds` | 1 |


#### `android:lineBreakStyle`  — enum（只能取其一）


Specifies the strictness of line-breaking rules applied within an element.


| 取值 | 常量值 |
|------|--------|
| `none` | 0 |
| `loose` | 1 |
| `normal` | 2 |
| `strict` | 3 |


#### `android:lineBreakWordStyle`  — enum（只能取其一）


Specifies the phrase-based breaking opportunities.


| 取值 | 常量值 |
|------|--------|
| `none` | 0 |
| `phrase` | 1 |


#### `android:marqueeRepeatLimit`  — enum（只能取其一）


The number of times to repeat the marquee animation. Only applied if the TextView has marquee enabled.


| 取值 | 常量值 |
|------|--------|
| `marquee_forever` | -1 |


#### `android:mediaRouteTypes`  — enum（只能取其一）


The types of media routes the button and its resulting chooser will filter by.


| 取值 | 常量值 |
|------|--------|
| `liveAudio` | 0x1 |
| `user` | 0x800000 |


#### `android:menuCategory`  — enum（只能取其一）


The category applied to all items within this group. (This will be or'ed with the orderInCategory attribute.)


| 取值 | 常量值 |
|------|--------|
| `container` | 0x00010000 |
| `system` | 0x00020000 |
| `secondary` | 0x00030000 |
| `alternative` | 0x00040000 |


#### `android:mode`  — enum（只能取其一）


| 取值 | 常量值 |
|------|--------|
| `oneLine` | 1 |
| `collapsing` | 2 |
| `twoLine` | 3 |


#### `android:modifier`  — enum（只能取其一）


The values are taken from public constants for modifier state defined in KeyEvent.java. Here we explicitly allow only one modifier bit as value, since this represents the modifier key


| 取值 | 常量值 |
|------|--------|
| `META` | 0x10000 |
| `CTRL` | 0x1000 |
| `ALT` | 0x02 |
| `SHIFT` | 0x1 |
| `SYM` | 0x4 |
| `FUNCTION` | 0x8 |
| `CAPS_LOCK` | 0x100000 |
| `NUM_LOCK` | 0x200000 |
| `SCROLL_LOCK` | 0x400000 |


#### `android:modifierState`  — flag（可用 `|` 组合）


@hide


| 取值 | 位值 |
|------|------|
| `META` | 0x10000 |
| `CTRL` | 0x1000 |
| `ALT` | 0x02 |
| `SHIFT` | 0x1 |
| `SYM` | 0x4 |
| `FUNCTION` | 0x8 |
| `CAPS_LOCK` | 0x100000 |
| `NUM_LOCK` | 0x200000 |
| `SCROLL_LOCK` | 0x400000 |


#### `android:navigationMode`  — enum（只能取其一）


The type of navigation to use.


| 取值 | 常量值 |
|------|--------|
| `normal` | 0 |
| `listMode` | 1 |
| `tabMode` | 2 |


#### `android:notificationHeaderAppNameVisibility`  — enum（只能取其一）


| 取值 | 常量值 |
|------|--------|
| `visible` | 0 |
| `invisible` | 1 |
| `gone` | 2 |


#### `android:numColumns`  — enum（只能取其一）


Defines how many columns to show.


| 取值 | 常量值 |
|------|--------|
| `auto_fit` | -1 |


#### `android:numeric`  — flag（可用 `|` 组合）


If set, specifies that this TextView has a numeric input method. The default is false. [已废弃] Use inputType instead.


| 取值 | 位值 |
|------|------|
| `integer` | 0x01 |
| `signed` | 0x03 |
| `decimal` | 0x05 |


#### `android:numericModifiers`  — flag（可用 `|` 组合）


The numeric modifier key. This is the modifier when using a numeric (for example, 12-key) keyboard. The values should be kept in sync with KeyEvent


| 取值 | 位值 |
|------|------|
| `META` | 0x10000 |
| `CTRL` | 0x1000 |
| `ALT` | 0x02 |
| `SHIFT` | 0x1 |
| `SYM` | 0x4 |
| `FUNCTION` | 0x8 |


#### `android:opacity`  — enum（只能取其一）


Indicates the opacity of the layer. This can be useful to allow the system to enable drawing optimizations. The default value is translucent.


| 取值 | 常量值 |
|------|--------|
| `opaque` | -1 |
| `transparent` | -2 |
| `translucent` | -3 |


#### `android:ordering`  — enum（只能取其一）


Name of the property being animated.


| 取值 | 常量值 |
|------|--------|
| `together` | 0 |
| `sequentially` | 1 |


#### `android:outKeycode`  — enum（只能取其一）


@hide same as keycode enum defined above, but to be used to define keycode output. (redefining it to allow keycode and outKeycode to be part of same styleable attribute)


| 取值 | 常量值 |
|------|--------|
| `KEYCODE_UNKNOWN` | 0 |
| `KEYCODE_SOFT_LEFT` | 1 |
| `KEYCODE_SOFT_RIGHT` | 2 |
| `KEYCODE_HOME` | 3 |
| `KEYCODE_BACK` | 4 |
| `KEYCODE_CALL` | 5 |
| `KEYCODE_ENDCALL` | 6 |
| `KEYCODE_0` | 7 |
| `KEYCODE_1` | 8 |
| `KEYCODE_2` | 9 |
| `KEYCODE_3` | 10 |
| `KEYCODE_4` | 11 |
| `KEYCODE_5` | 12 |
| `KEYCODE_6` | 13 |
| `KEYCODE_7` | 14 |
| `KEYCODE_8` | 15 |
| `KEYCODE_9` | 16 |
| `KEYCODE_STAR` | 17 |
| `KEYCODE_POUND` | 18 |
| `KEYCODE_DPAD_UP` | 19 |
| `KEYCODE_DPAD_DOWN` | 20 |
| `KEYCODE_DPAD_LEFT` | 21 |
| `KEYCODE_DPAD_RIGHT` | 22 |
| `KEYCODE_DPAD_CENTER` | 23 |
| `KEYCODE_VOLUME_UP` | 24 |
| `KEYCODE_VOLUME_DOWN` | 25 |
| `KEYCODE_POWER` | 26 |
| `KEYCODE_CAMERA` | 27 |
| `KEYCODE_CLEAR` | 28 |
| `KEYCODE_A` | 29 |
| `KEYCODE_B` | 30 |
| `KEYCODE_C` | 31 |
| `KEYCODE_D` | 32 |
| `KEYCODE_E` | 33 |
| `KEYCODE_F` | 34 |
| `KEYCODE_G` | 35 |
| `KEYCODE_H` | 36 |
| `KEYCODE_I` | 37 |
| `KEYCODE_J` | 38 |
| `KEYCODE_K` | 39 |
| `KEYCODE_L` | 40 |
| `KEYCODE_M` | 41 |
| `KEYCODE_N` | 42 |
| `KEYCODE_O` | 43 |
| `KEYCODE_P` | 44 |
| `KEYCODE_Q` | 45 |
| `KEYCODE_R` | 46 |
| `KEYCODE_S` | 47 |
| `KEYCODE_T` | 48 |
| `KEYCODE_U` | 49 |
| `KEYCODE_V` | 50 |
| `KEYCODE_W` | 51 |
| `KEYCODE_X` | 52 |
| `KEYCODE_Y` | 53 |
| `KEYCODE_Z` | 54 |
| `KEYCODE_COMMA` | 55 |
| `KEYCODE_PERIOD` | 56 |
| `KEYCODE_ALT_LEFT` | 57 |
| `KEYCODE_ALT_RIGHT` | 58 |
| `KEYCODE_SHIFT_LEFT` | 59 |
| `KEYCODE_SHIFT_RIGHT` | 60 |
| `KEYCODE_TAB` | 61 |
| `KEYCODE_SPACE` | 62 |
| `KEYCODE_SYM` | 63 |
| `KEYCODE_EXPLORER` | 64 |
| `KEYCODE_ENVELOPE` | 65 |
| `KEYCODE_ENTER` | 66 |
| `KEYCODE_DEL` | 67 |
| `KEYCODE_GRAVE` | 68 |
| `KEYCODE_MINUS` | 69 |
| `KEYCODE_EQUALS` | 70 |
| `KEYCODE_LEFT_BRACKET` | 71 |
| `KEYCODE_RIGHT_BRACKET` | 72 |
| `KEYCODE_BACKSLASH` | 73 |
| `KEYCODE_SEMICOLON` | 74 |
| `KEYCODE_APOSTROPHE` | 75 |
| `KEYCODE_SLASH` | 76 |
| `KEYCODE_AT` | 77 |
| `KEYCODE_NUM` | 78 |
| `KEYCODE_HEADSETHOOK` | 79 |
| `KEYCODE_FOCUS` | 80 |
| `KEYCODE_PLUS` | 81 |
| `KEYCODE_MENU` | 82 |
| `KEYCODE_NOTIFICATION` | 83 |
| `KEYCODE_SEARCH` | 84 |
| `KEYCODE_MEDIA_PLAY_PAUSE` | 85 |
| `KEYCODE_MEDIA_STOP` | 86 |
| `KEYCODE_MEDIA_NEXT` | 87 |
| `KEYCODE_MEDIA_PREVIOUS` | 88 |
| `KEYCODE_MEDIA_REWIND` | 89 |
| `KEYCODE_MEDIA_FAST_FORWARD` | 90 |
| `KEYCODE_MUTE` | 91 |
| `KEYCODE_PAGE_UP` | 92 |
| `KEYCODE_PAGE_DOWN` | 93 |
| `KEYCODE_PICTSYMBOLS` | 94 |
| `KEYCODE_SWITCH_CHARSET` | 95 |
| `KEYCODE_BUTTON_A` | 96 |
| `KEYCODE_BUTTON_B` | 97 |
| `KEYCODE_BUTTON_C` | 98 |
| `KEYCODE_BUTTON_X` | 99 |
| `KEYCODE_BUTTON_Y` | 100 |
| `KEYCODE_BUTTON_Z` | 101 |
| `KEYCODE_BUTTON_L1` | 102 |
| `KEYCODE_BUTTON_R1` | 103 |
| `KEYCODE_BUTTON_L2` | 104 |
| `KEYCODE_BUTTON_R2` | 105 |
| `KEYCODE_BUTTON_THUMBL` | 106 |
| `KEYCODE_BUTTON_THUMBR` | 107 |
| `KEYCODE_BUTTON_START` | 108 |
| `KEYCODE_BUTTON_SELECT` | 109 |
| `KEYCODE_BUTTON_MODE` | 110 |
| `KEYCODE_ESCAPE` | 111 |
| `KEYCODE_FORWARD_DEL` | 112 |
| `KEYCODE_CTRL_LEFT` | 113 |
| `KEYCODE_CTRL_RIGHT` | 114 |
| `KEYCODE_CAPS_LOCK` | 115 |
| `KEYCODE_SCROLL_LOCK` | 116 |
| `KEYCODE_META_LEFT` | 117 |
| `KEYCODE_META_RIGHT` | 118 |
| `KEYCODE_FUNCTION` | 119 |
| `KEYCODE_SYSRQ` | 120 |
| `KEYCODE_BREAK` | 121 |
| `KEYCODE_MOVE_HOME` | 122 |
| `KEYCODE_MOVE_END` | 123 |
| `KEYCODE_INSERT` | 124 |
| `KEYCODE_FORWARD` | 125 |
| `KEYCODE_MEDIA_PLAY` | 126 |
| `KEYCODE_MEDIA_PAUSE` | 127 |
| `KEYCODE_MEDIA_CLOSE` | 128 |
| `KEYCODE_MEDIA_EJECT` | 129 |
| `KEYCODE_MEDIA_RECORD` | 130 |
| `KEYCODE_F1` | 131 |
| `KEYCODE_F2` | 132 |
| `KEYCODE_F3` | 133 |
| `KEYCODE_F4` | 134 |
| `KEYCODE_F5` | 135 |
| `KEYCODE_F6` | 136 |
| `KEYCODE_F7` | 137 |
| `KEYCODE_F8` | 138 |
| `KEYCODE_F9` | 139 |
| `KEYCODE_F10` | 140 |
| `KEYCODE_F11` | 141 |
| `KEYCODE_F12` | 142 |
| `KEYCODE_NUM_LOCK` | 143 |
| `KEYCODE_NUMPAD_0` | 144 |
| `KEYCODE_NUMPAD_1` | 145 |
| `KEYCODE_NUMPAD_2` | 146 |
| `KEYCODE_NUMPAD_3` | 147 |
| `KEYCODE_NUMPAD_4` | 148 |
| `KEYCODE_NUMPAD_5` | 149 |
| `KEYCODE_NUMPAD_6` | 150 |
| `KEYCODE_NUMPAD_7` | 151 |
| `KEYCODE_NUMPAD_8` | 152 |
| `KEYCODE_NUMPAD_9` | 153 |
| `KEYCODE_NUMPAD_DIVIDE` | 154 |
| `KEYCODE_NUMPAD_MULTIPLY` | 155 |
| `KEYCODE_NUMPAD_SUBTRACT` | 156 |
| `KEYCODE_NUMPAD_ADD` | 157 |
| `KEYCODE_NUMPAD_DOT` | 158 |
| `KEYCODE_NUMPAD_COMMA` | 159 |
| `KEYCODE_NUMPAD_ENTER` | 160 |
| `KEYCODE_NUMPAD_EQUALS` | 161 |
| `KEYCODE_NUMPAD_LEFT_PAREN` | 162 |
| `KEYCODE_NUMPAD_RIGHT_PAREN` | 163 |
| `KEYCODE_VOLUME_MUTE` | 164 |
| `KEYCODE_INFO` | 165 |
| `KEYCODE_CHANNEL_UP` | 166 |
| `KEYCODE_CHANNEL_DOWN` | 167 |
| `KEYCODE_ZOOM_IN` | 168 |
| `KEYCODE_ZOOM_OUT` | 169 |
| `KEYCODE_TV` | 170 |
| `KEYCODE_WINDOW` | 171 |
| `KEYCODE_GUIDE` | 172 |
| `KEYCODE_DVR` | 173 |
| `KEYCODE_BOOKMARK` | 174 |
| `KEYCODE_CAPTIONS` | 175 |
| `KEYCODE_SETTINGS` | 176 |
| `KEYCODE_TV_POWER` | 177 |
| `KEYCODE_TV_INPUT` | 178 |
| `KEYCODE_STB_POWER` | 179 |
| `KEYCODE_STB_INPUT` | 180 |
| `KEYCODE_AVR_POWER` | 181 |
| `KEYCODE_AVR_INPUT` | 182 |
| `KEYCODE_PROG_GRED` | 183 |
| `KEYCODE_PROG_GREEN` | 184 |
| `KEYCODE_PROG_YELLOW` | 185 |
| `KEYCODE_PROG_BLUE` | 186 |
| `KEYCODE_APP_SWITCH` | 187 |
| `KEYCODE_BUTTON_1` | 188 |
| `KEYCODE_BUTTON_2` | 189 |
| `KEYCODE_BUTTON_3` | 190 |
| `KEYCODE_BUTTON_4` | 191 |
| `KEYCODE_BUTTON_5` | 192 |
| `KEYCODE_BUTTON_6` | 193 |
| `KEYCODE_BUTTON_7` | 194 |
| `KEYCODE_BUTTON_8` | 195 |
| `KEYCODE_BUTTON_9` | 196 |
| `KEYCODE_BUTTON_10` | 197 |
| `KEYCODE_BUTTON_11` | 198 |
| `KEYCODE_BUTTON_12` | 199 |
| `KEYCODE_BUTTON_13` | 200 |
| `KEYCODE_BUTTON_14` | 201 |
| `KEYCODE_BUTTON_15` | 202 |
| `KEYCODE_BUTTON_16` | 203 |
| `KEYCODE_LANGUAGE_SWITCH` | 204 |
| `KEYCODE_MANNER_MODE` | 205 |
| `KEYCODE_3D_MODE` | 206 |
| `KEYCODE_CONTACTS` | 207 |
| `KEYCODE_CALENDAR` | 208 |
| `KEYCODE_MUSIC` | 209 |
| `KEYCODE_CALCULATOR` | 210 |
| `KEYCODE_ZENKAKU_HANKAKU` | 211 |
| `KEYCODE_EISU` | 212 |
| `KEYCODE_MUHENKAN` | 213 |
| `KEYCODE_HENKAN` | 214 |
| `KEYCODE_KATAKANA_HIRAGANA` | 215 |
| `KEYCODE_YEN` | 216 |
| `KEYCODE_RO` | 217 |
| `KEYCODE_KANA` | 218 |
| `KEYCODE_ASSIST` | 219 |
| `KEYCODE_BRIGHTNESS_DOWN` | 220 |
| `KEYCODE_BRIGHTNESS_UP` | 221 |
| `KEYCODE_MEDIA_AUDIO_TRACK` | 222 |
| `KEYCODE_MEDIA_SLEEP` | 223 |
| `KEYCODE_MEDIA_WAKEUP` | 224 |
| `KEYCODE_PAIRING` | 225 |
| `KEYCODE_MEDIA_TOP_MENU` | 226 |
| `KEYCODE_11` | 227 |
| `KEYCODE_12` | 228 |
| `KEYCODE_LAST_CHANNEL` | 229 |
| `KEYCODE_TV_DATA_SERVICE` | 230 |
| `KEYCODE_VOICE_ASSIST` | 231 |
| `KEYCODE_TV_RADIO_SERVICE` | 232 |
| `KEYCODE_TV_TELETEXT` | 233 |
| `KEYCODE_TV_NUMBER_ENTRY` | 234 |
| `KEYCODE_TV_TERRESTRIAL_ANALOG` | 235 |
| `KEYCODE_TV_TERRESTRIAL_DIGITAL` | 236 |
| `KEYCODE_TV_SATELLITE` | 237 |
| `KEYCODE_TV_SATELLITE_BS` | 238 |
| `KEYCODE_TV_SATELLITE_CS` | 239 |
| `KEYCODE_TV_SATELLITE_SERVICE` | 240 |
| `KEYCODE_TV_NETWORK` | 241 |
| `KEYCODE_TV_ANTENNA_CABLE` | 242 |
| `KEYCODE_TV_INPUT_HDMI_1` | 243 |
| `KEYCODE_TV_INPUT_HDMI_2` | 244 |
| `KEYCODE_TV_INPUT_HDMI_3` | 245 |
| `KEYCODE_TV_INPUT_HDMI_4` | 246 |
| `KEYCODE_TV_INPUT_COMPOSITE_1` | 247 |
| `KEYCODE_TV_INPUT_COMPOSITE_2` | 248 |
| `KEYCODE_TV_INPUT_COMPONENT_1` | 249 |
| `KEYCODE_TV_INPUT_COMPONENT_2` | 250 |
| `KEYCODE_TV_INPUT_VGA_1` | 251 |
| `KEYCODE_TV_AUDIO_DESCRIPTION` | 252 |
| `KEYCODE_TV_AUDIO_DESCRIPTION_MIX_UP` | 253 |
| `KEYCODE_TV_AUDIO_DESCRIPTION_MIX_DOWN` | 254 |
| `KEYCODE_TV_ZOOM_MODE` | 255 |
| `KEYCODE_TV_CONTENTS_MENU` | 256 |
| `KEYCODE_TV_MEDIA_CONTEXT_MENU` | 257 |
| `KEYCODE_TV_TIMER_PROGRAMMING` | 258 |
| `KEYCODE_HELP` | 259 |
| `KEYCODE_NAVIGATE_PREVIOUS` | 260 |
| `KEYCODE_NAVIGATE_NEXT` | 261 |
| `KEYCODE_NAVIGATE_IN` | 262 |
| `KEYCODE_NAVIGATE_OUT` | 263 |
| `KEYCODE_STEM_PRIMARY` | 264 |
| `KEYCODE_STEM_1` | 265 |
| `KEYCODE_STEM_2` | 266 |
| `KEYCODE_STEM_3` | 267 |
| `KEYCODE_DPAD_UP_LEFT` | 268 |
| `KEYCODE_DPAD_DOWN_LEFT` | 269 |
| `KEYCODE_DPAD_UP_RIGHT` | 270 |
| `KEYCODE_DPAD_DOWN_RIGHT` | 271 |
| `KEYCODE_MEDIA_SKIP_FORWARD` | 272 |
| `KEYCODE_MEDIA_SKIP_BACKWARD` | 273 |
| `KEYCODE_MEDIA_STEP_FORWARD` | 274 |
| `KEYCODE_MEDIA_STEP_BACKWARD` | 275 |
| `KEYCODE_SOFT_SLEEP` | 276 |
| `KEYCODE_CUT` | 277 |
| `KEYCODE_COPY` | 278 |
| `KEYCODE_PASTE` | 279 |
| `KEYCODE_SYSTEM_NAVIGATION_UP` | 280 |
| `KEYCODE_SYSTEM_NAVIGATION_DOWN` | 281 |
| `KEYCODE_SYSTEM_NAVIGATION_LEFT` | 282 |
| `KEYCODE_SYSTEM_NAVIGATION_RIGHT` | 283 |
| `KEYCODE_ALL_APPS` | 284 |
| `KEYCODE_REFRESH` | 285 |
| `KEYCODE_THUMBS_UP` | 286 |
| `KEYCODE_THUMBS_DOWN` | 287 |
| `KEYCODE_PROFILE_SWITCH` | 288 |
| `KEYCODE_VIDEO_APP_1` | 289 |
| `KEYCODE_VIDEO_APP_2` | 290 |
| `KEYCODE_VIDEO_APP_3` | 291 |
| `KEYCODE_VIDEO_APP_4` | 292 |
| `KEYCODE_VIDEO_APP_5` | 293 |
| `KEYCODE_VIDEO_APP_6` | 294 |
| `KEYCODE_VIDEO_APP_7` | 295 |
| `KEYCODE_VIDEO_APP_8` | 296 |
| `KEYCODE_FEATURED_APP_1` | 297 |
| `KEYCODE_FEATURED_APP_2` | 298 |
| `KEYCODE_FEATURED_APP_3` | 299 |
| `KEYCODE_FEATURED_APP_4` | 300 |
| `KEYCODE_DEMO_APP_1` | 301 |
| `KEYCODE_DEMO_APP_2` | 302 |
| `KEYCODE_DEMO_APP_3` | 303 |
| `KEYCODE_DEMO_APP_4` | 304 |
| `KEYCODE_KEYBOARD_BACKLIGHT_DOWN` | 305 |
| `KEYCODE_KEYBOARD_BACKLIGHT_UP` | 306 |
| `KEYCODE_KEYBOARD_BACKLIGHT_TOGGLE` | 307 |
| `KEYCODE_STYLUS_BUTTON_PRIMARY` | 308 |
| `KEYCODE_STYLUS_BUTTON_SECONDARY` | 309 |
| `KEYCODE_STYLUS_BUTTON_TERTIARY` | 310 |
| `KEYCODE_STYLUS_BUTTON_TAIL` | 311 |
| `KEYCODE_RECENT_APPS` | 312 |
| `KEYCODE_MACRO_1` | 313 |
| `KEYCODE_MACRO_2` | 314 |
| `KEYCODE_MACRO_3` | 315 |
| `KEYCODE_MACRO_4` | 316 |
| `KEYCODE_EMOJI_PICKER` | 317 |
| `KEYCODE_SCREENSHOT` | 318 |


#### `android:outlineProvider`  — enum（只能取其一）


ViewOutlineProvider used to determine the View's Outline.


| 取值 | 常量值 |
|------|--------|
| `background` | 0 |
| `none` | 1 |
| `bounds` | 2 |
| `paddedBounds` | 3 |


#### `android:overScrollMode`  — enum（只能取其一）


Defines over-scrolling behavior. This property is used only if the View is scrollable. Over-scrolling is the ability for the user to receive feedback when attempting to scroll beyond meaningful content.


| 取值 | 常量值 |
|------|--------|
| `always` | 0 |
| `ifContentScrolls` | 1 |
| `never` | 2 |


#### `android:paddingMode`  — enum（只能取其一）


Indicates how layer padding should affect the bounds of subsequent layers. The default padding mode value is nest.


| 取值 | 常量值 |
|------|--------|
| `nest` | 0 |
| `stack` | 1 |


#### `android:persistentDrawingCache`  — flag（可用 `|` 组合）


Defines the persistence of the drawing cache. The drawing cache might be enabled by a ViewGroup for all its children in specific situations (for instance during a scrolling.) This property lets you persist the cache in memory after its initial usage. Persisting the cache consumes more memory but may prevent frequent garbage collection if the cache is created over and over again. By default the persistence is set to scrolling. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11.


| 取值 | 位值 |
|------|------|
| `none` | 0x0 |
| `animation` | 0x1 |
| `scrolling` | 0x2 |
| `all` | 0x3 |


#### `android:pointerIcon`  — enum（只能取其一）


| 取值 | 常量值 |
|------|--------|
| `none` | 0 |
| `arrow` | 1000 |
| `context_menu` | 1001 |
| `hand` | 1002 |
| `help` | 1003 |
| `wait` | 1004 |
| `cell` | 1006 |
| `crosshair` | 1007 |
| `text` | 1008 |
| `vertical_text` | 1009 |
| `alias` | 1010 |
| `copy` | 1011 |
| `no_drop` | 1012 |
| `all_scroll` | 1013 |
| `horizontal_double_arrow` | 1014 |
| `vertical_double_arrow` | 1015 |
| `top_right_diagonal_double_arrow` | 1016 |
| `top_left_diagonal_double_arrow` | 1017 |
| `zoom_in` | 1018 |
| `zoom_out` | 1019 |
| `grab` | 1020 |
| `grabbing` | 1021 |
| `handwriting` | 1022 |


#### `android:position`  — enum（只能取其一）


Position of section header preview.


| 取值 | 常量值 |
|------|--------|
| `floating` | 0 |
| `atThumb` | 1 |
| `aboveThumb` | 2 |


#### `android:progressBackgroundTintMode`  — enum（只能取其一）


Blending mode used to apply the progress indicator background tint.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |
| `add` | 16 |


#### `android:progressTintMode`  — enum（只能取其一）


Blending mode used to apply the progress indicator tint.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |
| `add` | 16 |


#### `android:quickContactWindowSize`  — enum（只能取其一）


| 取值 | 常量值 |
|------|--------|
| `modeSmall` | 1 |
| `modeMedium` | 2 |
| `modeLarge` | 3 |


#### `android:relativeTimeDisambiguationText`  — flag（可用 `|` 组合）


For relative times, controls what kinds of times get disambiguation text. The default value is "future". Does nothing if showRelative=false.


| 取值 | 位值 |
|------|------|
| `past` | 0x01 |
| `future` | 0x02 |


#### `android:relativeTimeUnitDisplayLength`  — enum（只能取其一）


For relative times, sets the length of the time unit displayed (minutes, hours, etc.). Does nothing if showRelative=false.


| 取值 | 常量值 |
|------|--------|
| `shortest` | 0 |
| `medium` | 1 |


#### `android:repeatCount`  — enum（只能取其一）


Replace the loop count in the encoded data. A repeat count of 0 means that the animation will play once, regardless of the number of times specified in the encoded data. Setting this to infinite (-1) will result in the animation repeating as long as it is displayed (once start() is called).


| 取值 | 常量值 |
|------|--------|
| `infinite` | -1 |


#### `android:repeatMode`  — enum（只能取其一）


Defines the animation behavior when it reaches the end and the repeat count is greater than 0 or infinite. The default value is restart.


| 取值 | 常量值 |
|------|--------|
| `restart` | 1 |
| `reverse` | 2 |


#### `android:requiresFadingEdge`  — flag（可用 `|` 组合）


Defines which edges should be faded on scrolling.


| 取值 | 位值 |
|------|------|
| `none` | 0x00000000 |
| `horizontal` | 0x00001000 |
| `vertical` | 0x00002000 |


#### `android:resizeMode`  — flag（可用 `|` 组合）


Optional parameter which indicates if and how this widget can be resized. Supports combined values using \| operator.


| 取值 | 位值 |
|------|------|
| `none` | 0x0 |
| `horizontal` | 0x1 |
| `vertical` | 0x2 |


#### `android:restrictionType`  — enum（只能取其一）


| 取值 | 常量值 |
|------|--------|
| `hidden` | 0 |
| `bool` | 1 |
| `choice` | 2 |
| `multi-select` | 4 |
| `integer` | 5 |
| `string` | 6 |
| `bundle` | 7 |
| `bundle_array` | 8 |


#### `android:ringtoneType`  — flag（可用 `|` 组合）


Which ringtone type(s) to show in the picker.


| 取值 | 位值 |
|------|------|
| `ringtone` | 1 |
| `notification` | 2 |
| `alarm` | 4 |
| `all` | 7 |


#### `android:rowEdgeFlags`  — flag（可用 `|` 组合）


Row edge flags. [已废弃] Copy this definition into your own application project.


| 取值 | 位值 |
|------|------|
| `top` | 4 |
| `bottom` | 8 |


#### `android:scaleGravity`  — flag（可用 `|` 组合）


Specifies where the drawable is positioned after scaling. The default value is left.


| 取值 | 位值 |
|------|------|
| `top` | 0x30 |
| `bottom` | 0x50 |
| `left` | 0x03 |
| `right` | 0x05 |
| `center_vertical` | 0x10 |
| `fill_vertical` | 0x70 |
| `center_horizontal` | 0x01 |
| `fill_horizontal` | 0x07 |
| `center` | 0x11 |
| `fill` | 0x77 |
| `clip_vertical` | 0x80 |
| `clip_horizontal` | 0x08 |
| `start` | 0x00800003 |
| `end` | 0x00800005 |


#### `android:scrollCaptureHint`  — flag（可用 `|` 组合）


Hints the Android System whether the this View should be considered a scroll capture target.


| 取值 | 位值 |
|------|------|
| `auto` | 0 |
| `include` | 0x1 |
| `exclude` | 0x2 |
| `excludeDescendants` | 0x4 |


#### `android:scrollIndicators`  — flag（可用 `|` 组合）


Defines which scroll indicators should be displayed when the view can be scrolled. Multiple values may be combined using logical OR, for example "top\|bottom".


| 取值 | 位值 |
|------|------|
| `none` | 0x00 |
| `top` | 0x01 |
| `bottom` | 0x02 |
| `left` | 0x04 |
| `right` | 0x08 |
| `start` | 0x10 |
| `end` | 0x20 |


#### `android:scrollbarStyle`  — enum（只能取其一）


Controls the scrollbar style and position. The scrollbars can be overlaid or inset. When inset, they add to the padding of the view. And the scrollbars can be drawn inside the padding area or on the edge of the view. For example, if a view has a background drawable and you want to draw the scrollbars inside the padding specified by the drawable, you can use insideOverlay or insideInset. If you want them to appear at the edge of the view, ignoring the padding, then you can use outsideOverlay or outsideInset.


| 取值 | 常量值 |
|------|--------|
| `insideOverlay` | 0x0 |
| `insideInset` | 0x01000000 |
| `outsideOverlay` | 0x02000000 |
| `outsideInset` | 0x03000000 |


#### `android:scrollbars`  — flag（可用 `|` 组合）


Defines which scrollbars should be displayed on scrolling or not.


| 取值 | 位值 |
|------|------|
| `none` | 0x00000000 |
| `horizontal` | 0x00000100 |
| `vertical` | 0x00000200 |


#### `android:searchKeyphraseRecognitionFlags`  — flag（可用 `|` 组合）


Flags for supported recognition modes. @hide


| 取值 | 位值 |
|------|------|
| `none` | 0 |
| `voiceTrigger` | 0x1 |
| `userIdentification` | 0x2 |


#### `android:searchMode`  — flag（可用 `|` 组合）


Additional features are controlled by mode bits in this field. Omitting this field, or setting to zero, provides default behavior. *Optional attribute.*


| 取值 | 位值 |
|------|------|
| `showSearchLabelAsBadge` | 0x04 |
| `showSearchIconAsBadge` | 0x08 |
| `queryRewriteFromData` | 0x10 |
| `queryRewriteFromText` | 0x20 |


#### `android:secondaryProgressTintMode`  — enum（只能取其一）


Blending mode used to apply the secondary progress indicator tint.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |
| `add` | 16 |


#### `android:shape`  — enum（只能取其一）


Indicates what shape to fill with a gradient.


| 取值 | 常量值 |
|------|--------|
| `rectangle` | 0 |
| `oval` | 1 |
| `line` | 2 |
| `ring` | 3 |


#### `android:showAsAction`  — flag（可用 `|` 组合）


How this item should display in the Action Bar, if present.


| 取值 | 位值 |
|------|------|
| `never` | 0 |
| `ifRoom` | 1 |
| `always` | 2 |
| `withText` | 4 |
| `collapseActionView` | 8 |


#### `android:showDividers`  — flag（可用 `|` 组合）


Setting for which dividers to show.


| 取值 | 位值 |
|------|------|
| `none` | 0 |
| `beginning` | 1 |
| `middle` | 2 |
| `end` | 4 |


#### `android:slideEdge`  — enum（只能取其一）


| 取值 | 常量值 |
|------|--------|
| `left` | 0x03 |
| `top` | 0x30 |
| `right` | 0x05 |
| `bottom` | 0x50 |
| `start` | 0x00800003 |
| `end` | 0x00800005 |


#### `android:spinnerMode`  — enum（只能取其一）


Display mode for spinner options.


| 取值 | 常量值 |
|------|--------|
| `dialog` | 0 |
| `dropdown` | 1 |


#### `android:streamType`  — enum（只能取其一）


Different audio stream types.


| 取值 | 常量值 |
|------|--------|
| `voice` | 0 |
| `system` | 1 |
| `ring` | 2 |
| `music` | 3 |
| `alarm` | 4 |


#### `android:stretchMode`  — enum（只能取其一）


Defines how columns should stretch to fill the available empty space, if any.


| 取值 | 常量值 |
|------|--------|
| `none` | 0 |
| `spacingWidth` | 1 |
| `columnWidth` | 2 |
| `spacingWidthUniform` | 3 |


#### `android:strokeLineCap`  — enum（只能取其一）


sets the linecap for a stroked path.


| 取值 | 常量值 |
|------|--------|
| `butt` | 0 |
| `round` | 1 |
| `square` | 2 |


#### `android:strokeLineJoin`  — enum（只能取其一）


sets the lineJoin for a stroked path.


| 取值 | 常量值 |
|------|--------|
| `miter` | 0 |
| `round` | 1 |
| `bevel` | 2 |


#### `android:textDirection`  — enum（只能取其一）


Defines the direction of the text.


| 取值 | 常量值 |
|------|--------|
| `inherit` | 0 |
| `firstStrong` | 1 |
| `anyRtl` | 2 |
| `ltr` | 3 |
| `rtl` | 4 |
| `locale` | 5 |
| `firstStrongLtr` | 6 |
| `firstStrongRtl` | 7 |


#### `android:textStyle`  — flag（可用 `|` 组合）


Default text typeface style.


| 取值 | 位值 |
|------|------|
| `normal` | 0 |
| `bold` | 1 |
| `italic` | 2 |


#### `android:thumbPosition`  — enum（只能取其一）


Position of thumb in relation to the track.


| 取值 | 常量值 |
|------|--------|
| `midpoint` | 0 |
| `inside` | 1 |


#### `android:thumbTintMode`  — enum（只能取其一）


Blending mode used to apply the thumb tint.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |
| `add` | 16 |


#### `android:tickMarkTintMode`  — enum（只能取其一）


Blending mode used to apply the tick mark tint.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |
| `add` | 16 |


#### `android:tileMode`  — enum（只能取其一）


Defines the tile mode. When the tile mode is enabled, the bitmap is repeated. Gravity is ignored when the tile mode is enabled. Default value is "disabled".


| 取值 | 常量值 |
|------|--------|
| `disabled` | -1 |
| `clamp` | 0 |
| `repeat` | 1 |
| `mirror` | 2 |


#### `android:tileModeX`  — enum（只能取其一）


Defines the horizontal tile mode. When the tile mode is enabled, the bitmap is repeated. Gravity is ignored when the tile mode is enabled. Default value is "disabled".


| 取值 | 常量值 |
|------|--------|
| `disabled` | -1 |
| `clamp` | 0 |
| `repeat` | 1 |
| `mirror` | 2 |


#### `android:tileModeY`  — enum（只能取其一）


Defines the vertical tile mode. When the tile mode is enabled, the bitmap is repeated. Gravity is ignored when the tile mode is enabled. Default value is "disabled".


| 取值 | 常量值 |
|------|--------|
| `disabled` | -1 |
| `clamp` | 0 |
| `repeat` | 1 |
| `mirror` | 2 |


#### `android:timePickerMode`  — enum（只能取其一）


Defines the look of the widget. Prior to the L release, the only choice was spinner. As of L, with the Material theme selected, the default layout is clock, but this attribute can be used to force spinner to be used instead.


| 取值 | 常量值 |
|------|--------|
| `spinner` | 1 |
| `clock` | 2 |


#### `android:tintMode`  — enum（只能取其一）


Blending mode used to apply the image tint.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |
| `add` | 16 |


#### `android:trackTintMode`  — enum（只能取其一）


Blending mode used to apply the track tint.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |
| `add` | 16 |


#### `android:transcriptMode`  — enum（只能取其一）


Sets the transcript mode for the list. In transcript mode, the list scrolls to the bottom to make new items visible when they are added.


| 取值 | 常量值 |
|------|--------|
| `disabled` | 0 |
| `normal` | 1 |
| `alwaysScroll` | 2 |


#### `android:transitionOrdering`  — enum（只能取其一）


| 取值 | 常量值 |
|------|--------|
| `together` | 0 |
| `sequential` | 1 |


#### `android:transitionVisibilityMode`  — flag（可用 `|` 组合）


Changes whether the transition supports appearing and/or disappearing Views. Corresponds to android.transition.Visibility#setMode(int).


| 取值 | 位值 |
|------|------|
| `mode_in` | 1 |
| `mode_out` | 2 |


#### `android:type`  — enum（只能取其一）


Type of gradient. The default type is linear.


| 取值 | 常量值 |
|------|--------|
| `linear` | 0 |
| `radial` | 1 |
| `sweep` | 2 |


#### `android:typeface`  — enum（只能取其一）


Default text typeface.


| 取值 | 常量值 |
|------|--------|
| `normal` | 0 |
| `sans` | 1 |
| `serif` | 2 |
| `monospace` | 3 |


#### `android:valueType`  — enum（只能取其一）


The type of valueFrom and valueTo.


| 取值 | 常量值 |
|------|--------|
| `floatType` | 0 |
| `intType` | 1 |
| `pathType` | 2 |
| `colorType` | 3 |


#### `android:verticalScrollbarPosition`  — enum（只能取其一）


Determines which side the vertical scroll bar should be placed on.


| 取值 | 常量值 |
|------|--------|
| `defaultPosition` | 0 |
| `left` | 1 |
| `right` | 2 |


#### `android:viewType`  — enum（只能取其一）


| 取值 | 常量值 |
|------|--------|
| `surfaceView` | 0 |
| `textureView` | 1 |


#### `android:voiceSearchMode`  — flag（可用 `|` 组合）


Voice search features are controlled by mode bits in this field. Omitting this field, or setting to zero, provides default behavior. If showVoiceSearchButton is set, then launchWebSearch or launchRecognizer must also be set. *Optional attribute.*


| 取值 | 位值 |
|------|------|
| `showVoiceSearchButton` | 0x01 |
| `launchWebSearch` | 0x02 |
| `launchRecognizer` | 0x04 |


#### `android:widgetCategory`  — flag（可用 `|` 组合）


Optional parameter which indicates where this widget can be shown, ie. home screen, keyguard, search bar or any combination thereof. Supports combined values using \| operator.


| 取值 | 位值 |
|------|------|
| `home_screen` | 0x1 |
| `keyguard` | 0x2 |
| `searchbox` | 0x4 |
| `not_keyguard` | 0x8 |


#### `android:widgetFeatures`  — flag（可用 `|` 组合）


Flags indicating various features supported by the widget. These are hints to the widget host, and do not actually change the behavior of the widget.


| 取值 | 位值 |
|------|------|
| `reconfigurable` | 0x1 |
| `hide_from_picker` | 0x2 |
| `configuration_optional` | 0x4 |


#### `android:windowLayoutInDisplayCutoutMode`  — enum（只能取其一）


Controls how the window is laid out if there is a `DisplayCutout`. Defaults to `default`. But if the window fills the screen, and it belongs to an app targeting android.os.Build.VERSION_CODES#VANILLA_ICE_CREAM VANILLA_ICE_CREAM or above, the behavior will be the same as specifying `always` regardless. See also android.view.WindowManager.LayoutParams#layoutInDisplayCutoutMode WindowManager.LayoutParams.layoutInDisplayCutoutMode, android.view.WindowManager.LayoutParams#LAYOUT_IN_DISPLAY_CUTOUT_MODE_DEFAULT, android.view.WindowManager.LayoutParams#LAYOUT_IN_DISPLAY_CUTOUT_MODE_SHORT_EDGES, android.view.WindowManager.LayoutParams#LAYOUT_IN_DISPLAY_CUTOUT_MODE_NEVER, and android.view.DisplayCutout DisplayCutout


| 取值 | 常量值 |
|------|--------|
| `default` | 0 |
| `shortEdges` | 1 |
| `never` | 2 |
| `always` | 3 |


#### `android:windowSoftInputMode`  — flag（可用 `|` 组合）


Defines the default soft input state that this window would like when it is displayed. Corresponds to android.view.WindowManager.LayoutParams#softInputMode.


| 取值 | 位值 |
|------|------|
| `stateUnspecified` | 0 |
| `stateUnchanged` | 1 |
| `stateHidden` | 2 |
| `stateAlwaysHidden` | 3 |
| `stateVisible` | 4 |
| `stateAlwaysVisible` | 5 |
| `adjustUnspecified` | 0x00 |
| `adjustResize` | 0x10 |
| `adjustPan` | 0x20 |
| `adjustNothing` | 0x30 |


#### `android:windowSplashScreenBehavior`  — enum（只能取其一）


Specify whether this application always wants the icon to be displayed on the splash screen.


| 取值 | 常量值 |
|------|--------|
| `default` | 0 |
| `icon_preferred` | 1 |


#### `android:zAdjustment`  — enum（只能取其一）


Allows for an adjustment of the Z ordering of the content being animated for the duration of the animation. The default value is normal.


| 取值 | 常量值 |
|------|--------|
| `normal` | 0 |
| `top` | 1 |
| `bottom` | -1 |


---


## 4. 完整属性字典（全部 1728 个）


> `android:` 命名空间下所有属性的完整清单，按字母序。「可选值」列列出该属性支持的 enum / flag 取值。


### #


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:__removed0` | boolean |  |  |
| `android:__removed1` | reference |  |  |
| `android:__removed2` | boolean |  |  |
| `android:__removed3` |  |  | Removed View attributes without a specified format (b/131100106) |
| `android:__removed4` |  |  |  |
| `android:__removed5` |  |  |  |
| `android:__removed6` |  |  |  |


### A


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:absListViewStyle` | reference |  | Default AbsListView style. |
| `android:accessibilityDataSensitive` | integer | auto / yes / no | Describes whether this view should allow interactions from AccessibilityServices only if the service sets the isAccessibilityTool property. |
| `android:accessibilityEventTypes` | flag | typeViewClicked / typeViewLongClicked / typeViewSelected / typeViewFocused / typeViewTextChanged / typeWindowStateChanged / typeNotificationStateChanged / typeViewHoverEnter / typeViewHoverExit / typeTouchExplorationGestureStart / typeTouchExplorationGestureEnd / typeWindowContentChanged / typeViewScrolled / typeViewTextSelectionChanged / typeAnnouncement / typeViewAccessibilityFocused / typeViewAccessibilityFocusCleared / typeViewTextTraversedAtMovementGranularity / typeGestureDetectionStart / typeGestureDetectionEnd / typeTouchInteractionStart / typeTouchInteractionEnd / typeWindowsChanged / typeContextClicked / typeAssistReadingContext / typeAllMask | The event types this service would like to receive as specified in android.view.accessibility.AccessibilityEvent. This setting can be changed at runtime by calling android.accessibilityservice.AccessibilityService#setServiceInfo(android.accessibilityservice.AccessibilityServiceInfo) android.accessibilityservice.AccessibilityService.setServiceInfo(android.accessibilityservice.AccessibilityServiceInfo). |
| `android:accessibilityFeedbackType` | flag | feedbackSpoken / feedbackHaptic / feedbackAudible / feedbackVisual / feedbackGeneric / feedbackAllMask | The feedback types this service provides as specified in android.accessibilityservice.AccessibilityServiceInfo. This setting can be changed at runtime by calling android.accessibilityservice.AccessibilityService#setServiceInfo(android.accessibilityservice.AccessibilityServiceInfo) android.accessibilityservice.AccessibilityService.setServiceInfo(android.accessibilityservice.AccessibilityServiceInfo). |
| `android:accessibilityFlags` | flag | flagDefault / flagIncludeNotImportantViews / flagRequestTouchExplorationMode / flagRequestEnhancedWebAccessibility / flagReportViewIds / flagRequestFilterKeyEvents / flagRetrieveInteractiveWindows / flagEnableAccessibilityVolume / flagRequestAccessibilityButton / flagRequestFingerprintGestures / flagRequestShortcutWarningDialogSpokenFeedback / flagServiceHandlesDoubleTap / flagRequestMultiFingerGestures / flagSendMotionEvents / flagInputMethodEditor | Additional flags as specified in android.accessibilityservice.AccessibilityServiceInfo. This setting can be changed at runtime by calling android.accessibilityservice.AccessibilityService#setServiceInfo(android.accessibilityservice.AccessibilityServiceInfo) android.accessibilityservice.AccessibilityService.setServiceInfo(android.accessibilityservice.AccessibilityServiceInfo). |
| `android:accessibilityFocusedDrawable` | reference |  | The drawable for accessibility focused views. |
| `android:accessibilityHeading` | boolean |  | Whether or not this view is a heading for accessibility purposes. |
| `android:accessibilityLiveRegion` | integer | none / polite / assertive | Indicates to accessibility services whether the user should be notified when this view changes. |
| `android:accessibilityPaneTitle` | string |  | The title this view should present to accessibility as a pane title. See android.view.View#setAccessibilityPaneTitle(CharSequence) |
| `android:accessibilityTraversalAfter` | integer |  | Sets the id of a view that screen readers are requested to visit before this view. Requests that a screen-reader visits the content of the other view before the content of this one. This does nothing if either view is not important for accessibility. android.view.View#setAccessibilityTraversalAfter(int) |
| `android:accessibilityTraversalBefore` | integer |  | Sets the id of a view that screen readers are requested to visit after this view. Requests that a screen-reader visits the content of this view before the content of the one it precedes. This does nothing if either view is not important for accessibility. android.view.View#setAccessibilityTraversalBefore(int) |
| `android:accountPreferences` | reference |  | A preferences.xml file for authenticator-specific settings. |
| `android:accountType` | string |  | The account type this authenticator handles. |
| `android:actionBarDivider` | reference |  | Custom divider drawable to use for elements in the action bar. |
| `android:actionBarItemBackground` | reference |  | Custom item state list drawable background for action bar items. |
| `android:actionBarPopupTheme` | reference |  | Reference to a theme that should be used to inflate popups shown by widgets in the action bar. |
| `android:actionBarSize` | dimension | wrap_content | Size of the Action Bar, including the contextual bar used to present Action Modes. |
| `android:actionBarSplitStyle` | reference |  | Reference to a style for the split Action Bar. This style controls the split component that holds the menu/action buttons. actionBarStyle is still used for the primary bar. |
| `android:actionBarStyle` | reference |  | Reference to a style for the Action Bar. |
| `android:actionBarTabBarStyle` | reference |  | Reference to a style for the Action Bar Tab Bar. |
| `android:actionBarTabStyle` | reference |  | Default style for tabs within an action bar. |
| `android:actionBarTabTextStyle` | reference |  | Reference to a style for the Action Bar Tab text. |
| `android:actionBarTheme` | reference |  | Reference to a theme that should be used to inflate the action bar. This will be inherited by any widget inflated into the action bar. |
| `android:actionBarWidgetTheme` | reference |  | Reference to a theme that should be used to inflate widgets and layouts destined for the action bar. Most of the time this will be a reference to the current theme, but when the action bar has a significantly different contrast profile than the rest of the activity the difference can become important. If this is set to @null the current theme will be used. |
| `android:actionButtonStyle` | reference |  | Default action button style. |
| `android:actionDropDownStyle` | reference |  | Default ActionBar dropdown style. |
| `android:actionLayout` | reference |  | An optional layout to be used as an action view. See android.view.MenuItem#setActionView(android.view.View) for more info. |
| `android:actionMenuTextAppearance` | reference |  | TextAppearance style that will be applied to text that appears within action menu items. |
| `android:actionMenuTextColor` | color\|reference |  | Color for text that appears within action menu items. |
| `android:actionModeBackground` | reference |  | Background drawable to use for action mode UI. |
| `android:actionModeCloseButtonStyle` | reference |  | Reference to a style for the Action Mode close button. |
| `android:actionModeCloseDrawable` | reference |  | Drawable to use for the close action mode button. |
| `android:actionModeCopyDrawable` | reference |  | Drawable to use for the Copy action button in Contextual Action Bar. |
| `android:actionModeCutDrawable` | reference |  | Drawable to use for the Cut action button in Contextual Action Bar. |
| `android:actionModeFindDrawable` | reference |  | Drawable to use for the Find action button in WebView selection action modes. |
| `android:actionModePasteDrawable` | reference |  | Drawable to use for the Paste action button in Contextual Action Bar. |
| `android:actionModePopupWindowStyle` | reference |  | PopupWindow style to use for action modes when showing as a window overlay. |
| `android:actionModeRedoDrawable` | reference |  | Drawable to use for the Redo action button in WebView selection action modes. |
| `android:actionModeSelectAllDrawable` | reference |  | Drawable to use for the Select all action button in Contextual Action Bar. |
| `android:actionModeShareDrawable` | reference |  | Drawable to use for the Share action button in WebView selection action modes. |
| `android:actionModeSplitBackground` | reference |  | Background drawable to use for action mode UI in the lower split bar. |
| `android:actionModeStyle` | reference |  | Reference to a style for the Action Mode. |
| `android:actionModeUndoDrawable` | reference |  | Drawable to use for the Undo action button in WebView selection action modes. |
| `android:actionModeWebSearchDrawable` | reference |  | Drawable to use for the Web Search action button in WebView selection action modes. |
| `android:actionOverflowButtonStyle` | reference |  | Reference to a style for Action Bar overflow buttons. |
| `android:actionOverflowMenuStyle` | reference |  | Reference to a style for the Action Bar menu. |
| `android:actionProviderClass` | string |  | The name of an optional ActionProvider class to instantiate an action view and perform operations such as default action for that menu item. See android.view.MenuItem#setActionProvider(android.view.ActionProvider) for more info. |
| `android:actionViewClass` | string |  | The name of an optional View class to instantiate and use as an action view. See android.view.MenuItem#setActionView(android.view.View) for more info. |
| `android:activatedBackgroundIndicator` | reference |  | Drawable used as a background for activated items. |
| `android:activityChooserViewStyle` | reference |  | Default ActivityChooserView style. |
| `android:activityCloseEnterAnimation` | reference |  | When closing the current activity, this is the animation that is run on the next activity (which is entering the screen). |
| `android:activityCloseExitAnimation` | reference |  | When closing the current activity, this is the animation that is run on the current activity (which is exiting the screen). |
| `android:activityOpenEnterAnimation` | reference |  | When opening a new activity, this is the animation that is run on the next activity (which is entering the screen). |
| `android:activityOpenExitAnimation` | reference |  | When opening a new activity, this is the animation that is run on the previous activity (which is exiting the screen). |
| `android:activityOpenRemoteViewsEnterAnimation` | reference |  | When opening a new activity from a RemoteViews, this is the animation that is run on the next activity (which is entering the screen). Requires config_overrideRemoteViewsActivityTransition to be true. |
| `android:adServiceTypes` | reference |  | The advertisement types that the TV ad service supports. Reference to a string array resource that describes the supported types, e.g. linear, overlay. |
| `android:addPrintersActivity` | string |  | Fully qualified class name of an activity that allows the user to manually add printers to this print service. |
| `android:addStatesFromChildren` | boolean |  | Sets whether this ViewGroup's drawable states also include its children's drawable states. This is used, for example, to make a group appear to be focused when its child EditText or button is focused. |
| `android:adjustViewBounds` | boolean |  | Set this to true if you want the ImageView to adjust its bounds to preserve the aspect ratio of its drawable. |
| `android:adjustable` | boolean |  | Attribute indicating whether the slider within this preference can be adjusted, that is pressing left/right keys when this preference is focused will move the slider accordingly (for example, inline adjustable preferences). False, if the slider within the preference is read-only and cannot be adjusted. By default, the seekbar is adjustable. |
| `android:advancedPrintOptionsActivity` | string |  | Fully qualified class name of an activity with advanced print options specific to this print service. |
| `android:alertDialogButtonGroupStyle` | reference |  |  |
| `android:alertDialogCenterButtons` | boolean |  |  |
| `android:alertDialogIcon` | reference |  | Icon drawable to use for alerts. |
| `android:alertDialogStyle` | reference |  |  |
| `android:alertDialogTheme` | reference |  | Theme to use for alert dialogs spawned from this theme. |
| `android:alignmentMode` | enum | alignBounds / alignMargins | Alignment constants. |
| `android:allContactsName` | string |  | Resource representing the term "All Contacts" (for example, "All Friends" or "All connections"). Optional (Default is "All Contacts"). |
| `android:allowClickWhenDisabled` | boolean |  | Whether or not allow clicks on disabled view. |
| `android:allowGameAngleDriver` | boolean |  | Set true to enable ANGLE. |
| `android:allowGameDownscaling` | boolean |  | Set true to allow resolution downscaling intervention. |
| `android:allowGameFpsOverride` | boolean |  | Set true to allow FPS override intervention. |
| `android:allowMassStorage` | boolean |  | true if the storage can be shared via USB mass storage. |
| `android:allowParallelSyncs` | boolean |  | Set to true to tell the SyncManager that this SyncAdapter supports multiple simultaneous syncs for the same account type and authority. Otherwise the SyncManager will be sure not to issue a start sync request to this SyncAdapter if the SyncAdapter is already syncing another account. Defaults to false. |
| `android:allowSingleTap` | boolean |  | Indicates whether the drawer can be opened/closed by a single tap on the handle. (If false, the user must drag or fling, or click using the trackball, to open/close the drawer.) Default is true. |
| `android:allowStacking` | boolean |  | Whether to automatically stack the buttons when there is not enough space to lay them out side-by-side. |
| `android:allowUndo` | boolean |  | Whether undo should be allowed for editable text. Defaults to true. |
| `android:alpha` | float |  | alpha property of the view, as a value between 0 (completely transparent) and 1 (completely opaque). |
| `android:alphabeticModifiers` | flag | META / CTRL / ALT / SHIFT / SYM / FUNCTION | The alphabetic modifier key. This is the modifier when using a keyboard with alphabetic keys. The values should be kept in sync with KeyEvent |
| `android:alphabeticShortcut` | string |  | The alphabetic shortcut key. This is the shortcut when using a keyboard with alphabetic keys. |
| `android:alwaysDrawnWithCache` | boolean |  | Defines whether the ViewGroup should always draw its children using their drawing cache or not. The default value is true. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:amPmBackgroundColor` | color |  | The background color state list for the AM/PM selectors. [已废弃] Use headerBackground instead. |
| `android:amPmTextColor` | color |  | The color for the AM/PM selectors. [已废弃] Use headerTextColor instead. |
| `android:ambientShadowAlpha` | float |  | Alpha value of the ambient shadow projected by elevated views, between 0 and 1. |
| `android:angle` | float |  | Angle of the gradient, used only with linear gradient. Must be a multiple of 45 in the range [0, 315]. |
| `android:animateFirstView` | boolean |  | Defines whether to animate the current View when the ViewAnimation is first displayed. |
| `android:animateLayoutChanges` | boolean |  | Defines whether changes in layout (caused by adding and removing items) should cause a LayoutTransition to run. When this flag is set to true, a default LayoutTransition object will be set on the ViewGroup container and default animations will run when these layout changes occur. |
| `android:animateOnClick` | boolean |  | Indicates whether the drawer should be opened/closed with an animation when the user clicks the handle. Default is true. |
| `android:animatedImageDrawable` | reference |  | Animated image of the accessibility service purpose or behavior, to help users understand how the service can help them. |
| `android:animation` | reference |  | The animation for the target path, group or vector drawable. |
| `android:animationCache` | boolean |  | Defines whether layout animations should create a drawing cache for their children. Enabling the animation cache consumes more memory and requires a longer initialization but provides better performance. The animation cache is enabled by default. |
| `android:animationDuration` | integer |  | Sets how long a transition animation should run (in milliseconds) when layout has changed. Only relevant if animation is turned on. |
| `android:animationOrder` | enum | normal / reverse / random | The order in which the animations will be started. |
| `android:animationResolution` | integer |  | Timeout between frames of animation in milliseconds. [已废弃] Not used by the framework. |
| `android:antialias` | boolean |  | Enables or disables antialiasing. Antialiasing can be used to smooth the edges of a bitmap when rotated. Default value is false. |
| `android:apduServiceBanner` | reference |  | A drawable that can be rendered in Android's system UI for representing the service. |
| `android:apiKey` | string |  | Value is a string that specifies the Maps API Key to use. |
| `android:aspect` | string |  | Aspect to use when drawing LockPatternView. Choices are "square"(default), "lock_width" or "lock_height" |
| `android:author` | reference |  | Name of the author and/or source/collection of this component, for example, Art Collection, Picasso. |
| `android:autoAdvanceViewId` | reference |  | The view id of the AppWidget subview which should be auto-advanced. by the widget's host. |
| `android:autoCompleteTextViewStyle` | reference |  | Default AutoCompleteTextView style. |
| `android:autoHandwritingEnabled` | boolean |  | Whether or not the auto handwriting initiation is enabled in this View. For a view with an active android.view.inputmethod.InputConnection, if auto handwriting initiation is enabled, stylus movement within its view boundary will automatically trigger the handwriting mode. See android.view.View#setAutoHandwritingEnabled. The default value of this flag is configurable by the device manufacturer. |
| `android:autoLink` | flag | none / web / email / phone / map / all | Controls whether links such as urls and email addresses are automatically found and converted to clickable links. The default value is "none", disabling this feature. |
| `android:autoMirrored` | boolean |  | Indicates if the drawable needs to be mirrored when its layout direction is RTL (right-to-left). See android.graphics.drawable.Drawable#setAutoMirrored. |
| `android:autoSizeMaxTextSize` | dimension |  | The maximum text size constraint to be used when auto-sizing text. |
| `android:autoSizeMinTextSize` | dimension |  | The minimum text size constraint to be used when auto-sizing text. |
| `android:autoSizePresetSizes` |  |  | Resource array of dimensions to be used in conjunction with `autoSizeTextType` set to `uniform`. Overrides `autoSizeStepGranularity` if set. |
| `android:autoSizeStepGranularity` | dimension |  | Specify the auto-size step size if `autoSizeTextType` is set to `uniform`. The default is 1px. Overwrites `autoSizePresetSizes` if set. |
| `android:autoSizeTextType` | enum | none / uniform | Specify the type of auto-size. Note that this feature is not supported by EditText, works only for TextView. |
| `android:autoStart` | boolean |  | When true, automatically start animating. |
| `android:autoText` | boolean |  | If set, specifies that this TextView has a textual input method and automatically corrects some common spelling errors. The default is "false". [已废弃] Use inputType instead. |
| `android:autoTransact` | boolean |  | Whether or not the system should automatically start a transaction when this polling loop filter matches. If not set, default value is false. @FlaggedApi("android.nfc.nfc_read_polling_loop") |
| `android:autoUrlDetect` | boolean |  | If provided and `true`, URLs entered in the search dialog while searching within this activity would be detected and treated as URLs (show a 'go' button in the keyboard and invoke the browser directly when user launches the URL instead of passing the URL to the activity). If set to `false` any URLs entered are treated as normal query text. The default value is `false`. *Optional attribute.*. |
| `android:autofillDatasetPickerMaxHeight` | reference |  | Max height of the autofill data set picker as a fraction of the screen height |
| `android:autofillDatasetPickerMaxWidth` | reference |  | Max width of the autofill data set picker as a fraction of the screen width |
| `android:autofillHints` | string\|reference |  | Describes the content of a view so that a autofill service can fill in the appropriate data. Multiple hints can be combined in a comma separated list or an array of strings to mean e.g. emailAddress or postalAddress. |
| `android:autofillSaveCustomSubtitleMaxHeight` | reference |  | Max height of the the autofill save custom subtitle as a fraction of the screen width/height |
| `android:autofilledHighlight` | reference |  | Drawable to be drawn over the view to mark it as autofilled |


### B


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:backdropColor` | color |  | Special option for window animations: whether the window's background should be used as a background to the animation. |
| `android:background` | reference\|color |  | A drawable to use as the background. This can be either a reference to a full drawable resource (such as a PNG image, 9-patch, XML state list description, etc), or a solid color such as "#ff000000" (black). |
| `android:backgroundDimAmount` | float |  | Default background dim amount when a menu, dialog, or something similar pops up. |
| `android:backgroundDimEnabled` | boolean |  | Control whether dimming behind the window is enabled. The default theme does not set this value, meaning it is based on whether the window is floating. |
| `android:backgroundLeft` | reference |  | Drawable used for the section header preview when left-aligned. |
| `android:backgroundRight` | reference |  | Drawable used for the section header preview when right-aligned. |
| `android:backgroundSplit` | reference\|color |  | Specifies a background drawable for the bottom component of a split action bar. |
| `android:backgroundStacked` | reference\|color |  | Specifies a background drawable for a second stacked row of the action bar. |
| `android:backgroundTint` | color |  | Tint to apply to the background. |
| `android:backgroundTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the background tint. |
| `android:baseline` | dimension |  | The offset of the baseline within this view. See {see android.view.View#getBaseline} for details |
| `android:baselineAlignBottom` | boolean |  | If true, the image view will be baseline aligned with based on its bottom edge. |
| `android:baselineAligned` | boolean |  | When set to false, prevents the layout from aligning its children's baselines. This attribute is particularly useful when the children use different values for gravity. The default value is true. |
| `android:baselineAlignedChildIndex` | integer |  | When a linear layout is part of another layout that is baseline aligned, it can specify which of its children to baseline align to (that is, which child TextView). |
| `android:bitmap` | reference |  | Drawable to use as the icon bitmap. |
| `android:borderBottom` | dimension |  | Padding to use at the bottom of the prefs content. |
| `android:borderLeft` | dimension |  | Padding to use at the left of the prefs content. |
| `android:borderRight` | dimension |  | Padding to use at the right of the prefs content. |
| `android:borderTop` | dimension |  | Padding to use at the top of the prefs content. |
| `android:borderlessButtonStyle` | reference |  | Style for buttons without an explicit border, often used in groups. |
| `android:bottom` | dimension |  | Amount of bottom padding inside the gradient shape. |
| `android:bottomBright` | reference\|color |  |  |
| `android:bottomDark` | reference\|color |  |  |
| `android:bottomLeftRadius` | dimension |  | Radius of the bottom left corner. |
| `android:bottomMedium` | reference\|color |  |  |
| `android:bottomOffset` | dimension |  | Extra offset for the handle at the bottom of the SlidingDrawer. |
| `android:bottomRightRadius` | dimension |  | Radius of the bottom right corner. |
| `android:breadCrumbShortTitle` | string |  | The short title for the bread crumb of this item. |
| `android:breadCrumbTitle` | string |  | The title for the bread crumb of this item. |
| `android:breakStrategy` | enum | simple / high_quality / balanced | Break strategy (control over paragraph layout). |
| `android:bufferType` | enum | normal / spannable / editable | Determines the minimum type that getText() will return. The default is "normal". Note that EditText and LogTextBox always return Editable, even if you specify something less powerful here. |
| `android:button` | reference |  | Drawable used for the button graphic (for example, checkbox and radio button). |
| `android:buttonBarButtonStyle` | reference |  | Style for buttons within button bars. |
| `android:buttonBarNegativeButtonStyle` | reference |  | Style for the "negative" buttons within button bars. |
| `android:buttonBarNeutralButtonStyle` | reference |  | Style for the "neutral" buttons within button bars. |
| `android:buttonBarPositiveButtonStyle` | reference |  | Style for the "positive" buttons within button bars. |
| `android:buttonBarStyle` | reference |  | Style for button bars. |
| `android:buttonCornerRadius` | dimension |  | Corner radius of buttons. |
| `android:buttonGravity` | flag | top / bottom |  |
| `android:buttonPanelSideLayout` | reference |  |  |
| `android:buttonStyle` | reference |  | Normal Button style. |
| `android:buttonStyleInset` | reference |  | Button style to inset into an EditText. |
| `android:buttonStyleSmall` | reference |  | Small Button style. |
| `android:buttonStyleToggle` | reference |  | ToggleButton style. |
| `android:buttonTint` | color |  | Tint to apply to the button graphic. |
| `android:buttonTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the button graphic tint. |


### C


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:cacheColorHint` | color |  | Indicates that this list will always be drawn on top of solid, single-color opaque background. This allows the list to optimize drawing. |
| `android:calendarTextColor` | color |  | The text color list of the calendar. |
| `android:calendarViewMode` | enum | holo / material | @hide Which style of calendar delegate to use. |
| `android:calendarViewShown` | boolean |  | Whether the calendar view is shown. Only valid for "spinner" mode. |
| `android:calendarViewStyle` | reference |  | The CalendarView style. |
| `android:canControlMagnification` | boolean |  | Attribute whether the accessibility service wants to be able to control display magnification. |
| `android:canPauseRecording` | boolean |  | Attribute whether the TV input service can pause recording programs. This value can be changed at runtime by calling android.media.tv.TvInputManager#updateTvInputInfo(android.media.tv.TvInputInfo) . |
| `android:canPerformGestures` | boolean |  | Attribute whether the accessibility service wants to be able to perform gestures. |
| `android:canRecord` | boolean |  | Attribute whether the TV input service can record programs. This value can be changed at runtime by calling android.media.tv.TvInputManager#updateTvInputInfo(android.media.tv.TvInputInfo). |
| `android:canRequestEnhancedWebAccessibility` | boolean |  | Attribute whether the accessibility service wants to be able to request enhanced web accessibility enhancements. [已废弃] Not used by the framework |
| `android:canRequestFilterKeyEvents` | boolean |  | Attribute whether the accessibility service wants to be able to request to filter key events. Required to allow setting the android.accessibilityservice #AccessibilityServiceInfo#FLAG_REQUEST_FILTER_KEY_EVENTS flag. |
| `android:canRequestFingerprintGestures` | boolean |  | Attribute whether the accessibility service wants to be able to capture gestures from the fingerprint sensor. Required to allow setting the android.accessibilityservice #AccessibilityServiceInfo#FLAG_REQUEST_FINGERPRINT_GESTURES flag to have any effect. |
| `android:canRequestTouchExplorationMode` | boolean |  | Attribute whether the accessibility service wants to be able to request touch exploration mode in which touched items are spoken aloud and the UI can be explored via gestures. Required to allow setting the android.accessibilityservice #AccessibilityServiceInfo#FLAG_REQUEST_TOUCH_EXPLORATION_MODE flag. |
| `android:canRetrieveWindowContent` | boolean |  | Attribute whether the accessibility service wants to be able to retrieve the active window content. This setting cannot be changed at runtime. Required to allow setting the android.accessibilityservice #AccessibilityServiceInfo#FLAG_RETRIEVE_INTERACTIVE_WINDOWS flag. |
| `android:canTakeScreenshot` | boolean |  | Attribute whether the accessibility service wants to be able to take screenshot. |
| `android:candidatesTextStyleSpans` | reference\|string |  | A styled string, specifying the style to be used for showing inline candidate text when composing with an input method. The text itself will be ignored, but the style spans will be applied to the candidate text as it is edited. |
| `android:capability` | string |  | An individual capability declared by the provider. |
| `android:capitalize` | enum | none / sentences / words / characters | If set, specifies that this TextView has a textual input method and should automatically capitalize what the user types. The default is "none". [已废弃] Use inputType instead. |
| `android:category` | string |  | The category attribute will be used by the Android platform to present multiple applications that register ISO 7816 Application IDs (AIDs) in the same category uniformly. Additionally, when a category is specified, Android will ensure that either all AIDs in this group are routed to this application, or none at all. This attribute is optional. |
| `android:centerBright` | reference\|color |  |  |
| `android:centerColor` | color |  | Optional center color. For linear gradients, use centerX or centerY to place the center color. |
| `android:centerDark` | reference\|color |  |  |
| `android:centerMedium` | reference\|color |  |  |
| `android:centerX` | float\|fraction |  | X-position of the center point of the gradient within the shape as a fraction of the width. The default value is 0.5. |
| `android:centerY` | float\|fraction |  | Y-position of the center point of the gradient within the shape as a fraction of the height. The default value is 0.5. |
| `android:checkBoxPreferenceStyle` | reference |  | Default style for CheckBoxPreference. |
| `android:checkMark` | reference |  | Drawable used for the check mark graphic. |
| `android:checkMarkGravity` | flag | left / right / start / end | Gravity for aligning a CheckedTextView's checkmark to one side or the other. |
| `android:checkMarkTint` | color |  | Tint to apply to the check mark. |
| `android:checkMarkTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the check mark tint. |
| `android:checkable` | boolean |  | Whether the item is capable of displaying a check mark. |
| `android:checkableBehavior` | enum | none / all / single | Whether the items are capable of displaying a check mark. |
| `android:checkboxStyle` | reference |  | Default Checkbox style. |
| `android:checked` | boolean |  | Indicates the initial checked state of this button. |
| `android:checkedButton` | integer |  | The id of the child radio button that should be checked by default within this radio group. |
| `android:checkedTextViewStyle` | reference |  | Default CheckedTextView style. |
| `android:childDivider` | reference\|color |  | Drawable or color that is used as a divider for children. (It will drawn below and above child items.) The height of this will be the same as the height of the normal list item divider. |
| `android:childIndicator` | reference |  | Indicator shown beside the child View. This can be a stateful Drawable. |
| `android:childIndicatorEnd` | dimension |  | The end bound for a child's indicator. |
| `android:childIndicatorLeft` | dimension |  | The left bound for a child's indicator. |
| `android:childIndicatorRight` | dimension |  | The right bound for a child's indicator. |
| `android:childIndicatorStart` | dimension |  | The start bound for a child's indicator. |
| `android:choiceMode` | enum | none / singleChoice / multipleChoice / multipleChoiceModal | Defines the choice behavior for the view. By default, lists do not have any choice behavior. By setting the choiceMode to singleChoice, the list allows up to one item to be in a chosen state. By setting the choiceMode to multipleChoice, the list allows any number of items to be chosen. Finally, by setting the choiceMode to multipleChoiceModal the list allows any number of items to be chosen in a special selection mode. The application will supply a android.widget.AbsListView.MultiChoiceModeListener using android.widget.AbsListView#setMultiChoiceModeListener to control the selection mode. This uses the android.view.ActionMode API. |
| `android:clickColor` | color |  | Color of the outline of click feedback. |
| `android:clickable` | boolean |  | Defines whether this view reacts to click events. |
| `android:clipChildren` | boolean |  | Defines whether a child is limited to draw inside of its bounds or not. This is useful with animations that scale the size of the children to more than 100% for instance. In such a case, this property should be set to false to allow the children to draw outside of their bounds. The default value of this property is true. |
| `android:clipOrientation` | flag | horizontal / vertical | The orientation for the clip. |
| `android:clipToOutline` | boolean |  | Whether the View's Outline should be used to clip the contents of the View. Only a single non-rectangular clip can be applied on a View at any time. Circular clips from a android.view.ViewAnimationUtils#createCircularReveal(View, int, int, float, float) circular reveal animation take priority over Outline clipping, and child Outline clipping takes priority over Outline clipping done by a parent. Note that this flag will only be respected if the View's Outline returns true from android.graphics.Outline#canClip(). |
| `android:clipToPadding` | boolean |  | Defines whether the ViewGroup will clip its children and resize (but not clip) any EdgeEffect to its padding, if padding is not zero. This property is set to true by default. |
| `android:closeIcon` | reference |  | Close button icon. |
| `android:closeItemLayout` | reference |  | Specifies a layout to use for the "close" item at the starting edge. |
| `android:codes` | integer\|string |  | The unicode value or comma-separated values that this key outputs. [已废弃] Copy this definition into your own application project. |
| `android:collapseColumns` | string |  | The zero-based index of the columns to collapse. The column indices must be separated by a comma: 1, 2, 5. Illegal and duplicate indices are ignored. |
| `android:collapseContentDescription` | string |  | Text to set as the content description for the collapse button. |
| `android:collapseIcon` | reference |  | Icon drawable to use for the collapse button. |
| `android:color` | color |  | Base color for this state. |
| `android:colorAccent` | color |  | Bright complement to the primary branding color. By default, this is the color applied to framework controls (via colorControlActivated). |
| `android:colorAccentPrimary` | color |  | Light accent color used on Material NEXT buttons. @hide |
| `android:colorAccentPrimaryVariant` | color |  | Darker accent color used on Material NEXT buttons. @hide |
| `android:colorAccentSecondary` | color |  | Secondary accent color used on Material NEXT buttons. @hide |
| `android:colorAccentSecondaryVariant` | color |  | Secondary darker accent color used on Material NEXT buttons. @hide |
| `android:colorAccentTertiary` | color |  | Tertiary accent color used on Material NEXT buttons. @hide |
| `android:colorAccentTertiaryVariant` | color |  | Tertiary darker accent color used on Material NEXT buttons. @hide |
| `android:colorActivatedHighlight` | color |  | Default highlight color for items that are activated. (Activated meaning persistent selection.) |
| `android:colorBackground` | color |  | Default color of background imagery, ex. full-screen windows. |
| `android:colorBackgroundCacheHint` | color |  | This is a hint for a solid color that can be used for caching rendered views. This should be the color of the background when there is a solid background color; it should be null when the background is a texture or translucent. When a device is able to use accelerated drawing (thus setting state_accelerated), the cache hint is ignored and always assumed to be transparent. |
| `android:colorBackgroundFloating` | color |  | Default color of background imagery for floating components, ex. dialogs, popups, and cards. |
| `android:colorButtonNormal` | color |  | The color applied to framework buttons in their normal state. |
| `android:colorControlActivated` | color |  | The color applied to framework controls in their activated (ex. checked) state. |
| `android:colorControlHighlight` | color |  | The color applied to framework control highlights (ex. ripples, list selectors). |
| `android:colorControlNormal` | color |  | The color applied to framework controls in their normal state. |
| `android:colorEdgeEffect` | color |  | The color applied to the edge effect on scrolling containers. |
| `android:colorError` | reference\|color |  | Color used for error states and things that need to be drawn to the users attention.. |
| `android:colorFocusedHighlight` | color |  | Default highlight color for items that are focused. (Focused meaning cursor-based selection.) |
| `android:colorForeground` | color |  | Default color of foreground imagery. |
| `android:colorForegroundInverse` | color |  | Default color of foreground imagery on an inverted background. |
| `android:colorListDivider` | color |  | Color used for list divider. |
| `android:colorLongPressedHighlight` | color |  | Default highlight color for items that are long-pressed. |
| `android:colorMultiSelectHighlight` | color |  | Default highlight color for items in multiple selection mode. |
| `android:colorPopupBackground` | color |  | Color of background imagery used for popup windows. |
| `android:colorPressedHighlight` | color |  | Default highlight color for items that are pressed. |
| `android:colorPrimary` | color |  | The primary branding color for the app. By default, this is the color applied to the action bar background. |
| `android:colorPrimaryDark` | color |  | Dark variant of the primary branding color. By default, this is the color applied to the status bar (via statusBarColor) and navigation bar (via navigationBarColor). |
| `android:colorProgressBackgroundNormal` | color |  | The color applied to framework progress and seek bar backgrounds in their normal state. |
| `android:colorSecondary` | color |  | The secondary branding color for the app. |
| `android:colorSurface` | color |  | The color applied to surfaces on top of colorBackground. @hide |
| `android:colorSurfaceHeader` | color |  | Alternative color applied to surfaces on top of colorBackground. @hide |
| `android:colorSurfaceHighlight` | color |  | Alternative color applied to surfaces on top of colorBackground. @hide |
| `android:colorSurfaceVariant` | color |  | Alternative color applied to surfaces on top of colorBackground. @hide |
| `android:colorSwitchThumbNormal` | color |  | The color applied to framework switch thumbs in their normal state. |
| `android:columnCount` | integer |  | The maximum number of columns to create when automatically positioning children. |
| `android:columnDelay` | float\|fraction |  | Fraction of the animation duration used to delay the beginning of the animation of each column. |
| `android:columnOrderPreserved` | boolean |  | When set to true, forces column boundaries to appear in the same order as column indices. The default is true. See android.widget.GridLayout#setColumnOrderPreserved(boolean). |
| `android:columnWidth` | dimension |  | Specifies the fixed width for each column. |
| `android:commitIcon` | reference |  | Commit icon shown in the query suggestion row. |
| `android:completionHint` | string |  | Defines the hint displayed in the drop down menu. |
| `android:completionHintView` | reference |  | Defines the hint view displayed in the drop down menu. |
| `android:completionThreshold` | integer |  | Defines the number of characters that the user must type before completion suggestions are displayed in a drop down menu. |
| `android:configChanges` |  |  | Specify one or more configuration changes that the IME will handle itself. If not specified, the IME will be restarted if any of these configuration changes happen in the system. Otherwise, the IME will remain running and its android.inputmethodservice.InputMethodService#onConfigurationChanged method is called with the new configuration. Note that all of these configuration changes can impact the resource values seen by the application, so you will generally need to re-retrieve all resources (including view layouts, drawables, etc) to correctly handle any configuration change. |
| `android:configure` | string |  | A class name in the AppWidget's package to be launched to configure. If not supplied, then no activity will be launched. |
| `android:constantSize` | boolean |  | If true, the drawable's reported internal size will remain constant as the state changes; the size is the maximum of all of the states. If false, the size will vary based on the current state. |
| `android:content` | reference |  | Identifier for the child that represents the drawer's content. |
| `android:contentAgeHint` | integer |  | The age associated with the content rating. The content of this rating is suitable for people of this age or above. |
| `android:contentAuthority` | string |  | the authority of a content provider. |
| `android:contentDescription` | string |  | Defines text that briefly describes content of the view. This property is used primarily for accessibility. Since some views do not have textual representation this attribute can be used for providing such. |
| `android:contentInsetEnd` | dimension |  | Minimum inset for content views within a bar. Navigation buttons and menu views are excepted. Only valid for some themes and configurations. |
| `android:contentInsetEndWithActions` | dimension |  | Minimum inset for content views within a bar when actions from a menu are present. Only valid for some themes and configurations. |
| `android:contentInsetLeft` | dimension |  | Minimum inset for content views within a bar. Navigation buttons and menu views are excepted. Only valid for some themes and configurations. |
| `android:contentInsetRight` | dimension |  | Minimum inset for content views within a bar. Navigation buttons and menu views are excepted. Only valid for some themes and configurations. |
| `android:contentInsetStart` | dimension |  | Minimum inset for content views within a bar. Navigation buttons and menu views are excepted. Only valid for some themes and configurations. |
| `android:contentInsetStartWithNavigation` | dimension |  | Minimum inset for content views within a bar when a navigation button is present, such as the Up button. Only valid for some themes and configurations. |
| `android:contentSensitivity` | enum | auto / sensitive / notSensitive | Sets whether this view renders sensitive content. @FlaggedApi("android.view.flags.sensitive_content_app_protection_api") |
| `android:contextClickable` | boolean |  | Defines whether this view reacts to context click events. |
| `android:contextDescription` | reference |  | Title of the uri that specifies a link for further context of this wallpaper, for example, Explore collection. |
| `android:contextPopupMenuStyle` | reference |  | Default context menu PopupMenu style. |
| `android:contextUri` | reference |  | Uri that specifies a link for further context of this wallpaper, for example, http://www.picasso.org. |
| `android:controlX1` | float |  | The x coordinate of the first control point of the cubic Bezier. |
| `android:controlX2` | float |  | The x coordinate of the second control point of the cubic Bezier. |
| `android:controlY1` | float |  | The y coordinate of the first control point of the cubic Bezier. |
| `android:controlY2` | float |  | The y coordinate of the second control point of the cubic Bezier. |
| `android:controllerType` | enum | normal / micro | @hide Workaround until we replace AlertController with custom layout. |
| `android:cornerRadius` | dimension |  | Corner radius of the segment rect. |
| `android:countDown` | boolean |  | Specifies whether this Chronometer counts down or counts up from the base. If not specified this is false and the Chronometer counts up. |
| `android:country` | string |  | The country code associated with the content rating system, which consists of two uppercase letters that conform to the ISO 3166 standard. |
| `android:cropToPadding` | boolean |  | If true, the image will be cropped to fit within its padding. |
| `android:cursorVisible` | boolean |  | Makes the cursor visible (the default) or invisible. |
| `android:customColorBrandA` | color |  | @hide |
| `android:customColorBrandB` | color |  | @hide |
| `android:customColorBrandC` | color |  | @hide |
| `android:customColorBrandD` | color |  | @hide |
| `android:customColorClockHour` | color |  | @hide |
| `android:customColorClockMinute` | color |  | @hide |
| `android:customColorClockSecond` | color |  | @hide |
| `android:customColorOnShadeActive` | color |  | @hide |
| `android:customColorOnShadeActiveVariant` | color |  | @hide |
| `android:customColorOnShadeInactive` | color |  | @hide |
| `android:customColorOnShadeInactiveVariant` | color |  | @hide |
| `android:customColorOnThemeApp` | color |  | @hide |
| `android:customColorOverviewBackground` | color |  | @hide |
| `android:customColorShadeActive` | color |  | @hide |
| `android:customColorShadeDisabled` | color |  | @hide |
| `android:customColorShadeInactive` | color |  | @hide |
| `android:customColorThemeApp` | color |  | @hide |
| `android:customColorThemeAppRing` | color |  | @hide |
| `android:customColorThemeNotif` | color |  | @hide |
| `android:customColorUnderSurface` | color |  | @hide |
| `android:customColorWeatherTemp` | color |  | @hide |
| `android:customColorWidgetBackground` | color |  | @hide |
| `android:customNavigationLayout` | reference |  | Specifies a layout for custom navigation. Overrides navigationMode. |
| `android:customTokens` | boolean |  | Account handles its own token storage and permissions. Default to false |
| `android:cycles` | float |  |  |


### D


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:dashGap` | dimension |  | Gap between dashes in the stroke. |
| `android:dashWidth` | dimension |  | Length of a dash in the stroke. |
| `android:datePickerDialogTheme` | reference |  | The DatePicker dialog theme. |
| `android:datePickerMode` | enum | spinner / calendar | Defines the look of the widget. Prior to the L release, the only choice was spinner. As of L, with the Material theme selected, the default layout is calendar, but this attribute can be used to force spinner to be used instead. |
| `android:datePickerStyle` | reference |  | The DatePicker style. |
| `android:dateTextAppearance` | reference |  | The text appearance for the day numbers in the calendar grid. |
| `android:dayHighlightColor` | color |  | @hide The background color used for the day highlight indicator. |
| `android:dayOfWeekBackground` | color |  | The background color for the header's day of week. [已废弃] No longer displayed. |
| `android:dayOfWeekTextAppearance` | reference |  | The text color for the header's day of week. [已废弃] No longer displayed. |
| `android:daySelectorColor` | color |  | @hide The background color used for the day selection indicator. |
| `android:defaultFocusHighlightEnabled` | boolean |  | Whether this View should use a default focus highlight when it gets focused but doesn't have android.R.attr#state_focused defined in its background. |
| `android:defaultLocale` | string |  | The IETF BCP47 language tag the strings in values/strings.xml (the default strings in the directory with no locale qualifier) are in. |
| `android:defaultQueryHint` | string |  | Default query hint used when `queryHint` is undefined and the search view's `SearchableInfo` does not provide a hint. @hide |
| `android:defaultValue` | string\|boolean\|integer\|reference\|float |  | The default value for the preference, which will be set either if persistence is off or persistence is on and the preference is not found in the persistent storage. |
| `android:delay` | float\|fraction |  | Fraction of the animation duration used to delay the beginning of the animation of each child. |
| `android:dependency` | string |  | The key of another Preference that this Preference will depend on. If the other Preference is not set or is off, this Preference will be disabled. |
| `android:descendantFocusability` | enum | beforeDescendants / afterDescendants / blocksDescendants | Defines the relationship between the ViewGroup and its descendants when looking for a View to take focus. |
| `android:description` |  |  | Description of the accessibility service usage, availability, or limitations (e.g. isn't supported by all apps). |
| `android:detachWallpaper` | boolean |  | Special option for window animations: if this window is on top of a wallpaper, don't animate the wallpaper with it. |
| `android:detailColumn` | string |  | Column in data table that contains details for this data. |
| `android:detailSocialSummary` | boolean |  | Flag indicating that detail should be built from SocialProvider. |
| `android:detailsElementBackground` | reference |  | Background that can be used behind parts of a UI that provide details on data the user is selecting. For example, this is the background element of PreferenceActivity's embedded preference fragment. |
| `android:dial` | reference |  |  |
| `android:dialTint` | color |  | Tint to apply to the dial graphic. |
| `android:dialTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the dial graphic tint. |
| `android:dialogCornerRadius` | dimension |  | Corner radius of dialogs. |
| `android:dialogCustomTitleDecorLayout` | reference |  | Window decor layout to use in dialog mode with custom titles. |
| `android:dialogIcon` | reference |  | The icon for the dialog. |
| `android:dialogLayout` | reference |  | A layout to be used as the content View for the dialog. By default, this shouldn't be needed. If a custom DialogPreference is required, this should be set. For example, the EditTextPreference uses a layout with an EditText as this attribute. |
| `android:dialogMessage` | string |  | The message in the dialog. If a dialogLayout is provided and contains a TextView with ID android:id/message, this message will be placed in there. |
| `android:dialogMode` | boolean |  | @hide Whether this time picker is being displayed within a dialog, in which case it may ignore the requested time picker mode due to space considerations. |
| `android:dialogPreferenceStyle` | reference |  | Default style for DialogPreference. |
| `android:dialogPreferredPadding` | dimension |  | Preferred padding for dialog content. |
| `android:dialogTheme` | reference |  | Theme to use for dialogs spawned from this theme. |
| `android:dialogTitle` | string |  | The title in the dialog. |
| `android:dialogTitleDecorLayout` | reference |  | Window decor layout to use in dialog mode with title only. |
| `android:dialogTitleIconsDecorLayout` | reference |  | Window decor layout to use in dialog mode with icons. |
| `android:digits` | string |  | If set, specifies that this TextView has a numeric input method and that these specific characters are the ones that it will accept. If this is set, numeric is implied to be true. The default is false. |
| `android:direction` | flag | left_to_right / right_to_left / top_to_bottom / bottom_to_top | Direction of the animation in the grid. |
| `android:directionDescriptions` | reference |  | Reference to an array resource that be used to announce the directions with targets around the circle. [已废弃] Removed. |
| `android:directionPriority` | enum | none / column / row | Priority of the rows and columns. When the priority is none, both rows and columns have the same priority. When the priority is column, the animations will be applied on the columns first. The same goes for rows. |
| `android:disableChildrenWhenDisabled` | boolean |  | Whether this spinner should mark child views as enabled/disabled when the spinner itself is enabled/disabled. |
| `android:disableDependentsState` | boolean |  | The state (true for on, or false for off) that causes dependents to be disabled. By default, dependents will be disabled when this is unchecked, so the value of this preference is false. |
| `android:disabledAlpha` | float |  | Default disabled alpha for widgets that set enabled/disabled alpha programmatically. |
| `android:displayOptions` | flag | none / useLogo / showHome / homeAsUp / showTitle / showCustom / disableHome | Options affecting how the action bar is displayed. |
| `android:dither` | boolean |  | Enables or disables dithering of the bitmap if the bitmap does not have the same pixel configuration as the screen (for instance: a ARGB 8888 bitmap with an RGB 565 screen). |
| `android:divider` | reference\|color |  | Drawable to use as a vertical divider between buttons. |
| `android:dividerHeight` | dimension |  | Height of the divider. Will use the intrinsic height of the divider if this is not specified. |
| `android:dividerHorizontal` | reference |  | Drawable to use for generic horizontal dividers. |
| `android:dividerPadding` | dimension |  | Size of padding on either end of a divider. |
| `android:dividerVertical` | reference |  | Drawable to use for generic vertical dividers. |
| `android:dotActivatedColor` | color\|reference |  | Color of the dot when it's activated |
| `android:dotColor` | color\|reference |  | The dot color |
| `android:dotSize` | dimension |  |  |
| `android:drawSelectorOnTop` | boolean |  | When set to true, the selector will be drawn over the selected item. Otherwise the selector is drawn behind the selected item. The default value is false. |
| `android:drawable` | reference |  | The wrapped drawable. |
| `android:drawableAlpha` | integer |  | @hide The alpha value (0-255) set on the ImageView's drawable. Equivalent to calling ImageView.setAlpha(int), not the same as View.setAlpha(float). |
| `android:drawableBottom` | reference\|color |  | The drawable to be drawn below the text. |
| `android:drawableEnd` | reference\|color |  | The drawable to be drawn to the end of the text. |
| `android:drawableLeft` | reference\|color |  | The drawable to be drawn to the left of the text. |
| `android:drawablePadding` | dimension |  | The padding between the drawables and the text. |
| `android:drawableRight` | reference\|color |  | The drawable to be drawn to the right of the text. |
| `android:drawableStart` | reference\|color |  | The drawable to be drawn to the start of the text. |
| `android:drawableTint` | color |  | Tint to apply to the compound (left, top, etc.) drawables. |
| `android:drawableTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the compound (left, top, etc.) drawables tint. |
| `android:drawableTop` | reference\|color |  | The drawable to be drawn above the text. |
| `android:drawingCacheQuality` | enum | auto / low / high | Defines the quality of translucent drawing caches. This property is used only when the drawing cache is enabled and translucent. The default value is auto. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:dreamActivityCloseExitAnimation` | reference |  | When closing a dream activity, this is the animation that is run on the dream activity (which is exiting the screen). |
| `android:dreamActivityOpenEnterAnimation` | reference |  | When opening a dream activity, this is the animation that is run on the dream activity (which is entering the screen). |
| `android:dreamActivityOpenExitAnimation` | reference |  | When opening a dream activity, this is the animation that is run on the old activity (which is exiting the screen). |
| `android:dreamCategory` | integer | none / low_light / home_panel | Dream Category to determine the type of dream. Default to default. @hide |
| `android:dropDownAnchor` | reference |  | View to anchor the auto-complete dropdown to. If not specified, the text view itself is used. |
| `android:dropDownHeight` | dimension | fill_parent / match_parent / wrap_content | Specifies the basic height of the dropdown. Its value may be a dimension (such as "12dip") for a constant height, fill_parent or match_parent to fill the height of the screen, or wrap_content to match the height of the content of the drop down. |
| `android:dropDownHintAppearance` | reference |  | Default style for drop down hints. |
| `android:dropDownHorizontalOffset` | dimension |  | Amount of pixels by which the drop down should be offset horizontally. |
| `android:dropDownItemStyle` | reference |  | Default style for drop down items. |
| `android:dropDownListViewStyle` | reference |  | Default ListView style for drop downs. |
| `android:dropDownSelector` | reference\|color |  | Selector in a drop down list. |
| `android:dropDownSpinnerStyle` | reference |  | Default dropdown Spinner style. |
| `android:dropDownVerticalOffset` | dimension |  | Amount of pixels by which the drop down should be offset vertically. |
| `android:dropDownWidth` | dimension | fill_parent / match_parent / wrap_content | Specifies the basic width of the dropdown. Its value may be a dimension (such as "12dip") for a constant width, fill_parent or match_parent to match the width of the screen, or wrap_content to match the width of the anchored view. |
| `android:dropdownListPreferredItemHeight` | dimension |  | The preferred item height for dropdown lists. |
| `android:duplicateParentState` | boolean |  | When this attribute is set to true, the view gets its drawable state (focused, pressed, etc.) from its direct parent rather than from itself. |
| `android:duration` | integer |  | Amount of time (in milliseconds) to display this frame. |


### E


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:editTextBackground` | reference |  | EditText background drawable. |
| `android:editTextColor` | reference\|color |  | EditText text foreground color. |
| `android:editTextPreferenceStyle` | reference |  | Default style for EditTextPreference. |
| `android:editTextStyle` | reference |  | Default EditText style. |
| `android:editable` | boolean |  | If set, specifies that this TextView has an input method. It will be a textual one unless it has otherwise been specified. For TextView, this is false by default. For EditText, it is true by default. [已废弃] Use inputType instead. |
| `android:editorExtras` | reference |  | Reference to an android.R.styleable#InputExtras <input-extras> XML resource containing additional data to supply to an input method, which is private to the implementation of the input method. This simply fills in the android.view.inputmethod.EditorInfo#extras EditorInfo.extras field when the input method is connected. |
| `android:effectColor` | color |  | Color applied to effects. |
| `android:elegantTextHeight` | boolean |  | Elegant text height, especially for less compacted complex script text. |
| `android:elevation` | dimension |  | base z depth of the view. |
| `android:ellipsize` | enum | none / start / middle / end / marquee | Where to ellipsize text. |
| `android:ems` | integer |  | Makes the TextView be exactly this many ems wide. |
| `android:emulated` | boolean |  | true if the storage is emulated via the FUSE sdcard daemon. |
| `android:enableControlView` | boolean |  |  |
| `android:enableSubtitle` | boolean |  |  |
| `android:enableTextStylingShortcuts` | boolean |  | Enables styling shortcuts, e.g. Ctrl+B for bold. This is off by default. |
| `android:enabled` | boolean |  | Specifies whether the widget is enabled. The interpretation of the enabled state varies by subclass. For example, a non-enabled EditText prevents the user from editing the contained text, and a non-enabled Button prevents the user from tapping the button. The appearance of enabled and non-enabled widgets may differ, if the drawables referenced from evaluating state_enabled differ. |
| `android:end` | dimension |  | End inset to apply to the layer. Overrides `left` or `right` depending on layout direction. |
| `android:endColor` | color |  | End color of the gradient. |
| `android:endX` | float |  | X coordinate of the end point origin of the gradient. Defined in same coordinates as the path itself |
| `android:endY` | float |  | Y coordinate of the end point of the gradient within the shape. Defined in same coordinates as the path itself |
| `android:endYear` | integer |  | The last year (inclusive), for example "2010". [已废弃] Use maxDate instead. |
| `android:enforceNavigationBarContrast` | boolean |  | Sets whether the system should ensure that the navigation bar has enough contrast when a fully transparent background is requested. If set to this value, the system will determine whether a scrim is necessary to ensure that the navigation bar has enough contrast with the contents of this app, and set an appropriate effective bar background color accordingly. When the navigation bar color has a non-zero alpha value, the value of this attribute has no effect. If the app does not target at least android.os.Build.VERSION_CODES#Q Q, this attribute is ignored. @see android.view.Window#setNavigationBarContrastEnforced |
| `android:enforceStatusBarContrast` | boolean |  | Sets whether the system should ensure that the status bar has enough contrast when a fully transparent background is requested. If set to this value, the system will determine whether a scrim is necessary to ensure that the status bar has enough contrast with the contents of this app, and set an appropriate effective bar background color accordingly. When the status bar color has a non-zero alpha value, the value of this attribute has no effect. If the app does not target at least android.os.Build.VERSION_CODES#Q Q, this attribute is ignored. @see android.view.Window#setStatusBarContrastEnforced @deprecated Draw proper background behind android.view.WindowInsets.Type#statusBars()} instead. |
| `android:enlargeVertexEntryArea` | boolean |  | Enlarge vertex entry area for some form factors |
| `android:enterFadeDuration` | integer |  | Amount of time (in milliseconds) to fade in a new state drawable. |
| `android:entries` | reference |  | Reference to an array resource that will populate a list/adapter. |
| `android:entryValues` | reference |  | The array to find the value to save for a preference when an entry from entries is selected. If a user clicks on the second item in entries, the second item in this array will be saved to the preference. |
| `android:errorColor` | color\|reference |  | The error color |
| `android:errorMessageAboveBackground` | reference |  | Background used instead of errorMessageBackground when the popup has to be above. |
| `android:errorMessageBackground` | reference |  | Popup text displayed in TextView when setError is used. |
| `android:eventsInterceptionEnabled` | boolean |  | Defines whether the overlay should intercept the motion events when a gesture is recognized. |
| `android:excludeClass` | string |  | The fully-qualified name of the Class to exclude from this transition. |
| `android:excludeId` | reference |  | The id of a target to exclude from this transition. |
| `android:excludeName` | string |  | The transitionName of the target to exclude from this transition. |
| `android:exitFadeDuration` | integer |  | Amount of time (in milliseconds) to fade out an old state drawable. |
| `android:expandActivityOverflowButtonDrawable` | reference |  | The drawable to show in the button for expanding the activities overflow popup. Note: Clients would like to set this drawable as a clue about the action the chosen activity will perform. For example, if share activity is to be chosen the drawable should give a clue that sharing is to be performed. |
| `android:expandableListPreferredChildIndicatorLeft` | dimension |  | The preferred left bound for an expandable list child's indicator. |
| `android:expandableListPreferredChildIndicatorRight` | dimension |  | The preferred right bound for an expandable list child's indicator. |
| `android:expandableListPreferredChildPaddingLeft` | dimension |  | The preferred left padding for an expandable list item that is a child. If this is not provided, it defaults to the expandableListPreferredItemPaddingLeft. |
| `android:expandableListPreferredItemIndicatorLeft` | dimension |  | The preferred left bound for an expandable list item's indicator. For a child-specific indicator, use expandableListPreferredChildIndicatorLeft. |
| `android:expandableListPreferredItemIndicatorRight` | dimension |  | The preferred right bound for an expandable list item's indicator. For a child-specific indicator, use expandableListPreferredChildIndicatorRight. |
| `android:expandableListPreferredItemPaddingLeft` | dimension |  | The preferred left padding for an expandable list item (for child-specific layouts, use expandableListPreferredChildPaddingLeft). This takes into account the indicator that will be shown to next to the item. |
| `android:expandableListViewStyle` | reference |  | Default ExpandableListView style. |
| `android:expandableListViewWhiteStyle` | reference |  | ExpandableListView with white background. |
| `android:externalRouteEnabledDrawable` | reference |  | This drawable is a state list where the "activated" state indicates active media routing. Non-activated indicates that media is playing to the local device only. @hide |
| `android:extraTension` | float |  | This is the amount by which to multiply the tension. |


### F


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:factor` | float |  | This is the amount of deceleration to add when easing in. |
| `android:fadeDuration` | integer |  | Duration, in milliseconds, of the fade out effect after the user is done drawing a gesture. |
| `android:fadeEnabled` | boolean |  | Defines whether the gesture will automatically fade out after being recognized. |
| `android:fadeOffset` | integer |  | Time, in milliseconds, to wait before the gesture fades out after the user is done drawing it. |
| `android:fadeScrollbars` | boolean |  | Defines whether to fade out scrollbars when they are not in use. |
| `android:fadedHeight` | dimension |  | Height of the faded segments |
| `android:fadingEdge` | flag | none / horizontal / vertical | This attribute is ignored in API level 14 (android.os.Build.VERSION_CODES#ICE_CREAM_SANDWICH) and higher. Using fading edges may introduce noticeable performance degradations and should be used only when required by the application's visual design. To request fading edges with API level 14 and above, use the `android:requiresFadingEdge` attribute instead. |
| `android:fadingEdgeLength` | dimension |  | Defines the length of the fading edges. |
| `android:fadingMode` | enum | fade_in / fade_out / fade_in_out | Equivalent to `transitionVisibilityMode`, fadingMode works only with the Fade transition. |
| `android:fallbackLineSpacing` | boolean |  | Whether to respect the ascent and descent of the fallback fonts that are used in displaying the text. When true, fallback fonts that end up getting used can increase the ascent and descent of the lines that they are used on. |
| `android:fastScrollAlwaysVisible` | boolean |  | When set to true, the list will always show the fast scroll interface. This setting implies fastScrollEnabled. |
| `android:fastScrollEnabled` | boolean |  | Enables the fast scroll thumb that can be dragged to quickly scroll through the list. |
| `android:fastScrollOverlayPosition` | enum | floating / atThumb / aboveThumb | Position of the fast scroll index overlay window. |
| `android:fastScrollPreviewBackgroundLeft` | reference |  | Drawable to use as the fast scroll index preview window background when shown on the left. |
| `android:fastScrollPreviewBackgroundRight` | reference |  | Drawable to use as the fast scroll index preview window background when shown on the right. |
| `android:fastScrollStyle` | reference |  | Specifies the style of the fast scroll decorations. |
| `android:fastScrollTextColor` | color |  | Text color for the fast scroll index overlay. Make sure it plays nicely with fastScrollPreviewBackground[Left\|Right]. |
| `android:fastScrollThumbDrawable` | reference |  | Drawable to use as the fast scroll thumb. |
| `android:fastScrollTrackDrawable` | reference |  | Drawable to use as the track for the fast scroll thumb. This may be null. |
| `android:fillAfter` | boolean |  | When set to true, the animation transformation is applied after the animation is over. The default value is false. If fillEnabled is not set to true and the animation is not set on a View, fillAfter is assumed to be true. |
| `android:fillAlpha` | float |  | The alpha of the path fill, as a value between 0 (completely transparent) and 1 (completely opaque). |
| `android:fillBefore` | boolean |  | When set to true or when fillEnabled is not set to true, the animation transformation is applied before the animation has started. The default value is true. |
| `android:fillColor` | color |  | The color to fill the path if not defined implies no fill. |
| `android:fillEnabled` | boolean |  | When set to true, the value of fillBefore is taken into account. |
| `android:fillType` | enum | nonZero / evenOdd | sets the fillType for a path. It is the same as SVG's "fill-rule" properties. For more details, see https://www.w3.org/TR/SVG/painting.html#FillRuleProperty. |
| `android:fillViewport` | boolean |  | Defines whether the scrollview should stretch its content to fill the viewport. |
| `android:filter` | boolean |  | Enables or disables bitmap filtering. Filtering is used when the bitmap is shrunk or stretched to smooth its appearance. Default value is true. |
| `android:filterTouchesWhenObscured` | boolean |  | Specifies whether to filter touches when the view's window is obscured by another visible window. When set to true, the view will not receive touches whenever a toast, dialog or other window appears above the view's window. Refer to the android.view.View security documentation for more details. |
| `android:findOnPageNextDrawable` | reference |  | Drawable for WebView find-on-page dialogue's "next" button. @hide |
| `android:findOnPagePreviousDrawable` | reference |  | Drawable for WebView find-on-page dialogue's "previous" button. @hide |
| `android:fingerprintAuthDrawable` | reference |  | Icon that should be used to indicate that an app is waiting for a fingerprint scan. This should be used whenever an app is requesting the user to place a finger on the fingerprint sensor. It can be combined with other drawables such as colored circles, so the appearance matches the branding of the app requesting the fingerprint scan. |
| `android:firstBaselineToTopHeight` | dimension |  | Distance from the top of the TextView to the first text baseline. If set, this overrides the value set for paddingTop. |
| `android:firstDayOfWeek` | integer |  | The first day of week according to java.util.Calendar. |
| `android:fitsSystemWindows` | boolean |  | Boolean internal attribute to adjust view layout based on system windows such as the status bar. If true, adjusts the padding of this view to leave space for the system windows. Will only take effect if this view is in a non-embedded activity. |
| `android:flipInterval` | integer |  |  |
| `android:floatingToolbarCloseDrawable` | reference |  |  |
| `android:floatingToolbarDividerColor` | reference |  |  |
| `android:floatingToolbarItemBackgroundBorderlessDrawable` | reference |  |  |
| `android:floatingToolbarItemBackgroundDrawable` | reference |  |  |
| `android:floatingToolbarOpenDrawable` | reference |  |  |
| `android:focusable` | boolean\|enum | auto | Controls whether a view can take focus. By default, this is "auto" which lets the framework determine whether a user can move focus to a view. By setting this attribute to true the view is allowed to take focus. By setting it to "false" the view will not take focus. This value does not impact the behavior of directly calling android.view.View#requestFocus, which will always request focus regardless of this view. It only impacts where focus navigation will try to move focus. |
| `android:focusableInTouchMode` | boolean |  | Boolean that controls whether a view can take focus while in touch mode. If this is true for a view, that view can gain focus when clicked on, and can keep focus if another view is clicked on that doesn't have this attribute set to true. |
| `android:focusedByDefault` | boolean |  | Whether this view is a default-focus view. Only one view per keyboard navigation cluster can have this attribute set to true. See android.view.View#setFocusedByDefault(boolean). |
| `android:focusedMonthDateColor` | color\|reference |  | @deprecated The color for the dates of the focused month. |
| `android:focusedSearchResultHighlightColor` | color |  | Color of focused search result highlight. This color is typically used when TextView/EditText shows search result in-app text search invoked with Ctrl+F. |
| `android:font` | reference |  | The reference to the font file to be used. This should be a file in the res/font folder and should therefore have an R reference value. E.g. @font/myfont |
| `android:fontFamily` | string |  | Default font family. |
| `android:fontFeatureSettings` | string |  | Font feature settings. |
| `android:fontProviderAuthority` | string |  | The authority of the Font Provider to be used for the request. [已废弃] Use app:fontProviderAuthority with Jetpack Core library instead for consistent behavior across all devices. |
| `android:fontProviderCerts` | reference |  | The sets of hashes for the certificates the provider should be signed with. This is used to verify the identity of the provider, and is only required if the provider is not part of the system image. This value may point to one list or a list of lists, where each individual list represents one collection of signature hashes. Refer to your font provider's documentation for these values. [已废弃] Use app:fontProviderCerts with Jetpack Core library instead. |
| `android:fontProviderPackage` | string |  | The package for the Font Provider to be used for the request. This is used to verify the identity of the provider. [已废弃] Use app:fontProviderPackage with Jetpack Core library instead. |
| `android:fontProviderQuery` | string |  | The query to be sent over to the provider. Refer to your font provider's documentation on the format of this string. [已废弃] Use app:fontProviderQuery with Jetpack Core library instead. |
| `android:fontProviderSystemFontFamily` | string |  | Provides the system font family name to check before downloading the font. For example if the fontProviderQuery asked for "Sans Serif", it is possible to define fontProviderSystemFontFamily as "sans-serif" to tell the system to use "sans-serif" font family if it exists on the system. |
| `android:fontStyle` | enum | normal / italic | The style of the given font file. This will be used when the font is being loaded into the font stack and will override any style information in the font's header tables. If unspecified, the value in the font's header tables will be used. |
| `android:fontVariationSettings` | string |  | Font variation settings. |
| `android:fontWeight` | integer |  | The weight of the given font file. This will be used when the font is being loaded into the font stack and will override any weight information in the font's header tables. Must be a positive number, a multiple of 100, and between 100 and 900, inclusive. The most common values are 400 for regular weight and 700 for bold weight. If unspecified, the value in the font's header tables will be used. |
| `android:footerDividersEnabled` | boolean |  | When set to false, the ListView will not draw the divider before each footer view. The default value is true. |
| `android:forceDarkAllowed` | boolean |  | Whether or not the force dark feature is allowed to be applied to this theme. Setting this to false will disable the auto-dark feature on everything this theme is applied to along with anything drawn by any children of views using this theme. Setting this to true will allow this view to be automatically made dark, however a value of 'true' will not override any 'false' value in its parent chain nor will it prevent any 'false' in any of its children. |
| `android:forceHasOverlappingRendering` | boolean |  | Whether this view has elements that may overlap when drawn. See android.view.View#forceHasOverlappingRendering(boolean). |
| `android:foreground` | reference\|color |  | Defines the drawable to draw over the content. This can be used as an overlay. The foreground drawable participates in the padding of the content if the gravity is set to fill. |
| `android:foregroundGravity` | flag | top / bottom / left / right / center_vertical / fill_vertical / center_horizontal / fill_horizontal / center / fill / clip_vertical / clip_horizontal | Defines the gravity to apply to the foreground drawable. The gravity defaults to fill. |
| `android:foregroundInsidePadding` | boolean |  | Defines whether the foreground drawable should be drawn inside the padding. This property is turned on by default. |
| `android:foregroundTint` | color |  | Tint to apply to the foreground. |
| `android:foregroundTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the foreground tint. |
| `android:format` | string |  | Format string: if specified, the Chronometer will display this string, with the first "%s" replaced by the current timer value in "MM:SS" or "H:MM:SS" form. If no format string is specified, the Chronometer will simply display "MM:SS" or "H:MM:SS". |
| `android:format12Hour` | string |  | Specifies the formatting pattern used to show the time and/or date in 12-hour mode. Please refer to android.text.format.DateFormat for a complete description of accepted formatting patterns. The default pattern is a locale-appropriate equivalent of "h:mm a". |
| `android:format24Hour` | string |  | Specifies the formatting pattern used to show the time and/or date in 24-hour mode. Please refer to android.text.format.DateFormat for a complete description of accepted formatting patterns. The default pattern is a locale-appropriate equivalent of "H:mm". |
| `android:fraction` | float |  |  |
| `android:fragment` | string |  | The fragment that is displayed when the user selects this item. |
| `android:fragmentAllowEnterTransitionOverlap` | reference |  | Sets whether the enter and exit transitions should overlap when transitioning forward. Corresponds to android.app.Fragment#setAllowEnterTransitionOverlap( boolean) |
| `android:fragmentAllowReturnTransitionOverlap` | reference |  | Sets whether the enter and exit transitions should overlap when transitioning because of popping the back stack. Corresponds to android.app.Fragment#setAllowReturnTransitionOverlap( boolean) |
| `android:fragmentBreadCrumbsStyle` | reference |  | Default style for the FragmentBreadCrumbs widget. This widget is deprecated starting in API level 21 (android.os.Build.VERSION_CODES#.L). |
| `android:fragmentCloseEnterAnimation` | reference |  |  |
| `android:fragmentCloseExitAnimation` | reference |  |  |
| `android:fragmentEnterTransition` | reference |  | The Transition that will be used to move Views into the initial scene. Corresponds to android.app.Fragment#setEnterTransition( android.transition.Transition) |
| `android:fragmentExitTransition` | reference |  | The Transition that will be used to move Views out of the scene when the fragment is removed, hidden, or detached when not popping the back stack. Corresponds to android.app.Fragment#setExitTransition( android.transition.Transition) |
| `android:fragmentFadeEnterAnimation` | reference |  |  |
| `android:fragmentFadeExitAnimation` | reference |  |  |
| `android:fragmentOpenEnterAnimation` | reference |  |  |
| `android:fragmentOpenExitAnimation` | reference |  |  |
| `android:fragmentReenterTransition` | reference |  | The Transition that will be used to move Views in to the scene when returning due to popping a back stack. Corresponds to android.app.Fragment#setReenterTransition( android.transition.Transition) |
| `android:fragmentReturnTransition` | reference |  | The Transition that will be used to move Views out of the scene when the Fragment is preparing to be removed, hidden, or detached because of popping the back stack. Corresponds to android.app.Fragment#setReturnTransition( android.transition.Transition) |
| `android:fragmentSharedElementEnterTransition` | reference |  | The Transition that will be used for shared elements transferred into the content Scene. Corresponds to android.app.Fragment#setSharedElementEnterTransition( android.transition.Transition) |
| `android:fragmentSharedElementReturnTransition` | reference |  | The Transition that will be used for shared elements transferred back during a pop of the back stack. This Transition acts in the leaving Fragment. Corresponds to android.app.Fragment#setSharedElementReturnTransition( android.transition.Transition) |
| `android:frameDuration` | integer |  |  |
| `android:framesCount` | integer |  |  |
| `android:freezesText` | boolean |  | If set, the text view will include its current complete text inside of its frozen icicle in addition to meta-data such as the current cursor position. By default this is disabled; it can be useful when the contents of a text view is not stored in a persistent place such as a content provider. For android.widget.EditText it is always enabled, regardless of the value of the attribute. |
| `android:fromAlpha` | float |  |  |
| `android:fromBottom` | fraction |  |  |
| `android:fromDegrees` | float |  |  |
| `android:fromExtendBottom` | float\|fraction\|dimension |  | Defines the amount a window should be extended outward from the bottom at the start of the animation in an absolute dimension (interpreted as pixels if no dimension unit is provided) or as a percentage of the animation target's height. |
| `android:fromExtendLeft` | float\|fraction\|dimension |  | Defines the amount a window should be extended outward from the left at the start of the animation in an absolute dimension (interpreted as pixels if no dimension unit is provided) or as a percentage of the animation target's width. |
| `android:fromExtendRight` | float\|fraction\|dimension |  | Defines the amount a window should be extended outward from the right at the start of the animation in an absolute dimension (interpreted as pixels if no dimension unit is provided) or as a percentage of the animation target's width. |
| `android:fromExtendTop` | float\|fraction\|dimension |  | Defines the amount a window should be extended outward from the top at the start of the animation in an absolute dimension (interpreted as pixels if no dimension unit is provided) or as a percentage of the animation target's height. |
| `android:fromId` | reference |  | Keyframe identifier for the starting state. |
| `android:fromLeft` | fraction |  |  |
| `android:fromRight` | fraction |  |  |
| `android:fromScene` | reference |  | The originating scene in this scene change. |
| `android:fromTop` | fraction |  |  |
| `android:fromXDelta` | float\|fraction\|dimension |  |  |
| `android:fromXScale` | float\|fraction\|dimension |  |  |
| `android:fromYDelta` | float\|fraction\|dimension |  |  |
| `android:fromYScale` | float\|fraction\|dimension |  |  |
| `android:fullBright` | reference\|color |  |  |
| `android:fullDark` | reference\|color |  |  |


### G


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:galleryItemBackground` | reference |  | The preferred background for gallery items. This should be set as the background of any Views you provide from the Adapter. |
| `android:galleryStyle` | reference |  | Default Gallery style. |
| `android:gameSessionService` | string |  | The service that hosts active game sessions. This is required. |
| `android:gestureColor` | color |  | Color used to draw a gesture. |
| `android:gestureOverlayViewStyle` | reference |  | Default GestureOverlayView style. |
| `android:gestureStrokeAngleThreshold` | float |  | Minimum curve angle a stroke must contain before it is recognized as a gesture. |
| `android:gestureStrokeLengthThreshold` | float |  | Minimum length of a stroke before it is recognized as a gesture. |
| `android:gestureStrokeSquarenessThreshold` | float |  | Squareness threshold of a stroke before it is recognized as a gesture. |
| `android:gestureStrokeType` | enum | single / multiple | Defines the type of strokes that define a gesture. |
| `android:gestureStrokeWidth` | float |  | Width of the stroke used to draw the gesture. |
| `android:glowDot` | reference |  |  |
| `android:glyphDrawable` | reference |  |  |
| `android:glyphMap` | reference |  |  |
| `android:goIcon` | reference |  | Go button icon. |
| `android:gradientRadius` | float\|fraction\|dimension |  | Radius of the gradient, used only with radial gradient. May be an explicit dimension or a fractional value relative to the shape's minimum dimension. |
| `android:gravity` | flag | top / bottom / left / right / center_vertical / fill_vertical / center_horizontal / fill_horizontal / center / fill / clip_vertical / clip_horizontal / start / end | Specifies how an object should position its content, on both the X and Y axes, within its own bounds. |
| `android:gridViewStyle` | reference |  | Default GridView style. |
| `android:groupIndicator` | reference |  | Indicator shown beside the group View. This can be a stateful Drawable. |


### H


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:hand_hour` | reference |  |  |
| `android:hand_hourTint` | color |  | Tint to apply to the hour hand graphic. |
| `android:hand_hourTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the hour hand graphic tint. |
| `android:hand_minute` | reference |  |  |
| `android:hand_minuteTint` | color |  | Tint to apply to the minute hand graphic. |
| `android:hand_minuteTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the minute hand graphic tint. |
| `android:hand_second` | reference |  |  |
| `android:hand_secondTint` | color |  | Tint to apply to the second hand graphic. |
| `android:hand_secondTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the second hand graphic tint. |
| `android:handle` | reference |  | Identifier for the child that represents the drawer's handle. |
| `android:handwritingBoundsOffsetBottom` | dimension |  | The amount of offset that is applied to the bottom edge of the view's stylus handwriting bounds, which by default is the view's visible bounds. This attribute is mainly used to enlarge the view's handwriting bounds for better user experience. Note that a positive offset means the bounds is extended outwards, and vice versa. See android.view.View#setHandwritingBoundsOffsets The default value is 40dp for android.widget.TextView and android.widget.EditText, and 0dp for all other views. |
| `android:handwritingBoundsOffsetLeft` | dimension |  | The amount of offset that is applied to the left edge of the view's stylus handwriting bounds, which by default is the view's visible bounds. This attribute is mainly used to enlarge the view's handwriting bounds for better user experience. Note that a positive offset means the bounds is extended outwards, and vice versa. See android.view.View#setHandwritingBoundsOffsets The default value is 10dp for android.widget.TextView and android.widget.EditText, and 0dp for other views. |
| `android:handwritingBoundsOffsetRight` | dimension |  | The amount of offset that is applied to the right edge of the view's stylus handwriting bounds, which by default is the view's visible bounds. This attribute is mainly used to enlarge the view's handwriting bounds for better user experience. Note that a positive offset means the bounds is extended outwards, and vice versa. See android.view.View#setHandwritingBoundsOffsets The default value is 10dp for android.widget.TextView and android.widget.EditText, and 0dp for other views. |
| `android:handwritingBoundsOffsetTop` | dimension |  | The amount of offset that is applied to the top edge of the view's stylus handwriting bounds, which by default is the view's visible bounds. This attribute is mainly used to enlarge the view's handwriting bounds for better user experience. Note that a positive offset means the bounds is extended outwards, and vice versa. See android.view.View#setHandwritingBoundsOffsets The default value is 40dp for android.widget.TextView and android.widget.EditText, and 0dp for other views. |
| `android:hapticFeedbackEnabled` | boolean |  | Boolean that controls whether a view should have haptic feedback enabled for events such as long presses. |
| `android:hasRoundedCorners` | boolean |  | Special option for window animations: whether window should have rounded corners. @see ScreenDecorationsUtils#getWindowCornerRadius(Resources) |
| `android:headerAmPmTextAppearance` | reference |  | The text appearance for the AM/PM header. @deprecated Use headerTextColor instead. |
| `android:headerBackground` | color\|reference |  | Default background for the menu header. |
| `android:headerDayOfMonthTextAppearance` | reference |  | The text appearance for the day of month (ex. 28) in the selected date header. [已废弃] Use headerTextColor instead. |
| `android:headerDividersEnabled` | boolean |  | When set to false, the ListView will not draw the divider after each header view. The default value is true. |
| `android:headerLayout` | reference |  | The layout for the Preference Header. This should rarely need to be changed. |
| `android:headerMonthTextAppearance` | reference |  | The text appearance for the month (ex. May) in the selected date header. [已废弃] Use headerTextColor instead. |
| `android:headerRemoveIconIfEmpty` | boolean |  | true if the Icon view will be removed when there is none and thus not showing the fixed margins. |
| `android:headerTextColor` | color |  | The text color for the selected date header text, ex. "2014" or "Tue, Mar 18". This should be a color state list where the activated state will be used when the year picker or day picker is active. |
| `android:headerTimeTextAppearance` | reference |  | The text appearance for the time header. @deprecated Use headerTextColor instead. |
| `android:headerYearTextAppearance` | reference |  | The text appearance for the year (ex. 2014) in the selected date header. [已废弃] Use headerTextColor instead. |
| `android:height` | dimension |  | Makes the TextView be exactly this tall. You could get the same effect by specifying this number in the layout parameters. |
| `android:hideOnContentScroll` | boolean |  | Set true to hide the action bar on a vertical nested scroll of content. |
| `android:hideWheelUntilFocused` | boolean |  | @hide If true then the selector wheel is hidden until the picker has focus. |
| `android:hint` | string |  | Hint text to display when the text is empty. |
| `android:homeAsUpIndicator` | reference |  | Specifies a drawable to use for the 'home as up' indicator. |
| `android:homeLayout` | reference |  | Specifies a layout to use for the "home" section of the action bar. |
| `android:horizontalDivider` | reference |  | Default horizontal divider between rows of menu items. |
| `android:horizontalGap` | dimension\|fraction |  | Default horizontal gap between keys. [已废弃] Copy this definition into your own application project. |
| `android:horizontalProgressLayout` | reference |  |  |
| `android:horizontalScrollViewStyle` | reference |  | Default HorizontalScrollView style. |
| `android:horizontalSpacing` | dimension |  | Defines the default horizontal spacing between columns. |
| `android:hotSpotX` | dimension |  | X coordinate of the icon hot spot. |
| `android:hotSpotY` | dimension |  | Y coordinate of the icon hot spot. |
| `android:hotwordDetectionService` | string |  | The service that provides android.service.voice.HotwordDetectionService. Expect a component name to be provided. @hide @SystemApi |
| `android:htmlDescription` | reference |  | Html description of the accessibility service usage, availability, or limitations (e.g. isn't supported by all apps). |
| `android:hyphenationFrequency` | enum | none / normal / full / normalFast / fullFast | Frequency of automatic hyphenation. |


### I


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:icon` |  |  | The icon of the subtype. |
| `android:iconPreview` | reference |  | The icon to show in the popup preview. [已废弃] Copy this definition into your own application project. |
| `android:iconSpaceReserved` | boolean |  | Whether the space for the preference icon view will be reserved. By default, preference icon view visibility will be set to GONE when there is no icon provided, so the default value of this attribute is false. |
| `android:iconTint` | color |  | Tint to apply to the icon. |
| `android:iconTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the icon tint. |
| `android:iconfactoryBadgeSize` | dimension |  |  |
| `android:iconfactoryIconSize` | dimension |  |  |
| `android:iconifiedByDefault` | boolean |  | The default state of the SearchView. If true, it will be iconified when not in use and expanded when clicked. |
| `android:id` | reference |  | Supply an identifier name for this view, to later retrieve it with android.view.View#findViewById View.findViewById() or android.app.Activity#findViewById Activity.findViewById(). This must be a resource reference; typically you set this using the `@+` syntax to create a new ID resources. For example: `android:id="@+id/my_id"` which allows you to later retrieve the view with `findViewById(R.id.my_id)`. |
| `android:ignoreGravity` | reference |  | Indicates what view should not be affected by gravity. |
| `android:ignoreOffsetTopLimit` | reference |  | By default `ResolverDrawerLayout`’s children views with `layout_ignoreOffset` property set to true have a fixed position in the layout that won’t be affected by the drawer’s movements. This property alternates that behavior. It specifies a child view’s id that will push all ignoreOffset siblings below it when the drawer is moved i.e. setting the top limit the ignoreOffset elements. |
| `android:imageButtonStyle` | reference |  | The style resource to use for an ImageButton. |
| `android:imageWellStyle` | reference |  | The style resource to use for an ImageButton that is an image well. |
| `android:imeActionId` | integer |  | Supply a value for android.view.inputmethod.EditorInfo#actionId EditorInfo.actionId used when an input method is connected to the text view. |
| `android:imeActionLabel` | string |  | Supply a value for android.view.inputmethod.EditorInfo#actionLabel EditorInfo.actionLabel used when an input method is connected to the text view. |
| `android:imeExtractEnterAnimation` | reference |  | Animation to use when showing the fullscreen extract UI after it had previously been hidden. |
| `android:imeExtractExitAnimation` | reference |  | Animation to use when hiding the fullscreen extract UI after it had previously been shown. |
| `android:imeFullscreenBackground` | reference\|color |  | Background to use for entire input method when it is being shown in fullscreen mode with the extract view, to ensure that it completely covers the application. This allows, for example, the candidate view to be hidden while in fullscreen mode without having the application show through behind it. |
| `android:imeOptions` | flag | normal / actionUnspecified / actionNone / actionGo / actionSearch / actionSend / actionNext / actionDone / actionPrevious / flagNoPersonalizedLearning / flagNoFullscreen / flagNavigatePrevious / flagNavigateNext / flagNoExtractUi / flagNoAccessoryAction / flagNoEnterAction / flagForceAscii | Additional features you can enable in an IME associated with an editor to improve the integration with your application. The constants here correspond to those defined by android.view.inputmethod.EditorInfo#imeOptions. |
| `android:imeSubtypeExtraValue` | string |  | The extra value of the subtype. This string can be any string and will be passed to the IME when the framework calls the IME with the subtype. |
| `android:imeSubtypeLocale` | string |  | The locale of the subtype. This string should be a locale (for example en_US and fr_FR) and will be passed to the IME when the framework calls the IME with the subtype. This is also used by the framework to know the supported locales of the IME. |
| `android:imeSubtypeMode` | string |  | The mode of the subtype. This string can be a mode (for example, voice and keyboard) and this string will be passed to the IME when the framework calls the IME with the subtype. android.view.inputmethod.InputMethodSubtype#getLocale() returns the value specified in this attribute. |
| `android:importantForAccessibility` | integer | auto / yes / no / noHideDescendants | Describes whether or not this view is important for accessibility. If it is important, the view fires accessibility events and is reported to accessibility services that query the screen. Note: While not recommended, an accessibility service may decide to ignore this attribute and operate on all views in the view tree. |
| `android:importantForAutofill` | flag | auto / yes / no / yesExcludeDescendants / noExcludeDescendants | Hints the Android System whether the view node associated with this View should be included in a view structure used for autofill purposes. |
| `android:importantForContentCapture` | flag | auto / yes / no / yesExcludeDescendants / noExcludeDescendants | Hints the Android System whether the view node associated with this View should be use for content capture purposes. |
| `android:inAnimation` | reference |  | Identifier for the animation to use when a view is shown. |
| `android:includeFontPadding` | boolean |  | Leave enough room for ascenders and descenders instead of using the font ascent and descent strictly. (Normally true). |
| `android:includeInGlobalSearch` | boolean |  | If provided and `true`, this searchable activity will be included in any global lists of search targets. The default value is `false`. *Optional attribute.*. |
| `android:indeterminate` | boolean |  | Allows to enable the indeterminate mode. In this mode the progress bar plays an infinite looping animation. |
| `android:indeterminateBehavior` | enum | repeat / cycle | Defines how the indeterminate mode should behave when the progress reaches max. Only affects the indeterminate animation if the indeterminate Drawable does not implement android.graphics.drawable.Animatable. |
| `android:indeterminateDrawable` | reference |  | Drawable used for the indeterminate mode. One that implements Animatable offers more control over the animation. |
| `android:indeterminateDuration` | integer |  | Duration of the indeterminate animation. Only affects the indeterminate animation if the indeterminate Drawable does not implement android.graphics.drawable.Animatable. |
| `android:indeterminateOnly` | boolean |  | Restricts to ONLY indeterminate mode (state-keeping progress mode will not work). |
| `android:indeterminateProgressStyle` | reference |  | Specifies a style resource to use for an indeterminate progress spinner. |
| `android:indeterminateTint` | color |  | Tint to apply to the indeterminate progress indicator. |
| `android:indeterminateTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the indeterminate progress indicator tint. |
| `android:indicatorEnd` | dimension |  | The end bound for an item's indicator. To specify a right bound specific to children, use childIndicatorEnd. |
| `android:indicatorLeft` | dimension |  | The left bound for an item's indicator. To specify a left bound specific to children, use childIndicatorLeft. |
| `android:indicatorRight` | dimension |  | The right bound for an item's indicator. To specify a right bound specific to children, use childIndicatorRight. |
| `android:indicatorStart` | dimension |  | The start bound for an item's indicator. To specify a start bound specific to children, use childIndicatorStart. |
| `android:inflatedId` | reference |  | Overrides the id of the inflated View with this value. |
| `android:initialActivityCount` | string |  | The maximal number of items initially shown in the activity list. |
| `android:initialKeyguardLayout` | reference |  | A resource id of a layout. |
| `android:initialLayout` | reference |  | A resource id of a layout. |
| `android:innerRadius` | dimension |  | Inner radius of the ring. When defined, innerRadiusRatio is ignored. |
| `android:innerRadiusRatio` | float |  | Inner radius of the ring expressed as a ratio of the ring's width. For instance, if innerRadiusRatio=9, then the inner radius equals the ring's width divided by 9. This value is ignored if innerRadius is defined. Default value is 9. |
| `android:inputMethod` | string |  | If set, specifies that this TextView should use the specified input method (specified by fully-qualified class name). [已废弃] Use inputType instead. |
| `android:inputType` | flag | none / text / textCapCharacters / textCapWords / textCapSentences / textAutoCorrect / textAutoComplete / textMultiLine / textImeMultiLine / textNoSuggestions / textEnableTextConversionSuggestions / textUri / textEmailAddress / textEmailSubject / textShortMessage / textLongMessage / textPersonName / textPostalAddress / textPassword / textVisiblePassword / textWebEditText / textFilter / textPhonetic / textWebEmailAddress / textWebPassword / number / numberSigned / numberDecimal / numberPassword / phone / datetime / date / time | The type of data being placed in a text field, used to help an input method decide how to let the user enter text. The constants here correspond to those defined by android.text.InputType. Generally you can select a single value, though some can be combined together as indicated. Setting this attribute to anything besides none also implies that the text is editable. |
| `android:inset` | fraction\|dimension |  | Inset of the point icon or rect. |
| `android:insetBottom` | fraction\|dimension |  |  |
| `android:insetLeft` | fraction\|dimension |  |  |
| `android:insetRight` | fraction\|dimension |  |  |
| `android:insetTop` | fraction\|dimension |  |  |
| `android:interactiveUiTimeout` | integer |  | A recommended timeout in milliseconds used in android.view.accessibility.AccessibilityManager#getRecommendedTimeoutMillis(int, int) android.view.accessibility.AccessibilityManager.getRecommendedTimeoutMillis(int, int) to return a suitable value for interactive controls. This setting can be changed at runtime by calling android.accessibilityservice.AccessibilityService#setServiceInfo(android.accessibilityservice.AccessibilityServiceInfo) android.accessibilityservice.AccessibilityService.setServiceInfo(android.accessibilityservice.AccessibilityServiceInfo). |
| `android:internalLayout` | reference |  | @hide The layout of the date picker. |
| `android:internalMaxHeight` | dimension |  | @hide The max height of the NumberPicker. |
| `android:internalMaxWidth` | dimension |  | @hide The max width of the NumberPicker. |
| `android:internalMinHeight` | dimension |  | @hide The min height of the NumberPicker. |
| `android:internalMinWidth` | dimension |  | @hide The min width of the NumberPicker. |
| `android:interpolator` | reference |  | Sets the acceleration curve for the indeterminate animation. Defaults to a linear interpolation. Only affects the indeterminate animation if the indeterminate Drawable does not implement android.graphics.drawable.Animatable. |
| `android:interpolatorX` | reference |  |  |
| `android:interpolatorY` | reference |  |  |
| `android:interpolatorZ` | reference |  |  |
| `android:intro` | reference |  | Detailed intro of the accessibility service purpose or behavior. |
| `android:isAccessibilityTool` | boolean |  | Attribute indicating whether the accessibility service is used to assist users with disabilities. This criteria might be defined by the installer. The default is false. Note: If this flag is false, system will show a notification after a duration to inform the user about the privacy implications of the service. |
| `android:isAlwaysSyncable` | boolean |  | Set to true to tell the SyncManager to automatically call setIsSyncable(..., ..., 1) for the SyncAdapter instead of issuaing an initialization sync to the SyncAdapter. Defaults to false. |
| `android:isAsciiCapable` | boolean |  | Set to `true` if this subtype is ASCII capable. If the subtype is ASCII capable, it should guarantee that the user can input ASCII characters with this subtype. This is important because many password fields only allow ASCII-characters. Note: In order to avoid some known system issues on android.os.Build.VERSION_CODES#P and prior OSes, you may want to include `"AsciiCapable"` in android.R.styleable#InputMethod_Subtype_imeSubtypeExtraValue when you specify `true` to this attribute. |
| `android:isAuxiliary` | boolean |  | Set true if the subtype is auxiliary. An auxiliary subtype won't be shown in the input method selection list in the settings app. InputMethodManager#switchToLastInputMethod will ignore auxiliary subtypes when it chooses a target subtype. |
| `android:isCredential` | boolean |  | Boolean that hints the Android System that the view is credential and associated with CredentialManager |
| `android:isDefault` | boolean |  | Set to true in all of the configurations for which this input method should be considered an option as the default. |
| `android:isIndicator` | boolean |  | Whether this rating bar is an indicator (and non-changeable by the user). |
| `android:isLightTheme` | boolean |  | Specifies that a theme has a light background with dark text on top. |
| `android:isModifier` | boolean |  | Whether this is a modifier key such as Alt or Shift. [已废弃] Copy this definition into your own application project. |
| `android:isRepeatable` | boolean |  | Whether long-pressing on this key will make it repeat. [已废弃] Copy this definition into your own application project. |
| `android:isScrollContainer` | boolean |  | Set this if the view will serve as a scrolling container, meaning that it can be resized to shrink its overall window so that there will be space for an input method. If not set, the default value will be true if "scrollbars" has the vertical scrollbar set, else it will be false. |
| `android:isSticky` | boolean |  | Whether this is a toggle key. [已废弃] Copy this definition into your own application project. |
| `android:isVirtualDeviceOnly` | boolean |  | Specifies if an IME can only be used on a display created by a virtual device. @see android.companion.virtual.VirtualDeviceParams.Builder#setInputMethodComponent @hide @SystemApi @FlaggedApi("android.companion.virtual.flags.vdm_custom_ime") |
| `android:isVrOnly` | boolean |  | Specifies if an IME can only be used while a device is in VR mode or on a dedicated device |
| `android:itemBackground` | color\|reference |  | Default background for each menu item. |
| `android:itemColor` | color\|reference |  |  |
| `android:itemIconDisabledAlpha` | float |  | Default disabled icon alpha for each menu item that shows an icon. |
| `android:itemLayout` | reference |  |  |
| `android:itemPadding` | dimension |  | Specifies padding that should be applied to the left and right sides of system-provided items in the bar. |
| `android:itemTextAppearance` | reference |  | Default appearance of menu item text. |


### J


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:justificationMode` | enum | none / inter_word / inter_character | Mode for justification. |


### K


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:keepDotActivated` | boolean |  | Keep dot in activated state until segment completion |
| `android:keepScreenOn` | boolean |  | Controls whether the view's window should keep the screen on while visible. |
| `android:key` | string |  | The key to store the Preference value. |
| `android:keyBackground` | reference |  | Image for the key. This image needs to be a StateListDrawable, with the following possible states: normal, pressed, checkable, checkable+pressed, checkable+checked, checkable+checked+pressed. [已废弃] Copy this definition into your own application project. |
| `android:keyEdgeFlags` | flag | left / right | Key edge flags. [已废弃] Copy this definition into your own application project. |
| `android:keyHeight` | dimension\|fraction |  | Default height of a key, in pixels or percentage of display width. [已废弃] Copy this definition into your own application project. |
| `android:keyIcon` | reference |  | The icon to display on the key instead of the label. [已废弃] Copy this definition into your own application project. |
| `android:keyLabel` | string |  | The label to display on the key. [已废弃] Copy this definition into your own application project. |
| `android:keyOutputText` | string |  | The string of characters to output when this key is pressed. [已废弃] Copy this definition into your own application project. |
| `android:keyPreviewHeight` | dimension |  | Height of the key press feedback popup. [已废弃] Copy this definition into your own application project. |
| `android:keyPreviewLayout` | reference |  | Layout resource for key press feedback. [已废弃] Copy this definition into your own application project. |
| `android:keyPreviewOffset` | dimension |  | Vertical offset of the key press feedback from the key. [已废弃] Copy this definition into your own application project. |
| `android:keyTextColor` | color |  | Color to use for the label in a key. [已废弃] Copy this definition into your own application project. |
| `android:keyTextSize` | dimension |  | Size of the text for character keys. [已废弃] Copy this definition into your own application project. |
| `android:keyWidth` | dimension\|fraction |  | Default width of a key, in pixels or percentage of display width. [已废弃] Copy this definition into your own application project. |
| `android:keyboardLayout` | reference |  | The key character map file resource. |
| `android:keyboardLayoutType` | enum | qwerty / qwertz / azerty / dvorak / colemak / workman / turkish_q / turkish_f / extended | The layout type of the given keyboardLayout. NOTE: The enum to int value mapping must remain stable |
| `android:keyboardLocale` | string |  | The locales the given keyboard layout corresponds to. This is a list of BCP-47 conformant language tags separated by the delimiter ',' or '\|'. Some examples of language tags are: en-US, zh-Hans-CN, el-Grek-polyton. It includes information for language code, country code, variant, and script code like ‘Latn’, ‘Cyrl’, etc. |
| `android:keyboardMode` | reference |  | Mode of the keyboard. If the mode doesn't match the requested keyboard mode, the row will be skipped. [已废弃] Copy this definition into your own application project. |
| `android:keyboardNavigationCluster` | boolean |  | Whether this view is a root of a keyboard navigation cluster. See android.view.View#setKeyboardNavigationCluster(boolean). |
| `android:keyboardViewStyle` | reference |  | Default KeyboardView style. [已废弃] Copy this definition into your own application project. |
| `android:keycode` | enum | KEYCODE_UNKNOWN KEYCODE_SOFT_LEFT KEYCODE_SOFT_RIGHT KEYCODE_HOME KEYCODE_BACK KEYCODE_CALL KEYCODE_ENDCALL KEYCODE_0 KEYCODE_1 KEYCODE_2 KEYCODE_3 KEYCODE_4 KEYCODE_5 KEYCODE_6 KEYCODE_7 KEYCODE_8 KEYCODE_9 KEYCODE_STAR KEYCODE_POUND KEYCODE_DPAD_UP KEYCODE_DPAD_DOWN KEYCODE_DPAD_LEFT KEYCODE_DPAD_RIGHT KEYCODE_DPAD_CENTER KEYCODE_VOLUME_UP KEYCODE_VOLUME_DOWN KEYCODE_POWER KEYCODE_CAMERA KEYCODE_CLEAR KEYCODE_A KEYCODE_B KEYCODE_C KEYCODE_D KEYCODE_E KEYCODE_F KEYCODE_G KEYCODE_H KEYCODE_I KEYCODE_J KEYCODE_K …(共 319 个) | This enum provides the same keycode values as can be found in android.view.KeyEvent. |


### L


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:lStar` | float |  | Perceptual luminance applied to the base color. From 0 to 100. |
| `android:label` |  |  | The name of the subtype. |
| `android:labelFor` | reference |  | Specifies the id of a view for which this view serves as a label for accessibility purposes. For example, a TextView before an EditText in the UI usually specifies what information is contained in the EditText. Hence, the TextView is a label for the EditText. |
| `android:labelTextSize` | dimension |  | Size of the text for custom keys with some text and no icon. [已废弃] Copy this definition into your own application project. |
| `android:languageSettingsActivity` | string |  | Component name of an activity that allows the user to modify on-screen keyboards variants (e.g. different language or layout) for this service. @FlaggedApi("android.view.inputmethod.ime_switcher_revamp_api") |
| `android:languageTag` | string |  | The BCP-47 Language Tag of the subtype. This replaces android.R.styleable#InputMethod_Subtype_imeSubtypeLocale. |
| `android:lastBaselineToBottomHeight` | dimension |  | Distance from the bottom of the TextView to the last text baseline. If set, this overrides the value set for paddingBottom. |
| `android:launchTaskBehindSourceAnimation` | reference |  | When opening an activity in a new task using Intent.FLAG_ACTIVITY_LAUNCH_BEHIND, this is the animation that is run on the activity of the old task (which is already on the screen and then stays on). |
| `android:launchTaskBehindTargetAnimation` | reference |  | When opening an activity in a new task using Intent/FLAG_ACTIVITY_LAUNCH_BEHIND, this is the animation that is run on the activity of the new task (which is entering the screen and then leaving). |
| `android:layerType` | enum | none / software / hardware | Specifies the type of layer backing this view. The default value is none. Refer to android.view.View#setLayerType(int, android.graphics.Paint) for more information. |
| `android:layout` | reference |  | Supply an identifier for the layout resource to inflate when the ViewStub becomes visible or when forced to do so. The layout resource must be a valid reference to a layout. |
| `android:layoutAnimation` | reference |  | Defines the layout animation to use the first time the ViewGroup is laid out. Layout animations can also be started manually after the first layout. |
| `android:layoutDirection` | enum | ltr / rtl / inherit / locale | Defines the direction of layout drawing. This typically is associated with writing direction of the language script used. The possible values are "ltr" for Left-to-Right, "rtl" for Right-to-Left, "locale", and "inherit" from parent view. If there is nothing to inherit, "locale" is used. "locale" falls back to "en-US". "ltr" is the direction used in "en-US". The default for this attribute is "inherit". |
| `android:layoutLabel` | reference |  | The layout label of the subtype. android.view.inputmethod.InputMethodSubtype#getLayoutDisplayName returns the value specified in this attribute. |
| `android:layoutManager` | string |  |  |
| `android:layoutMode` | enum | clipBounds / opticalBounds | Defines the layout mode of this ViewGroup. |
| `android:layout_above` | reference |  | Positions the bottom edge of this view above the given anchor view ID. Accommodates bottom margin of this view and top margin of anchor view. |
| `android:layout_alignBaseline` | reference |  | Positions the baseline of this view on the baseline of the given anchor view ID. |
| `android:layout_alignBottom` | reference |  | Makes the bottom edge of this view match the bottom edge of the given anchor view ID. Accommodates bottom margin. |
| `android:layout_alignEnd` | reference |  | Makes the end edge of this view match the end edge of the given anchor view ID. Accommodates end margin. |
| `android:layout_alignLeft` | reference |  | Makes the left edge of this view match the left edge of the given anchor view ID. Accommodates left margin. |
| `android:layout_alignParentBottom` | boolean |  | If true, makes the bottom edge of this view match the bottom edge of the parent. Accommodates bottom margin. |
| `android:layout_alignParentEnd` | boolean |  | If true, makes the end edge of this view match the end edge of the parent. Accommodates end margin. |
| `android:layout_alignParentLeft` | boolean |  | If true, makes the left edge of this view match the left edge of the parent. Accommodates left margin. |
| `android:layout_alignParentRight` | boolean |  | If true, makes the right edge of this view match the right edge of the parent. Accommodates right margin. |
| `android:layout_alignParentStart` | boolean |  | If true, makes the start edge of this view match the start edge of the parent. Accommodates start margin. |
| `android:layout_alignParentTop` | boolean |  | If true, makes the top edge of this view match the top edge of the parent. Accommodates top margin. |
| `android:layout_alignRight` | reference |  | Makes the right edge of this view match the right edge of the given anchor view ID. Accommodates right margin. |
| `android:layout_alignStart` | reference |  | Makes the start edge of this view match the start edge of the given anchor view ID. Accommodates start margin. |
| `android:layout_alignTop` | reference |  | Makes the top edge of this view match the top edge of the given anchor view ID. Accommodates top margin. |
| `android:layout_alignWithParentIfMissing` | boolean |  | If set to true, the parent will be used as the anchor when the anchor cannot be be found for layout_toLeftOf, layout_toRightOf, etc. |
| `android:layout_alwaysShow` | boolean |  |  |
| `android:layout_below` | reference |  | Positions the top edge of this view below the given anchor view ID. Accommodates top margin of this view and bottom margin of anchor view. |
| `android:layout_centerHorizontal` | boolean |  | If true, centers this child horizontally within its parent. |
| `android:layout_centerInParent` | boolean |  | If true, centers this child horizontally and vertically within its parent. |
| `android:layout_centerVertical` | boolean |  | If true, centers this child vertically within its parent. |
| `android:layout_childType` | enum | none / widget / challenge / userSwitcher / scrim / widgets / expandChallengeHandle / pageDeleteDropTarget | Some child types have special behavior. |
| `android:layout_column` | integer |  | The index of the column in which this child should be. |
| `android:layout_columnSpan` | integer |  | The column span: the difference between the right and left boundaries delimiting the group of cells occupied by this view. The default is one. See android.widget.GridLayout.Spec. |
| `android:layout_columnWeight` | float |  | The relative proportion of horizontal space that should be allocated to this view during excess space distribution. |
| `android:layout_gravity` | flag | top / bottom / left / right / center_vertical / fill_vertical / center_horizontal / fill_horizontal / center / fill / clip_vertical / clip_horizontal / start / end | Standard gravity constant that a child supplies to its parent. Defines how the child view should be positioned, on both the X and Y axes, within its enclosing layout. |
| `android:layout_hasNestedScrollIndicator` | boolean |  |  |
| `android:layout_height` | dimension | fill_parent / match_parent / wrap_content | Specifies the basic height of the view. This is a required attribute for any view inside of a containing layout manager. Its value may be a dimension (such as "12dip") for a constant height or one of the special constants. |
| `android:layout_ignoreOffset` | boolean |  |  |
| `android:layout_margin` | dimension |  | Specifies extra space on the left, top, right and bottom sides of this view. If both layout_margin and any of layout_marginLeft, layout_marginRight, layout_marginStart, layout_marginEnd, layout_marginTop, and layout_marginBottom are also specified, the layout_margin value will take precedence over the edge-specific values. This space is outside this view's bounds. Margin values should be positive. |
| `android:layout_marginBottom` | dimension |  | Specifies extra space on the bottom side of this view. This space is outside this view's bounds. Margin values should be positive. |
| `android:layout_marginEnd` | dimension |  | Specifies extra space on the end side of this view. This space is outside this view's bounds. Margin values should be positive. |
| `android:layout_marginHorizontal` | dimension |  | Specifies extra space on the left and right sides of this view. Specifying layout_marginHorizontal is equivalent to specifying layout_marginLeft and layout_marginRight. If both layout_marginHorizontal and either/both of layout_marginLeft and layout_marginRight are also specified, the layout_marginHorizontal value will take precedence over the edge-specific values. Also, layout_margin will always take precedence over any of these values, including layout_marginHorizontal. This space is outside this view's bounds. Margin values should be positive. |
| `android:layout_marginLeft` | dimension |  | Specifies extra space on the left side of this view. This space is outside this view's bounds. Margin values should be positive. |
| `android:layout_marginRight` | dimension |  | Specifies extra space on the right side of this view. This space is outside this view's bounds. Margin values should be positive. |
| `android:layout_marginStart` | dimension |  | Specifies extra space on the start side of this view. This space is outside this view's bounds. Margin values should be positive. |
| `android:layout_marginTop` | dimension |  | Specifies extra space on the top side of this view. This space is outside this view's bounds. Margin values should be positive. |
| `android:layout_marginVertical` | dimension |  | Specifies extra space on the top and bottom sides of this view. Specifying layout_marginVertical is equivalent to specifying layout_marginTop and layout_marginBottom with that same value. If both layout_marginVertical and either/both of layout_marginTop and layout_marginBottom are also specified, the layout_marginVertical value will take precedence over the edge-specific values. Also, layout_margin will always take precedence over any of these values, including layout_marginVertical. This space is outside this view's bounds. Margin values should be positive. |
| `android:layout_maxHeight` | dimension |  |  |
| `android:layout_removeBorders` | boolean |  | Padding to use at the top of the prefs content. |
| `android:layout_row` | integer |  | The row boundary delimiting the top of the group of cells occupied by this view. |
| `android:layout_rowSpan` | integer |  | The row span: the difference between the top and bottom boundaries delimiting the group of cells occupied by this view. The default is one. See android.widget.GridLayout.Spec. |
| `android:layout_rowWeight` | float |  | The relative proportion of vertical space that should be allocated to this view during excess space distribution. |
| `android:layout_scale` | float |  |  |
| `android:layout_span` | integer |  | Defines how many columns this child should span. Must be >= 1. |
| `android:layout_toEndOf` | reference |  | Positions the start edge of this view to the end of the given anchor view ID. Accommodates start margin of this view and end margin of anchor view. |
| `android:layout_toLeftOf` | reference |  | Positions the right edge of this view to the left of the given anchor view ID. Accommodates right margin of this view and left margin of anchor view. |
| `android:layout_toRightOf` | reference |  | Positions the left edge of this view to the right of the given anchor view ID. Accommodates left margin of this view and right margin of anchor view. |
| `android:layout_toStartOf` | reference |  | Positions the end edge of this view to the start of the given anchor view ID. Accommodates end margin of this view and start margin of anchor view. |
| `android:layout_weight` | float |  | Indicates how much of the extra space in the LinearLayout is allocated to the view associated with these LayoutParams. Specify 0 if the view should not be stretched. Otherwise the extra pixels will be pro-rated among all views whose weight is greater than 0. |
| `android:layout_width` | dimension | fill_parent / match_parent / wrap_content | Specifies the basic width of the view. This is a required attribute for any view inside of a containing layout manager. Its value may be a dimension (such as "12dip") for a constant width or one of the special constants. |
| `android:layout_x` | dimension |  |  |
| `android:layout_y` | dimension |  |  |
| `android:left` | dimension |  | Amount of left padding inside the gradient shape. |
| `android:leftToRight` | boolean |  |  |
| `android:legacyLayout` | reference |  | @hide The layout of the legacy DatePicker. |
| `android:letterSpacing` | float |  | Text letter-spacing. |
| `android:level` | integer |  | Specifies the initial drawable level in the range 0 to 10000. |
| `android:lightRadius` | dimension |  | @hide The default radius of the light used to project view shadows. |
| `android:lightY` | dimension |  | @hide The default Y position of the light used to project view shadows. |
| `android:lightZ` | dimension |  | @hide The default Z position of the light used to project view shadows. |
| `android:lineBreakStyle` | enum | none / loose / normal / strict | Specifies the strictness of line-breaking rules applied within an element. |
| `android:lineBreakWordStyle` | enum | none / phrase | Specifies the phrase-based breaking opportunities. |
| `android:lineHeight` | dimension |  | Explicit height between lines of text. If set, this will override the values set for lineSpacingExtra and lineSpacingMultiplier. |
| `android:lineSpacingExtra` | dimension |  | Extra spacing between lines of text. The value will not be applied for the last line of text. |
| `android:lineSpacingMultiplier` | float |  | Extra spacing between lines of text, as a multiplier. The value will not be applied for the last line of text. |
| `android:lines` | integer |  | Makes the TextView be exactly this many lines tall. |
| `android:linksClickable` | boolean |  | If set to false, keeps the movement method from being set to the link movement method even if autoLink causes links to be found. |
| `android:listChoiceBackgroundIndicator` | reference |  | Drawable used as a background for selected list items. |
| `android:listChoiceIndicatorMultiple` | reference |  | Drawable to use for multiple choice indicators. |
| `android:listChoiceIndicatorSingle` | reference |  | Drawable to use for single choice indicators. |
| `android:listDivider` | reference |  | The drawable for the list divider. |
| `android:listDividerAlertDialog` | reference |  | The list divider used in alert dialogs. |
| `android:listItemLayout` | reference |  |  |
| `android:listLayout` | reference |  |  |
| `android:listMenuViewStyle` | reference |  | Default menu-style ListView style. |
| `android:listPopupWindowStyle` | reference |  | Default ListPopupWindow style. |
| `android:listPreferredItemHeight` | dimension |  | The preferred list item height. |
| `android:listPreferredItemHeightLarge` | dimension |  | A larger, more robust list item height. |
| `android:listPreferredItemHeightSmall` | dimension |  | A smaller, sleeker list item height. |
| `android:listPreferredItemPaddingEnd` | dimension |  | The preferred padding along the end edge of list items. |
| `android:listPreferredItemPaddingLeft` | dimension |  | The preferred padding along the left edge of list items. |
| `android:listPreferredItemPaddingRight` | dimension |  | The preferred padding along the right edge of list items. |
| `android:listPreferredItemPaddingStart` | dimension |  | The preferred padding along the start edge of list items. |
| `android:listSelector` | color\|reference |  | Drawable used to indicate the currently selected item in the list. |
| `android:listSeparatorTextViewStyle` | reference |  | TextView style for list separators. |
| `android:listViewStyle` | reference |  | Default ListView style. |
| `android:listViewWhiteStyle` | reference |  | ListView with white background. |
| `android:lockPatternStyle` | reference |  |  |
| `android:logo` |  |  | Specifies the drawable used for the application logo. |
| `android:logoDescription` | string |  | A content description string to describe the appearance of the associated logo image. |
| `android:longClickable` | boolean |  | Defines whether this view reacts to long click events. |
| `android:loopViews` | boolean |  | Defines whether the animator loops to the first view once it has reached the end of the list. |


### M


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:magnifierColorOverlay` | color |  |  |
| `android:magnifierElevation` | dimension |  |  |
| `android:magnifierHeight` | dimension |  |  |
| `android:magnifierHorizontalOffset` | dimension |  |  |
| `android:magnifierStyle` | reference |  | Magnifier style. |
| `android:magnifierVerticalOffset` | dimension |  |  |
| `android:magnifierWidth` | dimension |  |  |
| `android:magnifierZoom` | float |  |  |
| `android:majorWeightMax` | float |  |  |
| `android:majorWeightMin` | float |  |  |
| `android:mapViewStyle` | reference |  | Default MapView style. |
| `android:marqueeRepeatLimit` | integer | marquee_forever | The number of times to repeat the marquee animation. Only applied if the TextView has marquee enabled. |
| `android:matchOrder` | string |  | The match order to use for the transition. This is a comma-separated list of values, containing one or more of the following: id, itemId, name, instance. These correspond to android.transition.Transition#MATCH_ID, android.transition.Transition#MATCH_ITEM_ID, android.transition.Transition#MATCH_NAME, and android.transition.Transition#MATCH_INSTANCE, respectively. This corresponds to android.transition.Transition#setMatchOrder(int...). |
| `android:materialColorBackground` | color |  | Dynamic Tokens @hide |
| `android:materialColorControlActivated` | color |  | @hide |
| `android:materialColorControlHighlight` | color |  | @hide |
| `android:materialColorControlNormal` | color |  | @hide |
| `android:materialColorError` | color |  | @hide |
| `android:materialColorErrorContainer` | color |  | @hide |
| `android:materialColorInverseOnSurface` | color |  | @hide |
| `android:materialColorInversePrimary` | color |  | @hide |
| `android:materialColorInverseSurface` | color |  | @hide |
| `android:materialColorOnBackground` | color |  | @hide |
| `android:materialColorOnError` | color |  | @hide |
| `android:materialColorOnErrorContainer` | color |  | @hide |
| `android:materialColorOnPrimary` | color |  | @hide |
| `android:materialColorOnPrimaryContainer` | color |  | @hide |
| `android:materialColorOnPrimaryFixed` | color |  | @hide |
| `android:materialColorOnPrimaryFixedVariant` | color |  | @hide |
| `android:materialColorOnSecondary` | color |  | @hide |
| `android:materialColorOnSecondaryContainer` | color |  | @hide |
| `android:materialColorOnSecondaryFixed` | color |  | @hide |
| `android:materialColorOnSecondaryFixedVariant` | color |  | @hide |
| `android:materialColorOnSurface` | color |  | @hide |
| `android:materialColorOnSurfaceVariant` | color |  | @hide |
| `android:materialColorOnTertiary` | color |  | @hide |
| `android:materialColorOnTertiaryContainer` | color |  | @hide |
| `android:materialColorOnTertiaryFixed` | color |  | @hide |
| `android:materialColorOnTertiaryFixedVariant` | color |  | @hide |
| `android:materialColorOutline` | color |  | @hide |
| `android:materialColorOutlineVariant` | color |  | @hide |
| `android:materialColorPaletteKeyColorNeutral` | color |  | @hide |
| `android:materialColorPaletteKeyColorNeutralVariant` | color |  | @hide |
| `android:materialColorPaletteKeyColorPrimary` | color |  | @hide |
| `android:materialColorPaletteKeyColorSecondary` | color |  | @hide |
| `android:materialColorPaletteKeyColorTertiary` | color |  | @hide |
| `android:materialColorPrimary` | color |  | @hide |
| `android:materialColorPrimaryContainer` | color |  | @hide |
| `android:materialColorPrimaryFixed` | color |  | @hide |
| `android:materialColorPrimaryFixedDim` | color |  | @hide |
| `android:materialColorScrim` | color |  | @hide |
| `android:materialColorSecondary` | color |  | @hide |
| `android:materialColorSecondaryContainer` | color |  | @hide |
| `android:materialColorSecondaryFixed` | color |  | @hide |
| `android:materialColorSecondaryFixedDim` | color |  | @hide |
| `android:materialColorShadow` | color |  | @hide |
| `android:materialColorSurface` | color |  | @hide |
| `android:materialColorSurfaceBright` | color |  | @hide |
| `android:materialColorSurfaceContainer` | color |  | @hide |
| `android:materialColorSurfaceContainerHigh` | color |  | @hide |
| `android:materialColorSurfaceContainerHighest` | color |  | @hide |
| `android:materialColorSurfaceContainerLow` | color |  | @hide |
| `android:materialColorSurfaceContainerLowest` | color |  | @hide |
| `android:materialColorSurfaceDim` | color |  | @hide |
| `android:materialColorSurfaceTint` | color |  | @hide |
| `android:materialColorSurfaceVariant` | color |  | @hide |
| `android:materialColorTertiary` | color |  | @hide |
| `android:materialColorTertiaryContainer` | color |  | @hide |
| `android:materialColorTertiaryFixed` | color |  | @hide |
| `android:materialColorTertiaryFixedDim` | color |  | @hide |
| `android:materialColorTextHintInverse` | color |  | @hide |
| `android:materialColorTextPrimaryInverse` | color |  | @hide |
| `android:materialColorTextPrimaryInverseDisableOnly` | color |  | @hide |
| `android:materialColorTextSecondaryAndTertiaryInverse` | color |  | @hide |
| `android:materialColorTextSecondaryAndTertiaryInverseDisabled` | color |  | @hide |
| `android:max` | integer |  | Defines the maximum value. |
| `android:maxButtonHeight` | dimension |  |  |
| `android:maxCollapsedHeight` | dimension |  |  |
| `android:maxCollapsedHeightSmall` | dimension |  |  |
| `android:maxDate` | string |  | The maximal date shown by this calendar view in mm/dd/yyyy format. |
| `android:maxDrawableHeight` | dimension |  | Maximum width of height drawable. Drawables exceeding this size will be downsampled. |
| `android:maxDrawableWidth` | dimension |  | Maximum width of displayed drawable. Drawables exceeding this size will be downsampled. |
| `android:maxEms` | integer |  | Makes the TextView be at most this many ems wide. |
| `android:maxFileSize` | integer |  | maximum file size for the volume in megabytes, zero or unspecified if it is unbounded. |
| `android:maxHeight` | dimension |  | An optional argument to supply a maximum height for this view. |
| `android:maxItems` | integer |  | Defines the maximum number of items to show. |
| `android:maxItemsPerRow` | integer |  | Defines the maximum number of items per row. |
| `android:maxLength` | integer |  | Set an input filter to constrain the text length to the specified number. |
| `android:maxLevel` | integer |  | The maximum level allowed for this item. |
| `android:maxLines` | integer |  | Makes the TextView be at most this many lines tall. When used on an editable text, the `inputType` attribute's value must be combined with the `textMultiLine` flag for the maxLines attribute to apply. |
| `android:maxLongVersionCode` | string |  | The max version code of the package for which compatibility mode is requested. This corresponds to the long value returned by android.content.pm.PackageInfo#getLongVersionCode() for the target package. |
| `android:maxResizeHeight` | dimension |  | Maximum height that the AppWidget can be resized to. |
| `android:maxResizeWidth` | dimension |  | Maximum width that the AppWidget can be resized to. |
| `android:maxRows` | integer |  | Defines the maximum number of rows displayed. |
| `android:maxWidth` | dimension |  | An optional argument to supply a maximum width for this view. See {see android.widget.ImageView#setMaxWidth} for details. |
| `android:maximumAngle` | float |  | The maximum arc angle in degrees between the start and end points. |
| `android:measureAllChildren` | boolean |  | Determines whether to measure all children or just those in the VISIBLE or INVISIBLE state when measuring. Defaults to false. |
| `android:measureWithLargestChild` | boolean |  | When set to true, all children with a weight will be considered having the minimum size of the largest child. If false, all children are measured normally. |
| `android:mediaRouteButtonStyle` | reference |  | Default style for the MediaRouteButton widget. |
| `android:mediaRouteTypes` | integer | liveAudio / user | The types of media routes the button and its resulting chooser will filter by. |
| `android:menuCategory` | enum | container / system / secondary / alternative | The category applied to all items within this group. (This will be or'ed with the orderInCategory attribute.) |
| `android:mimeType` |  |  | Mime-type handled by this mapping. |
| `android:min` | integer |  | Defines the minimum value. |
| `android:minDate` | string |  | The minimal date shown by this calendar view in mm/dd/yyyy format. |
| `android:minEms` | integer |  | Makes the TextView be at least this many ems wide. |
| `android:minHeight` | dimension |  | Defines the minimum height of the view. It is not guaranteed the view will be able to achieve this minimum height (for example, if its parent layout constrains it with less available height). |
| `android:minLevel` | integer |  | The minimum level allowed for this item. |
| `android:minLines` | integer |  | Makes the TextView be at least this many lines tall. When used on an editable text, the `inputType` attribute's value must be combined with the `textMultiLine` flag for the minLines attribute to apply. |
| `android:minResizeHeight` | dimension |  | Minimum height that the AppWidget can be resized to. |
| `android:minResizeWidth` | dimension |  | Minimum width that the AppWidget can be resized to. |
| `android:minWidth` | dimension |  | Defines the minimum width of the view. It is not guaranteed the view will be able to achieve this minimum width (for example, if its parent layout constrains it with less available width). |
| `android:minimumHorizontalAngle` | float |  | The minimum arc angle in degrees between the start and end points when they are close to horizontal. |
| `android:minimumVerticalAngle` | float |  | The minimum arc angle in degrees between the start and end points when they are close to vertical. |
| `android:minorWeightMax` | float |  |  |
| `android:minorWeightMin` | float |  |  |
| `android:mipMap` | boolean |  | Enables or disables the mipmap hint. See android.graphics.Bitmap#setHasMipMap(boolean) for more information. Default value is false. |
| `android:mirrorForRtl` | boolean |  | Defines if the associated drawables need to be mirrored when in RTL mode. Default is false. |
| `android:mode` | enum | oneLine / collapsing / twoLine |  |
| `android:modifier` | enum | META / CTRL / ALT / SHIFT / SYM / FUNCTION / CAPS_LOCK / NUM_LOCK / SCROLL_LOCK | The values are taken from public constants for modifier state defined in KeyEvent.java. Here we explicitly allow only one modifier bit as value, since this represents the modifier key |
| `android:modifierState` | flag | META / CTRL / ALT / SHIFT / SYM / FUNCTION / CAPS_LOCK / NUM_LOCK / SCROLL_LOCK | @hide |
| `android:monthTextAppearance` | reference |  | The text appearance for the month and year in the calendar header. |
| `android:moreIcon` | reference |  | 'More' icon. |
| `android:mountPoint` | string |  | path to mount point for the storage. |
| `android:mtpReserve` | integer |  | number of megabytes of storage MTP should reserve for free storage (used for emulated storage that is shared with system's data partition). |
| `android:multiChoiceItemLayout` | reference |  |  |


### N


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:name` |  |  | The ISO7816 Application ID. This attribute is mandatory. |
| `android:navigationBarColor` | color |  | The color for the navigation bar. If the color is not opaque, consider setting android.view.View#SYSTEM_UI_FLAG_LAYOUT_STABLE and android.view.View#SYSTEM_UI_FLAG_LAYOUT_HIDE_NAVIGATION. For this to take effect, the window must be drawing the system bar backgrounds with android.R.attr#windowDrawsSystemBarBackgrounds and the navigation bar must not have been requested to be translucent with android.R.attr#windowTranslucentNavigation. Corresponds to android.view.Window#setNavigationBarColor(int). If the color is transparent and the window enforces the navigation bar contrast, the system will determine whether a scrim is necessary and draw one on behalf of the app to ensure that the navigation bar has enough contrast with the contents of this app, and set an appropriate effective bar background accordingly. See: android.R.attr#enforceNavigationBarContrast If the window belongs to an app targeting android.os.Build.VERSION_CODES#VANILLA_ICE_CREAM VANILLA_ICE_CREAM or above, this attribute is ignored. @deprecated Draw proper background behind android.view.WindowInsets.Type#navigationBars() or android.view.WindowInsets.Type#tappableElement() instead. |
| `android:navigationBarDividerColor` | color |  | Shows a thin line of the specified color between the navigation bar and the app content. For this to take effect, the window must be drawing the system bar backgrounds with android.R.attr#windowDrawsSystemBarBackgrounds and the navigation bar must not have been requested to be translucent with android.R.attr#windowTranslucentNavigation. Corresponds to android.view.Window#setNavigationBarDividerColor(int). If the window belongs to an app targeting android.os.Build.VERSION_CODES#VANILLA_ICE_CREAM VANILLA_ICE_CREAM or above, this attribute is ignored. @deprecated Draw proper background behind android.view.WindowInsets.Type#navigationBars() or android.view.WindowInsets.Type#tappableElement() instead. |
| `android:navigationButtonStyle` | reference |  |  |
| `android:navigationContentDescription` | string |  | Text to set as the content description for the navigation button located at the start of the toolbar. |
| `android:navigationIcon` | reference |  | Icon drawable to use for the navigation button located at the start of the toolbar. |
| `android:navigationMode` | enum | normal / listMode / tabMode | The type of navigation to use. |
| `android:needsDefaultBackgrounds` | boolean |  | @hide Whether fullDark, etc. should use default values if null. |
| `android:negativeButtonText` | string |  | The negative button text for the dialog. Set to @null to hide the negative button. |
| `android:nestedScrollingEnabled` | boolean |  | Specifies that this view should permit nested scrolling within a compatible ancestor view. |
| `android:nextClusterForward` | reference |  | Defines the next keyboard navigation cluster. If the reference refers to a view that does not exist or is part of a hierarchy that is invisible, a java.lang.RuntimeException will result when the reference is accessed. |
| `android:nextFocusDown` | reference |  | Defines the next view to give focus to when the next focus is android.view.View#FOCUS_DOWN If the reference refers to a view that does not exist or is part of a hierarchy that is invisible, a java.lang.RuntimeException will result when the reference is accessed. |
| `android:nextFocusForward` | reference |  | Defines the next view to give focus to when the next focus is android.view.View#FOCUS_FORWARD If the reference refers to a view that does not exist or is part of a hierarchy that is invisible, a java.lang.RuntimeException will result when the reference is accessed. |
| `android:nextFocusLeft` | reference |  | Defines the next view to give focus to when the next focus is android.view.View#FOCUS_LEFT. If the reference refers to a view that does not exist or is part of a hierarchy that is invisible, a java.lang.RuntimeException will result when the reference is accessed. |
| `android:nextFocusRight` | reference |  | Defines the next view to give focus to when the next focus is android.view.View#FOCUS_RIGHT If the reference refers to a view that does not exist or is part of a hierarchy that is invisible, a java.lang.RuntimeException will result when the reference is accessed. |
| `android:nextFocusUp` | reference |  | Defines the next view to give focus to when the next focus is android.view.View#FOCUS_UP If the reference refers to a view that does not exist or is part of a hierarchy that is invisible, a java.lang.RuntimeException will result when the reference is accessed. |
| `android:nonInteractiveUiTimeout` | integer |  | A recommended timeout in milliseconds used in android.view.accessibility.AccessibilityManager#getRecommendedTimeoutMillis(int, int) android.view.accessibility.AccessibilityManager.getRecommendedTimeoutMillis(int, int) to return a suitable value for UIs that do not include interactive controls. This setting can be changed at runtime by calling android.accessibilityservice.AccessibilityService#setServiceInfo(android.accessibilityservice.AccessibilityServiceInfo) android.accessibilityservice.AccessibilityService.setServiceInfo(android.accessibilityservice.AccessibilityServiceInfo). |
| `android:notificationHeaderAppNameVisibility` | enum | visible / invisible / gone |  |
| `android:notificationHeaderIconSize` | dimension |  |  |
| `android:notificationHeaderStyle` | reference |  |  |
| `android:notificationHeaderTextAppearance` | reference |  |  |
| `android:notificationTimeout` | integer |  | The minimal period in milliseconds between two accessibility events of the same type are sent to this service. This setting can be changed at runtime by calling android.accessibilityservice.AccessibilityService#setServiceInfo(android.accessibilityservice.AccessibilityServiceInfo) android.accessibilityservice.AccessibilityService.setServiceInfo(android.accessibilityservice.AccessibilityServiceInfo). |
| `android:numColumns` | integer | auto_fit | Defines how many columns to show. |
| `android:numDots` | integer |  |  |
| `android:numStars` | integer |  | The number of stars (or rating items) to show. |
| `android:numberPickerStyle` | reference |  | NumberPicker style. |
| `android:numbersBackgroundColor` | color |  | The background color for the hours/minutes numbers. |
| `android:numbersInnerTextColor` | color |  | The color for the inner hours numbers used in 24-hour mode. This should be a color state list where the activated state will be used when the number is active. |
| `android:numbersSelectorColor` | color |  | The color for the hours/minutes selector. |
| `android:numbersTextColor` | color |  | The color for the hours/minutes numbers. This should be a color state list where the activated state will be used when the number is active. |
| `android:numeric` | flag | integer / signed / decimal | If set, specifies that this TextView has a numeric input method. The default is false. [已废弃] Use inputType instead. |
| `android:numericModifiers` | flag | META / CTRL / ALT / SHIFT / SYM / FUNCTION | The numeric modifier key. This is the modifier when using a numeric (for example, 12-key) keyboard. The values should be kept in sync with KeyEvent |
| `android:numericShortcut` | string |  | The numeric shortcut key. This is the shortcut when using a numeric (for example, 12-key) keyboard. |


### O


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:offset` | float |  | The offset (or ratio) of this current color item inside the gradient. The value is only meaningful when it is between 0 and 1. |
| `android:onClick` | string |  | Name of the method in this View's context to invoke when the view is clicked. This name must correspond to a public method that takes exactly one parameter of type View. For instance, if you specify `android:onClick="sayHello"`, you must declare a `public void sayHello(View v)` method of your context (typically, your Activity). [已废弃] View actually traverses the Context hierarchy looking for the relevant method, which is fragile (an intermediate ContextWrapper adding a same-named method would change behavior) and restricts bytecode optimizers such as R8. Instead, use View.setOnClickListener. |
| `android:oneshot` | boolean |  | If true, the animation will only run a single time and then stop. If false (the default), it will continually run, restarting at the first frame after the last has finished. |
| `android:opacity` | enum | opaque / transparent / translucent | Indicates the opacity of the layer. This can be useful to allow the system to enable drawing optimizations. The default value is translucent. |
| `android:opacityListDivider` | color |  | Opacity used for list divider. |
| `android:opticalInsetBottom` | dimension |  | Bottom optical inset. |
| `android:opticalInsetLeft` | dimension |  | Left optical inset. |
| `android:opticalInsetRight` | dimension |  | Right optical inset. |
| `android:opticalInsetTop` | dimension |  | Top optical inset. |
| `android:order` | integer |  | The order for the Preference (lower values are to be ordered first). If this is not specified, the default ordering will be alphabetic. |
| `android:orderInCategory` | integer |  | The order within the category applied to all items within this group. (This will be or'ed with the category attribute.) |
| `android:ordering` | enum | together / sequentially | Name of the property being animated. |
| `android:orderingFromXml` | boolean |  | Whether to order the Preference under this group as they appear in the XML file. If this is false, the ordering will follow the Preference order attribute and default to alphabetic for those without the order attribute. |
| `android:orientation` | enum | horizontal / vertical | Standard orientation constant. |
| `android:outAnimation` | reference |  | Identifier for the animation to use when a view is hidden. |
| `android:outKeycode` | enum | KEYCODE_UNKNOWN KEYCODE_SOFT_LEFT KEYCODE_SOFT_RIGHT KEYCODE_HOME KEYCODE_BACK KEYCODE_CALL KEYCODE_ENDCALL KEYCODE_0 KEYCODE_1 KEYCODE_2 KEYCODE_3 KEYCODE_4 KEYCODE_5 KEYCODE_6 KEYCODE_7 KEYCODE_8 KEYCODE_9 KEYCODE_STAR KEYCODE_POUND KEYCODE_DPAD_UP KEYCODE_DPAD_DOWN KEYCODE_DPAD_LEFT KEYCODE_DPAD_RIGHT KEYCODE_DPAD_CENTER KEYCODE_VOLUME_UP KEYCODE_VOLUME_DOWN KEYCODE_POWER KEYCODE_CAMERA KEYCODE_CLEAR KEYCODE_A KEYCODE_B KEYCODE_C KEYCODE_D KEYCODE_E KEYCODE_F KEYCODE_G KEYCODE_H KEYCODE_I KEYCODE_J KEYCODE_K …(共 319 个) | @hide same as keycode enum defined above, but to be used to define keycode output. (redefining it to allow keycode and outKeycode to be part of same styleable attribute) |
| `android:outlineAmbientShadowColor` | color |  | Sets the color of the ambient shadow that is drawn when the view has a positive Z or elevation value. By default the shadow color is black. Generally, this color will be opaque so the intensity of the shadow is consistent between different views with different colors. The opacity of the final ambient shadow is a function of the shadow caster height, the alpha channel of the outlineAmbientShadowColor (typically opaque), and the android.R.attr#ambientShadowAlpha theme attribute. |
| `android:outlineProvider` | enum | background / none / bounds / paddedBounds | ViewOutlineProvider used to determine the View's Outline. |
| `android:outlineSpotShadowColor` | color |  | Sets the color of the spot shadow that is drawn when the view has a positive Z or elevation value. By default the shadow color is black. Generally, this color will be opaque so the intensity of the shadow is consistent between different views with different colors. The opacity of the final spot shadow is a function of the shadow caster height, the alpha channel of the outlineSpotShadowColor (typically opaque), and the android.R.attr#spotShadowAlpha theme attribute. |
| `android:overScrollFooter` | reference\|color |  | Drawable to draw below list content. |
| `android:overScrollHeader` | reference\|color |  | Drawable to draw above list content. |
| `android:overScrollMode` | enum | always / ifContentScrolls / never | Defines over-scrolling behavior. This property is used only if the View is scrollable. Over-scrolling is the ability for the user to receive feedback when attempting to scroll beyond meaningful content. |
| `android:overlapAnchor` | boolean |  | Whether the popup window should overlap its anchor view. |
| `android:overridesImplicitlyEnabledSubtype` | boolean |  | Set true when this subtype should be selected by default if no other subtypes are selected explicitly. Note that a subtype with this parameter being true will not be shown in the subtypes list. |


### P


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:packageNames` | string |  | Comma separated package names from which this service would like to receive events (leave out for all packages). android.accessibilityservice.AccessibilityService#setServiceInfo(android.accessibilityservice.AccessibilityServiceInfo) android.accessibilityservice.AccessibilityService.setServiceInfo(android.accessibilityservice.AccessibilityServiceInfo). |
| `android:padding` | dimension |  | Sets the padding, in pixels, of all four edges. Padding is defined as space between the edges of the view and the view's content. This value will take precedence over any of the edge-specific values (paddingLeft, paddingTop, paddingRight, paddingBottom, paddingHorizontal and paddingVertical), but will not override paddingStart or paddingEnd, if set. A view's size will include its padding. If a android.R.attr#background is provided, the padding will initially be set to that (0 if the drawable does not have padding). Explicitly setting a padding value will override the corresponding padding found in the background. |
| `android:paddingBottom` | dimension |  | Sets the padding, in pixels, of the bottom edge; see android.R.attr#padding. |
| `android:paddingBottomNoButtons` | dimension |  | Bottom padding to use when no buttons are present. |
| `android:paddingEnd` | dimension |  | Sets the padding, in pixels, of the end edge; see android.R.attr#padding. |
| `android:paddingHorizontal` | dimension |  | Sets the padding, in pixels, of the left and right edges; see android.R.attr#padding. This value will take precedence over paddingLeft and paddingRight, but not paddingStart or paddingEnd (if set). |
| `android:paddingLeft` | dimension |  | Sets the padding, in pixels, of the left edge; see android.R.attr#padding. |
| `android:paddingMode` | enum | nest / stack | Indicates how layer padding should affect the bounds of subsequent layers. The default padding mode value is nest. |
| `android:paddingRight` | dimension |  | Sets the padding, in pixels, of the right edge; see android.R.attr#padding. |
| `android:paddingStart` | dimension |  | Sets the padding, in pixels, of the start edge; see android.R.attr#padding. |
| `android:paddingTop` | dimension |  | Sets the padding, in pixels, of the top edge; see android.R.attr#padding. |
| `android:paddingTopNoTitle` | dimension |  | Top padding to use when no title is present. |
| `android:paddingVertical` | dimension |  | Sets the padding, in pixels, of the top and bottom edges; see android.R.attr#padding. This value will take precedence over paddingTop and paddingBottom, if set. |
| `android:pageSpacing` | dimension |  | The space between adjacent pages of the PagedView. |
| `android:panelBackground` | reference\|color |  | The background of a panel when it is inset from the left and right edges of the screen. |
| `android:panelColorBackground` | reference\|color |  | Color that matches (as closely as possible) the panel background. |
| `android:panelColorForeground` | reference\|color |  | Default color of foreground panel imagery. |
| `android:panelFullBackground` | reference\|color |  | The background of a panel when it extends to the left and right edges of the screen. |
| `android:panelMenuIsCompact` | boolean |  |  |
| `android:panelMenuListTheme` | reference |  |  |
| `android:panelMenuListWidth` | dimension |  |  |
| `android:panelTextAppearance` | reference |  | Default appearance of panel text. |
| `android:password` | boolean |  | Whether the characters of the field are displayed as password dots instead of themselves. [已废弃] Use inputType instead. |
| `android:passwordsActivity` | string |  | Fully qualified class name of an activity that allows the user to view any passwords saved by this service. |
| `android:pathColor` | color\|reference |  | Color to use when drawing LockPatternView paths. |
| `android:pathData` | string |  | The specification of the operations that define the path. |
| `android:patternPathData` | string |  | The path string describing the pattern to use for the PathPathMotion. |
| `android:persistent` |  |  | Whether the Preference stores its value to the storage. |
| `android:persistentDrawingCache` | flag | none / animation / scrolling / all | Defines the persistence of the drawing cache. The drawing cache might be enabled by a ViewGroup for all its children in specific situations (for instance during a scrolling.) This property lets you persist the cache in memory after its initial usage. Persisting the cache consumes more memory but may prevent frequent garbage collection if the cache is created over and over again. By default the persistence is set to scrolling. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:phoneNumber` | boolean |  | If set, specifies that this TextView has a phone number input method. The default is false. [已废弃] Use inputType instead. |
| `android:physicalKeyboardHintLanguageTag` | string |  | The BCP-47 Language Tag of the preferred physical keyboard of the subtype. If it's not specified, android.R.styleable#InputMethod_Subtype_languageTag will be used. See also android.view.inputmethod.InputMethodSubtype#getPhysicalKeyboardHintLanguageTag. |
| `android:physicalKeyboardHintLayoutType` | string |  | The layout type of the preferred physical keyboard of the subtype. It matches the layout type string in the keyboard layout definition. See also android.view.inputmethod.InputMethodSubtype#getPhysicalKeyboardHintLayoutType. |
| `android:pivotX` | float\|fraction |  | The X coordinate of the center of rotation of a group. |
| `android:pivotY` | float\|fraction |  | The Y coordinate of the center of rotation of a group. |
| `android:pointerIcon` | enum | none / arrow / context_menu / hand / help / wait / cell / crosshair / text / vertical_text / alias / copy / no_drop / all_scroll / horizontal_double_arrow / vertical_double_arrow / top_right_diagonal_double_arrow / top_left_diagonal_double_arrow / zoom_in / zoom_out / grab / grabbing / handwriting |  |
| `android:pointerIconAlias` | reference |  | Reference to a pointer drawable with STYLE_ALIAS. |
| `android:pointerIconAllScroll` | reference |  | Reference to a pointer drawable with STYLE_ALL_SCROLL. |
| `android:pointerIconArrow` | reference |  | Reference to a pointer icon drawable with STYLE_ARROW. |
| `android:pointerIconCell` | reference |  | Reference to a pointer drawable with STYLE_CELL. |
| `android:pointerIconContextMenu` | reference |  | Reference to a pointer drawable with STYLE_CONTEXT_MENU. |
| `android:pointerIconCopy` | reference |  | Reference to a pointer drawable with STYLE_COPY. |
| `android:pointerIconCrosshair` | reference |  | Reference to a pointer drawable with STYLE_CROSSHAIR. |
| `android:pointerIconGrab` | reference |  | Reference to a pointer drawable with STYLE_GRAB. |
| `android:pointerIconGrabbing` | reference |  | Reference to a pointer drawable with STYLE_GRABBING. |
| `android:pointerIconHand` | reference |  | Reference to a pointer drawable with STYLE_HAND. |
| `android:pointerIconHandwriting` | reference |  | Reference to a pointer drawable with HANDWRITING. |
| `android:pointerIconHelp` | reference |  | Reference to a pointer drawable with STYLE_HELP. |
| `android:pointerIconHorizontalDoubleArrow` | reference |  | Reference to a pointer drawable with STYLE_HORIZONTAL_DOUBLE_ARROW. |
| `android:pointerIconNodrop` | reference |  | Reference to a pointer drawable with STYLE_NODROP. |
| `android:pointerIconSpotAnchor` | reference |  | Reference to a pointer icon drawable with STYLE_SPOT_ANCHOR. |
| `android:pointerIconSpotHover` | reference |  | Reference to a pointer icon drawable with STYLE_SPOT_HOVER. |
| `android:pointerIconSpotTouch` | reference |  | Reference to a pointer icon drawable with STYLE_SPOT_TOUCH. |
| `android:pointerIconText` | reference |  | Reference to a pointer drawable with STYLE_TEXT. |
| `android:pointerIconTopLeftDiagonalDoubleArrow` | reference |  | Reference to a pointer drawable with STYLE_TOP_LEFT_DIAGONAL_DOUBLE_ARROW. |
| `android:pointerIconTopRightDiagonalDoubleArrow` | reference |  | Reference to a pointer drawable with STYLE_TOP_RIGHT_DIAGONAL_DOUBLE_ARROW. |
| `android:pointerIconVectorFill` | color |  |  |
| `android:pointerIconVectorFillInverse` | color |  |  |
| `android:pointerIconVectorStroke` | color |  |  |
| `android:pointerIconVectorStrokeInverse` | color |  |  |
| `android:pointerIconVerticalDoubleArrow` | reference |  | Reference to a pointer drawable with STYLE_VERTICAL_DOUBLE_ARROW. |
| `android:pointerIconVerticalText` | reference |  | Reference to a pointer drawable with STYLE_VERTICAL_TEXT. |
| `android:pointerIconWait` | reference |  | Reference to a pointer drawable with STYLE_WAIT. |
| `android:pointerIconZoomIn` | reference |  | Reference to a pointer drawable with STYLE_ZOOM_IN. |
| `android:pointerIconZoomOut` | reference |  | Reference to a pointer drawable with STYLE_ZOOM_OUT. |
| `android:popupAnimationStyle` | reference |  | The animation style to use for the popup window. |
| `android:popupBackground` | reference\|color |  | The background to use for the popup window. |
| `android:popupCharacters` | string |  | The characters to display in the popup keyboard. [已废弃] Copy this definition into your own application project. |
| `android:popupElevation` | dimension |  | Window elevation to use for the popup window. |
| `android:popupEnterTransition` | reference |  | Transition used to move views into the popup window. |
| `android:popupExitTransition` | reference |  | Transition used to move views out of the popup window. |
| `android:popupKeyboard` | reference |  | The XML keyboard layout of any popup keyboard. [已废弃] Copy this definition into your own application project. |
| `android:popupLayout` | reference |  | Layout resource for popup keyboards. [已废弃] Copy this definition into your own application project. |
| `android:popupMenuStyle` | reference |  | Default PopupMenu style. |
| `android:popupPromptView` | reference |  | Reference to a layout to use for displaying a prompt in the dropdown for spinnerMode="dropdown". This layout must contain a TextView with the id `@android:id/text1` to be populated with the prompt text. |
| `android:popupTheme` | reference |  | Theme to use for the completion popup window. |
| `android:popupWindowStyle` | reference |  | Default PopupWindow style. |
| `android:position` | enum | floating / atThumb / aboveThumb | Position of section header preview. |
| `android:positiveButtonText` | string |  | The positive button text for the dialog. Set to @null to hide the positive button. |
| `android:preferKeepClear` | boolean |  | Sets a preference to keep the bounds of this view clear from floating windows above this view's window. This informs the system that the view is considered a vital area for the user and that ideally it should not be covered. Setting this is only appropriate for UI where the user would likely take action to uncover it. The system will try to respect this, but when not possible will ignore it. This is equivalent to android.view.View#setPreferKeepClear. |
| `android:preferenceActivityStyle` | reference |  | Default style for the PreferenceActivity. |
| `android:preferenceCategoryStyle` | reference |  | Default style for PreferenceCategory. |
| `android:preferenceFragmentListStyle` | reference |  | Preference fragment list style |
| `android:preferenceFragmentPaddingSide` | dimension |  | Preference fragment padding side |
| `android:preferenceFragmentStyle` | reference |  | Default style for Headers pane in PreferenceActivity. |
| `android:preferenceFrameLayoutStyle` | reference |  | Preference frame layout styles. |
| `android:preferenceHeaderPanelStyle` | reference |  | Preference headers panel style |
| `android:preferenceInformationStyle` | reference |  | Default style for informational Preference. |
| `android:preferenceLayoutChild` | reference |  | The preference layout that has the child/tabbed effect. |
| `android:preferenceListStyle` | reference |  | Preference list style |
| `android:preferencePanelStyle` | reference |  | Preference panel style |
| `android:preferenceScreenStyle` | reference |  | Default style for PreferenceScreen. |
| `android:preferenceStyle` | reference |  | Default style for Preference. |
| `android:presentationTheme` | reference |  | Theme to use for presentations spawned from this theme. |
| `android:preserveIconSpacing` | boolean |  | Whether space should be reserved in layout when an icon is missing. |
| `android:previewImage` | reference |  | A preview, in a drawable resource id, of what the AppWidget will look like after it's configured. If not supplied, the AppWidget's icon will be used. |
| `android:previewLayout` | reference |  | The layout resource id of a preview of what the AppWidget will look like after it's configured. Unlike previewImage, previewLayout can better showcase AppWidget in different locales, system themes, display sizes & density etc. If supplied, this will take precedence over the previewImage on supported widget hosts. Otherwise, previewImage will be used. |
| `android:primary` | boolean |  | true if the storage is the primary external storage. |
| `android:primaryContentAlpha` | float |  | The alpha applied to the foreground color to create the primary text color. |
| `android:privateImeOptions` | string |  | An addition content type description to supply to the input method attached to the text view, which is private to the implementation of the input method. This simply fills in the android.view.inputmethod.EditorInfo#privateImeOptions EditorInfo.privateImeOptions field when the input method is connected. |
| `android:productId` | integer |  | The product ID of the hardware the given layout corresponds to. @hide |
| `android:progress` | integer |  | Defines the default progress value, between 0 and max. |
| `android:progressBackgroundTint` | color |  | Tint to apply to the progress indicator background. |
| `android:progressBackgroundTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the progress indicator background tint. |
| `android:progressBarCornerRadius` | dimension |  | Corner radius of progress bars. |
| `android:progressBarPadding` | dimension |  | Specifies the horizontal padding on either end for an embedded progress bar. |
| `android:progressBarStyle` | reference |  | Default ProgressBar style. This is a medium circular progress bar. |
| `android:progressBarStyleHorizontal` | reference |  | Horizontal ProgressBar style. This is a horizontal progress bar. |
| `android:progressBarStyleInverse` | reference |  | Inverse ProgressBar style. This is a medium circular progress bar. |
| `android:progressBarStyleLarge` | reference |  | Large ProgressBar style. This is a large circular progress bar. |
| `android:progressBarStyleLargeInverse` | reference |  | Large inverse ProgressBar style. This is a large circular progress bar. |
| `android:progressBarStyleSmall` | reference |  | Small ProgressBar style. This is a small circular progress bar. |
| `android:progressBarStyleSmallInverse` | reference |  | Small inverse ProgressBar style. This is a small circular progress bar. |
| `android:progressBarStyleSmallTitle` | reference |  | Small ProgressBar in title style. This is a small circular progress bar that will be placed in title bars. |
| `android:progressDrawable` | reference |  | Drawable used for the progress mode. |
| `android:progressLayout` | reference |  |  |
| `android:progressTint` | color |  | Tint to apply to the progress indicator. |
| `android:progressTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the progress indicator tint. |
| `android:prompt` | reference |  | The prompt to display when the spinner's dialog is shown. |
| `android:propertyName` | string |  | Name of the property being animated. |
| `android:propertyXName` | string |  | Name of the property being animated as the X coordinate of the pathData. |
| `android:propertyYName` | string |  | Name of the property being animated as the Y coordinate of the pathData. |


### Q


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:queryActionMsg` | string |  | If you wish to handle an action key during normal search query entry, you must define an action string here. This will be added to the android.content.Intent#ACTION_SEARCH ACTION_SEARCH intent that is passed to your searchable activity. To examine the string, use android.content.Intent#getStringExtra getStringExtra(SearchManager.ACTION_MSG). *Optional attribute.* |
| `android:queryAfterZeroResults` | boolean |  | If provided and `true`, this searchable activity will be invoked for all queries in a particular session. If set to `false` and the activity returned zero results for a query, it will not be invoked again in that session for supersets of that zero-results query. For example, if the activity returned zero results for "bo", it would not be queried again for "bob". The default value is `false`. *Optional attribute.*. |
| `android:queryBackground` | reference |  | Background for the section containing the search query. |
| `android:queryHint` | string |  | An optional query hint string to be displayed in the empty query field. |
| `android:quickContactBadgeOverlay` | reference |  | Drawable used as an overlay on top of quickcontact photos. |
| `android:quickContactBadgeStyleSmallWindowLarge` | reference |  | Default quickcontact badge style with large quickcontact window. |
| `android:quickContactBadgeStyleSmallWindowMedium` | reference |  | Default quickcontact badge style with medium quickcontact window. |
| `android:quickContactBadgeStyleSmallWindowSmall` | reference |  | Default quickcontact badge style with small quickcontact window. |
| `android:quickContactBadgeStyleWindowLarge` | reference |  | Default quickcontact badge style with large quickcontact window. |
| `android:quickContactBadgeStyleWindowMedium` | reference |  | Default quickcontact badge style with medium quickcontact window. |
| `android:quickContactBadgeStyleWindowSmall` | reference |  | Default quickcontact badge style with small quickcontact window. |
| `android:quickContactWindowSize` | enum | modeSmall / modeMedium / modeLarge |  |


### R


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:radioButtonStyle` | reference |  | Default RadioButton style. |
| `android:radius` | dimension |  | Defines the radius of the four corners. |
| `android:rating` | float |  | The rating to set by default. |
| `android:ratingBarStyle` | reference |  | Default RatingBar style. |
| `android:ratingBarStyleIndicator` | reference |  | Indicator RatingBar style. |
| `android:ratingBarStyleSmall` | reference |  | Small indicator RatingBar style. |
| `android:recognitionService` | string |  | The service that provides voice recognition. This is required. On Android 11 and earlier, this must be a valid RecognitionService. From Android 12 onward, this attribute does nothing. However, we still require it to be set to something to reduce the risk that an app with an unspecified value gets pushed to older platform versions, where it will cause a boot loop. To make sure developers don't miss it, the system will reset the current assistant if this isn't specified. |
| `android:recycleEnabled` | boolean |  | Whether the preference has enabled to have its view recycled when used in the list view. This is true by default. |
| `android:regularColor` | color\|reference |  | The regular pattern color |
| `android:relativeTimeDisambiguationText` | flag | past / future | For relative times, controls what kinds of times get disambiguation text. The default value is "future". Does nothing if showRelative=false. |
| `android:relativeTimeUnitDisplayLength` | enum | shortest / medium | For relative times, sets the length of the time unit displayed (minutes, hours, etc.). Does nothing if showRelative=false. |
| `android:removable` | boolean |  | true if the storage is removable. |
| `android:removeBeforeMRelease` | integer |  | Placeholder for a deleted attribute. This should be removed before M release. |
| `android:reparent` | boolean |  | Tells ChangeTransform to track parent changes. Default is true. Corresponds to android.transition.ChangeTransform#setReparent(boolean). |
| `android:reparentWithOverlay` | boolean |  | A parent change should use an overlay or affect the transform of the transitionining View. Default is true. Corresponds to android.transition.ChangeTransform#setReparentWithOverlay(boolean). |
| `android:repeatCount` | integer | infinite | Replace the loop count in the encoded data. A repeat count of 0 means that the animation will play once, regardless of the number of times specified in the encoded data. Setting this to infinite (-1) will result in the animation repeating as long as it is displayed (once start() is called). |
| `android:repeatMode` | enum | restart / reverse | Defines the animation behavior when it reaches the end and the repeat count is greater than 0 or infinite. The default value is restart. |
| `android:requireDeviceScreenOn` | boolean |  | Whether the device must be screen on before routing data to this service. The default is true. |
| `android:requireDeviceUnlock` | boolean |  | Whether the device must be unlocked before routing data to this service. The default is false. |
| `android:requiresFadingEdge` | flag | none / horizontal / vertical | Defines which edges should be faded on scrolling. |
| `android:resOutColor` | color |  | Color of the res-out outline. |
| `android:resizeClip` | boolean |  | Resize the view by adjusting the clipBounds rather than changing the dimensions of the view itself. The default value is false. |
| `android:resizeMode` | integer | none / horizontal / vertical | Optional parameter which indicates if and how this widget can be resized. Supports combined values using \| operator. |
| `android:restrictionType` | enum | hidden / bool / choice / multi-select / integer / string / bundle / bundle_array |  |
| `android:reverseLayout` | boolean |  |  |
| `android:reversible` | boolean |  | Whether this transition is reversible. |
| `android:right` | dimension |  | Amount of right padding inside the gradient shape. |
| `android:ringtonePreferenceStyle` | reference |  | Default style for RingtonePreference. |
| `android:ringtoneType` | flag | ringtone / notification / alarm / all | Which ringtone type(s) to show in the picker. |
| `android:rotation` | float |  | rotation of the view, in degrees. |
| `android:rotationX` | float |  | rotation of the view around the x axis, in degrees. |
| `android:rotationY` | float |  | rotation of the view around the y axis, in degrees. |
| `android:rowCount` | integer |  | The maximum number of rows to create when automatically positioning children. |
| `android:rowDelay` | float\|fraction |  | Fraction of the animation duration used to delay the beginning of the animation of each row. |
| `android:rowEdgeFlags` | flag | top / bottom | Row edge flags. [已废弃] Copy this definition into your own application project. |
| `android:rowHeight` | dimension |  | Defines the height of each row. |
| `android:rowOrderPreserved` | boolean |  | When set to true, forces row boundaries to appear in the same order as row indices. The default is true. See android.widget.GridLayout#setRowOrderPreserved(boolean). |


### S


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:saveEnabled` | boolean |  | If false, no state will be saved for this view when it is being frozen. The default is true, allowing the view to be saved (however it also must have an ID assigned to it for its state to be saved). Setting this to false only disables the state for this view, not for its children which may still be saved. |
| `android:scaleGravity` | flag | top / bottom / left / right / center_vertical / fill_vertical / center_horizontal / fill_horizontal / center / fill / clip_vertical / clip_horizontal / start / end | Specifies where the drawable is positioned after scaling. The default value is left. |
| `android:scaleHeight` | string |  | Scale height, expressed as a percentage of the drawable's bound. The value's format is XX%. For instance: 100%, 12.5%, etc. |
| `android:scaleType` | enum | matrix / fitXY / fitStart / fitCenter / fitEnd / center / centerCrop / centerInside | Controls how the image should be resized or moved to match the size of this ImageView. See android.widget.ImageView.ScaleType |
| `android:scaleWidth` | string |  | Scale width, expressed as a percentage of the drawable's bound. The value's format is XX%. For instance: 100%, 12.5%, etc. |
| `android:scaleX` | float |  | scale of the view in the x direction. |
| `android:scaleY` | float |  | scale of the view in the y direction. |
| `android:screenLayout` | reference |  | The layout for the PreferenceScreen. This should rarely need to be changed. |
| `android:screenReaderFocusable` | boolean |  | Whether this view should be treated as a focusable unit by screen reader accessibility tools. See android.view.View#setScreenReaderFocusable(boolean). The default value, `false`, leaves the screen reader to consider other signals, such as focusability or the presence of text, to decide what it focus. |
| `android:scrollCaptureHint` | flag | auto / include / exclude / excludeDescendants | Hints the Android System whether the this View should be considered a scroll capture target. |
| `android:scrollHorizontally` | boolean |  | Whether the text is allowed to be wider than the view (and therefore can be scrolled horizontally). |
| `android:scrollIndicatorPaddingLeft` | dimension |  | The padding for the scroll indicator area. |
| `android:scrollIndicatorPaddingRight` | dimension |  |  |
| `android:scrollIndicators` | flag | none / top / bottom / left / right / start / end | Defines which scroll indicators should be displayed when the view can be scrolled. Multiple values may be combined using logical OR, for example "top\|bottom". |
| `android:scrollViewStyle` | reference |  | Default ScrollView style. |
| `android:scrollX` | dimension |  | The initial horizontal scroll offset, in pixels. |
| `android:scrollY` | dimension |  | The initial vertical scroll offset, in pixels. |
| `android:scrollbarAlwaysDrawHorizontalTrack` | boolean |  | Defines whether the horizontal scrollbar track should always be drawn. |
| `android:scrollbarAlwaysDrawVerticalTrack` | boolean |  | Defines whether the vertical scrollbar track should always be drawn. |
| `android:scrollbarDefaultDelayBeforeFade` | integer |  | Defines the delay in milliseconds that a scrollbar waits before fade out. |
| `android:scrollbarFadeDuration` | integer |  | Defines the delay in milliseconds that a scrollbar takes to fade out. |
| `android:scrollbarSize` | dimension |  | Sets the width of vertical scrollbars and height of horizontal scrollbars. |
| `android:scrollbarStyle` | enum | insideOverlay / insideInset / outsideOverlay / outsideInset | Controls the scrollbar style and position. The scrollbars can be overlaid or inset. When inset, they add to the padding of the view. And the scrollbars can be drawn inside the padding area or on the edge of the view. For example, if a view has a background drawable and you want to draw the scrollbars inside the padding specified by the drawable, you can use insideOverlay or insideInset. If you want them to appear at the edge of the view, ignoring the padding, then you can use outsideOverlay or outsideInset. |
| `android:scrollbarThumbHorizontal` | reference |  | Defines the horizontal scrollbar thumb drawable. |
| `android:scrollbarThumbVertical` | reference |  | Defines the vertical scrollbar thumb drawable. |
| `android:scrollbarTrackHorizontal` | reference |  | Defines the horizontal scrollbar track drawable. |
| `android:scrollbarTrackVertical` | reference |  | Defines the vertical scrollbar track drawable. |
| `android:scrollbars` | flag | none / horizontal / vertical | Defines which scrollbars should be displayed on scrolling or not. |
| `android:scrollingCache` | boolean |  | When set to true, the list uses a drawing cache during scrolling. This makes the rendering faster but uses more memory. The default value is true. |
| `android:searchButtonText` | string |  | If supplied, this string will be displayed as the text of the "Search" button. *Optional attribute.* [已废弃] This will create a non-standard UI appearance, because the search bar UI is changing to use only icons for its buttons. |
| `android:searchDialogTheme` | reference |  | Theme to use for Search Dialogs. |
| `android:searchHintIcon` | reference |  | Search icon displayed as a text field hint. |
| `android:searchIcon` | reference |  | Search icon. |
| `android:searchKeyphrase` | string |  | The actual keyphrase/hint text, or empty if not keyphrase dependent. @hide |
| `android:searchKeyphraseId` | integer |  | A globally unique ID for the keyphrase. @hide |
| `android:searchKeyphraseRecognitionFlags` | flag | none / voiceTrigger / userIdentification | Flags for supported recognition modes. @hide |
| `android:searchKeyphraseSupportedLocales` | string |  | A comma separated list of BCP-47 language tag for locales that are supported for this keyphrase, or empty if not locale dependent. @hide |
| `android:searchMode` | flag | showSearchLabelAsBadge / showSearchIconAsBadge / queryRewriteFromData / queryRewriteFromText | Additional features are controlled by mode bits in this field. Omitting this field, or setting to zero, provides default behavior. *Optional attribute.* |
| `android:searchResultHighlightColor` | color |  | Color of search results highlight. This color is typically used when TextView/EditText shows search result in-app text search invoked with Ctrl+F. |
| `android:searchResultListItemHeight` | dimension |  | The list item height for search results. @hide |
| `android:searchSettingsDescription` | string |  | If provided, this string will be used to describe the searchable item in the searchable items settings within system search settings. *Optional attribute.* |
| `android:searchSuggestAuthority` | string |  | If provided, this is the trigger indicating that the searchable activity provides suggestions as well. The value must be a fully-qualified content provider authority (for example, "com.example.android.apis.SuggestionProvider") and should match the "android:authorities" tag in your content provider's manifest entry. *Optional attribute.* |
| `android:searchSuggestIntentAction` | string |  | If provided, and not overridden by an action in the selected suggestion, this string will be placed in the action field of the android.content.Intent Intent when the user clicks a suggestion. *Optional attribute.* |
| `android:searchSuggestIntentData` | string |  | If provided, and not overridden by an action in the selected suggestion, this string will be placed in the data field of the android.content.Intent Intent when the user clicks a suggestion. *Optional attribute.* |
| `android:searchSuggestPath` | string |  | If provided, this will be inserted in the suggestions query Uri, after the authority you have provide but before the standard suggestions path. *Optional attribute.* |
| `android:searchSuggestSelection` | string |  | If provided, suggestion queries will be passed into your query function as the *selection* parameter. Typically this will be a WHERE clause for your database, and will contain a single question mark, which represents the actual query string that has been typed by the user. If not provided, then the user query text will be appended to the query Uri (after an additional "/".) *Optional attribute.* |
| `android:searchSuggestThreshold` | integer |  | If provided, this is the minimum number of characters needed to trigger search suggestions. The default value is 0. *Optional attribute.* |
| `android:searchViewStyle` | reference |  | Style for the search query widget. |
| `android:searchWidgetCorpusItemBackground` | reference\|color |  | Search widget more corpus result item background. |
| `android:secondaryContentAlpha` | float |  | The alpha applied to the foreground color to create the secondary text color. |
| `android:secondaryProgress` | integer |  | Defines the secondary progress value, between 0 and max. This progress is drawn between the primary progress and the background. It can be ideal for media scenarios such as showing the buffering progress while the default progress shows the play progress. |
| `android:secondaryProgressTint` | color |  | Tint to apply to the secondary progress indicator. |
| `android:secondaryProgressTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the secondary progress indicator tint. |
| `android:secureElementName` | string |  | Secure Element which the AIDs should be routed to |
| `android:seekBarDialogPreferenceStyle` | reference |  | @hide Default style for SeekBarDialogPreference. |
| `android:seekBarPreferenceStyle` | reference |  | Default style for seekbar preferences. |
| `android:seekBarStyle` | reference |  | Default SeekBar style. |
| `android:segPointGap` | dimension |  |  |
| `android:segSegGap` | dimension |  | Default color for the parts. |
| `android:segmentedButtonStyle` | reference |  | Style for segmented buttons - a container that houses several buttons with the appearance of a singel button broken into segments. |
| `android:selectAllOnFocus` | boolean |  | If the text is selectable, select it all when the view takes focus. |
| `android:selectable` | boolean |  | Whether the Preference is selectable. |
| `android:selectableAsDefault` | boolean |  | Flag indicating whether a recognition service can be selected as default. The default value of this flag is true. |
| `android:selectableItemBackground` | reference |  | Background drawable for bordered standalone items that need focus/pressed states. |
| `android:selectableItemBackgroundBorderless` | reference |  | Background drawable for borderless standalone items that need focus/pressed states. |
| `android:selectedDateVerticalBar` | reference |  | @deprecated Drawable for the vertical bar shown at the beginning and at the end of the selected date. |
| `android:selectedWeekBackgroundColor` | color\|reference |  | @deprecated The background color for the selected week. |
| `android:selectionDivider` | reference |  | @hide The divider for making the selection area. |
| `android:selectionDividerHeight` | dimension |  | The height of the selection divider. |
| `android:selectionDividersDistance` | dimension |  | @hide The distance between the two selection dividers. |
| `android:selectionScrollOffset` | dimension |  | @hide Offset when scrolling to a selection. |
| `android:sessionService` | string |  | The service that hosts active voice interaction sessions. This is required. |
| `android:settingsActivity` | string |  | Component name of an activity that allows the user to modify the settings for this service. |
| `android:settingsSliceUri` | string |  | Uri that specifies a settings Slice for this wallpaper. |
| `android:settingsSubtitle` | string |  | A string that is displayed to the user in the Credential Manager settings screen that can be used to provide more information about a provider. For longer strings it will be truncated. |
| `android:setupActivity` | string |  | Component name of an activity that allows the user to set up this service. |
| `android:shadowColor` | color |  | Place a blurred shadow of text underneath the text, drawn with the specified color. The text shadow produced does not interact with properties on View that are responsible for real time shadows, android.R.styleable#View_elevation elevation and android.R.styleable#View_translationZ translationZ. |
| `android:shadowDx` | float |  | Horizontal offset of the text shadow. |
| `android:shadowDy` | float |  | Vertical offset of the text shadow. |
| `android:shadowRadius` | float |  | Blur radius of the text shadow. |
| `android:shape` | enum | rectangle / oval / line / ring | Indicates what shape to fill with a gradient. |
| `android:shareInterpolator` | boolean |  |  |
| `android:shiftDrawingOffsetForStartOverhang` | boolean |  | Whether to shift the drawing offset for prevent clipping start drawing offset. This value is ignored when the useBoundsForWidth attribute is false. If this value is false, the TextView draws text from the zero X coordinate. This is useful for aligning multiple TextViews vertically. If this value is true, the TextView shift the drawing offset not to clip the stroke in the region where the X coordinate is negative. @FlaggedApi("com.android.text.flags.use_bounds_for_width") |
| `android:shortcutDisabledMessage` | reference |  |  |
| `android:shortcutId` | string |  |  |
| `android:shortcutLongLabel` | reference |  | Text shown on the empty state button if no cards are provided |
| `android:shortcutShortLabel` | reference |  | Text shown on the button that takes users to the wallet application |
| `android:shouldDefaultToObserveMode` | boolean |  | Whether the device should default to observe mode when this service is default or in the foreground. |
| `android:shouldDisableView` | boolean |  | Whether the view of this Preference should be disabled when this Preference is disabled. |
| `android:shouldUseDefaultUnfoldTransition` | boolean |  | Indicates that this wallpaper service should receive zoom transition updates when changing the structural state of the device (e.g. when folding or unfolding a foldable device). When this value is set to true android.service.wallpaper.WallpaperService.Engine could receive zoom updates before or after changing the device state. Wallpapers receive zoom updates using android.service.wallpaper.WallpaperService.Engine#onZoomChanged(float) and zoom rendering should be handled manually. Zoom updates are delivered only when android.service.wallpaper.WallpaperService.Engine is created and not destroyed. Default value is true. Corresponds to android.app.WallpaperInfo#shouldUseDefaultUnfoldTransition() |
| `android:showAsAction` | flag | never / ifRoom / always / withText / collapseActionView | How this item should display in the Action Bar, if present. |
| `android:showAtTop` | boolean |  | Whether the Drawer should be positioned at the top rather than at the bottom. |
| `android:showBackdrop` | boolean |  | Special option for window animations: whether to show a background behind the animating windows. By default the window's background is used unless overridden by the animation. |
| `android:showClockAndComplications` | boolean |  | Whether to show clock and other complications such as weather in the overlay. Default to true. Note that the overlay on dreams is currently only supported on tablets. |
| `android:showDefault` | boolean |  | Whether to show an item for a default sound. |
| `android:showDividers` | flag | none / beginning / middle / end | Setting for which dividers to show. |
| `android:showInInputMethodPicker` | boolean |  | Specifies whether the IME wants to be shown in the Input Method picker. Defaults to true. Set this to false if the IME is intended to be accessed programmatically. Note: This functions as a hint to the system, which may choose to ignore this preference in certain situations or in future releases. |
| `android:showMetadataInPreview` | boolean |  | Whether to show any metadata when previewing the wallpaper. If this value is set to true, any component that shows a preview of this live wallpaper should also show accompanying information like the title, the description, the author and the context description of this wallpaper so the user gets to know further information about this wallpaper. |
| `android:showRelative` | boolean |  |  |
| `android:showSeekBarValue` | boolean |  | Flag indicating whether the TextView next to the seekbar that shows the current seekbar value will be displayed. If true, the view is VISIBLE; if false, the view will be GONE. By default, this view is VISIBLE. |
| `android:showSilent` | boolean |  | Whether to show an item for 'Silent'. |
| `android:showText` | boolean |  | Whether to draw on/off text. |
| `android:showTitle` | boolean |  | @hide Not ready for public use. |
| `android:showWallpaper` | boolean |  | Special option for window animations: show the wallpaper behind when running this animation. |
| `android:showWeekNumber` | boolean |  | @deprecated Whether do show week numbers. |
| `android:shownWeekCount` | integer |  | @deprecated The number of weeks to be shown. |
| `android:shrinkColumns` | string |  | The zero-based index of the columns to shrink. The column indices must be separated by a comma: 1, 2, 5. Illegal and duplicate indices are ignored. You can shrink all columns by using the value "*" instead. Note that a column can be marked stretchable and shrinkable at the same time. |
| `android:singleChoiceItemLayout` | reference |  |  |
| `android:singleLine` | boolean |  | Constrains the text to a single horizontally scrolling line instead of letting it wrap onto multiple lines, and advances focus instead of inserting a newline when you press the enter key. The default value is false (multi-line wrapped text mode) for non-editable text, but if you specify any value for inputType, the default is true (single-line input field mode). [已废弃] This attribute is deprecated. Use `maxLines` instead to change the layout of a static text, and use the `textMultiLine` flag in the inputType attribute instead for editable text views (if both singleLine and inputType are supplied, the inputType flags will override the value of singleLine). |
| `android:singleLineTitle` | boolean |  | Whether to use single line for the preference title text. By default, preference title will be constrained to one line, so the default value of this attribute is true. |
| `android:slideEdge` | enum | left / top / right / bottom / start / end |  |
| `android:smallIcon` | reference |  | Smaller icon of the authenticator. |
| `android:smoothScrollbar` | boolean |  | When set to true, the list will use a more refined calculation method based on the pixels height of the items visible on screen. This property is set to true by default but should be set to false if your adapter will display items of varying heights. When this property is set to true and your adapter displays items of varying heights, the scrollbar thumb will change size as the user scrolls through the list. When set to false, the list will use only the number of items in the adapter and the number of items visible on screen to determine the scrollbar's properties. |
| `android:solidColor` | color\|reference |  | @hide Color for the solid color background if such for optimized rendering. |
| `android:soundEffectsEnabled` | boolean |  | Boolean that controls whether a view should have sound effects enabled for events such as clicking and touching. |
| `android:spacing` | dimension |  |  |
| `android:spanCount` | integer |  |  |
| `android:spinnerDropDownItemStyle` | reference |  | Default style for spinner drop down items. |
| `android:spinnerItemStyle` | reference |  | Default spinner item style. |
| `android:spinnerMode` | enum | dialog / dropdown | Display mode for spinner options. |
| `android:spinnerStyle` | reference |  | Default Spinner style. |
| `android:spinnersShown` | boolean |  | Whether the spinners are shown. Only valid for "spinner" mode. |
| `android:splashScreenTheme` | reference |  |  |
| `android:splitMotionEvents` | boolean |  | Sets whether this ViewGroup should split MotionEvents to separate child views during touch event dispatch. If false (default prior to HONEYCOMB), touch events will be dispatched to the child view where the first pointer went down until the last pointer goes up. If true (default for HONEYCOMB and later), touch events may be dispatched to multiple children. MotionEvents for each pointer will be dispatched to the child view where the initial ACTION_DOWN event happened. See android.view.ViewGroup#setMotionEventSplittingEnabled(boolean) for more information. |
| `android:splitTrack` | boolean |  | Whether to split the track and leave a gap for the thumb drawable. |
| `android:spotShadowAlpha` | float |  | Alpha value of the spot shadow projected by elevated views, between 0 and 1. |
| `android:src` | reference\|color |  | Sets a drawable as the content of this ImageView. |
| `android:stackFromBottom` | boolean |  | Used by ListView and GridView to stack their content from the bottom. |
| `android:stackFromEnd` | boolean |  |  |
| `android:stackViewStyle` | reference |  | Default StackView style. |
| `android:starStyle` | reference |  | Default Star style. |
| `android:start` | dimension |  | Start inset to apply to the layer. Overrides `left` or `right` depending on layout direction. |
| `android:startColor` | color |  | Start color of the gradient. |
| `android:startDelay` | integer |  | Delay in milliseconds before the transition starts. |
| `android:startOffset` | integer |  | Delay in milliseconds before the animation runs, once start time is reached. |
| `android:startX` | float |  | LinearGradient specific X coordinate of the start point origin of the gradient. Defined in same coordinates as the path itself |
| `android:startY` | float |  | Y coordinate of the start point of the gradient within the shape. Defined in same coordinates as the path itself |
| `android:startYear` | integer |  | The first year (inclusive), for example "1940". [已废弃] Use minDate instead. |
| `android:stateListAnimator` | reference |  | Sets the state-based animator for the View. |
| `android:state_above_anchor` | boolean |  | State identifier indicating the popup will be above the anchor. |
| `android:state_accelerated` | boolean |  | State value for android.graphics.drawable.StateListDrawable StateListDrawable, indicating that the Drawable is in a view that is hardware accelerated. This means that the device can at least render a full-screen scaled bitmap with one layer of text and bitmaps composited on top of it at 60fps. When this is set, the colorBackgroundCacheHint will be ignored even if it specifies a solid color, since that optimization is not needed. |
| `android:state_accessibility_focused` | boolean |  | State for android.graphics.drawable.StateListDrawable StateListDrawable indicating that a View has accessibility focus. |
| `android:state_activated` | boolean |  | State value for android.graphics.drawable.StateListDrawable StateListDrawable, set when a view or its parent has been "activated" meaning the user has currently marked it as being of interest. This is an alternative representation of state_checked for when the state should be propagated down the view hierarchy. |
| `android:state_active` | boolean |  | State value for android.graphics.drawable.StateListDrawable StateListDrawable, set when a view or drawable is considered "active" by its host. Actual usage may vary between views. Consult the host view documentation for details. |
| `android:state_checkable` | boolean |  | State identifier indicating that the object may display a check mark. See android.R.attr#state_checked for the identifier that indicates whether it is actually checked. |
| `android:state_checked` | boolean |  | State identifier indicating that the object is currently checked. See android.R.attr#state_checkable for an additional identifier that can indicate if any object may ever display a check, regardless of whether state_checked is currently set. |
| `android:state_drag_can_accept` | boolean |  | State for android.graphics.drawable.StateListDrawable StateListDrawable indicating that the Drawable is in a view that is capable of accepting a drop of the content currently being manipulated in a drag-and-drop operation. |
| `android:state_drag_hovered` | boolean |  | State for android.graphics.drawable.StateListDrawable StateListDrawable indicating that a drag operation (for which the Drawable's view is a valid recipient) is currently positioned over the Drawable. |
| `android:state_empty` | boolean |  | State identifier indicating the group is empty (has no children). |
| `android:state_enabled` | boolean |  | State value for android.graphics.drawable.StateListDrawable StateListDrawable, set when a view is enabled. |
| `android:state_expanded` | boolean |  | State identifier indicating the group is expanded. |
| `android:state_first` | boolean |  | State value for android.graphics.drawable.StateListDrawable StateListDrawable, set when a view or drawable is in the first position in an ordered set. Actual usage may vary between views. Consult the host view documentation for details. |
| `android:state_focused` | boolean |  | State value for android.graphics.drawable.StateListDrawable StateListDrawable, set when a view has input focus. |
| `android:state_hovered` | boolean |  | State value for android.graphics.drawable.StateListDrawable StateListDrawable, set when a pointer is hovering over the view. |
| `android:state_last` | boolean |  | State value for android.graphics.drawable.StateListDrawable StateListDrawable, set when a view or drawable is in the last position in an ordered set. Actual usage may vary between views. Consult the host view documentation for details. |
| `android:state_long_pressable` | boolean |  | State for android.inputmethodservice.KeyboardView KeyboardView key preview background. [已废弃] Copy this definition into your own application project. |
| `android:state_middle` | boolean |  | State value for android.graphics.drawable.StateListDrawable StateListDrawable, set when a view or drawable is in the middle position in an ordered set. Actual usage may vary between views. Consult the host view documentation for details. |
| `android:state_multiline` | boolean |  | State identifier indicating a TextView has a multi-line layout. |
| `android:state_pressed` | boolean |  | State value for android.graphics.drawable.StateListDrawable StateListDrawable, set when the user is pressing down in a view. |
| `android:state_selected` | boolean |  | State value for android.graphics.drawable.StateListDrawable StateListDrawable, set when a view (or one of its parents) is currently selected. |
| `android:state_single` | boolean |  | State value for android.graphics.drawable.StateListDrawable StateListDrawable, set when a view or drawable is considered "single" by its host. Actual usage may vary between views. Consult the host view documentation for details. |
| `android:state_window_focused` | boolean |  | State value for android.graphics.drawable.StateListDrawable StateListDrawable, set when a view's window has input focus. |
| `android:staticWallpaperPreview` | reference |  | A resource id of a static drawable. |
| `android:statusBarColor` | color |  | The color for the status bar. If the color is not opaque, consider setting android.view.View#SYSTEM_UI_FLAG_LAYOUT_STABLE and android.view.View#SYSTEM_UI_FLAG_LAYOUT_FULLSCREEN. For this to take effect, the window must be drawing the system bar backgrounds with android.R.attr#windowDrawsSystemBarBackgrounds and the status bar must not have been requested to be translucent with android.R.attr#windowTranslucentStatus. Corresponds to android.view.Window#setStatusBarColor(int). If the color is transparent and the window enforces the status bar contrast, the system will determine whether a scrim is necessary and draw one on behalf of the app to ensure that the status bar has enough contrast with the contents of this app, and set an appropriate effective bar background accordingly. See: android.R.attr#enforceStatusBarContrast If the window belongs to an app targeting android.os.Build.VERSION_CODES#VANILLA_ICE_CREAM VANILLA_ICE_CREAM or above, this attribute is ignored. @deprecated Draw proper background behind android.view.WindowInsets.Type#statusBars()} instead. |
| `android:stepSize` | float |  | The step size of the rating. |
| `android:storageDescription` | string |  | user visible description of the storage. |
| `android:streamType` | enum | voice / system / ring / music / alarm | Different audio stream types. |
| `android:stretchColumns` | string |  | The zero-based index of the columns to stretch. The column indices must be separated by a comma: 1, 2, 5. Illegal and duplicate indices are ignored. You can stretch all columns by using the value "*" instead. Note that a column can be marked stretchable and shrinkable at the same time. |
| `android:stretchMode` | enum | none / spacingWidth / columnWidth / spacingWidthUniform | Defines how columns should stretch to fill the available empty space, if any. |
| `android:strokeAlpha` | float |  | The opacity of a path stroke, as a value between 0 (completely transparent) and 1 (completely opaque). |
| `android:strokeColor` | color |  | The color to stroke the path if not defined implies no stroke. |
| `android:strokeLineCap` | enum | butt / round / square | sets the linecap for a stroked path. |
| `android:strokeLineJoin` | enum | miter / round / bevel | sets the lineJoin for a stroked path. |
| `android:strokeMiterLimit` | float |  | sets the Miter limit for a stroked path. |
| `android:strokeWidth` | float |  | The width a path stroke. |
| `android:stylusHandwritingSettingsActivity` | string |  | Class name of an activity that allows the user to modify the stylus handwriting settings for this service |
| `android:subMenuArrow` | reference |  | Drawable for the arrow icon indicating a particular item is a submenu. |
| `android:submitBackground` | reference |  | Background for the section containing the action (for example, voice search). |
| `android:subtitle` | string |  | Specifies subtitle text used for navigationMode="normal". |
| `android:subtitleTextAppearance` | reference |  |  |
| `android:subtitleTextColor` | color |  | A color to apply to the subtitle string. |
| `android:subtitleTextStyle` | reference |  | Specifies a style to use for subtitle text. |
| `android:subtypeExtraValue` | string |  | The extra value of the subtype. This string can be any string and will be passed to the SpellChecker. |
| `android:subtypeId` | integer |  | The unique id for the subtype. The input method framework keeps track of enabled subtypes by ID. When the IME package gets upgraded, enabled IDs will stay enabled even if other attributes are different. If the ID is unspecified (by calling the other constructor or 0. Arrays.hashCode(new Object[] {locale, mode, extraValue, isAuxiliary, overridesImplicitlyEnabledSubtype}) will be used instead. |
| `android:subtypeLocale` | string |  | The locale of the subtype. This string should be a locale (for example, en_US and fr_FR). This is also used by the framework to know the supported locales of the spell checker. android.view.textservice.SpellCheckerSubtype#getLocale() returns the value specified in this attribute. |
| `android:successColor` | color\|reference |  | The success color |
| `android:suggestActionMsg` | string |  | If you wish to handle an action key while a suggestion is being displayed *and selected*, there are two ways to handle this. If *all* of your suggestions can handle the action key, you can simply define the action message using this attribute. This will be added to the android.content.Intent#ACTION_SEARCH ACTION_SEARCH intent that is passed to your searchable activity. To examine the string, use android.content.Intent#getStringExtra getStringExtra(SearchManager.ACTION_MSG). *Optional attribute.* |
| `android:suggestActionMsgColumn` | string |  | If you wish to handle an action key while a suggestion is being displayed *and selected*, but you do not wish to enable this action key for every suggestion, then you can use this attribute to control it on a suggestion-by-suggestion basis. First, you must define a column (and name it here) where your suggestions will include the action string. Then, in your content provider, you must provide this column, and when desired, provide data in this column. The search manager will look at your suggestion cursor, using the string provided here in order to select a column, and will use that to select a string from the cursor. That string will be added to the android.content.Intent#ACTION_SEARCH ACTION_SEARCH intent that is passed to your searchable activity. To examine the string, use android.content.Intent#getStringExtra getStringExtra(SearchManager.ACTION_MSG). *If the data does not exist for the selection suggestion, the action key will be ignored.**Optional attribute.* |
| `android:suggestionRowLayout` | reference |  | Layout for query suggestion rows. |
| `android:summary` | string |  | Brief summary of the accessibility service purpose or behavior. |
| `android:summaryColumn` | string |  | Column in data table that summarizes this data. |
| `android:summaryOff` | string |  | The summary for the Preference in a PreferenceActivity screen when the CheckBoxPreference is unchecked. If separate on/off summaries are not needed, the summary attribute can be used instead. |
| `android:summaryOn` | string |  | The summary for the Preference in a PreferenceActivity screen when the CheckBoxPreference is checked. If separate on/off summaries are not needed, the summary attribute can be used instead. |
| `android:supplementalDescription` | string |  | Provides brief supplemental information for the view, such as the purpose of the view when that purpose is not conveyed within its textual representation. This property is used primarily for accessibility. @FlaggedApi("android.view.accessibility.supplemental_description") |
| `android:supportedTypes` | reference |  | The interactive app types that the TV interactive app service supports. Reference to a string array resource that describes the supported types, e.g. HbbTv, Ginga. |
| `android:supportsAmbientMode` | boolean |  | Wallpapers optimized and capable of drawing in ambient mode will return true. This feature requires the android.permission.AMBIENT_WALLPAPER permission. @hide @SystemApi |
| `android:supportsAssist` | boolean |  | Flag indicating whether this voice interaction service is capable of handling the assist action. |
| `android:supportsBatteryGameMode` | boolean |  | Set true to opt in BATTERY mode. |
| `android:supportsConnectionlessStylusHandwriting` | boolean |  | Specifies whether the IME supports connectionless stylus handwriting sessions. A connectionless session differs from a regular session in that the IME does not use an input connection to communicate with a text editor. Instead, the IME directly returns recognised handwritten text via an android.inputmethodservice.InputMethodService handwriting lifecycle API. If the IME supports connectionless sessions, apps or framework may start a connectionless session when a stylus motion event sequence begins. android.inputmethodservice.InputMethodService#onStartConnectionlessStylusHandwriting is called. If the IME is ready for stylus input, it should return {code true} to start the basic mode session. As in the regular session, the IME will receive stylus motion events to the stylus handwriting window and should render ink to a view in this window. When the user has stopped handwriting, the IME should end the session and deliver the result by calling android.inputmethodservice.InputMethodService#finishConnectionlessStylusHandwriting. The default value is {code false}. If {code true}, android.R.attr#supportsStylusHandwriting should also be {code true}. |
| `android:supportsInlineSuggestions` | boolean |  | Specifies whether the IME supports showing inline suggestions. |
| `android:supportsInlineSuggestionsWithTouchExploration` | boolean |  | Specifies whether the IME supports showing inline suggestions when touch exploration is enabled. This does nothing if supportsInlineSuggestions is false. The default value is false and most IMEs should not set this to true since the older menu-style Autofill works better with touch exploration. This attribute should be set to true in special situations, such as if this is an accessibility-focused IME which blocks user interaction with the app window while the IME is displayed. |
| `android:supportsLaunchVoiceAssistFromKeyguard` | boolean |  | Flag indicating whether this voice interaction service is capable of being launched from the keyguard. |
| `android:supportsLocalInteraction` | boolean |  | Flag indicating whether this voice interaction service can handle local voice interaction requests from an Activity. This flag is new in android.os.Build.VERSION_CODES#N and not used in previous versions. |
| `android:supportsMultipleDisplays` | boolean |  | Indicates that this wallpaper service can support multiple engines to render on each surface independently. An example use case is a multi-display set-up where the wallpaper service can render surfaces to each of the connected displays. Corresponds to android.app.WallpaperInfo#supportsMultipleDisplays() |
| `android:supportsPerformanceGameMode` | boolean |  | Set true to opt in PERFORMANCE mode. |
| `android:supportsStylusHandwriting` | boolean |  | Specifies whether the IME supports Handwriting using stylus. Defaults to false. When IME implements support for stylus handwriting, on every ACTION_DOWN with stylus on an editor, android.inputmethodservice.InputMethodService#onStartStylusHandwriting() is called. If IME is ready for stylus input, it must return `true` for Handwriting sessions to start. IME should attach it's View that renders Ink on screen to stylus handwriting inking window android.inputmethodservice.InputMethodService#getStylusHandwritingWindow(). IME will then receive Stylus MotionEvent(s) on DecorView i.e. the Inking view android.view.View#onTouchEvent(MotionEvent) attached by IME to Ink window. Handwriting mode can be finished by calling android.inputmethodservice.InputMethodService#finishStylusHandwriting() or will be finished by framework on next android.inputmethodservice.InputMethodService#onFinishInput(). |
| `android:supportsSwitchingToNextInputMethod` | boolean |  | Set to true if this input method supports ways to switch to a next input method (for example, a globe key.). When this is true and InputMethodManager#shouldOfferSwitchingToNextInputMethod() returns true, the IME has to offer ways to invoke InputMethodManager#switchToNextInputMethod() accordingly. Note that the system determines the most appropriate next input method and subtype in order to provide the consistent user experience in switching between IMEs and subtypes. |
| `android:supportsUploading` | boolean |  |  |
| `android:suppressesSpellChecker` | boolean |  | Specifies whether the IME suppresses system spell checker. The default value is false. If an IME sets this attribute to true, the system spell checker will be disabled while the IME has an active input session. |
| `android:switchMinWidth` | dimension |  | Minimum width for the switch component. |
| `android:switchPadding` | dimension |  | Minimum space between the switch and caption text. |
| `android:switchPreferenceStyle` | reference |  | Default style for switch preferences. |
| `android:switchStyle` | reference |  | Default style for the Switch widget. |
| `android:switchTextAppearance` | reference |  | TextAppearance style for text displayed on the switch thumb. |
| `android:switchTextOff` | string |  | The text used on the switch itself when in the "off" state. This should be a very SHORT string, as it appears in a small space. |
| `android:switchTextOn` | string |  | The text used on the switch itself when in the "on" state. This should be a very SHORT string, as it appears in a small space. |


### T


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:tabLayout` | reference |  | Layout used to organize each tab's content. |
| `android:tabStripEnabled` | boolean |  | Determines whether the strip under the tab indicators is drawn or not. |
| `android:tabStripLeft` | reference |  | Drawable used to draw the left part of the strip underneath the tabs. |
| `android:tabStripRight` | reference |  | Drawable used to draw the right part of the strip underneath the tabs. |
| `android:tabWidgetStyle` | reference |  | Default TabWidget style. |
| `android:tag` | string |  | Supply a tag for this view containing a String, to be retrieved later with android.view.View#getTag View.getTag() or searched for with android.view.View#findViewWithTag View.findViewWithTag(). It is generally preferable to use IDs (through the android:id attribute) instead of tags because they are faster and allow for compile-time type checking. |
| `android:targetActivity` | string |  | Fully qualified class name of an activity that allows the user to view their entire wallet |
| `android:targetCellHeight` | integer |  | Default height of the AppWidget in units of launcher grid cells. |
| `android:targetCellWidth` | integer |  | Default width of the AppWidget in units of launcher grid cells. |
| `android:targetClass` |  |  | The fully-qualified name of the Class to include in this transition. |
| `android:targetDescriptions` | reference |  | Reference to an array resource that be used as description for the targets around the circle. [已废弃] Removed. |
| `android:targetId` | reference |  | The id of a target on which this transition will animate changes. |
| `android:targetName` | string |  | The transitionName of the target on which this transition will animation changes. |
| `android:taskCloseEnterAnimation` | reference |  | When closing the last activity of a task, this is the animation that is run on the activity of the next task (which is entering the screen). |
| `android:taskCloseExitAnimation` | reference |  | When opening an activity in a new task, this is the animation that is run on the activity of the old task (which is exiting the screen). |
| `android:taskOpenEnterAnimation` | reference |  | When opening an activity in a new task, this is the animation that is run on the activity of the new task (which is entering the screen). |
| `android:taskOpenExitAnimation` | reference |  | When opening an activity in a new task, this is the animation that is run on the activity of the old task (which is exiting the screen). |
| `android:taskToBackEnterAnimation` | reference |  | When sending the current task to the background, this is the animation that is run on the top activity of the task behind it (which is entering the screen). |
| `android:taskToBackExitAnimation` | reference |  | When sending the current task to the background, this is the animation that is run on the top activity of the current task (which is exiting the screen). |
| `android:taskToFrontEnterAnimation` | reference |  | When bringing an existing task to the foreground, this is the animation that is run on the top activity of the task being brought to the foreground (which is entering the screen). |
| `android:taskToFrontExitAnimation` | reference |  | When bringing an existing task to the foreground, this is the animation that is run on the current foreground activity (which is exiting the screen). |
| `android:tension` | float |  | This is the amount of tension. |
| `android:text` | string |  | Text to display. |
| `android:textAlignment` | integer | inherit / gravity / textStart / textEnd / center / viewStart / viewEnd | Defines the alignment of the text. |
| `android:textAllCaps` | boolean |  | Present the text in ALL CAPS. This may use a small-caps form when available. |
| `android:textAppearance` | reference |  | Default appearance of text: color, typeface, size, and style. |
| `android:textAppearanceAutoCorrectionSuggestion` | reference |  | The underline color and thickness for auto correction suggestion |
| `android:textAppearanceButton` | reference |  | Text color, typeface, size, and style for the text inside of a button. |
| `android:textAppearanceEasyCorrectSuggestion` | reference |  | The underline color and thickness for easy correct suggestion |
| `android:textAppearanceGrammarErrorSuggestion` | reference |  | The underline color and thickness for grammar error suggestion |
| `android:textAppearanceInverse` | reference |  | Default appearance of text against an inverted background: color, typeface, size, and style. |
| `android:textAppearanceLarge` | reference |  | Text color, typeface, size, and style for "large" text. Defaults to primary text color. |
| `android:textAppearanceLargeInverse` | reference |  | Text color, typeface, size, and style for "large" inverse text. Defaults to primary inverse text color. |
| `android:textAppearanceLargePopupMenu` | reference |  | Text color, typeface, size, and style for the text inside of a popup menu. |
| `android:textAppearanceListItem` | reference |  | The preferred TextAppearance for the primary text of list items. |
| `android:textAppearanceListItemSecondary` | reference |  | The preferred TextAppearance for the secondary text of list items. |
| `android:textAppearanceListItemSmall` | reference |  | The preferred TextAppearance for the primary text of small list items. |
| `android:textAppearanceMedium` | reference |  | Text color, typeface, size, and style for "medium" text. Defaults to primary text color. |
| `android:textAppearanceMediumInverse` | reference |  | Text color, typeface, size, and style for "medium" inverse text. Defaults to primary inverse text color. |
| `android:textAppearanceMisspelledSuggestion` | reference |  | The underline color and thickness for misspelled suggestion |
| `android:textAppearancePopupMenuHeader` | reference |  | Text color, typeface, size, and style for header text inside of a popup menu. |
| `android:textAppearanceSearchResultSubtitle` | reference |  | Text color, typeface, size, and style for system search result subtitle. Defaults to primary inverse text color. |
| `android:textAppearanceSearchResultTitle` | reference |  | Text color, typeface, size, and style for system search result title. Defaults to primary inverse text color. |
| `android:textAppearanceSmall` | reference |  | Text color, typeface, size, and style for "small" text. Defaults to secondary text color. |
| `android:textAppearanceSmallInverse` | reference |  | Text color, typeface, size, and style for "small" inverse text. Defaults to secondary inverse text color. |
| `android:textAppearanceSmallPopupMenu` | reference |  | Text color, typeface, size, and style for small text inside of a popup menu. |
| `android:textCheckMark` | reference |  | Drawable to use for check marks. |
| `android:textCheckMarkInverse` | reference |  |  |
| `android:textColor` | reference\|color |  | Color of text (usually same as colorForeground). |
| `android:textColorAlertDialogListItem` | reference\|color |  | Color of list item text in alert dialogs. |
| `android:textColorHighlight` | reference\|color |  | Color of highlighted text. |
| `android:textColorHighlightInverse` | reference\|color |  | Color of highlighted text, when used in a light theme. |
| `android:textColorHint` | reference\|color |  | Color of hint text (displayed when the field is empty). |
| `android:textColorHintInverse` | reference\|color |  | Inverse hint text color. |
| `android:textColorLink` | reference\|color |  | Color of link text (URLs). |
| `android:textColorLinkInverse` | reference\|color |  | Color of link text (URLs), when used in a light theme. |
| `android:textColorOnAccent` | color |  | Text color used on top of Material NEXT accent colors. @hide |
| `android:textColorPrimary` | reference\|color |  | The most prominent text color. |
| `android:textColorPrimaryActivated` | reference\|color |  | Bright text color for use over activated backgrounds. |
| `android:textColorPrimaryDisableOnly` | reference\|color |  | Bright text color. Only differentiates based on the disabled state. |
| `android:textColorPrimaryInverse` | reference\|color |  | Primary inverse text color, useful for inverted backgrounds. |
| `android:textColorPrimaryInverseDisableOnly` | reference\|color |  | Bright inverse text color. Only differentiates based on the disabled state. |
| `android:textColorPrimaryInverseNoDisable` | reference\|color |  | Bright inverse text color. This does not differentiate the disabled state. |
| `android:textColorPrimaryNoDisable` | reference\|color |  | Bright text color. This does not differentiate the disabled state. As an example, buttons use this since they display the disabled state via the background and not the foreground text color. |
| `android:textColorSearchUrl` | reference\|color |  | Text color for urls in search suggestions, used by things like global search and the browser. @hide |
| `android:textColorSecondary` | reference\|color |  | Secondary text color. |
| `android:textColorSecondaryActivated` | reference\|color |  | Dim text color for use over activated backgrounds. |
| `android:textColorSecondaryInverse` | reference\|color |  | Secondary inverse text color, useful for inverted backgrounds. |
| `android:textColorSecondaryInverseNoDisable` | reference\|color |  | Dim inverse text color. This does not differentiate the disabled state. |
| `android:textColorSecondaryNoDisable` | reference\|color |  | Dim text color. This does not differentiate the disabled state. |
| `android:textColorTertiary` | reference\|color |  | Tertiary text color. |
| `android:textColorTertiaryInverse` | reference\|color |  | Tertiary inverse text color, useful for inverted backgrounds. |
| `android:textCursorDrawable` | reference |  | Reference to a drawable that will be drawn under the insertion cursor. |
| `android:textDirection` | integer | inherit / firstStrong / anyRtl / ltr / rtl / locale / firstStrongLtr / firstStrongRtl | Defines the direction of the text. |
| `android:textEditNoPasteWindowLayout` | reference |  | Variation of textEditPasteWindowLayout displayed when the clipboard is empty. |
| `android:textEditPasteWindowLayout` | reference |  | The layout of the view that is displayed on top of the cursor to paste inside a TextEdit field. |
| `android:textEditSideNoPasteWindowLayout` | reference |  | Variation of textEditSidePasteWindowLayout displayed when the clipboard is empty. |
| `android:textEditSidePasteWindowLayout` | reference |  | Used instead of textEditPasteWindowLayout when the window is moved on the side of the insertion cursor because it would be clipped if it were positioned on top. |
| `android:textEditSuggestionContainerLayout` | reference |  | Layout of the container of the suggestion popup window. |
| `android:textEditSuggestionHighlightStyle` | reference |  | Text appearance of the focused words to be replaced by suggested word. |
| `android:textEditSuggestionItemLayout` | reference |  | Layout of the TextView item that will populate the suggestion popup window. |
| `android:textFilterEnabled` | boolean |  | When set to true, the list will filter results as the user types. The List's adapter must support the Filterable interface for this to work. |
| `android:textFontWeight` | integer |  | Weight for the font used in the TextView. |
| `android:textIsSelectable` | boolean |  | Indicates that the content of a non-editable TextView can be selected. Default value is false. EditText content is always selectable. |
| `android:textLocale` | string |  | Specifies the android.os.LocaleList for the text. May be a string value, which is a comma-separated language tag list, such as "ja-JP,zh-CN". When not specified or an empty string is given, it will fallback to the default one. android.os.LocaleList#forLanguageTags(String) |
| `android:textOff` | string |  | The text for the button when it is not checked. |
| `android:textOn` | string |  | The text for the button when it is checked. |
| `android:textScaleX` | float |  | Sets the horizontal scaling factor for the text. |
| `android:textSelectHandle` | reference |  | Reference to a drawable that will be used to display a text selection anchor for positioning the cursor within text. |
| `android:textSelectHandleLeft` | reference |  | Reference to a drawable that will be used to display a text selection anchor on the left side of a selection region. |
| `android:textSelectHandleRight` | reference |  | Reference to a drawable that will be used to display a text selection anchor on the right side of a selection region. |
| `android:textSelectHandleWindowStyle` | reference |  | Reference to a style that will be used for the window containing a text selection anchor. |
| `android:textSize` | dimension |  | Size of text. Recommended dimension type for text is "sp" for scaled-pixels (example: 15sp). Supported values include the following: **px** Pixels **sp** Scaled pixels (scaled to relative pixel size on screen). See android.util.DisplayMetrics for more information. **pt** Points **dip** Device independent pixels. See android.util.DisplayMetrics for more information. |
| `android:textStyle` | flag | normal / bold / italic | Default text typeface style. |
| `android:textSuggestionsWindowStyle` | reference |  | Reference to a style that will be used for the window containing a list of possible text suggestions in an EditText. |
| `android:textUnderlineColor` | reference\|color |  | The underline color |
| `android:textUnderlineThickness` | reference\|dimension |  | The underline thickness |
| `android:textViewStyle` | reference |  | Default TextView style. |
| `android:theme` |  |  | Specifies a theme override for a view. When a theme override is set, the view will be inflated using a android.content.Context themed with the specified resource. During XML inflation, any child views under the view with a theme override will inherit the themed context. |
| `android:thickness` | dimension |  | Thickness of the ring. When defined, thicknessRatio is ignored. |
| `android:thicknessRatio` | float |  | Thickness of the ring expressed as a ratio of the ring's width. For instance, if thicknessRatio=3, then the thickness equals the ring's width divided by 3. This value is ignored if innerRadius is defined. Default value is 3. |
| `android:thumb` | reference |  | Draws the thumb on a seekbar. |
| `android:thumbDrawable` | reference |  | Drawable used for the scroll bar thumb. |
| `android:thumbMinHeight` | dimension |  | Minimum height of the thumb. |
| `android:thumbMinWidth` | dimension |  | Minimum width of the thumb. |
| `android:thumbOffset` | dimension |  | An offset for the thumb that allows it to extend out of the range of the track. |
| `android:thumbPosition` | enum | midpoint / inside | Position of thumb in relation to the track. |
| `android:thumbTextPadding` | dimension |  | Amount of padding on either side of text within the switch thumb. |
| `android:thumbTint` | color |  | Tint to apply to the thumb drawable. |
| `android:thumbTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the thumb tint. |
| `android:thumbnail` | reference |  | Reference to the wallpaper's thumbnail bitmap. |
| `android:tickMark` | reference |  | Drawable displayed at each progress position on a seekbar. |
| `android:tickMarkTint` | color |  | Tint to apply to the tick mark drawable. |
| `android:tickMarkTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the tick mark tint. |
| `android:tileMode` | enum | disabled / clamp / repeat / mirror | Defines the tile mode. When the tile mode is enabled, the bitmap is repeated. Gravity is ignored when the tile mode is enabled. Default value is "disabled". |
| `android:tileModeX` | enum | disabled / clamp / repeat / mirror | Defines the horizontal tile mode. When the tile mode is enabled, the bitmap is repeated. Gravity is ignored when the tile mode is enabled. Default value is "disabled". |
| `android:tileModeY` | enum | disabled / clamp / repeat / mirror | Defines the vertical tile mode. When the tile mode is enabled, the bitmap is repeated. Gravity is ignored when the tile mode is enabled. Default value is "disabled". |
| `android:tileService` | string |  | Fully qualified class name of android.service.quicksettings.TileService is associated with this accessibility service for one to one mapping. It is used by system settings to remind users this accessibility service has a android.service.quicksettings.TileService. |
| `android:timePickerDialogTheme` | reference |  | The TimePicker dialog theme. |
| `android:timePickerMode` | enum | spinner / clock | Defines the look of the widget. Prior to the L release, the only choice was spinner. As of L, with the Material theme selected, the default layout is clock, but this attribute can be used to force spinner to be used instead. |
| `android:timePickerStyle` | reference |  | The TimePicker style. |
| `android:timeZone` | string |  | Specifies the time zone to use. When this attribute is specified, the TextClock will ignore the time zone of the system. To use the user's time zone, do not specify this attribute. The default value is the user's time zone. Please refer to java.util.TimeZone for more information about time zone ids. |
| `android:tint` | color |  | The tinting color for the image. By default, the tint will blend using SRC_ATOP mode. Please note that for compatibility reasons, this is NOT consistent with the default SRC_IN tint mode used by android.widget.ImageView#setImageTintList and by similar tint attributes on other views. |
| `android:tintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the image tint. |
| `android:title` | string |  | The title associated with the item. |
| `android:titleCondensed` | string |  | The condensed title associated with the item. This is used in situations where the normal title may be too long to be displayed. |
| `android:titleMargin` | dimension |  | Specifies extra space on the left, start, right and end sides of the toolbar's title. Margin values should be positive. |
| `android:titleMarginBottom` | dimension |  | Specifies extra space on the bottom side of the toolbar's title. If both this attribute and titleMargin are specified, then this attribute takes precedence. Margin values should be positive. |
| `android:titleMarginEnd` | dimension |  | Specifies extra space on the end side of the toolbar's title. If both this attribute and titleMargin are specified, then this attribute takes precedence. Margin values should be positive. |
| `android:titleMarginStart` | dimension |  | Specifies extra space on the start side of the toolbar's title. If both this attribute and titleMargin are specified, then this attribute takes precedence. Margin values should be positive. |
| `android:titleMarginTop` | dimension |  | Specifies extra space on the top side of the toolbar's title. If both this attribute and titleMargin are specified, then this attribute takes precedence. Margin values should be positive. |
| `android:titleTextAppearance` | reference |  |  |
| `android:titleTextColor` | color |  | A color to apply to the title string. |
| `android:titleTextStyle` | reference |  | Specifies a style to use for title text. |
| `android:toAlpha` | float |  |  |
| `android:toBottom` | fraction |  |  |
| `android:toDegrees` | float |  |  |
| `android:toExtendBottom` | float\|fraction\|dimension |  | Defines the amount a window should be extended outward from the bottom by the end of the animation by transitioning from the fromExtendBottom amount in an absolute dimension (interpreted as pixels if no dimension unit is provided) or as a percentage of the animation target's height. |
| `android:toExtendLeft` | float\|fraction\|dimension |  | Defines the amount a window should be extended outward from the left by the end of the animation by transitioning from the fromExtendLeft amount in an absolute dimension (interpreted as pixels if no dimension unit is provided) or as a percentage of the animation target's width. |
| `android:toExtendRight` | float\|fraction\|dimension |  | Defines the amount a window should be extended outward from the right by the end of the animation by transitioning from the fromExtendRight amount in an absolute dimension (interpreted as pixels if no dimension unit is provided) or as a percentage of the animation target's width. |
| `android:toExtendTop` | float\|fraction\|dimension |  | Defines the amount a window should be extended outward from the top by the end of the animation by transitioning from the fromExtendTop amount in an absolute dimension (interpreted as pixels if no dimension unit is provided) or as a percentage of the animation target's height. |
| `android:toId` | reference |  | Keyframe identifier for the ending state. |
| `android:toLeft` | fraction |  |  |
| `android:toRight` | fraction |  |  |
| `android:toScene` | reference |  | The destination scene in this scene change. |
| `android:toTop` | fraction |  |  |
| `android:toXDelta` | float\|fraction\|dimension |  |  |
| `android:toXScale` | float\|fraction\|dimension |  |  |
| `android:toYDelta` | float\|fraction\|dimension |  |  |
| `android:toYScale` | float\|fraction\|dimension |  |  |
| `android:toastFrameBackground` | reference |  | Background to use for toasts. |
| `android:toolbarStyle` | reference |  | Default Toolbar style. |
| `android:tooltipBackgroundColor` | reference\|color |  | Background color to use for tooltip popups. |
| `android:tooltipCornerRadius` | dimension |  |  |
| `android:tooltipFontSize` | dimension |  |  |
| `android:tooltipForegroundColor` | reference\|color |  | Foreground color to use for tooltip popups. |
| `android:tooltipFrameBackground` | reference |  | Background to use for tooltip popups. |
| `android:tooltipHorizontalPadding` | dimension |  |  |
| `android:tooltipText` | string |  | Defines text displayed in a small popup window on hover or long press. |
| `android:tooltipVerticalPadding` | dimension |  |  |
| `android:top` | dimension |  | Amount of top padding inside the gradient shape. |
| `android:topBright` | reference\|color |  |  |
| `android:topDark` | reference\|color |  |  |
| `android:topLeftRadius` | dimension |  | Radius of the top left corner. |
| `android:topOffset` | dimension |  | Extra offset for the handle at the top of the SlidingDrawer. |
| `android:topRightRadius` | dimension |  | Radius of the top right corner. |
| `android:touchscreenBlocksFocus` | boolean |  | Set to true if this ViewGroup blocks focus in the presence of a touchscreen. |
| `android:track` | reference |  | Drawable to use as the "track" that the switch thumb slides within. |
| `android:trackDrawable` | reference |  | Drawable used for the scroll bar track. |
| `android:trackTint` | color |  | Tint to apply to the track. |
| `android:trackTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the track tint. |
| `android:tracker` | reference |  | Draws the tracker on a NotificationProgressBar. |
| `android:trackerHeight` | dimension |  | Height of the tracker. |
| `android:transcriptMode` | enum | disabled / normal / alwaysScroll | Sets the transcript mode for the list. In transcript mode, the list scrolls to the bottom to make new items visible when they are added. |
| `android:transformPivotX` | dimension |  | x location of the pivot point around which the view will rotate and scale. This xml attribute sets the pivotX property of the View. |
| `android:transformPivotY` | dimension |  | y location of the pivot point around which the view will rotate and scale. This xml attribute sets the pivotY property of the View. |
| `android:transition` | reference |  | The id of a transition to be used in a particular scene change. |
| `android:transitionGroup` | boolean |  | Sets whether or not this ViewGroup should be treated as a single entity when doing an Activity transition. Typically, the elements inside a ViewGroup are each transitioned from the scene individually. The default for a ViewGroup is false unless it has a background. See android.app.ActivityOptions#makeSceneTransitionAnimation(android.app.Activity, android.view.View, String) for more information. Corresponds to android.view.ViewGroup#setTransitionGroup(boolean). |
| `android:transitionName` | string |  | Names a View such that it can be identified for Transitions. Names should be unique in the View hierarchy. |
| `android:transitionOrdering` | enum | together / sequential |  |
| `android:transitionVisibilityMode` | flag | mode_in / mode_out | Changes whether the transition supports appearing and/or disappearing Views. Corresponds to android.transition.Visibility#setMode(int). |
| `android:translateX` | float |  | The amount to translate the group on X coordinate. |
| `android:translateY` | float |  | The amount to translate the group on Y coordinate. |
| `android:translationX` | dimension |  | translation in x of the view. This value is added post-layout to the left property of the view, which is set by its layout. |
| `android:translationY` | dimension |  | translation in y of the view. This value is added post-layout to the top property of the view, which is set by its layout. |
| `android:translationZ` | dimension |  | translation in z of the view. This value is added to its elevation. |
| `android:trimPathEnd` | float |  | The fraction of the path to trim from the end from 0 to 1 . |
| `android:trimPathOffset` | float |  | Shift trim region (allows visible region to include the start and end) from 0 to 1. |
| `android:trimPathStart` | float |  | The fraction of the path to trim from the start from 0 to 1. |
| `android:ttcIndex` | integer |  | The index of the font in the ttc (TrueType Collection) font file. If the font file referenced is not in the ttc format, this attribute needs not be specified. android.graphics.Typeface.Builder#setTtcIndex(int). The default value is 0. More details about the TrueType Collection font format can be found here: https://en.wikipedia.org/wiki/TrueType#TrueType_Collection. |
| `android:tunerCount` | integer |  | The number of tuners that the TV input service is associated with. This value can be changed at runtime by calling android.media.tv.TvInputManager#updateTvInputInfo(android.media.tv.TvInputInfo). |
| `android:type` | enum | linear / radial / sweep | Type of gradient. The default type is linear. |
| `android:typeface` | enum | normal / sans / serif / monospace | Default text typeface. |


### U


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:uncertainGestureColor` | color |  | Color used to draw the user's strokes until we are sure it's a gesture. |
| `android:unfocusedMonthDateColor` | color\|reference |  | @deprecated The color for the dates of an unfocused month. |
| `android:unlockProfile` | boolean |  | Whether trust agent can unlock a user profile @hide |
| `android:unselectedAlpha` | float |  | Sets the alpha on the items that are not selected. |
| `android:updatePeriodMillis` | integer |  | Update period in milliseconds, or 0 if the AppWidget will update itself. |
| `android:useBoundsForWidth` | boolean |  | Whether to use width of bounding box as a source of automatic line breaking and drawing. If this value is false, the TextView determines the View width, drawing offset and automatic line breaking based on total advances as text widths. By setting true, use glyph bound's as a source of text width. @FlaggedApi("com.android.text.flags.use_bounds_for_width") |
| `android:useDefaultMargins` | boolean |  | When set to true, tells GridLayout to use default margins when none are specified in a view's layout parameters. The default value is false. See android.widget.GridLayout#setUseDefaultMargins(boolean). |
| `android:useDisabledAlpha` | boolean |  | Whether to force the track's alpha to ?android:attr/disabledAlpha when disabled. This is required for Holo and Gingerbread, but should always be false for Material and beyond. @hide Developers shouldn't need to change this. |
| `android:useIntrinsicSizeAsMinimum` | boolean |  | Use the drawable's intrinsic width and height as minimum size values. Useful if the target drawable is a 9-patch or otherwise should not be scaled down beyond a minimum size. |
| `android:useLevel` | boolean |  | Whether the drawable level value (see android.graphics.drawable.Drawable#getLevel()) is used to scale the shape. Scaling behavior depends on the shape type. For "ring", the angle is scaled from 0 to 360. For all other types, there is no effect. The default value is true. |
| `android:useLocalePreferredLineHeightForMinimum` | boolean |  | Whether to use the locale preferred line height for the minimum line height. This flag is useful for preventing jitter of entering letters into empty EditText. The line height of the text is determined by the font files used for drawing text in a line. However, in case of the empty text case, the line height cannot be determined and the default line height: usually it is came from a font of Latin script. By making this attribute to true, the TextView/EditText uses a line height that is likely used for the locale associated with the widget. For example, if the system locale is Japanese, the height of the EditText will be adjusted to meet the height of the Japanese font even if the text is empty. The default value for EditText is true if targetSdkVersion is android.os.Build.VERSION_CODE#VANILLA_ICE_CREAM or later, otherwise false. For other TextViews, the default value is false. @FlaggedApi("com.android.text.flags.fix_line_height_for_locale") |
| `android:userRestriction` | string |  | The user restriction for this preference. |
| `android:userVisible` | boolean |  |  |


### V


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:value` |  |  | Specifies the value with which to tag the view. |
| `android:valueFrom` | float\|integer\|color\|dimension\|string |  | Value the animation starts from. |
| `android:valueTo` | float\|integer\|color\|dimension\|string |  | Value the animation animates to. |
| `android:valueType` | enum | floatType / intType / pathType / colorType | The type of valueFrom and valueTo. |
| `android:variablePadding` | boolean |  | If true, allows the drawable's padding to change based on the current state that is selected. If false, the padding will stay the same (based on the maximum padding of all the states). Enabling this feature requires that the owner of the drawable deal with performing layout when the state changes, which is often not supported. |
| `android:vendor` | string |  | The vendor name if this print service is vendor specific. |
| `android:vendorId` | integer |  | The vendor ID of the hardware the given layout corresponds to. @hide |
| `android:verticalCorrection` | dimension |  | Amount to offset the touch Y coordinate by, for bias correction. [已废弃] Copy this definition into your own application project. |
| `android:verticalDivider` | reference |  | Default vertical divider between menu items. |
| `android:verticalGap` | dimension\|fraction |  | Default vertical gap between rows of keys. [已废弃] Copy this definition into your own application project. |
| `android:verticalScrollbarPosition` | enum | defaultPosition / left / right | Determines which side the vertical scroll bar should be placed on. |
| `android:verticalSpacing` | dimension |  | Defines the default vertical spacing between rows. |
| `android:viewType` | enum | surfaceView / textureView |  |
| `android:viewportHeight` | float |  | The height of the canvas the drawing is on. |
| `android:viewportWidth` | float |  | The width of the canvas the drawing is on. |
| `android:virtualButtonPressedDrawable` | reference |  | @hide The drawable for pressed virtual (increment/decrement) buttons. |
| `android:visibility` | enum | visible / invisible / gone | Controls the initial visibility of the view. |
| `android:visible` | boolean |  | Provides initial visibility state of the drawable; the default value is false. See android.graphics.drawable.Drawable#setVisible. |
| `android:visualQueryDetectionService` | string |  | The service that provides android.service.voice.VisualQueryDetectionService. Expect a component name to be provided. @hide @SystemApi |
| `android:voiceIcon` | reference |  | Voice button icon. |
| `android:voiceLanguage` | string |  | If provided, this specifies the spoken language to be expected, and that it will be different than the one set in the java.util.Locale#getDefault(). |
| `android:voiceLanguageModel` | string |  | If provided, this specifies the language model that should be used by the voice recognition system. See android.speech.RecognizerIntent#EXTRA_LANGUAGE_MODEL for more information. If not provided, the default value android.speech.RecognizerIntent#LANGUAGE_MODEL_FREE_FORM will be used. |
| `android:voiceMaxResults` | integer |  | If provided, enforces the maximum number of results to return, including the "best" result which will always be provided as the SEARCH intent's primary query. Must be one or greater. If not provided, the recognizer will choose how many results to return. |
| `android:voicePromptText` | string |  | If provided, this specifies a prompt that will be displayed during voice input. |
| `android:voiceSearchMode` | flag | showVoiceSearchButton / launchWebSearch / launchRecognizer | Voice search features are controlled by mode bits in this field. Omitting this field, or setting to zero, provides default behavior. If showVoiceSearchButton is set, then launchWebSearch or launchRecognizer must also be set. *Optional attribute.* |


### W


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:wallpaperCloseEnterAnimation` | reference |  | When opening a new activity that hides the wallpaper, while currently showing the wallpaper, this is the animation that is run on the new activity (which is entering the screen). |
| `android:wallpaperCloseExitAnimation` | reference |  | When opening a new activity that hides the wallpaper, while currently showing the wallpaper, this is the animation that is run on the old wallpaper activity (which is exiting the screen). |
| `android:wallpaperIntraCloseEnterAnimation` | reference |  | When closing a foreround activity that is on top of the wallpaper when the previous activity is also on top of the wallpaper, this is the animation that is run on the previous activity (which is entering the screen). The wallpaper remains static behind the animation. |
| `android:wallpaperIntraCloseExitAnimation` | reference |  | When closing a foreround activity that is on top of the wallpaper when the previous activity is also on top of the wallpaper, this is the animation that is run on the current activity (which is exiting the screen). The wallpaper remains static behind the animation. |
| `android:wallpaperIntraOpenEnterAnimation` | reference |  | When opening a new activity that is on top of the wallpaper when the current activity is also on top of the wallpaper, this is the animation that is run on the new activity (which is entering the screen). The wallpaper remains static behind the animation. |
| `android:wallpaperIntraOpenExitAnimation` | reference |  | When opening a new activity that is on top of the wallpaper when the current activity is also on top of the wallpaper, this is the animation that is run on the current activity (which is exiting the screen). The wallpaper remains static behind the animation. |
| `android:wallpaperOpenEnterAnimation` | reference |  | When opening a new activity that shows the wallpaper, while currently not showing the wallpaper, this is the animation that is run on the new wallpaper activity (which is entering the screen). |
| `android:wallpaperOpenExitAnimation` | reference |  | When opening a new activity that shows the wallpaper, while currently not showing the wallpaper, this is the animation that is run on the current activity (which is exiting the screen). |
| `android:wantsRoleHolderPriority` | boolean |  | Whether this service should share the same AID routing priority as the role owner. This package and the role owner must have the same signature, and the role owner must opt into this behavior by using the property named by android.nfc.cardemulation.CardEmulation.PROPERTY_ALLOW_SHARED_ROLE_PRIORITY in the `<application&rt;` tag. |
| `android:webTextViewStyle` | reference |  | Default WebTextView style. |
| `android:webViewStyle` | reference |  | Default WebView style. |
| `android:weekDayTextAppearance` | reference |  | The text appearance for the week day abbreviation in the calendar header. |
| `android:weekNumberColor` | color\|reference |  | @deprecated The color for the week numbers. |
| `android:weekSeparatorLineColor` | color\|reference |  | @deprecated The color for the separator line between weeks. |
| `android:weightSum` | float |  | Defines the maximum weight sum. If unspecified, the sum is computed by adding the layout_weight of all of the children. This can be used for instance to give a single child 50% of the total available space by giving it a layout_weight of 0.5 and setting the weightSum to 1.0. |
| `android:widgetCategory` | integer | home_screen / keyguard / searchbox / not_keyguard | Optional parameter which indicates where this widget can be shown, ie. home screen, keyguard, search bar or any combination thereof. Supports combined values using \| operator. |
| `android:widgetFeatures` | integer | reconfigurable / hide_from_picker / configuration_optional | Flags indicating various features supported by the widget. These are hints to the widget host, and do not actually change the behavior of the widget. |
| `android:widgetLayout` | reference |  | The layout for the controllable widget portion of a Preference. This is inflated into the layout for a Preference and should be used more frequently than the layout attribute. For example, a checkbox preference would specify a custom layout (consisting of just the CheckBox) here. |
| `android:width` | dimension |  | Makes the TextView be exactly this wide. You could get the same effect by specifying this number in the layout parameters. |
| `android:windowActionBar` | boolean |  | Flag indicating whether this window should have an Action Bar in place of the usual title bar. |
| `android:windowActionBarFullscreenDecorLayout` | reference |  | Internal layout used internally for window decor |
| `android:windowActionBarOverlay` | boolean |  | Flag indicating whether this window's Action Bar should overlay application content. Does nothing if the window would not have an Action Bar. |
| `android:windowActionModeOverlay` | boolean |  | Flag indicating whether action modes should overlay window content when there is not reserved space for their UI (such as an Action Bar). |
| `android:windowActivityTransitions` | boolean |  | Flag indicating whether this window allows Activity Transitions. Corresponds to android.view.Window#FEATURE_ACTIVITY_TRANSITIONS. |
| `android:windowAllowEnterTransitionOverlap` | boolean |  | Flag indicating whether this Window's transition should overlap with the exiting transition of the calling Activity. Corresponds to android.view.Window#setAllowEnterTransitionOverlap(boolean). The default value is true. |
| `android:windowAllowReturnTransitionOverlap` | boolean |  | Flag indicating whether this Window's transition should overlap with the exiting transition of the called Activity when the called Activity finishes. Corresponds to android.view.Window#setAllowReturnTransitionOverlap(boolean). The default value is true. |
| `android:windowAnimationStyle` | reference |  | Reference to a style resource holding the set of window animations to use, which can be any of the attributes defined by android.R.styleable#WindowAnimation. |
| `android:windowBackground` | reference\|color |  | Drawable to use as the overall window background. As of android.os.Build.VERSION_CODES#HONEYCOMB, this may be a selector that uses state_accelerated to pick a non-solid color when running on devices that can draw such a bitmap with complex compositing on top at 60fps. There are a few special considerations to use when setting this drawable: This information will be used to infer the pixel format for your window's surface. If the drawable has any non-opaque pixels, your window will be translucent (32 bpp). If you want to draw the entire background yourself, you should set this drawable to some solid color that closely matches that background (so the system's preview of your window will match), and then in code manually set your window's background to null so it will not be drawn. |
| `android:windowBackgroundBlurRadius` | dimension |  | Blur the screen behind the window with the bounds of the window. The radius defines the size of the neighbouring area, from which pixels will be averaged to form the final color for each pixel in the region. A radius of 0 means no blur. The higher the radius, the denser the blur. Corresponds to android.view.Window#setBackgroundBlurRadius. |
| `android:windowBackgroundFallback` | reference\|color |  | Drawable to draw selectively within the inset areas when the windowBackground has been set to null. This protects against seeing visual garbage in the surface when the app has not drawn any content into this area. One example is when the user is resizing a window of an activity in multi-window mode. |
| `android:windowBlurBehindEnabled` | boolean |  | If set, everything behind the window will be blurred with radius windowBackgroundBlurRadius. |
| `android:windowBlurBehindRadius` | dimension |  | When windowBlurBehindEnabled is set, this is the amount of blur to apply behind the window. The range is from 0, which means no blur, to 150. |
| `android:windowClipToOutline` | boolean |  | Whether to clip window content to the outline of the window background. |
| `android:windowCloseOnTouchOutside` | boolean |  | Control whether a container should automatically close itself if the user touches outside of it. This only applies to activities and dialogs. Note: this attribute will only be respected for applications that are targeting android.os.Build.VERSION_CODES#HONEYCOMB or later. |
| `android:windowContentOverlay` | reference |  | This Drawable is overlaid over the foreground of the Window's content area, usually to place a shadow below the title. |
| `android:windowContentTransitionManager` | reference |  | Reference to a TransitionManager XML resource defining the desired transitions between different window content. |
| `android:windowContentTransitions` | boolean |  | Flag indicating whether this window requests that content changes be performed as scene changes with transitions. Corresponds to android.view.Window#FEATURE_CONTENT_TRANSITIONS. |
| `android:windowDisablePreview` | boolean |  | Flag allowing you to disable the splash screen for a window. The default value is false; if set to true, the system can never use the window's theme to show a splash screen before your actual instance is shown to the user. |
| `android:windowDrawsSystemBarBackgrounds` | boolean |  | Flag indicating whether this Window is responsible for drawing the background for the system bars. If true and the window is not floating, the system bars are drawn with a transparent background and the corresponding areas in this window are filled with the colors specified in android.R.attr#statusBarColor and android.R.attr#navigationBarColor. Corresponds to android.view.WindowManager.LayoutParams#FLAG_DRAWS_SYSTEM_BAR_BACKGROUNDS. |
| `android:windowElevation` | dimension |  | Elevation to use for the window. |
| `android:windowEnableSplitTouch` | boolean |  | Flag indicating that this window should allow touches to be split across other windows that also support split touch. The default value is true for applications with a targetSdkVersion of Honeycomb or newer; false otherwise. When this flag is false, the first pointer that goes down determines the window to which all subsequent touches go until all pointers go up. When this flag is true, each pointer (not necessarily the first) that goes down determines the window to which all subsequent touches of that pointer will go until that pointers go up thereby enabling touches with multiple pointers to be split across multiple windows. |
| `android:windowEnterAnimation` | reference |  | The animation used when a window is being added. |
| `android:windowEnterTransition` | reference |  | Reference to a Transition XML resource defining the desired Transition used to move Views into the initial Window's content Scene. Corresponds to android.view.Window#setEnterTransition(android.transition.Transition). |
| `android:windowExitAnimation` | reference |  | The animation used when a window is being removed. |
| `android:windowExitTransition` | reference |  | Reference to a Transition XML resource defining the desired Transition used to move Views out of the Window's content Scene when launching a new Activity. Corresponds to android.view.Window#setExitTransition(android.transition.Transition). |
| `android:windowFixedHeightMajor` | dimension\|fraction |  | A fixed height for the window along the major axis of the screen, that is, when in portrait. Can be either an absolute dimension or a fraction of the screen size in that dimension. |
| `android:windowFixedHeightMinor` | dimension\|fraction |  | A fixed height for the window along the minor axis of the screen, that is, when in landscape. Can be either an absolute dimension or a fraction of the screen size in that dimension. |
| `android:windowFixedWidthMajor` | dimension\|fraction |  | A fixed width for the window along the major axis of the screen, that is, when in landscape. Can be either an absolute dimension or a fraction of the screen size in that dimension. |
| `android:windowFixedWidthMinor` | dimension\|fraction |  | A fixed width for the window along the minor axis of the screen, that is, when in portrait. Can be either an absolute dimension or a fraction of the screen size in that dimension. |
| `android:windowFrame` | reference |  | Drawable to use as a frame around the window. |
| `android:windowFullscreen` | boolean |  | Flag indicating whether this window should fill the entire screen. Corresponds to android.view.WindowManager.LayoutParams#FLAG_FULLSCREEN. |
| `android:windowHideAnimation` | reference |  | The animation used when a window is going from VISIBLE to INVISIBLE. |
| `android:windowIsFloating` | boolean |  | Flag indicating whether this is a floating window. |
| `android:windowIsFrameRatePowerSavingsBalanced` | boolean |  | Offer Window the ability to opt out the UI Toolkit discrete variable refresh rate. This feature allows device to adjust refresh rate as needed and can be useful for power saving. Set to false to reduce the frame rate optimizations on devices with variable refresh rate screens. The default is true. |
| `android:windowIsTranslucent` | boolean |  | Flag indicating whether this is a translucent window. |
| `android:windowLayoutInDisplayCutoutMode` | enum | default / shortEdges / never / always | Controls how the window is laid out if there is a `DisplayCutout`. Defaults to `default`. But if the window fills the screen, and it belongs to an app targeting android.os.Build.VERSION_CODES#VANILLA_ICE_CREAM VANILLA_ICE_CREAM or above, the behavior will be the same as specifying `always` regardless. See also android.view.WindowManager.LayoutParams#layoutInDisplayCutoutMode WindowManager.LayoutParams.layoutInDisplayCutoutMode, android.view.WindowManager.LayoutParams#LAYOUT_IN_DISPLAY_CUTOUT_MODE_DEFAULT, android.view.WindowManager.LayoutParams#LAYOUT_IN_DISPLAY_CUTOUT_MODE_SHORT_EDGES, android.view.WindowManager.LayoutParams#LAYOUT_IN_DISPLAY_CUTOUT_MODE_NEVER, and android.view.DisplayCutout DisplayCutout |
| `android:windowLightNavigationBar` | boolean |  | If set, the navigation bar will be drawn such that it is compatible with a light navigation bar background. For this to take effect, the window must be drawing the system bar backgrounds with android.R.attr#windowDrawsSystemBarBackgrounds and the navigation bar must not have been requested to be translucent with android.R.attr#windowTranslucentNavigation. Corresponds to setting android.view.View#SYSTEM_UI_FLAG_LIGHT_NAVIGATION_BAR on the decor view and android.view.WindowInsetsController#APPEARANCE_LIGHT_NAVIGATION_BARS on the android.view.WindowInsetsController. |
| `android:windowLightStatusBar` | boolean |  | If set, the status bar will be drawn such that it is compatible with a light status bar background. For this to take effect, the window must be drawing the system bar backgrounds with android.R.attr#windowDrawsSystemBarBackgrounds and the status bar must not have been requested to be translucent with android.R.attr#windowTranslucentStatus. Corresponds to setting android.view.View#SYSTEM_UI_FLAG_LIGHT_STATUS_BAR on the decor view and android.view.WindowInsetsController#APPEARANCE_LIGHT_STATUS_BARS on the android.view.WindowInsetsController. |
| `android:windowMinWidthMajor` | dimension\|fraction |  | The minimum width the window is allowed to be, along the major axis of the screen. That is, when in landscape. Can be either an absolute dimension or a fraction of the screen size in that dimension. |
| `android:windowMinWidthMinor` | dimension\|fraction |  | The minimum width the window is allowed to be, along the minor axis of the screen. That is, when in portrait. Can be either an absolute dimension or a fraction of the screen size in that dimension. |
| `android:windowNoDisplay` | boolean |  | Flag indicating that this window should not be displayed at all. The default value is false; if set to true, and this window is the main window of an Activity, then it will never actually be added to the window manager. This means that your activity must immediately quit without waiting for user interaction, because there will be no such interaction coming. |
| `android:windowNoMoveAnimation` | boolean |  | Flag indicating whether this window should skip movement animations. See also android.view.WindowManager.LayoutParams#setCanPlayMoveAnimation |
| `android:windowNoTitle` | boolean |  | Flag indicating whether there should be no title on this window. |
| `android:windowOptOutEdgeToEdgeEnforcement` | boolean |  | Flag indicating whether this window would opt-out the edge-to-edge enforcement. If this is false, the edge-to-edge enforcement will be applied to the window if it belongs to an app targeting android.os.Build.VERSION_CODES#VANILLA_ICE_CREAM VANILLA_ICE_CREAM or above. The affected behaviors are: The framework will not fit the content view to the insets and will just pass through the android.view.WindowInsets to the content view, as if calling android.view.Window#setDecorFitsSystemWindows(boolean) with false. android.view.WindowManager.LayoutParams#layoutInDisplayCutoutMode of the fill-screen windows will behave as specifying android.view.WindowManager.LayoutParams#LAYOUT_IN_DISPLAY_CUTOUT_MODE_ALWAYS. The framework will set android.R.attr#statusBarColor, android.R.attr#navigationBarColor, and android.R.attr#navigationBarDividerColor to transparent. The frameworks will send Configuration no longer considering system insets. The Configuration will be stable regardless of the system insets change. If this is true, the edge-to-edge enforcement won't be applied. However, this attribute will be deprecated and disabled in a future SDK level. This is false by default. |
| `android:windowOutsetBottom` | dimension |  |  |
| `android:windowOverscan` | boolean |  | Flag indicating whether this window should extend into overscan region. Corresponds to android.view.WindowManager.LayoutParams#FLAG_LAYOUT_IN_OVERSCAN. @deprecated Overscan areas aren't set by any Android product anymore as of Android 11. |
| `android:windowReenterTransition` | reference |  | Reference to a Transition XML resource defining the desired Transition used to move Views in to the scene when returning from a previously-started Activity. Corresponds to android.view.Window#setReenterTransition(android.transition.Transition). |
| `android:windowReturnTransition` | reference |  | Reference to a Transition XML resource defining the desired Transition used to move Views out of the scene when the Window is preparing to close. Corresponds to android.view.Window#setReturnTransition(android.transition.Transition). |
| `android:windowSharedElementEnterTransition` | reference |  | Reference to a Transition XML resource defining the desired Transition used to move shared elements transferred into the Window's initial content Scene. Corresponds to android.view.Window#setSharedElementEnterTransition( android.transition.Transition). |
| `android:windowSharedElementExitTransition` | reference |  | Reference to a Transition XML resource defining the desired Transition used when starting a new Activity to move shared elements prior to transferring to the called Activity. Corresponds to android.view.Window#setSharedElementExitTransition( android.transition.Transition). |
| `android:windowSharedElementReenterTransition` | reference |  | Reference to a Transition XML resource defining the desired Transition used for shared elements transferred back to a calling Activity. Corresponds to android.view.Window#setSharedElementReenterTransition( android.transition.Transition). |
| `android:windowSharedElementReturnTransition` | reference |  | Reference to a Transition XML resource defining the desired Transition used to move shared elements transferred back to a calling Activity. Corresponds to android.view.Window#setSharedElementReturnTransition( android.transition.Transition). |
| `android:windowSharedElementsUseOverlay` | boolean |  | Indicates whether or not shared elements should use an overlay during transitions. The default value is true. |
| `android:windowShowAnimation` | reference |  | The animation used when a window is going from INVISIBLE to VISIBLE. |
| `android:windowShowWallpaper` | boolean |  | Flag indicating that this window's background should be the user's current wallpaper. Corresponds to android.view.WindowManager.LayoutParams#FLAG_SHOW_WALLPAPER. |
| `android:windowSoftInputMode` | flag | stateUnspecified / stateUnchanged / stateHidden / stateAlwaysHidden / stateVisible / stateAlwaysVisible / adjustUnspecified / adjustResize / adjustPan / adjustNothing | Defines the default soft input state that this window would like when it is displayed. Corresponds to android.view.WindowManager.LayoutParams#softInputMode. |
| `android:windowSplashScreenAnimatedIcon` | reference |  | Replace an icon in the center of the starting window, if the object is animated and drawable(e.g. AnimationDrawable, AnimatedVectorDrawable), then it will also play the animation while showing the starting window. |
| `android:windowSplashScreenAnimationDuration` | integer |  | The duration, in milliseconds, of the window splash screen icon animation duration when playing the splash screen starting window. The maximum animation duration should be limited below 1000ms. @deprecated Not used by framework starting from API level 33. The system estimates the duration of the vector animation automatically. |
| `android:windowSplashScreenBackground` | color |  | The background color for the splash screen, if not specify then system will calculate from windowBackground. |
| `android:windowSplashScreenBehavior` | enum | default / icon_preferred | Specify whether this application always wants the icon to be displayed on the splash screen. |
| `android:windowSplashScreenBrandingImage` | reference |  | Place a drawable image in the bottom of the starting window. The image can be used to represent the branding of the application. |
| `android:windowSplashScreenIconBackgroundColor` | color |  | Set a background behind the splash screen icon. This is useful if there is not enough contrast between the window background and the icon. Note the shape would also be masking like an icon. |
| `android:windowSplashscreenContent` | reference |  | Reference to a drawable to be used as the splash screen content of the window. This drawable will be placed on top of the android.R.attr#windowBackground with its bounds inset by the system bars. If the drawable should not be inset by the system bars, use a fullscreen theme. Note that even if no splashscreen content is set on the theme, the system may still show a splash screen using the other attributes on the theme, like the android.R.attr#windowBackground. [已废弃] Use windowSplashscreenAnimatedIcon instead. |
| `android:windowSwipeToDismiss` | boolean |  | Flag to indicate that a window can be swiped away to be dismissed. Corresponds to android.view.Window#FEATURE_SWIPE_TO_DISMISS. It will also dynamically change translucency of the window, if the windowIsTranslucent is not set. If windowIsTranslucent is set (to either true or false) it will obey that setting. @deprecated Swipe-to-dismiss isn't functional anymore. |
| `android:windowTitleBackgroundStyle` | reference |  | The style resource to use for a window's title area. |
| `android:windowTitleSize` | dimension |  | The style resource to use for a window's title bar height. |
| `android:windowTitleStyle` | reference |  | The style resource to use for a window's title text. |
| `android:windowTransitionBackgroundFadeDuration` | integer |  | The duration, in milliseconds, of the window background fade duration when transitioning into or away from an Activity when called with an Activity Transition. Corresponds to android.view.Window#setTransitionBackgroundFadeDuration(long). |
| `android:windowTranslucentNavigation` | boolean |  | Flag indicating whether this window requests a translucent navigation bar. Corresponds to android.view.WindowManager.LayoutParams#FLAG_TRANSLUCENT_NAVIGATION. |
| `android:windowTranslucentStatus` | boolean |  | Flag indicating whether this window requests a translucent status bar. Corresponds to android.view.WindowManager.LayoutParams#FLAG_TRANSLUCENT_STATUS. |


### X


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:x` | dimension |  | A coordinate in the X dimension. |


### Y


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:y` | dimension |  | A coordinate in the Y dimension. |
| `android:yearListItemActivatedTextAppearance` | reference |  | @hide The list year's text appearance in the list when activated. |
| `android:yearListItemTextAppearance` | reference |  | The list year's text appearance in the list. [已废弃] Use yearListTextColor. |
| `android:yearListSelectorColor` | color |  | The list year's selected circle color in the list. [已废弃] No longer displayed. |
| `android:yesNoPreferenceStyle` | reference |  | Default style for YesNoPreference. |


### Z


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:zAdjustment` | enum | normal / top / bottom | Allows for an adjustment of the Z ordering of the content being animated for the duration of the animation. The default value is normal. |


---


## 5. 控件 / 属性组索引


### 5.1 View 与布局相关（93 个）


| 属性组 | 属性数 | 属性列表 |
|--------|--------|----------|
| View | 123 | `id`、`tag`、`scrollX`、`scrollY`、`background`、`padding`、`paddingHorizontal`、`paddingVertical`、`paddingLeft`、`paddingTop`、`paddingRight`、`paddingBottom`、`paddingStart`、`paddingEnd`、`focusable`、`__removed3`、`__removed4`、`__removed5` …(+105) |
| ViewTag | 2 | `id`、`value` |
| Include | 2 | `id`、`visibility` |
| ViewGroup | 13 | `animateLayoutChanges`、`clipChildren`、`clipToPadding`、`layoutAnimation`、`animationCache`、`persistentDrawingCache`、`alwaysDrawnWithCache`、`addStatesFromChildren`、`descendantFocusability`、`touchscreenBlocksFocus`、`splitMotionEvents`、`layoutMode`、`transitionGroup` |
| ViewStub | 3 | `id`、`layout`、`inflatedId` |
| ViewGroup_Layout | 2 | `layout_width`、`layout_height` |
| ViewGroup_MarginLayout | 11 | `layout_width`、`layout_height`、`layout_margin`、`layout_marginLeft`、`layout_marginTop`、`layout_marginRight`、`layout_marginBottom`、`layout_marginStart`、`layout_marginEnd`、`layout_marginHorizontal`、`layout_marginVertical` |
| ActionMenuItemView | 1 | `minWidth` |
| AbsListView | 12 | `listSelector`、`drawSelectorOnTop`、`stackFromBottom`、`scrollingCache`、`textFilterEnabled`、`transcriptMode`、`cacheColorHint`、`fastScrollEnabled`、`fastScrollStyle`、`smoothScrollbar`、`choiceMode`、`fastScrollAlwaysVisible` |
| RecycleListView | 2 | `paddingBottomNoButtons`、`paddingTopNoTitle` |
| AbsSpinner | 1 | `entries` |
| AnalogClock | 13 | `dial`、`hand_hour`、`hand_minute`、`hand_second`、`timeZone`、`dialTint`、`dialTintMode`、`hand_hourTint`、`hand_hourTintMode`、`hand_minuteTint`、`hand_minuteTintMode`、`hand_secondTint`、`hand_secondTintMode` |
| Button | 0 |  |
| Chronometer | 2 | `format`、`countDown` |
| CompoundButton | 4 | `checked`、`button`、`buttonTint`、`buttonTintMode` |
| CheckedTextView | 5 | `checked`、`checkMark`、`checkMarkTint`、`checkMarkTintMode`、`checkMarkGravity` |
| EditText | 1 | `enableTextStylingShortcuts` |
| FrameLayout | 1 | `measureAllChildren` |
| MaxHeightFrameLayout | 1 | `maxHeight` |
| ExpandableListView | 11 | `groupIndicator`、`childIndicator`、`indicatorLeft`、`indicatorRight`、`childIndicatorLeft`、`childIndicatorRight`、`childDivider`、`indicatorStart`、`indicatorEnd`、`childIndicatorStart`、`childIndicatorEnd` |
| Gallery | 4 | `gravity`、`animationDuration`、`spacing`、`unselectedAlpha` |
| GridView | 6 | `horizontalSpacing`、`verticalSpacing`、`stretchMode`、`columnWidth`、`numColumns`、`gravity` |
| ImageSwitcher | 0 |  |
| ImageView | 11 | `src`、`scaleType`、`adjustViewBounds`、`maxWidth`、`maxHeight`、`tint`、`baselineAlignBottom`、`cropToPadding`、`baseline`、`drawableAlpha`、`tintMode` |
| ToggleButton | 3 | `textOn`、`textOff`、`disabledAlpha` |
| RelativeLayout | 2 | `gravity`、`ignoreGravity` |
| LinearLayout | 9 | `orientation`、`gravity`、`baselineAligned`、`baselineAlignedChildIndex`、`weightSum`、`measureWithLargestChild`、`divider`、`showDividers`、`dividerPadding` |
| GridLayout | 7 | `orientation`、`rowCount`、`columnCount`、`useDefaultMargins`、`alignmentMode`、`rowOrderPreserved`、`columnOrderPreserved` |
| ListView | 7 | `entries`、`divider`、`dividerHeight`、`headerDividersEnabled`、`footerDividersEnabled`、`overScrollHeader`、`overScrollFooter` |
| PreferenceFrameLayout | 4 | `borderTop`、`borderBottom`、`borderLeft`、`borderRight` |
| PreferenceFrameLayout_Layout | 1 | `layout_removeBorders` |
| MenuView | 9 | `itemTextAppearance`、`horizontalDivider`、`verticalDivider`、`headerBackground`、`itemBackground`、`windowAnimationStyle`、`itemIconDisabledAlpha`、`preserveIconSpacing`、`subMenuArrow` |
| IconMenuView | 5 | `rowHeight`、`maxRows`、`maxItemsPerRow`、`maxItems`、`moreIcon` |
| ProgressBar | 27 | `min`、`max`、`progress`、`secondaryProgress`、`indeterminate`、`indeterminateOnly`、`indeterminateDrawable`、`progressDrawable`、`indeterminateDuration`、`indeterminateBehavior`、`minWidth`、`maxWidth`、`minHeight`、`maxHeight`、`interpolator`、`animationResolution`、`mirrorForRtl`、`progressTint` …(+9) |
| SeekBar | 9 | `thumb`、`thumbOffset`、`splitTrack`、`useDisabledAlpha`、`thumbTint`、`thumbTintMode`、`tickMark`、`tickMarkTint`、`tickMarkTintMode` |
| NotificationProgressBar | 2 | `tracker`、`trackerHeight` |
| StackView | 2 | `resOutColor`、`clickColor` |
| RatingBar | 4 | `numStars`、`rating`、`stepSize`、`isIndicator` |
| RadioGroup | 2 | `checkedButton`、`orientation` |
| TableLayout | 3 | `stretchColumns`、`shrinkColumns`、`collapseColumns` |
| TableRow | 0 |  |
| TableRow_Cell | 2 | `layout_column`、`layout_span` |
| TabWidget | 5 | `divider`、`tabStripEnabled`、`tabStripLeft`、`tabStripRight`、`tabLayout` |
| TextClock | 3 | `format12Hour`、`format24Hour`、`timeZone` |
| TextSwitcher | 0 |  |
| TextView | 106 | `bufferType`、`text`、`hint`、`textColor`、`textColorHighlight`、`searchResultHighlightColor`、`focusedSearchResultHighlightColor`、`textColorHint`、`textAppearance`、`textSize`、`textScaleX`、`typeface`、`textStyle`、`textFontWeight`、`fontFamily`、`textLocale`、`textColorLink`、`cursorVisible` …(+88) |
| AutoCompleteTextView | 9 | `completionHint`、`completionHintView`、`completionThreshold`、`dropDownSelector`、`dropDownAnchor`、`dropDownWidth`、`dropDownHeight`、`inputType`、`popupTheme` |
| PopupWindow | 6 | `popupBackground`、`popupElevation`、`popupAnimationStyle`、`overlapAnchor`、`popupEnterTransition`、`popupExitTransition` |
| ListPopupWindow | 2 | `dropDownVerticalOffset`、`dropDownHorizontalOffset` |
| ViewAnimator | 3 | `inAnimation`、`outAnimation`、`animateFirstView` |
| ViewFlipper | 2 | `flipInterval`、`autoStart` |
| AdapterViewAnimator | 4 | `inAnimation`、`outAnimation`、`loopViews`、`animateFirstView` |
| AdapterViewFlipper | 2 | `flipInterval`、`autoStart` |
| ViewSwitcher | 0 |  |
| ScrollView | 1 | `fillViewport` |
| HorizontalScrollView | 1 | `fillViewport` |
| Spinner | 10 | `prompt`、`spinnerMode`、`dropDownSelector`、`popupTheme`、`popupBackground`、`popupElevation`、`dropDownWidth`、`popupPromptView`、`gravity`、`disableChildrenWhenDisabled` |
| DatePicker | 22 | `firstDayOfWeek`、`minDate`、`maxDate`、`spinnersShown`、`calendarViewShown`、`internalLayout`、`legacyLayout`、`headerTextColor`、`headerBackground`、`yearListItemTextAppearance`、`yearListItemActivatedTextAppearance`、`calendarTextColor`、`datePickerMode`、`startYear`、`endYear`、`headerMonthTextAppearance`、`headerDayOfMonthTextAppearance`、`headerYearTextAppearance` …(+4) |
| TwoLineListItem | 1 | `mode` |
| SlidingDrawer | 7 | `handle`、`content`、`orientation`、`bottomOffset`、`topOffset`、`allowSingleTap`、`animateOnClick` |
| GestureOverlayView | 12 | `gestureStrokeWidth`、`gestureColor`、`uncertainGestureColor`、`fadeOffset`、`fadeDuration`、`gestureStrokeType`、`gestureStrokeLengthThreshold`、`gestureStrokeSquarenessThreshold`、`gestureStrokeAngleThreshold`、`eventsInterceptionEnabled`、`fadeEnabled`、`orientation` |
| QuickContactBadge | 1 | `quickContactWindowSize` |
| AbsoluteLayout_Layout | 2 | `layout_x`、`layout_y` |
| LinearLayout_Layout | 4 | `layout_width`、`layout_height`、`layout_weight`、`layout_gravity` |
| GridLayout_Layout | 7 | `layout_row`、`layout_rowSpan`、`layout_rowWeight`、`layout_column`、`layout_columnSpan`、`layout_columnWeight`、`layout_gravity` |
| FrameLayout_Layout | 1 | `layout_gravity` |
| RelativeLayout_Layout | 23 | `layout_toLeftOf`、`layout_toRightOf`、`layout_above`、`layout_below`、`layout_alignBaseline`、`layout_alignLeft`、`layout_alignTop`、`layout_alignRight`、`layout_alignBottom`、`layout_alignParentLeft`、`layout_alignParentTop`、`layout_alignParentRight`、`layout_alignParentBottom`、`layout_centerInParent`、`layout_centerHorizontal`、`layout_centerVertical`、`layout_alignWithParentIfMissing`、`layout_toStartOf` …(+5) |
| VerticalSlider_Layout | 1 | `layout_scale` |
| WeightedLinearLayout | 4 | `majorWeightMin`、`minorWeightMin`、`majorWeightMax`、`minorWeightMax` |
| CalendarView | 17 | `firstDayOfWeek`、`minDate`、`maxDate`、`monthTextAppearance`、`weekDayTextAppearance`、`dateTextAppearance`、`daySelectorColor`、`dayHighlightColor`、`calendarViewMode`、`showWeekNumber`、`shownWeekCount`、`selectedWeekBackgroundColor`、`focusedMonthDateColor`、`unfocusedMonthDateColor`、`weekNumberColor`、`weekSeparatorLineColor`、`selectedDateVerticalBar` |
| NumberPicker | 11 | `solidColor`、`selectionDivider`、`selectionDividerHeight`、`selectionDividersDistance`、`internalMinHeight`、`internalMaxHeight`、`internalMinWidth`、`internalMaxWidth`、`internalLayout`、`virtualButtonPressedDrawable`、`hideWheelUntilFocused` |
| TimePicker | 14 | `legacyLayout`、`internalLayout`、`headerTextColor`、`headerBackground`、`numbersTextColor`、`numbersInnerTextColor`、`numbersBackgroundColor`、`numbersSelectorColor`、`timePickerMode`、`headerAmPmTextAppearance`、`headerTimeTextAppearance`、`amPmTextColor`、`amPmBackgroundColor`、`dialogMode` |
| MapView | 1 | `apiKey` |
| ActivityChooserView | 2 | `initialActivityCount`、`expandActivityOverflowButtonDrawable` |
| KeyboardView | 12 | `keyboardViewStyle`、`keyBackground`、`keyTextSize`、`labelTextSize`、`keyTextColor`、`keyPreviewLayout`、`keyPreviewOffset`、`keyPreviewHeight`、`verticalCorrection`、`popupLayout`、`shadowColor`、`shadowRadius` |
| SlidingTab | 1 | `orientation` |
| GlowPadView | 2 | `targetDescriptions`、`directionDescriptions` |
| LockPatternView | 9 | `aspect`、`pathColor`、`regularColor`、`errorColor`、`successColor`、`dotColor`、`dotActivatedColor`、`keepDotActivated`、`enlargeVertexEntryArea` |
| SearchView | 16 | `layout`、`iconifiedByDefault`、`maxWidth`、`queryHint`、`defaultQueryHint`、`imeOptions`、`inputType`、`closeIcon`、`goIcon`、`searchIcon`、`searchHintIcon`、`voiceIcon`、`commitIcon`、`suggestionRowLayout`、`queryBackground`、`submitBackground` |
| Switch | 14 | `thumb`、`thumbTint`、`thumbTintMode`、`track`、`trackTint`、`trackTintMode`、`textOn`、`textOff`、`thumbTextPadding`、`switchTextAppearance`、`switchMinWidth`、`switchPadding`、`splitTrack`、`showText` |
| MediaRouteButton | 4 | `externalRouteEnabledDrawable`、`mediaRouteTypes`、`minWidth`、`minHeight` |
| PagedView | 3 | `pageSpacing`、`scrollIndicatorPaddingLeft`、`scrollIndicatorPaddingRight` |
| Toolbar | 28 | `titleTextAppearance`、`subtitleTextAppearance`、`title`、`subtitle`、`gravity`、`titleMargin`、`titleMarginStart`、`titleMarginEnd`、`titleMarginTop`、`titleMarginBottom`、`contentInsetStart`、`contentInsetEnd`、`contentInsetLeft`、`contentInsetRight`、`contentInsetStartWithNavigation`、`contentInsetEndWithActions`、`maxButtonHeight`、`navigationButtonStyle` …(+10) |
| Toolbar_LayoutParams | 1 | `layout_gravity` |
| ActionBar_LayoutParams | 1 | `layout_gravity` |
| ResolverDrawerLayout | 5 | `maxWidth`、`maxCollapsedHeight`、`maxCollapsedHeightSmall`、`showAtTop`、`ignoreOffsetTopLimit` |
| MessagingLinearLayout | 1 | `spacing` |
| DateTimeView | 3 | `showRelative`、`relativeTimeDisambiguationText`、`relativeTimeUnitDisplayLength` |
| ResolverDrawerLayout_LayoutParams | 5 | `layout_alwaysShow`、`layout_ignoreOffset`、`layout_gravity`、`layout_hasNestedScrollIndicator`、`layout_maxHeight` |
| VideoView2 | 3 | `enableControlView`、`enableSubtitle`、`viewType` |
| RecyclerView | 6 | `layoutManager`、`orientation`、`descendantFocusability`、`spanCount`、`reverseLayout`、`stackFromEnd` |
| Magnifier | 7 | `magnifierWidth`、`magnifierHeight`、`magnifierZoom`、`magnifierElevation`、`magnifierVerticalOffset`、`magnifierHorizontalOffset`、`magnifierColorOverlay` |
| CachingIconView | 2 | `maxDrawableWidth`、`maxDrawableHeight` |


### 5.2 其他属性组（主题、Drawable、动画、Preference 等，205 个）


| 属性组 | 属性数 |
|--------|--------|
| Theme | 450 |
| Window | 71 |
| AlertDialog | 22 |
| ButtonBarLayout | 1 |
| FragmentAnimation | 6 |
| WindowAnimation | 30 |
| InputMethod | 15 |
| InputMethod_Subtype | 13 |
| SpellChecker | 2 |
| SpellChecker_Subtype | 5 |
| AccessibilityService | 23 |
| AccessibilityShortcutTarget | 7 |
| PrintService | 4 |
| HostApduService | 7 |
| OffHostApduService | 8 |
| AidGroup | 2 |
| AidFilter | 1 |
| AidPrefixFilter | 1 |
| PollingLoopFilter | 2 |
| PollingLoopPatternFilter | 2 |
| HostNfcFService | 1 |
| SystemCodeFilter | 1 |
| Nfcid2Filter | 1 |
| T3tPmmFilter | 1 |
| FastScroll | 14 |
| TextAppearance | 24 |
| TextViewAppearance | 1 |
| SelectionModeDrawables | 4 |
| SuggestionSpan | 2 |
| InputExtras | 0 |
| Drawable | 2 |
| DrawableWrapper | 1 |
| StateListDrawable | 7 |
| AnimatedStateListDrawable | 7 |
| StateListDrawableItem | 1 |
| AnimatedStateListDrawableItem | 2 |
| AnimatedStateListDrawableTransition | 4 |
| AnimationDrawable | 3 |
| AnimationDrawableItem | 2 |
| StateListAnimatorItem | 1 |
| ColorStateListItem | 3 |
| AnimationScaleListDrawable | 0 |
| AnimationScaleListDrawableItem | 1 |
| GradientDrawable | 14 |
| GradientDrawableSize | 2 |
| GradientDrawableGradient | 9 |
| GradientDrawableSolid | 1 |
| GradientDrawableStroke | 4 |
| DrawableCorners | 5 |
| GradientDrawablePadding | 4 |
| LayerDrawable | 9 |
| LayerDrawableItem | 11 |
| LevelListDrawableItem | 3 |
| RotateDrawable | 6 |
| AnimatedRotateDrawable | 6 |
| MaterialProgressDrawable | 6 |
| InsetDrawable | 7 |
| AnimatedImageDrawable | 4 |
| BitmapDrawable | 13 |
| NinePatchDrawable | 6 |
| ColorDrawable | 1 |
| AdaptiveIconDrawableLayer | 1 |
| RippleDrawable | 3 |
| ScaleDrawable | 6 |
| ClipDrawable | 3 |
| ShapeDrawablePadding | 4 |
| ShapeDrawable | 6 |
| VectorDrawable | 13 |
| VectorDrawableGroup | 8 |
| VectorDrawablePath | 14 |
| VectorDrawableClipPath | 2 |
| AnimatedVectorDrawable | 1 |
| AnimatedVectorDrawableTarget | 2 |
| NotificationProgressDrawable | 2 |
| NotificationProgressDrawableSegments | 4 |
| NotificationProgressDrawablePoints | 4 |
| Animation | 15 |
| AnimationSet | 6 |
| RotateAnimation | 4 |
| ScaleAnimation | 6 |
| TranslateAnimation | 4 |
| AlphaAnimation | 2 |
| ClipRectAnimation | 8 |
| ExtendAnimation | 8 |
| LayoutAnimation | 4 |
| GridLayoutAnimation | 4 |
| AccelerateInterpolator | 1 |
| DecelerateInterpolator | 1 |
| CycleInterpolator | 1 |
| AnticipateInterpolator | 1 |
| OvershootInterpolator | 1 |
| AnticipateOvershootInterpolator | 2 |
| PathInterpolator | 5 |
| Transition | 4 |
| EpicenterTranslateClipReveal | 3 |
| Fade | 1 |
| Slide | 1 |
| VisibilityTransition | 1 |
| TransitionTarget | 6 |
| TransitionSet | 1 |
| ChangeTransform | 2 |
| ChangeBounds | 1 |
| TransitionManager | 3 |
| ArcMotion | 3 |
| PatternPathMotion | 1 |
| Animator | 9 |
| PropertyValuesHolder | 4 |
| Keyframe | 4 |
| PropertyAnimator | 4 |
| AnimatorSet | 1 |
| DrawableStates | 18 |
| ViewDrawableStates | 10 |
| MenuItemCheckedState | 2 |
| MenuItemUncheckedState | 1 |
| MenuItemCheckedFocusedState | 3 |
| MenuItemUncheckedFocusedState | 2 |
| ExpandableListChildIndicatorState | 1 |
| ExpandableListGroupIndicatorState | 2 |
| PopupWindowBackgroundState | 1 |
| TextViewMultiLineBackgroundState | 1 |
| Searchable | 22 |
| SearchableActionKey | 4 |
| Menu | 0 |
| MenuGroup | 6 |
| MenuItem | 23 |
| PreferenceGroup | 1 |
| PreferenceHeader | 7 |
| Preference | 17 |
| CheckBoxPreference | 3 |
| DialogPreference | 6 |
| ListPreference | 2 |
| MultiSelectListPreference | 2 |
| RingtonePreference | 3 |
| VolumePreference | 1 |
| InputMethodService | 3 |
| VoiceInteractionSession | 0 |
| KeyboardViewPreviewState | 1 |
| Keyboard | 4 |
| Keyboard_Row | 2 |
| Keyboard_Key | 12 |
| AppWidgetProviderInfo | 19 |
| WallpaperPreviewInfo | 1 |
| Fragment | 11 |
| DeviceAdmin | 1 |
| Wallpaper | 11 |
| Dream | 4 |
| TrustAgent | 4 |
| AccountAuthenticator | 6 |
| SyncAdapter | 7 |
| AutofillService | 3 |
| AutofillService_CompatibilityPackage | 2 |
| OnDeviceRecognitionService | 1 |
| ContentCaptureService | 1 |
| TranslationService | 1 |
| Icon | 2 |
| IconDefault | 1 |
| ContactsDataKind | 6 |
| SettingInjectorService | 4 |
| QuickAccessWalletService | 4 |
| RecognitionService | 2 |
| VoiceInteractionService | 8 |
| GameService | 1 |
| GameModeConfig | 5 |
| VoiceEnrollmentApplication | 4 |
| ActionBar | 29 |
| ActionMode | 6 |
| Pointer | 25 |
| PointerIcon | 3 |
| PointerIconVectorTheme | 4 |
| Storage | 8 |
| SwitchPreference | 5 |
| SeekBarPreference | 3 |
| PreferenceFragment | 2 |
| PreferenceScreen | 2 |
| PreferenceActivity | 3 |
| TextToSpeechEngine | 1 |
| KeyboardLayout | 7 |
| KeyboardGlyphMap | 3 |
| KeyGlyph | 2 |
| ModifierGlyph | 2 |
| HardwareDefinedShortcut | 3 |
| FunctionRowKey | 1 |
| Bookmark | 2 |
| KeyguardGlowStripView | 4 |
| FragmentBreadCrumbs | 3 |
| EdgeEffect | 1 |
| TvInputService | 5 |
| TvInteractiveAppService | 1 |
| TvAdService | 1 |
| RatingSystemDefinition | 4 |
| RatingDefinition | 4 |
| Lighting | 5 |
| RestrictionEntry | 7 |
| GradientColor | 12 |
| GradientColorItem | 2 |
| ActivityTaskDescription | 7 |
| Shortcut | 7 |
| ShortcutCategories | 1 |
| FontFamilyFont | 5 |
| FontFamily | 5 |
| NotificationTheme | 4 |
| LocaleConfig | 1 |
| LocaleConfig_Locale | 1 |
| CredentialProvider | 2 |
| CredentialProvider_Capabilities | 1 |


---


## 6. 官方资源与延伸阅读


| 资源 | 地址 |
|------|------|
| AOSP 官方源码（本文件数据源） | `https://android.googlesource.com/platform/frameworks/base/` → `core/res/res/values/attrs.xml` |
| GitHub 官方镜像 | `https://github.com/aosp-mirror/platform_frameworks_base` |
| Android Code Search（在线查阅） | `https://cs.android.com` |
| 官方布局指南 | `https://developer.android.com/develop/ui/views/layout/declaring` |
| 官方 View 参考 | `https://developer.android.com/reference/android/view/View` |
| 官方资源类型说明 | `https://developer.android.com/guide/topics/resources/` |
| AndroidX 源码（含 ConstraintLayout/RecyclerView 等属性定义） | `https://github.com/androidx/androidx` |
| Material Components（MaterialButton、TextInputLayout 等） | `https://github.com/material-components/material-components-android` |

### 常见易错点

1. **`gravity` 与 `layout_gravity` 混淆**：前者管自身内容位置，后者向父容器申请位置。
2. **`layout_margin` 与 `padding` 混淆**：margin 是控件与外部的距离，padding 是控件边缘与自身内容的距离。
3. **给不支持的容器写 `layout_weight`**：只有 LinearLayout（及继承它的）支持。
4. **用 `px` 做尺寸**：不同屏幕密度表现不一致，一律用 `dp`（字号用 `sp`）。
5. **属性用错控件**：`android:text` 写在 ImageView 或布局容器上会编译失败。
6. **`match_parent` 与 `wrap_content` 不可拼错**，旧名 `fill_parent` 虽等价但已废弃。
7. **RelativeLayout 的相对规则需先给目标视图 `android:id`**，否则 `@id/xxx` 引用不到。
