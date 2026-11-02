<!--
AI-USAGE-INSTRUCTIONS
=====================
本文件是 **AndroidX / Material 控件的 XML 属性补充参考**，由官方仓库
androidx/androidx（androidx-main 分支）各模块的 `src/main/res/values/attrs.xml` 解析生成。

与平台属性的关键区别（务必遵守）：

1. AndroidX / Material 属性使用 **`app:` 命名空间**，不是 `android:`。
   必须在布局根元素声明 `xmlns:app="http://schemas.android.com/apk/res-auto"`。
2. ConstraintLayout 的约束属性（`app:layout_constraint*`）写在**子视图**上，
   由 ConstraintLayout 作为父容器解析；**每个子视图至少需要一组水平和一组垂直约束**，
   否则会被绘制到 (0,0) 位置。
3. 约束引用目标用 `@id/xxx`，引用的视图必须已在布局中定义了 `android:id`。
4. 本文件属性均来自官方源码，未经二次加工；未覆盖的组件请查阅官方仓库对应模块。
=====================
-->

# AndroidX / Material 控件 XML 属性补充（官方 androidx 仓库源）

> 来源：Google 官方仓库 `androidx/androidx`（`androidx-main` 分支）各模块的 `src/main/res/values/attrs.xml`。

> **命名空间为 `app:`**（平台属性才是 `android:`），需在根元素声明 `xmlns:app="http://schemas.android.com/apk/res-auto"`。


> 已收录模块：`constraintlayout`、`appcompat`、`coordinatorlayout`、`recyclerview`、`swiperefreshlayout`、`drawerlayout`、`viewpager2`、`fragment`

> 统计：712 个属性定义、80 个属性组。


---


## 1. ConstraintLayout 约束属性（重点）


> 约束布局——现代 Android 最主流的布局容器，属性极多。


### 约束规则


每个子视图需要**至少一组水平约束 + 一组垂直约束**：
- 水平：`layout_constraintStart_toStartOf` / `layout_constraintStart_toEndOf` /
  `layout_constraintEnd_toStartOf` / `layout_constraintEnd_toEndOf`
- 垂直：`layout_constraintTop_toTopOf` / `layout_constraintTop_toBottomOf` /
  `layout_constraintBottom_toTopOf` / `layout_constraintBottom_toBottomOf`

约束目标可以是父容器 `parent` 或其他视图的 id（`@id/other`）。
`layout_constraintHorizontal_bias` / `layout_constraintVertical_bias` 在双向约束生效时
按比例（0.0–1.0）调整位置。

**尺寸行为**：`layout_width` / `layout_height` 设为 `0dp`（即 `match_constraint`）时，
视图尺寸由两侧约束决定；配合 `layout_constraintDimensionRatio` 可设置宽高比。


### `ConstraintLayout_Layout`（115 个属性，全部列出）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:android:orientation` |  |  |  |
| `app:android:minWidth` |  |  |  |
| `app:android:minHeight` |  |  |  |
| `app:android:maxWidth` |  |  |  |
| `app:android:maxHeight` |  |  |  |
| `app:android:visibility` |  |  | Controls the initial visibility of the view. |
| `app:android:elevation` |  |  | base z depth of the view. |
| `app:layout_optimizationLevel` | flag | none / legacy / standard / direct / barrier / chains / dimensions / ratio / groups / graph / graph_wrap / cache_measures / dependency_ordering / grouping | Used to set the type of optimization we apply. This is a mask. |
| `app:layoutDescription` | reference |  | Use a constraintResize XML or MotionScene XML. |
| `app:constraintSet` | reference |  | Use a constraintSet XML. |
| `app:barrierDirection` | enum | left / right / top / bottom / start / end | Indicate the type of barrier |
| `app:barrierAllowsGoneWidgets` | boolean |  |  |
| `app:barrierMargin` | dimension |  |  |
| `app:constraint_referenced_ids` | string |  | the ides used in helpers |
| `app:constraint_referenced_tags` | string |  | the to match tags set using layout_constraintTag used in helpers |
| `app:chainUseRtl` | boolean |  | Let a chain helper be rtl or not |
| `app:flow_horizontalStyle` | enum | spread / spread_inside / packed | =============================== Start Flow =============================== set the style for how Flow layout its elements |
| `app:flow_verticalStyle` | enum | spread / spread_inside / packed |  |
| `app:flow_wrapMode` | enum | none / chain / aligned / chain2 | define how Flow deal with wrapping elements |
| `app:flow_maxElementsWrap` | integer |  | if defined, wrap after max elements |
| `app:flow_horizontalGap` | dimension |  | gap between elements |
| `app:flow_verticalGap` | dimension |  |  |
| `app:android:padding` |  |  |  |
| `app:android:paddingTop` |  |  |  |
| `app:android:paddingBottom` |  |  |  |
| `app:android:paddingLeft` |  |  |  |
| `app:android:paddingRight` |  |  |  |
| `app:android:paddingStart` |  |  |  |
| `app:android:paddingEnd` |  |  |  |
| `app:flow_verticalAlign` | enum | top / bottom / center / baseline |  |
| `app:flow_horizontalAlign` | enum | start / end / center |  |
| `app:flow_verticalBias` | float |  | set the bias used by Flow for its elements |
| `app:flow_horizontalBias` | float |  |  |
| `app:flow_firstHorizontalStyle` | enum | spread / spread_inside / packed |  |
| `app:flow_firstVerticalStyle` | enum | spread / spread_inside / packed |  |
| `app:flow_firstHorizontalBias` | float |  |  |
| `app:flow_firstVerticalBias` | float |  | set the bias used by Flow for the first chain |
| `app:flow_lastHorizontalStyle` | enum | spread / spread_inside / packed |  |
| `app:flow_lastVerticalStyle` | enum | spread / spread_inside / packed |  |
| `app:flow_lastHorizontalBias` | float |  |  |
| `app:flow_lastVerticalBias` | float |  | set the bias used by Flow for the last chain |
| `app:circularflow_radiusInDP` | string |  | set the radius and angles used by CircularFlow with your child views |
| `app:circularflow_angles` | string |  |  |
| `app:circularflow_viewCenter` | reference |  |  |
| `app:circularflow_defaultRadius` | dimension |  |  |
| `app:circularflow_defaultAngle` | float |  |  |
| `app:layout_constraintCircle` | reference |  | handles circular constraints For a circular constraint the view to be relative to. |
| `app:layout_constraintCircleRadius` | dimension |  | For a circular constraint the distance to the related view (center to center). |
| `app:layout_constraintCircleAngle` | float |  | For a circular constraint the angle to the related view (center to center). |
| `app:layout_constraintGuide_begin` | dimension |  | The space from the beginning edge of the parent to this guideline. |
| `app:layout_constraintGuide_end` | dimension |  | The space from the ending edge of the parent to this guideline. |
| `app:layout_constraintGuide_percent` | float |  | The percent of total space from the beginning of the parent to this guideline. (e.g. 0.50 = middle) |
| `app:guidelineUseRtl` | boolean |  | Let a chain helper be rtl or not default is true |
| `app:layout_constraintLeft_toLeftOf` | reference\|enum | parent |  |
| `app:layout_constraintLeft_toRightOf` | reference\|enum | parent | Constrains the left edge of this view to the right edge of the given view ID. |
| `app:layout_constraintRight_toLeftOf` | reference\|enum | parent | Constrains the right edge of this view to the left edge of the given view ID. |
| `app:layout_constraintRight_toRightOf` | reference\|enum | parent | Constrains the right edge of this view to the right edge of the given view ID. |
| `app:layout_constraintTop_toTopOf` | reference\|enum | parent | Constrains the top edge of this view to the top edge of the given view ID. |
| `app:layout_constraintTop_toBottomOf` | reference\|enum | parent | Constrains the top edge of this view to the bottom edge of the given view ID. |
| `app:layout_constraintBottom_toTopOf` | reference\|enum | parent | Constrains the bottom edge of this view to the top edge of the given view ID. |
| `app:layout_constraintBottom_toBottomOf` | reference\|enum | parent | Constrains the bottom edge of this view to the bottom edge of the given view ID. |
| `app:layout_constraintBaseline_toBaselineOf` | reference\|enum | parent | Constrains the baseline of this view to the baseline of the given view ID. |
| `app:layout_constraintBaseline_toTopOf` | reference\|enum | parent | Constrains the baseline of this view to the top of the given view ID. |
| `app:layout_constraintBaseline_toBottomOf` | reference\|enum | parent | Constrains the baseline of this view to the bottom of the given view ID. |
| `app:layout_constraintStart_toEndOf` | reference\|enum | parent | Constrains the start edge of this view to the end edge of the given view ID. |
| `app:layout_constraintStart_toStartOf` | reference\|enum | parent | Constrains the start edge of this view to the start edge of the given view ID. |
| `app:layout_constraintEnd_toStartOf` | reference\|enum | parent | Constrains the end edge of this view to the start edge of the given view ID. |
| `app:layout_constraintEnd_toEndOf` | reference\|enum | parent | Constrains the end edge of this view to the end edge of the given view ID. |
| `app:layout_goneMarginLeft` | dimension |  | the left margin value to be used when connected to an object that is GONE |
| `app:layout_goneMarginTop` | dimension |  | the top margin value to be used when connected to an object that is GONE |
| `app:layout_goneMarginRight` | dimension |  | the right margin value to be used when connected to an object that is GONE |
| `app:layout_goneMarginBottom` | dimension |  | the bottom margin value to be used when connected to an object that is GONE |
| `app:layout_goneMarginStart` | dimension |  | the start margin value to be used when connected to an object that is GONE |
| `app:layout_goneMarginEnd` | dimension |  | the end margin value to be used when connected to an object that is GONE |
| `app:layout_goneMarginBaseline` | dimension |  | the gone baseline margin to a target |
| `app:layout_marginBaseline` | dimension |  | the baseline margin to a target |
| `app:layout_constraintWidth` | dimension\|enum\|string | match_parent / wrap_content / match_constraint / wrap_content_constrained | allows to specify horizontal dimension constraints in a more expressive way |
| `app:layout_constraintHeight` | dimension\|enum\|string | match_parent / wrap_content / match_constraint / wrap_content_constrained | allows to specify vertical dimension constraints in a more expressive way |
| `app:android:layout_width` |  |  | Specifies the basic width of the view. This is a required attribute for any view inside of a containing layout manager. Its value may be a dimension (such as "12dip") for a constant width or one of the special constants. |
| `app:android:layout_height` |  |  | Specifies the basic height of the view. This is a required attribute for any view inside of a containing layout manager. Its value may be a dimension (such as "12dip") for a constant height or one of the special constants. |
| `app:android:layout_margin` |  |  |  |
| `app:android:layout_marginHorizontal` |  |  |  |
| `app:android:layout_marginVertical` |  |  |  |
| `app:android:layout_marginLeft` |  |  | Specifies extra space on the left side of this view. This space is outside this view's bounds. Margin values should be positive. |
| `app:android:layout_marginRight` |  |  | Specifies extra space on the right side of this view. This space is outside this view's bounds. Margin values should be positive. |
| `app:android:layout_marginTop` |  |  | Specifies extra space on the top side of this view. This space is outside this view's bounds. Margin values should be positive. |
| `app:android:layout_marginBottom` |  |  | Specifies extra space on the bottom side of this view. This space is outside this view's bounds. Margin values should be positive. |
| `app:android:layout_marginStart` |  |  | Specifies extra space on the start side of this view. This space is outside this view's bounds. Margin values should be positive. |
| `app:android:layout_marginEnd` |  |  | Specifies extra space on the end side of this view. This space is outside this view's bounds. Margin values should be positive. |
| `app:layout_constrainedWidth` | boolean |  | explicitly enforces constraints in case of WRAP for width. |
| `app:layout_constrainedHeight` | boolean |  | explicitly enforces constraints in case of WRAP for height. |
| `app:layout_constraintHorizontal_bias` | float |  | Fraction of excess space to distribute on the left when constrained on left & right edges (e.g. .5 = middle) |
| `app:layout_constraintVertical_bias` | float |  | Fraction of excess space to distribute on the top when constrained on top & bottom edges (e.g. .5 = middle) |
| `app:layout_constraintWidth_default` | enum | spread / wrap / percent | Specify the style of match constraint |
| `app:layout_constraintHeight_default` | enum | spread / wrap / percent | Specify the style of match constraint |
| `app:layout_constraintWidth_min` | dimension\|enum | wrap |  |
| `app:layout_constraintWidth_max` | dimension\|enum | wrap |  |
| `app:layout_constraintWidth_percent` | float |  |  |
| `app:layout_constraintHeight_min` | dimension\|enum | wrap |  |
| `app:layout_constraintHeight_max` | dimension\|enum | wrap |  |
| `app:layout_constraintHeight_percent` | float |  |  |
| `app:layout_constraintLeft_creator` | integer |  | Used at design time to define who created the constraint |
| `app:layout_constraintTop_creator` | integer |  | Used at design time to define who created the constraint |
| `app:layout_constraintRight_creator` | integer |  | Used at design time to define who created the constraint |
| `app:layout_constraintBottom_creator` | integer |  | Used at design time to define who created the constraint |
| `app:layout_constraintBaseline_creator` | integer |  | Used at design time to define who created the constraint |
| `app:layout_constraintDimensionRatio` | string |  | The ratio between the width and height of the view. Note it only works if one of the dimensions is set to 0dp. |
| `app:layout_constraintHorizontal_weight` | float |  | In a Chain, the amount of weight used to spread available horizontal space if the widget is set to MATCH_CONSTRAINT |
| `app:layout_constraintVertical_weight` | float |  | In a Chain, the amount of weight used to spread available vertical space if the widget is set to MATCH_CONSTRAINT |
| `app:layout_constraintHorizontal_chainStyle` | enum | spread / spread_inside / packed | Set a chain to be packed or not. If true and the widget is the first element of a chain, the chain will not spread, and the bias will affect the position of the chain elements. It will only work if all elements have a set size (i.e. not MATCH_CONSTRAINT) |
| `app:layout_constraintVertical_chainStyle` | enum | spread / spread_inside / packed | Set a chain to be packed or not. If true and the widget is the first element of a chain, the chain will not spread, and the bias will affect the position of the chain elements. It will only work if all elements have a set size (i.e. not MATCH_CONSTRAINT) |
| `app:layout_editor_absoluteX` | dimension |  | ========================= End FadeMove ====================== Used at design time to define to position the view |
| `app:layout_editor_absoluteY` | dimension |  | Used at design time to define to position the view |
| `app:layout_constraintTag` | string |  | Defines the category or group this belongs to. It can be used be helpers or MotionLayout to associate behaviour to views |
| `app:layout_wrapBehaviorInParent` | enum | included / horizontal_only / vertical_only / skipped | controls how a widget is taken in account for the wrap computation of the layout default is included |


---


## 2. 各模块属性组


### 2.1 constraintlayout — androidx.constraintlayout.widget.ConstraintLayout


约束布局——现代 Android 最主流的布局容器，属性极多。


#### `Carousel` （10 个）


TODO allows to use a drawable as horizontal separator between elements TODO allows to use a drawable as vertical separator between elements =============================== End Flow =============================== =============================== Start Carousel ===============================


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:carousel_firstView` | reference |  |  |
| `app:carousel_previousState` | reference |  |  |
| `app:carousel_nextState` | reference |  |  |
| `app:carousel_infinite` | boolean |  |  |
| `app:carousel_forwardTransition` | reference |  |  |
| `app:carousel_backwardTransition` | reference |  |  |
| `app:carousel_touchUp_dampeningFactor` | float |  |  |
| `app:carousel_touchUpMode` | enum | immediateStop / carryVelocity |  |
| `app:carousel_touchUp_velocityThreshold` | float |  |  |
| `app:carousel_emptyViewsBehavior` | enum | invisible / gone |  |


#### `Grid` （11 个）


=============================== End Carousel =============================== ======================================Grid=====================================


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:grid_rows` | integer |  |  |
| `app:grid_columns` | integer |  |  |
| `app:grid_spans` | string |  |  |
| `app:grid_skips` | string |  |  |
| `app:grid_rowWeights` | string |  |  |
| `app:grid_columnWeights` | string |  |  |
| `app:grid_orientation` | enum | horizontal / vertical |  |
| `app:grid_horizontalGaps` | dimension |  |  |
| `app:grid_verticalGaps` | dimension |  |  |
| `app:grid_validateInputs` | boolean |  |  |
| `app:grid_useRtl` | boolean |  |  |


#### `MotionEffect` （8 个）


=============================== End Grid =============================== =============================== Start FadeMove ===============================


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:motionEffect_start` | integer |  |  |
| `app:motionEffect_end` | integer |  |  |
| `app:motionEffect_translationX` | dimension |  |  |
| `app:motionEffect_translationY` | dimension |  |  |
| `app:motionEffect_alpha` | float |  |  |
| `app:motionEffect_viewTransition` | reference |  |  |
| `app:motionEffect_move` | enum | auto / north / south / east / west |  |
| `app:motionEffect_strict` | boolean |  |  |


#### `ConstraintLayout_placeholder` （2 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:placeholder_emptyVisibility` | enum | visible / invisible / gone | Specify the visibility of a placeholder |
| `app:content` | reference |  |  |


#### `ConstraintLayout_ReactiveGuide` （4 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:reactiveGuide_valueId` | reference |  |  |
| `app:reactiveGuide_animateChange` | boolean |  |  |
| `app:reactiveGuide_applyToAllConstraintSets` | boolean |  |  |
| `app:reactiveGuide_applyToConstraintSet` | reference |  |  |


#### `MotionHelper` （2 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:onShow` | boolean |  |  |
| `app:onHide` | boolean |  |  |


#### `MockView` （6 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:mock_label` | string |  |  |
| `app:mock_labelColor` | color |  |  |
| `app:mock_labelBackgroundColor` | color |  |  |
| `app:mock_diagonalsColor` | color |  |  |
| `app:mock_showDiagonals` | boolean |  |  |
| `app:mock_showLabel` | boolean |  |  |


#### `MotionTelltales` （3 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:telltales_velocityMode` | enum | layout / postLayout / staticPostLayout / staticLayout |  |
| `app:telltales_tailColor` | color |  |  |
| `app:telltales_tailScale` | float |  |  |


#### `ConstraintLayout_Layout` （115 个）


=============================== Layout ===============================


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:android:orientation` |  |  |  |
| `app:android:minWidth` |  |  |  |
| `app:android:minHeight` |  |  |  |
| `app:android:maxWidth` |  |  |  |
| `app:android:maxHeight` |  |  |  |
| `app:android:visibility` |  |  | Controls the initial visibility of the view. |
| `app:android:elevation` |  |  | base z depth of the view. |
| `app:layout_optimizationLevel` | flag | none / legacy / standard / direct / barrier / chains / dimensions / ratio / groups / graph / graph_wrap / cache_measures / dependency_ordering / grouping | Used to set the type of optimization we apply. This is a mask. |
| `app:layoutDescription` | reference |  | Use a constraintResize XML or MotionScene XML. |
| `app:constraintSet` | reference |  | Use a constraintSet XML. |
| `app:barrierDirection` | enum | left / right / top / bottom / start / end | Indicate the type of barrier |
| `app:barrierAllowsGoneWidgets` | boolean |  |  |
| `app:barrierMargin` | dimension |  |  |
| `app:constraint_referenced_ids` | string |  | the ides used in helpers |
| `app:constraint_referenced_tags` | string |  | the to match tags set using layout_constraintTag used in helpers |
| `app:chainUseRtl` | boolean |  | Let a chain helper be rtl or not |
| `app:flow_horizontalStyle` | enum | spread / spread_inside / packed | =============================== Start Flow =============================== set the style for how Flow layout its elements |
| `app:flow_verticalStyle` | enum | spread / spread_inside / packed |  |
| `app:flow_wrapMode` | enum | none / chain / aligned / chain2 | define how Flow deal with wrapping elements |
| `app:flow_maxElementsWrap` | integer |  | if defined, wrap after max elements |
| `app:flow_horizontalGap` | dimension |  | gap between elements |
| `app:flow_verticalGap` | dimension |  |  |
| `app:android:padding` |  |  |  |
| `app:android:paddingTop` |  |  |  |
| `app:android:paddingBottom` |  |  |  |
| `app:android:paddingLeft` |  |  |  |
| `app:android:paddingRight` |  |  |  |
| `app:android:paddingStart` |  |  |  |
| `app:android:paddingEnd` |  |  |  |
| `app:flow_verticalAlign` | enum | top / bottom / center / baseline |  |
| `app:flow_horizontalAlign` | enum | start / end / center |  |
| `app:flow_verticalBias` | float |  | set the bias used by Flow for its elements |
| `app:flow_horizontalBias` | float |  |  |
| `app:flow_firstHorizontalStyle` | enum | spread / spread_inside / packed |  |
| `app:flow_firstVerticalStyle` | enum | spread / spread_inside / packed |  |
| `app:flow_firstHorizontalBias` | float |  |  |
| `app:flow_firstVerticalBias` | float |  | set the bias used by Flow for the first chain |
| `app:flow_lastHorizontalStyle` | enum | spread / spread_inside / packed |  |
| `app:flow_lastVerticalStyle` | enum | spread / spread_inside / packed |  |
| `app:flow_lastHorizontalBias` | float |  |  |
| `app:flow_lastVerticalBias` | float |  | set the bias used by Flow for the last chain |
| `app:circularflow_radiusInDP` | string |  | set the radius and angles used by CircularFlow with your child views |
| `app:circularflow_angles` | string |  |  |
| `app:circularflow_viewCenter` | reference |  |  |
| `app:circularflow_defaultRadius` | dimension |  |  |
| `app:circularflow_defaultAngle` | float |  |  |
| `app:layout_constraintCircle` | reference |  | handles circular constraints For a circular constraint the view to be relative to. |
| `app:layout_constraintCircleRadius` | dimension |  | For a circular constraint the distance to the related view (center to center). |
| `app:layout_constraintCircleAngle` | float |  | For a circular constraint the angle to the related view (center to center). |
| `app:layout_constraintGuide_begin` | dimension |  | The space from the beginning edge of the parent to this guideline. |
| `app:layout_constraintGuide_end` | dimension |  | The space from the ending edge of the parent to this guideline. |
| `app:layout_constraintGuide_percent` | float |  | The percent of total space from the beginning of the parent to this guideline. (e.g. 0.50 = middle) |
| `app:guidelineUseRtl` | boolean |  | Let a chain helper be rtl or not default is true |
| `app:layout_constraintLeft_toLeftOf` | reference\|enum | parent |  |
| `app:layout_constraintLeft_toRightOf` | reference\|enum | parent | Constrains the left edge of this view to the right edge of the given view ID. |
| `app:layout_constraintRight_toLeftOf` | reference\|enum | parent | Constrains the right edge of this view to the left edge of the given view ID. |
| `app:layout_constraintRight_toRightOf` | reference\|enum | parent | Constrains the right edge of this view to the right edge of the given view ID. |
| `app:layout_constraintTop_toTopOf` | reference\|enum | parent | Constrains the top edge of this view to the top edge of the given view ID. |
| `app:layout_constraintTop_toBottomOf` | reference\|enum | parent | Constrains the top edge of this view to the bottom edge of the given view ID. |
| `app:layout_constraintBottom_toTopOf` | reference\|enum | parent | Constrains the bottom edge of this view to the top edge of the given view ID. |
| `app:layout_constraintBottom_toBottomOf` | reference\|enum | parent | Constrains the bottom edge of this view to the bottom edge of the given view ID. |
| `app:layout_constraintBaseline_toBaselineOf` | reference\|enum | parent | Constrains the baseline of this view to the baseline of the given view ID. |
| `app:layout_constraintBaseline_toTopOf` | reference\|enum | parent | Constrains the baseline of this view to the top of the given view ID. |
| `app:layout_constraintBaseline_toBottomOf` | reference\|enum | parent | Constrains the baseline of this view to the bottom of the given view ID. |
| `app:layout_constraintStart_toEndOf` | reference\|enum | parent | Constrains the start edge of this view to the end edge of the given view ID. |
| `app:layout_constraintStart_toStartOf` | reference\|enum | parent | Constrains the start edge of this view to the start edge of the given view ID. |
| `app:layout_constraintEnd_toStartOf` | reference\|enum | parent | Constrains the end edge of this view to the start edge of the given view ID. |
| `app:layout_constraintEnd_toEndOf` | reference\|enum | parent | Constrains the end edge of this view to the end edge of the given view ID. |
| `app:layout_goneMarginLeft` | dimension |  | the left margin value to be used when connected to an object that is GONE |
| `app:layout_goneMarginTop` | dimension |  | the top margin value to be used when connected to an object that is GONE |
| `app:layout_goneMarginRight` | dimension |  | the right margin value to be used when connected to an object that is GONE |
| `app:layout_goneMarginBottom` | dimension |  | the bottom margin value to be used when connected to an object that is GONE |
| `app:layout_goneMarginStart` | dimension |  | the start margin value to be used when connected to an object that is GONE |
| `app:layout_goneMarginEnd` | dimension |  | the end margin value to be used when connected to an object that is GONE |
| `app:layout_goneMarginBaseline` | dimension |  | the gone baseline margin to a target |
| `app:layout_marginBaseline` | dimension |  | the baseline margin to a target |
| `app:layout_constraintWidth` | dimension\|enum\|string | match_parent / wrap_content / match_constraint / wrap_content_constrained | allows to specify horizontal dimension constraints in a more expressive way |
| `app:layout_constraintHeight` | dimension\|enum\|string | match_parent / wrap_content / match_constraint / wrap_content_constrained | allows to specify vertical dimension constraints in a more expressive way |
| `app:android:layout_width` |  |  | Specifies the basic width of the view. This is a required attribute for any view inside of a containing layout manager. Its value may be a dimension (such as "12dip") for a constant width or one of the special constants. |
| `app:android:layout_height` |  |  | Specifies the basic height of the view. This is a required attribute for any view inside of a containing layout manager. Its value may be a dimension (such as "12dip") for a constant height or one of the special constants. |
| `app:android:layout_margin` |  |  |  |
| `app:android:layout_marginHorizontal` |  |  |  |
| `app:android:layout_marginVertical` |  |  |  |
| `app:android:layout_marginLeft` |  |  | Specifies extra space on the left side of this view. This space is outside this view's bounds. Margin values should be positive. |
| `app:android:layout_marginRight` |  |  | Specifies extra space on the right side of this view. This space is outside this view's bounds. Margin values should be positive. |
| `app:android:layout_marginTop` |  |  | Specifies extra space on the top side of this view. This space is outside this view's bounds. Margin values should be positive. |
| `app:android:layout_marginBottom` |  |  | Specifies extra space on the bottom side of this view. This space is outside this view's bounds. Margin values should be positive. |
| `app:android:layout_marginStart` |  |  | Specifies extra space on the start side of this view. This space is outside this view's bounds. Margin values should be positive. |
| `app:android:layout_marginEnd` |  |  | Specifies extra space on the end side of this view. This space is outside this view's bounds. Margin values should be positive. |
| `app:layout_constrainedWidth` | boolean |  | explicitly enforces constraints in case of WRAP for width. |
| `app:layout_constrainedHeight` | boolean |  | explicitly enforces constraints in case of WRAP for height. |
| `app:layout_constraintHorizontal_bias` | float |  | Fraction of excess space to distribute on the left when constrained on left & right edges (e.g. .5 = middle) |
| `app:layout_constraintVertical_bias` | float |  | Fraction of excess space to distribute on the top when constrained on top & bottom edges (e.g. .5 = middle) |
| `app:layout_constraintWidth_default` | enum | spread / wrap / percent | Specify the style of match constraint |
| `app:layout_constraintHeight_default` | enum | spread / wrap / percent | Specify the style of match constraint |
| `app:layout_constraintWidth_min` | dimension\|enum | wrap |  |
| `app:layout_constraintWidth_max` | dimension\|enum | wrap |  |
| `app:layout_constraintWidth_percent` | float |  |  |
| `app:layout_constraintHeight_min` | dimension\|enum | wrap |  |
| `app:layout_constraintHeight_max` | dimension\|enum | wrap |  |
| `app:layout_constraintHeight_percent` | float |  |  |
| `app:layout_constraintLeft_creator` | integer |  | Used at design time to define who created the constraint |
| `app:layout_constraintTop_creator` | integer |  | Used at design time to define who created the constraint |
| `app:layout_constraintRight_creator` | integer |  | Used at design time to define who created the constraint |
| `app:layout_constraintBottom_creator` | integer |  | Used at design time to define who created the constraint |
| `app:layout_constraintBaseline_creator` | integer |  | Used at design time to define who created the constraint |
| `app:layout_constraintDimensionRatio` | string |  | The ratio between the width and height of the view. Note it only works if one of the dimensions is set to 0dp. |
| `app:layout_constraintHorizontal_weight` | float |  | In a Chain, the amount of weight used to spread available horizontal space if the widget is set to MATCH_CONSTRAINT |
| `app:layout_constraintVertical_weight` | float |  | In a Chain, the amount of weight used to spread available vertical space if the widget is set to MATCH_CONSTRAINT |
| `app:layout_constraintHorizontal_chainStyle` | enum | spread / spread_inside / packed | Set a chain to be packed or not. If true and the widget is the first element of a chain, the chain will not spread, and the bias will affect the position of the chain elements. It will only work if all elements have a set size (i.e. not MATCH_CONSTRAINT) |
| `app:layout_constraintVertical_chainStyle` | enum | spread / spread_inside / packed | Set a chain to be packed or not. If true and the widget is the first element of a chain, the chain will not spread, and the bias will affect the position of the chain elements. It will only work if all elements have a set size (i.e. not MATCH_CONSTRAINT) |
| `app:layout_editor_absoluteX` | dimension |  | ========================= End FadeMove ====================== Used at design time to define to position the view |
| `app:layout_editor_absoluteY` | dimension |  | Used at design time to define to position the view |
| `app:layout_constraintTag` | string |  | Defines the category or group this belongs to. It can be used be helpers or MotionLayout to associate behaviour to views |
| `app:layout_wrapBehaviorInParent` | enum | included / horizontal_only / vertical_only / skipped | controls how a widget is taken in account for the wrap computation of the layout default is included |


#### `ConstraintSet` （123 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:deriveConstraintsFrom` | reference |  |  |
| `app:stateLabels` | string |  |  |
| `app:constraintRotate` | enum | none / right / left / x_right / x_left |  |
| `app:android:orientation` |  |  |  |
| `app:android:id` |  |  |  |
| `app:android:visibility` |  |  | Controls the initial visibility of the view. |
| `app:android:alpha` |  |  | alpha property of the view, as a value between 0 (completely transparent) and 1 (completely opaque). |
| `app:android:elevation` |  |  | base z depth of the view. |
| `app:android:rotation` |  |  | rotation of the view, in degrees. |
| `app:android:rotationX` |  |  | rotation of the view around the x axis, in degrees. |
| `app:android:rotationY` |  |  | rotation of the view around the y axis, in degrees. |
| `app:android:scaleX` |  |  | scale of the view in the x direction. |
| `app:android:scaleY` |  |  | scale of the view in the y direction. |
| `app:pivotAnchor` | reference\|enum | parent | used by to pick the view about which you can pivot default is self |
| `app:android:pivotX` |  |  |  |
| `app:android:pivotY` |  |  |  |
| `app:android:transformPivotX` |  |  | x location of the pivot point around which the view will rotate and scale. This xml attribute sets the pivotX property of the View. |
| `app:android:transformPivotY` |  |  | y location of the pivot point around which the view will rotate and scale. This xml attribute sets the pivotY property of the View. |
| `app:android:translationX` | dimension |  | translation in x of the view. This value is added post-layout to the left property of the view, which is set by its layout. |
| `app:android:translationY` | dimension |  | translation in y of the view. This value is added post-layout to the top property of the view, which is set by its layout. |
| `app:android:translationZ` | dimension |  | translation in z of the view. This value is added to its elevation. |
| `app:android:layout_width` |  |  | Specifies the basic width of the view. This is a required attribute for any view inside of a containing layout manager. Its value may be a dimension (such as "12dip") for a constant width or one of the special constants. |
| `app:android:layout_height` |  |  | Specifies the basic height of the view. This is a required attribute for any view inside of a containing layout manager. Its value may be a dimension (such as "12dip") for a constant height or one of the special constants. |
| `app:android:layout_marginStart` |  |  | Specifies extra space on the start side of this view. This space is outside this view's bounds. Margin values should be positive. |
| `app:android:layout_marginBottom` |  |  | Specifies extra space on the bottom side of this view. This space is outside this view's bounds. Margin values should be positive. |
| `app:android:layout_marginTop` |  |  | Specifies extra space on the top side of this view. This space is outside this view's bounds. Margin values should be positive. |
| `app:android:layout_marginEnd` |  |  | Specifies extra space on the end side of this view. This space is outside this view's bounds. Margin values should be positive. |
| `app:android:layout_marginLeft` |  |  | Specifies extra space on the left side of this view. This space is outside this view's bounds. Margin values should be positive. |
| `app:android:layout_marginRight` |  |  | Specifies extra space on the right side of this view. This space is outside this view's bounds. Margin values should be positive. |
| `app:layout_constraintCircle` | reference |  | handles circular constraints For a circular constraint the view to be relative to. |
| `app:layout_constraintCircleRadius` | dimension |  | For a circular constraint the distance to the related view (center to center). |
| `app:layout_constraintCircleAngle` | float |  | For a circular constraint the angle to the related view (center to center). |
| `app:layout_constraintGuide_begin` | dimension |  | The space from the beginning edge of the parent to this guideline. |
| `app:layout_constraintGuide_end` | dimension |  | The space from the ending edge of the parent to this guideline. |
| `app:layout_constraintGuide_percent` | float |  | The percent of total space from the beginning of the parent to this guideline. (e.g. 0.50 = middle) |
| `app:guidelineUseRtl` | boolean |  | Let a chain helper be rtl or not default is true |
| `app:layout_constraintLeft_toLeftOf` | reference\|enum | parent |  |
| `app:layout_constraintLeft_toRightOf` | reference\|enum | parent | Constrains the left edge of this view to the right edge of the given view ID. |
| `app:layout_constraintRight_toLeftOf` | reference\|enum | parent | Constrains the right edge of this view to the left edge of the given view ID. |
| `app:layout_constraintRight_toRightOf` | reference\|enum | parent | Constrains the right edge of this view to the right edge of the given view ID. |
| `app:layout_constraintTop_toTopOf` | reference\|enum | parent | Constrains the top edge of this view to the top edge of the given view ID. |
| `app:layout_constraintTop_toBottomOf` | reference\|enum | parent | Constrains the top edge of this view to the bottom edge of the given view ID. |
| `app:layout_constraintBottom_toTopOf` | reference\|enum | parent | Constrains the bottom edge of this view to the top edge of the given view ID. |
| `app:layout_constraintBottom_toBottomOf` | reference\|enum | parent | Constrains the bottom edge of this view to the bottom edge of the given view ID. |
| `app:layout_constraintBaseline_toBaselineOf` | reference\|enum | parent | Constrains the baseline of this view to the baseline of the given view ID. |
| `app:layout_constraintBaseline_toTopOf` | reference\|enum | parent | Constrains the baseline of this view to the top of the given view ID. |
| `app:layout_constraintBaseline_toBottomOf` | reference\|enum | parent | Constrains the baseline of this view to the bottom of the given view ID. |
| `app:layout_constraintStart_toEndOf` | reference\|enum | parent | Constrains the start edge of this view to the end edge of the given view ID. |
| `app:layout_constraintStart_toStartOf` | reference\|enum | parent | Constrains the start edge of this view to the start edge of the given view ID. |
| `app:layout_constraintEnd_toStartOf` | reference\|enum | parent | Constrains the end edge of this view to the start edge of the given view ID. |
| `app:layout_constraintEnd_toEndOf` | reference\|enum | parent | Constrains the end edge of this view to the end edge of the given view ID. |
| `app:layout_goneMarginLeft` | dimension |  | the left margin value to be used when connected to an object that is GONE |
| `app:layout_goneMarginTop` | dimension |  | the top margin value to be used when connected to an object that is GONE |
| `app:layout_goneMarginRight` | dimension |  | the right margin value to be used when connected to an object that is GONE |
| `app:layout_goneMarginBottom` | dimension |  | the bottom margin value to be used when connected to an object that is GONE |
| `app:layout_goneMarginStart` | dimension |  | the start margin value to be used when connected to an object that is GONE |
| `app:layout_goneMarginEnd` | dimension |  | the end margin value to be used when connected to an object that is GONE |
| `app:layout_goneMarginBaseline` | dimension |  | the gone baseline margin to a target |
| `app:layout_marginBaseline` | dimension |  | the baseline margin to a target |
| `app:layout_constrainedWidth` | boolean |  | explicitly enforces constraints in case of WRAP for width. |
| `app:layout_constrainedHeight` | boolean |  | explicitly enforces constraints in case of WRAP for height. |
| `app:layout_constraintHorizontal_bias` | float |  | Fraction of excess space to distribute on the left when constrained on left & right edges (e.g. .5 = middle) |
| `app:layout_constraintVertical_bias` | float |  | Fraction of excess space to distribute on the top when constrained on top & bottom edges (e.g. .5 = middle) |
| `app:layout_constraintWidth_default` | enum | spread / wrap / percent | Specify the style of match constraint |
| `app:layout_constraintHeight_default` | enum | spread / wrap / percent | Specify the style of match constraint |
| `app:layout_constraintWidth_min` | dimension\|enum | wrap |  |
| `app:layout_constraintWidth_max` | dimension\|enum | wrap |  |
| `app:layout_constraintWidth_percent` | float |  |  |
| `app:layout_constraintHeight_min` | dimension\|enum | wrap |  |
| `app:layout_constraintHeight_max` | dimension\|enum | wrap |  |
| `app:layout_constraintHeight_percent` | float |  |  |
| `app:layout_constraintLeft_creator` | integer |  | Used at design time to define who created the constraint |
| `app:layout_constraintTop_creator` | integer |  | Used at design time to define who created the constraint |
| `app:layout_constraintRight_creator` | integer |  | Used at design time to define who created the constraint |
| `app:layout_constraintBottom_creator` | integer |  | Used at design time to define who created the constraint |
| `app:layout_constraintBaseline_creator` | integer |  | Used at design time to define who created the constraint |
| `app:layout_constraintDimensionRatio` | string |  | The ratio between the width and height of the view. Note it only works if one of the dimensions is set to 0dp. |
| `app:layout_constraintHorizontal_weight` | float |  | In a Chain, the amount of weight used to spread available horizontal space if the widget is set to MATCH_CONSTRAINT |
| `app:layout_constraintVertical_weight` | float |  | In a Chain, the amount of weight used to spread available vertical space if the widget is set to MATCH_CONSTRAINT |
| `app:layout_constraintHorizontal_chainStyle` | enum | spread / spread_inside / packed | Set a chain to be packed or not. If true and the widget is the first element of a chain, the chain will not spread, and the bias will affect the position of the chain elements. It will only work if all elements have a set size (i.e. not MATCH_CONSTRAINT) |
| `app:layout_constraintVertical_chainStyle` | enum | spread / spread_inside / packed | Set a chain to be packed or not. If true and the widget is the first element of a chain, the chain will not spread, and the bias will affect the position of the chain elements. It will only work if all elements have a set size (i.e. not MATCH_CONSTRAINT) |
| `app:layout_editor_absoluteX` | dimension |  | ========================= End FadeMove ====================== Used at design time to define to position the view |
| `app:layout_editor_absoluteY` | dimension |  | Used at design time to define to position the view |
| `app:layout_wrapBehaviorInParent` | enum | included / horizontal_only / vertical_only / skipped | controls how a widget is taken in account for the wrap computation of the layout default is included |
| `app:barrierDirection` | enum | left / right / top / bottom / start / end | Indicate the type of barrier |
| `app:constraint_referenced_ids` | string |  | the ides used in helpers |
| `app:constraint_referenced_tags` | string |  | the to match tags set using layout_constraintTag used in helpers |
| `app:barrierMargin` | dimension |  |  |
| `app:android:maxHeight` |  |  |  |
| `app:android:maxWidth` |  |  |  |
| `app:android:minHeight` |  |  |  |
| `app:android:minWidth` |  |  |  |
| `app:barrierAllowsGoneWidgets` | boolean |  |  |
| `app:chainUseRtl` | boolean |  | Let a chain helper be rtl or not |
| `app:flow_horizontalStyle` | enum | spread / spread_inside / packed | =============================== Start Flow =============================== set the style for how Flow layout its elements |
| `app:flow_verticalStyle` | enum | spread / spread_inside / packed |  |
| `app:flow_verticalAlign` | enum | top / bottom / center / baseline |  |
| `app:flow_horizontalAlign` | enum | start / end / center |  |
| `app:flow_verticalBias` | float |  | set the bias used by Flow for its elements |
| `app:flow_horizontalBias` | float |  |  |
| `app:flow_wrapMode` | enum | none / chain / aligned / chain2 | define how Flow deal with wrapping elements |
| `app:flow_maxElementsWrap` | integer |  | if defined, wrap after max elements |
| `app:flow_horizontalGap` | dimension |  | gap between elements |
| `app:flow_verticalGap` | dimension |  |  |
| `app:flow_firstHorizontalStyle` | enum | spread / spread_inside / packed |  |
| `app:flow_firstVerticalStyle` | enum | spread / spread_inside / packed |  |
| `app:flow_firstHorizontalBias` | float |  |  |
| `app:flow_firstVerticalBias` | float |  | set the bias used by Flow for the first chain |
| `app:flow_lastHorizontalStyle` | enum | spread / spread_inside / packed |  |
| `app:flow_lastVerticalStyle` | enum | spread / spread_inside / packed |  |
| `app:flow_lastHorizontalBias` | float |  |  |
| `app:flow_lastVerticalBias` | float |  | set the bias used by Flow for the last chain |
| `app:animateRelativeTo` | reference |  |  |
| `app:animateCircleAngleTo` | enum | bestChoice / closest / clockwise / antiClockwise / constraint |  |
| `app:transitionEasing` | string\|enum | standard / accelerate / decelerate / linear | Frame Interpolation provide a per key view time interpolation capability This supports linear (default) of cubic-bezier cubic-bezier is of the form cubic-bezier(float,float,float,float) where argument are x1,y1,x2,y2 representing the control on a cubic from 0,0 to 1,1 STANDARD = "cubic(0.4, 0.0, 0.2, 1)"; ACCELERATE = "cubic(0.4, 0.0, 1, 1)"; DECELERATE = "cubic(0.0, 0.0, 0.2, 1)"; |
| `app:pathMotionArc` | enum | none / startVertical / startHorizontal / flip / below / above |  |
| `app:polarRelativeTo` | reference |  |  |
| `app:transitionPathRotate` | float |  | Rotate the view along the path it is taking if set defines the angle the view will be rotate relative to the path. This is applied before rotation |
| `app:motionStagger` | float |  | Defines the relative ordering of one view to another for purpose of staggering |
| `app:quantizeMotionSteps` | integer |  |  |
| `app:drawPath` | enum | none / path / pathRelative / deltaRelative / asConfigured / rectangles |  |
| `app:motionProgress` | float |  | calls setProgress(float) on the view if the method exist |
| `app:layout_constraintTag` | string |  | Defines the category or group this belongs to. It can be used be helpers or MotionLayout to associate behaviour to views |


#### `Constraint` （124 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:android:orientation` |  |  |  |
| `app:android:id` |  |  |  |
| `app:android:visibility` |  |  | Controls the initial visibility of the view. |
| `app:visibilityMode` | enum | normal / ignore | Tell ConstraintSet and MotionLayout to ignore the visibility of a view |
| `app:android:alpha` |  |  | alpha property of the view, as a value between 0 (completely transparent) and 1 (completely opaque). |
| `app:android:elevation` |  |  | base z depth of the view. |
| `app:android:rotation` |  |  | rotation of the view, in degrees. |
| `app:android:rotationX` |  |  | rotation of the view around the x axis, in degrees. |
| `app:android:rotationY` |  |  | rotation of the view around the y axis, in degrees. |
| `app:android:scaleX` |  |  | scale of the view in the x direction. |
| `app:android:scaleY` |  |  | scale of the view in the y direction. |
| `app:pivotAnchor` | reference\|enum | parent | used by to pick the view about which you can pivot default is self |
| `app:android:transformPivotX` |  |  | x location of the pivot point around which the view will rotate and scale. This xml attribute sets the pivotX property of the View. |
| `app:android:transformPivotY` |  |  | y location of the pivot point around which the view will rotate and scale. This xml attribute sets the pivotY property of the View. |
| `app:transformPivotTarget` | reference |  |  |
| `app:android:translationX` | dimension |  | translation in x of the view. This value is added post-layout to the left property of the view, which is set by its layout. |
| `app:android:translationY` | dimension |  | translation in y of the view. This value is added post-layout to the top property of the view, which is set by its layout. |
| `app:android:translationZ` | dimension |  | translation in z of the view. This value is added to its elevation. |
| `app:android:layout_width` |  |  | Specifies the basic width of the view. This is a required attribute for any view inside of a containing layout manager. Its value may be a dimension (such as "12dip") for a constant width or one of the special constants. |
| `app:android:layout_height` |  |  | Specifies the basic height of the view. This is a required attribute for any view inside of a containing layout manager. Its value may be a dimension (such as "12dip") for a constant height or one of the special constants. |
| `app:layout_constraintWidth` | dimension\|enum\|string | match_parent / wrap_content / match_constraint / wrap_content_constrained | allows to specify horizontal dimension constraints in a more expressive way |
| `app:layout_constraintHeight` | dimension\|enum\|string | match_parent / wrap_content / match_constraint / wrap_content_constrained | allows to specify vertical dimension constraints in a more expressive way |
| `app:android:layout_marginStart` |  |  | Specifies extra space on the start side of this view. This space is outside this view's bounds. Margin values should be positive. |
| `app:android:layout_marginBottom` |  |  | Specifies extra space on the bottom side of this view. This space is outside this view's bounds. Margin values should be positive. |
| `app:android:layout_marginTop` |  |  | Specifies extra space on the top side of this view. This space is outside this view's bounds. Margin values should be positive. |
| `app:android:layout_marginEnd` |  |  | Specifies extra space on the end side of this view. This space is outside this view's bounds. Margin values should be positive. |
| `app:android:layout_marginLeft` |  |  | Specifies extra space on the left side of this view. This space is outside this view's bounds. Margin values should be positive. |
| `app:android:layout_marginRight` |  |  | Specifies extra space on the right side of this view. This space is outside this view's bounds. Margin values should be positive. |
| `app:layout_constraintCircle` | reference |  | handles circular constraints For a circular constraint the view to be relative to. |
| `app:layout_constraintCircleRadius` | dimension |  | For a circular constraint the distance to the related view (center to center). |
| `app:layout_constraintCircleAngle` | float |  | For a circular constraint the angle to the related view (center to center). |
| `app:layout_constraintGuide_begin` | dimension |  | The space from the beginning edge of the parent to this guideline. |
| `app:layout_constraintGuide_end` | dimension |  | The space from the ending edge of the parent to this guideline. |
| `app:layout_constraintGuide_percent` | float |  | The percent of total space from the beginning of the parent to this guideline. (e.g. 0.50 = middle) |
| `app:guidelineUseRtl` | boolean |  | Let a chain helper be rtl or not default is true |
| `app:layout_constraintLeft_toLeftOf` | reference\|enum | parent |  |
| `app:layout_constraintLeft_toRightOf` | reference\|enum | parent | Constrains the left edge of this view to the right edge of the given view ID. |
| `app:layout_constraintRight_toLeftOf` | reference\|enum | parent | Constrains the right edge of this view to the left edge of the given view ID. |
| `app:layout_constraintRight_toRightOf` | reference\|enum | parent | Constrains the right edge of this view to the right edge of the given view ID. |
| `app:layout_constraintTop_toTopOf` | reference\|enum | parent | Constrains the top edge of this view to the top edge of the given view ID. |
| `app:layout_constraintTop_toBottomOf` | reference\|enum | parent | Constrains the top edge of this view to the bottom edge of the given view ID. |
| `app:layout_constraintBottom_toTopOf` | reference\|enum | parent | Constrains the bottom edge of this view to the top edge of the given view ID. |
| `app:layout_constraintBottom_toBottomOf` | reference\|enum | parent | Constrains the bottom edge of this view to the bottom edge of the given view ID. |
| `app:layout_constraintBaseline_toBaselineOf` | reference\|enum | parent | Constrains the baseline of this view to the baseline of the given view ID. |
| `app:layout_constraintBaseline_toTopOf` | reference\|enum | parent | Constrains the baseline of this view to the top of the given view ID. |
| `app:layout_constraintBaseline_toBottomOf` | reference\|enum | parent | Constrains the baseline of this view to the bottom of the given view ID. |
| `app:layout_constraintStart_toEndOf` | reference\|enum | parent | Constrains the start edge of this view to the end edge of the given view ID. |
| `app:layout_constraintStart_toStartOf` | reference\|enum | parent | Constrains the start edge of this view to the start edge of the given view ID. |
| `app:layout_constraintEnd_toStartOf` | reference\|enum | parent | Constrains the end edge of this view to the start edge of the given view ID. |
| `app:layout_constraintEnd_toEndOf` | reference\|enum | parent | Constrains the end edge of this view to the end edge of the given view ID. |
| `app:layout_goneMarginLeft` | dimension |  | the left margin value to be used when connected to an object that is GONE |
| `app:layout_goneMarginTop` | dimension |  | the top margin value to be used when connected to an object that is GONE |
| `app:layout_goneMarginRight` | dimension |  | the right margin value to be used when connected to an object that is GONE |
| `app:layout_goneMarginBottom` | dimension |  | the bottom margin value to be used when connected to an object that is GONE |
| `app:layout_goneMarginStart` | dimension |  | the start margin value to be used when connected to an object that is GONE |
| `app:layout_goneMarginEnd` | dimension |  | the end margin value to be used when connected to an object that is GONE |
| `app:layout_goneMarginBaseline` | dimension |  | the gone baseline margin to a target |
| `app:layout_marginBaseline` | dimension |  | the baseline margin to a target |
| `app:layout_constrainedWidth` | boolean |  | explicitly enforces constraints in case of WRAP for width. |
| `app:layout_constrainedHeight` | boolean |  | explicitly enforces constraints in case of WRAP for height. |
| `app:layout_constraintHorizontal_bias` | float |  | Fraction of excess space to distribute on the left when constrained on left & right edges (e.g. .5 = middle) |
| `app:layout_constraintVertical_bias` | float |  | Fraction of excess space to distribute on the top when constrained on top & bottom edges (e.g. .5 = middle) |
| `app:layout_constraintWidth_default` | enum | spread / wrap / percent | Specify the style of match constraint |
| `app:layout_constraintHeight_default` | enum | spread / wrap / percent | Specify the style of match constraint |
| `app:layout_constraintWidth_min` | dimension\|enum | wrap |  |
| `app:layout_constraintWidth_max` | dimension\|enum | wrap |  |
| `app:layout_constraintWidth_percent` | float |  |  |
| `app:layout_constraintHeight_min` | dimension\|enum | wrap |  |
| `app:layout_constraintHeight_max` | dimension\|enum | wrap |  |
| `app:layout_constraintHeight_percent` | float |  |  |
| `app:layout_constraintLeft_creator` | integer |  | Used at design time to define who created the constraint |
| `app:layout_constraintTop_creator` | integer |  | Used at design time to define who created the constraint |
| `app:layout_constraintRight_creator` | integer |  | Used at design time to define who created the constraint |
| `app:layout_constraintBottom_creator` | integer |  | Used at design time to define who created the constraint |
| `app:layout_constraintBaseline_creator` | integer |  | Used at design time to define who created the constraint |
| `app:layout_constraintDimensionRatio` | string |  | The ratio between the width and height of the view. Note it only works if one of the dimensions is set to 0dp. |
| `app:layout_constraintHorizontal_weight` | float |  | In a Chain, the amount of weight used to spread available horizontal space if the widget is set to MATCH_CONSTRAINT |
| `app:layout_constraintVertical_weight` | float |  | In a Chain, the amount of weight used to spread available vertical space if the widget is set to MATCH_CONSTRAINT |
| `app:layout_constraintHorizontal_chainStyle` | enum | spread / spread_inside / packed | Set a chain to be packed or not. If true and the widget is the first element of a chain, the chain will not spread, and the bias will affect the position of the chain elements. It will only work if all elements have a set size (i.e. not MATCH_CONSTRAINT) |
| `app:layout_constraintVertical_chainStyle` | enum | spread / spread_inside / packed | Set a chain to be packed or not. If true and the widget is the first element of a chain, the chain will not spread, and the bias will affect the position of the chain elements. It will only work if all elements have a set size (i.e. not MATCH_CONSTRAINT) |
| `app:layout_editor_absoluteX` | dimension |  | ========================= End FadeMove ====================== Used at design time to define to position the view |
| `app:layout_editor_absoluteY` | dimension |  | Used at design time to define to position the view |
| `app:layout_wrapBehaviorInParent` | enum | included / horizontal_only / vertical_only / skipped | controls how a widget is taken in account for the wrap computation of the layout default is included |
| `app:barrierDirection` | enum | left / right / top / bottom / start / end | Indicate the type of barrier |
| `app:barrierMargin` | dimension |  |  |
| `app:constraint_referenced_ids` | string |  | the ides used in helpers |
| `app:constraint_referenced_tags` | string |  | the to match tags set using layout_constraintTag used in helpers |
| `app:android:maxHeight` |  |  |  |
| `app:android:maxWidth` |  |  |  |
| `app:android:minHeight` |  |  |  |
| `app:android:minWidth` |  |  |  |
| `app:barrierAllowsGoneWidgets` | boolean |  |  |
| `app:chainUseRtl` | boolean |  | Let a chain helper be rtl or not |
| `app:flow_horizontalStyle` | enum | spread / spread_inside / packed | =============================== Start Flow =============================== set the style for how Flow layout its elements |
| `app:flow_verticalStyle` | enum | spread / spread_inside / packed |  |
| `app:flow_verticalAlign` | enum | top / bottom / center / baseline |  |
| `app:flow_horizontalAlign` | enum | start / end / center |  |
| `app:flow_verticalBias` | float |  | set the bias used by Flow for its elements |
| `app:flow_horizontalBias` | float |  |  |
| `app:flow_wrapMode` | enum | none / chain / aligned / chain2 | define how Flow deal with wrapping elements |
| `app:flow_maxElementsWrap` | integer |  | if defined, wrap after max elements |
| `app:flow_horizontalGap` | dimension |  | gap between elements |
| `app:flow_verticalGap` | dimension |  |  |
| `app:flow_firstHorizontalStyle` | enum | spread / spread_inside / packed |  |
| `app:flow_firstVerticalStyle` | enum | spread / spread_inside / packed |  |
| `app:flow_firstHorizontalBias` | float |  |  |
| `app:flow_firstVerticalBias` | float |  | set the bias used by Flow for the first chain |
| `app:flow_lastHorizontalStyle` | enum | spread / spread_inside / packed |  |
| `app:flow_lastVerticalStyle` | enum | spread / spread_inside / packed |  |
| `app:flow_lastHorizontalBias` | float |  |  |
| `app:flow_lastVerticalBias` | float |  | set the bias used by Flow for the last chain |
| `app:animateRelativeTo` | reference |  |  |
| `app:animateCircleAngleTo` | enum | bestChoice / closest / clockwise / antiClockwise / constraint |  |
| `app:transitionEasing` | string\|enum | standard / accelerate / decelerate / linear | Frame Interpolation provide a per key view time interpolation capability This supports linear (default) of cubic-bezier cubic-bezier is of the form cubic-bezier(float,float,float,float) where argument are x1,y1,x2,y2 representing the control on a cubic from 0,0 to 1,1 STANDARD = "cubic(0.4, 0.0, 0.2, 1)"; ACCELERATE = "cubic(0.4, 0.0, 1, 1)"; DECELERATE = "cubic(0.0, 0.0, 0.2, 1)"; |
| `app:pathMotionArc` | enum | none / startVertical / startHorizontal / flip / below / above |  |
| `app:polarRelativeTo` | reference |  |  |
| `app:transitionPathRotate` | float |  | Rotate the view along the path it is taking if set defines the angle the view will be rotate relative to the path. This is applied before rotation |
| `app:drawPath` | enum | none / path / pathRelative / deltaRelative / asConfigured / rectangles |  |
| `app:motionProgress` | float |  | calls setProgress(float) on the view if the method exist |
| `app:layout_constraintTag` | string |  | Defines the category or group this belongs to. It can be used be helpers or MotionLayout to associate behaviour to views |
| `app:motionStagger` | float |  | Defines the relative ordering of one view to another for purpose of staggering |
| `app:quantizeMotionSteps` | integer |  |  |
| `app:quantizeMotionPhase` | float |  |  |
| `app:quantizeMotionInterpolator` | string\|reference\|enum | easeInOut / easeIn / easeOut / linear / bounce / overshoot |  |


#### `ConstraintOverride` （108 个）


This is used in ConstraintSet to allow a more compact expression of changes to the original Only changes need be defined. It does not support layout_constraint*_to* attributes


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:android:orientation` |  |  |  |
| `app:android:id` |  |  |  |
| `app:motionTarget` | reference\|string |  |  |
| `app:android:visibility` |  |  | Controls the initial visibility of the view. |
| `app:visibilityMode` | enum | normal / ignore | Tell ConstraintSet and MotionLayout to ignore the visibility of a view |
| `app:android:alpha` |  |  | alpha property of the view, as a value between 0 (completely transparent) and 1 (completely opaque). |
| `app:android:elevation` |  |  | base z depth of the view. |
| `app:android:rotation` |  |  | rotation of the view, in degrees. |
| `app:android:rotationX` |  |  | rotation of the view around the x axis, in degrees. |
| `app:android:rotationY` |  |  | rotation of the view around the y axis, in degrees. |
| `app:android:scaleX` |  |  | scale of the view in the x direction. |
| `app:android:scaleY` |  |  | scale of the view in the y direction. |
| `app:pivotAnchor` | reference\|enum | parent | used by to pick the view about which you can pivot default is self |
| `app:android:transformPivotX` |  |  | x location of the pivot point around which the view will rotate and scale. This xml attribute sets the pivotX property of the View. |
| `app:android:transformPivotY` |  |  | y location of the pivot point around which the view will rotate and scale. This xml attribute sets the pivotY property of the View. |
| `app:transformPivotTarget` | reference |  |  |
| `app:android:translationX` | dimension |  | translation in x of the view. This value is added post-layout to the left property of the view, which is set by its layout. |
| `app:android:translationY` | dimension |  | translation in y of the view. This value is added post-layout to the top property of the view, which is set by its layout. |
| `app:android:translationZ` | dimension |  | translation in z of the view. This value is added to its elevation. |
| `app:android:layout_width` |  |  | Specifies the basic width of the view. This is a required attribute for any view inside of a containing layout manager. Its value may be a dimension (such as "12dip") for a constant width or one of the special constants. |
| `app:android:layout_height` |  |  | Specifies the basic height of the view. This is a required attribute for any view inside of a containing layout manager. Its value may be a dimension (such as "12dip") for a constant height or one of the special constants. |
| `app:layout_constraintWidth` | dimension\|enum\|string | match_parent / wrap_content / match_constraint / wrap_content_constrained | allows to specify horizontal dimension constraints in a more expressive way |
| `app:layout_constraintHeight` | dimension\|enum\|string | match_parent / wrap_content / match_constraint / wrap_content_constrained | allows to specify vertical dimension constraints in a more expressive way |
| `app:android:layout_marginStart` |  |  | Specifies extra space on the start side of this view. This space is outside this view's bounds. Margin values should be positive. |
| `app:android:layout_marginBottom` |  |  | Specifies extra space on the bottom side of this view. This space is outside this view's bounds. Margin values should be positive. |
| `app:android:layout_marginTop` |  |  | Specifies extra space on the top side of this view. This space is outside this view's bounds. Margin values should be positive. |
| `app:android:layout_marginEnd` |  |  | Specifies extra space on the end side of this view. This space is outside this view's bounds. Margin values should be positive. |
| `app:android:layout_marginLeft` |  |  | Specifies extra space on the left side of this view. This space is outside this view's bounds. Margin values should be positive. |
| `app:android:layout_marginRight` |  |  | Specifies extra space on the right side of this view. This space is outside this view's bounds. Margin values should be positive. |
| `app:layout_constraintCircleRadius` | dimension |  | For a circular constraint the distance to the related view (center to center). |
| `app:layout_constraintCircleAngle` | float |  | For a circular constraint the angle to the related view (center to center). |
| `app:layout_constraintGuide_begin` | dimension |  | The space from the beginning edge of the parent to this guideline. |
| `app:layout_constraintGuide_end` | dimension |  | The space from the ending edge of the parent to this guideline. |
| `app:layout_constraintGuide_percent` | float |  | The percent of total space from the beginning of the parent to this guideline. (e.g. 0.50 = middle) |
| `app:guidelineUseRtl` | boolean |  | Let a chain helper be rtl or not default is true |
| `app:layout_goneMarginLeft` | dimension |  | the left margin value to be used when connected to an object that is GONE |
| `app:layout_goneMarginTop` | dimension |  | the top margin value to be used when connected to an object that is GONE |
| `app:layout_goneMarginRight` | dimension |  | the right margin value to be used when connected to an object that is GONE |
| `app:layout_goneMarginBottom` | dimension |  | the bottom margin value to be used when connected to an object that is GONE |
| `app:layout_goneMarginStart` | dimension |  | the start margin value to be used when connected to an object that is GONE |
| `app:layout_goneMarginEnd` | dimension |  | the end margin value to be used when connected to an object that is GONE |
| `app:layout_goneMarginBaseline` | dimension |  | the gone baseline margin to a target |
| `app:layout_marginBaseline` | dimension |  | the baseline margin to a target |
| `app:layout_constrainedWidth` | boolean |  | explicitly enforces constraints in case of WRAP for width. |
| `app:layout_constrainedHeight` | boolean |  | explicitly enforces constraints in case of WRAP for height. |
| `app:layout_constraintHorizontal_bias` | float |  | Fraction of excess space to distribute on the left when constrained on left & right edges (e.g. .5 = middle) |
| `app:layout_constraintVertical_bias` | float |  | Fraction of excess space to distribute on the top when constrained on top & bottom edges (e.g. .5 = middle) |
| `app:layout_constraintWidth_default` | enum | spread / wrap / percent | Specify the style of match constraint |
| `app:layout_constraintHeight_default` | enum | spread / wrap / percent | Specify the style of match constraint |
| `app:layout_constraintWidth_min` | dimension\|enum | wrap |  |
| `app:layout_constraintWidth_max` | dimension\|enum | wrap |  |
| `app:layout_constraintWidth_percent` | float |  |  |
| `app:layout_constraintHeight_min` | dimension\|enum | wrap |  |
| `app:layout_constraintHeight_max` | dimension\|enum | wrap |  |
| `app:layout_constraintHeight_percent` | float |  |  |
| `app:layout_constraintLeft_creator` | integer |  | Used at design time to define who created the constraint |
| `app:layout_constraintTop_creator` | integer |  | Used at design time to define who created the constraint |
| `app:layout_constraintRight_creator` | integer |  | Used at design time to define who created the constraint |
| `app:layout_constraintBottom_creator` | integer |  | Used at design time to define who created the constraint |
| `app:layout_constraintBaseline_creator` | integer |  | Used at design time to define who created the constraint |
| `app:layout_constraintDimensionRatio` | string |  | The ratio between the width and height of the view. Note it only works if one of the dimensions is set to 0dp. |
| `app:layout_constraintHorizontal_weight` | float |  | In a Chain, the amount of weight used to spread available horizontal space if the widget is set to MATCH_CONSTRAINT |
| `app:layout_constraintVertical_weight` | float |  | In a Chain, the amount of weight used to spread available vertical space if the widget is set to MATCH_CONSTRAINT |
| `app:layout_constraintHorizontal_chainStyle` | enum | spread / spread_inside / packed | Set a chain to be packed or not. If true and the widget is the first element of a chain, the chain will not spread, and the bias will affect the position of the chain elements. It will only work if all elements have a set size (i.e. not MATCH_CONSTRAINT) |
| `app:layout_constraintVertical_chainStyle` | enum | spread / spread_inside / packed | Set a chain to be packed or not. If true and the widget is the first element of a chain, the chain will not spread, and the bias will affect the position of the chain elements. It will only work if all elements have a set size (i.e. not MATCH_CONSTRAINT) |
| `app:layout_editor_absoluteX` | dimension |  | ========================= End FadeMove ====================== Used at design time to define to position the view |
| `app:layout_editor_absoluteY` | dimension |  | Used at design time to define to position the view |
| `app:layout_wrapBehaviorInParent` | enum | included / horizontal_only / vertical_only / skipped | controls how a widget is taken in account for the wrap computation of the layout default is included |
| `app:barrierDirection` | enum | left / right / top / bottom / start / end | Indicate the type of barrier |
| `app:barrierMargin` | dimension |  |  |
| `app:constraint_referenced_ids` | string |  | the ides used in helpers |
| `app:android:maxHeight` |  |  |  |
| `app:android:maxWidth` |  |  |  |
| `app:android:minHeight` |  |  |  |
| `app:android:minWidth` |  |  |  |
| `app:barrierAllowsGoneWidgets` | boolean |  |  |
| `app:chainUseRtl` | boolean |  | Let a chain helper be rtl or not |
| `app:flow_horizontalStyle` | enum | spread / spread_inside / packed | =============================== Start Flow =============================== set the style for how Flow layout its elements |
| `app:flow_verticalStyle` | enum | spread / spread_inside / packed |  |
| `app:flow_verticalAlign` | enum | top / bottom / center / baseline |  |
| `app:flow_horizontalAlign` | enum | start / end / center |  |
| `app:flow_verticalBias` | float |  | set the bias used by Flow for its elements |
| `app:flow_horizontalBias` | float |  |  |
| `app:flow_wrapMode` | enum | none / chain / aligned / chain2 | define how Flow deal with wrapping elements |
| `app:flow_maxElementsWrap` | integer |  | if defined, wrap after max elements |
| `app:flow_horizontalGap` | dimension |  | gap between elements |
| `app:flow_verticalGap` | dimension |  |  |
| `app:flow_firstHorizontalStyle` | enum | spread / spread_inside / packed |  |
| `app:flow_firstVerticalStyle` | enum | spread / spread_inside / packed |  |
| `app:flow_firstHorizontalBias` | float |  |  |
| `app:flow_firstVerticalBias` | float |  | set the bias used by Flow for the first chain |
| `app:flow_lastHorizontalStyle` | enum | spread / spread_inside / packed |  |
| `app:flow_lastVerticalStyle` | enum | spread / spread_inside / packed |  |
| `app:flow_lastHorizontalBias` | float |  |  |
| `app:flow_lastVerticalBias` | float |  | set the bias used by Flow for the last chain |
| `app:animateRelativeTo` | reference |  |  |
| `app:animateCircleAngleTo` | enum | bestChoice / closest / clockwise / antiClockwise / constraint |  |
| `app:transitionEasing` | string\|enum | standard / accelerate / decelerate / linear | Frame Interpolation provide a per key view time interpolation capability This supports linear (default) of cubic-bezier cubic-bezier is of the form cubic-bezier(float,float,float,float) where argument are x1,y1,x2,y2 representing the control on a cubic from 0,0 to 1,1 STANDARD = "cubic(0.4, 0.0, 0.2, 1)"; ACCELERATE = "cubic(0.4, 0.0, 1, 1)"; DECELERATE = "cubic(0.0, 0.0, 0.2, 1)"; |
| `app:pathMotionArc` | enum | none / startVertical / startHorizontal / flip / below / above |  |
| `app:polarRelativeTo` | reference |  |  |
| `app:transitionPathRotate` | float |  | Rotate the view along the path it is taking if set defines the angle the view will be rotate relative to the path. This is applied before rotation |
| `app:drawPath` | enum | none / path / pathRelative / deltaRelative / asConfigured / rectangles |  |
| `app:motionProgress` | float |  | calls setProgress(float) on the view if the method exist |
| `app:layout_constraintTag` | string |  | Defines the category or group this belongs to. It can be used be helpers or MotionLayout to associate behaviour to views |
| `app:motionStagger` | float |  | Defines the relative ordering of one view to another for purpose of staggering |
| `app:quantizeMotionSteps` | integer |  |  |
| `app:quantizeMotionPhase` | float |  |  |
| `app:quantizeMotionInterpolator` | string\|reference\|enum | easeInOut / easeIn / easeOut / linear / bounce / overshoot |  |


#### `Transition` （11 个）


============== Transition ==============


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:android:id` |  |  |  |
| `app:constraintSetStart` | reference |  |  |
| `app:constraintSetEnd` | reference |  |  |
| `app:transitionDisable` | boolean |  |  |
| `app:layoutDuringTransition` | enum | ignoreRequest / honorRequest / callMeasure |  |
| `app:pathMotionArc` | enum | none / startVertical / startHorizontal / flip / below / above |  |
| `app:autoTransition` | enum | none / jumpToStart / jumpToEnd / animateToStart / animateToEnd |  |
| `app:motionInterpolator` | string\|reference\|enum | easeInOut / easeIn / easeOut / linear / bounce / overshoot / anticipate |  |
| `app:duration` | integer |  |  |
| `app:staggered` | float |  |  |
| `app:transitionFlags` | flag | none / beginOnFirstDraw / disableIntraAutoTransition / onInterceptTouchReturnSwipe |  |


#### `MotionScene` （2 个）


============== Transition ==============


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:defaultDuration` | integer |  |  |
| `app:layoutDuringTransition` | enum | ignoreRequest / honorRequest / callMeasure |  |


#### `MotionLayout` （6 个）


============== MotionLayout ==============


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:layoutDescription` | reference |  | Use a constraintResize XML or MotionScene XML. |
| `app:currentState` | reference |  |  |
| `app:motionProgress` | float |  | calls setProgress(float) on the view if the method exist |
| `app:applyMotionScene` | boolean |  |  |
| `app:showPaths` | boolean |  |  |
| `app:motionDebug` | enum | NO_DEBUG / SHOW_PROGRESS / SHOW_PATH / SHOW_ALL |  |


#### `OnSwipe` （19 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:dragScale` | float |  |  |
| `app:dragThreshold` | float |  |  |
| `app:autoCompleteMode` | enum | continuousVelocity / spring |  |
| `app:maxVelocity` | float |  |  |
| `app:maxAcceleration` | float |  |  |
| `app:springMass` | float |  |  |
| `app:springStiffness` | float |  |  |
| `app:springDamping` | float |  |  |
| `app:springStopThreshold` | float |  |  |
| `app:springBoundary` | flags | overshoot / bounceStart / bounceEnd / bounceBoth |  |
| `app:dragDirection` | enum | dragUp / dragDown / dragLeft / dragRight / dragStart / dragEnd / dragClockwise / dragAnticlockwise | ============== TouchResponse ============== |
| `app:touchAnchorId` | reference |  |  |
| `app:touchAnchorSide` | enum | top / left / right / bottom / middle / start / end |  |
| `app:rotationCenterId` | reference |  |  |
| `app:touchRegionId` | reference |  |  |
| `app:limitBoundsTo` | reference |  |  |
| `app:nestedScrollFlags` | flags | none / disablePostScroll / disableScroll / supportScrollUp |  |
| `app:moveWhenScrollAtTop` | boolean |  |  |
| `app:onTouchUp` | enum | autoComplete / autoCompleteToStart / autoCompleteToEnd / stop / decelerate / decelerateAndComplete / neverCompleteToStart / neverCompleteToEnd |  |


#### `OnClick` （2 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:targetId` | reference |  |  |
| `app:clickAction` | flag | toggle / transitionToEnd / transitionToStart / jumpToEnd / jumpToStart |  |


#### `KeyAttribute` （19 个）


defines interpolation of attributes affecting the look of the view and custom attributes


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:framePosition` | integer |  | frame position is an integer from 0 to 100 |
| `app:motionTarget` | reference\|string |  |  |
| `app:transitionEasing` | string\|enum | standard / accelerate / decelerate / linear | Frame Interpolation provide a per key view time interpolation capability This supports linear (default) of cubic-bezier cubic-bezier is of the form cubic-bezier(float,float,float,float) where argument are x1,y1,x2,y2 representing the control on a cubic from 0,0 to 1,1 STANDARD = "cubic(0.4, 0.0, 0.2, 1)"; ACCELERATE = "cubic(0.4, 0.0, 1, 1)"; DECELERATE = "cubic(0.0, 0.0, 0.2, 1)"; |
| `app:curveFit` | enum | spline / linear |  |
| `app:motionProgress` | float |  | calls setProgress(float) on the view if the method exist |
| `app:android:alpha` |  |  | alpha property of the view, as a value between 0 (completely transparent) and 1 (completely opaque). |
| `app:android:elevation` |  |  | base z depth of the view. |
| `app:android:rotation` |  |  | rotation of the view, in degrees. |
| `app:android:rotationX` |  |  | rotation of the view around the x axis, in degrees. |
| `app:android:rotationY` |  |  | rotation of the view around the y axis, in degrees. |
| `app:android:transformPivotX` |  |  | x location of the pivot point around which the view will rotate and scale. This xml attribute sets the pivotX property of the View. |
| `app:android:transformPivotY` |  |  | y location of the pivot point around which the view will rotate and scale. This xml attribute sets the pivotY property of the View. |
| `app:transformPivotTarget` | reference |  |  |
| `app:transitionPathRotate` | float |  | Rotate the view along the path it is taking if set defines the angle the view will be rotate relative to the path. This is applied before rotation |
| `app:android:scaleX` |  |  | scale of the view in the x direction. |
| `app:android:scaleY` |  |  | scale of the view in the y direction. |
| `app:android:translationX` | dimension |  | translation in x of the view. This value is added post-layout to the left property of the view, which is set by its layout. |
| `app:android:translationY` | dimension |  | translation in y of the view. This value is added post-layout to the top property of the view, which is set by its layout. |
| `app:android:translationZ` | dimension |  | translation in z of the view. This value is added to its elevation. |


#### `KeyPosition` （12 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:keyPositionType` | enum | deltaRelative / pathRelative / parentRelative / axisRelative | How this keyframe's deviation for linear path is calculated. |
| `app:percentX` | float |  | Percent distance from start to end along X axis (deltaRelative) or along the path in pathRelative. |
| `app:percentY` | float |  | Percent distance from start to end along Y axis (deltaRelative) or perpendicular to the path in pathRelative. |
| `app:percentWidth` | float |  | Percent of change in the width. Note if the width does not change this has no effect. This overrides sizePercent. |
| `app:percentHeight` | float |  | Percent of change in the width. Note if the width does not change this has no effect. This overrides sizePercent. |
| `app:framePosition` | integer |  | frame position is an integer from 0 to 100 |
| `app:motionTarget` | reference\|string |  |  |
| `app:transitionEasing` | string\|enum | standard / accelerate / decelerate / linear | Frame Interpolation provide a per key view time interpolation capability This supports linear (default) of cubic-bezier cubic-bezier is of the form cubic-bezier(float,float,float,float) where argument are x1,y1,x2,y2 representing the control on a cubic from 0,0 to 1,1 STANDARD = "cubic(0.4, 0.0, 0.2, 1)"; ACCELERATE = "cubic(0.4, 0.0, 1, 1)"; DECELERATE = "cubic(0.0, 0.0, 0.2, 1)"; |
| `app:pathMotionArc` | enum | none / startVertical / startHorizontal / flip / below / above |  |
| `app:curveFit` | enum | spline / linear |  |
| `app:drawPath` | enum | none / path / pathRelative / deltaRelative / asConfigured / rectangles |  |
| `app:sizePercent` | float |  |  |


#### `KeyCycle` （21 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:motionTarget` | reference\|string |  |  |
| `app:curveFit` | enum | spline / linear |  |
| `app:framePosition` | integer |  | frame position is an integer from 0 to 100 |
| `app:transitionEasing` | string\|enum | standard / accelerate / decelerate / linear | Frame Interpolation provide a per key view time interpolation capability This supports linear (default) of cubic-bezier cubic-bezier is of the form cubic-bezier(float,float,float,float) where argument are x1,y1,x2,y2 representing the control on a cubic from 0,0 to 1,1 STANDARD = "cubic(0.4, 0.0, 0.2, 1)"; ACCELERATE = "cubic(0.4, 0.0, 1, 1)"; DECELERATE = "cubic(0.0, 0.0, 0.2, 1)"; |
| `app:motionProgress` | float |  | calls setProgress(float) on the view if the method exist |
| `app:waveShape` | enum\|string | sin / square / triangle / sawtooth / reverseSawtooth / cos / bounce |  |
| `app:wavePhase` | float |  |  |
| `app:wavePeriod` | float |  |  |
| `app:waveOffset` | float\|dimension |  |  |
| `app:waveVariesBy` | enum | position / path |  |
| `app:transitionPathRotate` | float |  | Rotate the view along the path it is taking if set defines the angle the view will be rotate relative to the path. This is applied before rotation |
| `app:android:alpha` |  |  | alpha property of the view, as a value between 0 (completely transparent) and 1 (completely opaque). |
| `app:android:elevation` |  |  | base z depth of the view. |
| `app:android:rotation` |  |  | rotation of the view, in degrees. |
| `app:android:rotationX` |  |  | rotation of the view around the x axis, in degrees. |
| `app:android:rotationY` |  |  | rotation of the view around the y axis, in degrees. |
| `app:android:scaleX` |  |  | scale of the view in the x direction. |
| `app:android:scaleY` |  |  | scale of the view in the y direction. |
| `app:android:translationX` | dimension |  | translation in x of the view. This value is added post-layout to the left property of the view, which is set by its layout. |
| `app:android:translationY` | dimension |  | translation in y of the view. This value is added post-layout to the top property of the view, which is set by its layout. |
| `app:android:translationZ` | dimension |  | translation in z of the view. This value is added to its elevation. |


#### `KeyTimeCycle` （21 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:framePosition` | integer |  | frame position is an integer from 0 to 100 |
| `app:motionTarget` | reference\|string |  |  |
| `app:transitionEasing` | string\|enum | standard / accelerate / decelerate / linear | Frame Interpolation provide a per key view time interpolation capability This supports linear (default) of cubic-bezier cubic-bezier is of the form cubic-bezier(float,float,float,float) where argument are x1,y1,x2,y2 representing the control on a cubic from 0,0 to 1,1 STANDARD = "cubic(0.4, 0.0, 0.2, 1)"; ACCELERATE = "cubic(0.4, 0.0, 1, 1)"; DECELERATE = "cubic(0.0, 0.0, 0.2, 1)"; |
| `app:curveFit` | enum | spline / linear |  |
| `app:waveShape` | enum\|string | sin / square / triangle / sawtooth / reverseSawtooth / cos / bounce |  |
| `app:wavePeriod` | float |  |  |
| `app:motionProgress` | float |  | calls setProgress(float) on the view if the method exist |
| `app:waveOffset` | float\|dimension |  |  |
| `app:wavePhase` | float |  |  |
| `app:waveDecay` | integer |  | The time in milliseconds before the wave decays to less than 1/256 |
| `app:android:alpha` |  |  | alpha property of the view, as a value between 0 (completely transparent) and 1 (completely opaque). |
| `app:android:elevation` |  |  | base z depth of the view. |
| `app:android:rotation` |  |  | rotation of the view, in degrees. |
| `app:android:rotationX` |  |  | rotation of the view around the x axis, in degrees. |
| `app:android:rotationY` |  |  | rotation of the view around the y axis, in degrees. |
| `app:transitionPathRotate` | float |  | Rotate the view along the path it is taking if set defines the angle the view will be rotate relative to the path. This is applied before rotation |
| `app:android:scaleX` |  |  | scale of the view in the x direction. |
| `app:android:scaleY` |  |  | scale of the view in the y direction. |
| `app:android:translationX` | dimension |  | translation in x of the view. This value is added post-layout to the left property of the view, which is set by its layout. |
| `app:android:translationY` | dimension |  | translation in y of the view. This value is added post-layout to the top property of the view, which is set by its layout. |
| `app:android:translationZ` | dimension |  | translation in z of the view. This value is added to its elevation. |


#### `CustomAttribute` （11 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:attributeName` | string |  |  |
| `app:methodName` | string |  |  |
| `app:customColorValue` | color |  |  |
| `app:customColorDrawableValue` | color |  |  |
| `app:customIntegerValue` | integer |  |  |
| `app:customFloatValue` | float |  |  |
| `app:customStringValue` | string |  |  |
| `app:customDimension` | dimension |  |  |
| `app:customPixelDimension` | dimension |  |  |
| `app:customBoolean` | boolean |  |  |
| `app:customReference` | reference |  |  |


#### `StateSet` （1 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:defaultState` | reference |  |  |


#### `State` （2 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:android:id` |  |  |  |
| `app:constraints` | reference |  |  |


#### `Variant` （5 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:region_widthLessThan` | dimension |  |  |
| `app:region_widthMoreThan` | dimension |  |  |
| `app:region_heightLessThan` | dimension |  |  |
| `app:region_heightMoreThan` | dimension |  |  |
| `app:constraints` | reference |  |  |


#### `ImageFilterView` （14 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:blendSrc` | reference |  |  |
| `app:altSrc` | reference |  |  |
| `app:saturation` | float |  |  |
| `app:brightness` | float |  |  |
| `app:warmth` | float |  |  |
| `app:contrast` | float |  |  |
| `app:crossfade` | float |  |  |
| `app:round` | dimension |  |  |
| `app:overlay` | boolean |  |  |
| `app:roundPercent` | float |  |  |
| `app:imagePanX` | float |  |  |
| `app:imagePanY` | float |  |  |
| `app:imageZoom` | float |  |  |
| `app:imageRotate` | float |  |  |


#### `MotionLabel` （25 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:android:text` |  |  |  |
| `app:android:textColor` |  |  |  |
| `app:android:textSize` |  |  |  |
| `app:android:fontFamily` |  |  |  |
| `app:android:gravity` |  |  |  |
| `app:textPanX` | float |  |  |
| `app:textPanY` | float |  |  |
| `app:android:typeface` |  |  |  |
| `app:android:shadowRadius` |  |  |  |
| `app:android:textStyle` |  |  |  |
| `app:borderRound` | dimension |  | the new pattern contained in a key frames |
| `app:scaleFromTextSize` | dimension |  |  |
| `app:borderRoundPercent` | float |  |  |
| `app:textOutlineThickness` | dimension |  |  |
| `app:textOutlineColor` | color |  |  |
| `app:textBackground` | reference |  |  |
| `app:android:autoSizeTextType` |  |  |  |
| `app:textureWidth` | dimension |  |  |
| `app:textureHeight` | dimension |  |  |
| `app:textureBlurFactor` | integer |  |  |
| `app:textBackgroundPanX` | float |  |  |
| `app:textBackgroundPanY` | float |  |  |
| `app:textBackgroundZoom` | float |  |  |
| `app:textBackgroundRotate` | float |  |  |
| `app:textureEffect` | enum | none / frost |  |


#### `TextEffects` （14 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:android:text` |  |  |  |
| `app:android:textSize` |  |  |  |
| `app:android:fontFamily` |  |  |  |
| `app:android:typeface` |  |  |  |
| `app:android:shadowColor` |  |  |  |
| `app:android:shadowDx` |  |  |  |
| `app:android:shadowDy` |  |  |  |
| `app:android:shadowRadius` |  |  |  |
| `app:android:textStyle` |  |  |  |
| `app:textFillColor` | color |  |  |
| `app:textOutlineThickness` | dimension |  |  |
| `app:textOutlineColor` | color |  |  |
| `app:borderRound` | dimension |  | the new pattern contained in a key frames |
| `app:borderRoundPercent` | float |  |  |


#### `Layout` （76 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:android:layout_width` |  |  | Specifies the basic width of the view. This is a required attribute for any view inside of a containing layout manager. Its value may be a dimension (such as "12dip") for a constant width or one of the special constants. |
| `app:android:layout_height` |  |  | Specifies the basic height of the view. This is a required attribute for any view inside of a containing layout manager. Its value may be a dimension (such as "12dip") for a constant height or one of the special constants. |
| `app:layout_constraintWidth` | dimension\|enum\|string | match_parent / wrap_content / match_constraint / wrap_content_constrained | allows to specify horizontal dimension constraints in a more expressive way |
| `app:layout_constraintHeight` | dimension\|enum\|string | match_parent / wrap_content / match_constraint / wrap_content_constrained | allows to specify vertical dimension constraints in a more expressive way |
| `app:android:layout_marginStart` |  |  | Specifies extra space on the start side of this view. This space is outside this view's bounds. Margin values should be positive. |
| `app:android:layout_marginBottom` |  |  | Specifies extra space on the bottom side of this view. This space is outside this view's bounds. Margin values should be positive. |
| `app:android:layout_marginTop` |  |  | Specifies extra space on the top side of this view. This space is outside this view's bounds. Margin values should be positive. |
| `app:android:layout_marginEnd` |  |  | Specifies extra space on the end side of this view. This space is outside this view's bounds. Margin values should be positive. |
| `app:android:layout_marginLeft` |  |  | Specifies extra space on the left side of this view. This space is outside this view's bounds. Margin values should be positive. |
| `app:android:layout_marginRight` |  |  | Specifies extra space on the right side of this view. This space is outside this view's bounds. Margin values should be positive. |
| `app:layout_constraintCircle` | reference |  | handles circular constraints For a circular constraint the view to be relative to. |
| `app:layout_constraintCircleRadius` | dimension |  | For a circular constraint the distance to the related view (center to center). |
| `app:layout_constraintCircleAngle` | float |  | For a circular constraint the angle to the related view (center to center). |
| `app:layout_constraintGuide_begin` | dimension |  | The space from the beginning edge of the parent to this guideline. |
| `app:layout_constraintGuide_end` | dimension |  | The space from the ending edge of the parent to this guideline. |
| `app:layout_constraintGuide_percent` | float |  | The percent of total space from the beginning of the parent to this guideline. (e.g. 0.50 = middle) |
| `app:guidelineUseRtl` | boolean |  | Let a chain helper be rtl or not default is true |
| `app:layout_constraintLeft_toLeftOf` | reference\|enum | parent |  |
| `app:layout_constraintLeft_toRightOf` | reference\|enum | parent | Constrains the left edge of this view to the right edge of the given view ID. |
| `app:layout_constraintRight_toLeftOf` | reference\|enum | parent | Constrains the right edge of this view to the left edge of the given view ID. |
| `app:layout_constraintRight_toRightOf` | reference\|enum | parent | Constrains the right edge of this view to the right edge of the given view ID. |
| `app:layout_constraintTop_toTopOf` | reference\|enum | parent | Constrains the top edge of this view to the top edge of the given view ID. |
| `app:layout_constraintTop_toBottomOf` | reference\|enum | parent | Constrains the top edge of this view to the bottom edge of the given view ID. |
| `app:layout_constraintBottom_toTopOf` | reference\|enum | parent | Constrains the bottom edge of this view to the top edge of the given view ID. |
| `app:layout_constraintBottom_toBottomOf` | reference\|enum | parent | Constrains the bottom edge of this view to the bottom edge of the given view ID. |
| `app:layout_constraintBaseline_toBaselineOf` | reference\|enum | parent | Constrains the baseline of this view to the baseline of the given view ID. |
| `app:layout_constraintBaseline_toTopOf` | reference\|enum | parent | Constrains the baseline of this view to the top of the given view ID. |
| `app:layout_constraintBaseline_toBottomOf` | reference\|enum | parent | Constrains the baseline of this view to the bottom of the given view ID. |
| `app:layout_constraintStart_toEndOf` | reference\|enum | parent | Constrains the start edge of this view to the end edge of the given view ID. |
| `app:layout_constraintStart_toStartOf` | reference\|enum | parent | Constrains the start edge of this view to the start edge of the given view ID. |
| `app:layout_constraintEnd_toStartOf` | reference\|enum | parent | Constrains the end edge of this view to the start edge of the given view ID. |
| `app:layout_constraintEnd_toEndOf` | reference\|enum | parent | Constrains the end edge of this view to the end edge of the given view ID. |
| `app:layout_goneMarginLeft` | dimension |  | the left margin value to be used when connected to an object that is GONE |
| `app:layout_goneMarginTop` | dimension |  | the top margin value to be used when connected to an object that is GONE |
| `app:layout_goneMarginRight` | dimension |  | the right margin value to be used when connected to an object that is GONE |
| `app:layout_goneMarginBottom` | dimension |  | the bottom margin value to be used when connected to an object that is GONE |
| `app:layout_goneMarginStart` | dimension |  | the start margin value to be used when connected to an object that is GONE |
| `app:layout_goneMarginEnd` | dimension |  | the end margin value to be used when connected to an object that is GONE |
| `app:layout_goneMarginBaseline` | dimension |  | the gone baseline margin to a target |
| `app:layout_marginBaseline` | dimension |  | the baseline margin to a target |
| `app:layout_constrainedWidth` | boolean |  | explicitly enforces constraints in case of WRAP for width. |
| `app:layout_constrainedHeight` | boolean |  | explicitly enforces constraints in case of WRAP for height. |
| `app:layout_constraintHorizontal_bias` | float |  | Fraction of excess space to distribute on the left when constrained on left & right edges (e.g. .5 = middle) |
| `app:layout_constraintVertical_bias` | float |  | Fraction of excess space to distribute on the top when constrained on top & bottom edges (e.g. .5 = middle) |
| `app:layout_constraintWidth_default` | enum | spread / wrap / percent | Specify the style of match constraint |
| `app:layout_constraintHeight_default` | enum | spread / wrap / percent | Specify the style of match constraint |
| `app:layout_constraintWidth_min` | dimension\|enum | wrap |  |
| `app:layout_constraintWidth_max` | dimension\|enum | wrap |  |
| `app:android:orientation` |  |  |  |
| `app:layout_constraintWidth_percent` | float |  |  |
| `app:layout_constraintHeight_min` | dimension\|enum | wrap |  |
| `app:layout_constraintHeight_max` | dimension\|enum | wrap |  |
| `app:layout_constraintHeight_percent` | float |  |  |
| `app:layout_constraintLeft_creator` | integer |  | Used at design time to define who created the constraint |
| `app:layout_constraintTop_creator` | integer |  | Used at design time to define who created the constraint |
| `app:layout_constraintRight_creator` | integer |  | Used at design time to define who created the constraint |
| `app:layout_constraintBottom_creator` | integer |  | Used at design time to define who created the constraint |
| `app:layout_constraintBaseline_creator` | integer |  | Used at design time to define who created the constraint |
| `app:layout_constraintDimensionRatio` | string |  | The ratio between the width and height of the view. Note it only works if one of the dimensions is set to 0dp. |
| `app:layout_constraintHorizontal_weight` | float |  | In a Chain, the amount of weight used to spread available horizontal space if the widget is set to MATCH_CONSTRAINT |
| `app:layout_constraintVertical_weight` | float |  | In a Chain, the amount of weight used to spread available vertical space if the widget is set to MATCH_CONSTRAINT |
| `app:layout_constraintHorizontal_chainStyle` | enum | spread / spread_inside / packed | Set a chain to be packed or not. If true and the widget is the first element of a chain, the chain will not spread, and the bias will affect the position of the chain elements. It will only work if all elements have a set size (i.e. not MATCH_CONSTRAINT) |
| `app:layout_constraintVertical_chainStyle` | enum | spread / spread_inside / packed | Set a chain to be packed or not. If true and the widget is the first element of a chain, the chain will not spread, and the bias will affect the position of the chain elements. It will only work if all elements have a set size (i.e. not MATCH_CONSTRAINT) |
| `app:layout_editor_absoluteX` | dimension |  | ========================= End FadeMove ====================== Used at design time to define to position the view |
| `app:layout_editor_absoluteY` | dimension |  | Used at design time to define to position the view |
| `app:layout_wrapBehaviorInParent` | enum | included / horizontal_only / vertical_only / skipped | controls how a widget is taken in account for the wrap computation of the layout default is included |
| `app:barrierDirection` | enum | left / right / top / bottom / start / end | Indicate the type of barrier |
| `app:barrierMargin` | dimension |  |  |
| `app:constraint_referenced_ids` | string |  | the ides used in helpers |
| `app:constraint_referenced_tags` | string |  | the to match tags set using layout_constraintTag used in helpers |
| `app:maxHeight` | dimension |  |  |
| `app:maxWidth` | dimension |  |  |
| `app:minHeight` | dimension |  |  |
| `app:minWidth` | dimension |  |  |
| `app:barrierAllowsGoneWidgets` | boolean |  |  |
| `app:chainUseRtl` | boolean |  | Let a chain helper be rtl or not |


#### `PropertySet` （5 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:android:visibility` |  |  | Controls the initial visibility of the view. |
| `app:visibilityMode` | enum | normal / ignore | Tell ConstraintSet and MotionLayout to ignore the visibility of a view |
| `app:android:alpha` |  |  | alpha property of the view, as a value between 0 (completely transparent) and 1 (completely opaque). |
| `app:motionProgress` | float |  | calls setProgress(float) on the view if the method exist |
| `app:layout_constraintTag` | string |  | Defines the category or group this belongs to. It can be used be helpers or MotionLayout to associate behaviour to views |


#### `Transform` （12 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:android:elevation` |  |  | base z depth of the view. |
| `app:android:rotation` |  |  | rotation of the view, in degrees. |
| `app:android:rotationX` |  |  | rotation of the view around the x axis, in degrees. |
| `app:android:rotationY` |  |  | rotation of the view around the y axis, in degrees. |
| `app:android:scaleX` |  |  | scale of the view in the x direction. |
| `app:android:scaleY` |  |  | scale of the view in the y direction. |
| `app:android:transformPivotX` |  |  | x location of the pivot point around which the view will rotate and scale. This xml attribute sets the pivotX property of the View. |
| `app:android:transformPivotY` |  |  | y location of the pivot point around which the view will rotate and scale. This xml attribute sets the pivotY property of the View. |
| `app:transformPivotTarget` | reference |  |  |
| `app:android:translationX` | dimension |  | translation in x of the view. This value is added post-layout to the left property of the view, which is set by its layout. |
| `app:android:translationY` | dimension |  | translation in y of the view. This value is added post-layout to the top property of the view, which is set by its layout. |
| `app:android:translationZ` | dimension |  | translation in z of the view. This value is added to its elevation. |


#### `Motion` （10 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:animateRelativeTo` | reference |  |  |
| `app:animateCircleAngleTo` | enum | bestChoice / closest / clockwise / antiClockwise / constraint |  |
| `app:transitionEasing` | string\|enum | standard / accelerate / decelerate / linear | Frame Interpolation provide a per key view time interpolation capability This supports linear (default) of cubic-bezier cubic-bezier is of the form cubic-bezier(float,float,float,float) where argument are x1,y1,x2,y2 representing the control on a cubic from 0,0 to 1,1 STANDARD = "cubic(0.4, 0.0, 0.2, 1)"; ACCELERATE = "cubic(0.4, 0.0, 1, 1)"; DECELERATE = "cubic(0.0, 0.0, 0.2, 1)"; |
| `app:pathMotionArc` | enum | none / startVertical / startHorizontal / flip / below / above |  |
| `app:motionPathRotate` | float |  |  |
| `app:motionStagger` | float |  | Defines the relative ordering of one view to another for purpose of staggering |
| `app:drawPath` | enum | none / path / pathRelative / deltaRelative / asConfigured / rectangles |  |
| `app:quantizeMotionSteps` | integer |  |  |
| `app:quantizeMotionPhase` | float |  |  |
| `app:quantizeMotionInterpolator` | string\|reference\|enum | easeInOut / easeIn / easeOut / linear / bounce / overshoot |  |


#### `KeyTrigger` （13 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:framePosition` | integer |  | frame position is an integer from 0 to 100 |
| `app:motionTarget` | reference\|string |  |  |
| `app:triggerReceiver` | reference |  |  |
| `app:onNegativeCross` | string |  |  |
| `app:onPositiveCross` | string |  |  |
| `app:onCross` | string |  |  |
| `app:viewTransitionOnNegativeCross` | reference |  |  |
| `app:viewTransitionOnPositiveCross` | reference |  |  |
| `app:viewTransitionOnCross` | reference |  |  |
| `app:triggerSlack` | float |  |  |
| `app:triggerId` | reference |  | The id of this trigger use when a callback listens for triggers |
| `app:motion_postLayoutCollision` | boolean |  |  |
| `app:motion_triggerOnCollision` | reference |  | Trigger if the motionTarget collides with the other motionTarget |


#### `include` （1 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:constraintSet` | reference |  | Use a constraintSet XML. |


#### `ViewTransition` （15 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:android:id` |  |  |  |
| `app:motionTarget` | reference\|string |  |  |
| `app:viewTransitionMode` | enum | currentState / allStates / noState |  |
| `app:onStateTransition` | enum | actionDown / actionUp / actionDownUp / sharedValueSet / sharedValueUnset | ===================================ViewTransitions================================== |
| `app:duration` | integer |  |  |
| `app:upDuration` | integer |  |  |
| `app:transitionDisable` | boolean |  |  |
| `app:pathMotionArc` | enum | none / startVertical / startHorizontal / flip / below / above |  |
| `app:motionInterpolator` | string\|reference\|enum | easeInOut / easeIn / easeOut / linear / bounce / overshoot / anticipate |  |
| `app:SharedValueId` | reference |  |  |
| `app:SharedValue` | integer |  |  |
| `app:setsTag` | reference |  |  |
| `app:clearsTag` | reference |  |  |
| `app:ifTagSet` | reference |  |  |
| `app:ifTagNotSet` | reference |  |  |


### 2.2 appcompat — androidx.appcompat.widget.*


AppCompat 兼容控件（Toolbar、SearchView、SwitchCompat 等）与主题属性。


#### `AppCompatTheme` （127 个）


These are the standard attributes that make up a complete theme.


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:windowActionBar` | boolean |  | Flag indicating whether this window should have an Action Bar in place of the usual title bar. |
| `app:windowNoTitle` | boolean |  | Flag indicating whether there should be no title on this window. |
| `app:windowActionBarOverlay` | boolean |  | Flag indicating whether this window's Action Bar should overlay application content. Does nothing if the window would not have an Action Bar. |
| `app:windowActionModeOverlay` | boolean |  | Flag indicating whether action modes should overlay window content when there is not reserved space for their UI (such as an Action Bar). |
| `app:windowFixedWidthMajor` | dimension\|fraction |  | A fixed width for the window along the major axis of the screen, that is, when in landscape. Can be either an absolute dimension or a fraction of the screen size in that dimension. |
| `app:windowFixedHeightMinor` | dimension\|fraction |  | A fixed height for the window along the minor axis of the screen, that is, when in landscape. Can be either an absolute dimension or a fraction of the screen size in that dimension. |
| `app:windowFixedWidthMinor` | dimension\|fraction |  | A fixed width for the window along the minor axis of the screen, that is, when in portrait. Can be either an absolute dimension or a fraction of the screen size in that dimension. |
| `app:windowFixedHeightMajor` | dimension\|fraction |  | A fixed height for the window along the major axis of the screen, that is, when in portrait. Can be either an absolute dimension or a fraction of the screen size in that dimension. |
| `app:windowMinWidthMajor` | dimension\|fraction |  | The minimum width the window is allowed to be, along the major axis of the screen. That is, when in landscape. Can be either an absolute dimension or a fraction of the screen size in that dimension. |
| `app:windowMinWidthMinor` | dimension\|fraction |  | The minimum width the window is allowed to be, along the minor axis of the screen. That is, when in portrait. Can be either an absolute dimension or a fraction of the screen size in that dimension. |
| `app:android:windowIsFloating` |  |  |  |
| `app:android:windowAnimationStyle` |  |  | Default animations for the menu. |
| `app:actionBarTabStyle` | reference |  | Default style for tabs within an action bar |
| `app:actionBarTabBarStyle` | reference |  |  |
| `app:actionBarTabTextStyle` | reference |  |  |
| `app:actionOverflowButtonStyle` | reference |  |  |
| `app:actionOverflowMenuStyle` | reference |  |  |
| `app:actionBarPopupTheme` | reference |  | Reference to a theme that should be used to inflate popups shown by widgets in the action bar. |
| `app:actionBarStyle` | reference |  | Reference to a style for the Action Bar |
| `app:actionBarSplitStyle` | reference |  | Reference to a style for the split Action Bar. This style controls the split component that holds the menu/action buttons. actionBarStyle is still used for the primary bar. |
| `app:actionBarTheme` | reference |  | Reference to a theme that should be used to inflate the action bar. This will be inherited by any widget inflated into the action bar. |
| `app:actionModeTheme` | reference |  | Reference to a theme that should be used to inflate the action bar in action mode. This will be inherited by any widget inflated into the action bar. |
| `app:actionBarWidgetTheme` | reference |  | Reference to a theme that should be used to inflate widgets and layouts destined for the action bar. Most of the time this will be a reference to the current theme, but when the action bar has a significantly different contrast profile than the rest of the activity the difference can become important. If this is set to @null the current theme will be used. |
| `app:actionBarSize` | dimension | wrap_content | Size of the Action Bar, including the contextual bar used to present Action Modes. |
| `app:actionBarDivider` | reference |  | Custom divider drawable to use for elements in the action bar. |
| `app:actionBarItemBackground` | reference |  | Custom item state list drawable background for action bar items. |
| `app:actionMenuTextAppearance` | reference |  | TextAppearance style that will be applied to text that appears within action menu items. |
| `app:actionMenuTextColor` | color\|reference |  | Color for text that appears within action menu items. Color for text that appears within action menu items. |
| `app:actionModeStyle` | reference |  |  |
| `app:actionModeCloseButtonStyle` | reference |  |  |
| `app:actionModeBackground` | reference |  | Background drawable to use for action mode UI |
| `app:actionModeSplitBackground` | reference |  | Background drawable to use for action mode UI in the lower split bar |
| `app:actionModeCloseDrawable` | reference |  | Drawable to use for the close action mode button |
| `app:actionModeCutDrawable` | reference |  | Drawable to use for the Cut action button in Contextual Action Bar |
| `app:actionModeCopyDrawable` | reference |  | Drawable to use for the Copy action button in Contextual Action Bar |
| `app:actionModePasteDrawable` | reference |  | Drawable to use for the Paste action button in Contextual Action Bar |
| `app:actionModeSelectAllDrawable` | reference |  | Drawable to use for the Select all action button in Contextual Action Bar |
| `app:actionModeShareDrawable` | reference |  | Drawable to use for the Share action button in WebView selection action modes |
| `app:actionModeFindDrawable` | reference |  | Drawable to use for the Find action button in WebView selection action modes |
| `app:actionModeWebSearchDrawable` | reference |  | Drawable to use for the Web Search action button in WebView selection action modes |
| `app:actionModeCloseContentDescription` | string |  | Content description to use for the close action mode button |
| `app:actionModePopupWindowStyle` | reference |  | PopupWindow style to use for action modes when showing as a window overlay. |
| `app:textAppearanceLargePopupMenu` | reference |  | Text color, typeface, size, and style for the text inside of a popup menu. |
| `app:textAppearanceSmallPopupMenu` | reference |  | Text color, typeface, size, and style for small text inside of a popup menu. |
| `app:textAppearancePopupMenuHeader` | reference |  | Text color, typeface, size, and style for header text inside of a popup menu. |
| `app:dialogTheme` | reference |  | Theme to use for dialogs spawned from this theme. |
| `app:dialogPreferredPadding` | dimension |  | Preferred padding for dialog content. |
| `app:listDividerAlertDialog` | reference |  | The list divider used in alert dialogs. |
| `app:dialogCornerRadius` | dimension |  | Preferred corner radius of dialogs. |
| `app:actionDropDownStyle` | reference |  | Default ActionBar dropdown style. |
| `app:dropdownListPreferredItemHeight` | dimension |  | The preferred item height for dropdown lists. |
| `app:spinnerDropDownItemStyle` | reference |  | Default Spinner style. |
| `app:homeAsUpIndicator` | reference |  | Specifies a drawable to use for the 'home as up' indicator. |
| `app:actionButtonStyle` | reference |  | Default action button style. |
| `app:buttonBarStyle` | reference |  | Style for button bars |
| `app:buttonBarButtonStyle` | reference |  | Style for buttons within button bars |
| `app:selectableItemBackground` | reference |  | A style that may be applied to buttons or other selectable items that should react to pressed and focus states, but that do not have a clear visual border along the edges. |
| `app:selectableItemBackgroundBorderless` | reference |  | Background drawable for borderless standalone items that need focus/pressed states. |
| `app:borderlessButtonStyle` | reference |  | Style for buttons without an explicit border, often used in groups. |
| `app:dividerVertical` | reference |  | A drawable that may be used as a vertical divider between visual elements. |
| `app:dividerHorizontal` | reference |  | A drawable that may be used as a horizontal divider between visual elements. |
| `app:activityChooserViewStyle` | reference |  | Default ActivityChooserView style. |
| `app:toolbarStyle` | reference |  | Default Toolbar style. |
| `app:toolbarNavigationButtonStyle` | reference |  | Default Toolar NavigationButtonStyle |
| `app:popupMenuStyle` | reference |  | Default PopupMenu style. |
| `app:popupWindowStyle` | reference |  | Default PopupWindow style. |
| `app:editTextColor` | reference\|color |  | EditText text foreground color. |
| `app:editTextBackground` | reference |  | EditText background drawable. |
| `app:imageButtonStyle` | reference |  | ImageButton background drawable. |
| `app:textAppearanceSearchResultTitle` | reference |  | Text color, typeface, size, and style for system search result title. Defaults to primary inverse text color. |
| `app:textAppearanceSearchResultSubtitle` | reference |  | Text color, typeface, size, and style for system search result subtitle. Defaults to primary inverse text color. |
| `app:textColorSearchUrl` | reference\|color |  | Text color for urls in search suggestions, used by things like global search |
| `app:searchViewStyle` | reference |  | Style for the search query widget. |
| `app:listPreferredItemHeight` | dimension |  | The preferred list item height. |
| `app:listPreferredItemHeightSmall` | dimension |  | A smaller, sleeker list item height. |
| `app:listPreferredItemHeightLarge` | dimension |  | A larger, more robust list item height. |
| `app:listPreferredItemPaddingLeft` | dimension |  | The preferred padding along the left edge of list items. |
| `app:listPreferredItemPaddingRight` | dimension |  | The preferred padding along the right edge of list items. |
| `app:listPreferredItemPaddingStart` | dimension |  | The preferred padding along the start edge of list items. |
| `app:listPreferredItemPaddingEnd` | dimension |  | The preferred padding along the end edge of list items. |
| `app:dropDownListViewStyle` | reference |  | ListPopupWindow compatibility |
| `app:listPopupWindowStyle` | reference |  |  |
| `app:textAppearanceListItem` | reference |  | The preferred TextAppearance for the primary text of list items. |
| `app:textAppearanceListItemSecondary` | reference |  | The preferred TextAppearance for the secondary text of list items. |
| `app:textAppearanceListItemSmall` | reference |  | The preferred TextAppearance for the primary text of small list items. |
| `app:panelBackground` | reference |  | The background of a panel when it is inset from the left and right edges of the screen. |
| `app:panelMenuListWidth` | dimension |  | Default Panel Menu width. |
| `app:panelMenuListTheme` | reference |  | Default Panel Menu style. |
| `app:listChoiceBackgroundIndicator` | reference |  | Drawable used as a background for selected list items. |
| `app:colorPrimary` | color |  | The primary branding color for the app. By default, this is the color applied to the action bar background. |
| `app:colorPrimaryDark` | color |  | Dark variant of the primary branding color. By default, this is the color applied to the status bar (via statusBarColor) and navigation bar (via navigationBarColor). |
| `app:colorAccent` | color |  | Bright complement to the primary branding color. By default, this is the color applied to framework controls (via colorControlActivated). |
| `app:colorControlNormal` | color |  | The color applied to framework controls in their normal state. |
| `app:colorControlActivated` | color |  | The color applied to framework controls in their activated (ex. checked) state. |
| `app:colorControlHighlight` | color |  | The color applied to framework control highlights (ex. ripples, list selectors). |
| `app:colorButtonNormal` | color |  | The color applied to framework buttons in their normal state. |
| `app:colorSwitchThumbNormal` | color |  | The color applied to framework switch thumbs in their normal state. |
| `app:controlBackground` | reference |  | The background used by framework controls. |
| `app:colorBackgroundFloating` | color |  | Default color of background imagery for floating components, ex. dialogs, popups, and cards. |
| `app:alertDialogStyle` | reference |  |  |
| `app:alertDialogButtonGroupStyle` | reference |  |  |
| `app:alertDialogCenterButtons` | boolean |  |  |
| `app:alertDialogTheme` | reference |  | Theme to use for alert dialogs spawned from this theme. |
| `app:textColorAlertDialogListItem` | reference\|color |  | Color of list item text in alert dialogs. |
| `app:buttonBarPositiveButtonStyle` | reference |  | Style for the "positive" buttons within button bars |
| `app:buttonBarNegativeButtonStyle` | reference |  | Style for the "negative" buttons within button bars |
| `app:buttonBarNeutralButtonStyle` | reference |  | Style for the "neutral" buttons within button bars |
| `app:autoCompleteTextViewStyle` | reference |  | Default AutoCompleteTextView style. |
| `app:buttonStyle` | reference |  | Normal Button style. |
| `app:buttonStyleSmall` | reference |  | Small Button style. |
| `app:checkboxStyle` | reference |  | Default Checkbox style. |
| `app:checkedTextViewStyle` | reference |  | Default CheckedTextView style. |
| `app:editTextStyle` | reference |  | Default EditText style. |
| `app:radioButtonStyle` | reference |  | Default RadioButton style. |
| `app:ratingBarStyle` | reference |  | Default RatingBar style. |
| `app:ratingBarStyleIndicator` | reference |  | Indicator RatingBar style. |
| `app:ratingBarStyleSmall` | reference |  | Small indicator RatingBar style. |
| `app:seekBarStyle` | reference |  | Default SeekBar style. |
| `app:spinnerStyle` | reference |  | Default Spinner style. |
| `app:switchStyle` | reference |  | Default style for the Switch widget. |
| `app:listMenuViewStyle` | reference |  | Default menu-style ListView style. |
| `app:tooltipFrameBackground` | reference |  | Background to use for tooltips |
| `app:tooltipForegroundColor` | reference\|color |  | Foreground color to use for tooltips |
| `app:colorError` | reference\|color |  | Color used for error states and things that need to be drawn to the user's attention. |
| `app:viewInflaterClass` | string |  |  |
| `app:listChoiceIndicatorSingleAnimated` | reference |  | Animated Drawable to use for single choice indicators. |
| `app:listChoiceIndicatorMultipleAnimated` | reference |  | Animated Drawable to use for multiple choice indicators. |


#### `ActionBar` （29 个）


============================================ Attributes used to style the Action Bar. These should be set on your theme; the default actionBarStyle will propagate them to the correct elements as needed. Please Note: when overriding attributes for an ActionBar style you must specify each attribute twice: once with the "android:" namespace prefix and once without.


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:navigationMode` | enum | normal / listMode / tabMode | The type of navigation to use. |
| `app:displayOptions` | flag | none / useLogo / showHome / homeAsUp / showTitle / showCustom / disableHome | Options affecting how the action bar is displayed. |
| `app:title` | string |  | Specifies title text used for navigationMode="normal" |
| `app:subtitle` | string |  | Specifies subtitle text used for navigationMode="normal" |
| `app:titleTextStyle` | reference |  | Specifies a style to use for title text. |
| `app:subtitleTextStyle` | reference |  | Specifies a style to use for subtitle text. |
| `app:icon` | reference |  | Specifies the drawable used for the application icon. |
| `app:logo` | reference |  | Specifies the drawable used for the application logo. |
| `app:divider` | reference |  | Specifies the drawable used for item dividers. |
| `app:background` | reference |  | Specifies a background drawable for the action bar. |
| `app:backgroundStacked` | reference\|color |  | Specifies a background drawable for a second stacked row of the action bar. |
| `app:backgroundSplit` | reference\|color |  | Specifies a background drawable for the bottom component of a split action bar. |
| `app:customNavigationLayout` | reference |  | Specifies a layout for custom navigation. Overrides navigationMode. |
| `app:height` | dimension |  | Specifies a fixed height. |
| `app:homeLayout` | reference |  | Specifies a layout to use for the "home" section of the action bar. |
| `app:progressBarStyle` | reference |  | Specifies a style resource to use for an embedded progress bar. |
| `app:indeterminateProgressStyle` | reference |  | Specifies a style resource to use for an indeterminate progress spinner. |
| `app:progressBarPadding` | dimension |  | Specifies the horizontal padding on either end for an embedded progress bar. |
| `app:homeAsUpIndicator` | reference |  | Specifies a drawable to use for the 'home as up' indicator. |
| `app:itemPadding` | dimension |  | Specifies padding that should be applied to the left and right sides of system-provided items in the bar. |
| `app:hideOnContentScroll` | boolean |  | Set true to hide the action bar on a vertical nested scroll of content. |
| `app:contentInsetStart` | dimension |  | Minimum inset for content views within a bar. Navigation buttons and menu views are excepted. Only valid for some themes and configurations. |
| `app:contentInsetEnd` | dimension |  | Minimum inset for content views within a bar. Navigation buttons and menu views are excepted. Only valid for some themes and configurations. |
| `app:contentInsetLeft` | dimension |  | Minimum inset for content views within a bar. Navigation buttons and menu views are excepted. Only valid for some themes and configurations. |
| `app:contentInsetRight` | dimension |  | Minimum inset for content views within a bar. Navigation buttons and menu views are excepted. Only valid for some themes and configurations. |
| `app:contentInsetStartWithNavigation` | dimension |  | Minimum inset for content views within a bar when a navigation button is present, such as the Up button. Only valid for some themes and configurations. |
| `app:contentInsetEndWithActions` | dimension |  | Minimum inset for content views within a bar when actions from a menu are present. Only valid for some themes and configurations. |
| `app:elevation` | dimension |  | Elevation for the action bar itself |
| `app:popupTheme` | reference |  | Reference to a theme that should be used to inflate popups shown by widgets in the action bar. |


#### `ActionBarLayout` （1 个）


Valid LayoutParams for views placed in the action bar as custom views.


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:android:layout_gravity` |  |  |  |


#### `ActionMenuItemView` （1 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:android:minWidth` |  |  |  |


#### `ActionMode` （6 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:titleTextStyle` | reference |  | Specifies a style to use for title text. |
| `app:subtitleTextStyle` | reference |  | Specifies a style to use for subtitle text. |
| `app:background` | reference |  | Specifies a background drawable for the action bar. |
| `app:backgroundSplit` | reference\|color |  | Specifies a background drawable for the bottom component of a split action bar. |
| `app:height` | dimension |  | Specifies a fixed height. |
| `app:closeItemLayout` | reference |  | Specifies a layout to use for the "close" item at the starting edge. |


#### `View` （5 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:paddingStart` | dimension |  | Sets the padding, in pixels, of the start edge; see android.R.attr#padding. |
| `app:paddingEnd` | dimension |  | Sets the padding, in pixels, of the end edge; see android.R.attr#padding. |
| `app:android:focusable` |  |  | Boolean that controls whether a view can take focus. By default the user can not move focus to a view; by setting this attribute to true the view is allowed to take focus. This value does not impact the behavior of directly calling android.view.View#requestFocus, which will always request focus regardless of this view. It only impacts where focus navigation will try to move focus. |
| `app:theme` | reference |  | Deprecated. |
| `app:android:theme` |  |  | Specifies a theme override for a view. When a theme override is set, the view will be inflated using a android.content.Context themed with the specified resource. |


#### `ViewBackgroundHelper` （3 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:android:background` |  |  |  |
| `app:backgroundTint` | color |  | Tint to apply to the background. |
| `app:backgroundTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the background tint. |


#### `MenuView` （9 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:android:itemTextAppearance` |  |  | Default appearance of menu item text. |
| `app:android:horizontalDivider` |  |  | Default horizontal divider between rows of menu items. |
| `app:android:verticalDivider` |  |  | Default vertical divider between menu items. |
| `app:android:headerBackground` |  |  | Default background for the menu header. |
| `app:android:itemBackground` |  |  | Default background for each menu item. |
| `app:android:windowAnimationStyle` |  |  | Default animations for the menu. |
| `app:android:itemIconDisabledAlpha` |  |  | Default disabled icon alpha for each menu item that shows an icon. |
| `app:preserveIconSpacing` | boolean |  | Whether space should be reserved in layout when an icon is missing. |
| `app:subMenuArrow` | reference |  | Drawable for the arrow icon indicating a particular item is a submenu. |


#### `MenuGroup` （6 个）


Size of padding on either end of a divider. Base attributes that are available to all groups.


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:android:id` |  |  | The ID of the group. |
| `app:android:menuCategory` |  |  | The category applied to all items within this group. (This will be or'ed with the orderInCategory attribute.) |
| `app:android:orderInCategory` |  |  | The order within the category applied to all items within this group. (This will be or'ed with the category attribute.) |
| `app:android:checkableBehavior` |  |  | Whether the items are capable of displaying a check mark. |
| `app:android:visible` |  |  | Whether the items are shown/visible. |
| `app:android:enabled` |  |  | Whether the items are enabled. |


#### `MenuItem` （23 个）


Base attributes that are available to all Item objects.


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:android:id` |  |  | The ID of the group. |
| `app:android:menuCategory` |  |  | The category applied to all items within this group. (This will be or'ed with the orderInCategory attribute.) |
| `app:android:orderInCategory` |  |  | The order within the category applied to all items within this group. (This will be or'ed with the category attribute.) |
| `app:android:title` |  |  | The title associated with the item. |
| `app:android:titleCondensed` |  |  | The condensed title associated with the item. This is used in situations where the normal title may be too long to be displayed. |
| `app:android:icon` |  |  | The icon associated with this item. This icon will not always be shown, so the title should be sufficient in describing this item. |
| `app:android:alphabeticShortcut` |  |  | The alphabetic shortcut key. This is the shortcut when using a keyboard with alphabetic keys. |
| `app:alphabeticModifiers` | flag | META / CTRL / ALT / SHIFT / SYM / FUNCTION | The alphabetic modifier key. This is the modifier when using a keyboard with alphabetic keys. The values should be kept in sync with KeyEvent |
| `app:android:numericShortcut` |  |  | The numeric shortcut key. This is the shortcut when using a numeric (e.g., 12-key) keyboard. |
| `app:numericModifiers` | flag | META / CTRL / ALT / SHIFT / SYM / FUNCTION | The numeric modifier key. This is the modifier when using a numeric (e.g., 12-key) keyboard. The values should be kept in sync with KeyEvent |
| `app:android:checkable` |  |  | Whether the item is capable of displaying a check mark. |
| `app:android:checked` |  |  | Whether the item is checked. Note that you must first have enabled checking with the checkable attribute or else the check mark will not appear. |
| `app:android:visible` |  |  | Whether the items are shown/visible. |
| `app:android:enabled` |  |  | Whether the items are enabled. |
| `app:android:onClick` |  |  | Name of a method on the Context used to inflate the menu that will be called when the item is clicked. |
| `app:showAsAction` | flag | never / ifRoom / always / withText / collapseActionView | How this item should display in the Action Bar, if present. |
| `app:actionLayout` | reference |  | An optional layout to be used as an action view. See android.view.MenuItem#setActionView(android.view.View) for more info. |
| `app:actionViewClass` | string |  | The name of an optional View class to instantiate and use as an action view. See android.view.MenuItem#setActionView(android.view.View) for more info. |
| `app:actionProviderClass` | string |  | The name of an optional ActionProvider class to instantiate an action view and perform operations such as default action for that menu item. See android.view.MenuItem#setActionProvider(android.view.ActionProvider) for more info. |
| `app:contentDescription` | string |  | The content description associated with the item. |
| `app:tooltipText` | string |  | The tooltip text associated with the item. |
| `app:iconTint` | color |  | Tint to apply to the icon. |
| `app:iconTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the icon tint. |


#### `Spinner` （5 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:android:prompt` |  |  | The prompt to display when the spinner's dialog is shown. |
| `app:popupTheme` | reference |  | Reference to a theme that should be used to inflate popups shown by widgets in the action bar. |
| `app:android:popupBackground` |  |  | Background drawable to use for the dropdown in spinnerMode="dropdown". |
| `app:android:dropDownWidth` |  |  | Width of the dropdown in spinnerMode="dropdown". |
| `app:android:entries` |  |  | Reference to an array resource that will populate the Spinner. |


#### `SearchView` （17 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:layout` | reference |  | The layout to use for the search view. |
| `app:iconifiedByDefault` | boolean |  | The default state of the SearchView. If true, it will be iconified when not in use and expanded when clicked. |
| `app:android:maxWidth` |  |  | An optional maximum width of the SearchView. |
| `app:queryHint` | string |  | An optional user-defined query hint string to be displayed in the empty query field. |
| `app:defaultQueryHint` | string |  | Default query hint used when `queryHint` is undefined and the search view's `SearchableInfo` does not provide a hint. |
| `app:android:imeOptions` |  |  | The IME options to set on the query text field. |
| `app:android:inputType` |  |  | The input type to set on the query text field. |
| `app:closeIcon` | reference |  | Close button icon |
| `app:goIcon` | reference |  | Go button icon |
| `app:searchIcon` | reference |  | Search icon |
| `app:searchHintIcon` | reference |  | Search icon displayed as a text field hint |
| `app:voiceIcon` | reference |  | Voice button icon |
| `app:commitIcon` | reference |  | Commit icon shown in the query suggestion row |
| `app:suggestionRowLayout` | reference |  | Layout for query suggestion rows |
| `app:queryBackground` | reference |  | Background for the section containing the search query |
| `app:submitBackground` | reference |  | Background for the section containing the action (e.g. voice search) |
| `app:android:focusable` |  |  | Boolean that controls whether a view can take focus. By default the user can not move focus to a view; by setting this attribute to true the view is allowed to take focus. This value does not impact the behavior of directly calling android.view.View#requestFocus, which will always request focus regardless of this view. It only impacts where focus navigation will try to move focus. |


#### `ActivityChooserView` （2 个）


Attrbitutes for a ActivityChooserView.


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:initialActivityCount` | string |  | The maximal number of items initially shown in the activity list. |
| `app:expandActivityOverflowButtonDrawable` | reference |  | The drawable to show in the button for expanding the activities overflow popup. Note: Clients would like to set this drawable as a clue about the action the chosen activity will perform. For example, if share activity is to be chosen the drawable should give a clue that sharing is to be performed. |


#### `AppCompatTextView` （22 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:textAllCaps` | reference\|boolean |  | Present the text in ALL CAPS. This may use a small-caps form when available. |
| `app:textLocale` | string |  | Set the textLocale by a comma-separated language tag string, for example "ja-JP,zh-CN". This attribute only takes effect on API 21 and above. Before API 24, only the first language tag is used. Starting from API 24, the string will be converted into a android.os.LocaleList and then used by android.widget.TextView |
| `app:android:textAppearance` |  |  |  |
| `app:autoSizeTextType` | enum | none / uniform | Specify the type of auto-size. Note that this feature is not supported by EditText, works only for TextView. |
| `app:autoSizeStepGranularity` | dimension |  | Specify the auto-size step size if `autoSizeTextType` is set to `uniform`. The default is 1px. Overwrites `autoSizePresetSizes` if set. |
| `app:autoSizePresetSizes` | reference |  | Resource array of dimensions to be used in conjunction with `autoSizeTextType` set to `uniform`. Overrides `autoSizeStepGranularity` if set. |
| `app:autoSizeMinTextSize` | dimension |  | The minimum text size constraint to be used when auto-sizing text. |
| `app:autoSizeMaxTextSize` | dimension |  | The maximum text size constraint to be used when auto-sizing text. |
| `app:fontFamily` | string |  | The attribute for the font family. |
| `app:lineHeight` | dimension |  | Explicit height between lines of text. If set, this will override the values set for lineSpacingExtra and lineSpacingMultiplier. |
| `app:firstBaselineToTopHeight` | dimension |  | Distance from the top of the TextView to the first text baseline. If set, this overrides the value set for paddingTop. |
| `app:lastBaselineToBottomHeight` | dimension |  | Distance from the bottom of the TextView to the last text baseline. If set, this overrides the value set for paddingBottom. |
| `app:fontVariationSettings` | string |  | OpenType font variation settings, available after api 26. |
| `app:drawableLeftCompat` | reference |  | Compound drawables allowing the use of vector drawable when running on older versions of the platform. |
| `app:drawableTopCompat` | reference |  |  |
| `app:drawableRightCompat` | reference |  |  |
| `app:drawableBottomCompat` | reference |  |  |
| `app:drawableStartCompat` | reference |  |  |
| `app:drawableEndCompat` | reference |  |  |
| `app:drawableTint` | color |  | Tint to apply to the compound (left, top, etc.) drawables. |
| `app:drawableTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the compound (left, top, etc.) drawables tint. |
| `app:emojiCompatEnabled` | boolean |  | Display the emoji if emojicompat has this character for emoji not on the system |


#### `LinearLayoutCompat` （9 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:android:orientation` |  |  | Should the layout be a column or a row? Use "horizontal" for a row, "vertical" for a column. The default is horizontal. |
| `app:android:gravity` |  |  |  |
| `app:android:baselineAligned` |  |  | When set to false, prevents the layout from aligning its children's baselines. This attribute is particularly useful when the children use different values for gravity. The default value is true. |
| `app:android:baselineAlignedChildIndex` |  |  | When a linear layout is part of another layout that is baseline aligned, it can specify which of its children to baseline align to (that is, which child TextView). |
| `app:android:weightSum` |  |  | Defines the maximum weight sum. If unspecified, the sum is computed by adding the layout_weight of all of the children. This can be used for instance to give a single child 50% of the total available space by giving it a layout_weight of 0.5 and setting the weightSum to 1.0. |
| `app:measureWithLargestChild` | boolean |  | When set to true, all children with a weight will be considered having the minimum size of the largest child. If false, all children are measured normally. |
| `app:divider` | reference |  | Specifies the drawable used for item dividers. |
| `app:showDividers` | flag | none / beginning / middle / end | Setting for which dividers to show. |
| `app:dividerPadding` | dimension |  | Size of padding on either end of a divider. |


#### `LinearLayoutCompat_Layout` （4 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:android:layout_width` |  |  |  |
| `app:android:layout_height` |  |  |  |
| `app:android:layout_weight` |  |  |  |
| `app:android:layout_gravity` |  |  |  |


#### `Toolbar` （30 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:titleTextAppearance` | reference |  |  |
| `app:subtitleTextAppearance` | reference |  |  |
| `app:title` | string |  | Specifies title text used for navigationMode="normal" |
| `app:subtitle` | string |  | Specifies subtitle text used for navigationMode="normal" |
| `app:android:gravity` |  |  |  |
| `app:titleMargin` | dimension |  | Specifies extra space on the left, start, right and end sides of the toolbar's title. Margin values should be positive. |
| `app:titleMarginStart` | dimension |  | Specifies extra space on the start side of the toolbar's title. If both this attribute and titleMargin are specified, then this attribute takes precedence. Margin values should be positive. |
| `app:titleMarginEnd` | dimension |  | Specifies extra space on the end side of the toolbar's title. If both this attribute and titleMargin are specified, then this attribute takes precedence. Margin values should be positive. |
| `app:titleMarginTop` | dimension |  | Specifies extra space on the top side of the toolbar's title. If both this attribute and titleMargin are specified, then this attribute takes precedence. Margin values should be positive. |
| `app:titleMarginBottom` | dimension |  | Specifies extra space on the bottom side of the toolbar's title. If both this attribute and titleMargin are specified, then this attribute takes precedence. Margin values should be positive. |
| `app:titleMargins` | dimension |  | {@deprecated Use titleMargin} |
| `app:contentInsetStart` | dimension |  | Minimum inset for content views within a bar. Navigation buttons and menu views are excepted. Only valid for some themes and configurations. |
| `app:contentInsetEnd` | dimension |  | Minimum inset for content views within a bar. Navigation buttons and menu views are excepted. Only valid for some themes and configurations. |
| `app:contentInsetLeft` | dimension |  | Minimum inset for content views within a bar. Navigation buttons and menu views are excepted. Only valid for some themes and configurations. |
| `app:contentInsetRight` | dimension |  | Minimum inset for content views within a bar. Navigation buttons and menu views are excepted. Only valid for some themes and configurations. |
| `app:contentInsetStartWithNavigation` | dimension |  | Minimum inset for content views within a bar when a navigation button is present, such as the Up button. Only valid for some themes and configurations. |
| `app:contentInsetEndWithActions` | dimension |  | Minimum inset for content views within a bar when actions from a menu are present. Only valid for some themes and configurations. |
| `app:maxButtonHeight` | dimension |  |  |
| `app:buttonGravity` | flag | center_vertical / top / bottom |  |
| `app:collapseIcon` | reference |  | Icon drawable to use for the collapse button. |
| `app:collapseContentDescription` | string |  | Text to set as the content description for the collapse button. |
| `app:popupTheme` | reference |  | Reference to a theme that should be used to inflate popups shown by widgets in the action bar. |
| `app:navigationIcon` | reference |  | Icon drawable to use for the navigation button located at the start of the toolbar. |
| `app:navigationContentDescription` | string |  | Text to set as the content description for the navigation button located at the start of the toolbar. |
| `app:logo` | reference |  | Specifies the drawable used for the application logo. |
| `app:logoDescription` | string |  | A content description string to describe the appearance of the associated logo image. |
| `app:titleTextColor` | color |  | A color to apply to the title string. |
| `app:subtitleTextColor` | color |  | A color to apply to the subtitle string. |
| `app:android:minHeight` |  |  |  |
| `app:menu` | reference |  | Menu resource to inflate to be shown in the toolbar |


#### `PopupWindowBackgroundState` （1 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:state_above_anchor` | boolean |  | State identifier indicating the popup will be above the anchor. |


#### `ListPopupWindow` （2 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:android:dropDownVerticalOffset` |  |  | Amount of pixels by which the drop down should be offset vertically. |
| `app:android:dropDownHorizontalOffset` |  |  | Amount of pixels by which the drop down should be offset horizontally. |


#### `PopupWindow` （3 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:overlapAnchor` | boolean |  | Whether the popup window should overlap its anchor view. |
| `app:android:popupBackground` |  |  | Background drawable to use for the dropdown in spinnerMode="dropdown". |
| `app:android:popupAnimationStyle` |  |  |  |


#### `DrawerArrowToggle` （8 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:color` | color |  | The drawing color for the bars |
| `app:spinBars` | boolean |  | Whether bars should rotate or not during transition |
| `app:drawableSize` | dimension |  | The total size of the drawable |
| `app:gapBetweenBars` | dimension |  | The max gap between the bars when they are parallel to each other |
| `app:arrowHeadLength` | dimension |  | The length of the arrow head when formed to make an arrow |
| `app:arrowShaftLength` | dimension |  | The length of the shaft when formed to make an arrow |
| `app:barLength` | dimension |  | The length of the bars when they are parallel to each other |
| `app:thickness` | dimension |  | The thickness (stroke size) for the bar paint |


#### `ViewStubCompat` （3 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:android:layout` |  |  | Supply an identifier for the layout resource to inflate when the ViewStub becomes visible or when forced to do so. The layout resource must be a valid reference to a layout. |
| `app:android:inflatedId` |  |  | Overrides the id of the inflated View with this value. |
| `app:android:id` |  |  | The ID of the group. |


#### `CompoundButton` （4 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:android:button` |  |  |  |
| `app:buttonCompat` | reference |  | Compat attr to load backported drawable types |
| `app:buttonTint` | color |  | Tint to apply to the button drawable. |
| `app:buttonTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the button tint. |


#### `CheckedTextView` （4 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:android:checkMark` |  |  |  |
| `app:checkMarkCompat` | reference |  | Compat attr to load backported drawable types |
| `app:checkMarkTint` | color |  | Tint to apply to the check mark drawable. |
| `app:checkMarkTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the check mark tint. |


#### `SwitchCompat` （14 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:android:thumb` |  |  | Drawable to use as the "thumb" that switches back and forth. |
| `app:thumbTint` | color |  | Tint to apply to the thumb drawable. |
| `app:thumbTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the thumb tint. |
| `app:track` | reference |  | Drawable to use as the "track" that the switch thumb slides within. |
| `app:trackTint` | color |  | Tint to apply to the track. |
| `app:trackTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the track tint. |
| `app:android:textOn` |  |  | Text to use when the switch is in the checked/"on" state. |
| `app:android:textOff` |  |  | Text to use when the switch is in the unchecked/"off" state. |
| `app:thumbTextPadding` | dimension |  | Amount of padding on either side of text within the switch thumb. |
| `app:switchTextAppearance` | reference |  | TextAppearance style for text displayed on the switch thumb. |
| `app:switchMinWidth` | dimension |  | Minimum width for the switch component |
| `app:switchPadding` | dimension |  | Minimum space between the switch and caption text |
| `app:splitTrack` | boolean |  | Whether to split the track and leave a gap for the thumb drawable. |
| `app:showText` | boolean |  | Whether to draw on/off text. |


#### `TextAppearance` （16 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:android:textSize` |  |  |  |
| `app:android:textColor` |  |  |  |
| `app:android:textColorHint` |  |  |  |
| `app:android:textColorLink` |  |  |  |
| `app:android:textStyle` |  |  |  |
| `app:android:textFontWeight` |  |  |  |
| `app:android:typeface` |  |  |  |
| `app:android:fontFamily` |  |  |  |
| `app:fontFamily` | string |  | The attribute for the font family. |
| `app:textAllCaps` | reference\|boolean |  | Present the text in ALL CAPS. This may use a small-caps form when available. |
| `app:textLocale` | string |  | Set the textLocale by a comma-separated language tag string, for example "ja-JP,zh-CN". This attribute only takes effect on API 21 and above. Before API 24, only the first language tag is used. Starting from API 24, the string will be converted into a android.os.LocaleList and then used by android.widget.TextView |
| `app:android:shadowColor` |  |  |  |
| `app:android:shadowDy` |  |  |  |
| `app:android:shadowDx` |  |  |  |
| `app:android:shadowRadius` |  |  |  |
| `app:fontVariationSettings` | string |  | OpenType font variation settings, available after api 26. |


#### `AlertDialog` （8 个）


The set of attributes that describe a AlertDialog's theme.


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:android:layout` |  |  | Supply an identifier for the layout resource to inflate when the ViewStub becomes visible or when forced to do so. The layout resource must be a valid reference to a layout. |
| `app:buttonPanelSideLayout` | reference |  |  |
| `app:listLayout` | reference |  |  |
| `app:multiChoiceItemLayout` | reference |  |  |
| `app:singleChoiceItemLayout` | reference |  |  |
| `app:listItemLayout` | reference |  |  |
| `app:showTitle` | boolean |  |  |
| `app:buttonIconDimen` | dimension |  |  |


#### `ButtonBarLayout` （1 个）


@hide


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:allowStacking` | boolean |  | Whether to automatically stack the buttons when there is not enough space to lay them out side-by-side. |


#### `AppCompatImageView` （4 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:android:src` |  |  |  |
| `app:srcCompat` | reference |  | Sets a drawable as the content of this ImageView. Allows the use of vector drawable when running on older versions of the platform. |
| `app:tint` | color |  | Tint to apply to the image source. |
| `app:tintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the image source tint. |


#### `AppCompatSeekBar` （4 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:android:thumb` |  |  | Drawable to use as the "thumb" that switches back and forth. |
| `app:tickMark` | reference |  | Drawable displayed at each progress position on a seekbar. |
| `app:tickMarkTint` | color |  | Tint to apply to the tick mark drawable. |
| `app:tickMarkTintMode` | enum | src_over / src_in / src_atop / multiply / screen / add | Blending mode used to apply the tick mark tint. |


#### `AppCompatTextHelper` （7 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:android:drawableLeft` |  |  |  |
| `app:android:drawableTop` |  |  |  |
| `app:android:drawableRight` |  |  |  |
| `app:android:drawableBottom` |  |  |  |
| `app:android:drawableStart` |  |  |  |
| `app:android:drawableEnd` |  |  |  |
| `app:android:textAppearance` |  |  |  |


#### `RecycleListView` （2 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:paddingBottomNoButtons` | dimension |  | Bottom padding to use when no buttons are present. |
| `app:paddingTopNoTitle` | dimension |  | Top padding to use when no title is present. |


### 2.3 coordinatorlayout — androidx.coordinatorlayout.widget.CoordinatorLayout


协调布局，用于 AppBarLayout / FloatingActionButton 联动。


#### `CoordinatorLayout` （2 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:keylines` | reference |  | A reference to an array of integers representing the locations of horizontal keylines in dp from the starting edge. Child views can refer to these keylines for alignment using layout_keyline="index" where index is a 0-based index into this array. |
| `app:statusBarBackground` | color\|reference |  | Drawable to display behind the status bar when the view is set to draw behind it. |


#### `CoordinatorLayout_Layout` （7 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:android:layout_gravity` |  |  |  |
| `app:layout_behavior` | string |  | The class name of a Behavior class defining special runtime behavior for this child view. |
| `app:layout_anchor` | reference |  | The id of an anchor view that this view should position relative to. |
| `app:layout_keyline` | integer |  | The index of a keyline this view should position relative to. android:layout_gravity will affect how the view aligns to the specified keyline. |
| `app:layout_anchorGravity` | flag | top / bottom / left / right / center_vertical / fill_vertical / center_horizontal / fill_horizontal / center / fill / clip_vertical / clip_horizontal / start / end | Specifies how an object should position relative to an anchor, on both the X and Y axes, within its parent's bounds. |
| `app:layout_insetEdge` | enum | none / top / bottom / left / right / start / end | Specifies how this view insets the CoordinatorLayout and make some other views dodge it. |
| `app:layout_dodgeInsetEdges` | flag | none / top / bottom / left / right / start / end / all | Specifies how this view dodges the inset edges of the CoordinatorLayout. |


### 2.4 recyclerview — androidx.recyclerview.widget.RecyclerView


列表控件，属性较少（多数行为由 LayoutManager / Adapter 控制）。


#### `RecyclerView` （13 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:layoutManager` | string |  | Class name of the Layout Manager to be used. The class must ext androidx.recyclerview.widget.RecyclerViewView$LayoutManager and have either a default constructor or constructor with the signature (android.content.Context, android.util.AttributeSet, int, int). If the name starts with a '.', application package is prefixed. Else, if the name contains a '.', the classname is assumed to be a full class name. Else, the recycler view package naandroidx.appcompat.widgetdget) is prefixed. |
| `app:android:orientation` |  |  |  |
| `app:android:descendantFocusability` |  |  |  |
| `app:android:clipToPadding` |  |  |  |
| `app:spanCount` | integer |  |  |
| `app:reverseLayout` | boolean |  |  |
| `app:stackFromEnd` | boolean |  |  |
| `app:fastScrollEnabled` | boolean |  |  |
| `app:fastScrollVerticalThumbDrawable` | reference |  |  |
| `app:fastScrollVerticalTrackDrawable` | reference |  |  |
| `app:fastScrollHorizontalThumbDrawable` | reference |  |  |
| `app:fastScrollHorizontalTrackDrawable` | reference |  |  |
| `app:isScrollToTopEnabled` | boolean |  | Defines whether the RecyclerView should consume scroll-to-top events or not. |


### 2.5 swiperefreshlayout — androidx.swiperefreshlayout.widget.SwipeRefreshLayout


下拉刷新容器。


#### `SwipeRefreshLayout` （1 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:swipeRefreshLayoutProgressSpinnerBackgroundColor` | color |  | Background color for SwipeRefreshLayout progress spinner. |


### 2.6 drawerlayout — androidx.drawerlayout.widget.DrawerLayout


侧滑抽屉布局。


#### `DrawerLayout` （1 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:elevation` | dimension |  | The height difference between the drawer and the base surface. Only takes effect on API 21 and above |


### 2.7 viewpager2 — androidx.viewpager2.widget.ViewPager2


分页滑动容器。


#### `ViewPager2` （1 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:android:orientation` |  |  |  |


### 2.8 fragment — androidx.fragment.app.FragmentContainerView


Fragment 容器视图。


#### `Fragment` （3 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:android:name` |  |  |  |
| `app:android:id` |  |  |  |
| `app:android:tag` |  |  |  |


#### `FragmentContainerView` （2 个）


| 属性 | 类型 | 可选值 | 说明 |
|------|------|--------|------|
| `app:android:name` |  |  |  |
| `app:android:tag` |  |  |  |


---


## 3. enum / flag 完整取值


### constraintlayout


#### `app:animateCircleAngleTo` — enum（取其一）


| 取值 | 常量值 |
|------|--------|
| `bestChoice` | 0 |
| `closest` | 1 |
| `clockwise` | 2 |
| `antiClockwise` | 3 |
| `constraint` | 4 |


#### `app:arcMode` — enum（取其一）


| 取值 | 常量值 |
|------|--------|
| `startVertical` | 0 |
| `startHorizontal` | 1 |
| `flip` | 2 |


#### `app:autoCompleteMode` — enum（取其一）


| 取值 | 常量值 |
|------|--------|
| `continuousVelocity` | 0 |
| `spring` | 1 |


#### `app:autoTransition` — enum（取其一）


| 取值 | 常量值 |
|------|--------|
| `none` | 0 |
| `jumpToStart` | 1 |
| `jumpToEnd` | 2 |
| `animateToStart` | 3 |
| `animateToEnd` | 4 |


#### `app:barrierDirection` — enum（取其一）


Indicate the type of barrier


| 取值 | 常量值 |
|------|--------|
| `left` | 0 |
| `right` | 1 |
| `top` | 2 |
| `bottom` | 3 |
| `start` | 5 |
| `end` | 6 |


#### `app:carousel_emptyViewsBehavior` — enum（取其一）


| 取值 | 常量值 |
|------|--------|
| `invisible` | 4 |
| `gone` | 8 |


#### `app:carousel_touchUpMode` — enum（取其一）


| 取值 | 常量值 |
|------|--------|
| `immediateStop` | 1 |
| `carryVelocity` | 2 |


#### `app:clickAction` — flag（可 `|` 组合）


| 取值 | 位值 |
|------|------|
| `toggle` | 0x0011 |
| `transitionToEnd` | 0x0001 |
| `transitionToStart` | 0x0010 |
| `jumpToEnd` | 0x100 |
| `jumpToStart` | 0x1000 |


#### `app:constraintRotate` — enum（取其一）


| 取值 | 常量值 |
|------|--------|
| `none` | 0 |
| `right` | 1 |
| `left` | 2 |
| `x_right` | 3 |
| `x_left` | 4 |


#### `app:curveFit` — enum（取其一）


| 取值 | 常量值 |
|------|--------|
| `spline` | 0 |
| `linear` | 1 |


#### `app:dragDirection` — enum（取其一）


============== TouchResponse ==============


| 取值 | 常量值 |
|------|--------|
| `dragUp` | 0 |
| `dragDown` | 1 |
| `dragLeft` | 2 |
| `dragRight` | 3 |
| `dragStart` | 4 |
| `dragEnd` | 5 |
| `dragClockwise` | 6 |
| `dragAnticlockwise` | 7 |


#### `app:drawPath` — enum（取其一）


| 取值 | 常量值 |
|------|--------|
| `none` | 0 |
| `path` | 1 |
| `pathRelative` | 2 |
| `deltaRelative` | 3 |
| `asConfigured` | 4 |
| `rectangles` | 5 |


#### `app:flow_firstHorizontalStyle` — enum（取其一）


| 取值 | 常量值 |
|------|--------|
| `spread` | 0 |
| `spread_inside` | 1 |
| `packed` | 2 |


#### `app:flow_firstVerticalStyle` — enum（取其一）


| 取值 | 常量值 |
|------|--------|
| `spread` | 0 |
| `spread_inside` | 1 |
| `packed` | 2 |


#### `app:flow_horizontalAlign` — enum（取其一）


| 取值 | 常量值 |
|------|--------|
| `start` | 0 |
| `end` | 1 |
| `center` | 2 |


#### `app:flow_horizontalStyle` — enum（取其一）


=============================== Start Flow =============================== set the style for how Flow layout its elements


| 取值 | 常量值 |
|------|--------|
| `spread` | 0 |
| `spread_inside` | 1 |
| `packed` | 2 |


#### `app:flow_lastHorizontalStyle` — enum（取其一）


| 取值 | 常量值 |
|------|--------|
| `spread` | 0 |
| `spread_inside` | 1 |
| `packed` | 2 |


#### `app:flow_lastVerticalStyle` — enum（取其一）


| 取值 | 常量值 |
|------|--------|
| `spread` | 0 |
| `spread_inside` | 1 |
| `packed` | 2 |


#### `app:flow_verticalAlign` — enum（取其一）


| 取值 | 常量值 |
|------|--------|
| `top` | 0 |
| `bottom` | 1 |
| `center` | 2 |
| `baseline` | 3 |


#### `app:flow_verticalStyle` — enum（取其一）


| 取值 | 常量值 |
|------|--------|
| `spread` | 0 |
| `spread_inside` | 1 |
| `packed` | 2 |


#### `app:flow_wrapMode` — enum（取其一）


define how Flow deal with wrapping elements


| 取值 | 常量值 |
|------|--------|
| `none` | 0 |
| `chain` | 1 |
| `aligned` | 2 |
| `chain2` | 3 |


#### `app:grid_orientation` — enum（取其一）


| 取值 | 常量值 |
|------|--------|
| `horizontal` | 0 |
| `vertical` | 1 |


#### `app:keyPositionType` — enum（取其一）


How this keyframe's deviation for linear path is calculated.


| 取值 | 常量值 |
|------|--------|
| `deltaRelative` | 0 |
| `pathRelative` | 1 |
| `parentRelative` | 2 |
| `axisRelative` | 3 |


#### `app:layoutDuringTransition` — enum（取其一）


| 取值 | 常量值 |
|------|--------|
| `ignoreRequest` | 0 |
| `honorRequest` | 1 |
| `callMeasure` | 2 |


#### `app:layout_constraintBaseline_toBaselineOf` — enum（取其一）


Constrains the baseline of this view to the baseline of the given view ID.


| 取值 | 常量值 |
|------|--------|
| `parent` | 0 |


#### `app:layout_constraintBaseline_toBottomOf` — enum（取其一）


Constrains the baseline of this view to the bottom of the given view ID.


| 取值 | 常量值 |
|------|--------|
| `parent` | 0 |


#### `app:layout_constraintBaseline_toTopOf` — enum（取其一）


Constrains the baseline of this view to the top of the given view ID.


| 取值 | 常量值 |
|------|--------|
| `parent` | 0 |


#### `app:layout_constraintBottom_toBottomOf` — enum（取其一）


Constrains the bottom edge of this view to the bottom edge of the given view ID.


| 取值 | 常量值 |
|------|--------|
| `parent` | 0 |


#### `app:layout_constraintBottom_toTopOf` — enum（取其一）


Constrains the bottom edge of this view to the top edge of the given view ID.


| 取值 | 常量值 |
|------|--------|
| `parent` | 0 |


#### `app:layout_constraintEnd_toEndOf` — enum（取其一）


Constrains the end edge of this view to the end edge of the given view ID.


| 取值 | 常量值 |
|------|--------|
| `parent` | 0 |


#### `app:layout_constraintEnd_toStartOf` — enum（取其一）


Constrains the end edge of this view to the start edge of the given view ID.


| 取值 | 常量值 |
|------|--------|
| `parent` | 0 |


#### `app:layout_constraintHeight` — enum（取其一）


allows to specify vertical dimension constraints in a more expressive way


| 取值 | 常量值 |
|------|--------|
| `match_parent` | -1 |
| `wrap_content` | -2 |
| `match_constraint` | -3 |
| `wrap_content_constrained` | -4 |


#### `app:layout_constraintHeight_default` — enum（取其一）


Specify the style of match constraint


| 取值 | 常量值 |
|------|--------|
| `spread` | 0 |
| `wrap` | 1 |
| `percent` | 2 |


#### `app:layout_constraintHeight_max` — enum（取其一）


| 取值 | 常量值 |
|------|--------|
| `wrap` | -2 |


#### `app:layout_constraintHeight_min` — enum（取其一）


| 取值 | 常量值 |
|------|--------|
| `wrap` | -2 |


#### `app:layout_constraintHorizontal_chainStyle` — enum（取其一）


Set a chain to be packed or not. If true and the widget is the first element of a chain, the chain will not spread, and the bias will affect the position of the chain elements. It will only work if all elements have a set size (i.e. not MATCH_CONSTRAINT)


| 取值 | 常量值 |
|------|--------|
| `spread` | 0 |
| `spread_inside` | 1 |
| `packed` | 2 |


#### `app:layout_constraintLeft_toLeftOf` — enum（取其一）


| 取值 | 常量值 |
|------|--------|
| `parent` | 0 |


#### `app:layout_constraintLeft_toRightOf` — enum（取其一）


Constrains the left edge of this view to the right edge of the given view ID.


| 取值 | 常量值 |
|------|--------|
| `parent` | 0 |


#### `app:layout_constraintRight_toLeftOf` — enum（取其一）


Constrains the right edge of this view to the left edge of the given view ID.


| 取值 | 常量值 |
|------|--------|
| `parent` | 0 |


#### `app:layout_constraintRight_toRightOf` — enum（取其一）


Constrains the right edge of this view to the right edge of the given view ID.


| 取值 | 常量值 |
|------|--------|
| `parent` | 0 |


#### `app:layout_constraintStart_toEndOf` — enum（取其一）


Constrains the start edge of this view to the end edge of the given view ID.


| 取值 | 常量值 |
|------|--------|
| `parent` | 0 |


#### `app:layout_constraintStart_toStartOf` — enum（取其一）


Constrains the start edge of this view to the start edge of the given view ID.


| 取值 | 常量值 |
|------|--------|
| `parent` | 0 |


#### `app:layout_constraintTop_toBottomOf` — enum（取其一）


Constrains the top edge of this view to the bottom edge of the given view ID.


| 取值 | 常量值 |
|------|--------|
| `parent` | 0 |


#### `app:layout_constraintTop_toTopOf` — enum（取其一）


Constrains the top edge of this view to the top edge of the given view ID.


| 取值 | 常量值 |
|------|--------|
| `parent` | 0 |


#### `app:layout_constraintVertical_chainStyle` — enum（取其一）


Set a chain to be packed or not. If true and the widget is the first element of a chain, the chain will not spread, and the bias will affect the position of the chain elements. It will only work if all elements have a set size (i.e. not MATCH_CONSTRAINT)


| 取值 | 常量值 |
|------|--------|
| `spread` | 0 |
| `spread_inside` | 1 |
| `packed` | 2 |


#### `app:layout_constraintWidth` — enum（取其一）


allows to specify horizontal dimension constraints in a more expressive way


| 取值 | 常量值 |
|------|--------|
| `match_parent` | -1 |
| `wrap_content` | -2 |
| `match_constraint` | -3 |
| `wrap_content_constrained` | -4 |


#### `app:layout_constraintWidth_default` — enum（取其一）


Specify the style of match constraint


| 取值 | 常量值 |
|------|--------|
| `spread` | 0 |
| `wrap` | 1 |
| `percent` | 2 |


#### `app:layout_constraintWidth_max` — enum（取其一）


| 取值 | 常量值 |
|------|--------|
| `wrap` | -2 |


#### `app:layout_constraintWidth_min` — enum（取其一）


| 取值 | 常量值 |
|------|--------|
| `wrap` | -2 |


#### `app:layout_optimizationLevel` — flag（可 `|` 组合）


Used to set the type of optimization we apply. This is a mask.


| 取值 | 位值 |
|------|------|
| `none` | 0 |
| `legacy` | 0 |
| `standard` | 257 |
| `direct` | 1 |
| `barrier` | 2 |
| `chains` | 4 |
| `dimensions` | 8 |
| `ratio` | 16 |
| `groups` | 32 |
| `graph` | 64 |
| `graph_wrap` | 128 |
| `cache_measures` | 256 |
| `dependency_ordering` | 512 |
| `grouping` | 1024 |


#### `app:layout_wrapBehaviorInParent` — enum（取其一）


controls how a widget is taken in account for the wrap computation of the layout default is included


| 取值 | 常量值 |
|------|--------|
| `included` | 0 |
| `horizontal_only` | 1 |
| `vertical_only` | 2 |
| `skipped` | 3 |


#### `app:motionDebug` — enum（取其一）


| 取值 | 常量值 |
|------|--------|
| `NO_DEBUG` | 0 |
| `SHOW_PROGRESS` | 1 |
| `SHOW_PATH` | 2 |
| `SHOW_ALL` | 3 |


#### `app:motionEffect_move` — enum（取其一）


| 取值 | 常量值 |
|------|--------|
| `auto` | -1 |
| `north` | 0 |
| `south` | 1 |
| `east` | 2 |
| `west` | 3 |


#### `app:motionInterpolator` — enum（取其一）


| 取值 | 常量值 |
|------|--------|
| `easeInOut` | 0 |
| `easeIn` | 1 |
| `easeOut` | 2 |
| `linear` | 3 |
| `bounce` | 4 |
| `overshoot` | 5 |
| `anticipate` | 6 |


#### `app:nestedScrollFlags` — flag（可 `|` 组合）


| 取值 | 位值 |
|------|------|
| `none` | 0 |
| `disablePostScroll` | 1 |
| `disableScroll` | 2 |
| `supportScrollUp` | 4 |


#### `app:onStateTransition` — enum（取其一）


===================================ViewTransitions==================================


| 取值 | 常量值 |
|------|--------|
| `actionDown` | 1 |
| `actionUp` | 2 |
| `actionDownUp` | 3 |
| `sharedValueSet` | 4 |
| `sharedValueUnset` | 5 |


#### `app:onTouchUp` — enum（取其一）


| 取值 | 常量值 |
|------|--------|
| `autoComplete` | 0 |
| `autoCompleteToStart` | 1 |
| `autoCompleteToEnd` | 2 |
| `stop` | 3 |
| `decelerate` | 4 |
| `decelerateAndComplete` | 5 |
| `neverCompleteToStart` | 6 |
| `neverCompleteToEnd` | 7 |


#### `app:pathMotionArc` — enum（取其一）


| 取值 | 常量值 |
|------|--------|
| `none` | 0 |
| `startVertical` | 1 |
| `startHorizontal` | 2 |
| `flip` | 3 |
| `below` | 4 |
| `above` | 5 |


#### `app:pivotAnchor` — enum（取其一）


used by to pick the view about which you can pivot default is self


| 取值 | 常量值 |
|------|--------|
| `parent` | 0 |


#### `app:placeholder_emptyVisibility` — enum（取其一）


Specify the visibility of a placeholder


| 取值 | 常量值 |
|------|--------|
| `visible` | 0 |
| `invisible` | 4 |
| `gone` | 8 |


#### `app:quantizeMotionInterpolator` — enum（取其一）


| 取值 | 常量值 |
|------|--------|
| `easeInOut` | 0 |
| `easeIn` | 1 |
| `easeOut` | 2 |
| `linear` | 3 |
| `bounce` | 4 |
| `overshoot` | 5 |


#### `app:springBoundary` — flag（可 `|` 组合）


| 取值 | 位值 |
|------|------|
| `overshoot` | 0 |
| `bounceStart` | 1 |
| `bounceEnd` | 2 |
| `bounceBoth` | 3 |


#### `app:telltales_velocityMode` — enum（取其一）


| 取值 | 常量值 |
|------|--------|
| `layout` | 0 |
| `postLayout` | 1 |
| `staticPostLayout` | 2 |
| `staticLayout` | 3 |


#### `app:textureEffect` — enum（取其一）


| 取值 | 常量值 |
|------|--------|
| `none` | 0 |
| `frost` | 1 |


#### `app:touchAnchorSide` — enum（取其一）


| 取值 | 常量值 |
|------|--------|
| `top` | 0 |
| `left` | 1 |
| `right` | 2 |
| `bottom` | 3 |
| `middle` | 4 |
| `start` | 5 |
| `end` | 6 |


#### `app:transitionEasing` — enum（取其一）


Frame Interpolation provide a per key view time interpolation capability This supports linear (default) of cubic-bezier cubic-bezier is of the form cubic-bezier(float,float,float,float) where argument are x1,y1,x2,y2 representing the control on a cubic from 0,0 to 1,1 STANDARD = "cubic(0.4, 0.0, 0.2, 1)"; ACCELERATE = "cubic(0.4, 0.0, 1, 1)"; DECELERATE = "cubic(0.0, 0.0, 0.2, 1)";


| 取值 | 常量值 |
|------|--------|
| `standard` | 0 |
| `accelerate` | 1 |
| `decelerate` | 2 |
| `linear` | 3 |


#### `app:transitionFlags` — flag（可 `|` 组合）


| 取值 | 位值 |
|------|------|
| `none` | 0 |
| `beginOnFirstDraw` | 1 |
| `disableIntraAutoTransition` | 2 |
| `onInterceptTouchReturnSwipe` | 4 |


#### `app:viewTransitionMode` — enum（取其一）


| 取值 | 常量值 |
|------|--------|
| `currentState` | 0 |
| `allStates` | 1 |
| `noState` | 2 |


#### `app:visibilityMode` — enum（取其一）


Tell ConstraintSet and MotionLayout to ignore the visibility of a view


| 取值 | 常量值 |
|------|--------|
| `normal` | 0 |
| `ignore` | 1 |


#### `app:waveShape` — enum（取其一）


| 取值 | 常量值 |
|------|--------|
| `sin` | 0 |
| `square` | 1 |
| `triangle` | 2 |
| `sawtooth` | 3 |
| `reverseSawtooth` | 4 |
| `cos` | 5 |
| `bounce` | 6 |


#### `app:waveVariesBy` — enum（取其一）


| 取值 | 常量值 |
|------|--------|
| `position` | 0 |
| `path` | 1 |


### appcompat


#### `app:actionBarSize` — enum（取其一）


Size of the Action Bar, including the contextual bar used to present Action Modes.


| 取值 | 常量值 |
|------|--------|
| `wrap_content` | 0 |


#### `app:alphabeticModifiers` — flag（可 `|` 组合）


The alphabetic modifier key. This is the modifier when using a keyboard with alphabetic keys. The values should be kept in sync with KeyEvent


| 取值 | 位值 |
|------|------|
| `META` | 0x10000 |
| `CTRL` | 0x1000 |
| `ALT` | 0x02 |
| `SHIFT` | 0x1 |
| `SYM` | 0x4 |
| `FUNCTION` | 0x8 |


#### `app:autoSizeTextType` — enum（取其一）


Specify the type of auto-size. Note that this feature is not supported by EditText, works only for TextView.


| 取值 | 常量值 |
|------|--------|
| `none` | 0 |
| `uniform` | 1 |


#### `app:backgroundTintMode` — enum（取其一）


Blending mode used to apply the background tint.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |
| `add` | 16 |


#### `app:buttonGravity` — flag（可 `|` 组合）


| 取值 | 位值 |
|------|------|
| `center_vertical` | 0x10 |
| `top` | 0x30 |
| `bottom` | 0x50 |


#### `app:buttonTintMode` — enum（取其一）


Blending mode used to apply the button tint.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |
| `add` | 16 |


#### `app:checkMarkTintMode` — enum（取其一）


Blending mode used to apply the check mark tint.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |
| `add` | 16 |


#### `app:displayOptions` — flag（可 `|` 组合）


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


#### `app:drawableTintMode` — enum（取其一）


Blending mode used to apply the compound (left, top, etc.) drawables tint.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |
| `add` | 16 |


#### `app:iconTintMode` — enum（取其一）


Blending mode used to apply the icon tint.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |
| `add` | 16 |


#### `app:navigationMode` — enum（取其一）


The type of navigation to use.


| 取值 | 常量值 |
|------|--------|
| `normal` | 0 |
| `listMode` | 1 |
| `tabMode` | 2 |


#### `app:numericModifiers` — flag（可 `|` 组合）


The numeric modifier key. This is the modifier when using a numeric (e.g., 12-key) keyboard. The values should be kept in sync with KeyEvent


| 取值 | 位值 |
|------|------|
| `META` | 0x10000 |
| `CTRL` | 0x1000 |
| `ALT` | 0x02 |
| `SHIFT` | 0x1 |
| `SYM` | 0x4 |
| `FUNCTION` | 0x8 |


#### `app:showAsAction` — flag（可 `|` 组合）


How this item should display in the Action Bar, if present.


| 取值 | 位值 |
|------|------|
| `never` | 0 |
| `ifRoom` | 1 |
| `always` | 2 |
| `withText` | 4 |
| `collapseActionView` | 8 |


#### `app:showDividers` — flag（可 `|` 组合）


Setting for which dividers to show.


| 取值 | 位值 |
|------|------|
| `none` | 0 |
| `beginning` | 1 |
| `middle` | 2 |
| `end` | 4 |


#### `app:thumbTintMode` — enum（取其一）


Blending mode used to apply the thumb tint.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |
| `add` | 16 |


#### `app:tickMarkTintMode` — enum（取其一）


Blending mode used to apply the tick mark tint.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |
| `add` | 16 |


#### `app:tintMode` — enum（取其一）


Blending mode used to apply the image source tint.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |
| `add` | 16 |


#### `app:trackTintMode` — enum（取其一）


Blending mode used to apply the track tint.


| 取值 | 常量值 |
|------|--------|
| `src_over` | 3 |
| `src_in` | 5 |
| `src_atop` | 9 |
| `multiply` | 14 |
| `screen` | 15 |
| `add` | 16 |


### coordinatorlayout


#### `app:layout_anchorGravity` — flag（可 `|` 组合）


Specifies how an object should position relative to an anchor, on both the X and Y axes, within its parent's bounds.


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


#### `app:layout_dodgeInsetEdges` — flag（可 `|` 组合）


Specifies how this view dodges the inset edges of the CoordinatorLayout.


| 取值 | 位值 |
|------|------|
| `none` | 0x0 |
| `top` | 0x30 |
| `bottom` | 0x50 |
| `left` | 0x03 |
| `right` | 0x05 |
| `start` | 0x00800003 |
| `end` | 0x00800005 |
| `all` | 0x77 |


#### `app:layout_insetEdge` — enum（取其一）


Specifies how this view insets the CoordinatorLayout and make some other views dodge it.


| 取值 | 常量值 |
|------|--------|
| `none` | 0x0 |
| `top` | 0x30 |
| `bottom` | 0x50 |
| `left` | 0x03 |
| `right` | 0x05 |
| `start` | 0x00800003 |
| `end` | 0x00800005 |


---


## 4. 未收录说明


以下组件的属性定义在**其他官方仓库**，本文件未收录，需要时可单独获取：

| 组件 | 官方仓库 |
|------|----------|
| MaterialButton、TextInputLayout、Chip、BottomNavigationView、NavigationView、TabLayout、AppBarLayout、FloatingActionButton、Snackbar、MaterialCardView 等 | `material-components/material-components-android` |
| CardView（cardCornerRadius 等） | `androidx/androidx` → `cardview/`（本轮抓取该路径返回 404，属性极少，核心仅 `cardCornerRadius`、`cardElevation`、`cardBackgroundColor` 等） |
| Compose | 不适用 XML 属性（声明式 UI） |

获取方式示例：
`https://raw.githubusercontent.com/androidx/androidx/androidx-main/<模块>/src/main/res/values/attrs.xml`
