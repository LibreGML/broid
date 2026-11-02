<!--
AI-USAGE-INSTRUCTIONS
=====================
本文件是 **Android Layout / View 的 XML 属性权威速查**（投喂版），
由 AOSP 官方源码 platform_frameworks_base 的 core/res/res/values/attrs.xml 逐条解析生成
（Google 官方 GitHub 镜像 aosp-mirror，main 分支）。

生成 Android layout XML 时必须遵守：

1. `android:layout_width` 与 `android:layout_height` 是每个视图的必需属性，缺一编译报错。
   取值 match_parent / wrap_content 或具体尺寸（dp），禁止用 px。
2. 属性只能用于声明它的控件类型或其子类。`android:text` 只能用于 TextView 及其子类
   （Button、EditText、CheckBox…），不能用于 ImageView、LinearLayout 等。
3. `layout_*` 前缀是 LayoutParams，含义由**父容器**决定，不是控件自身属性：
   `layout_gravity` 是子视图向父容器申请位置，`gravity` 是控件决定自身内容位置。
4. enum 只能取其中一个值；flag 可用 `|` 组合（如 `gravity="center|bottom"`）。
5. 尺寸用 dp（字号用 sp），颜色支持 #RGB/#ARGB/#RRGGBB/#AARRGGBB，资源用 @drawable/x、@string/x、@color/x。
6. 属性名驼峰区分大小写（textColor、layout_marginStart）。
7. **本文件仅覆盖 Android 平台内置（framework）属性**。AndroidX / Material 组件
   （ConstraintLayout、RecyclerView、CardView、TextInputLayout、MaterialButton 等）的属性
   定义在其各自仓库，不在此文件内，不可从本文件推断。
=====================
-->

# Android Layout / View XML 属性速查（AOSP 官方源 · 投喂版）

> 来源：AOSP 官方 `platform_frameworks_base` → `core/res/res/values/attrs.xml`（Google 官方 GitHub 镜像 `aosp-mirror`，main 分支）。
> 覆盖 **653 个视图相关属性**、**93 个控件/属性组**，含全部 enum/flag 取值与官方注释。

> **范围**：仅 Android 平台内置（framework）属性。AndroidX / Material 组件（ConstraintLayout、RecyclerView、CardView、TextInputLayout 等）的属性不在本文件内。


---


## 0. 使用总则


```xml
<LinearLayout xmlns:android="http://schemas.android.com/apk/res/android"
    xmlns:app="http://schemas.android.com/apk/res-auto"
    android:layout_width="match_parent"
    android:layout_height="wrap_content"
    android:orientation="vertical">
</LinearLayout>
```

- `android:` 平台属性（本文件全部）｜`app:` 自定义/AndroidX 属性｜`tools:` 仅 IDE 预览

| format | 含义 | 示例 |
|--------|------|------|
| `string` | 字符串 | `android:text="Hi"`（建议 `@string/x`） |
| `boolean` | 布尔 | `true` / `false` |
| `integer` / `float` | 整数 / 浮点 | `android:maxLines="3"` / `android:alpha="0.5"` |
| `dimension` | 尺寸 | `16dp`、字号用 `14sp`，**勿用 px** |
| `color` | 颜色 | `#FF0000`、`#80FF0000`、`@color/x` |
| `reference` | 资源引用 | `@drawable/x`、`@string/x`、`@+id/x` |
| `fraction` | 百分比 | `50%` / `50%p` |
| `enum` | 枚举，取其一 | `android:visibility="gone"` |
| `flag` | 位标志，可 `\|` 组合 | `android:gravity="center\|bottom"` |

多类型用 `|` 连接（如 `reference|color`）表示"类型可选其一"，与属性值中的 `|`（位组合）含义不同。

**固定值**：`match_parent`（撑满父容器，旧名 `fill_parent` 已废弃但等价）、`wrap_content`（包裹内容）。


---


## 1. View —— 所有控件通用属性（123 个）


> 对**任何**控件与布局容器都有效。下文各控件只列自身新增属性。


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


---


## 2. 常用控件自身属性


> 完整可用属性 = §1 通用属性 + 本节自身属性 + 父容器支持的 `layout_*`。


### 2.1 TextView


文本显示。Button / EditText / CheckBox / RadioButton / Switch 的父类。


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
| `android:inputType` | flag | none text textCapCharacters textCapWords textCapSentences textAutoCorrect textAutoComplete textMultiLine textImeMultiLine textNoSuggestions textEnableTextConversionSuggestions textUri textEmailAddress textEmailSubject textShortMessage textLongMessage textPersonName textPostalAddress textPassword textVisiblePassword textWebEditText textFilter textPhonetic textWebEmailAddress …(共33) | The type of data being placed in a text field, used to help an input method decide how to let the user enter text. The constants here correspond to those defined by android.text.InputType. Generally you can select a single value, though some can be combined together as indicated. Setting this attribute to anything besides none also implies that the text is editable. |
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


### 2.2 EditText


可编辑输入框。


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
| `android:inputType` | flag | none text textCapCharacters textCapWords textCapSentences textAutoCorrect textAutoComplete textMultiLine textImeMultiLine textNoSuggestions textEnableTextConversionSuggestions textUri textEmailAddress textEmailSubject textShortMessage textLongMessage textPersonName textPostalAddress textPassword textVisiblePassword textWebEditText textFilter textPhonetic textWebEmailAddress …(共33) | The type of data being placed in a text field, used to help an input method decide how to let the user enter text. The constants here correspond to those defined by android.text.InputType. Generally you can select a single value, though some can be combined together as indicated. Setting this attribute to anything besides none also implies that the text is editable. |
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


### 2.3 Button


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
| `android:inputType` | flag | none text textCapCharacters textCapWords textCapSentences textAutoCorrect textAutoComplete textMultiLine textImeMultiLine textNoSuggestions textEnableTextConversionSuggestions textUri textEmailAddress textEmailSubject textShortMessage textLongMessage textPersonName textPostalAddress textPassword textVisiblePassword textWebEditText textFilter textPhonetic textWebEmailAddress …(共33) | The type of data being placed in a text field, used to help an input method decide how to let the user enter text. The constants here correspond to those defined by android.text.InputType. Generally you can select a single value, though some can be combined together as indicated. Setting this attribute to anything besides none also implies that the text is editable. |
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


### 2.4 CompoundButton


可勾选控件基类，CheckBox / RadioButton / ToggleButton 均使用它定义的属性。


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
| `android:inputType` | flag | none text textCapCharacters textCapWords textCapSentences textAutoCorrect textAutoComplete textMultiLine textImeMultiLine textNoSuggestions textEnableTextConversionSuggestions textUri textEmailAddress textEmailSubject textShortMessage textLongMessage textPersonName textPostalAddress textPassword textVisiblePassword textWebEditText textFilter textPhonetic textWebEmailAddress …(共33) | The type of data being placed in a text field, used to help an input method decide how to let the user enter text. The constants here correspond to those defined by android.text.InputType. Generally you can select a single value, though some can be combined together as indicated. Setting this attribute to anything besides none also implies that the text is editable. |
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


### 2.5 Switch


开关。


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
| `android:inputType` | flag | none text textCapCharacters textCapWords textCapSentences textAutoCorrect textAutoComplete textMultiLine textImeMultiLine textNoSuggestions textEnableTextConversionSuggestions textUri textEmailAddress textEmailSubject textShortMessage textLongMessage textPersonName textPostalAddress textPassword textVisiblePassword textWebEditText textFilter textPhonetic textWebEmailAddress …(共33) | The type of data being placed in a text field, used to help an input method decide how to let the user enter text. The constants here correspond to those defined by android.text.InputType. Generally you can select a single value, though some can be combined together as indicated. Setting this attribute to anything besides none also implies that the text is editable. |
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


### 2.6 ImageView


图片显示；ImageButton 的属性也取自此处。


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


### 2.7 LinearLayout


线性布局。子项可用 `layout_weight` 分配剩余空间。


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


### 2.8 RelativeLayout


相对布局。子项用 `layout_align*`、`layout_to*Of`、`layout_center*` 定位。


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


### 2.9 FrameLayout


帧布局，子项层叠，用 `layout_gravity` 控制位置。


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


### 2.10 GridLayout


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


### 2.11 TableLayout


表格布局（继承 LinearLayout），配合 TableRow 使用。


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


### 2.12 ScrollView


垂直滚动容器。**只能有一个直接子视图**。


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


### 2.13 HorizontalScrollView


水平滚动容器，同样只能有一个直接子视图。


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


### 2.14 ListView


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


### 2.15 GridView


网格列表。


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


### 2.16 Spinner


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


### 2.17 ProgressBar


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


### 2.18 SeekBar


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


### 2.19 RatingBar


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


### 2.20 RadioGroup


单选组（继承 LinearLayout），内含多个 RadioButton。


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


### 2.21 SearchView


搜索框。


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
| `android:inputType` | flag | none text textCapCharacters textCapWords textCapSentences textAutoCorrect textAutoComplete textMultiLine textImeMultiLine textNoSuggestions textEnableTextConversionSuggestions textUri textEmailAddress textEmailSubject textShortMessage textLongMessage textPersonName textPostalAddress textPassword textVisiblePassword textWebEditText textFilter textPhonetic textWebEmailAddress …(共33) | The type of data being placed in a text field, used to help an input method decide how to let the user enter text. The constants here correspond to those defined by android.text.InputType. Generally you can select a single value, though some can be combined together as indicated. Setting this attribute to anything besides none also implies that the text is editable. |
| `android:closeIcon` | reference |  | Close button icon. |
| `android:goIcon` | reference |  | Go button icon. |
| `android:searchIcon` | reference |  | Search icon. |
| `android:searchHintIcon` | reference |  | Search icon displayed as a text field hint. |
| `android:voiceIcon` | reference |  | Voice button icon. |
| `android:commitIcon` | reference |  | Commit icon shown in the query suggestion row. |
| `android:suggestionRowLayout` | reference |  | Layout for query suggestion rows. |
| `android:queryBackground` | reference |  | Background for the section containing the search query. |
| `android:submitBackground` | reference |  | Background for the section containing the action (for example, voice search). |


### 2.22 Toolbar


工具栏（AOSP 版；app 通常用 androidx.appcompat.widget.Toolbar）。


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


### 2.23 ViewStub


惰性加载占位，inflate 后才占用资源。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:layout` | reference |  | Supply an identifier for the layout resource to inflate when the ViewStub becomes visible or when forced to do so. The layout resource must be a valid reference to a layout. |
| `android:inflatedId` | reference |  | Overrides the id of the inflated View with this value. |


### 2.24 SurfaceView


独立绘图表面的视图，无专属属性。


> 无专属属性，使用 §1 的 View 通用属性。


**布局参数（`ViewGroup_Layout`）**：`android:layout_width`、`android:layout_height`


**布局参数（`ViewGroup_MarginLayout`）**：`android:layout_width`、`android:layout_height`、`android:layout_margin`、`android:layout_marginLeft`、`android:layout_marginTop`、`android:layout_marginRight`、`android:layout_marginBottom`、`android:layout_marginStart`、`android:layout_marginEnd`、`android:layout_marginHorizontal`、`android:layout_marginVertical`


### 2.25 Space


轻量空白间隔，无专属属性。


> 无专属属性，使用 §1 的 View 通用属性。


**布局参数（`ViewGroup_Layout`）**：`android:layout_width`、`android:layout_height`


**布局参数（`ViewGroup_MarginLayout`）**：`android:layout_width`、`android:layout_height`、`android:layout_margin`、`android:layout_marginLeft`、`android:layout_marginTop`、`android:layout_marginRight`、`android:layout_marginBottom`、`android:layout_marginStart`、`android:layout_marginEnd`、`android:layout_marginHorizontal`、`android:layout_marginVertical`


### 2.26 Chronometer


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
| `android:inputType` | flag | none text textCapCharacters textCapWords textCapSentences textAutoCorrect textAutoComplete textMultiLine textImeMultiLine textNoSuggestions textEnableTextConversionSuggestions textUri textEmailAddress textEmailSubject textShortMessage textLongMessage textPersonName textPostalAddress textPassword textVisiblePassword textWebEditText textFilter textPhonetic textWebEmailAddress …(共33) | The type of data being placed in a text field, used to help an input method decide how to let the user enter text. The constants here correspond to those defined by android.text.InputType. Generally you can select a single value, though some can be combined together as indicated. Setting this attribute to anything besides none also implies that the text is editable. |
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


### 2.27 TextClock


显示当前时间的文本控件。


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
| `android:inputType` | flag | none text textCapCharacters textCapWords textCapSentences textAutoCorrect textAutoComplete textMultiLine textImeMultiLine textNoSuggestions textEnableTextConversionSuggestions textUri textEmailAddress textEmailSubject textShortMessage textLongMessage textPersonName textPostalAddress textPassword textVisiblePassword textWebEditText textFilter textPhonetic textWebEmailAddress …(共33) | The type of data being placed in a text field, used to help an input method decide how to let the user enter text. The constants here correspond to those defined by android.text.InputType. Generally you can select a single value, though some can be combined together as indicated. Setting this attribute to anything besides none also implies that the text is editable. |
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


### 2.28 CalendarView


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


### 2.29 NumberPicker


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


### 2.30 AutoCompleteTextView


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
| `android:inputType` | flag | none text textCapCharacters textCapWords textCapSentences textAutoCorrect textAutoComplete textMultiLine textImeMultiLine textNoSuggestions textEnableTextConversionSuggestions textUri textEmailAddress textEmailSubject textShortMessage textLongMessage textPersonName textPostalAddress textPassword textVisiblePassword textWebEditText textFilter textPhonetic textWebEmailAddress …(共33) | The type of data being placed in a text field, used to help an input method decide how to let the user enter text. The constants here correspond to those defined by android.text.InputType. Generally you can select a single value, though some can be combined together as indicated. Setting this attribute to anything besides none also implies that the text is editable. |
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


### 2.31 ViewFlipper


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


### 2.32 CheckedTextView


带勾选状态的文本。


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
| `android:inputType` | flag | none text textCapCharacters textCapWords textCapSentences textAutoCorrect textAutoComplete textMultiLine textImeMultiLine textNoSuggestions textEnableTextConversionSuggestions textUri textEmailAddress textEmailSubject textShortMessage textLongMessage textPersonName textPostalAddress textPassword textVisiblePassword textWebEditText textFilter textPhonetic textWebEmailAddress …(共33) | The type of data being placed in a text field, used to help an input method decide how to let the user enter text. The constants here correspond to those defined by android.text.InputType. Generally you can select a single value, though some can be combined together as indicated. Setting this attribute to anything besides none also implies that the text is editable. |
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


---


## 3. 布局参数（LayoutParams）


> 以 `layout_` 开头，写在**子视图**上，由**父容器**解析；用错父容器会被忽略。


### ViewGroup_Layout


通用布局参数：任何父容器都识别的宽高设置。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:layout_width` | dimension | fill_parent / match_parent / wrap_content | Specifies the basic width of the view. This is a required attribute for any view inside of a containing layout manager. Its value may be a dimension (such as "12dip") for a constant width or one of the special constants. |
| `android:layout_height` | dimension | fill_parent / match_parent / wrap_content | Specifies the basic height of the view. This is a required attribute for any view inside of a containing layout manager. Its value may be a dimension (such as "12dip") for a constant height or one of the special constants. |


### ViewGroup_MarginLayout


通用外边距：LinearLayout、RelativeLayout、FrameLayout 等多数容器都支持。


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


Toolbar 子项专属。


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:layout_gravity` | flag | top / bottom / left / right / center_vertical / fill_vertical / center_horizontal / fill_horizontal / center / fill / clip_vertical / clip_horizontal / start / end | Standard gravity constant that a child supplies to its parent. Defines how the child view should be positioned, on both the X and Y axes, within its enclosing layout. |


---


## 4. 枚举与位标志属性完整取值


> enum 只能取其一；flag 可用 `|` 组合。


#### `android:ellipsize` — enum（取其一）


Where to ellipsize text.


| 取值 | 常量值 |
|------|--------|
| `none` | 0 |
| `start` | 1 |
| `middle` | 2 |
| `end` | 3 |
| `marquee` | 4 |


#### `android:gravity` — flag（可 `|` 组合）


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


#### `android:imeOptions` — flag（可 `|` 组合）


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


#### `android:importantForAutofill` — flag（可 `|` 组合）


Hints the Android System whether the view node associated with this View should be included in a view structure used for autofill purposes.


| 取值 | 位值 |
|------|------|
| `auto` | 0 |
| `yes` | 0x1 |
| `no` | 0x2 |
| `yesExcludeDescendants` | 0x4 |
| `noExcludeDescendants` | 0x8 |


#### `android:inputType` — flag（可 `|` 组合）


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


#### `android:layout_gravity` — flag（可 `|` 组合）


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


#### `android:layout_height` — enum（取其一）


Specifies the basic height of the view. This is a required attribute for any view inside of a containing layout manager. Its value may be a dimension (such as "12dip") for a constant height or one of the special constants.


| 取值 | 常量值 |
|------|--------|
| `fill_parent` | -1 |
| `match_parent` | -1 |
| `wrap_content` | -2 |


#### `android:layout_width` — enum（取其一）


Specifies the basic width of the view. This is a required attribute for any view inside of a containing layout manager. Its value may be a dimension (such as "12dip") for a constant width or one of the special constants.


| 取值 | 常量值 |
|------|--------|
| `fill_parent` | -1 |
| `match_parent` | -1 |
| `wrap_content` | -2 |


#### `android:orientation` — enum（取其一）


Standard orientation constant.


| 取值 | 常量值 |
|------|--------|
| `horizontal` | 0 |
| `vertical` | 1 |


#### `android:scaleType` — enum（取其一）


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


#### `android:textAlignment` — enum（取其一）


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


#### `android:textStyle` — flag（可 `|` 组合）


Default text typeface style.


| 取值 | 位值 |
|------|------|
| `normal` | 0 |
| `bold` | 1 |
| `italic` | 2 |


#### `android:visibility` — enum（取其一）


Controls the initial visibility of the view.


| 取值 | 常量值 |
|------|--------|
| `visible` | 0 |
| `invisible` | 1 |
| `gone` | 2 |


#### `android:accessibilityDataSensitive` — enum（取其一）


Describes whether this view should allow interactions from AccessibilityServices only if the service sets the isAccessibilityTool property.


| 取值 | 常量值 |
|------|--------|
| `auto` | 0 |
| `yes` | 1 |
| `no` | 2 |


#### `android:accessibilityLiveRegion` — enum（取其一）


Indicates to accessibility services whether the user should be notified when this view changes.


| 取值 | 常量值 |
|------|--------|
| `none` | 0 |
| `polite` | 1 |
| `assertive` | 2 |


#### `android:alignmentMode` — enum（取其一）


Alignment constants.


| 取值 | 常量值 |
|------|--------|
| `alignBounds` | 0 |
| `alignMargins` | 1 |


#### `android:autoLink` — flag（可 `|` 组合）


Controls whether links such as urls and email addresses are automatically found and converted to clickable links. The default value is "none", disabling this feature.


| 取值 | 位值 |
|------|------|
| `none` | 0x00 |
| `web` | 0x01 |
| `email` | 0x02 |
| `phone` | 0x04 |
| `map` | 0x08 |
| `all` | 0x0f |


#### `android:autoSizeTextType` — enum（取其一）


Specify the type of auto-size. Note that this feature is not supported by EditText, works only for TextView.


| 取值 | 常量值 |
|------|--------|
| `none` | 0 |
| `uniform` | 1 |


#### `android:backgroundTintMode` — enum（取其一）


Blending mode used to apply the background tint.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |
| `add` | 16 |


#### `android:breakStrategy` — enum（取其一）


Break strategy (control over paragraph layout).


| 取值 | 常量值 |
|------|--------|
| `simple` | 0 |
| `high_quality` | 1 |
| `balanced` | 2 |


#### `android:bufferType` — enum（取其一）


Determines the minimum type that getText() will return. The default is "normal". Note that EditText and LogTextBox always return Editable, even if you specify something less powerful here.


| 取值 | 常量值 |
|------|--------|
| `normal` | 0 |
| `spannable` | 1 |
| `editable` | 2 |


#### `android:buttonGravity` — flag（可 `|` 组合）


| 取值 | 位值 |
|------|------|
| `top` | 0x30 |
| `bottom` | 0x50 |


#### `android:buttonTintMode` — enum（取其一）


Blending mode used to apply the button graphic tint.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |
| `add` | 16 |


#### `android:calendarViewMode` — enum（取其一）


@hide Which style of calendar delegate to use.


| 取值 | 常量值 |
|------|--------|
| `holo` | 0 |
| `material` | 1 |


#### `android:capitalize` — enum（取其一）


If set, specifies that this TextView has a textual input method and should automatically capitalize what the user types. The default is "none". [已废弃] Use inputType instead.


| 取值 | 常量值 |
|------|--------|
| `none` | 0 |
| `sentences` | 1 |
| `words` | 2 |
| `characters` | 3 |


#### `android:checkMarkGravity` — flag（可 `|` 组合）


Gravity for aligning a CheckedTextView's checkmark to one side or the other.


| 取值 | 位值 |
|------|------|
| `left` | 0x03 |
| `right` | 0x05 |
| `start` | 0x00800003 |
| `end` | 0x00800005 |


#### `android:checkMarkTintMode` — enum（取其一）


Blending mode used to apply the check mark tint.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |
| `add` | 16 |


#### `android:choiceMode` — enum（取其一）


Defines the choice behavior for the view. By default, lists do not have any choice behavior. By setting the choiceMode to singleChoice, the list allows up to one item to be in a chosen state. By setting the choiceMode to multipleChoice, the list allows any number of items to be chosen. Finally, by setting the choiceMode to multipleChoiceModal the list allows any number of items to be chosen in a special selection mode. The application will supply a android.widget.AbsListView.MultiChoiceModeListener using android.widget.AbsListView#setMultiChoiceModeListener to control the selection mode. This uses the android.view.ActionMode API.


| 取值 | 常量值 |
|------|--------|
| `none` | 0 |
| `singleChoice` | 1 |
| `multipleChoice` | 2 |
| `multipleChoiceModal` | 3 |


#### `android:contentSensitivity` — enum（取其一）


Sets whether this view renders sensitive content. @FlaggedApi("android.view.flags.sensitive_content_app_protection_api")


| 取值 | 常量值 |
|------|--------|
| `auto` | 0 |
| `sensitive` | 0x1 |
| `notSensitive` | 0x2 |


#### `android:datePickerMode` — enum（取其一）


Defines the look of the widget. Prior to the L release, the only choice was spinner. As of L, with the Material theme selected, the default layout is calendar, but this attribute can be used to force spinner to be used instead.


| 取值 | 常量值 |
|------|--------|
| `spinner` | 1 |
| `calendar` | 2 |


#### `android:descendantFocusability` — enum（取其一）


Defines the relationship between the ViewGroup and its descendants when looking for a View to take focus.


| 取值 | 常量值 |
|------|--------|
| `beforeDescendants` | 0 |
| `afterDescendants` | 1 |
| `blocksDescendants` | 2 |


#### `android:dialTintMode` — enum（取其一）


Blending mode used to apply the dial graphic tint.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |
| `add` | 16 |


#### `android:drawableTintMode` — enum（取其一）


Blending mode used to apply the compound (left, top, etc.) drawables tint.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |
| `add` | 16 |


#### `android:drawingCacheQuality` — enum（取其一）


Defines the quality of translucent drawing caches. This property is used only when the drawing cache is enabled and translucent. The default value is auto. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11.


| 取值 | 常量值 |
|------|--------|
| `auto` | 0 |
| `low` | 1 |
| `high` | 2 |


#### `android:dropDownHeight` — enum（取其一）


Specifies the basic height of the dropdown. Its value may be a dimension (such as "12dip") for a constant height, fill_parent or match_parent to fill the height of the screen, or wrap_content to match the height of the content of the drop down.


| 取值 | 常量值 |
|------|--------|
| `fill_parent` | -1 |
| `match_parent` | -1 |
| `wrap_content` | -2 |


#### `android:dropDownWidth` — enum（取其一）


Specifies the basic width of the dropdown. Its value may be a dimension (such as "12dip") for a constant width, fill_parent or match_parent to match the width of the screen, or wrap_content to match the width of the anchored view.


| 取值 | 常量值 |
|------|--------|
| `fill_parent` | -1 |
| `match_parent` | -1 |
| `wrap_content` | -2 |


#### `android:fadingEdge` — flag（可 `|` 组合）


This attribute is ignored in API level 14 (android.os.Build.VERSION_CODES#ICE_CREAM_SANDWICH) and higher. Using fading edges may introduce noticeable performance degradations and should be used only when required by the application's visual design. To request fading edges with API level 14 and above, use the `android:requiresFadingEdge` attribute instead.


| 取值 | 位值 |
|------|------|
| `none` | 0x00000000 |
| `horizontal` | 0x00001000 |
| `vertical` | 0x00002000 |


#### `android:focusable` — enum（取其一）


Controls whether a view can take focus. By default, this is "auto" which lets the framework determine whether a user can move focus to a view. By setting this attribute to true the view is allowed to take focus. By setting it to "false" the view will not take focus. This value does not impact the behavior of directly calling android.view.View#requestFocus, which will always request focus regardless of this view. It only impacts where focus navigation will try to move focus.


| 取值 | 常量值 |
|------|--------|
| `auto` | 0x00000010 |


#### `android:foregroundGravity` — flag（可 `|` 组合）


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


#### `android:foregroundTintMode` — enum（取其一）


Blending mode used to apply the foreground tint.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |
| `add` | 16 |


#### `android:gestureStrokeType` — enum（取其一）


Defines the type of strokes that define a gesture.


| 取值 | 常量值 |
|------|--------|
| `single` | 0 |
| `multiple` | 1 |


#### `android:hand_hourTintMode` — enum（取其一）


Blending mode used to apply the hour hand graphic tint.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |
| `add` | 16 |


#### `android:hand_minuteTintMode` — enum（取其一）


Blending mode used to apply the minute hand graphic tint.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |
| `add` | 16 |


#### `android:hand_secondTintMode` — enum（取其一）


Blending mode used to apply the second hand graphic tint.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |
| `add` | 16 |


#### `android:hyphenationFrequency` — enum（取其一）


Frequency of automatic hyphenation.


| 取值 | 常量值 |
|------|--------|
| `none` | 0 |
| `normal` | 1 |
| `full` | 2 |
| `normalFast` | 3 |
| `fullFast` | 4 |


#### `android:importantForAccessibility` — enum（取其一）


Describes whether or not this view is important for accessibility. If it is important, the view fires accessibility events and is reported to accessibility services that query the screen. Note: While not recommended, an accessibility service may decide to ignore this attribute and operate on all views in the view tree.


| 取值 | 常量值 |
|------|--------|
| `auto` | 0 |
| `yes` | 1 |
| `no` | 2 |
| `noHideDescendants` | 4 |


#### `android:importantForContentCapture` — flag（可 `|` 组合）


Hints the Android System whether the view node associated with this View should be use for content capture purposes.


| 取值 | 位值 |
|------|------|
| `auto` | 0 |
| `yes` | 0x1 |
| `no` | 0x2 |
| `yesExcludeDescendants` | 0x4 |
| `noExcludeDescendants` | 0x8 |


#### `android:indeterminateBehavior` — enum（取其一）


Defines how the indeterminate mode should behave when the progress reaches max. Only affects the indeterminate animation if the indeterminate Drawable does not implement android.graphics.drawable.Animatable.


| 取值 | 常量值 |
|------|--------|
| `repeat` | 1 |
| `cycle` | 2 |


#### `android:indeterminateTintMode` — enum（取其一）


Blending mode used to apply the indeterminate progress indicator tint.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |
| `add` | 16 |


#### `android:justificationMode` — enum（取其一）


Mode for justification.


| 取值 | 常量值 |
|------|--------|
| `none` | 0 |
| `inter_word` | 1 |
| `inter_character` | 2 |


#### `android:layerType` — enum（取其一）


Specifies the type of layer backing this view. The default value is none. Refer to android.view.View#setLayerType(int, android.graphics.Paint) for more information.


| 取值 | 常量值 |
|------|--------|
| `none` | 0 |
| `software` | 1 |
| `hardware` | 2 |


#### `android:layoutDirection` — enum（取其一）


Defines the direction of layout drawing. This typically is associated with writing direction of the language script used. The possible values are "ltr" for Left-to-Right, "rtl" for Right-to-Left, "locale", and "inherit" from parent view. If there is nothing to inherit, "locale" is used. "locale" falls back to "en-US". "ltr" is the direction used in "en-US". The default for this attribute is "inherit".


| 取值 | 常量值 |
|------|--------|
| `ltr` | 0 |
| `rtl` | 1 |
| `inherit` | 2 |
| `locale` | 3 |


#### `android:layoutMode` — enum（取其一）


Defines the layout mode of this ViewGroup.


| 取值 | 常量值 |
|------|--------|
| `clipBounds` | 0 |
| `opticalBounds` | 1 |


#### `android:lineBreakStyle` — enum（取其一）


Specifies the strictness of line-breaking rules applied within an element.


| 取值 | 常量值 |
|------|--------|
| `none` | 0 |
| `loose` | 1 |
| `normal` | 2 |
| `strict` | 3 |


#### `android:lineBreakWordStyle` — enum（取其一）


Specifies the phrase-based breaking opportunities.


| 取值 | 常量值 |
|------|--------|
| `none` | 0 |
| `phrase` | 1 |


#### `android:marqueeRepeatLimit` — enum（取其一）


The number of times to repeat the marquee animation. Only applied if the TextView has marquee enabled.


| 取值 | 常量值 |
|------|--------|
| `marquee_forever` | -1 |


#### `android:mediaRouteTypes` — enum（取其一）


The types of media routes the button and its resulting chooser will filter by.


| 取值 | 常量值 |
|------|--------|
| `liveAudio` | 0x1 |
| `user` | 0x800000 |


#### `android:mode` — enum（取其一）


| 取值 | 常量值 |
|------|--------|
| `oneLine` | 1 |
| `collapsing` | 2 |
| `twoLine` | 3 |


#### `android:numColumns` — enum（取其一）


Defines how many columns to show.


| 取值 | 常量值 |
|------|--------|
| `auto_fit` | -1 |


#### `android:numeric` — flag（可 `|` 组合）


If set, specifies that this TextView has a numeric input method. The default is false. [已废弃] Use inputType instead.


| 取值 | 位值 |
|------|------|
| `integer` | 0x01 |
| `signed` | 0x03 |
| `decimal` | 0x05 |


#### `android:outlineProvider` — enum（取其一）


ViewOutlineProvider used to determine the View's Outline.


| 取值 | 常量值 |
|------|--------|
| `background` | 0 |
| `none` | 1 |
| `bounds` | 2 |
| `paddedBounds` | 3 |


#### `android:overScrollMode` — enum（取其一）


Defines over-scrolling behavior. This property is used only if the View is scrollable. Over-scrolling is the ability for the user to receive feedback when attempting to scroll beyond meaningful content.


| 取值 | 常量值 |
|------|--------|
| `always` | 0 |
| `ifContentScrolls` | 1 |
| `never` | 2 |


#### `android:persistentDrawingCache` — flag（可 `|` 组合）


Defines the persistence of the drawing cache. The drawing cache might be enabled by a ViewGroup for all its children in specific situations (for instance during a scrolling.) This property lets you persist the cache in memory after its initial usage. Persisting the cache consumes more memory but may prevent frequent garbage collection if the cache is created over and over again. By default the persistence is set to scrolling. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11.


| 取值 | 位值 |
|------|------|
| `none` | 0x0 |
| `animation` | 0x1 |
| `scrolling` | 0x2 |
| `all` | 0x3 |


#### `android:pointerIcon` — enum（取其一）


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


#### `android:progressBackgroundTintMode` — enum（取其一）


Blending mode used to apply the progress indicator background tint.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |
| `add` | 16 |


#### `android:progressTintMode` — enum（取其一）


Blending mode used to apply the progress indicator tint.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |
| `add` | 16 |


#### `android:quickContactWindowSize` — enum（取其一）


| 取值 | 常量值 |
|------|--------|
| `modeSmall` | 1 |
| `modeMedium` | 2 |
| `modeLarge` | 3 |


#### `android:relativeTimeDisambiguationText` — flag（可 `|` 组合）


For relative times, controls what kinds of times get disambiguation text. The default value is "future". Does nothing if showRelative=false.


| 取值 | 位值 |
|------|------|
| `past` | 0x01 |
| `future` | 0x02 |


#### `android:relativeTimeUnitDisplayLength` — enum（取其一）


For relative times, sets the length of the time unit displayed (minutes, hours, etc.). Does nothing if showRelative=false.


| 取值 | 常量值 |
|------|--------|
| `shortest` | 0 |
| `medium` | 1 |


#### `android:requiresFadingEdge` — flag（可 `|` 组合）


Defines which edges should be faded on scrolling.


| 取值 | 位值 |
|------|------|
| `none` | 0x00000000 |
| `horizontal` | 0x00001000 |
| `vertical` | 0x00002000 |


#### `android:scrollCaptureHint` — flag（可 `|` 组合）


Hints the Android System whether the this View should be considered a scroll capture target.


| 取值 | 位值 |
|------|------|
| `auto` | 0 |
| `include` | 0x1 |
| `exclude` | 0x2 |
| `excludeDescendants` | 0x4 |


#### `android:scrollIndicators` — flag（可 `|` 组合）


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


#### `android:scrollbarStyle` — enum（取其一）


Controls the scrollbar style and position. The scrollbars can be overlaid or inset. When inset, they add to the padding of the view. And the scrollbars can be drawn inside the padding area or on the edge of the view. For example, if a view has a background drawable and you want to draw the scrollbars inside the padding specified by the drawable, you can use insideOverlay or insideInset. If you want them to appear at the edge of the view, ignoring the padding, then you can use outsideOverlay or outsideInset.


| 取值 | 常量值 |
|------|--------|
| `insideOverlay` | 0x0 |
| `insideInset` | 0x01000000 |
| `outsideOverlay` | 0x02000000 |
| `outsideInset` | 0x03000000 |


#### `android:scrollbars` — flag（可 `|` 组合）


Defines which scrollbars should be displayed on scrolling or not.


| 取值 | 位值 |
|------|------|
| `none` | 0x00000000 |
| `horizontal` | 0x00000100 |
| `vertical` | 0x00000200 |


#### `android:secondaryProgressTintMode` — enum（取其一）


Blending mode used to apply the secondary progress indicator tint.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |
| `add` | 16 |


#### `android:showDividers` — flag（可 `|` 组合）


Setting for which dividers to show.


| 取值 | 位值 |
|------|------|
| `none` | 0 |
| `beginning` | 1 |
| `middle` | 2 |
| `end` | 4 |


#### `android:spinnerMode` — enum（取其一）


Display mode for spinner options.


| 取值 | 常量值 |
|------|--------|
| `dialog` | 0 |
| `dropdown` | 1 |


#### `android:stretchMode` — enum（取其一）


Defines how columns should stretch to fill the available empty space, if any.


| 取值 | 常量值 |
|------|--------|
| `none` | 0 |
| `spacingWidth` | 1 |
| `columnWidth` | 2 |
| `spacingWidthUniform` | 3 |


#### `android:textDirection` — enum（取其一）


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


#### `android:thumbTintMode` — enum（取其一）


Blending mode used to apply the thumb tint.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |
| `add` | 16 |


#### `android:tickMarkTintMode` — enum（取其一）


Blending mode used to apply the tick mark tint.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |
| `add` | 16 |


#### `android:timePickerMode` — enum（取其一）


Defines the look of the widget. Prior to the L release, the only choice was spinner. As of L, with the Material theme selected, the default layout is clock, but this attribute can be used to force spinner to be used instead.


| 取值 | 常量值 |
|------|--------|
| `spinner` | 1 |
| `clock` | 2 |


#### `android:tintMode` — enum（取其一）


Blending mode used to apply the image tint.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |
| `add` | 16 |


#### `android:trackTintMode` — enum（取其一）


Blending mode used to apply the track tint.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |
| `add` | 16 |


#### `android:transcriptMode` — enum（取其一）


Sets the transcript mode for the list. In transcript mode, the list scrolls to the bottom to make new items visible when they are added.


| 取值 | 常量值 |
|------|--------|
| `disabled` | 0 |
| `normal` | 1 |
| `alwaysScroll` | 2 |


#### `android:typeface` — enum（取其一）


Default text typeface.


| 取值 | 常量值 |
|------|--------|
| `normal` | 0 |
| `sans` | 1 |
| `serif` | 2 |
| `monospace` | 3 |


#### `android:verticalScrollbarPosition` — enum（取其一）


Determines which side the vertical scroll bar should be placed on.


| 取值 | 常量值 |
|------|--------|
| `defaultPosition` | 0 |
| `left` | 1 |
| `right` | 2 |


#### `android:viewType` — enum（取其一）


| 取值 | 常量值 |
|------|--------|
| `surfaceView` | 0 |
| `textureView` | 1 |


---


## 5. 视图相关属性字典（653 个）


> 按字母序，覆盖全部视图/布局/控件可用的平台属性。


### #


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:__removed0` | boolean |  |  |
| `android:__removed1` | reference |  |  |
| `android:__removed3` |  |  | Removed View attributes without a specified format (b/131100106) |
| `android:__removed4` |  |  |  |
| `android:__removed5` |  |  |  |


### A


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:accessibilityDataSensitive` | integer | auto / yes / no | Describes whether this view should allow interactions from AccessibilityServices only if the service sets the isAccessibilityTool property. |
| `android:accessibilityHeading` | boolean |  | Whether or not this view is a heading for accessibility purposes. |
| `android:accessibilityLiveRegion` | integer | none / polite / assertive | Indicates to accessibility services whether the user should be notified when this view changes. |
| `android:accessibilityPaneTitle` | string |  | The title this view should present to accessibility as a pane title. See android.view.View#setAccessibilityPaneTitle(CharSequence) |
| `android:accessibilityTraversalAfter` | integer |  | Sets the id of a view that screen readers are requested to visit before this view. Requests that a screen-reader visits the content of the other view before the content of this one. This does nothing if either view is not important for accessibility. android.view.View#setAccessibilityTraversalAfter(int) |
| `android:accessibilityTraversalBefore` | integer |  | Sets the id of a view that screen readers are requested to visit after this view. Requests that a screen-reader visits the content of this view before the content of the one it precedes. This does nothing if either view is not important for accessibility. android.view.View#setAccessibilityTraversalBefore(int) |
| `android:addStatesFromChildren` | boolean |  | Sets whether this ViewGroup's drawable states also include its children's drawable states. This is used, for example, to make a group appear to be focused when its child EditText or button is focused. |
| `android:adjustViewBounds` | boolean |  | Set this to true if you want the ImageView to adjust its bounds to preserve the aspect ratio of its drawable. |
| `android:alignmentMode` | enum | alignBounds / alignMargins | Alignment constants. |
| `android:allowClickWhenDisabled` | boolean |  | Whether or not allow clicks on disabled view. |
| `android:allowSingleTap` | boolean |  | Indicates whether the drawer can be opened/closed by a single tap on the handle. (If false, the user must drag or fling, or click using the trackball, to open/close the drawer.) Default is true. |
| `android:allowUndo` | boolean |  | Whether undo should be allowed for editable text. Defaults to true. |
| `android:alpha` | float |  | alpha property of the view, as a value between 0 (completely transparent) and 1 (completely opaque). |
| `android:alwaysDrawnWithCache` | boolean |  | Defines whether the ViewGroup should always draw its children using their drawing cache or not. The default value is true. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:amPmBackgroundColor` | color |  | The background color state list for the AM/PM selectors. [已废弃] Use headerBackground instead. |
| `android:amPmTextColor` | color |  | The color for the AM/PM selectors. [已废弃] Use headerTextColor instead. |
| `android:animateFirstView` | boolean |  | Defines whether to animate the current View when the ViewAnimation is first displayed. |
| `android:animateLayoutChanges` | boolean |  | Defines whether changes in layout (caused by adding and removing items) should cause a LayoutTransition to run. When this flag is set to true, a default LayoutTransition object will be set on the ViewGroup container and default animations will run when these layout changes occur. |
| `android:animateOnClick` | boolean |  | Indicates whether the drawer should be opened/closed with an animation when the user clicks the handle. Default is true. |
| `android:animationCache` | boolean |  | Defines whether layout animations should create a drawing cache for their children. Enabling the animation cache consumes more memory and requires a longer initialization but provides better performance. The animation cache is enabled by default. |
| `android:animationDuration` | integer |  | Sets how long a transition animation should run (in milliseconds) when layout has changed. Only relevant if animation is turned on. |
| `android:animationResolution` | integer |  | Timeout between frames of animation in milliseconds. [已废弃] Not used by the framework. |
| `android:apiKey` | string |  | Value is a string that specifies the Maps API Key to use. |
| `android:aspect` | string |  | Aspect to use when drawing LockPatternView. Choices are "square"(default), "lock_width" or "lock_height" |
| `android:autoHandwritingEnabled` | boolean |  | Whether or not the auto handwriting initiation is enabled in this View. For a view with an active android.view.inputmethod.InputConnection, if auto handwriting initiation is enabled, stylus movement within its view boundary will automatically trigger the handwriting mode. See android.view.View#setAutoHandwritingEnabled. The default value of this flag is configurable by the device manufacturer. |
| `android:autoLink` | flag | none / web / email / phone / map / all | Controls whether links such as urls and email addresses are automatically found and converted to clickable links. The default value is "none", disabling this feature. |
| `android:autoSizeMaxTextSize` | dimension |  | The maximum text size constraint to be used when auto-sizing text. |
| `android:autoSizeMinTextSize` | dimension |  | The minimum text size constraint to be used when auto-sizing text. |
| `android:autoSizePresetSizes` |  |  | Resource array of dimensions to be used in conjunction with `autoSizeTextType` set to `uniform`. Overrides `autoSizeStepGranularity` if set. |
| `android:autoSizeStepGranularity` | dimension |  | Specify the auto-size step size if `autoSizeTextType` is set to `uniform`. The default is 1px. Overwrites `autoSizePresetSizes` if set. |
| `android:autoSizeTextType` | enum | none / uniform | Specify the type of auto-size. Note that this feature is not supported by EditText, works only for TextView. |
| `android:autoStart` | boolean |  | When true, automatically start animating. |
| `android:autoText` | boolean |  | If set, specifies that this TextView has a textual input method and automatically corrects some common spelling errors. The default is "false". [已废弃] Use inputType instead. |
| `android:autofillHints` | string\|reference |  | Describes the content of a view so that a autofill service can fill in the appropriate data. Multiple hints can be combined in a comma separated list or an array of strings to mean e.g. emailAddress or postalAddress. |


### B


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:background` | reference\|color |  | A drawable to use as the background. This can be either a reference to a full drawable resource (such as a PNG image, 9-patch, XML state list description, etc), or a solid color such as "#ff000000" (black). |
| `android:backgroundTint` | color |  | Tint to apply to the background. |
| `android:backgroundTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the background tint. |
| `android:baseline` | dimension |  | The offset of the baseline within this view. See {see android.view.View#getBaseline} for details |
| `android:baselineAlignBottom` | boolean |  | If true, the image view will be baseline aligned with based on its bottom edge. |
| `android:baselineAligned` | boolean |  | When set to false, prevents the layout from aligning its children's baselines. This attribute is particularly useful when the children use different values for gravity. The default value is true. |
| `android:baselineAlignedChildIndex` | integer |  | When a linear layout is part of another layout that is baseline aligned, it can specify which of its children to baseline align to (that is, which child TextView). |
| `android:borderBottom` | dimension |  | Padding to use at the bottom of the prefs content. |
| `android:borderLeft` | dimension |  | Padding to use at the left of the prefs content. |
| `android:borderRight` | dimension |  | Padding to use at the right of the prefs content. |
| `android:borderTop` | dimension |  | Padding to use at the top of the prefs content. |
| `android:bottomOffset` | dimension |  | Extra offset for the handle at the bottom of the SlidingDrawer. |
| `android:breakStrategy` | enum | simple / high_quality / balanced | Break strategy (control over paragraph layout). |
| `android:bufferType` | enum | normal / spannable / editable | Determines the minimum type that getText() will return. The default is "normal". Note that EditText and LogTextBox always return Editable, even if you specify something less powerful here. |
| `android:button` | reference |  | Drawable used for the button graphic (for example, checkbox and radio button). |
| `android:buttonGravity` | flag | top / bottom |  |
| `android:buttonTint` | color |  | Tint to apply to the button graphic. |
| `android:buttonTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the button graphic tint. |


### C


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:cacheColorHint` | color |  | Indicates that this list will always be drawn on top of solid, single-color opaque background. This allows the list to optimize drawing. |
| `android:calendarTextColor` | color |  | The text color list of the calendar. |
| `android:calendarViewMode` | enum | holo / material | @hide Which style of calendar delegate to use. |
| `android:calendarViewShown` | boolean |  | Whether the calendar view is shown. Only valid for "spinner" mode. |
| `android:capitalize` | enum | none / sentences / words / characters | If set, specifies that this TextView has a textual input method and should automatically capitalize what the user types. The default is "none". [已废弃] Use inputType instead. |
| `android:checkMark` | reference |  | Drawable used for the check mark graphic. |
| `android:checkMarkGravity` | flag | left / right / start / end | Gravity for aligning a CheckedTextView's checkmark to one side or the other. |
| `android:checkMarkTint` | color |  | Tint to apply to the check mark. |
| `android:checkMarkTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the check mark tint. |
| `android:checked` | boolean |  | Indicates the initial checked state of this button. |
| `android:checkedButton` | integer |  | The id of the child radio button that should be checked by default within this radio group. |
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
| `android:clipToOutline` | boolean |  | Whether the View's Outline should be used to clip the contents of the View. Only a single non-rectangular clip can be applied on a View at any time. Circular clips from a android.view.ViewAnimationUtils#createCircularReveal(View, int, int, float, float) circular reveal animation take priority over Outline clipping, and child Outline clipping takes priority over Outline clipping done by a parent. Note that this flag will only be respected if the View's Outline returns true from android.graphics.Outline#canClip(). |
| `android:clipToPadding` | boolean |  | Defines whether the ViewGroup will clip its children and resize (but not clip) any EdgeEffect to its padding, if padding is not zero. This property is set to true by default. |
| `android:closeIcon` | reference |  | Close button icon. |
| `android:collapseColumns` | string |  | The zero-based index of the columns to collapse. The column indices must be separated by a comma: 1, 2, 5. Illegal and duplicate indices are ignored. |
| `android:collapseContentDescription` | string |  | Text to set as the content description for the collapse button. |
| `android:collapseIcon` | reference |  | Icon drawable to use for the collapse button. |
| `android:columnCount` | integer |  | The maximum number of columns to create when automatically positioning children. |
| `android:columnOrderPreserved` | boolean |  | When set to true, forces column boundaries to appear in the same order as column indices. The default is true. See android.widget.GridLayout#setColumnOrderPreserved(boolean). |
| `android:columnWidth` | dimension |  | Specifies the fixed width for each column. |
| `android:commitIcon` | reference |  | Commit icon shown in the query suggestion row. |
| `android:completionHint` | string |  | Defines the hint displayed in the drop down menu. |
| `android:completionHintView` | reference |  | Defines the hint view displayed in the drop down menu. |
| `android:completionThreshold` | integer |  | Defines the number of characters that the user must type before completion suggestions are displayed in a drop down menu. |
| `android:content` | reference |  | Identifier for the child that represents the drawer's content. |
| `android:contentDescription` | string |  | Defines text that briefly describes content of the view. This property is used primarily for accessibility. Since some views do not have textual representation this attribute can be used for providing such. |
| `android:contentInsetEnd` | dimension |  | Minimum inset for content views within a bar. Navigation buttons and menu views are excepted. Only valid for some themes and configurations. |
| `android:contentInsetEndWithActions` | dimension |  | Minimum inset for content views within a bar when actions from a menu are present. Only valid for some themes and configurations. |
| `android:contentInsetLeft` | dimension |  | Minimum inset for content views within a bar. Navigation buttons and menu views are excepted. Only valid for some themes and configurations. |
| `android:contentInsetRight` | dimension |  | Minimum inset for content views within a bar. Navigation buttons and menu views are excepted. Only valid for some themes and configurations. |
| `android:contentInsetStart` | dimension |  | Minimum inset for content views within a bar. Navigation buttons and menu views are excepted. Only valid for some themes and configurations. |
| `android:contentInsetStartWithNavigation` | dimension |  | Minimum inset for content views within a bar when a navigation button is present, such as the Up button. Only valid for some themes and configurations. |
| `android:contentSensitivity` | enum | auto / sensitive / notSensitive | Sets whether this view renders sensitive content. @FlaggedApi("android.view.flags.sensitive_content_app_protection_api") |
| `android:contextClickable` | boolean |  | Defines whether this view reacts to context click events. |
| `android:countDown` | boolean |  | Specifies whether this Chronometer counts down or counts up from the base. If not specified this is false and the Chronometer counts up. |
| `android:cropToPadding` | boolean |  | If true, the image will be cropped to fit within its padding. |
| `android:cursorVisible` | boolean |  | Makes the cursor visible (the default) or invisible. |


### D


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:datePickerMode` | enum | spinner / calendar | Defines the look of the widget. Prior to the L release, the only choice was spinner. As of L, with the Material theme selected, the default layout is calendar, but this attribute can be used to force spinner to be used instead. |
| `android:dateTextAppearance` | reference |  | The text appearance for the day numbers in the calendar grid. |
| `android:dayHighlightColor` | color |  | @hide The background color used for the day highlight indicator. |
| `android:dayOfWeekBackground` | color |  | The background color for the header's day of week. [已废弃] No longer displayed. |
| `android:dayOfWeekTextAppearance` | reference |  | The text color for the header's day of week. [已废弃] No longer displayed. |
| `android:daySelectorColor` | color |  | @hide The background color used for the day selection indicator. |
| `android:defaultFocusHighlightEnabled` | boolean |  | Whether this View should use a default focus highlight when it gets focused but doesn't have android.R.attr#state_focused defined in its background. |
| `android:defaultQueryHint` | string |  | Default query hint used when `queryHint` is undefined and the search view's `SearchableInfo` does not provide a hint. @hide |
| `android:descendantFocusability` | enum | beforeDescendants / afterDescendants / blocksDescendants | Defines the relationship between the ViewGroup and its descendants when looking for a View to take focus. |
| `android:dial` | reference |  |  |
| `android:dialTint` | color |  | Tint to apply to the dial graphic. |
| `android:dialTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the dial graphic tint. |
| `android:dialogMode` | boolean |  | @hide Whether this time picker is being displayed within a dialog, in which case it may ignore the requested time picker mode due to space considerations. |
| `android:digits` | string |  | If set, specifies that this TextView has a numeric input method and that these specific characters are the ones that it will accept. If this is set, numeric is implied to be true. The default is false. |
| `android:directionDescriptions` | reference |  | Reference to an array resource that be used to announce the directions with targets around the circle. [已废弃] Removed. |
| `android:disableChildrenWhenDisabled` | boolean |  | Whether this spinner should mark child views as enabled/disabled when the spinner itself is enabled/disabled. |
| `android:disabledAlpha` | float |  | Default disabled alpha for widgets that set enabled/disabled alpha programmatically. |
| `android:divider` | reference\|color |  | Drawable to use as a vertical divider between buttons. |
| `android:dividerHeight` | dimension |  | Height of the divider. Will use the intrinsic height of the divider if this is not specified. |
| `android:dividerPadding` | dimension |  | Size of padding on either end of a divider. |
| `android:dotActivatedColor` | color\|reference |  | Color of the dot when it's activated |
| `android:dotColor` | color\|reference |  | The dot color |
| `android:drawSelectorOnTop` | boolean |  | When set to true, the selector will be drawn over the selected item. Otherwise the selector is drawn behind the selected item. The default value is false. |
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
| `android:dropDownAnchor` | reference |  | View to anchor the auto-complete dropdown to. If not specified, the text view itself is used. |
| `android:dropDownHeight` | dimension | fill_parent / match_parent / wrap_content | Specifies the basic height of the dropdown. Its value may be a dimension (such as "12dip") for a constant height, fill_parent or match_parent to fill the height of the screen, or wrap_content to match the height of the content of the drop down. |
| `android:dropDownHorizontalOffset` | dimension |  | Amount of pixels by which the drop down should be offset horizontally. |
| `android:dropDownSelector` | reference\|color |  | Selector in a drop down list. |
| `android:dropDownVerticalOffset` | dimension |  | Amount of pixels by which the drop down should be offset vertically. |
| `android:dropDownWidth` | dimension | fill_parent / match_parent / wrap_content | Specifies the basic width of the dropdown. Its value may be a dimension (such as "12dip") for a constant width, fill_parent or match_parent to match the width of the screen, or wrap_content to match the width of the anchored view. |
| `android:duplicateParentState` | boolean |  | When this attribute is set to true, the view gets its drawable state (focused, pressed, etc.) from its direct parent rather than from itself. |


### E


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:editable` | boolean |  | If set, specifies that this TextView has an input method. It will be a textual one unless it has otherwise been specified. For TextView, this is false by default. For EditText, it is true by default. [已废弃] Use inputType instead. |
| `android:editorExtras` | reference |  | Reference to an android.R.styleable#InputExtras <input-extras> XML resource containing additional data to supply to an input method, which is private to the implementation of the input method. This simply fills in the android.view.inputmethod.EditorInfo#extras EditorInfo.extras field when the input method is connected. |
| `android:elegantTextHeight` | boolean |  | Elegant text height, especially for less compacted complex script text. |
| `android:elevation` | dimension |  | base z depth of the view. |
| `android:ellipsize` | enum | none / start / middle / end / marquee | Where to ellipsize text. |
| `android:ems` | integer |  | Makes the TextView be exactly this many ems wide. |
| `android:enableControlView` | boolean |  |  |
| `android:enableSubtitle` | boolean |  |  |
| `android:enableTextStylingShortcuts` | boolean |  | Enables styling shortcuts, e.g. Ctrl+B for bold. This is off by default. |
| `android:enabled` | boolean |  | Specifies whether the widget is enabled. The interpretation of the enabled state varies by subclass. For example, a non-enabled EditText prevents the user from editing the contained text, and a non-enabled Button prevents the user from tapping the button. The appearance of enabled and non-enabled widgets may differ, if the drawables referenced from evaluating state_enabled differ. |
| `android:endYear` | integer |  | The last year (inclusive), for example "2010". [已废弃] Use maxDate instead. |
| `android:enlargeVertexEntryArea` | boolean |  | Enlarge vertex entry area for some form factors |
| `android:entries` | reference |  | Reference to an array resource that will populate a list/adapter. |
| `android:errorColor` | color\|reference |  | The error color |
| `android:eventsInterceptionEnabled` | boolean |  | Defines whether the overlay should intercept the motion events when a gesture is recognized. |
| `android:expandActivityOverflowButtonDrawable` | reference |  | The drawable to show in the button for expanding the activities overflow popup. Note: Clients would like to set this drawable as a clue about the action the chosen activity will perform. For example, if share activity is to be chosen the drawable should give a clue that sharing is to be performed. |
| `android:externalRouteEnabledDrawable` | reference |  | This drawable is a state list where the "activated" state indicates active media routing. Non-activated indicates that media is playing to the local device only. @hide |


### F


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:fadeDuration` | integer |  | Duration, in milliseconds, of the fade out effect after the user is done drawing a gesture. |
| `android:fadeEnabled` | boolean |  | Defines whether the gesture will automatically fade out after being recognized. |
| `android:fadeOffset` | integer |  | Time, in milliseconds, to wait before the gesture fades out after the user is done drawing it. |
| `android:fadeScrollbars` | boolean |  | Defines whether to fade out scrollbars when they are not in use. |
| `android:fadingEdge` | flag | none / horizontal / vertical | This attribute is ignored in API level 14 (android.os.Build.VERSION_CODES#ICE_CREAM_SANDWICH) and higher. Using fading edges may introduce noticeable performance degradations and should be used only when required by the application's visual design. To request fading edges with API level 14 and above, use the `android:requiresFadingEdge` attribute instead. |
| `android:fadingEdgeLength` | dimension |  | Defines the length of the fading edges. |
| `android:fallbackLineSpacing` | boolean |  | Whether to respect the ascent and descent of the fallback fonts that are used in displaying the text. When true, fallback fonts that end up getting used can increase the ascent and descent of the lines that they are used on. |
| `android:fastScrollAlwaysVisible` | boolean |  | When set to true, the list will always show the fast scroll interface. This setting implies fastScrollEnabled. |
| `android:fastScrollEnabled` | boolean |  | Enables the fast scroll thumb that can be dragged to quickly scroll through the list. |
| `android:fastScrollStyle` | reference |  | Specifies the style of the fast scroll decorations. |
| `android:fillViewport` | boolean |  | Defines whether the scrollview should stretch its content to fill the viewport. |
| `android:filterTouchesWhenObscured` | boolean |  | Specifies whether to filter touches when the view's window is obscured by another visible window. When set to true, the view will not receive touches whenever a toast, dialog or other window appears above the view's window. Refer to the android.view.View security documentation for more details. |
| `android:firstBaselineToTopHeight` | dimension |  | Distance from the top of the TextView to the first text baseline. If set, this overrides the value set for paddingTop. |
| `android:firstDayOfWeek` | integer |  | The first day of week according to java.util.Calendar. |
| `android:fitsSystemWindows` | boolean |  | Boolean internal attribute to adjust view layout based on system windows such as the status bar. If true, adjusts the padding of this view to leave space for the system windows. Will only take effect if this view is in a non-embedded activity. |
| `android:flipInterval` | integer |  |  |
| `android:focusable` | boolean\|enum | auto | Controls whether a view can take focus. By default, this is "auto" which lets the framework determine whether a user can move focus to a view. By setting this attribute to true the view is allowed to take focus. By setting it to "false" the view will not take focus. This value does not impact the behavior of directly calling android.view.View#requestFocus, which will always request focus regardless of this view. It only impacts where focus navigation will try to move focus. |
| `android:focusableInTouchMode` | boolean |  | Boolean that controls whether a view can take focus while in touch mode. If this is true for a view, that view can gain focus when clicked on, and can keep focus if another view is clicked on that doesn't have this attribute set to true. |
| `android:focusedByDefault` | boolean |  | Whether this view is a default-focus view. Only one view per keyboard navigation cluster can have this attribute set to true. See android.view.View#setFocusedByDefault(boolean). |
| `android:focusedMonthDateColor` | color\|reference |  | @deprecated The color for the dates of the focused month. |
| `android:focusedSearchResultHighlightColor` | color |  | Color of focused search result highlight. This color is typically used when TextView/EditText shows search result in-app text search invoked with Ctrl+F. |
| `android:fontFamily` | string |  | Default font family. |
| `android:fontFeatureSettings` | string |  | Font feature settings. |
| `android:fontVariationSettings` | string |  | Font variation settings. |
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
| `android:freezesText` | boolean |  | If set, the text view will include its current complete text inside of its frozen icicle in addition to meta-data such as the current cursor position. By default this is disabled; it can be useful when the contents of a text view is not stored in a persistent place such as a content provider. For android.widget.EditText it is always enabled, regardless of the value of the attribute. |


### G


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:gestureColor` | color |  | Color used to draw a gesture. |
| `android:gestureStrokeAngleThreshold` | float |  | Minimum curve angle a stroke must contain before it is recognized as a gesture. |
| `android:gestureStrokeLengthThreshold` | float |  | Minimum length of a stroke before it is recognized as a gesture. |
| `android:gestureStrokeSquarenessThreshold` | float |  | Squareness threshold of a stroke before it is recognized as a gesture. |
| `android:gestureStrokeType` | enum | single / multiple | Defines the type of strokes that define a gesture. |
| `android:gestureStrokeWidth` | float |  | Width of the stroke used to draw the gesture. |
| `android:goIcon` | reference |  | Go button icon. |
| `android:gravity` | flag | top / bottom / left / right / center_vertical / fill_vertical / center_horizontal / fill_horizontal / center / fill / clip_vertical / clip_horizontal / start / end | Specifies how an object should position its content, on both the X and Y axes, within its own bounds. |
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
| `android:headerAmPmTextAppearance` | reference |  | The text appearance for the AM/PM header. @deprecated Use headerTextColor instead. |
| `android:headerBackground` | color\|reference |  | Default background for the menu header. |
| `android:headerDayOfMonthTextAppearance` | reference |  | The text appearance for the day of month (ex. 28) in the selected date header. [已废弃] Use headerTextColor instead. |
| `android:headerDividersEnabled` | boolean |  | When set to false, the ListView will not draw the divider after each header view. The default value is true. |
| `android:headerMonthTextAppearance` | reference |  | The text appearance for the month (ex. May) in the selected date header. [已废弃] Use headerTextColor instead. |
| `android:headerTextColor` | color |  | The text color for the selected date header text, ex. "2014" or "Tue, Mar 18". This should be a color state list where the activated state will be used when the year picker or day picker is active. |
| `android:headerTimeTextAppearance` | reference |  | The text appearance for the time header. @deprecated Use headerTextColor instead. |
| `android:headerYearTextAppearance` | reference |  | The text appearance for the year (ex. 2014) in the selected date header. [已废弃] Use headerTextColor instead. |
| `android:height` | dimension |  | Makes the TextView be exactly this tall. You could get the same effect by specifying this number in the layout parameters. |
| `android:hideWheelUntilFocused` | boolean |  | @hide If true then the selector wheel is hidden until the picker has focus. |
| `android:hint` | string |  | Hint text to display when the text is empty. |
| `android:horizontalDivider` | reference |  | Default horizontal divider between rows of menu items. |
| `android:horizontalSpacing` | dimension |  | Defines the default horizontal spacing between columns. |
| `android:hyphenationFrequency` | enum | none / normal / full / normalFast / fullFast | Frequency of automatic hyphenation. |


### I


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:iconifiedByDefault` | boolean |  | The default state of the SearchView. If true, it will be iconified when not in use and expanded when clicked. |
| `android:id` | reference |  | Supply an identifier name for this view, to later retrieve it with android.view.View#findViewById View.findViewById() or android.app.Activity#findViewById Activity.findViewById(). This must be a resource reference; typically you set this using the `@+` syntax to create a new ID resources. For example: `android:id="@+id/my_id"` which allows you to later retrieve the view with `findViewById(R.id.my_id)`. |
| `android:ignoreGravity` | reference |  | Indicates what view should not be affected by gravity. |
| `android:ignoreOffsetTopLimit` | reference |  | By default `ResolverDrawerLayout`’s children views with `layout_ignoreOffset` property set to true have a fixed position in the layout that won’t be affected by the drawer’s movements. This property alternates that behavior. It specifies a child view’s id that will push all ignoreOffset siblings below it when the drawer is moved i.e. setting the top limit the ignoreOffset elements. |
| `android:imeActionId` | integer |  | Supply a value for android.view.inputmethod.EditorInfo#actionId EditorInfo.actionId used when an input method is connected to the text view. |
| `android:imeActionLabel` | string |  | Supply a value for android.view.inputmethod.EditorInfo#actionLabel EditorInfo.actionLabel used when an input method is connected to the text view. |
| `android:imeOptions` | flag | normal / actionUnspecified / actionNone / actionGo / actionSearch / actionSend / actionNext / actionDone / actionPrevious / flagNoPersonalizedLearning / flagNoFullscreen / flagNavigatePrevious / flagNavigateNext / flagNoExtractUi / flagNoAccessoryAction / flagNoEnterAction / flagForceAscii | Additional features you can enable in an IME associated with an editor to improve the integration with your application. The constants here correspond to those defined by android.view.inputmethod.EditorInfo#imeOptions. |
| `android:importantForAccessibility` | integer | auto / yes / no / noHideDescendants | Describes whether or not this view is important for accessibility. If it is important, the view fires accessibility events and is reported to accessibility services that query the screen. Note: While not recommended, an accessibility service may decide to ignore this attribute and operate on all views in the view tree. |
| `android:importantForAutofill` | flag | auto / yes / no / yesExcludeDescendants / noExcludeDescendants | Hints the Android System whether the view node associated with this View should be included in a view structure used for autofill purposes. |
| `android:importantForContentCapture` | flag | auto / yes / no / yesExcludeDescendants / noExcludeDescendants | Hints the Android System whether the view node associated with this View should be use for content capture purposes. |
| `android:inAnimation` | reference |  | Identifier for the animation to use when a view is shown. |
| `android:includeFontPadding` | boolean |  | Leave enough room for ascenders and descenders instead of using the font ascent and descent strictly. (Normally true). |
| `android:indeterminate` | boolean |  | Allows to enable the indeterminate mode. In this mode the progress bar plays an infinite looping animation. |
| `android:indeterminateBehavior` | enum | repeat / cycle | Defines how the indeterminate mode should behave when the progress reaches max. Only affects the indeterminate animation if the indeterminate Drawable does not implement android.graphics.drawable.Animatable. |
| `android:indeterminateDrawable` | reference |  | Drawable used for the indeterminate mode. One that implements Animatable offers more control over the animation. |
| `android:indeterminateDuration` | integer |  | Duration of the indeterminate animation. Only affects the indeterminate animation if the indeterminate Drawable does not implement android.graphics.drawable.Animatable. |
| `android:indeterminateOnly` | boolean |  | Restricts to ONLY indeterminate mode (state-keeping progress mode will not work). |
| `android:indeterminateTint` | color |  | Tint to apply to the indeterminate progress indicator. |
| `android:indeterminateTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the indeterminate progress indicator tint. |
| `android:indicatorEnd` | dimension |  | The end bound for an item's indicator. To specify a right bound specific to children, use childIndicatorEnd. |
| `android:indicatorLeft` | dimension |  | The left bound for an item's indicator. To specify a left bound specific to children, use childIndicatorLeft. |
| `android:indicatorRight` | dimension |  | The right bound for an item's indicator. To specify a right bound specific to children, use childIndicatorRight. |
| `android:indicatorStart` | dimension |  | The start bound for an item's indicator. To specify a start bound specific to children, use childIndicatorStart. |
| `android:inflatedId` | reference |  | Overrides the id of the inflated View with this value. |
| `android:initialActivityCount` | string |  | The maximal number of items initially shown in the activity list. |
| `android:inputMethod` | string |  | If set, specifies that this TextView should use the specified input method (specified by fully-qualified class name). [已废弃] Use inputType instead. |
| `android:inputType` | flag | none text textCapCharacters textCapWords textCapSentences textAutoCorrect textAutoComplete textMultiLine textImeMultiLine textNoSuggestions textEnableTextConversionSuggestions textUri textEmailAddress textEmailSubject textShortMessage textLongMessage textPersonName textPostalAddress textPassword textVisiblePassword textWebEditText textFilter textPhonetic textWebEmailAddress …(共33) | The type of data being placed in a text field, used to help an input method decide how to let the user enter text. The constants here correspond to those defined by android.text.InputType. Generally you can select a single value, though some can be combined together as indicated. Setting this attribute to anything besides none also implies that the text is editable. |
| `android:internalLayout` | reference |  | @hide The layout of the date picker. |
| `android:internalMaxHeight` | dimension |  | @hide The max height of the NumberPicker. |
| `android:internalMaxWidth` | dimension |  | @hide The max width of the NumberPicker. |
| `android:internalMinHeight` | dimension |  | @hide The min height of the NumberPicker. |
| `android:internalMinWidth` | dimension |  | @hide The min width of the NumberPicker. |
| `android:interpolator` | reference |  | Sets the acceleration curve for the indeterminate animation. Defaults to a linear interpolation. Only affects the indeterminate animation if the indeterminate Drawable does not implement android.graphics.drawable.Animatable. |
| `android:isCredential` | boolean |  | Boolean that hints the Android System that the view is credential and associated with CredentialManager |
| `android:isIndicator` | boolean |  | Whether this rating bar is an indicator (and non-changeable by the user). |
| `android:isScrollContainer` | boolean |  | Set this if the view will serve as a scrolling container, meaning that it can be resized to shrink its overall window so that there will be space for an input method. If not set, the default value will be true if "scrollbars" has the vertical scrollbar set, else it will be false. |
| `android:itemBackground` | color\|reference |  | Default background for each menu item. |
| `android:itemIconDisabledAlpha` | float |  | Default disabled icon alpha for each menu item that shows an icon. |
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
| `android:keyBackground` | reference |  | Image for the key. This image needs to be a StateListDrawable, with the following possible states: normal, pressed, checkable, checkable+pressed, checkable+checked, checkable+checked+pressed. [已废弃] Copy this definition into your own application project. |
| `android:keyPreviewHeight` | dimension |  | Height of the key press feedback popup. [已废弃] Copy this definition into your own application project. |
| `android:keyPreviewLayout` | reference |  | Layout resource for key press feedback. [已废弃] Copy this definition into your own application project. |
| `android:keyPreviewOffset` | dimension |  | Vertical offset of the key press feedback from the key. [已废弃] Copy this definition into your own application project. |
| `android:keyTextColor` | color |  | Color to use for the label in a key. [已废弃] Copy this definition into your own application project. |
| `android:keyTextSize` | dimension |  | Size of the text for character keys. [已废弃] Copy this definition into your own application project. |
| `android:keyboardNavigationCluster` | boolean |  | Whether this view is a root of a keyboard navigation cluster. See android.view.View#setKeyboardNavigationCluster(boolean). |
| `android:keyboardViewStyle` | reference |  | Default KeyboardView style. [已废弃] Copy this definition into your own application project. |


### L


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:labelFor` | reference |  | Specifies the id of a view for which this view serves as a label for accessibility purposes. For example, a TextView before an EditText in the UI usually specifies what information is contained in the EditText. Hence, the TextView is a label for the EditText. |
| `android:labelTextSize` | dimension |  | Size of the text for custom keys with some text and no icon. [已废弃] Copy this definition into your own application project. |
| `android:lastBaselineToBottomHeight` | dimension |  | Distance from the bottom of the TextView to the last text baseline. If set, this overrides the value set for paddingBottom. |
| `android:layerType` | enum | none / software / hardware | Specifies the type of layer backing this view. The default value is none. Refer to android.view.View#setLayerType(int, android.graphics.Paint) for more information. |
| `android:layout` | reference |  | Supply an identifier for the layout resource to inflate when the ViewStub becomes visible or when forced to do so. The layout resource must be a valid reference to a layout. |
| `android:layoutAnimation` | reference |  | Defines the layout animation to use the first time the ViewGroup is laid out. Layout animations can also be started manually after the first layout. |
| `android:layoutDirection` | enum | ltr / rtl / inherit / locale | Defines the direction of layout drawing. This typically is associated with writing direction of the language script used. The possible values are "ltr" for Left-to-Right, "rtl" for Right-to-Left, "locale", and "inherit" from parent view. If there is nothing to inherit, "locale" is used. "locale" falls back to "en-US". "ltr" is the direction used in "en-US". The default for this attribute is "inherit". |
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
| `android:legacyLayout` | reference |  | @hide The layout of the legacy DatePicker. |
| `android:letterSpacing` | float |  | Text letter-spacing. |
| `android:lineBreakStyle` | enum | none / loose / normal / strict | Specifies the strictness of line-breaking rules applied within an element. |
| `android:lineBreakWordStyle` | enum | none / phrase | Specifies the phrase-based breaking opportunities. |
| `android:lineHeight` | dimension |  | Explicit height between lines of text. If set, this will override the values set for lineSpacingExtra and lineSpacingMultiplier. |
| `android:lineSpacingExtra` | dimension |  | Extra spacing between lines of text. The value will not be applied for the last line of text. |
| `android:lineSpacingMultiplier` | float |  | Extra spacing between lines of text, as a multiplier. The value will not be applied for the last line of text. |
| `android:lines` | integer |  | Makes the TextView be exactly this many lines tall. |
| `android:linksClickable` | boolean |  | If set to false, keeps the movement method from being set to the link movement method even if autoLink causes links to be found. |
| `android:listSelector` | color\|reference |  | Drawable used to indicate the currently selected item in the list. |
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
| `android:magnifierVerticalOffset` | dimension |  |  |
| `android:magnifierWidth` | dimension |  |  |
| `android:magnifierZoom` | float |  |  |
| `android:majorWeightMax` | float |  |  |
| `android:majorWeightMin` | float |  |  |
| `android:marqueeRepeatLimit` | integer | marquee_forever | The number of times to repeat the marquee animation. Only applied if the TextView has marquee enabled. |
| `android:max` | integer |  | Defines the maximum value. |
| `android:maxButtonHeight` | dimension |  |  |
| `android:maxCollapsedHeight` | dimension |  |  |
| `android:maxCollapsedHeightSmall` | dimension |  |  |
| `android:maxDate` | string |  | The maximal date shown by this calendar view in mm/dd/yyyy format. |
| `android:maxDrawableHeight` | dimension |  | Maximum width of height drawable. Drawables exceeding this size will be downsampled. |
| `android:maxDrawableWidth` | dimension |  | Maximum width of displayed drawable. Drawables exceeding this size will be downsampled. |
| `android:maxEms` | integer |  | Makes the TextView be at most this many ems wide. |
| `android:maxHeight` | dimension |  | An optional argument to supply a maximum height for this view. |
| `android:maxItems` | integer |  | Defines the maximum number of items to show. |
| `android:maxItemsPerRow` | integer |  | Defines the maximum number of items per row. |
| `android:maxLength` | integer |  | Set an input filter to constrain the text length to the specified number. |
| `android:maxLines` | integer |  | Makes the TextView be at most this many lines tall. When used on an editable text, the `inputType` attribute's value must be combined with the `textMultiLine` flag for the maxLines attribute to apply. |
| `android:maxRows` | integer |  | Defines the maximum number of rows displayed. |
| `android:maxWidth` | dimension |  | An optional argument to supply a maximum width for this view. See {see android.widget.ImageView#setMaxWidth} for details. |
| `android:measureAllChildren` | boolean |  | Determines whether to measure all children or just those in the VISIBLE or INVISIBLE state when measuring. Defaults to false. |
| `android:measureWithLargestChild` | boolean |  | When set to true, all children with a weight will be considered having the minimum size of the largest child. If false, all children are measured normally. |
| `android:mediaRouteTypes` | integer | liveAudio / user | The types of media routes the button and its resulting chooser will filter by. |
| `android:min` | integer |  | Defines the minimum value. |
| `android:minDate` | string |  | The minimal date shown by this calendar view in mm/dd/yyyy format. |
| `android:minEms` | integer |  | Makes the TextView be at least this many ems wide. |
| `android:minHeight` | dimension |  | Defines the minimum height of the view. It is not guaranteed the view will be able to achieve this minimum height (for example, if its parent layout constrains it with less available height). |
| `android:minLines` | integer |  | Makes the TextView be at least this many lines tall. When used on an editable text, the `inputType` attribute's value must be combined with the `textMultiLine` flag for the minLines attribute to apply. |
| `android:minWidth` | dimension |  | Defines the minimum width of the view. It is not guaranteed the view will be able to achieve this minimum width (for example, if its parent layout constrains it with less available width). |
| `android:minorWeightMax` | float |  |  |
| `android:minorWeightMin` | float |  |  |
| `android:mirrorForRtl` | boolean |  | Defines if the associated drawables need to be mirrored when in RTL mode. Default is false. |
| `android:mode` | enum | oneLine / collapsing / twoLine |  |
| `android:monthTextAppearance` | reference |  | The text appearance for the month and year in the calendar header. |
| `android:moreIcon` | reference |  | 'More' icon. |


### N


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:navigationButtonStyle` | reference |  |  |
| `android:navigationContentDescription` | string |  | Text to set as the content description for the navigation button located at the start of the toolbar. |
| `android:navigationIcon` | reference |  | Icon drawable to use for the navigation button located at the start of the toolbar. |
| `android:nestedScrollingEnabled` | boolean |  | Specifies that this view should permit nested scrolling within a compatible ancestor view. |
| `android:nextClusterForward` | reference |  | Defines the next keyboard navigation cluster. If the reference refers to a view that does not exist or is part of a hierarchy that is invisible, a java.lang.RuntimeException will result when the reference is accessed. |
| `android:nextFocusDown` | reference |  | Defines the next view to give focus to when the next focus is android.view.View#FOCUS_DOWN If the reference refers to a view that does not exist or is part of a hierarchy that is invisible, a java.lang.RuntimeException will result when the reference is accessed. |
| `android:nextFocusForward` | reference |  | Defines the next view to give focus to when the next focus is android.view.View#FOCUS_FORWARD If the reference refers to a view that does not exist or is part of a hierarchy that is invisible, a java.lang.RuntimeException will result when the reference is accessed. |
| `android:nextFocusLeft` | reference |  | Defines the next view to give focus to when the next focus is android.view.View#FOCUS_LEFT. If the reference refers to a view that does not exist or is part of a hierarchy that is invisible, a java.lang.RuntimeException will result when the reference is accessed. |
| `android:nextFocusRight` | reference |  | Defines the next view to give focus to when the next focus is android.view.View#FOCUS_RIGHT If the reference refers to a view that does not exist or is part of a hierarchy that is invisible, a java.lang.RuntimeException will result when the reference is accessed. |
| `android:nextFocusUp` | reference |  | Defines the next view to give focus to when the next focus is android.view.View#FOCUS_UP If the reference refers to a view that does not exist or is part of a hierarchy that is invisible, a java.lang.RuntimeException will result when the reference is accessed. |
| `android:numColumns` | integer | auto_fit | Defines how many columns to show. |
| `android:numStars` | integer |  | The number of stars (or rating items) to show. |
| `android:numbersBackgroundColor` | color |  | The background color for the hours/minutes numbers. |
| `android:numbersInnerTextColor` | color |  | The color for the inner hours numbers used in 24-hour mode. This should be a color state list where the activated state will be used when the number is active. |
| `android:numbersSelectorColor` | color |  | The color for the hours/minutes selector. |
| `android:numbersTextColor` | color |  | The color for the hours/minutes numbers. This should be a color state list where the activated state will be used when the number is active. |
| `android:numeric` | flag | integer / signed / decimal | If set, specifies that this TextView has a numeric input method. The default is false. [已废弃] Use inputType instead. |


### O


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:onClick` | string |  | Name of the method in this View's context to invoke when the view is clicked. This name must correspond to a public method that takes exactly one parameter of type View. For instance, if you specify `android:onClick="sayHello"`, you must declare a `public void sayHello(View v)` method of your context (typically, your Activity). [已废弃] View actually traverses the Context hierarchy looking for the relevant method, which is fragile (an intermediate ContextWrapper adding a same-named method would change behavior) and restricts bytecode optimizers such as R8. Instead, use View.setOnClickListener. |
| `android:orientation` | enum | horizontal / vertical | Standard orientation constant. |
| `android:outAnimation` | reference |  | Identifier for the animation to use when a view is hidden. |
| `android:outlineAmbientShadowColor` | color |  | Sets the color of the ambient shadow that is drawn when the view has a positive Z or elevation value. By default the shadow color is black. Generally, this color will be opaque so the intensity of the shadow is consistent between different views with different colors. The opacity of the final ambient shadow is a function of the shadow caster height, the alpha channel of the outlineAmbientShadowColor (typically opaque), and the android.R.attr#ambientShadowAlpha theme attribute. |
| `android:outlineProvider` | enum | background / none / bounds / paddedBounds | ViewOutlineProvider used to determine the View's Outline. |
| `android:outlineSpotShadowColor` | color |  | Sets the color of the spot shadow that is drawn when the view has a positive Z or elevation value. By default the shadow color is black. Generally, this color will be opaque so the intensity of the shadow is consistent between different views with different colors. The opacity of the final spot shadow is a function of the shadow caster height, the alpha channel of the outlineSpotShadowColor (typically opaque), and the android.R.attr#spotShadowAlpha theme attribute. |
| `android:overScrollFooter` | reference\|color |  | Drawable to draw below list content. |
| `android:overScrollHeader` | reference\|color |  | Drawable to draw above list content. |
| `android:overScrollMode` | enum | always / ifContentScrolls / never | Defines over-scrolling behavior. This property is used only if the View is scrollable. Over-scrolling is the ability for the user to receive feedback when attempting to scroll beyond meaningful content. |
| `android:overlapAnchor` | boolean |  | Whether the popup window should overlap its anchor view. |


### P


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:padding` | dimension |  | Sets the padding, in pixels, of all four edges. Padding is defined as space between the edges of the view and the view's content. This value will take precedence over any of the edge-specific values (paddingLeft, paddingTop, paddingRight, paddingBottom, paddingHorizontal and paddingVertical), but will not override paddingStart or paddingEnd, if set. A view's size will include its padding. If a android.R.attr#background is provided, the padding will initially be set to that (0 if the drawable does not have padding). Explicitly setting a padding value will override the corresponding padding found in the background. |
| `android:paddingBottom` | dimension |  | Sets the padding, in pixels, of the bottom edge; see android.R.attr#padding. |
| `android:paddingBottomNoButtons` | dimension |  | Bottom padding to use when no buttons are present. |
| `android:paddingEnd` | dimension |  | Sets the padding, in pixels, of the end edge; see android.R.attr#padding. |
| `android:paddingHorizontal` | dimension |  | Sets the padding, in pixels, of the left and right edges; see android.R.attr#padding. This value will take precedence over paddingLeft and paddingRight, but not paddingStart or paddingEnd (if set). |
| `android:paddingLeft` | dimension |  | Sets the padding, in pixels, of the left edge; see android.R.attr#padding. |
| `android:paddingRight` | dimension |  | Sets the padding, in pixels, of the right edge; see android.R.attr#padding. |
| `android:paddingStart` | dimension |  | Sets the padding, in pixels, of the start edge; see android.R.attr#padding. |
| `android:paddingTop` | dimension |  | Sets the padding, in pixels, of the top edge; see android.R.attr#padding. |
| `android:paddingTopNoTitle` | dimension |  | Top padding to use when no title is present. |
| `android:paddingVertical` | dimension |  | Sets the padding, in pixels, of the top and bottom edges; see android.R.attr#padding. This value will take precedence over paddingTop and paddingBottom, if set. |
| `android:pageSpacing` | dimension |  | The space between adjacent pages of the PagedView. |
| `android:password` | boolean |  | Whether the characters of the field are displayed as password dots instead of themselves. [已废弃] Use inputType instead. |
| `android:pathColor` | color\|reference |  | Color to use when drawing LockPatternView paths. |
| `android:persistentDrawingCache` | flag | none / animation / scrolling / all | Defines the persistence of the drawing cache. The drawing cache might be enabled by a ViewGroup for all its children in specific situations (for instance during a scrolling.) This property lets you persist the cache in memory after its initial usage. Persisting the cache consumes more memory but may prevent frequent garbage collection if the cache is created over and over again. By default the persistence is set to scrolling. Deprecated: The view drawing cache was largely made obsolete with the introduction of hardware-accelerated rendering in API 11. |
| `android:phoneNumber` | boolean |  | If set, specifies that this TextView has a phone number input method. The default is false. [已废弃] Use inputType instead. |
| `android:pointerIcon` | enum | none / arrow / context_menu / hand / help / wait / cell / crosshair / text / vertical_text / alias / copy / no_drop / all_scroll / horizontal_double_arrow / vertical_double_arrow / top_right_diagonal_double_arrow / top_left_diagonal_double_arrow / zoom_in / zoom_out / grab / grabbing / handwriting |  |
| `android:popupAnimationStyle` | reference |  | The animation style to use for the popup window. |
| `android:popupBackground` | reference\|color |  | The background to use for the popup window. |
| `android:popupElevation` | dimension |  | Window elevation to use for the popup window. |
| `android:popupEnterTransition` | reference |  | Transition used to move views into the popup window. |
| `android:popupExitTransition` | reference |  | Transition used to move views out of the popup window. |
| `android:popupLayout` | reference |  | Layout resource for popup keyboards. [已废弃] Copy this definition into your own application project. |
| `android:popupPromptView` | reference |  | Reference to a layout to use for displaying a prompt in the dropdown for spinnerMode="dropdown". This layout must contain a TextView with the id `@android:id/text1` to be populated with the prompt text. |
| `android:popupTheme` | reference |  | Theme to use for the completion popup window. |
| `android:preferKeepClear` | boolean |  | Sets a preference to keep the bounds of this view clear from floating windows above this view's window. This informs the system that the view is considered a vital area for the user and that ideally it should not be covered. Setting this is only appropriate for UI where the user would likely take action to uncover it. The system will try to respect this, but when not possible will ignore it. This is equivalent to android.view.View#setPreferKeepClear. |
| `android:preserveIconSpacing` | boolean |  | Whether space should be reserved in layout when an icon is missing. |
| `android:privateImeOptions` | string |  | An addition content type description to supply to the input method attached to the text view, which is private to the implementation of the input method. This simply fills in the android.view.inputmethod.EditorInfo#privateImeOptions EditorInfo.privateImeOptions field when the input method is connected. |
| `android:progress` | integer |  | Defines the default progress value, between 0 and max. |
| `android:progressBackgroundTint` | color |  | Tint to apply to the progress indicator background. |
| `android:progressBackgroundTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the progress indicator background tint. |
| `android:progressDrawable` | reference |  | Drawable used for the progress mode. |
| `android:progressTint` | color |  | Tint to apply to the progress indicator. |
| `android:progressTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the progress indicator tint. |
| `android:prompt` | reference |  | The prompt to display when the spinner's dialog is shown. |


### Q


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:queryBackground` | reference |  | Background for the section containing the search query. |
| `android:queryHint` | string |  | An optional query hint string to be displayed in the empty query field. |
| `android:quickContactWindowSize` | enum | modeSmall / modeMedium / modeLarge |  |


### R


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:rating` | float |  | The rating to set by default. |
| `android:regularColor` | color\|reference |  | The regular pattern color |
| `android:relativeTimeDisambiguationText` | flag | past / future | For relative times, controls what kinds of times get disambiguation text. The default value is "future". Does nothing if showRelative=false. |
| `android:relativeTimeUnitDisplayLength` | enum | shortest / medium | For relative times, sets the length of the time unit displayed (minutes, hours, etc.). Does nothing if showRelative=false. |
| `android:requiresFadingEdge` | flag | none / horizontal / vertical | Defines which edges should be faded on scrolling. |
| `android:resOutColor` | color |  | Color of the res-out outline. |
| `android:reverseLayout` | boolean |  |  |
| `android:rotation` | float |  | rotation of the view, in degrees. |
| `android:rotationX` | float |  | rotation of the view around the x axis, in degrees. |
| `android:rotationY` | float |  | rotation of the view around the y axis, in degrees. |
| `android:rowCount` | integer |  | The maximum number of rows to create when automatically positioning children. |
| `android:rowHeight` | dimension |  | Defines the height of each row. |
| `android:rowOrderPreserved` | boolean |  | When set to true, forces row boundaries to appear in the same order as row indices. The default is true. See android.widget.GridLayout#setRowOrderPreserved(boolean). |


### S


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:saveEnabled` | boolean |  | If false, no state will be saved for this view when it is being frozen. The default is true, allowing the view to be saved (however it also must have an ID assigned to it for its state to be saved). Setting this to false only disables the state for this view, not for its children which may still be saved. |
| `android:scaleType` | enum | matrix / fitXY / fitStart / fitCenter / fitEnd / center / centerCrop / centerInside | Controls how the image should be resized or moved to match the size of this ImageView. See android.widget.ImageView.ScaleType |
| `android:scaleX` | float |  | scale of the view in the x direction. |
| `android:scaleY` | float |  | scale of the view in the y direction. |
| `android:screenReaderFocusable` | boolean |  | Whether this view should be treated as a focusable unit by screen reader accessibility tools. See android.view.View#setScreenReaderFocusable(boolean). The default value, `false`, leaves the screen reader to consider other signals, such as focusability or the presence of text, to decide what it focus. |
| `android:scrollCaptureHint` | flag | auto / include / exclude / excludeDescendants | Hints the Android System whether the this View should be considered a scroll capture target. |
| `android:scrollHorizontally` | boolean |  | Whether the text is allowed to be wider than the view (and therefore can be scrolled horizontally). |
| `android:scrollIndicatorPaddingLeft` | dimension |  | The padding for the scroll indicator area. |
| `android:scrollIndicatorPaddingRight` | dimension |  |  |
| `android:scrollIndicators` | flag | none / top / bottom / left / right / start / end | Defines which scroll indicators should be displayed when the view can be scrolled. Multiple values may be combined using logical OR, for example "top\|bottom". |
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
| `android:searchHintIcon` | reference |  | Search icon displayed as a text field hint. |
| `android:searchIcon` | reference |  | Search icon. |
| `android:searchResultHighlightColor` | color |  | Color of search results highlight. This color is typically used when TextView/EditText shows search result in-app text search invoked with Ctrl+F. |
| `android:secondaryProgress` | integer |  | Defines the secondary progress value, between 0 and max. This progress is drawn between the primary progress and the background. It can be ideal for media scenarios such as showing the buffering progress while the default progress shows the play progress. |
| `android:secondaryProgressTint` | color |  | Tint to apply to the secondary progress indicator. |
| `android:secondaryProgressTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the secondary progress indicator tint. |
| `android:selectAllOnFocus` | boolean |  | If the text is selectable, select it all when the view takes focus. |
| `android:selectedDateVerticalBar` | reference |  | @deprecated Drawable for the vertical bar shown at the beginning and at the end of the selected date. |
| `android:selectedWeekBackgroundColor` | color\|reference |  | @deprecated The background color for the selected week. |
| `android:selectionDivider` | reference |  | @hide The divider for making the selection area. |
| `android:selectionDividerHeight` | dimension |  | The height of the selection divider. |
| `android:selectionDividersDistance` | dimension |  | @hide The distance between the two selection dividers. |
| `android:shadowColor` | color |  | Place a blurred shadow of text underneath the text, drawn with the specified color. The text shadow produced does not interact with properties on View that are responsible for real time shadows, android.R.styleable#View_elevation elevation and android.R.styleable#View_translationZ translationZ. |
| `android:shadowDx` | float |  | Horizontal offset of the text shadow. |
| `android:shadowDy` | float |  | Vertical offset of the text shadow. |
| `android:shadowRadius` | float |  | Blur radius of the text shadow. |
| `android:shiftDrawingOffsetForStartOverhang` | boolean |  | Whether to shift the drawing offset for prevent clipping start drawing offset. This value is ignored when the useBoundsForWidth attribute is false. If this value is false, the TextView draws text from the zero X coordinate. This is useful for aligning multiple TextViews vertically. If this value is true, the TextView shift the drawing offset not to clip the stroke in the region where the X coordinate is negative. @FlaggedApi("com.android.text.flags.use_bounds_for_width") |
| `android:showAtTop` | boolean |  | Whether the Drawer should be positioned at the top rather than at the bottom. |
| `android:showDividers` | flag | none / beginning / middle / end | Setting for which dividers to show. |
| `android:showRelative` | boolean |  |  |
| `android:showText` | boolean |  | Whether to draw on/off text. |
| `android:showWeekNumber` | boolean |  | @deprecated Whether do show week numbers. |
| `android:shownWeekCount` | integer |  | @deprecated The number of weeks to be shown. |
| `android:shrinkColumns` | string |  | The zero-based index of the columns to shrink. The column indices must be separated by a comma: 1, 2, 5. Illegal and duplicate indices are ignored. You can shrink all columns by using the value "*" instead. Note that a column can be marked stretchable and shrinkable at the same time. |
| `android:singleLine` | boolean |  | Constrains the text to a single horizontally scrolling line instead of letting it wrap onto multiple lines, and advances focus instead of inserting a newline when you press the enter key. The default value is false (multi-line wrapped text mode) for non-editable text, but if you specify any value for inputType, the default is true (single-line input field mode). [已废弃] This attribute is deprecated. Use `maxLines` instead to change the layout of a static text, and use the `textMultiLine` flag in the inputType attribute instead for editable text views (if both singleLine and inputType are supplied, the inputType flags will override the value of singleLine). |
| `android:smoothScrollbar` | boolean |  | When set to true, the list will use a more refined calculation method based on the pixels height of the items visible on screen. This property is set to true by default but should be set to false if your adapter will display items of varying heights. When this property is set to true and your adapter displays items of varying heights, the scrollbar thumb will change size as the user scrolls through the list. When set to false, the list will use only the number of items in the adapter and the number of items visible on screen to determine the scrollbar's properties. |
| `android:solidColor` | color\|reference |  | @hide Color for the solid color background if such for optimized rendering. |
| `android:soundEffectsEnabled` | boolean |  | Boolean that controls whether a view should have sound effects enabled for events such as clicking and touching. |
| `android:spacing` | dimension |  |  |
| `android:spanCount` | integer |  |  |
| `android:spinnerMode` | enum | dialog / dropdown | Display mode for spinner options. |
| `android:spinnersShown` | boolean |  | Whether the spinners are shown. Only valid for "spinner" mode. |
| `android:splitMotionEvents` | boolean |  | Sets whether this ViewGroup should split MotionEvents to separate child views during touch event dispatch. If false (default prior to HONEYCOMB), touch events will be dispatched to the child view where the first pointer went down until the last pointer goes up. If true (default for HONEYCOMB and later), touch events may be dispatched to multiple children. MotionEvents for each pointer will be dispatched to the child view where the initial ACTION_DOWN event happened. See android.view.ViewGroup#setMotionEventSplittingEnabled(boolean) for more information. |
| `android:splitTrack` | boolean |  | Whether to split the track and leave a gap for the thumb drawable. |
| `android:src` | reference\|color |  | Sets a drawable as the content of this ImageView. |
| `android:stackFromBottom` | boolean |  | Used by ListView and GridView to stack their content from the bottom. |
| `android:stackFromEnd` | boolean |  |  |
| `android:startYear` | integer |  | The first year (inclusive), for example "1940". [已废弃] Use minDate instead. |
| `android:stateListAnimator` | reference |  | Sets the state-based animator for the View. |
| `android:stepSize` | float |  | The step size of the rating. |
| `android:stretchColumns` | string |  | The zero-based index of the columns to stretch. The column indices must be separated by a comma: 1, 2, 5. Illegal and duplicate indices are ignored. You can stretch all columns by using the value "*" instead. Note that a column can be marked stretchable and shrinkable at the same time. |
| `android:stretchMode` | enum | none / spacingWidth / columnWidth / spacingWidthUniform | Defines how columns should stretch to fill the available empty space, if any. |
| `android:subMenuArrow` | reference |  | Drawable for the arrow icon indicating a particular item is a submenu. |
| `android:submitBackground` | reference |  | Background for the section containing the action (for example, voice search). |
| `android:subtitle` | string |  | Specifies subtitle text used for navigationMode="normal". |
| `android:subtitleTextAppearance` | reference |  |  |
| `android:subtitleTextColor` | color |  | A color to apply to the subtitle string. |
| `android:successColor` | color\|reference |  | The success color |
| `android:suggestionRowLayout` | reference |  | Layout for query suggestion rows. |
| `android:supplementalDescription` | string |  | Provides brief supplemental information for the view, such as the purpose of the view when that purpose is not conveyed within its textual representation. This property is used primarily for accessibility. @FlaggedApi("android.view.accessibility.supplemental_description") |
| `android:switchMinWidth` | dimension |  | Minimum width for the switch component. |
| `android:switchPadding` | dimension |  | Minimum space between the switch and caption text. |
| `android:switchTextAppearance` | reference |  | TextAppearance style for text displayed on the switch thumb. |


### T


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:tabLayout` | reference |  | Layout used to organize each tab's content. |
| `android:tabStripEnabled` | boolean |  | Determines whether the strip under the tab indicators is drawn or not. |
| `android:tabStripLeft` | reference |  | Drawable used to draw the left part of the strip underneath the tabs. |
| `android:tabStripRight` | reference |  | Drawable used to draw the right part of the strip underneath the tabs. |
| `android:tag` | string |  | Supply a tag for this view containing a String, to be retrieved later with android.view.View#getTag View.getTag() or searched for with android.view.View#findViewWithTag View.findViewWithTag(). It is generally preferable to use IDs (through the android:id attribute) instead of tags because they are faster and allow for compile-time type checking. |
| `android:targetDescriptions` | reference |  | Reference to an array resource that be used as description for the targets around the circle. [已废弃] Removed. |
| `android:text` | string |  | Text to display. |
| `android:textAlignment` | integer | inherit / gravity / textStart / textEnd / center / viewStart / viewEnd | Defines the alignment of the text. |
| `android:textAllCaps` | boolean |  | Present the text in ALL CAPS. This may use a small-caps form when available. |
| `android:textAppearance` | reference |  | Default appearance of text: color, typeface, size, and style. |
| `android:textColor` | reference\|color |  | Color of text (usually same as colorForeground). |
| `android:textColorHighlight` | reference\|color |  | Color of highlighted text. |
| `android:textColorHint` | reference\|color |  | Color of hint text (displayed when the field is empty). |
| `android:textColorLink` | reference\|color |  | Color of link text (URLs). |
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
| `android:textSize` | dimension |  | Size of text. Recommended dimension type for text is "sp" for scaled-pixels (example: 15sp). Supported values include the following: **px** Pixels **sp** Scaled pixels (scaled to relative pixel size on screen). See android.util.DisplayMetrics for more information. **pt** Points **dip** Device independent pixels. See android.util.DisplayMetrics for more information. |
| `android:textStyle` | flag | normal / bold / italic | Default text typeface style. |
| `android:theme` |  |  | Specifies a theme override for a view. When a theme override is set, the view will be inflated using a android.content.Context themed with the specified resource. During XML inflation, any child views under the view with a theme override will inherit the themed context. |
| `android:thumb` | reference |  | Draws the thumb on a seekbar. |
| `android:thumbOffset` | dimension |  | An offset for the thumb that allows it to extend out of the range of the track. |
| `android:thumbTextPadding` | dimension |  | Amount of padding on either side of text within the switch thumb. |
| `android:thumbTint` | color |  | Tint to apply to the thumb drawable. |
| `android:thumbTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the thumb tint. |
| `android:tickMark` | reference |  | Drawable displayed at each progress position on a seekbar. |
| `android:tickMarkTint` | color |  | Tint to apply to the tick mark drawable. |
| `android:tickMarkTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the tick mark tint. |
| `android:timePickerMode` | enum | spinner / clock | Defines the look of the widget. Prior to the L release, the only choice was spinner. As of L, with the Material theme selected, the default layout is clock, but this attribute can be used to force spinner to be used instead. |
| `android:timeZone` | string |  | Specifies the time zone to use. When this attribute is specified, the TextClock will ignore the time zone of the system. To use the user's time zone, do not specify this attribute. The default value is the user's time zone. Please refer to java.util.TimeZone for more information about time zone ids. |
| `android:tint` | color |  | The tinting color for the image. By default, the tint will blend using SRC_ATOP mode. Please note that for compatibility reasons, this is NOT consistent with the default SRC_IN tint mode used by android.widget.ImageView#setImageTintList and by similar tint attributes on other views. |
| `android:tintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the image tint. |
| `android:title` | string |  | The title associated with the item. |
| `android:titleMargin` | dimension |  | Specifies extra space on the left, start, right and end sides of the toolbar's title. Margin values should be positive. |
| `android:titleMarginBottom` | dimension |  | Specifies extra space on the bottom side of the toolbar's title. If both this attribute and titleMargin are specified, then this attribute takes precedence. Margin values should be positive. |
| `android:titleMarginEnd` | dimension |  | Specifies extra space on the end side of the toolbar's title. If both this attribute and titleMargin are specified, then this attribute takes precedence. Margin values should be positive. |
| `android:titleMarginStart` | dimension |  | Specifies extra space on the start side of the toolbar's title. If both this attribute and titleMargin are specified, then this attribute takes precedence. Margin values should be positive. |
| `android:titleMarginTop` | dimension |  | Specifies extra space on the top side of the toolbar's title. If both this attribute and titleMargin are specified, then this attribute takes precedence. Margin values should be positive. |
| `android:titleTextAppearance` | reference |  |  |
| `android:titleTextColor` | color |  | A color to apply to the title string. |
| `android:tooltipText` | string |  | Defines text displayed in a small popup window on hover or long press. |
| `android:topOffset` | dimension |  | Extra offset for the handle at the top of the SlidingDrawer. |
| `android:touchscreenBlocksFocus` | boolean |  | Set to true if this ViewGroup blocks focus in the presence of a touchscreen. |
| `android:track` | reference |  | Drawable to use as the "track" that the switch thumb slides within. |
| `android:trackTint` | color |  | Tint to apply to the track. |
| `android:trackTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the track tint. |
| `android:tracker` | reference |  | Draws the tracker on a NotificationProgressBar. |
| `android:trackerHeight` | dimension |  | Height of the tracker. |
| `android:transcriptMode` | enum | disabled / normal / alwaysScroll | Sets the transcript mode for the list. In transcript mode, the list scrolls to the bottom to make new items visible when they are added. |
| `android:transformPivotX` | dimension |  | x location of the pivot point around which the view will rotate and scale. This xml attribute sets the pivotX property of the View. |
| `android:transformPivotY` | dimension |  | y location of the pivot point around which the view will rotate and scale. This xml attribute sets the pivotY property of the View. |
| `android:transitionGroup` | boolean |  | Sets whether or not this ViewGroup should be treated as a single entity when doing an Activity transition. Typically, the elements inside a ViewGroup are each transitioned from the scene individually. The default for a ViewGroup is false unless it has a background. See android.app.ActivityOptions#makeSceneTransitionAnimation(android.app.Activity, android.view.View, String) for more information. Corresponds to android.view.ViewGroup#setTransitionGroup(boolean). |
| `android:transitionName` | string |  | Names a View such that it can be identified for Transitions. Names should be unique in the View hierarchy. |
| `android:translationX` | dimension |  | translation in x of the view. This value is added post-layout to the left property of the view, which is set by its layout. |
| `android:translationY` | dimension |  | translation in y of the view. This value is added post-layout to the top property of the view, which is set by its layout. |
| `android:translationZ` | dimension |  | translation in z of the view. This value is added to its elevation. |
| `android:typeface` | enum | normal / sans / serif / monospace | Default text typeface. |


### U


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:uncertainGestureColor` | color |  | Color used to draw the user's strokes until we are sure it's a gesture. |
| `android:unfocusedMonthDateColor` | color\|reference |  | @deprecated The color for the dates of an unfocused month. |
| `android:unselectedAlpha` | float |  | Sets the alpha on the items that are not selected. |
| `android:useBoundsForWidth` | boolean |  | Whether to use width of bounding box as a source of automatic line breaking and drawing. If this value is false, the TextView determines the View width, drawing offset and automatic line breaking based on total advances as text widths. By setting true, use glyph bound's as a source of text width. @FlaggedApi("com.android.text.flags.use_bounds_for_width") |
| `android:useDefaultMargins` | boolean |  | When set to true, tells GridLayout to use default margins when none are specified in a view's layout parameters. The default value is false. See android.widget.GridLayout#setUseDefaultMargins(boolean). |
| `android:useDisabledAlpha` | boolean |  | Whether to force the track's alpha to ?android:attr/disabledAlpha when disabled. This is required for Holo and Gingerbread, but should always be false for Material and beyond. @hide Developers shouldn't need to change this. |
| `android:useLocalePreferredLineHeightForMinimum` | boolean |  | Whether to use the locale preferred line height for the minimum line height. This flag is useful for preventing jitter of entering letters into empty EditText. The line height of the text is determined by the font files used for drawing text in a line. However, in case of the empty text case, the line height cannot be determined and the default line height: usually it is came from a font of Latin script. By making this attribute to true, the TextView/EditText uses a line height that is likely used for the locale associated with the widget. For example, if the system locale is Japanese, the height of the EditText will be adjusted to meet the height of the Japanese font even if the text is empty. The default value for EditText is true if targetSdkVersion is android.os.Build.VERSION_CODE#VANILLA_ICE_CREAM or later, otherwise false. For other TextViews, the default value is false. @FlaggedApi("com.android.text.flags.fix_line_height_for_locale") |


### V


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:value` |  |  | Specifies the value with which to tag the view. |
| `android:verticalCorrection` | dimension |  | Amount to offset the touch Y coordinate by, for bias correction. [已废弃] Copy this definition into your own application project. |
| `android:verticalDivider` | reference |  | Default vertical divider between menu items. |
| `android:verticalScrollbarPosition` | enum | defaultPosition / left / right | Determines which side the vertical scroll bar should be placed on. |
| `android:verticalSpacing` | dimension |  | Defines the default vertical spacing between rows. |
| `android:viewType` | enum | surfaceView / textureView |  |
| `android:virtualButtonPressedDrawable` | reference |  | @hide The drawable for pressed virtual (increment/decrement) buttons. |
| `android:visibility` | enum | visible / invisible / gone | Controls the initial visibility of the view. |
| `android:voiceIcon` | reference |  | Voice button icon. |


### W


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:weekDayTextAppearance` | reference |  | The text appearance for the week day abbreviation in the calendar header. |
| `android:weekNumberColor` | color\|reference |  | @deprecated The color for the week numbers. |
| `android:weekSeparatorLineColor` | color\|reference |  | @deprecated The color for the separator line between weeks. |
| `android:weightSum` | float |  | Defines the maximum weight sum. If unspecified, the sum is computed by adding the layout_weight of all of the children. This can be used for instance to give a single child 50% of the total available space by giving it a layout_weight of 0.5 and setting the weightSum to 1.0. |
| `android:width` | dimension |  | Makes the TextView be exactly this wide. You could get the same effect by specifying this number in the layout parameters. |
| `android:windowAnimationStyle` | reference |  | Reference to a style resource holding the set of window animations to use, which can be any of the attributes defined by android.R.styleable#WindowAnimation. |


### Y


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `android:yearListItemActivatedTextAppearance` | reference |  | @hide The list year's text appearance in the list when activated. |
| `android:yearListItemTextAppearance` | reference |  | The list year's text appearance in the list. [已废弃] Use yearListTextColor. |
| `android:yearListSelectorColor` | color |  | The list year's selected circle color in the list. [已废弃] No longer displayed. |


---


## 6. 控件索引与易错点


### 6.1 属性组索引（93 个）


| 属性组 | 属性数 | 主要属性 |
|--------|--------|----------|
| AbsListView | 12 | `listSelector`、`drawSelectorOnTop`、`stackFromBottom`、`scrollingCache`、`textFilterEnabled`、`transcriptMode`、`cacheColorHint`、`fastScrollEnabled`、`fastScrollStyle`、`smoothScrollbar`、`choiceMode`、`fastScrollAlwaysVisible` |
| AbsSpinner | 1 | `entries` |
| AbsoluteLayout_Layout | 2 | `layout_x`、`layout_y` |
| ActionBar_LayoutParams | 1 | `layout_gravity` |
| ActionMenuItemView | 1 | `minWidth` |
| ActivityChooserView | 2 | `initialActivityCount`、`expandActivityOverflowButtonDrawable` |
| AdapterViewAnimator | 4 | `inAnimation`、`outAnimation`、`loopViews`、`animateFirstView` |
| AdapterViewFlipper | 2 | `flipInterval`、`autoStart` |
| AnalogClock | 13 | `dial`、`hand_hour`、`hand_minute`、`hand_second`、`timeZone`、`dialTint`、`dialTintMode`、`hand_hourTint`、`hand_hourTintMode`、`hand_minuteTint`、`hand_minuteTintMode`、`hand_secondTint` …(+1) |
| AutoCompleteTextView | 9 | `completionHint`、`completionHintView`、`completionThreshold`、`dropDownSelector`、`dropDownAnchor`、`dropDownWidth`、`dropDownHeight`、`inputType`、`popupTheme` |
| CachingIconView | 2 | `maxDrawableWidth`、`maxDrawableHeight` |
| CalendarView | 17 | `firstDayOfWeek`、`minDate`、`maxDate`、`monthTextAppearance`、`weekDayTextAppearance`、`dateTextAppearance`、`daySelectorColor`、`dayHighlightColor`、`calendarViewMode`、`showWeekNumber`、`shownWeekCount`、`selectedWeekBackgroundColor` …(+5) |
| CheckedTextView | 5 | `checked`、`checkMark`、`checkMarkTint`、`checkMarkTintMode`、`checkMarkGravity` |
| Chronometer | 2 | `format`、`countDown` |
| CompoundButton | 4 | `checked`、`button`、`buttonTint`、`buttonTintMode` |
| DatePicker | 22 | `firstDayOfWeek`、`minDate`、`maxDate`、`spinnersShown`、`calendarViewShown`、`internalLayout`、`legacyLayout`、`headerTextColor`、`headerBackground`、`yearListItemTextAppearance`、`yearListItemActivatedTextAppearance`、`calendarTextColor` …(+10) |
| DateTimeView | 3 | `showRelative`、`relativeTimeDisambiguationText`、`relativeTimeUnitDisplayLength` |
| EditText | 1 | `enableTextStylingShortcuts` |
| ExpandableListView | 11 | `groupIndicator`、`childIndicator`、`indicatorLeft`、`indicatorRight`、`childIndicatorLeft`、`childIndicatorRight`、`childDivider`、`indicatorStart`、`indicatorEnd`、`childIndicatorStart`、`childIndicatorEnd` |
| FrameLayout | 1 | `measureAllChildren` |
| FrameLayout_Layout | 1 | `layout_gravity` |
| Gallery | 4 | `gravity`、`animationDuration`、`spacing`、`unselectedAlpha` |
| GestureOverlayView | 12 | `gestureStrokeWidth`、`gestureColor`、`uncertainGestureColor`、`fadeOffset`、`fadeDuration`、`gestureStrokeType`、`gestureStrokeLengthThreshold`、`gestureStrokeSquarenessThreshold`、`gestureStrokeAngleThreshold`、`eventsInterceptionEnabled`、`fadeEnabled`、`orientation` |
| GlowPadView | 2 | `targetDescriptions`、`directionDescriptions` |
| GridLayout | 7 | `orientation`、`rowCount`、`columnCount`、`useDefaultMargins`、`alignmentMode`、`rowOrderPreserved`、`columnOrderPreserved` |
| GridLayout_Layout | 7 | `layout_row`、`layout_rowSpan`、`layout_rowWeight`、`layout_column`、`layout_columnSpan`、`layout_columnWeight`、`layout_gravity` |
| GridView | 6 | `horizontalSpacing`、`verticalSpacing`、`stretchMode`、`columnWidth`、`numColumns`、`gravity` |
| HorizontalScrollView | 1 | `fillViewport` |
| IconMenuView | 5 | `rowHeight`、`maxRows`、`maxItemsPerRow`、`maxItems`、`moreIcon` |
| ImageView | 11 | `src`、`scaleType`、`adjustViewBounds`、`maxWidth`、`maxHeight`、`tint`、`baselineAlignBottom`、`cropToPadding`、`baseline`、`drawableAlpha`、`tintMode` |
| Include | 2 | `id`、`visibility` |
| KeyboardView | 12 | `keyboardViewStyle`、`keyBackground`、`keyTextSize`、`labelTextSize`、`keyTextColor`、`keyPreviewLayout`、`keyPreviewOffset`、`keyPreviewHeight`、`verticalCorrection`、`popupLayout`、`shadowColor`、`shadowRadius` |
| LinearLayout | 9 | `orientation`、`gravity`、`baselineAligned`、`baselineAlignedChildIndex`、`weightSum`、`measureWithLargestChild`、`divider`、`showDividers`、`dividerPadding` |
| LinearLayout_Layout | 4 | `layout_width`、`layout_height`、`layout_weight`、`layout_gravity` |
| ListPopupWindow | 2 | `dropDownVerticalOffset`、`dropDownHorizontalOffset` |
| ListView | 7 | `entries`、`divider`、`dividerHeight`、`headerDividersEnabled`、`footerDividersEnabled`、`overScrollHeader`、`overScrollFooter` |
| LockPatternView | 9 | `aspect`、`pathColor`、`regularColor`、`errorColor`、`successColor`、`dotColor`、`dotActivatedColor`、`keepDotActivated`、`enlargeVertexEntryArea` |
| Magnifier | 7 | `magnifierWidth`、`magnifierHeight`、`magnifierZoom`、`magnifierElevation`、`magnifierVerticalOffset`、`magnifierHorizontalOffset`、`magnifierColorOverlay` |
| MapView | 1 | `apiKey` |
| MaxHeightFrameLayout | 1 | `maxHeight` |
| MediaRouteButton | 4 | `externalRouteEnabledDrawable`、`mediaRouteTypes`、`minWidth`、`minHeight` |
| MenuView | 9 | `itemTextAppearance`、`horizontalDivider`、`verticalDivider`、`headerBackground`、`itemBackground`、`windowAnimationStyle`、`itemIconDisabledAlpha`、`preserveIconSpacing`、`subMenuArrow` |
| MessagingLinearLayout | 1 | `spacing` |
| NotificationProgressBar | 2 | `tracker`、`trackerHeight` |
| NumberPicker | 11 | `solidColor`、`selectionDivider`、`selectionDividerHeight`、`selectionDividersDistance`、`internalMinHeight`、`internalMaxHeight`、`internalMinWidth`、`internalMaxWidth`、`internalLayout`、`virtualButtonPressedDrawable`、`hideWheelUntilFocused` |
| PagedView | 3 | `pageSpacing`、`scrollIndicatorPaddingLeft`、`scrollIndicatorPaddingRight` |
| PopupWindow | 6 | `popupBackground`、`popupElevation`、`popupAnimationStyle`、`overlapAnchor`、`popupEnterTransition`、`popupExitTransition` |
| PreferenceFrameLayout | 4 | `borderTop`、`borderBottom`、`borderLeft`、`borderRight` |
| PreferenceFrameLayout_Layout | 1 | `layout_removeBorders` |
| ProgressBar | 27 | `min`、`max`、`progress`、`secondaryProgress`、`indeterminate`、`indeterminateOnly`、`indeterminateDrawable`、`progressDrawable`、`indeterminateDuration`、`indeterminateBehavior`、`minWidth`、`maxWidth` …(+15) |
| QuickContactBadge | 1 | `quickContactWindowSize` |
| RadioGroup | 2 | `checkedButton`、`orientation` |
| RatingBar | 4 | `numStars`、`rating`、`stepSize`、`isIndicator` |
| RecycleListView | 2 | `paddingBottomNoButtons`、`paddingTopNoTitle` |
| RecyclerView | 6 | `layoutManager`、`orientation`、`descendantFocusability`、`spanCount`、`reverseLayout`、`stackFromEnd` |
| RelativeLayout | 2 | `gravity`、`ignoreGravity` |
| RelativeLayout_Layout | 23 | `layout_toLeftOf`、`layout_toRightOf`、`layout_above`、`layout_below`、`layout_alignBaseline`、`layout_alignLeft`、`layout_alignTop`、`layout_alignRight`、`layout_alignBottom`、`layout_alignParentLeft`、`layout_alignParentTop`、`layout_alignParentRight` …(+11) |
| ResolverDrawerLayout | 5 | `maxWidth`、`maxCollapsedHeight`、`maxCollapsedHeightSmall`、`showAtTop`、`ignoreOffsetTopLimit` |
| ResolverDrawerLayout_LayoutParams | 5 | `layout_alwaysShow`、`layout_ignoreOffset`、`layout_gravity`、`layout_hasNestedScrollIndicator`、`layout_maxHeight` |
| ScrollView | 1 | `fillViewport` |
| SearchView | 16 | `layout`、`iconifiedByDefault`、`maxWidth`、`queryHint`、`defaultQueryHint`、`imeOptions`、`inputType`、`closeIcon`、`goIcon`、`searchIcon`、`searchHintIcon`、`voiceIcon` …(+4) |
| SeekBar | 9 | `thumb`、`thumbOffset`、`splitTrack`、`useDisabledAlpha`、`thumbTint`、`thumbTintMode`、`tickMark`、`tickMarkTint`、`tickMarkTintMode` |
| SlidingDrawer | 7 | `handle`、`content`、`orientation`、`bottomOffset`、`topOffset`、`allowSingleTap`、`animateOnClick` |
| SlidingTab | 1 | `orientation` |
| Spinner | 10 | `prompt`、`spinnerMode`、`dropDownSelector`、`popupTheme`、`popupBackground`、`popupElevation`、`dropDownWidth`、`popupPromptView`、`gravity`、`disableChildrenWhenDisabled` |
| StackView | 2 | `resOutColor`、`clickColor` |
| Switch | 14 | `thumb`、`thumbTint`、`thumbTintMode`、`track`、`trackTint`、`trackTintMode`、`textOn`、`textOff`、`thumbTextPadding`、`switchTextAppearance`、`switchMinWidth`、`switchPadding` …(+2) |
| TabWidget | 5 | `divider`、`tabStripEnabled`、`tabStripLeft`、`tabStripRight`、`tabLayout` |
| TableLayout | 3 | `stretchColumns`、`shrinkColumns`、`collapseColumns` |
| TableRow_Cell | 2 | `layout_column`、`layout_span` |
| TextClock | 3 | `format12Hour`、`format24Hour`、`timeZone` |
| TextView | 106 | `bufferType`、`text`、`hint`、`textColor`、`textColorHighlight`、`searchResultHighlightColor`、`focusedSearchResultHighlightColor`、`textColorHint`、`textAppearance`、`textSize`、`textScaleX`、`typeface` …(+94) |
| TimePicker | 14 | `legacyLayout`、`internalLayout`、`headerTextColor`、`headerBackground`、`numbersTextColor`、`numbersInnerTextColor`、`numbersBackgroundColor`、`numbersSelectorColor`、`timePickerMode`、`headerAmPmTextAppearance`、`headerTimeTextAppearance`、`amPmTextColor` …(+2) |
| ToggleButton | 3 | `textOn`、`textOff`、`disabledAlpha` |
| Toolbar | 28 | `titleTextAppearance`、`subtitleTextAppearance`、`title`、`subtitle`、`gravity`、`titleMargin`、`titleMarginStart`、`titleMarginEnd`、`titleMarginTop`、`titleMarginBottom`、`contentInsetStart`、`contentInsetEnd` …(+16) |
| Toolbar_LayoutParams | 1 | `layout_gravity` |
| TwoLineListItem | 1 | `mode` |
| VerticalSlider_Layout | 1 | `layout_scale` |
| VideoView2 | 3 | `enableControlView`、`enableSubtitle`、`viewType` |
| View | 123 | `id`、`tag`、`scrollX`、`scrollY`、`background`、`padding`、`paddingHorizontal`、`paddingVertical`、`paddingLeft`、`paddingTop`、`paddingRight`、`paddingBottom` …(+111) |
| ViewAnimator | 3 | `inAnimation`、`outAnimation`、`animateFirstView` |
| ViewFlipper | 2 | `flipInterval`、`autoStart` |
| ViewGroup | 13 | `animateLayoutChanges`、`clipChildren`、`clipToPadding`、`layoutAnimation`、`animationCache`、`persistentDrawingCache`、`alwaysDrawnWithCache`、`addStatesFromChildren`、`descendantFocusability`、`touchscreenBlocksFocus`、`splitMotionEvents`、`layoutMode` …(+1) |
| ViewGroup_Layout | 2 | `layout_width`、`layout_height` |
| ViewGroup_MarginLayout | 11 | `layout_width`、`layout_height`、`layout_margin`、`layout_marginLeft`、`layout_marginTop`、`layout_marginRight`、`layout_marginBottom`、`layout_marginStart`、`layout_marginEnd`、`layout_marginHorizontal`、`layout_marginVertical` |
| ViewStub | 3 | `id`、`layout`、`inflatedId` |
| ViewTag | 2 | `id`、`value` |
| WeightedLinearLayout | 4 | `majorWeightMin`、`minorWeightMin`、`majorWeightMax`、`minorWeightMax` |


### 6.2 常见易错点

1. **`gravity` vs `layout_gravity`** —— 前者控件自身内容位置，后者向父容器申请位置。
2. **`layout_margin` vs `padding`** —— margin 是控件与外部的距离，padding 是控件边缘与自身内容的距离。
3. **`layout_weight` 仅 LinearLayout 支持**，写在其他容器的子项上无效。
4. **用 `px` 做尺寸** —— 不同密度屏幕表现不一致，一律用 `dp`（字号用 `sp`）。
5. **属性用错控件** —— `android:text` 写在 ImageView 或布局容器上会编译失败。
6. **RelativeLayout 相对定位需先给目标 `android:id`**，否则 `@id/xxx` 引用不到。
7. **ScrollView 只能有一个直接子视图**，多包一层 LinearLayout 即可。
8. **`match_parent` / `wrap_content` 不可拼错**；`fill_parent` 虽等价但已废弃。

### 6.3 官方资源

| 资源 | 地址 |
|------|------|
| AOSP 源码（数据源） | `android.googlesource.com/platform/frameworks/base/` → `core/res/res/values/attrs.xml` |
| GitHub 镜像 | `github.com/aosp-mirror/platform_frameworks_base` |
| Android Code Search | `cs.android.com` |
| 官方布局指南 | `developer.android.com/develop/ui/views/layout/declaring` |
| AndroidX 源码 | `github.com/androidx/androidx` |
| Material Components | `github.com/material-components/material-components-android` |
