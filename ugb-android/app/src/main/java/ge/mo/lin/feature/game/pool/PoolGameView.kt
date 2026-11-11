package ge.mo.lin.feature.game.pool

import android.annotation.SuppressLint
import android.content.Context
import android.graphics.Bitmap
import android.graphics.BitmapFactory
import android.graphics.Canvas
import android.graphics.Color
import android.graphics.DashPathEffect
import android.graphics.Paint
import android.graphics.Path
import android.graphics.PorterDuff
import android.graphics.PorterDuffXfermode
import android.graphics.RadialGradient
import android.graphics.Rect
import android.graphics.RectF
import android.graphics.Shader
import android.graphics.Typeface
import android.os.HandlerThread
import android.util.AttributeSet
import android.util.Log
import android.view.Choreographer
import android.view.MotionEvent
import android.view.SurfaceHolder
import android.view.SurfaceView
import ge.mo.lin.R
import java.util.Locale
import kotlin.math.abs
import kotlin.math.atan2
import kotlin.math.ceil
import kotlin.math.cos
import kotlin.math.hypot
import kotlin.math.max
import kotlin.math.min
import kotlin.math.sin
import kotlin.math.sqrt
import java.util.Random

/**
 * 台球第 4~10 步合并版：竖长球桌 + 六个袋口 + 中八 16 球 + 拖拽瞄准 + 摩擦 + 进袋
 * + 球球弹性碰撞 + 球杆与瞄准线 + 底部力度滑块（[setPower]）+ 齿轮 1° 微调（[rotateAim]）。
 *
 * 尺寸按真实比例换算：内框 1270×2540mm、外框 1550×2830mm、袋口 83mm、球直径 57.15mm，
 * 以屏幕可用区（宽/高两条约束里更紧的一条）换算成 px，球、袋口、球桌的比例与真实一致。
 *
 * 交互：
 * - 按住球杆尾部/杆身拖动 = 瞄准（出杆方向为母球背离手指，符合握杆手感）；
 * - 底部 SeekBar = 力度 0~100%，点"击球"按钮按当前力度击出；
 * - 桌子两侧齿轮按钮 = 瞄准方向 ±1°；
 * - 规则层（[PoolGameRules]）：轮次、球组、犯规、自由球、8 号球与输赢。
 */
class PoolGameView @JvmOverloads constructor(
    context: Context,
    attrs: AttributeSet? = null,
) : SurfaceView(context, attrs), SurfaceHolder.Callback {

    private val density = resources.displayMetrics.density

    /** 跨线程（触摸/绘制/按钮）共享状态的锁。 */
    private val stateLock = Any()

    // ───────────────────────── 真实尺寸（毫米） ─────────────────────────

    /** 内框（台面绒布）宽：短边。 */
    private val innerWidthMm = 1270f

    /** 内框长：长边。竖屏下就是竖直方向。 */
    private val innerHeightMm = 2540f

    /** 外框宽（含木框）：1270 + 2×140。 */
    private val outerWidthMm = 1550f

    /** 外框高（含木框）：2540 + 2×145。 */
    private val outerHeightMm = 2830f

    /** 袋口宽度（≈ 1.45 倍球径，球放大后仍然进得去）。 */
    private val pocketMouthMm = 124.5f

    /** 球直径：真实中八 57.15mm 的 1.5 倍，手感更清楚。 */
    private val ballDiameterMm = 85.725f

    /**
     * 圆形进袋判定相对真实袋口半径的放大系数。
     * 真实袋口是"开口"而不是圆，贴边长距离进角袋时用纯几何圆会判定过严，放大一点更接近手感。
     */
    private val pocketCaptureFactor = 1.2f

    /**
     * 袋口验收微调：开口与捕获圆同步放大 12%。
     * 角袋 72→80.64、中袋半宽 58→64.96（2240 坐标系单位）；
     * 捕获圆在 Kotlin 侧按 mm 标定：74.70mm→83.66mm（同比例 ×1.12）。
     * 只放大袋口和捕获圆，不改变库边线段、摩擦、角速度和规则。
     */
    private val pocketSizeScale = 1.12f

    // ───────────────────────── 换算后的屏幕几何（px） ─────────────────────────

    @Volatile private var tableLeft = 0f
    @Volatile private var tableTop = 0f
    @Volatile private var tableWidth = 0f
    @Volatile private var tableHeight = 0f

    /** 木框厚度：左右 140mm、上下 145mm。 */
    @Volatile private var railWidthX = 0f
    @Volatile private var railWidthY = 0f

    /**
     * 当前桌子的朝向：true = 横桌（长边 2540 沿 X，中袋在上下两条长边中点），
     * false = 竖桌（长边沿 Y，中袋在左右两条长边中点）。
     * 只由 [layoutTable] 按视口宽高决定，其余坐标全部从它派生。
     */
    @Volatile private var landscapeLayout = false

    /** 竖屏 Activity 内仍按横桌布局（长边沿 X），避免切横屏弄死底下 Chat。 */
    @Volatile private var forceLandscapeTable = false

    /** 顶/底浮层占用的高度（px），球桌布局避开 HUD/控制条。 */
    @Volatile private var chromeTopPx = 0f
    @Volatile private var chromeBottomPx = 0f
    @Volatile private var chromeLeftPx = 0f
    @Volatile private var chromeRightPx = 0f

    @Volatile private var pocketRadius = 0f

    /** 六个袋口的绘制圆心：四角 + 两条长边的中点（长边跟着 [landscapeLayout] 走）。 */
    @Volatile private var pockets: Array<FloatArray> = emptyArray()

    /** 六个袋口的物理捕获中心：角袋、中袋都向台外偏移，球必须真的穿过袋口才落袋。 */
    @Volatile private var pocketCenters: Array<FloatArray> = emptyArray()

    /** 库边线段（ax,ay,bx,by）：在袋口处断开，并带向外张开的袋角斜面。 */
    @Volatile private var cushions: Array<FloatArray> = emptyArray()

    // ───────────────────────── 球与物理参数 ─────────────────────────

    /** 球半径（px），由 [layoutTable] 按真实比例算出。 */
    @Volatile private var ballRadiusPx = 0f

    @Volatile private var cueBall: Ball? = null

    /** 目标球：中八 15 颗（1~7 全色、8 号黑、9~15 花色）。 */
    @Volatile private var objectBalls: List<Ball> = emptyList()

    /** 本局是否已经开过球。 */
    @Volatile private var hasBroken = false

    /** 静止阈值（px/s）：6mm/s × [pxPerMm]，由 [layoutTable] 换算。 */
    @Volatile private var stopThreshold = 4f

    /**
     * 滚动轴静止阈值（px/s）：`|ω_roll|·R` 低于它才认为不转了（文档 §2.5 的 18mm/s）。
     * 只靠线速度判停会把「还在转但走得很慢」的球提前冻住。
     */
    @Volatile private var spinStopThreshold = 0f

    /**
     * 摩擦参数的换算比例尺（px/mm），由 [layoutTable] 按真实台面尺寸算出。
     *
     * 物理量按 docs/specs/web-pool-physics-model.md §2 的 mm 制取值，
     * 进循环前统一乘上它变成 px 制——球半径、袋口、速度都是同一把尺子，
     * 换机型（dp 宽度不同）时手感才不会随屏幕漂移。
     */
    @Volatile private var pxPerMm = 0f

    /** 滑动摩擦减速度（px/s²）：μ_slide = 0.21 × g = 9800mm/s² × [pxPerMm]。 */
    @Volatile private var slideDecelPx = 0f

    /** 滚动阻力减速度（px/s²）：μ_roll = 0.05 × g × [pxPerMm]。 */
    @Volatile private var rollDecelPx = 0f

    /** 滑动/滚动的分界（px/s）：接触点滑移 10mm/s × [pxPerMm]。 */
    @Volatile private var slipThresholdPx = 0f

    /**
     * 力度 100% 对应的出球速度（px/s）：文档满力 [MAX_SPEED_MM] × [pxPerMm]。
     * 与摩擦同样是 mm 制量，比例尺在 [layoutTable] 里量出来后写入，约 4424px/s（≈7.6m/s）。
     */
    @Volatile private var maxSpeed = 0f

    /** 进袋计数（会话累计，重新开球不清零）。 */
    @Volatile private var pocketedCount = 0

    // ───────────────────────── 瞄准与力度 ─────────────────────────

    /** 当前瞄准方向（单位向量），默认朝上。 = 基准方向叠加滑块偏移角。 */
    @Volatile private var aimDx = 0f
    @Volatile private var aimDy = -1f

    /** 粗瞄基准方向：划屏 / 自动瞄准给出，微调滑块的角度叠加在它上面。 */
    private var baseAimDx = 0f
    private var baseAimDy = -1f

    /** 瞄准微调滑块的角度偏移（度），范围 ±AIM_OFFSET_LIMIT，正数顺时针。 */
    @Volatile private var aimOffsetDeg = 0f

    /** 上次通知 UI 的角度（量化到 0.5°），避免每帧都回调。 */
    private var lastAimNotifyQ = Int.MIN_VALUE

    /** 角度变化回调，Activity 用它把滑块位置同步回来（可能在渲染线程触发）。 */
    var onAimOffsetChanged: ((Float) -> Unit)? = null

    /** 用户用拖拽/齿轮改过方向后置位：不再自动朝最近目标球。 */
    @Volatile private var aimLocked = false

    /** 力度 0~1，来自底部 SeekBar。 */
    @Volatile private var power = DEFAULT_POWER

    /**
     * 加塞击点（圆盘归一化坐标）：x 右正、y 下正，模长已夹到 ≤ [SPIN_PAD_LIMIT]。
     * 出杆时 spinA = [spinX]（右塞为正）、spinB = -[spinY]（高杆为正）。
     * 初始 (0,0) = 中心击球，行为与未接加塞前完全一致。
     */
    @Volatile private var spinX = 0f
    @Volatile private var spinY = 0f

    // ───────────────────────── 触摸拖拽 ─────────────────────────

    /** 手指是否正按在台面上瞄准（松手不击球）。 */
    @Volatile private var aiming = false

    private var touchDownX = 0f
    private var touchDownY = 0f
    private var touchDownMs = 0L
    private var touchMoved = false
    private var lastTouchAngle = 0f

    // ───────────────────────── 贴图与渲染缓存 ─────────────────────────

    /** 木框贴图：半分辨率，绘制时拉伸到外框，省内存也够清晰。 */
    @Volatile private var railTexture: Bitmap? = null

    /** 台呢贴图：半分辨率，带绒面颗粒与四周压暗。 */
    @Volatile private var feltTexture: Bitmap? = null

    // ───────────────────────── 球桌整图（res/drawable/pool_table_bg） ─────────────────────────

    /**
     * 球桌整图（木框 + 台面 + 六个袋口都画在里面），拿到台面上一次 drawBitmap 贴完。
     * 原图 3871×6451 全彩约 100MB，必须在后台线程按屏幕尺寸降采样解码。
     */
    @Volatile private var tableBitmap: Bitmap? = null

    /** 是否已经发起过解码（失败就不再反复重试）。 */
    @Volatile private var tableBitmapRequested = false

    /** 解码失败时退回代码绘制，不阻塞也不崩。 */
    @Volatile private var tableBitmapFailed = false

    /**
     * 球桌整图的“屏幕尺寸预缩放缓存”：只包含球桌（含木框/台面/袋口），
     * 横屏旋转也在这里做一次；每帧只做 1:1 的 `drawBitmap`，不再缩放/旋转。
     * 仅在渲染线程读写；布局变化或贴图换源时整体重建。
     */
    private var tableCache: Bitmap? = null
    private var tableCacheSource: Bitmap? = null
    private var tableCacheWidth = 0
    private var tableCacheHeight = 0
    private var tableCacheLandscape = false
    private var tableCacheFailed = false

    /** 原图里外框以外的留白，会随缩放裁掉，见 [tableInset]。 */
    private val tableInset = Rect()

    /**
     * 放球桌之前贴图目标矩形；空 = 按"哪种摆放更省屏幕"的默认逻辑铺满可用区。
     * 目标矩形必须和 [outerWidthMm] / [outerHeightMm] 同比例（用 setTableRect 设置时会校验）。
     */
    private val tableRect = RectF()

    /** 贴图目标矩形按 setTableRect 的设定走，还是按默认逻辑。 */
    private var useExplicitTableRect = false

    private var textureOuterW = 0f
    private var textureOuterH = 0f

    /** 贴图绘制用（双线性过滤 + 复用矩形，避免每帧分配）。 */
    private val texturePaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        isFilterBitmap = true
        isDither = true
    }
    private val srcRect = Rect()
    private val dstRect = RectF()

    /** 背景图贴台外四条边条时复用的源/目标矩形，避免每帧分配。 */
    private val backdropRect = RectF()
    private val backdropSrcRect = Rect()

    /** 背景图按视口 centerCrop 预缩放后的缓存，只在画布尺寸变化时重建。 */
    private var backdropBitmap: Bitmap? = null
    private var backdropW = 0f
    private var backdropH = 0f

    /** 所有球的缓存列表（母球 + 目标球），只在布局时重建，物理循环不再每次 filter。 */
    @Volatile private var ballCache: List<Ball> = emptyList()

    /**
     * 脏标记：只有画面真的变了才 lockCanvas 重绘。
     * 静止且没有动画时渲染线程整帧跳过，省 CPU / GPU / 电量。
     */
    @Volatile private var needsRedraw = true

    /**
     * 帧耗时采样：每 [PERF_SAMPLE_FRAMES] 帧输出一次
     * updateLogic / lockCanvas / drawFrame / unlockCanvasAndPost 的 avg、max、p95。
     */
    private val perfUpdateNs = LongArray(PERF_SAMPLE_FRAMES)
    private val perfLockNs = LongArray(PERF_SAMPLE_FRAMES)
    private val perfDrawNs = LongArray(PERF_SAMPLE_FRAMES)
    private val perfUnlockNs = LongArray(PERF_SAMPLE_FRAMES)
    private var perfSampleCount = 0
    private var perfTableHitFrames = 0
    private var perfTableFallbackFrames = 0

    /** drawFrame 最近一帧是否用了球桌缓存，供采样日志标记。 */
    private var tableCacheHitForPerf = false

    /** -1 未知、0 fallback、1 hit；只在状态切换时打一条日志。 */
    private var tableCacheLoggedMode = -1

    // ───────────────────────── 中八规则状态 ─────────────────────────

    /** 精简版中八规则状态机（轮次 / 球组 / 犯规 / 自由球 / 8 号 / 输赢）。 */
    private val rules = PoolGameRules()

    /** 当前这一杆采集到的事实：首碰、进袋顺序、母球是否进袋、是否碰库。 */
    private val shot = ShotRecord()

    /** 是否有一杆在飞（击出后到全部球停下为止）。 */
    @Volatile private var shotInProgress = false

    /** 自由球：是否正按着母球拖动放置。 */
    @Volatile private var placingCue = false

    /** 自由球：母球是否已经放好（放好后触摸改为瞄准，不再拖球）。 */
    @Volatile private var cuePlaced = false

    // ───────────────────────── 联机同步 / 出杆动画 ─────────────────────────

    /** 本杆出球后经过的物理子步数（1/600s 一步）；联机帧按它对齐时间轴。 */
    @Volatile private var shotStep = 0L

    /** 本局第几杆：每次出杆 +1，随快照同步；对端据此区分新杆与旧帧。 */
    @Volatile private var shotNo = 0

    /** 当前这杆是对端出的（本地只回放物理、不裁决规则，等权威结算）。 */
    @Volatile private var remoteReplay = false

    /** 一帧对端滚动快照（已解析），由渲染线程在本地步数追到它时套用。 */
    private class SyncFrame(
        val shotNo: Int,
        val step: Long,
        val n: IntArray,
        val nx: FloatArray,
        val ny: FloatArray,
        val vx: FloatArray,
        val vy: FloatArray,
        val wx: FloatArray,
        val wy: FloatArray,
        val wz: FloatArray,
        val pocketed: BooleanArray,
    )

    @Volatile private var pendingFrame: SyncFrame? = null

    /** 本帧还有平滑插值没走完（对端瞄准、校正残差），下一帧继续画。 */
    @Volatile private var visualsPending = false

    /** 对端瞄准平滑：目标方向/力度，渲染线程按指数插值追过去。 */
    @Volatile private var remoteAimTargetX = 0f
    @Volatile private var remoteAimTargetY = 0f
    @Volatile private var remotePowerTarget = 0f
    @Volatile private var remoteAimActive = false

    /** 对端摆自由球的预览目标（台面归一化坐标）。 */
    @Volatile private var remotePlaceNx = -1f
    @Volatile private var remotePlaceNy = -1f

    /** 出杆动画：球杆先微收再推出，杆头碰到母球那一刻才真正出球。 */
    @Volatile private var strikeAnimStartNs = 0L
    @Volatile private var strikeAnimActive = false
    private var launchVx = 0f
    private var launchVy = 0f
    private var launchWx = 0f
    private var launchWy = 0f
    private var launchWz = 0f
    private var strikeAnimPower = 0f

    // ───────────────────────── 画笔 ─────────────────────────

    private val railPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        style = Paint.Style.FILL
        color = RAIL_COLOR
    }

    private val feltPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        style = Paint.Style.FILL
        color = FELT_COLOR
    }

    private val headStringPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        style = Paint.Style.STROKE
        strokeWidth = 1f * density
        color = HEAD_STRING_COLOR
    }

    private val pocketPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        style = Paint.Style.FILL
        color = POCKET_COLOR
    }

    /** 袋口向木框方向的"开口"（粗圆头线段画成胶囊形）。 */
    private val pocketArmPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        style = Paint.Style.STROKE
        strokeCap = Paint.Cap.ROUND
        color = POCKET_COLOR
    }

    /** 花色球的白底（无阴影，投影由预渲染的阴影贴图单独负责）。 */
    private val ballBodyPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        style = Paint.Style.FILL
        color = Color.WHITE
    }

    /** 花色球的色带。 */
    private val bandPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        style = Paint.Style.FILL
    }

    /** 目标球编号圆盘底色（白）。 */
    private val ballNumberBgPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        style = Paint.Style.FILL
        color = Color.WHITE
    }

    /** 目标球编号数字（黑）。 */
    private val ballNumberPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        color = Color.BLACK
        textAlign = Paint.Align.CENTER
        typeface = android.graphics.Typeface.DEFAULT_BOLD
    }

    /**
     * 号码预渲染：1..15 每个号码一张“白色号码盘 + 数字”小图，大小随 [Ball.radius]。
     * 绘制时只贴图，不再每帧 drawCircle + drawText + toString()。
     * 仅在渲染线程读写；球半径变化时整组重建。
     */
    private val numberBitmaps = arrayOfNulls<Bitmap>(16)
    private var numberBitmapDiscR = 0f
    private var numberBitmapFailed = false

    /**
     * 号码的十进制文本，构造时一次算好。
     * 绘制路径（含 sprite 失败时的文字兜底）只查表，不再出现 Int.toString() 的每帧分配。
     */
    private val numberLabels = Array(16) { it.toString() }

    /**
     * 球阴影预渲染：软件画布上 setShadowLayer 每次调用都要做高斯模糊，
     * 16 颗球 = 每帧 16 次。这里把模糊结果烘成一张 ARGB 小图（只含圆外投影环），
     * 每帧退化为一次 drawBitmap，零模糊、零分配。
     */
    private var shadowSprite: Bitmap? = null
    private var shadowSpriteRadius = 0f
    private var shadowSpriteFailed = false

    /**
     * 目标球 sprite：阴影环 + 球体 + 花色带 + 号码盘烘成一张图，按球号缓存。
     * 颜色由 [numberedBallColor] 从球号决定，所以球号就是天然的缓存键。
     */
    private val objectBallSprites = arrayOfNulls<Bitmap>(16)
    private var objectBallSpriteRadius = 0f
    private var objectBallSpriteFailed = false

    /** 瞄准线：虚线，从母球指向目标。 */
    private val aimLinePaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        style = Paint.Style.STROKE
        strokeWidth = 1.6f * density
        color = AIM_LINE_COLOR
        pathEffect = DashPathEffect(floatArrayOf(9f * density, 7f * density), 0f)
    }

    /** 幽灵球（母球撞上目标球那一刻的位置）。 */
    private val ghostPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        style = Paint.Style.STROKE
        strokeWidth = 1.4f * density
        color = GHOST_COLOR
    }

    /** 目标球被撞后的预测轨迹。 */
    private val predictPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        style = Paint.Style.STROKE
        strokeWidth = 2.2f * density
        strokeCap = Paint.Cap.ROUND
        color = PREDICT_COLOR
        pathEffect = DashPathEffect(floatArrayOf(12f * density, 9f * density), 0f)
    }

    /** 球杆前段（浅色杆身）。 */
    private val cueShaftPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        style = Paint.Style.STROKE
        strokeWidth = 5f * density
        strokeCap = Paint.Cap.ROUND
        color = CUE_SHAFT_COLOR
    }

    /** 球杆后段（深色杆尾）。 */
    private val cueButtPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        style = Paint.Style.STROKE
        strokeWidth = 8f * density
        strokeCap = Paint.Cap.ROUND
        color = CUE_BUTT_COLOR
    }

    /** pool_cue.png 贴图：杆头在图片顶端，绘制前按 alpha 裁掉四周透明留白。 */
    private val cueBitmapPaint = Paint(Paint.FILTER_BITMAP_FLAG)
    private val cueSrcRect = Rect()
    private val cueDstRect = RectF()
    private var cueBitmap: Bitmap? = null
    private var cueBitmapCrop: Rect? = null
    private var cueBitmapTipX = 0f
    private var cueBitmapLoaded = false


    /** 花色球的圆形裁剪路径。 */
    private val stripeClipPath = Path()

    /** 逐像素 3D 球（滚动号码/花色带/高光）；只在渲染线程使用。 */
    private val ballRenderer = PoolBallRenderer()

    /** 落袋动画：球被捕获后向袋心收缩淡出（仅渲染线程读写）。 */
    private class PocketFx(val ball: Ball, val x: Float, val y: Float, val px: Float, val py: Float, val startNs: Long)
    private val pocketFx = ArrayList<PocketFx>(8)
    private val fxPaint = Paint(Paint.FILTER_BITMAP_FLAG or Paint.ANTI_ALIAS_FLAG)
    private val fxRect = RectF()

    private var renderThread: RenderThread? = null
    private var previousTableWidth = 0f
    private var previousTableHeight = 0f

    init {
        // 单机也随机先手；联机由服务端掷硬币后通过 seedCurrentSeat 覆盖
        rules.reset(randomSeat())
        holder.addCallback(this)
        setWillNotDraw(true)
        isClickable = true
        isFocusable = false
    }

    // ───────────────────────── 对外接口（Activity 调用） ─────────────────────────

    /**
     * 重新开球：所有球（含已经进袋）都停下时，母球放回开球点、目标球回初始摆位。
     * @return true = 已重置；false = 还有球在动或正在拖拽，忽略本次点击。
     */
    fun resetBallsIfStopped(): Boolean = synchronized(stateLock) {
        val cue = cueBall ?: return@synchronized false
        if (anyBallMoving() || strikeAnimActive) return@synchronized false

        cue.pocketed = false
        if (isCueSpotFree()) {
            placeBallAtHeadSpot(cue)
        } else {
            // 开球点被目标球占着：沿长轴往台面中间挪一点再放
            placeByRatios(cue, HEAD_SPOT_RATIO - 0.05f, 0.5f)
            cue.stop()
        }
        placeObjectBalls()
        hasBroken = false
        aimLocked = false
        aimOffsetDeg = 0f
        notifyAimOffset(true)
        aiming = false
        placingCue = false
        shot.clear()
        shotInProgress = false
        strikeAnimActive = false
        remoteReplay = false
        pendingFrame = null
        shotNo = 0
        rules.reset(randomSeat())
        cueBall?.let { ballRenderer.resetOrientation(0) }
        pocketedCount = 0
        needsRedraw = true
        hudDirty = true
        true
    }

    private fun randomSeat(): Int = if (java.util.concurrent.ThreadLocalRandom.current().nextBoolean()) PLAYER_A else PLAYER_B

    /** 球是否还在动（Activity 用来给按钮做可用态）。 */
    fun isBallMoving(): Boolean = synchronized(stateLock) { anyBallMoving() || strikeAnimActive }

    /** 联机：对方回合禁用台面触摸（滑块仍由 Activity 自行禁用）。轮到自己时停止跟随对端瞄准。 */
    @Volatile
    var inputEnabled: Boolean = true
        set(value) {
            field = value
            if (value) remoteAimActive = false
        }

    /** 一杆本地物理完全停下并完成规则裁决后回调（渲染线程触发）。 */
    var onShotSettled: (() -> Unit)? = null

    /** 台面划屏/自动瞄准导致绝对瞄准方向变化（联机节流上传）。 */
    var onAimGesture: (() -> Unit)? = null

    /**
     * 导出静止台面快照（坐标归一化到台面 0..1，便于双端不同分辨率）：出杆前/结算后用。
     */
    fun exportSyncStateJson(): String = synchronized(stateLock) {
        val root = baseSyncJson()
        val tw = tableWidth.coerceAtLeast(1f)
        val th = tableHeight.coerceAtLeast(1f)
        val balls = org.json.JSONArray()
        for (b in ballCache) {
            balls.put(
                org.json.JSONObject()
                    .put("n", b.number)
                    .put("nx", ((b.x - tableLeft) / tw).toDouble())
                    .put("ny", ((b.y - tableTop) / th).toDouble())
                    .put("pocketed", b.pocketed)
                    .put("cue", b.isCue),
            )
        }
        root.put("step", 0).put("balls", balls).toString()
    }

    /**
     * 导出滚动中帧：位置（归一化）+ 速度（mm/s）+ 角速度（rad/s）+ 本杆子步号。
     * 对端按子步号对齐后直接套用并继续本地物理，所以速度必须一起带上。
     */
    fun exportFrameJson(): String = synchronized(stateLock) {
        val root = baseSyncJson()
        val tw = tableWidth.coerceAtLeast(1f)
        val th = tableHeight.coerceAtLeast(1f)
        val mm = pxPerMm.takeIf { it > 0f } ?: 1f
        val balls = org.json.JSONArray()
        for (b in ballCache) {
            val o = org.json.JSONObject()
                .put("n", b.number)
                .put("nx", ((b.x - tableLeft) / tw).toDouble())
                .put("ny", ((b.y - tableTop) / th).toDouble())
                .put("pocketed", b.pocketed)
                .put("cue", b.isCue)
            if (!b.pocketed && !b.sleeping) {
                o.put("vx", (b.vx / mm).toDouble())
                    .put("vy", (b.vy / mm).toDouble())
                    .put("wx", b.wx.toDouble())
                    .put("wy", b.wy.toDouble())
                    .put("wz", b.wz.toDouble())
            }
            balls.put(o)
        }
        root.put("step", shotStep).put("balls", balls).toString()
    }

    private fun baseSyncJson(): org.json.JSONObject = org.json.JSONObject()
        .put("schema", 1)
        .put("currentSeat", rules.current)
        .put("finished", rules.finished)
        .put("winnerSeat", rules.winner)
        .put("isBreak", rules.isBreak)
        .put("ballInHand", rules.ballInHand)
        .put("cuePlaced", cuePlaced)
        .put("hasBroken", hasBroken)
        .put("groupA", rules.groupA?.name ?: org.json.JSONObject.NULL)
        .put("groupB", rules.groupB?.name ?: org.json.JSONObject.NULL)
        .put("foulPlayer", rules.lastFoulPlayer)
        .put("foulReason", rules.lastFoulReason)
        .put("foulUntilMs", rules.foulUntilMillis)
        .put("endReason", rules.endReason)
        .put("shotNo", shotNo)

    /** 当前本地杆号（联机仓库判断对端快照是否是新的一杆）。 */
    fun currentShotNo(): Int = shotNo

    /** 是否正在回放对端这一杆。 */
    fun isRemoteReplaying(): Boolean = remoteReplay && (shotInProgress || strikeAnimActive)

    /** 应用对端静止快照（出杆前/结算后）；有球在动时拒绝。 */
    fun applySyncStateJson(raw: String): Boolean = synchronized(stateLock) {
        if (raw.isBlank() || tableWidth <= 0f || tableHeight <= 0f) return@synchronized false
        if (anyBallMoving() || strikeAnimActive) return@synchronized false
        val root = runCatching { org.json.JSONObject(raw) }.getOrNull() ?: return@synchronized false
        val arr = root.optJSONArray("balls") ?: return@synchronized false
        for (i in 0 until arr.length()) {
            val o = arr.optJSONObject(i) ?: continue
            val n = o.optInt("n", -1)
            val ball = ballCache.firstOrNull { it.number == n } ?: continue
            val oldX = renderedX(ball)
            val oldY = renderedY(ball)
            val wasPocketed = ball.pocketed
            ball.pocketed = o.optBoolean("pocketed", false)
            ball.stop()
            if (!ball.pocketed) {
                placeNormalized(ball, o.optDouble("nx", 0.5), o.optDouble("ny", 0.5))
                smoothFrom(ball, oldX, oldY, wasPocketed)
            } else {
                ball.renderOffsetX = 0f
                ball.renderOffsetY = 0f
            }
        }
        // 不同分辨率换算的舍入可能让贴球轻微重叠：推开，避免穿模与开局「炸球」
        repeat(4) { separateRestingBalls() }
        fun groupOf(key: String): BallGroup? = when (root.optString(key, "")) {
            "SOLID" -> BallGroup.SOLID
            "STRIPE" -> BallGroup.STRIPE
            else -> null
        }
        rules.restoreFromSync(
            current = root.optInt("currentSeat", PLAYER_A),
            groupA = groupOf("groupA"),
            groupB = groupOf("groupB"),
            ballInHand = root.optBoolean("ballInHand", false),
            isBreak = root.optBoolean("isBreak", false),
            finished = root.optBoolean("finished", false),
            winner = root.optInt("winnerSeat", -1),
            lastFoulPlayer = root.optInt("foulPlayer", -1),
            lastFoulReason = root.optString("foulReason", ""),
            foulUntilMillis = root.optLong("foulUntilMs", 0L),
            endReason = root.optString("endReason", ""),
        )
        root.optInt("shotNo", -1).takeIf { it >= 0 }?.let { shotNo = it }
        cuePlaced = root.optBoolean("cuePlaced", false)
        hasBroken = root.optBoolean("hasBroken", false)
        shotInProgress = false
        remoteReplay = false
        pendingFrame = null
        remotePlaceNx = -1f
        remoteAimActive = false
        shot.clear()
        aiming = false
        placingCue = false
        pocketedCount = objectBalls.count { it.pocketed }
        needsRedraw = true
        hudDirty = true
        true
    }

    /**
     * 对端滚动帧：
     * - 本地正在回放同一杆 → 排队，等本地子步追到帧的子步号时整体套用（时间轴对齐，几乎无跳变）；
     * - 本地还没开始这杆（错过了出杆瞬间）→ 直接从这一帧接着模拟。
     * 返回 false 表示帧无法解析或台面未就绪。
     */
    fun queueRemoteFrame(raw: String): Boolean {
        if (raw.isBlank() || tableWidth <= 0f) return false
        val frame = parseFrame(raw) ?: return false
        synchronized(stateLock) {
            if (remoteReplay && (shotInProgress || strikeAnimActive) &&
                (frame.shotNo <= 0 || frame.shotNo == shotNo)
            ) {
                val cur = pendingFrame
                if (cur == null || frame.step >= cur.step) pendingFrame = frame
            } else if (!shotInProgress && !strikeAnimActive && !anyBallMoving()) {
                // 错过出杆：从这一帧开始回放
                if (frame.shotNo > 0) shotNo = frame.shotNo
                remoteReplay = true
                shot.clear()
                shotInProgress = true
                applyFrameLocked(frame, fastForward = 0L)
                shotStep = frame.step
            } else {
                return false
            }
            needsRedraw = true
        }
        return true
    }

    private fun parseFrame(raw: String): SyncFrame? {
        val root = runCatching { org.json.JSONObject(raw) }.getOrNull() ?: return null
        val arr = root.optJSONArray("balls") ?: return null
        val count = arr.length()
        val n = IntArray(count)
        val nx = FloatArray(count)
        val ny = FloatArray(count)
        val vx = FloatArray(count)
        val vy = FloatArray(count)
        val wx = FloatArray(count)
        val wy = FloatArray(count)
        val wz = FloatArray(count)
        val pk = BooleanArray(count)
        for (i in 0 until count) {
            val o = arr.optJSONObject(i) ?: continue
            n[i] = o.optInt("n", -1)
            nx[i] = o.optDouble("nx", 0.5).toFloat()
            ny[i] = o.optDouble("ny", 0.5).toFloat()
            vx[i] = o.optDouble("vx", 0.0).toFloat()
            vy[i] = o.optDouble("vy", 0.0).toFloat()
            wx[i] = o.optDouble("wx", 0.0).toFloat()
            wy[i] = o.optDouble("wy", 0.0).toFloat()
            wz[i] = o.optDouble("wz", 0.0).toFloat()
            pk[i] = o.optBoolean("pocketed", false)
        }
        return SyncFrame(root.optInt("shotNo", 0), root.optLong("step", 0L), n, nx, ny, vx, vy, wx, wy, wz, pk)
    }

    /** 帧太晚（本地已超前）或太早（本地落后太多）时立刻处理；正常情况交给子步循环。 */
    private fun consumeLateOrFarFrame() {
        val f = pendingFrame ?: return
        if (!remoteReplay || !shotInProgress) return
        if (f.step <= shotStep) {
            pendingFrame = null
            applyFrameLocked(f, fastForward = shotStep - f.step)
        } else if (f.step - shotStep > MAX_FRAME_LAG_STEPS) {
            pendingFrame = null
            applyFrameLocked(f, fastForward = 0L)
            shotStep = f.step
        }
    }

    /**
     * 把一帧权威状态写进本地物理，再按 [fastForward] 子步补算到本地时间。
     * 视觉上用 renderOffset 抹平残差。调用方持 [stateLock]，只在渲染线程或静止时调用。
     */
    private fun applyFrameLocked(f: SyncFrame, fastForward: Long) {
        val mm = pxPerMm.takeIf { it > 0f } ?: return
        for (i in f.n.indices) {
            val ball = ballCache.firstOrNull { it.number == f.n[i] } ?: continue
            if (f.pocketed[i]) {
                if (!ball.pocketed) pocket(ball)
                continue
            }
            val oldX = renderedX(ball)
            val oldY = renderedY(ball)
            val wasPocketed = ball.pocketed
            ball.pocketed = false
            placeNormalized(ball, f.nx[i].toDouble(), f.ny[i].toDouble())
            ball.vx = f.vx[i] * mm
            ball.vy = f.vy[i] * mm
            ball.wx = f.wx[i]
            ball.wy = f.wy[i]
            ball.wz = f.wz[i]
            ball.sleeping = ball.vx == 0f && ball.vy == 0f && ball.wx == 0f && ball.wy == 0f && ball.wz == 0f
            smoothFrom(ball, oldX, oldY, wasPocketed)
        }
        val steps = fastForward.coerceIn(0L, MAX_FAST_FORWARD_STEPS)
        for (k in 0 until steps) stepPhysicsFixed(PHYSICS_SUBSTEP_SECONDS)
        pocketedCount = objectBalls.count { it.pocketed }
        needsRedraw = true
    }

    /** 归一化坐标 → 台面 px，按球半径夹在库边内（旧实现按 2% 夹，会让贴库球陷进库边）。 */
    private fun placeNormalized(ball: Ball, nx: Double, ny: Double) {
        val r = ball.radius
        ball.x = (tableLeft + nx.toFloat() * tableWidth).coerceIn(tableLeft + r, tableLeft + tableWidth - r)
        ball.y = (tableTop + ny.toFloat() * tableHeight).coerceIn(tableTop + r, tableTop + tableHeight - r)
        ball.prevX = ball.x
        ball.prevY = ball.y
    }

    /** 位置被外部校正时：近距离用残差平滑追上，远距离（或刚从袋里出来）直接到位。 */
    private fun smoothFrom(ball: Ball, oldX: Float, oldY: Float, wasPocketed: Boolean) {
        val dx = oldX - ball.x
        val dy = oldY - ball.y
        val limit = ball.radius * 4f
        if (!wasPocketed && dx * dx + dy * dy < limit * limit) {
            ball.renderOffsetX = dx
            ball.renderOffsetY = dy
        } else {
            ball.renderOffsetX = 0f
            ball.renderOffsetY = 0f
        }
    }

    /** 静止状态下的重叠消解（不唤醒、不改速度）。 */
    private fun separateRestingBalls() {
        val balls = ballCache
        for (i in balls.indices) {
            val a = balls[i]
            if (a.pocketed) continue
            for (j in i + 1 until balls.size) {
                val b = balls[j]
                if (b.pocketed) continue
                val dx = b.x - a.x
                val dy = b.y - a.y
                val sum = a.radius + b.radius + 0.25f
                val d2 = dx * dx + dy * dy
                if (d2 >= sum * sum) continue
                val d = sqrt(d2)
                val nx = if (d > 1e-4f) dx / d else 1f
                val ny = if (d > 1e-4f) dy / d else 0f
                val half = (sum - d) * 0.5f
                a.x -= nx * half
                a.y -= ny * half
                b.x += nx * half
                b.y += ny * half
            }
        }
        for (b in balls) {
            if (b.pocketed) continue
            b.x = b.x.coerceIn(tableLeft + b.radius, tableLeft + tableWidth - b.radius)
            b.y = b.y.coerceIn(tableTop + b.radius, tableTop + tableHeight - b.radius)
            b.prevX = b.x
            b.prevY = b.y
        }
    }

    /** 当前绝对瞄准方向（单位向量）。 */
    fun aimDirection(): FloatArray = synchronized(stateLock) { floatArrayOf(aimDx, aimDy) }

    /** 联机开局：按服务端 turnUserId 写入规则层先手座位。 */
    fun seedCurrentSeat(seat: Int) = synchronized(stateLock) {
        rules.seedCurrentSeat(seat)
        hudDirty = true
        needsRedraw = true
    }

    /**
     * 联机：对端瞄准同步。只记目标方向/力度/加塞，由渲染线程平滑转过去（对端每 40~100ms 才来一拍）。
     */
    fun applyRemoteAim(dx: Float, dy: Float, powerValue: Float, spinNx: Float, spinNy: Float) =
        synchronized(stateLock) {
            val len = hypot(dx, dy)
            if (len < 1e-4f) return@synchronized
            remoteAimTargetX = dx / len
            remoteAimTargetY = dy / len
            remotePowerTarget = powerValue.coerceIn(0f, 1f)
            if (!remoteAimActive) {
                // 第一拍：方向直接到位，避免从默认方向转一大圈
                baseAimDx = remoteAimTargetX
                baseAimDy = remoteAimTargetY
                aimOffsetDeg = 0f
                aimLocked = true
                applyAim()
            }
            remoteAimActive = true
            setSpinPoint(spinNx, spinNy)
            needsRedraw = true
        }

    /** 联机：对端正在摆自由球（归一化坐标）；null 表示不在摆球。 */
    fun applyRemotePlacement(nx: Float, ny: Float) = synchronized(stateLock) {
        if (!rules.ballInHand || shotInProgress) return@synchronized
        remotePlaceNx = nx.coerceIn(0f, 1f)
        remotePlaceNy = ny.coerceIn(0f, 1f)
        needsRedraw = true
    }

    /** 自由球阶段导出母球位置（归一化）；不在自由球阶段返回 null。 */
    fun placementState(): FloatArray? = synchronized(stateLock) {
        val cue = cueBall ?: return@synchronized null
        if (!rules.ballInHand || cue.pocketed || tableWidth <= 0f) return@synchronized null
        floatArrayOf((cue.x - tableLeft) / tableWidth, (cue.y - tableTop) / tableHeight)
    }

    /** 渲染线程：对端瞄准/摆球目标的平滑插值。 */
    private fun updateRemoteFollow(dt: Float) {
        visualsPending = false
        if (dt <= 0f) return
        val k = 1f - kotlin.math.exp(-dt * REMOTE_AIM_RATE)
        synchronized(stateLock) {
            if (remoteAimActive && !strikeAnimActive && !shotInProgress) {
                val cur = atan2(baseAimDy, baseAimDx)
                val tgt = atan2(remoteAimTargetY, remoteAimTargetX)
                var d = tgt - cur
                while (d > Math.PI) d -= (2 * Math.PI).toFloat()
                while (d < -Math.PI) d += (2 * Math.PI).toFloat()
                val dp = remotePowerTarget - power
                if (abs(d) > 1e-4f || abs(dp) > 1e-3f) {
                    val a = cur + d * k
                    baseAimDx = cos(a)
                    baseAimDy = sin(a)
                    aimOffsetDeg = 0f
                    applyAim()
                    power += dp * k
                    visualsPending = true
                }
            }
            val cue = cueBall
            if (cue != null && remotePlaceNx >= 0f && rules.ballInHand && !shotInProgress) {
                val tx = tableLeft + remotePlaceNx * tableWidth
                val ty = tableTop + remotePlaceNy * tableHeight
                val dx = tx - cue.x
                val dy = ty - cue.y
                if (dx * dx + dy * dy > 0.25f) {
                    moveCueForPlacement(cue, cue.x + dx * k, cue.y + dy * k)
                    visualsPending = true
                }
            }
        }
    }

    /**
     * 联机回放出杆：用绝对方向+力度+加塞本地开球（与 [shootCue] 同物理），不改回合规则以外的状态。
     * 调用前应先 [applySyncStateJson] 对齐开杆前桌面。
     */
    fun replayStrike(
        dx: Float,
        dy: Float,
        powerValue: Float,
        spinNx: Float,
        spinNy: Float,
        remoteShotNo: Int,
    ): Boolean = synchronized(stateLock) {
        val cue = cueBall ?: return@synchronized false
        if (rules.finished || cue.pocketed || shotInProgress || anyBallMoving()) return@synchronized false
        val len = hypot(dx, dy)
        if (len < 1e-4f) return@synchronized false
        val p = powerValue.coerceIn(0f, 1f)
        if (p <= 0.01f) return@synchronized false
        // 对端出杆：方向直接对齐（不再插值），让推杆动画从正确的角度开始
        baseAimDx = dx / len
        baseAimDy = dy / len
        aimOffsetDeg = 0f
        aimLocked = true
        applyAim()
        power = p
        setSpinPoint(spinNx, spinNy)
        if (rules.ballInHand) {
            rules.takeBallInHand()
            cuePlaced = false
        }
        if (remoteShotNo > 0) shotNo = remoteShotNo
        remoteReplay = true
        beginStrike(cue, aimDx, aimDy, p, spinX, spinY)
        true
    }

    /** 设置力度（0~1），由底部 SeekBar 调用。 */
    fun setPower(value: Float) {
        power = value.coerceIn(0f, 1f)
        needsRedraw = true
    }

    /** 当前力度百分比，给 SeekBar 标签用。 */
    fun powerPercent(): Int = (power * 100f).toInt()

    /**
     * 设置加塞击点（圆盘归一化坐标）：(0,0) 圆心，x 右正、y 下正。
     * 超出有效半径 [SPIN_PAD_LIMIT] 会按方向等比夹回圆内，不会越界。
     */
    fun setSpinPoint(normalizedX: Float, normalizedY: Float) = synchronized(stateLock) {
        var x = normalizedX
        var y = normalizedY
        val r = hypot(x, y)
        if (r > SPIN_PAD_LIMIT) {
            x = x / r * SPIN_PAD_LIMIT
            y = y / r * SPIN_PAD_LIMIT
        }
        spinX = x
        spinY = y
        needsRedraw = true
    }

    /**
     * 加塞圆盘触摸点（View 坐标）→ 归一化击点。
     * 直接传入圆盘中心与半径，内部完成 (dx, dy)/radius 归一化后交给 [setSpinPoint]。
     */
    fun setSpinFromDisc(
        touchX: Float,
        touchY: Float,
        centerX: Float,
        centerY: Float,
        radiusPx: Float,
    ) {
        if (radiusPx <= 0f) return
        setSpinPoint((touchX - centerX) / radiusPx, (touchY - centerY) / radiusPx)
    }

    /** 回中：清空加塞，恢复中心击球。 */
    fun clearSpin() = setSpinPoint(0f, 0f)

    /** 当前加塞击点，返回 [x, y]（归一化，右正/下正）。只读快照，给 UI 同步用。 */
    fun spinPoint(): FloatArray = synchronized(stateLock) { floatArrayOf(spinX, spinY) }

    /** 当前微调角度（度），正数顺时针。 */
    fun aimOffsetDegrees(): Float = aimOffsetDeg

    /** 瞄准滑块：直接设置偏移角（范围 ±AIM_OFFSET_LIMIT），只改角度不改力度。 */
    fun setAimOffset(degrees: Float) = synchronized(stateLock) {
        setAimOffsetLocked(degrees)
    }

    /** 齿轮微调：在当前偏移上再加 degrees（每点一次 1°）。 */
    fun rotateAim(degrees: Float) = synchronized(stateLock) {
        setAimOffsetLocked(aimOffsetDeg + degrees)
    }

    private fun setAimOffsetLocked(degrees: Float) {
        aimOffsetDeg = degrees.coerceIn(-AIM_OFFSET_LIMIT, AIM_OFFSET_LIMIT)
        aimLocked = true
        applyAim()
    }

    /**
     * 把偏移角叠加到基准方向上，得到最终 aimDx/aimDy，并把角度变化通知 UI。
     * 划屏粗瞄 / 自动瞄准只改基准方向、把偏移清零；滑块和齿轮只改偏移。
     */
    private fun applyAim(markDirty: Boolean = true) {
        val rad = Math.toRadians(aimOffsetDeg.toDouble())
        val c = cos(rad).toFloat()
        val s = sin(rad).toFloat()
        val nx = baseAimDx * c - baseAimDy * s
        val ny = baseAimDx * s + baseAimDy * c
        val len = hypot(nx, ny)
        if (len > 1e-4f) {
            aimDx = nx / len
            aimDy = ny / len
        }
        // 自动瞄准每帧都会重算，不能在这里置脏标记，否则静止时也会一直重绘
        if (markDirty) needsRedraw = true
        notifyAimOffset(false)
    }

    /** 角度变化时通知 Activity 同步滑块；量化到 0.5° 去重，静止时不刷 UI。 */
    private fun notifyAimOffset(force: Boolean) {
        val q = (aimOffsetDeg * 2f).toInt()
        if (force || q != lastAimNotifyQ) {
            lastAimNotifyQ = q
            onAimOffsetChanged?.invoke(aimOffsetDeg)
        }
    }

    // ───────────────────────── Surface 生命周期 ─────────────────────────

    override fun surfaceCreated(holder: SurfaceHolder) {
        startRenderThread(holder)
    }

    override fun surfaceChanged(holder: SurfaceHolder, format: Int, width: Int, height: Int) {
        needsRedraw = true
        startRenderThread(holder)
    }

    override fun surfaceDestroyed(holder: SurfaceHolder) {
        stopRenderThread()
    }

    override fun onDetachedFromWindow() {
        stopRenderThread()
        super.onDetachedFromWindow()
    }

    private fun startRenderThread(holder: SurfaceHolder) {
        if (renderThread != null) return
        renderThread = RenderThread(holder).also { it.start() }
    }

    private fun stopRenderThread() {
        val thread = renderThread ?: return
        renderThread = null
        thread.shutdown()
        thread.join(STOP_TIMEOUT_MS)
    }

    // ───────────────────────── 布局 ─────────────────────────

    /**
     * 按真实尺寸比例把球桌放进可用区：整桌（外框 1550×2830mm）等比缩放，
     * 取宽度、高度两条约束里更紧的一条，保证外框完整可见。
     *
     * 朝向只在这里定一次：视口宽 ≥ 高就放横桌（长边 2540 沿 X），否则放竖桌。
     * 摆球点、袋口、瞄准区等下游坐标全部从 [landscapeLayout] 派生，
     * 因此横竖屏切换不需要动物理或规则。
     */
    /** 顶栏/底栏浮层高度，球桌在中间可用区尽量放大。 */
    fun setChromeInsets(topPx: Float, bottomPx: Float, leftPx: Float = 0f, rightPx: Float = 0f) {
        // 防止浮层测量偏大把可用区吃光（旋转瞬间）导致整桌不布局
        val maxChrome = (height.takeIf { it > 0 } ?: resources.displayMetrics.heightPixels) * 0.28f
        val maxSide = (width.takeIf { it > 0 } ?: resources.displayMetrics.widthPixels) * 0.22f
        val t = topPx.coerceIn(0f, maxChrome)
        val b = bottomPx.coerceIn(0f, maxChrome)
        val l = leftPx.coerceIn(0f, maxSide)
        val r = rightPx.coerceIn(0f, maxSide)
        if (abs(chromeTopPx - t) < 0.5f && abs(chromeBottomPx - b) < 0.5f &&
            abs(chromeLeftPx - l) < 0.5f && abs(chromeRightPx - r) < 0.5f
        ) return
        chromeTopPx = t
        chromeBottomPx = b
        chromeLeftPx = l
        chromeRightPx = r
        previousTableWidth = 0f
        needsRedraw = true
        // SurfaceView 内容不靠 View 布局树；禁止 requestLayout 以免与 Activity 测量互踢
        invalidate()
    }

    private fun layoutTable(width: Int, height: Int) {
        // 尽量贴满可用区（扣除浮层 chrome）；左右留边避免木框贴死屏幕
        val sideGap = 4f * density
        val leftGap = sideGap + chromeLeftPx
        val rightGap = sideGap + chromeRightPx
        val topGap = chromeTopPx + 2f * density
        val bottomGap = chromeBottomPx + 2f * density
        val availW = width - leftGap - rightGap
        val availH = height - topGap - bottomGap
        if (availW <= 0f || availH <= 0f) return

        val explicit = useExplicitTableRect && !tableRect.isEmpty
        val landscape = when {
            forceLandscapeTable -> true
            explicit -> tableRect.width() >= tableRect.height()
            else -> availW >= availH
        }
        val scale: Float
        val outerW: Float
        val outerH: Float
        if (explicit) {
            // 手动指定的矩形：比例已由 setTableRect 校验，只按短边换算比例尺
            outerW = tableRect.width()
            outerH = tableRect.height()
            scale = min(outerW, outerH) / outerWidthMm
        } else if (landscape) {
            scale = min(availW / outerHeightMm, availH / outerWidthMm)
            outerW = outerHeightMm * scale
            outerH = outerWidthMm * scale
        } else {
            scale = min(availW / outerWidthMm, availH / outerHeightMm)
            outerW = outerWidthMm * scale
            outerH = outerHeightMm * scale
        }
        if (scale <= 0f) return

        // 摩擦是 mm 制物理量（文档 §2），进循环前用同一把比例尺换成 px。
        pxPerMm = scale
        maxSpeed = MAX_SPEED_MM * scale
        slideDecelPx = SLIDE_MU * GRAVITY_MM * scale
        rollDecelPx = ROLL_MU * GRAVITY_MM * scale
        slipThresholdPx = SLIP_THRESHOLD_MM * scale

        // 旧台面几何：重新布局时把球按归一化坐标搬到新台面，而不是留在旧像素位置
        val oldLeft = tableLeft
        val oldTop = tableTop
        val oldW = tableWidth
        val oldH = tableHeight
        val oldLandscape = landscapeLayout

        landscapeLayout = landscape
        val left = if (explicit) tableRect.left else leftGap + (availW - outerW) / 2f
        val top = if (explicit) tableRect.top else topGap + (availH - outerH) / 2f
        tableRect.set(left, top, left + outerW, top + outerH)

        // 内沿跟着朝向走：横桌是 2540×1270，竖桌是 1270×2540；
        // 木框厚度 =（外框 - 内沿）/ 2，左右 140mm、上下 145mm 自然落位。
        val innerW = if (landscape) innerHeightMm * scale else innerWidthMm * scale
        val innerH = if (landscape) innerWidthMm * scale else innerHeightMm * scale
        railWidthX = (outerW - innerW) / 2f
        railWidthY = (outerH - innerH) / 2f

        tableLeft = left + railWidthX
        tableTop = top + railWidthY
        tableWidth = innerW
        tableHeight = innerH

        ballRadiusPx = ballDiameterMm / 2f * scale
        // 静止判定也换成 mm 制（文档 §2.5）：线速度 6mm/s、滚动轴 |ω|·R 18mm/s
        stopThreshold = STOP_SPEED_MM * scale
        spinStopThreshold = STOP_SPIN_MM * scale
        pocketRadius = pocketMouthMm / 2f * scale * pocketCaptureFactor * pocketSizeScale
        pocketArmPaint.strokeWidth = pocketRadius * 1.5f

        // 四个角各一个角袋；两条长边的中点各一个中袋（短边只有角袋）。
        // 横桌的长边是上下两条，中袋就在台面上下正中；竖桌则是左右正中。
        pockets = if (landscape) {
            val midX = tableLeft + tableWidth / 2f
            arrayOf(
                floatArrayOf(tableLeft, tableTop),
                floatArrayOf(tableLeft + tableWidth, tableTop),
                floatArrayOf(midX, tableTop),
                floatArrayOf(midX, tableTop + tableHeight),
                floatArrayOf(tableLeft, tableTop + tableHeight),
                floatArrayOf(tableLeft + tableWidth, tableTop + tableHeight),
            )
        } else {
            val midY = tableTop + tableHeight / 2f
            arrayOf(
                floatArrayOf(tableLeft, tableTop),
                floatArrayOf(tableLeft + tableWidth, tableTop),
                floatArrayOf(tableLeft, midY),
                floatArrayOf(tableLeft + tableWidth, midY),
                floatArrayOf(tableLeft, tableTop + tableHeight),
                floatArrayOf(tableLeft + tableWidth, tableTop + tableHeight),
            )
        }
        buildCushionsAndPocketCenters()

        if (cueBall == null) {
            cueBall = Ball(0f, 0f, ballRadiusPx, isCue = true).also(::placeBallAtHeadSpot)
            objectBalls = (1..15).map { n ->
                Ball(0f, 0f, ballRadiusPx, color = numberedBallColor(n), number = n)
            }
            placeObjectBalls()
            hasBroken = false
            aimLocked = false
            // 默认朝球堆：横桌朝左，竖桌朝上
            baseAimDx = if (landscapeLayout) -1f else 0f
            baseAimDy = if (landscapeLayout) 0f else -1f
            aimOffsetDeg = 0f
        } else {
            // 尺寸变化：位置按台面归一化坐标迁移，半径/速度随比例尺缩放（不打断正在滚的球）
            val canRemap = oldW > 0f && oldH > 0f && oldLandscape == landscape
            val ratio = if (canRemap) tableWidth / oldW else 1f
            for (ball in ballCache) {
                ball.radius = ballRadiusPx
                ball.renderOffsetX = 0f
                ball.renderOffsetY = 0f
                if (canRemap) {
                    ball.x = tableLeft + (ball.x - oldLeft) / oldW * tableWidth
                    ball.y = tableTop + (ball.y - oldTop) / oldH * tableHeight
                    ball.vx *= ratio
                    ball.vy *= ratio
                } else {
                    ball.stop()
                }
                if (!ball.pocketed) {
                    ball.x = ball.x.coerceIn(tableLeft + ball.radius, tableLeft + tableWidth - ball.radius)
                    ball.y = ball.y.coerceIn(tableTop + ball.radius, tableTop + tableHeight - ball.radius)
                }
                ball.prevX = ball.x
                ball.prevY = ball.y
            }
            if (!canRemap && !hasBroken) {
                placeObjectBalls()
                cueBall?.let(::placeBallAtHeadSpot)
            }
        }

        // 物理循环用的缓存列表：只在布局时重建一次
        val cue = cueBall
        ballCache = if (cue == null) objectBalls else objectBalls + cue

        ballRenderer.prepare(ballRadiusPx)
        // 球桌贴图：尺寸变了才重建（半分辨率，一次生成、每帧直接贴）
        invalidateTableCache()
        resetNumberBitmaps()
        resetBallShadowSprite()
        resetObjectBallSprites()
        buildTextures(outerW, outerH)
        requestTableBitmap()
        needsRedraw = true
        hudDirty = true
    }

    /**
     * 按 taiqiupool/js/table.js 的几何重建库边与袋口（单位随长边等比缩放）。
     *
     * - 库边不是四条无限长的边，而是 18 条线段：6 条主库边 + 8 条角袋斜面 + 4 条中袋斜面；
     *   主库边在每个袋口处断开，斜面从断口向外张开，模拟真实袋角。
     * - 袋口的物理圆心比台面内沿更靠外（角袋沿对角线偏 16、中袋沿短轴偏 24，按 2240 长边折算），
     *   因此球必须真的穿过袋口、进入台外区域才会被捕获，而不是在内沿附近被圆判定吸进。
     */
    private fun buildCushionsAndPocketCenters() {
        val length = longLength()
        val width = shortLength()
        if (length <= 0f || width <= 0f) {
            cushions = emptyArray()
            pocketCenters = emptyArray()
            return
        }
        val landscape = landscapeLayout
        val unit = length / 2240f

        // table.js 的袋口参数（2240×1120 坐标系）等比换算到当前长边。
        // 开口按验收要求放大 12%：72→80.64、58→64.96；斜面深度和袋心偏移保持不变。
        val cornerMouth = 72f * unit * pocketSizeScale
        val sideMouth = 58f * unit * pocketSizeScale
        val jaw = 34f * unit
        val cornerOff = 16f * unit
        val sideOff = 24f * unit
        val sideJawTip = 14f * unit

        fun mapX(along: Float, across: Float): Float =
            if (landscape) tableLeft + along else tableLeft + across

        fun mapY(along: Float, across: Float): Float =
            if (landscape) tableTop + across else tableTop + along

        val segments = ArrayList<FloatArray>(18)
        fun seg(aAlong: Float, aAcross: Float, bAlong: Float, bAcross: Float) {
            segments.add(
                floatArrayOf(
                    mapX(aAlong, aAcross), mapY(aAlong, aAcross),
                    mapX(bAlong, bAcross), mapY(bAlong, bAcross),
                ),
            )
        }

        // 两条长边：在主库边与中袋之间断开
        seg(cornerMouth, 0f, length / 2f - sideMouth, 0f)
        seg(length / 2f + sideMouth, 0f, length - cornerMouth, 0f)
        seg(cornerMouth, width, length / 2f - sideMouth, width)
        seg(length / 2f + sideMouth, width, length - cornerMouth, width)
        // 两条短边
        seg(0f, cornerMouth, 0f, width - cornerMouth)
        seg(length, cornerMouth, length, width - cornerMouth)

        // 四个角袋的斜面，沿对角线向外张开 45°
        seg(cornerMouth, 0f, cornerMouth - jaw, -jaw)
        seg(0f, cornerMouth, -jaw, cornerMouth - jaw)
        seg(length - cornerMouth, 0f, length - cornerMouth + jaw, -jaw)
        seg(length, cornerMouth, length + jaw, cornerMouth - jaw)
        seg(cornerMouth, width, cornerMouth - jaw, width + jaw)
        seg(0f, width - cornerMouth, -jaw, width - cornerMouth + jaw)
        seg(length - cornerMouth, width, length - cornerMouth + jaw, width + jaw)
        seg(length, width - cornerMouth, length + jaw, width - cornerMouth + jaw)

        // 两个中袋的斜面，收口更陡
        seg(length / 2f - sideMouth, 0f, length / 2f - sideMouth + sideJawTip, -jaw)
        seg(length / 2f + sideMouth, 0f, length / 2f + sideMouth - sideJawTip, -jaw)
        seg(length / 2f - sideMouth, width, length / 2f - sideMouth + sideJawTip, width + jaw)
        seg(length / 2f + sideMouth, width, length / 2f + sideMouth - sideJawTip, width + jaw)

        cushions = segments.toTypedArray()

        // 捕获圆心：角袋沿长/短轴各向外偏，中袋沿短轴向外偏。
        // 顺序按「长轴/短轴」表坐标：长轴起点端两角、长轴中点、长轴终点端两角。
        fun center(along: Float, across: Float) = floatArrayOf(
            mapX(along, across),
            mapY(along, across),
        )
        pocketCenters = arrayOf(
            center(-cornerOff, -cornerOff),
            center(length + cornerOff, -cornerOff),
            center(length / 2f, -sideOff),
            center(length / 2f, width + sideOff),
            center(-cornerOff, width + cornerOff),
            center(length + cornerOff, width + cornerOff),
        )
    }

    // ───────────────────────── 朝向无关的台面坐标 ─────────────────────────

    /** 长轴起点（0 = 开球那一端）。横桌是左边界，竖桌是上边界。 */
    private fun longStart(): Float = if (landscapeLayout) tableLeft else tableTop

    /** 长轴长度（2540mm 那条边的像素长度）。 */
    private fun longLength(): Float = if (landscapeLayout) tableWidth else tableHeight

    /** 短轴起点（横桌是上边界，竖桌是左边界）。 */
    private fun shortStart(): Float = if (landscapeLayout) tableTop else tableLeft

    /** 短轴长度（1270mm 那条边的像素长度）。 */
    private fun shortLength(): Float = if (landscapeLayout) tableHeight else tableWidth

    /** 短轴中心（横桌是上下正中，竖桌是左右正中）。 */
    private fun shortCenter(): Float = if (landscapeLayout) {
        tableTop + tableHeight / 2f
    } else {
        tableLeft + tableWidth / 2f
    }

    /** 把「沿长轴 / 沿短轴」的绝对坐标写回球的 x,y。 */
    private fun setAlongAcross(ball: Ball, along: Float, across: Float) {
        if (landscapeLayout) {
            ball.x = along
            ball.y = across
        } else {
            ball.x = across
            ball.y = along
        }
    }

    /** 把「长轴比例 + 短轴比例」换算成屏幕坐标，写进 ball。 */
    private fun placeByRatios(ball: Ball, longRatio: Float, shortRatio: Float) {
        setAlongAcross(
            ball,
            longStart() + longLength() * longRatio,
            shortStart() + shortLength() * shortRatio,
        )
    }

    /**
     * 解析球桌整图里的"外框"范围：原图四周留了白边（上 49px、下 64px 一圈），
     * 画的时候裁掉，让外框正好铺满台面矩形，和物理边界对得上。
     */
    private fun resolveTableInset(bmp: Bitmap) {
        val w = bmp.width
        val h = bmp.height
        var left = 0
        while (left < w / 4 && isWhiteColumn(bmp, left)) left++
        var right = w - 1
        while (right > w * 3 / 4 && isWhiteColumn(bmp, right)) right--
        var top = 0
        while (top < h / 4 && isWhiteRow(bmp, top)) top++
        var bottom = h - 1
        while (bottom > h * 3 / 4 && isWhiteRow(bmp, bottom)) bottom--

        // 扫描全粒度，边界一定是非法值兜底（图片是全白等异常）
        tableInset.set(
            left.coerceIn(0, w - 1),
            top.coerceIn(0, h - 1),
            right.coerceIn(0, w - 1),
            bottom.coerceIn(0, h - 1),
        )
    }

    private fun isWhiteColumn(bmp: Bitmap, x: Int): Boolean {
        val step = max(1, bmp.height / TABLE_BORDER_SAMPLES)
        var y = 0
        while (y < bmp.height) {
            if (!isWhitePixel(bmp.getPixel(x, y))) return false
            y += step
        }
        return true
    }

    private fun isWhiteRow(bmp: Bitmap, y: Int): Boolean {
        val step = max(1, bmp.width / TABLE_BORDER_SAMPLES)
        var x = 0
        while (x < bmp.width) {
            if (!isWhitePixel(bmp.getPixel(x, y))) return false
            x += step
        }
        return true
    }

    private fun isWhitePixel(color: Int): Boolean {
        if (Color.alpha(color) < TABLE_WHITE_ALPHA) return true
        return Color.red(color) > TABLE_WHITE_LEVEL &&
            Color.green(color) > TABLE_WHITE_LEVEL &&
            Color.blue(color) > TABLE_WHITE_LEVEL
    }

    /**
     * Activity 进局立刻预解码（按横屏预估尺寸），尽量在 Surface 就绪前就有桌框图，
     * 避免布局线程同步解码卡死 / OOM 导致台面黑屏。
     */
    fun preloadTableBitmap(estOuterW: Int, estOuterH: Int) {
        decodeTableBitmapAsync(
            max(1, estOuterW),
            max(1, estOuterH),
        )
    }

    /** 布局完成后按真实台面尺寸解码（若预加载已完成则跳过）。 */
    private fun requestTableBitmap() {
        if (tableRect.isEmpty) return
        decodeTableBitmapAsync(
            max(1, tableRect.width().toInt()),
            max(1, tableRect.height().toInt()),
        )
    }

    /**
     * 后台解码球桌整图。未就绪时 drawFrame 用 procedural 木框/台呢，禁止主线程/渲染线程同步大图解码。
     */
    private fun decodeTableBitmapAsync(dstW: Int, dstH: Int) {
        if (tableBitmap != null || tableBitmapRequested || tableBitmapFailed) return
        tableBitmapRequested = true
        Thread({
            var bmp: Bitmap? = null
            try {
                val opts = BitmapFactory.Options().apply {
                    inJustDecodeBounds = true
                    // drawable/ 按 mdpi 处理：必须关掉密度缩放，否则解出来会被放大约 3 倍
                    inScaled = false
                }
                BitmapFactory.decodeResource(resources, R.drawable.pool_table_bg, opts)
                // 资源已按手机屏幕预缩到 ~1300×2150，按目标尺寸取 2 的幂采样，清晰且解码快
                opts.inSampleSize = sampleSizeFor(opts.outWidth, opts.outHeight, dstW, dstH)
                opts.inJustDecodeBounds = false
                opts.inScaled = false
                opts.inPreferredConfig = Bitmap.Config.ARGB_8888
                bmp = BitmapFactory.decodeResource(resources, R.drawable.pool_table_bg, opts)
            } catch (_: OutOfMemoryError) {
                bmp = null
            } catch (_: RuntimeException) {
                bmp = null
            }
            post {
                tableBitmapRequested = false
                val loaded = bmp
                if (loaded == null) {
                    tableBitmapFailed = true
                } else {
                    resolveTableInset(loaded)
                    tableBitmap = loaded
                    invalidateTableCache()
                }
                needsRedraw = true
            }
        }, "pool-table-decode").start()
    }

    /** 2 的幂采样率：解出来的图不小于屏幕上的目标尺寸，缩略时仍由双线性过滤兜住。 */
    private fun sampleSizeFor(srcW: Int, srcH: Int, dstW: Int, dstH: Int): Int {
        if (srcW <= 0 || srcH <= 0 || dstW <= 0 || dstH <= 0) return 1
        var sample = 1
        while (srcW / (sample * 2) >= dstW && srcH / (sample * 2) >= dstH) sample *= 2
        return sample
    }

    /** 布局/贴图换源时丢弃整张屏幕缓存，下一次 drawFrame 重新生成。 */
    private fun invalidateTableCache() {
        tableCache?.recycle()
        tableCache = null
        tableCacheSource = null
        tableCacheWidth = 0
        tableCacheHeight = 0
        tableCacheLandscape = false
        tableCacheFailed = false
    }

    /** 球桌缓存命中状态切换时打一条日志，避免每帧刷屏。 */
    private fun noteTableCacheMode(hit: Boolean) {
        tableCacheHitForPerf = hit
        val mode = if (hit) 1 else 0
        if (tableCacheLoggedMode == mode) return
        tableCacheLoggedMode = mode
        Log.d(PERF_TAG, "tableCache=${if (hit) "hit" else "fallback"}")
    }

    /**
     * 取当前球桌外框的缓存；没有/尺寸不对/朝向不对/换图时重建。
     * 只在这里做一次缩放和横屏旋转，之后每帧 1:1 贴图。
     *
     * 缓存**只有 [tableRect] 大小**、内容不透明（setHasAlpha(false)），
     * 不再生成整屏 ARGB 图，因此贴图不走 alpha 混合，四周留白也不用每帧过一遍。
     */
    private fun tableCacheFor(): Bitmap? {
        val source = tableBitmap ?: return null
        if (tableRect.isEmpty) return null

        // 重新解码出新图时，旧缓存必须作废。
        if (tableCacheSource !== source) {
            tableCache?.recycle()
            tableCache = null
            tableCacheSource = source
            tableCacheFailed = false
        }

        val dstW = ceil(tableRect.width()).toInt().coerceAtLeast(1)
        val dstH = ceil(tableRect.height()).toInt().coerceAtLeast(1)
        val cached = tableCache
        if (cached != null && !cached.isRecycled &&
            cached.width == dstW && cached.height == dstH &&
            tableCacheSizeMatches(dstW, dstH)
        ) {
            return cached
        }
        if (tableCacheFailed) return null

        var fresh: Bitmap? = null
        try {
            fresh = Bitmap.createBitmap(dstW, dstH, Bitmap.Config.ARGB_8888)
            val cacheCanvas = Canvas(fresh)
            // 外框铺满整张缓存；先打一层木框色，旋转/抗锯齿的边缘不会露出透明像素。
            cacheCanvas.drawColor(RAIL_COLOR)
            cacheCanvas.translate(-tableRect.left, -tableRect.top)
            srcRect.set(tableInset)
            if (landscapeLayout) {
                val cx = tableRect.centerX()
                val cy = tableRect.centerY()
                cacheCanvas.rotate(90f, cx, cy)
                dstRect.set(
                    cx - tableRect.height() / 2f,
                    cy - tableRect.width() / 2f,
                    cx + tableRect.height() / 2f,
                    cy + tableRect.width() / 2f,
                )
                cacheCanvas.drawBitmap(source, srcRect, dstRect, texturePaint)
            } else {
                cacheCanvas.drawBitmap(source, srcRect, tableRect, texturePaint)
            }
            // 图已铺满且底色不透明 → 标记不透明，贴图走 Src 拷贝而不是 SrcOver 混合。
            fresh.setHasAlpha(false)
        } catch (e: OutOfMemoryError) {
            tableCacheFailed = true
            fresh?.recycle()
            Log.w(PERF_TAG, "table cache OOM; fall back to per-frame draw", e)
            return null
        }

        tableCache?.recycle()
        tableCache = fresh
        tableCacheWidth = dstW
        tableCacheHeight = dstH
        tableCacheLandscape = landscapeLayout
        return fresh
    }

    /** 缓存尺寸/朝向是否仍然对应当前 [tableRect] 与屏幕朝向。 */
    private fun tableCacheSizeMatches(dstW: Int, dstH: Int): Boolean =
        tableCacheWidth == dstW && tableCacheHeight == dstH &&
            tableCacheLandscape == landscapeLayout

    /** 球半径变化后，号码盘尺寸也变了，整组预渲染图重建。 */
    private fun resetNumberBitmaps() {
        for (i in numberBitmaps.indices) {
            numberBitmaps[i]?.recycle()
            numberBitmaps[i] = null
        }
        numberBitmapDiscR = 0f
        numberBitmapFailed = false
    }

    /** 半径变了：阴影预渲染图作废（重建只做一次模糊）。 */
    private fun resetBallShadowSprite() {
        shadowSprite?.recycle()
        shadowSprite = null
        shadowSpriteRadius = 0f
        shadowSpriteFailed = false
    }

    /**
     * 球阴影预渲染图：把 setShadowLayer 的高斯模糊烘进位图，之后每帧只做一次 drawBitmap。
     * 只保留圆外的投影环——圆内那块会被球本体完全盖住，留着会让抗锯齿边缘发黑。
     * 失败（OOM）返回 null，调用方回退到原来的 setShadowLayer。
     */
    private fun ballShadowSprite(radius: Float): Bitmap? {
        if (radius <= 0f) return null
        val cached = shadowSprite
        if (cached != null && !cached.isRecycled && !shadowSpriteFailed &&
            shadowSpriteRadius == radius
        ) {
            return cached
        }
        if (shadowSpriteRadius != radius) {
            resetBallShadowSprite()
            shadowSpriteRadius = radius
        }
        if (shadowSpriteFailed) return null

        val blur = SHADOW_BLUR_DP * density
        val offsetY = SHADOW_OFFSET_Y_DP * density
        val size = ballSpriteSize(radius)
        return try {
            val bitmap = Bitmap.createBitmap(size, size, Bitmap.Config.ARGB_8888)
            val canvas = Canvas(bitmap)
            val center = size / 2f
            val shape = Paint(Paint.ANTI_ALIAS_FLAG).apply {
                color = Color.BLACK
                setShadowLayer(blur, 0f, offsetY, SHADOW_COLOR)
            }
            canvas.drawCircle(center, center, radius, shape)
            val erase = Paint(Paint.ANTI_ALIAS_FLAG).apply {
                xfermode = PorterDuffXfermode(PorterDuff.Mode.CLEAR)
            }
            canvas.drawCircle(center, center, radius, erase)
            shadowSprite = bitmap
            bitmap
        } catch (e: OutOfMemoryError) {
            shadowSpriteFailed = true
            Log.w(PERF_TAG, "ball shadow sprite OOM; fall back to shadowLayer", e)
            null
        }
    }

    /** 在 [x],[y] 处贴一张球阴影；渲染图不可用时回退到 setShadowLayer 的旧画法。 */
    private fun drawBallShadow(canvas: Canvas, x: Float, y: Float, radius: Float, color: Int) {
        val shadow = ballShadowSprite(radius)
        if (shadow != null) {
            canvas.drawBitmap(shadow, x - shadow.width / 2f, y - shadow.height / 2f, null)
            return
        }
        val fallback = Paint(Paint.ANTI_ALIAS_FLAG).apply {
            style = Paint.Style.FILL
            this.color = color
            setShadowLayer(SHADOW_BLUR_DP * density, 0f, SHADOW_OFFSET_Y_DP * density, SHADOW_COLOR)
        }
        canvas.drawCircle(x, y, radius, fallback)
    }

    /** 球加上投影外扩后的正方形边长；阴影图和球 sprite 共用同一个尺寸。 */
    private fun ballSpriteSize(radius: Float): Int {
        // 模糊外扩约 3σ（σ≈0.577·blur）+ 下偏移 + 1px 余量，保证整圈投影都落在图里。
        val pad = ceil(SHADOW_BLUR_DP * density * 2f + SHADOW_OFFSET_Y_DP * density + 2f).toInt()
        return ceil(radius * 2f).toInt() + pad * 2
    }

    /** 半径变了：整组目标球 sprite 作废。 */
    private fun resetObjectBallSprites() {
        for (i in objectBallSprites.indices) {
            objectBallSprites[i]?.recycle()
            objectBallSprites[i] = null
        }
        objectBallSpriteRadius = 0f
        objectBallSpriteFailed = false
    }

    /**
     * 目标球全量预渲染：阴影、球体、花色带、号码一次画好，之后每帧只有一次 drawBitmap。
     * 颜色由 [numberedBallColor] 从球号决定，所以球号就是缓存键。
     * 任一前置图不可用（OOM）返回 null，调用方回退到矢量路径。
     */
    private fun objectBallSprite(number: Int, radius: Float): Bitmap? {
        if (number !in 1..15 || radius <= 0f) return null
        if (objectBallSpriteRadius != radius) {
            resetObjectBallSprites()
            objectBallSpriteRadius = radius
        }
        objectBallSprites[number]?.let { return it }
        if (objectBallSpriteFailed) return null
        val shadow = ballShadowSprite(radius) ?: return null
        val numberSprite = numberBitmap(number, radius * 0.52f) ?: return null

        val size = ballSpriteSize(radius)
        return try {
            val bitmap = Bitmap.createBitmap(size, size, Bitmap.Config.ARGB_8888)
            val canvas = Canvas(bitmap)
            val center = size / 2f
            canvas.drawBitmap(shadow, 0f, 0f, null)
            val body = Paint(Paint.ANTI_ALIAS_FLAG).apply { style = Paint.Style.FILL }
            if (isStriped(number)) {
                body.color = Color.WHITE
                canvas.drawCircle(center, center, radius, body)
                val clip = Path().apply { addCircle(center, center, radius, Path.Direction.CW) }
                canvas.save()
                canvas.clipPath(clip)
                body.color = numberedBallColor(number)
                val bandHalf = radius * 0.58f
                canvas.drawRect(
                    center - radius,
                    center - bandHalf,
                    center + radius,
                    center + bandHalf,
                    body,
                )
                canvas.restore()
            } else {
                body.color = numberedBallColor(number)
                canvas.drawCircle(center, center, radius, body)
            }
            // 球面高光：左上径向渐变，制造真实树脂光泽
            val gloss = Paint(Paint.ANTI_ALIAS_FLAG).apply {
                shader = RadialGradient(
                    center - radius * 0.32f,
                    center - radius * 0.38f,
                    radius * 0.72f,
                    intArrayOf(
                        Color.argb(210, 255, 255, 255),
                        Color.argb(70, 255, 255, 255),
                        Color.TRANSPARENT,
                    ),
                    floatArrayOf(0f, 0.35f, 1f),
                    Shader.TileMode.CLAMP,
                )
            }
            canvas.drawCircle(center, center, radius, gloss)
            // 底部微暗，增强体积感
            val shade = Paint(Paint.ANTI_ALIAS_FLAG).apply {
                shader = RadialGradient(
                    center + radius * 0.18f,
                    center + radius * 0.28f,
                    radius * 0.95f,
                    intArrayOf(Color.TRANSPARENT, Color.argb(90, 0, 0, 0)),
                    floatArrayOf(0.45f, 1f),
                    Shader.TileMode.CLAMP,
                )
            }
            canvas.drawCircle(center, center, radius, shade)
            canvas.drawBitmap(
                numberSprite,
                center - numberSprite.width / 2f,
                center - numberSprite.height / 2f,
                null,
            )
            objectBallSprites[number] = bitmap
            bitmap
        } catch (e: OutOfMemoryError) {
            objectBallSpriteFailed = true
            Log.w(PERF_TAG, "object ball sprite OOM; fall back to vector draw", e)
            null
        }
    }

    /**
     * 号码盘预渲染：白盘 + 数字画进一张小图，之后只贴图。
     * 失败（例如 OOM）返回 null，调用方回退到原来的 drawCircle + drawText。
     */
    private fun numberBitmap(number: Int, discR: Float): Bitmap? {
        if (number !in 1..15 || discR <= 0f) return null
        if (numberBitmapDiscR != discR) {
            resetNumberBitmaps()
            numberBitmapDiscR = discR
        }
        numberBitmaps[number]?.let { return it }
        if (numberBitmapFailed) return null

        val size = ceil(discR * 2f).toInt() + 4
        return try {
            val bitmap = Bitmap.createBitmap(size, size, Bitmap.Config.ARGB_8888)
            val canvas = Canvas(bitmap)
            val center = size / 2f
            canvas.drawCircle(center, center, discR, ballNumberBgPaint)
            ballNumberPaint.textSize = discR * 1.35f
            val baseline = center - (ballNumberPaint.ascent() + ballNumberPaint.descent()) / 2f
            canvas.drawText(numberLabels[number], center, baseline, ballNumberPaint)
            numberBitmaps[number] = bitmap
            bitmap
        } catch (e: OutOfMemoryError) {
            numberBitmapFailed = true
            Log.w(PERF_TAG, "number bitmap OOM; fall back to text", e)
            null
        }
    }

    /** 强制横桌（即使视口竖长）；台球页用竖屏 Activity 时开启。 */
    fun setForceLandscapeTable(force: Boolean) {
        synchronized(stateLock) {
            if (forceLandscapeTable == force) return
            forceLandscapeTable = force
            previousTableWidth = 0f
            needsRedraw = true
        }
        requestLayout()
        invalidate()
    }

    /**
     * 手动指定球桌在屏幕上的位置和大小（[l],[t],[r],[b] 是外框四边，单位 px）。
     * 矩形比例和球桌外框 1550:2830 不一致会被拒绝并返回 false —— 比例不对，台面边界就和图对不上了。
     * 传 null 恢复默认摆放（竖屏竖桌、横屏横桌，取放得更大的那个）。
     */
    fun setTableRect(l: Float, t: Float, r: Float, b: Float): Boolean = synchronized(stateLock) {
        if (r - l <= 0f || b - t <= 0f) return@synchronized false
        val aspect = (r - l) / (b - t)
        if (abs(aspect - outerWidthMm / outerHeightMm) > TABLE_ASPECT_TOLERANCE &&
            abs(aspect - outerHeightMm / outerWidthMm) > TABLE_ASPECT_TOLERANCE
        ) {
            return@synchronized false
        }
        useExplicitTableRect = true
        tableRect.set(l, t, r, b)
        previousTableWidth = 0f
        needsRedraw = true
        true
    }

    /** 恢复默认摆放。 */
    fun clearTableRect() = synchronized(stateLock) {
        useExplicitTableRect = false
        previousTableWidth = 0f
        needsRedraw = true
    }

    /**
     * 生成两张贴图：木框（木纹细线 + 内沿压暗）和台呢（绒面颗粒 + 四周压暗）。
     * 只在球桌尺寸变化时调用，避免每帧分配。
     */
    private fun buildTextures(outerW: Float, outerH: Float) {
        if (outerW <= 0f || outerH <= 0f) return
        if (abs(outerW - textureOuterW) < 2f && abs(outerH - textureOuterH) < 2f) return
        textureOuterW = outerW
        textureOuterH = outerH

        railTexture = buildRailBitmap(
            max(1, (outerW * TEXTURE_SCALE).toInt()),
            max(1, (outerH * TEXTURE_SCALE).toInt()),
            railWidthX * TEXTURE_SCALE,
            railWidthY * TEXTURE_SCALE,
        )
        feltTexture = buildFeltBitmap(
            max(1, (tableWidth * TEXTURE_SCALE).toInt()),
            max(1, (tableHeight * TEXTURE_SCALE).toInt()),
        )
    }

    /** 木框：底色 + 沿各自长边方向的木纹细线 + 内沿压暗，做出边框厚度。 */
    private fun buildRailBitmap(w: Int, h: Int, rx: Float, ry: Float): Bitmap {
        val bmp = Bitmap.createBitmap(w, h, Bitmap.Config.ARGB_8888)
        val c = Canvas(bmp)
        c.drawColor(RAIL_COLOR)

        val grain = Paint(Paint.ANTI_ALIAS_FLAG).apply { style = Paint.Style.STROKE }
        val rnd = Random(0x5EEDL)
        val wf = w.toFloat()
        val hf = h.toFloat()

        // 左右竖框：竖纹
        repeat(180) {
            val x = if (rnd.nextBoolean()) rnd.nextFloat() * rx else wf - rnd.nextFloat() * rx
            grain.color = Color.argb(14 + rnd.nextInt(30), 34, 18, 8)
            grain.strokeWidth = 0.6f + rnd.nextFloat() * 1.5f
            c.drawLine(x, 0f, x + (rnd.nextFloat() - 0.5f) * 3f, hf, grain)
        }
        // 上下横框：横纹
        repeat(180) {
            val y = if (rnd.nextBoolean()) rnd.nextFloat() * ry else hf - rnd.nextFloat() * ry
            grain.color = Color.argb(14 + rnd.nextInt(30), 34, 18, 8)
            grain.strokeWidth = 0.6f + rnd.nextFloat() * 1.5f
            c.drawLine(0f, y, wf, y + (rnd.nextFloat() - 0.5f) * 3f, grain)
        }

        // 内沿压暗（台面一侧），外沿提亮（屏幕一侧）
        val inner = Paint(Paint.ANTI_ALIAS_FLAG).apply {
            style = Paint.Style.STROKE
            strokeWidth = max(1.5f, min(rx, ry) * 0.55f)
            color = Color.argb(95, 18, 8, 2)
        }
        c.drawRect(RectF(rx, ry, wf - rx, hf - ry), inner)

        val outerEdge = Paint(Paint.ANTI_ALIAS_FLAG).apply {
            style = Paint.Style.STROKE
            strokeWidth = 1.4f
            color = Color.argb(55, 255, 224, 186)
        }
        c.drawRect(RectF(0.7f, 0.7f, wf - 0.7f, hf - 0.7f), outerEdge)
        return bmp
    }

    /** 台呢：底色 + 绒面颗粒 + 四周压暗。 */
    private fun buildFeltBitmap(w: Int, h: Int): Bitmap {
        val bmp = Bitmap.createBitmap(w, h, Bitmap.Config.ARGB_8888)
        val c = Canvas(bmp)
        c.drawColor(FELT_COLOR)

        val rnd = Random(0x1A2B3CL)
        val dot = Paint(Paint.ANTI_ALIAS_FLAG).apply { style = Paint.Style.FILL }
        val dots = (w.toLong() * h / 240L).toInt().coerceIn(200, 9000)
        repeat(dots) {
            val x = rnd.nextFloat() * w
            val y = rnd.nextFloat() * h
            dot.color = if (rnd.nextBoolean()) {
                Color.argb(8 + rnd.nextInt(14), 214, 244, 224)
            } else {
                Color.argb(8 + rnd.nextInt(16), 4, 28, 18)
            }
            c.drawCircle(x, y, 0.5f + rnd.nextFloat() * 1.2f, dot)
        }

        // 四周压暗，让台面有立体感（中间亮、边缘暗）
        val vignette = Paint(Paint.ANTI_ALIAS_FLAG).apply {
            style = Paint.Style.FILL
            shader = RadialGradient(
                w / 2f,
                h / 2f,
                max(w, h) * 0.78f,
                intArrayOf(Color.TRANSPARENT, Color.argb(64, 0, 14, 8)),
                floatArrayOf(0.55f, 1f),
                Shader.TileMode.CLAMP,
            )
        }
        c.drawRect(RectF(0f, 0f, w.toFloat(), h.toFloat()), vignette)
        return bmp
    }

    /** 开球点的屏幕坐标：长轴 3/4 处（横桌靠右、竖桌靠下），短轴居中。 */
    private fun headSpotX(): Float =
        if (landscapeLayout) tableLeft + tableWidth * HEAD_SPOT_RATIO else tableLeft + tableWidth / 2f

    private fun headSpotY(): Float =
        if (landscapeLayout) tableTop + tableHeight / 2f else tableTop + tableHeight * HEAD_SPOT_RATIO

    /** 母球：开球线上（长轴 3/4 处，靠屏幕近端）、短轴居中。 */
    private fun placeBallAtHeadSpot(ball: Ball) {
        ball.x = headSpotX()
        ball.y = headSpotY()
        ball.stop()
    }

    /**
     * 中八标准摆球：五排三角，顶球 1 号朝开球端，8 号在三角形正中心（第三排中间），
     * 底角一全色（7 号）一花色（13 号）。
     *
     * 三角沿台面长轴铺开：母球在一端，堆顶点在长轴 30% 处、整堆朝另一端展开。
     */
    private fun placeObjectBalls() {
        val r = ballRadiusPx
        if (r <= 0f) return
        val alongStart = longStart() + longLength() * RACK_APEX_RATIO
        val acrossCenter = shortCenter()
        // 2.02r：留一点点缝，避免初始就重叠触发碰撞分离抖动
        val stepX = r * 2.02f
        val stepY = stepX * 0.866f

        val byNumber = HashMap<Int, Ball>(objectBalls.size)
        for (ball in objectBalls) byNumber[ball.number] = ball

        for (row in RACK_ROWS.indices) {
            val numbers = RACK_ROWS[row]
            for (k in numbers.indices) {
                val ball = byNumber[numbers[k]] ?: continue
                ball.pocketed = false
                ball.stop()
                ball.renderOffsetX = 0f
                ball.renderOffsetY = 0f
                ballRenderer.resetOrientation(ball.number)
                val along = alongStart + row * stepY
                val across = acrossCenter + (k - row / 2f) * stepX
                if (landscapeLayout) {
                    ball.x = along
                    ball.y = across
                } else {
                    ball.x = across
                    ball.y = along
                }
            }
        }
    }

    /** 开球点是否空着（不与在场目标球重叠）。 */
    private fun isCueSpotFree(): Boolean {
        val x = headSpotX()
        val y = headSpotY()
        val limit = (ballRadiusPx * 2f) * 1.05f
        val limit2 = limit * limit
        return objectBalls.none { b ->
            if (b.pocketed) return@none false
            val dx = b.x - x
            val dy = b.y - y
            dx * dx + dy * dy < limit2
        }
    }

    /** 母球 + 目标球的缓存列表（布局时重建，物理循环直接遍历，零分配）。 */
    private fun allBalls(): List<Ball> = ballCache

    /** 是否有球还在动（直接遍历缓存，不建中间列表）。 */
    private fun anyBallMoving(): Boolean {
        for (ball in ballCache) {
            if (!ball.pocketed && !ball.isStopped(stopThreshold)) return true
        }
        return false
    }

    // ───────────────────────── 触摸 ─────────────────────────

    /**
     * 瞄准：优先按住球杆尾部/杆身拖动；出杆方向背离手指（握杆侧）。
     * 松手不击球；台面外且未点中球杆时返回 false，把事件让给控制条。
     */
    @SuppressLint("ClickableViewAccessibility")
    override fun onTouchEvent(event: MotionEvent): Boolean {
        synchronized(stateLock) {
            val cue = cueBall ?: return false
            if (!inputEnabled || rules.finished) return false

            // ── 自由球：先按住母球拖到想放的位置，松手后再瞄准击球 ──
            if (rules.ballInHand && !cuePlaced) {
                when (event.actionMasked) {
                    MotionEvent.ACTION_DOWN -> {
                        if (isOnTable(event.x, event.y)) {
                            placingCue = true
                            moveCueForPlacement(cue, event.x, event.y)
                            parent?.requestDisallowInterceptTouchEvent(true)
                            return true
                        }
                        return false
                    }

                    MotionEvent.ACTION_MOVE -> {
                        if (!placingCue) return false
                        moveCueForPlacement(cue, event.x, event.y)
                        onAimGesture?.invoke()
                        return true
                    }

                    MotionEvent.ACTION_UP, MotionEvent.ACTION_CANCEL -> {
                        if (!placingCue) return false
                        placingCue = false
                        moveCueForPlacement(cue, event.x, event.y)
                        cuePlaced = true
                        onAimGesture?.invoke()
                        return true
                    }
                }
                return false
            }

            // ── 正常击球：手指绕母球拖动 = 球杆跟着转（越远越精细）；轻点 = 直接瞄向该点 ──
            if (cue.pocketed) return false

            when (event.actionMasked) {
                MotionEvent.ACTION_DOWN -> {
                    if (anyBallMoving() || strikeAnimActive) return false
                    if (!isOnTable(event.x, event.y)) return false
                    aiming = true
                    remoteAimActive = false
                    touchMoved = false
                    touchDownX = event.x
                    touchDownY = event.y
                    touchDownMs = event.eventTime
                    lastTouchAngle = atan2(event.y - cue.y, event.x - cue.x)
                    parent?.requestDisallowInterceptTouchEvent(true)
                    return true
                }

                MotionEvent.ACTION_MOVE -> {
                    if (!aiming) return false
                    val slop = TOUCH_SLOP_DP * density
                    if (!touchMoved && hypot(event.x - touchDownX, event.y - touchDownY) < slop) return true
                    touchMoved = true
                    rotateAimByFinger(cue, event.x, event.y)
                    return true
                }

                MotionEvent.ACTION_UP -> {
                    if (!aiming) return false
                    aiming = false
                    if (!touchMoved && event.eventTime - touchDownMs < TAP_MAX_MS) {
                        aimAtPoint(cue, event.x, event.y)
                    }
                    return true
                }

                MotionEvent.ACTION_CANCEL -> {
                    val was = aiming
                    aiming = false
                    return was
                }
            }
            return false
        }
    }

    /**
     * 拖动瞄准：手指相对母球转过的角度 = 球杆转过的角度（同向，像用手拨着杆转）。
     * 手指离母球越近，同样的位移角度越大，所以按距离做阻尼，贴近母球时不会甩飞。
     */
    private fun rotateAimByFinger(cue: Ball, x: Float, y: Float) {
        val dist = hypot(x - cue.x, y - cue.y)
        val angle = atan2(y - cue.y, x - cue.x)
        var d = angle - lastTouchAngle
        while (d > Math.PI) d -= (2 * Math.PI).toFloat()
        while (d < -Math.PI) d += (2 * Math.PI).toFloat()
        lastTouchAngle = angle
        if (dist < cue.radius * 0.8f) return
        val damping = (dist / (cue.radius * 9f)).coerceIn(0.18f, 1f)
        nudgeAimRadians(d * damping)
    }

    /** 轻点：瞄准线直接指向手指（点在目标球上 = 正对球心）。 */
    private fun aimAtPoint(cue: Ball, x: Float, y: Float) {
        val dx = x - cue.x
        val dy = y - cue.y
        val len = hypot(dx, dy)
        if (len < cue.radius * 1.5f) return
        baseAimDx = dx / len
        baseAimDy = dy / len
        aimOffsetDeg = 0f
        aimLocked = true
        applyAim()
        onAimGesture?.invoke()
    }

    /** 以当前绝对方向为基准转动瞄准（弧度，正数顺时针）。 */
    private fun nudgeAimRadians(rad: Float) {
        if (abs(rad) < 1e-6f) return
        val a = atan2(aimDy, aimDx) + rad
        baseAimDx = cos(a)
        baseAimDy = sin(a)
        aimOffsetDeg = 0f
        aimLocked = true
        applyAim()
        onAimGesture?.invoke()
    }

    /** 微调滚轮：转动 degrees 度（正数顺时针）。 */
    fun nudgeAim(degrees: Float) = synchronized(stateLock) {
        if (!inputEnabled || anyBallMoving() || strikeAnimActive) return@synchronized
        remoteAimActive = false
        nudgeAimRadians(Math.toRadians(degrees.toDouble()).toFloat())
    }

    /** 自由球放置：把母球挪到手指位置，夹在台面内并挤出与其他球的重叠。 */
    private fun moveCueForPlacement(cue: Ball, x: Float, y: Float) {
        val r = cue.radius
        cue.x = x.coerceIn(tableLeft + r, tableLeft + tableWidth - r)
        cue.y = y.coerceIn(tableTop + r, tableTop + tableHeight - r)
        cue.stop()
        // 与目标球重叠就沿两球心连线推开
        for (other in objectBalls) {
            if (other.pocketed || other === cue) continue
            val dx = cue.x - other.x
            val dy = cue.y - other.y
            val minDist = r + other.radius + 0.5f
            val dist2 = dx * dx + dy * dy
            if (dist2 < minDist * minDist) {
                val dist = if (dist2 > 1e-6f) sqrt(dist2) else 0f
                val nx = if (dist > 1e-3f) dx / dist else 1f
                val ny = if (dist > 1e-3f) dy / dist else 0f
                cue.x = (other.x + nx * minDist)
                    .coerceIn(tableLeft + r, tableLeft + tableWidth - r)
                cue.y = (other.y + ny * minDist)
                    .coerceIn(tableTop + r, tableTop + tableHeight - r)
            }
        }
        needsRedraw = true
    }

    /** 母球是否与某颗在台面上的目标球重叠。 */
    private fun overlapsObjectBall(ball: Ball): Boolean {
        for (other in objectBalls) {
            if (other.pocketed || other === ball) continue
            val dx = other.x - ball.x
            val dy = other.y - ball.y
            val limit = other.radius + ball.radius + 0.5f
            if (dx * dx + dy * dy < limit * limit) return true
        }
        return false
    }

    /** 触摸点是否落在球桌范围内（台面 + 木框，留一点容差）。 */
    private fun isOnTable(x: Float, y: Float): Boolean {
        val pad = 6f * density
        return x >= tableLeft - railWidthX - pad && x <= tableLeft + tableWidth + railWidthX + pad &&
            y >= tableTop - railWidthY - pad && y <= tableTop + tableHeight + railWidthY + pad
    }

    /**
     * 击球：按当前瞄准方向 + 力度滑块击出母球。
     * @return true = 已击出；false = 有球在动 / 母球已进袋 / 力度为 0。
     */
    fun shootCue(): Boolean = synchronized(stateLock) {
        val cue = cueBall ?: return@synchronized false
        if (rules.finished || cue.pocketed) return@synchronized false
        if (shotInProgress || strikeAnimActive || anyBallMoving()) return@synchronized false
        val p = power.coerceIn(0f, 1f)
        if (p <= 0.01f) return@synchronized false
        // 自由球必须放在不压球的位置才能开杆
        if (rules.ballInHand) {
            if (overlapsObjectBall(cue)) return@synchronized false
            rules.takeBallInHand()
            cuePlaced = false
        }
        shotNo += 1
        remoteReplay = false
        beginStrike(cue, aimDx, aimDy, p, spinX, spinY)
        true
    }

    /**
     * 出杆：算好出球速度/旋转，先播放推杆动画，杆头碰到母球时（[launchPendingStrike]）才真正给速度。
     *
     * 加塞映射（与 taiqiupool/js/physics.js strike 一致）：spinA 右塞为正（圆盘 x），
     * spinB 高杆为正（圆盘 y 取反）；侧旋让出球方向偏一点（squirt），不改 UI 的瞄准线。
     */
    private fun beginStrike(cue: Ball, dx: Float, dy: Float, p: Float, sx: Float, sy: Float) {
        val speed = maxSpeed * p
        val spinA = sx
        val spinB = -sy
        val angle = atan2(dy, dx) - spinA * SQUIRT_RAD_PER_SPIN * p
        val dirX = cos(angle)
        val dirY = sin(angle)
        val spinCoeff = 5f / (2f * cue.radius)
        launchVx = dirX * speed
        launchVy = dirY * speed
        launchWx = -dirY * speed * spinB * TOP_SPIN_TRANSFER * spinCoeff
        launchWy = dirX * speed * spinB * TOP_SPIN_TRANSFER * spinCoeff
        launchWz = spinA * speed * SIDE_SPIN_TRANSFER * spinCoeff
        strikeAnimPower = p
        shot.clear()
        shotInProgress = true
        shotStep = 0L
        pendingFrame = null
        remoteAimActive = false
        aiming = false
        placingCue = false
        strikeAnimStartNs = System.nanoTime()
        strikeAnimActive = true
        needsRedraw = true
    }

    /** 推杆动画结束：杆头触球，母球出发。只在渲染线程、持锁调用。 */
    private fun launchPendingStrike() {
        val cue = cueBall ?: return
        strikeAnimActive = false
        // 出杆瞬间同步渲染插值快照，避免一帧回跳
        cue.prevX = cue.x
        cue.prevY = cue.y
        cue.vx = launchVx
        cue.vy = launchVy
        cue.wx = launchWx
        cue.wy = launchWy
        cue.wz = launchWz
        cue.sleeping = false
        shotStep = 0L
        hasBroken = true
    }

    /** 推杆动画进度 0..1（未在动画中返回 -1）。 */
    private fun strikeAnimProgress(): Float {
        if (!strikeAnimActive) return -1f
        val total = STRIKE_ANIM_BASE_NS + (STRIKE_ANIM_EXTRA_NS * strikeAnimPower).toLong()
        return ((System.nanoTime() - strikeAnimStartNs).toFloat() / total).coerceIn(0f, 1f)
    }

    // ───────────────────────── 物理 ─────────────────────────

    /** 固定子步长累加器：不足一个子步的余量留到下一帧。 */
    private var physicsAccumulator = 0f

    /**
     * 渲染插值系数 = 余量 / 子步长，范围 0..1。
     * 0 表示停在上一子步位置，1 表示已到当前子步位置；只给绘制用，不参与物理。
     */
    private var renderAlpha = 0f

    /**
     * 按真实耗时累积，固定 1/600 秒一步推进物理，步数不设上限。
     *
     * 帧间隔已在 Choreographer 帧回调里夹到 ≤ [MAX_FRAME_SECONDS]（50ms），所以单帧最多 30 个子步；
     * 超过 50ms 的部分直接丢掉、不补帧，避免切后台回来时一口气模拟几秒的死亡螺旋。
     */
    private fun runPhysics(frameSeconds: Float) {
        synchronized(stateLock) {
            if (strikeAnimActive) {
                // 推杆动画期间不推进物理（母球还没被击中）
                if (strikeAnimProgress() >= 1f) launchPendingStrike() else {
                    physicsAccumulator = 0f
                    renderAlpha = 0f
                    return
                }
            }
            consumeLateOrFarFrame()
            physicsAccumulator += frameSeconds
            while (physicsAccumulator >= PHYSICS_SUBSTEP_SECONDS) {
                stepPhysicsFixed(PHYSICS_SUBSTEP_SECONDS)
                physicsAccumulator -= PHYSICS_SUBSTEP_SECONDS
                if (shotInProgress) {
                    shotStep++
                    val f = pendingFrame
                    if (f != null && remoteReplay && shotStep >= f.step) {
                        pendingFrame = null
                        applyFrameLocked(f, fastForward = shotStep - f.step)
                    }
                }
            }
            renderAlpha = (physicsAccumulator / PHYSICS_SUBSTEP_SECONDS).coerceIn(0f, 1f)
        }
    }

    /**
     * 一个 1/600 秒子步，顺序不能变：
     * ① 位置分离 → ② 球球冲量（4 轮）→ ③ 撞库 → ④ 位置积分 → ⑤ 摩擦 → ⑥ 休眠。
     *
     * 先分离再算冲量，是因为球叠在一起时两球心连线已经不再是真实碰撞法线，
     * 直接用它会算出奇怪的弹射方向；先把重叠推开，法线才可信。
     *
     * 防穿隧完全靠固定子步长：满力 7600mm/s × 1/600s ≈ 12.7mm，小于球半径 26.25mm，
     * 也远小于两球相撞所需的 2R，所以每个子步做一次检测就不可能跨过目标，
     * 不需要扫掠检测/CCD/自适应细分；分离、冲量、撞库都按「每子步检测一次」执行。
     */
    private fun stepPhysicsFixed(dt: Float) {
        // 记录本子步的起点：绘制时按余量比例在 prev → 当前位置之间插值。
        val balls = ballCache
        for (i in balls.indices) {
            val ball = balls[i]
            ball.prevX = ball.x
            ball.prevY = ball.y
        }
        separateBalls()
        repeat(COLLISION_ITERATIONS) { resolveBallImpulses() }
        bounceBallsOffWalls()
        integratePositions(dt)
        applyFriction(dt)
        sleepSlowBalls()
    }

    /**
     * ① 位置分离：重叠两球沿球心连线对半推开。
     *
     * 分离的同时必须把两颗球都唤醒：休眠球在本步里不会被积分（integratePositions 会跳过），
     * 只把它标成醒着却不给它位移/速度，它下一帧就会被 sleepSlowBalls 重新睡回去，
     * 速度永远传不进休眠的球堆。
     */
    private fun separateBalls() {
        val balls = ballCache
        if (balls.isEmpty()) return
        for (i in balls.indices) {
            val a = balls[i]
            if (a.pocketed) continue
            for (j in i + 1 until balls.size) {
                val b = balls[j]
                if (b.pocketed) continue
                if (a.sleeping && b.sleeping) continue
                val dx = b.x - a.x
                val dy = b.y - a.y
                val sum = a.radius + b.radius
                val d2 = dx * dx + dy * dy
                if (d2 >= sum * sum) continue
                val d = sqrt(d2)
                val nx = if (d > 1e-4f) dx / d else 1f
                val ny = if (d > 1e-4f) dy / d else 0f
                val overlap = sum - d
                // 接触即唤醒，再对半推开；休眠球也一起参与本步积分，否则速度传不过去。
                a.sleeping = false
                b.sleeping = false
                val half = overlap * 0.5f
                a.x -= nx * half
                a.y -= ny * half
                b.x += nx * half
                b.y += ny * half
            }
        }
    }

    /**
     * ② 球球冲量：接触且正在接近（vAn - vBn > 0，n 由 a 指向 b）时处理，
     * 先交换法向分量、再整体乘 e=0.9，切向不动。
     * 正在远离的跳过，避免贴在一起的两颗球每步反复触发。
     *
     * 接触判据带 [CONTACT_SKIN] 容差：separateBalls 把两球推到刚好相切（d == sum），
     * 若只认"穿透"（d < sum），分离之后这一下永远检测不到，于是只分开、不给冲量。
     */
    private fun resolveBallImpulses() {
        val balls = ballCache
        if (balls.isEmpty()) return
        for (i in balls.indices) {
            val a = balls[i]
            if (a.pocketed) continue
            for (j in i + 1 until balls.size) {
                val b = balls[j]
                if (b.pocketed) continue
                if (a.sleeping && b.sleeping) continue

                val dx = b.x - a.x
                val dy = b.y - a.y
                val sum = a.radius + b.radius
                val reach = sum + CONTACT_SKIN
                if (dx * dx + dy * dy > reach * reach) continue

                val d = hypot(dx, dy)
                val nx: Float
                val ny: Float
                if (d <= 1e-4f) {
                    nx = 1f
                    ny = 0f
                } else {
                    nx = dx / d
                    ny = dy / d
                }

                // 真碰上就唤醒：休眠球不参与本步积分，速度给了也会被丢弃。
                a.sleeping = false
                b.sleeping = false

                // 首碰按"实际接触"记，而不是按"有冲量"记：
                // 贴球、被分离推开的贴边接触也要算碰到，否则规则层会误判「母球没碰到任何球」。
                if (shotInProgress && shot.firstContact == null) {
                    if (a.isCue) shot.firstContact = b else if (b.isCue) shot.firstContact = a
                }

                val vAn = a.vx * nx + a.vy * ny
                val vBn = b.vx * nx + b.vy * ny
                // 已经在分开：不产生冲量，防止贴球来回震荡
                if (vAn - vBn <= 0f) continue

                // 先交换法向分量（mid/half 就是纯交换），再整体乘恢复系数
                val mid = (vAn + vBn) * 0.5f
                val half = (vAn - vBn) * 0.5f
                val n1 = mid - half * BALL_RESTITUTION
                val n2 = mid + half * BALL_RESTITUTION

                a.vx += (n1 - vAn) * nx
                a.vy += (n1 - vAn) * ny
                b.vx += (n2 - vBn) * nx
                b.vy += (n2 - vBn) * ny
                a.sleeping = false
                b.sleeping = false
            }
        }
    }

    /**
     * ③ 撞库：四条边各做一次「速度松弛」（文档 §4.3）。
     *
     * 顺序固定：先把球推出嵌入，再改速度。法向 `0.78` 反向，切向由
     * `0.16·(vt - R·wz)` 修正后乘 `0.985`，侧旋被摩擦力矩吃掉一截并回写 `wz`。
     */
    private fun bounceBallsOffWalls() {
        val rails = cushions
        for (ball in ballCache) {
            if (ball.pocketed || ball.sleeping) continue
            val r = ball.radius
            var bounced = false

            // 逐条库边线段做「点到线段最近点 + 法向推出」；主库边在袋口处断开，
            // 球从断口穿过时不会被这里挡住，之后交给 isInsidePocket 判定落袋。
            for (s in rails) {
                val ax = s[0]
                val ay = s[1]
                val ex = s[2] - ax
                val ey = s[3] - ay
                val len2 = ex * ex + ey * ey
                if (len2 <= 1e-6f) continue

                var t = ((ball.x - ax) * ex + (ball.y - ay) * ey) / len2
                t = t.coerceIn(0f, 1f)
                val px = ax + ex * t
                val py = ay + ey * t
                var nx = ball.x - px
                var ny = ball.y - py
                val d = hypot(nx, ny)
                if (d <= 1e-4f || d >= r) continue

                nx /= d
                ny /= d
                // 先推出嵌入，再改速度；法向由最近点指向球心，斜面上也成立。
                ball.x += nx * (r - d)
                ball.y += ny * (r - d)
                if (ball.vx * nx + ball.vy * ny < 0f) {
                    relaxOnRail(ball, nx, ny)
                    bounced = true
                }
            }

            // 规则用：这一杆已经碰到过球、还在明显滚动时才算“碰库”
            if (bounced && shotInProgress && shot.firstContact != null && ball.speed > stopThreshold) {
                shot.railHit = true
            }
        }
    }

    /**
     * 单条库边的速度松弛（文档 §4.3）：**不是冲量解算**，而是分别改法向与切向速度。
     *
     * ```
     * rel   = vt - R·wz                 ← 接触点切向滑移，侧旋在这里进入
     * f     = -0.16·rel                 ← 切向摩擦修正量
     * vn'   = -0.78·vn                  ← 法向恢复
     * vt'   = (vt + f)·0.985            ← 额外 1.5% 切向损耗
     * wz   -= (5/2R)·f                  ← 摩擦力矩反作用于侧旋
     * wx,wy *= 0.92                     ← 库边让滚动轴“抓”一下
     * ```
     *
     * @param nx 库边内法向（指向台面内部）的 x 分量，取 ±1 或 0
     * @param ny 同上 y 分量
     */
    private fun relaxOnRail(ball: Ball, nx: Float, ny: Float) {
        val r = ball.radius
        if (r <= 0f) return
        // 切向基：法向逆时针转 90°，四条边同一套手性，wz 的效果才左右一致
        val tx = -ny
        val ty = nx
        val vn = ball.vx * nx + ball.vy * ny
        val vt = ball.vx * tx + ball.vy * ty
        val rel = vt - r * ball.wz
        val f = -CUSHION_FRICTION * rel
        val newVn = -CUSHION_RESTITUTION * vn
        val newVt = (vt + f) * CUSHION_TANGENT_DAMPING
        ball.wz -= (ROLL_TORQUE_FACTOR / r) * f
        ball.wx *= CUSHION_SPIN_DAMPING
        ball.wy *= CUSHION_SPIN_DAMPING
        ball.vx = nx * newVn + tx * newVt
        ball.vy = ny * newVn + ty * newVt
        ball.sleeping = false
    }

    /** ④ 位置积分 Pos += Vel*dt，顺带做进袋判定。 */
    private fun integratePositions(dt: Float) {
        for (ball in ballCache) {
            if (ball.pocketed || ball.sleeping) continue
            ball.x += ball.vx * dt
            ball.y += ball.vy * dt
            // 不再夹回台面内：库边在袋口处是断开的，球必须能真的越过内沿进入袋口。
            if (isInsidePocket(ball.x, ball.y)) pocket(ball)
        }
    }

    /**
     * ⑤ 摩擦：滑动 → 滚动两阶段（对齐 docs/specs/web-pool-physics-model.md §2）。
     *
     * 判据是**接触点滑移**而不是速度大小：`u = (vx - R·wy, vy + R·wx)`，
     * `|u| > [slipThresholdPx]` 说明球在台呢上打滑，否则当成纯滚动。
     *
     * - 滑动：[slideDecelPx] 的减速度沿 u 反向扣（μ 0.21），同时按 `Δω = (5/2R)·Δv`
     *   把摩擦的力矩积进滚动轴（文档 §3.3）——这一步是「跟进/缩杆」的来源
     * - 滚动：[rollDecelPx] 沿速度方向扣（μ 0.05），并把 ω 钳成无滑滚动 `ω = v/R`
     *
     * `wz` 不参与 [u] 的计算（文档 §3.1）：侧旋不改变接触点线速度，只与库边耦合。
     */
    private fun applyFriction(dt: Float) {
        if (pxPerMm <= 0f) return
        for (ball in ballCache) {
            if (ball.pocketed) continue
            val r = ball.radius
            if (r <= 0f) continue

            val oldVx = ball.vx
            val oldVy = ball.vy
            val sp = hypot(oldVx, oldVy)
            // 接触点滑移 = 线速度 + 角速度在球最低点产生的切向速度（wz 不参与）
            val ux = oldVx - r * ball.wy
            val uy = oldVy + r * ball.wx
            val slip = hypot(ux, uy)

            var vx = oldVx
            var vy = oldVy
            if (slip > slipThresholdPx) {
                // 滑动：摩擦力与滑移反向，单步最多把滑移抹平（扣过头会来回抽搐）
                val k = min(slideDecelPx * dt, slip) / slip
                val dvx = -ux * k
                val dvy = -uy * k
                vx += dvx
                vy += dvy
                // 力矩耦合：Δω = (5/2R)·Δv。ω 与 v 反向时摩擦会把球拉回来（缩杆）
                val torqueK = ROLL_TORQUE_FACTOR / r
                ball.wx += torqueK * dvy
                ball.wy -= torqueK * dvx
            } else if (sp > 0f) {
                // 滚动：沿自身速度方向扣滚动阻力，同时把角速度钳成无滑滚动
                val k = min(rollDecelPx * dt, sp) / sp
                vx -= oldVx * k
                vy -= oldVy * k
                ball.wx = -vy / r
                ball.wy = vx / r
            } else {
                // 既没有线速度也没有滑移：真的停住了
                ball.stop()
                continue
            }

            // 速度上限：防止一杆到底的高速球在一步里穿过别的球
            val newSp = hypot(vx, vy)
            if (newSp > maxSpeed) {
                val k = maxSpeed / newSp
                vx *= k
                vy *= k
            }
            ball.vx = vx
            ball.vy = vy
            ball.sleeping = false

            // 侧旋衰减（文档 §2.4）：12 rad/s² 线性衰减，|wz| < 2 归零。
            // wz 不进滑移判据 u，这里只负责让它衰减，真正的消耗发生在吃库（relaxOnRail）。
            val wzNow = ball.wz
            val wzStep = SPIN_DECAY_RAD * dt
            ball.wz = when {
                abs(wzNow) <= wzStep || abs(wzNow) < SPIN_FREEZE_RAD -> 0f
                wzNow > 0f -> wzNow - wzStep
                else -> wzNow + wzStep
            }
        }
    }

    /**
     * ⑥ 休眠判定（文档 §2.5）：线速度 < 6mm/s **且** 滚动轴 `|ω_roll|·R` < 18mm/s 才算停。
     *
     * 只看线速度会把「还在转、但已经走得很慢」的球冻住：无滑滚动下 ω 与 v 一一对应，
     * 提前冻结等于让球在最后一小段突然刹死。
     */
    private fun sleepSlowBalls() {
        for (ball in ballCache) {
            if (ball.pocketed) continue
            if (ball.vx == 0f && ball.vy == 0f) {
                ball.stop()
                continue
            }
            val rollSpeed = hypot(ball.wx, ball.wy) * ball.radius
            if (ball.speed < stopThreshold && rollSpeed <= spinStopThreshold) {
                ball.stop()
            }
        }
    }

    /**
     * 球心是否已经进入袋口。
     *
     * 先用偏移到台外的捕获圆判定；如果球心已经越过台面内沿，再按
     * 「捕获圆 + 球半径」兜底一次——球是穿过袋口斜面出的台，落袋而不是飞进木框。
     */
    private fun isInsidePocket(x: Float, y: Float): Boolean {
        for (p in pocketCenters) {
            val dx = x - p[0]
            val dy = y - p[1]
            if (dx * dx + dy * dy <= pocketRadius * pocketRadius) return true
        }

        val outside = x < tableLeft || x > tableLeft + tableWidth ||
            y < tableTop || y > tableTop + tableHeight
        if (!outside) return false

        val escapeRadius = pocketRadius + ballRadiusPx * 1.25f
        for (p in pocketCenters) {
            val dx = x - p[0]
            val dy = y - p[1]
            if (dx * dx + dy * dy <= escapeRadius * escapeRadius) return true
        }
        return false
    }

    private fun pocket(ball: Ball) {
        // 落袋动画：从捕获点滑向最近的袋心并缩小，避免球「凭空消失」
        var bestX = ball.x
        var bestY = ball.y
        var bestD = Float.MAX_VALUE
        for (p in pocketCenters) {
            val dx = p[0] - ball.x
            val dy = p[1] - ball.y
            val d = dx * dx + dy * dy
            if (d < bestD) {
                bestD = d
                bestX = p[0]
                bestY = p[1]
            }
        }
        if (pocketFx.size < 16) {
            pocketFx.add(PocketFx(ball, renderedX(ball), renderedY(ball), bestX, bestY, System.nanoTime()))
        }
        ball.pocketed = true
        ball.stop()
        ball.renderOffsetX = 0f
        ball.renderOffsetY = 0f
        pocketedCount++
        if (shotInProgress) {
            if (ball.isCue) shot.cuePotted = true else shot.potted.add(ball)
        }
    }

    // ───────────────────────── 瞄准计算 ─────────────────────────

    /** 没被用户改过方向时，自动朝最近的目标球；没有目标球时朝上（-y）。 */
    private fun updateAim() {
        if (aimLocked || anyBallMoving()) return
        val cue = cueBall ?: return
        var bestX = 0f
        var bestY = 0f
        var found = false
        var bestD2 = Float.MAX_VALUE
        for (b in objectBalls) {
            if (b.pocketed) continue
            val dx = b.x - cue.x
            val dy = b.y - cue.y
            val d2 = dx * dx + dy * dy
            if (d2 < bestD2) {
                bestD2 = d2
                bestX = b.x
                bestY = b.y
                found = true
            }
        }
        if (found && bestD2 > 1e-6f) {
            val d = sqrt(bestD2)
            baseAimDx = (bestX - cue.x) / d
            baseAimDy = (bestY - cue.y) / d
        } else {
            // 没有目标球可瞄：朝球堆那一端（横桌朝左、竖桌朝上）
            baseAimDx = if (landscapeLayout) -1f else 0f
            baseAimDy = if (landscapeLayout) 0f else -1f
        }
        aimOffsetDeg = 0f
        applyAim(markDirty = false)
    }


    /** 从球心沿 (dx,dy) 到内框（球心可活动边界）的距离。 */
    private fun distanceToWall(ball: Ball, dx: Float, dy: Float): Float {
        val minX = tableLeft + ball.radius
        val maxX = tableLeft + tableWidth - ball.radius
        val minY = tableTop + ball.radius
        val maxY = tableTop + tableHeight - ball.radius
        var t = Float.MAX_VALUE
        if (dx > 1e-4f) t = min(t, (maxX - ball.x) / dx)
        if (dx < -1e-4f) t = min(t, (minX - ball.x) / dx)
        if (dy > 1e-4f) t = min(t, (maxY - ball.y) / dy)
        if (dy < -1e-4f) t = min(t, (minY - ball.y) / dy)
        return if (t < 0f) 0f else t
    }

    // ───────────────────────── 绘制 ─────────────────────────

    /**
     * 每帧的“先逻辑、后绘制”：物理与状态更新全部在 `lockCanvas()` 之前完成。
     * 渲染线程用 Choreographer 对齐 VSYNC，dt 来自相邻两次帧回调的时间戳。
     */
    private fun updateLogic(dt: Float) {
        val frame = holder.surfaceFrame
        val w = if (width > 0) width else frame.width()
        val h = if (height > 0) height else frame.height()
        if (w > 0 && h > 0 &&
            (tableWidth <= 0f || tableWidth != previousTableWidth || tableHeight != previousTableHeight)
        ) {
            synchronized(stateLock) { layoutTable(w, h) }
            previousTableWidth = tableWidth
            previousTableHeight = tableHeight
        }

        runPhysics(dt)
        updateRemoteFollow(dt)
        updateBallVisuals(dt)
        resolveShotIfSettled()
        updateAim()
    }

    /**
     * 背景贴图：按视口做一次 centerCrop 预缩放，之后每帧只贴球桌外的四条边条。
     * 原图 2848×1600；等比放大到铺满画布后居中裁切，不拉伸变形。
     */
    private fun ensureBackdrop(w: Float, h: Float) {
        val outW = w.toInt().coerceAtLeast(1)
        val outH = h.toInt().coerceAtLeast(1)
        // 背景大图在后台线程解码+裁切，渲染线程先用纯色顶上，首帧立即出画面（不再黑屏等解码）
        val gen = ++backdropGeneration
        Thread({
            val out = buildBackdrop(outW, outH)
            post {
                if (gen != backdropGeneration) {
                    out?.recycle()
                    return@post
                }
                val old = backdropBitmap
                backdropBitmap = out
                if (old != null && old !== out) pendingRecycle = old
                needsRedraw = true
            }
        }, "pool-backdrop-decode").start()
    }

    @Volatile private var backdropGeneration = 0

    /** 被替换下来的旧背景图：等渲染线程确认不再使用后再回收。 */
    @Volatile private var pendingRecycle: Bitmap? = null

    private fun buildBackdrop(outW: Int, outH: Int): Bitmap? {
        // 图放在 res/drawable（按 mdpi 处理）：必须关掉密度缩放，否则会被系统按 476dpi 放大近 3 倍。
        val options = BitmapFactory.Options().apply {
            inScaled = false
            inPreferredConfig = Bitmap.Config.ARGB_8888
        }
        val src = try {
            val bounds = BitmapFactory.Options().apply {
                inJustDecodeBounds = true
                inScaled = false
            }
            BitmapFactory.decodeResource(resources, R.drawable.pool_bg, bounds)
            options.inSampleSize = sampleSizeFor(bounds.outWidth, bounds.outHeight, outW, outH)
            BitmapFactory.decodeResource(resources, R.drawable.pool_bg, options)
        } catch (_: OutOfMemoryError) {
            null
        } catch (_: RuntimeException) {
            null
        }
        if (src == null) return null
        val scale = max(outW.toFloat() / src.width, outH.toFloat() / src.height)
        val cropW = ceil(outW / scale).toInt().coerceIn(1, src.width)
        val cropH = ceil(outH / scale).toInt().coerceIn(1, src.height)
        val cropLeft = ((src.width - cropW) / 2).coerceIn(0, src.width - cropW)
        val cropTop = ((src.height - cropH) / 2).coerceIn(0, src.height - cropH)
        val out = try {
            Bitmap.createBitmap(outW, outH, Bitmap.Config.ARGB_8888)
        } catch (_: OutOfMemoryError) {
            src.recycle()
            return null
        } catch (_: RuntimeException) {
            src.recycle()
            return null
        }
        out.density = resources.displayMetrics.densityDpi
        val c = Canvas(out)
        backdropSrcRect.set(cropLeft, cropTop, cropLeft + cropW, cropTop + cropH)
        backdropRect.set(0f, 0f, outW.toFloat(), outH.toFloat())
        c.drawBitmap(src, backdropSrcRect, backdropRect, texturePaint)
        src.recycle()
        return out
    }

    /** 从已按屏幕尺寸预缩放的背景图里贴一条边条，源/目标取同一整数像素，避免二次缩放。 */
    private fun drawBackdropStrip(
        canvas: Canvas,
        bg: Bitmap,
        left: Float,
        top: Float,
        right: Float,
        bottom: Float,
    ) {
        if (right <= left || bottom <= top) return
        val l = left.toInt().coerceIn(0, bg.width)
        val t = top.toInt().coerceIn(0, bg.height)
        val r = ceil(right).toInt().coerceIn(0, bg.width)
        val b = ceil(bottom).toInt().coerceIn(0, bg.height)
        if (r <= l || b <= t) return
        backdropSrcRect.set(l, t, r, b)
        backdropRect.set(l.toFloat(), t.toFloat(), r.toFloat(), b.toFloat())
        canvas.drawBitmap(bg, backdropSrcRect, backdropRect, null)
    }

    /**
     * 只绘制，不推进物理。
     *
     * 物理、摆球、瞄准更新都在 [updateLogic] 里、`lockCanvas()` 之前完成；
     * 进入这里时球的位置已经是本帧最终位置，画布锁只包住绘制本身。
     */
    private fun drawFrame(canvas: Canvas) {
        val w = canvas.width.toFloat()
        val h = canvas.height.toFloat()
        if (w <= 0f || h <= 0f) return

        // 锁只包“拷数据”这一小段：取母球引用 + 取球列表引用，之后整帧绘制都不持锁。
        // objectBalls 只在建桌时整体替换一次、之后不再增删元素（只有每颗球的
        // pocketed / 位置在变），所以持有列表引用就足够安全，不必每帧 toList() 拷一份新列表
        // —— 每帧一个 ArrayList 的分配正是偶发 GC 尖峰的来源之一。
        var cue: Ball? = null
        var balls: List<Ball> = emptyList()
        synchronized(stateLock) {
            cue = cueBall
            balls = objectBalls
        }
        // 背景图是最底层：先铺满画布，再画球桌。球桌区域随后会被不透明缓存整块盖住，
        // 所以只贴台外四条边条，避免每帧把中间被盖住的像素再刷一遍。
        if (backdropW != w || backdropH != h) {
            backdropW = w
            backdropH = h
            ensureBackdrop(w, h)
        }
        pendingRecycle?.let {
            pendingRecycle = null
            it.recycle()
        }
        val bg = backdropBitmap
        if (bg == null) {
            canvas.drawColor(PAGE_BG_COLOR)
        } else if (tableRect.isEmpty) {
            backdropRect.set(0f, 0f, w, h)
            canvas.drawBitmap(bg, null, backdropRect, null)
        } else {
            val left = tableRect.left.coerceIn(0f, w)
            val top = tableRect.top.coerceIn(0f, h)
            val right = tableRect.right.coerceIn(0f, w)
            val bottom = tableRect.bottom.coerceIn(0f, h)
            if (left > 0f) drawBackdropStrip(canvas, bg, 0f, 0f, left, h)
            if (right < w) drawBackdropStrip(canvas, bg, right, 0f, w, h)
            if (top > 0f) drawBackdropStrip(canvas, bg, left, 0f, right, top)
            if (bottom < h) drawBackdropStrip(canvas, bg, left, bottom, right, h)
        }

        // 球桌：优先贴“屏幕尺寸预缩放缓存”，每帧只做一次 1:1 drawBitmap；
        // 缓存尚未生成/生成失败时才退回原来的每帧缩放（含横屏旋转）。
        val table = tableBitmap
        val cachedTable = tableCacheFor()
        noteTableCacheMode(cachedTable != null)
        if (cachedTable != null) {
            // 缓存只覆盖球桌外框，按 tableRect 左上角 1:1 贴回：不做整屏 blit、
            // 也不做 alpha 混合（缓存已标记不透明）。
            canvas.drawBitmap(cachedTable, tableRect.left, tableRect.top, null)
        } else if (table != null) {
            srcRect.set(tableInset)
            if (landscapeLayout) {
                // 整图是按竖桌出的（3871×6451）；横桌时绕台心转 90° 贴上去，
                // 图里左右长边上的中袋正好落到台面上下正中，不必重出图。
                val cx = tableRect.centerX()
                val cy = tableRect.centerY()
                canvas.save()
                canvas.rotate(90f, cx, cy)
                dstRect.set(
                    cx - tableRect.height() / 2f,
                    cy - tableRect.width() / 2f,
                    cx + tableRect.height() / 2f,
                    cy + tableRect.width() / 2f,
                )
                canvas.drawBitmap(table, srcRect, dstRect, texturePaint)
                canvas.restore()
            } else {
                canvas.drawBitmap(table, srcRect, tableRect, texturePaint)
            }
        } else {
            // 图还没解出来（或解码失败）：先用代码画的木框 + 台呢顶上
            val rail = railTexture
            val felt = feltTexture
            if (rail != null && felt != null) {
                dstRect.set(tableRect)
                srcRect.set(0, 0, rail.width, rail.height)
                canvas.drawBitmap(rail, srcRect, dstRect, texturePaint)

                dstRect.set(tableLeft, tableTop, tableLeft + tableWidth, tableTop + tableHeight)
                srcRect.set(0, 0, felt.width, felt.height)
                canvas.drawBitmap(felt, srcRect, dstRect, texturePaint)
            } else {
                canvas.drawRect(tableRect, railPaint)
                canvas.drawRect(tableLeft, tableTop, tableLeft + tableWidth, tableTop + tableHeight, feltPaint)
            }
        }

        // 开球线：横桌是一条竖线（长轴 3/4 处），竖桌是一条横线
        if (landscapeLayout) {
            val headX = headSpotX()
            canvas.drawLine(headX, tableTop, headX, tableTop + tableHeight, headStringPaint)
        } else {
            val headY = headSpotY()
            canvas.drawLine(tableLeft, headY, tableLeft + tableWidth, headY, headStringPaint)
        }

        // 贴图自带六个袋口；代码画的袋口只在兜底绘制时补
        if (table == null) drawPockets(canvas)

        // 瞄准线 / 预测线（只在球都停下、准备击球时显示；压在球下面，避免盖住球）
        val canAim = !rules.ballInHand || cuePlaced || remoteAimActive || strikeAnimActive
        val aimCue = cue
        val striking = strikeAnimActive
        val canShowCue = aimCue != null && !aimCue.pocketed &&
            (striking || !anyBallMoving()) && !rules.finished && canAim && !placingCue
        if (canShowCue && !striking) {
            drawAimLines(canvas, aimCue, aimDx, aimDy)
        }

        // 目标球：ball 是帧首在锁内取的引用，绘制过程不持锁，也不产生新列表。
        for (ball in balls) {
            if (!ball.pocketed) drawObjectBall(canvas, ball)
        }

        if (cue != null && !cue.pocketed) {
            drawObjectBall(canvas, cue)
        }
        drawPocketFx(canvas)

        // 球杆最后画：在球桌缓存和所有球之上，杆尾伸出台桌也不会被盖住。
        if (canShowCue) {
            drawCueStick(canvas, aimCue, aimDx, aimDy)
        }
        // 记分板 / 轮次 / 自由球 / 胜利横幅都在 XML 里，这里只画背景、台面、球和球杆
        if (hudDirty) {
            hudDirty = false
            onHudChanged?.invoke()
        }
    }

    /**
     * 记录一帧四段耗时；每 [PERF_SAMPLE_FRAMES] 帧输出一次 avg/max/p95。
     * 单位是 ns，日志统一换算成 ms；四段依次是 updateLogic、lockCanvas、
     * drawFrame、unlockCanvasAndPost。
     */
    private fun recordFramePerf(
        updateNs: Long,
        lockNs: Long,
        drawNs: Long,
        unlockNs: Long,
        tableHit: Boolean,
    ) {
        perfUpdateNs[perfSampleCount] = updateNs
        perfLockNs[perfSampleCount] = lockNs
        perfDrawNs[perfSampleCount] = drawNs
        perfUnlockNs[perfSampleCount] = unlockNs
        if (tableHit) perfTableHitFrames++ else perfTableFallbackFrames++
        perfSampleCount++
        if (perfSampleCount < PERF_SAMPLE_FRAMES) return

        val n = perfSampleCount
        val updateAvg = averageMs(perfUpdateNs, n)
        val lockAvg = averageMs(perfLockNs, n)
        val drawAvg = averageMs(perfDrawNs, n)
        val unlockAvg = averageMs(perfUnlockNs, n)

        perfUpdateNs.sort()
        perfLockNs.sort()
        perfDrawNs.sort()
        perfUnlockNs.sort()
        val p95 = p95Index(n)
        val table = when {
            perfTableFallbackFrames == 0 -> "hit"
            perfTableHitFrames == 0 -> "fallback"
            else -> "mixed(${perfTableHitFrames}/${perfTableFallbackFrames})"
        }

        Log.d(
            PERF_TAG,
            String.format(
                Locale.US,
                "frame ms avg/max/p95 n=%d update=%.2f/%.2f/%.2f lock=%.2f/%.2f/%.2f draw=%.2f/%.2f/%.2f unlock=%.2f/%.2f/%.2f table=%s",
                n,
                updateAvg,
                perfUpdateNs[n - 1] / 1_000_000.0,
                perfUpdateNs[p95] / 1_000_000.0,
                lockAvg,
                perfLockNs[n - 1] / 1_000_000.0,
                perfLockNs[p95] / 1_000_000.0,
                drawAvg,
                perfDrawNs[n - 1] / 1_000_000.0,
                perfDrawNs[p95] / 1_000_000.0,
                unlockAvg,
                perfUnlockNs[n - 1] / 1_000_000.0,
                perfUnlockNs[p95] / 1_000_000.0,
                table,
            ),
        )
        perfSampleCount = 0
        perfTableHitFrames = 0
        perfTableFallbackFrames = 0
    }

    private fun averageMs(values: LongArray, count: Int): Double {
        var sum = 0L
        for (i in 0 until count) sum += values[i]
        return sum / 1_000_000.0 / count
    }

    /** 最近秩 p95：第 ceil(0.95*n) 个值，0 基下标；调用前数组已排序。 */
    private fun p95Index(count: Int): Int =
        ((count * 95 + 99) / 100 - 1).coerceIn(0, count - 1)

    /**
     * 六个袋口：先画一条从袋心指向木框外侧的粗胶囊当"开口"，
     * 再叠一个黑色圆，中袋在短边上就能明显看到缺口感。
     */
    private fun drawPockets(canvas: Canvas) {
        val tableCx = tableLeft + tableWidth / 2f
        val tableCy = tableTop + tableHeight / 2f
        for (p in pockets) {
            var ox = p[0] - tableCx
            var oy = p[1] - tableCy
            val len = hypot(ox, oy)
            if (len > 1e-3f) {
                ox /= len
                oy /= len
            } else {
                ox = 0f
                oy = -1f
            }
            // 开口朝哪条边走，就用那条边的框宽做长度
            val armLen = if (abs(ox) > abs(oy)) railWidthX * 0.95f else railWidthY * 0.95f
            canvas.drawLine(p[0], p[1], p[0] + ox * armLen, p[1] + oy * armLen, pocketArmPaint)
            canvas.drawCircle(p[0], p[1], pocketRadius, pocketPaint)
        }
    }

    /**
     * 瞄准线 + 预测线（球杆由 drawFrame 在所有球之后单独画）。
     * 瞄准线从母球球面沿瞄准方向一直画到撞台边或撞球为止；
     * 命中目标球时补幽灵球，以及"目标球被撞后沿两球心连线前进"的固定长度预测线。
     */
    private fun drawAimLines(canvas: Canvas, cue: Ball, dx: Float, dy: Float) {
        val distToWall = distanceToWall(cue, dx, dy)

        // 找瞄准线上最先撞到的目标球
        var hitBall: Ball? = null
        var hitT = distToWall
        for (b in objectBalls) {
            if (b.pocketed) continue
            val ex = b.x - cue.x
            val ey = b.y - cue.y
            val proj = ex * dx + ey * dy
            if (proj <= 0f) continue
            val contactDist = cue.radius + b.radius
            val perp2 = (ex * ex + ey * ey) - proj * proj
            if (perp2 > contactDist * contactDist) continue
            val t = proj - sqrt(contactDist * contactDist - perp2)
            if (t > 0f && t < hitT) {
                hitT = t
                hitBall = b
            }
        }

        // 瞄准线画到撞台边或撞球为止（hitT 已是两者中较近的距离），不再固定截断。
        val lineEnd = hitT
        if (lineEnd > cue.radius) {
            canvas.drawLine(
                cue.x + dx * cue.radius,
                cue.y + dy * cue.radius,
                cue.x + dx * lineEnd,
                cue.y + dy * lineEnd,
                aimLinePaint,
            )
        }

        val target = hitBall
        if (target != null) {
            val cx = cue.x + dx * hitT
            val cy = cue.y + dy * hitT

            // 幽灵球：母球撞上目标球的那一刻
            canvas.drawCircle(cx, cy, cue.radius, ghostPaint)

            // 目标球预测轨迹：沿两球心连线（等质量正碰后目标球就走这条线）
            var nx = target.x - cx
            var ny = target.y - cy
            val len = hypot(nx, ny)
            if (len > 1e-3f) {
                nx /= len
                ny /= len
                // 预测线只画固定长度的一段（球桌短边的 1/4，最多 200dp），不一路画到台边。
                val t = min(200f * density, shortLength() * 0.25f)
                canvas.drawLine(
                    target.x,
                    target.y,
                    target.x + nx * t,
                    target.y + ny * t,
                    predictPaint,
                )
            }
        }
    }

    /**
     * 球杆：杆头朝母球，沿瞄准方向的反向拉出去；力度越大杆头离球越远（蓄力感）。
     * 杆按贴图原始长度画满，超出球桌/屏幕的部分交给画布裁切，不再按台边截断。
     */
    private fun drawCueStick(canvas: Canvas, cue: Ball, dx: Float, dy: Float) {
        val bitmap = ensureCueBitmap()
        val crop = cueBitmapCrop
        if (bitmap == null || crop == null) {
            drawCueStickLegacy(canvas, cue, dx, dy)
            return
        }

        val tipGap = cueTipGap(cue)
        val cueWidth = CUE_BITMAP_WIDTH_DP * density
        val imageScale = cueWidth / crop.width()
        // 杆按贴图原始长度画满，不再按反向台边截断：杆尾伸到台外由画布自然裁切。
        val cueLength = crop.height() * imageScale

        val tipX = cue.x - dx * tipGap
        val tipY = cue.y - dy * tipGap
        // 图片 +Y 轴（杆头→杆尾）转到 (-dx,-dy)，杆头钉在母球前，杆尾向后延伸。
        val angle = Math.toDegrees(atan2(dx, -dy).toDouble()).toFloat()
        val srcH = ceil(cueLength / imageScale).toInt().coerceIn(1, crop.height())
        // 图片本身有轻微透视，杆头中心不在透明裁切框的正中：用杆头中心做锚点，别让杆头偏出瞄准线。
        val dstLeft = -(cueBitmapTipX - crop.left) * imageScale
        cueSrcRect.set(crop.left, crop.top, crop.right, crop.top + srcH)
        cueDstRect.set(dstLeft, 0f, dstLeft + cueWidth, cueLength)

        canvas.save()
        canvas.translate(tipX, tipY)
        canvas.rotate(angle)
        canvas.drawBitmap(bitmap, cueSrcRect, cueDstRect, cueBitmapPaint)
        canvas.restore()
    }

    /**
     * 杆头到母球心的距离：瞄准时随力度后拉（蓄力感）；出杆动画里先再收一点、再加速推到触球。
     */
    private fun cueTipGap(cue: Ball): Float {
        val rest = cue.radius + 10f * density + power * CUE_PULL_MAX * density
        val t = strikeAnimProgress()
        if (t < 0f) return rest
        val windup = rest + strikeAnimPower * CUE_PULL_MAX * density * 0.45f
        return if (t < 0.38f) {
            val e = t / 0.38f
            rest + (windup - rest) * (e * (2f - e))
        } else {
            val e = (t - 0.38f) / 0.62f
            // 加速推杆（ease-in），终点杆头贴住母球
            windup + (cue.radius * 1.02f - windup) * (e * e)
        }
    }

    /** 贴图解码失败时的旧矢量兜底，正常路径不会走到。 */
    private fun drawCueStickLegacy(canvas: Canvas, cue: Ball, dx: Float, dy: Float) {
        val tipGap = cueTipGap(cue)
        val frameAllowance = max(railWidthX, railWidthY)
        val maxBackLen = distanceToWall(cue, -dx, -dy) + frameAllowance
        val cueLength = min(longLength() * 0.45f, max(maxBackLen, longLength() * 0.16f))
        val shaftEnd = tipGap + cueLength * 0.42f
        val buttEnd = tipGap + cueLength

        val tipX = cue.x - dx * tipGap
        val tipY = cue.y - dy * tipGap
        val shaftX = cue.x - dx * shaftEnd
        val shaftY = cue.y - dy * shaftEnd
        val buttX = cue.x - dx * buttEnd
        val buttY = cue.y - dy * buttEnd

        canvas.drawLine(tipX, tipY, shaftX, shaftY, cueShaftPaint)
        canvas.drawLine(shaftX, shaftY, buttX, buttY, cueButtPaint)
    }

    /**
     * 只解码一次 pool_cue.png；用 1/4 采样把 874×6762 压到约 218×1690，
     * 再扫一遍 alpha 找内容边界，避免把图片四周的透明留白算进杆长。
     */
    private fun ensureCueBitmap(): Bitmap? {
        if (cueBitmapLoaded) return cueBitmap
        cueBitmapLoaded = true

        // 资源已预缩到约 220×1690（原 874×6762 的 1/4），直接按原尺寸解码
        val options = BitmapFactory.Options().apply {
            inSampleSize = 1
            inScaled = false
        }
        val decoded = try {
            BitmapFactory.decodeResource(resources, R.drawable.pool_cue, options)
        } catch (e: OutOfMemoryError) {
            Log.w(PERF_TAG, "pool_cue OOM; fall back to line cue", e)
            null
        } catch (e: Throwable) {
            Log.w(PERF_TAG, "pool_cue decode failed; fall back to line cue", e)
            null
        } ?: return null

        val w = decoded.width
        val h = decoded.height
        if (w <= 0 || h <= 0) {
            decoded.recycle()
            return null
        }
        val pixels = IntArray(w * h)
        decoded.getPixels(pixels, 0, w, 0, 0, w, h)
        var minX = w
        var minY = h
        var maxX = -1
        var maxY = -1
        var i = 0
        for (y in 0 until h) {
            for (x in 0 until w) {
                if (pixels[i] ushr 24 != 0) {
                    if (x < minX) minX = x
                    if (x > maxX) maxX = x
                    if (y < minY) minY = y
                    if (y > maxY) maxY = y
                }
                i++
            }
        }
        if (maxX < minX || maxY < minY) {
            decoded.recycle()
            return null
        }
        // 杆头中心：取内容顶部 1% 的行宽中点均值，抵消贴图自身的轻微透视。
        val tipBandEnd = min(maxY + 1, minY + max(1, (maxY - minY + 1) / 100))
        var tipSum = 0.0
        var tipRows = 0
        for (y in minY until tipBandEnd) {
            val rowStart = y * w
            var rowMin = w
            var rowMax = -1
            for (x in 0 until w) {
                if (pixels[rowStart + x] ushr 24 != 0) {
                    if (x < rowMin) rowMin = x
                    if (x > rowMax) rowMax = x
                }
            }
            if (rowMax >= rowMin) {
                tipSum += (rowMin + rowMax) * 0.5
                tipRows++
            }
        }
        cueBitmapTipX =
            if (tipRows > 0) (tipSum / tipRows).toFloat() else (minX + maxX + 1) * 0.5f
        cueBitmap = decoded
        cueBitmapCrop = Rect(minX, minY, maxX + 1, maxY + 1)
        return decoded
    }

    /**
     * 绘制位置 = 上一子步位置与当前子步位置按 [renderAlpha] 混合。
     * 静止/进袋的球直接画物理位置，避免摆放、回点后残留的 prev 把球画到旧位置。
     */
    private fun renderedX(ball: Ball): Float =
        (if (ball.sleeping || ball.pocketed) ball.x
        else ball.prevX + (ball.x - ball.prevX) * renderAlpha) + ball.renderOffsetX

    private fun renderedY(ball: Ball): Float =
        (if (ball.sleeping || ball.pocketed) ball.y
        else ball.prevY + (ball.y - ball.prevY) * renderAlpha) + ball.renderOffsetY

    /** 目标球：全色球实心、花色球白底 + 彩带 + 号码盘；正常路径贴预渲染 sprite。 */
    private fun drawObjectBall(canvas: Canvas, ball: Ball) {
        val x = renderedX(ball)
        val y = renderedY(ball)
        // 逐像素 3D 球：朝向随滚动变化，号码/花色带会转；投影单独一层压在下面。
        val lit = ballRenderer.bitmapFor(ball.number, ball.color)
        if (lit != null) {
            drawBallShadow(canvas, x, y, ball.radius, ball.color)
            val half = ballRenderer.bitmapSize() / 2f
            canvas.drawBitmap(lit, x - half, y - half, null)
            return
        }
        val sprite = objectBallSprite(ball.number, ball.radius)
        if (sprite != null) {
            canvas.drawBitmap(sprite, x - sprite.width / 2f, y - sprite.height / 2f, null)
            return
        }
        // OOM 兜底：保持原来的矢量画法（投影已换成预渲染环）。
        drawBallShadow(canvas, x, y, ball.radius, ball.color)
        if (isStriped(ball.number)) {
            canvas.drawCircle(x, y, ball.radius, ballBodyPaint)
            stripeClipPath.reset()
            stripeClipPath.addCircle(x, y, ball.radius, Path.Direction.CW)
            canvas.save()
            canvas.clipPath(stripeClipPath)
            bandPaint.color = ball.color
            val bandHalf = ball.radius * 0.58f
            canvas.drawRect(
                x - ball.radius,
                y - bandHalf,
                x + ball.radius,
                y + bandHalf,
                bandPaint,
            )
            canvas.restore()
        } else {
            ballBodyPaint.color = ball.color
            canvas.drawCircle(x, y, ball.radius, ballBodyPaint)
        }

        val discR = ball.radius * 0.52f
        val numberSprite = numberBitmap(ball.number, discR)
        if (numberSprite != null) {
            canvas.drawBitmap(
                numberSprite,
                x - numberSprite.width / 2f,
                y - numberSprite.height / 2f,
                null,
            )
        } else {
            // OOM/异常兜底：保持原来的矢量画法。
            canvas.drawCircle(x, y, discR, ballNumberBgPaint)
            if (ball.number > 0) {
                ballNumberPaint.textSize = discR * 1.35f
                val baseline = y - (ballNumberPaint.ascent() + ballNumberPaint.descent()) / 2f
                canvas.drawText(numberLabels[ball.number], x, baseline, ballNumberPaint)
            }
        }
    }

    /** 落袋动画：沿捕获点 → 袋心滑入并缩小淡出，约 [POCKET_FX_NS]。 */
    private fun drawPocketFx(canvas: Canvas) {
        if (pocketFx.isEmpty()) return
        val now = System.nanoTime()
        val it = pocketFx.iterator()
        while (it.hasNext()) {
            val fx = it.next()
            val t = ((now - fx.startNs).toFloat() / POCKET_FX_NS).coerceIn(0f, 1f)
            // 球被重新摆回台面（回点/自由球/重开）就立刻结束动画
            if (t >= 1f || !fx.ball.pocketed) {
                it.remove()
                continue
            }
            val e = t * t * (3f - 2f * t)
            val x = fx.x + (fx.px - fx.x) * e
            val y = fx.y + (fx.py - fx.y) * e
            val scale = 1f - 0.45f * e
            val bmp = ballRenderer.bitmapFor(fx.ball.number, fx.ball.color) ?: continue
            val half = ballRenderer.bitmapSize() / 2f * scale
            fxPaint.alpha = ((1f - e * e) * 255f).toInt().coerceIn(0, 255)
            fxRect.set(x - half, y - half, x + half, y + half)
            canvas.drawBitmap(bmp, null, fxRect, fxPaint)
        }
    }

    /** 每帧：按角速度转动球体朝向，衰减联机校正残差。 */
    private fun updateBallVisuals(dt: Float) {
        if (dt <= 0f) return
        val decay = kotlin.math.exp(-dt * OFFSET_DECAY_PER_S)
        for (ball in ballCache) {
            if (ball.pocketed) continue
            if (!ball.sleeping) ballRenderer.integrate(ball.number, ball.wx, ball.wy, ball.wz, dt)
            if (ball.renderOffsetX != 0f || ball.renderOffsetY != 0f) {
                ball.renderOffsetX *= decay
                ball.renderOffsetY *= decay
                if (abs(ball.renderOffsetX) < 0.3f && abs(ball.renderOffsetY) < 0.3f) {
                    ball.renderOffsetX = 0f
                    ball.renderOffsetY = 0f
                }
                visualsPending = true
            }
        }
    }

    /**
     * 一杆全部停下后交代给规则：统计剩余球、拿裁决、落实 8 号回点与自由球。
     * 只在渲染线程调用（drawFrame 里紧跟 stepPhysics）。
     */
    private fun resolveShotIfSettled() {
        if (!shotInProgress || strikeAnimActive) return
        synchronized(stateLock) {
            if (anyBallMoving() || strikeAnimActive) return
            // 对端还有更晚的帧没套用：先别收杆
            if (remoteReplay && pendingFrame != null) return
            shotInProgress = false
            if (remoteReplay) {
                // 对端出的杆：只回放物理，规则以对端结算快照为准
                remoteReplay = false
                shot.clear()
                hudDirty = true
                onShotSettled?.invoke()
                return
            }

            val solidsLeft = objectBalls.count { !it.pocketed && BallGroup.of(it.number) == BallGroup.SOLID }
            val stripesLeft = objectBalls.count { !it.pocketed && BallGroup.of(it.number) == BallGroup.STRIPE }
            val verdict = rules.resolve(shot, solidsLeft, stripesLeft)
            shot.clear()

            if (verdict.respotEight) respotEightBall()
            if (rules.ballInHand && !rules.finished) placeCueForBallInHand()
            hudDirty = true
            onShotSettled?.invoke()
        }
    }

    /** 8 号提前进袋：放回置球点（被占就沿长轴往球堆方向找空位），不判负。 */
    private fun respotEightBall() {
        val eight = objectBalls.firstOrNull { it.number == 8 } ?: return
        eight.pocketed = false
        eight.stop()
        val longMin = longStart() + eight.radius
        val longMax = longStart() + longLength() - eight.radius
        val shortMin = shortStart() + eight.radius
        val shortMax = shortStart() + shortLength() - eight.radius
        var along = longStart() + longLength() * RACK_APEX_RATIO
        var across = shortCenter()
        setAlongAcross(eight, along, across)
        var guard = 0
        while (guard++ < 120 && overlapsObjectBall(eight)) {
            along += ballRadiusPx * 0.4f
            if (along > longMax) {
                along = longStart() + longLength() * RACK_APEX_RATIO
                across += ballRadiusPx * 0.8f
                if (across > shortMax) across = shortCenter()
            }
            setAlongAcross(eight, along.coerceIn(longMin, longMax), across.coerceIn(shortMin, shortMax))
        }
        eight.vx = 0f
        eight.vy = 0f
    }

    /** 自由球开始：母球回到台面（放开球点，被占就往球堆方向找空位），等玩家拖到想放的位置。 */
    private fun placeCueForBallInHand() {
        val cue = cueBall ?: return
        cuePlaced = false
        cue.pocketed = false
        cue.stop()
        if (isCueSpotFree()) {
            placeBallAtHeadSpot(cue)
        } else {
            placeByRatios(cue, HEAD_SPOT_RATIO, 0.5f)
        }
        val longMin = longStart() + cue.radius
        val longMax = longStart() + longLength() - cue.radius
        val shortMin = shortStart() + cue.radius
        val shortMax = shortStart() + shortLength() - cue.radius
        var along = if (landscapeLayout) cue.x else cue.y
        var across = if (landscapeLayout) cue.y else cue.x
        var guard = 0
        while (guard++ < 120 && overlapsObjectBall(cue)) {
            along += ballRadiusPx * 0.4f
            if (along > longMax) {
                along = longStart() + longLength() * RACK_APEX_RATIO
                across += ballRadiusPx * 0.8f
                if (across > shortMax) across = shortCenter()
            }
            setAlongAcross(cue, along.coerceIn(longMin, longMax), across.coerceIn(shortMin, shortMax))
        }
        cue.x = cue.x.coerceIn(tableLeft + cue.radius, tableLeft + tableWidth - cue.radius)
        cue.y = cue.y.coerceIn(tableTop + cue.radius, tableTop + tableHeight - cue.radius)
    }

    // ───────────────────────── 记分板（XML HUD 的数据源） ─────────────────────────

    /**
     * 记分板快照：谁击球、各自球组、托盘里哪几颗已经进袋、是否自由球 / 结束。
     * 由 Activity 每次收到 [onHudChanged] 后取一次；不在渲染循环里用。
     */
    class PoolHudState(
        val current: Int,
        val finished: Boolean,
        val winner: Int,
        val isBreak: Boolean,
        val ballInHand: Boolean,
        val groupA: BallGroup?,
        val groupB: BallGroup?,
        val foulPlayer: Int,
        val foulActive: Boolean,
        /** 该玩家球组的球号（未定组为空数组）。 */
        val numbersA: IntArray,
        val numbersB: IntArray,
        /** 与 numbersA / numbersB 一一对应：是否已经进袋。 */
        val pottedA: BooleanArray,
        val pottedB: BooleanArray,
        val endReason: String,
    )

    /** 记分板数据变化回调（在渲染线程触发，Activity 自己转到主线程）。 */
    var onHudChanged: (() -> Unit)? = null

    /** 记分板脏标记：在渲染循环末尾统一回调，避免在锁里调 Activity。 */
    @Volatile private var hudDirty = false

    fun hudState(): PoolHudState = synchronized(stateLock) {
        val numbersA = groupNumbers(rules.groupOf(PLAYER_A))
        val numbersB = groupNumbers(rules.groupOf(PLAYER_B))
        PoolHudState(
            current = rules.current,
            finished = rules.finished,
            winner = rules.winner,
            isBreak = rules.isBreak,
            ballInHand = rules.ballInHand,
            groupA = rules.groupOf(PLAYER_A),
            groupB = rules.groupOf(PLAYER_B),
            foulPlayer = rules.lastFoulPlayer,
            foulActive = System.currentTimeMillis() < rules.foulUntilMillis,
            numbersA = numbersA,
            numbersB = numbersB,
            pottedA = pottedFlags(numbersA),
            pottedB = pottedFlags(numbersB),
            endReason = rules.endReason,
        )
    }

    private fun groupNumbers(group: BallGroup?): IntArray = when (group) {
        BallGroup.SOLID -> (1..7).toList().toIntArray()
        BallGroup.STRIPE -> (9..15).toList().toIntArray()
        null -> IntArray(0)
    }

    private fun pottedFlags(numbers: IntArray): BooleanArray {
        if (numbers.isEmpty()) return BooleanArray(0)
        val flags = BooleanArray(numbers.size)
        for (i in numbers.indices) {
            flags[i] = objectBalls.firstOrNull { it.number == numbers[i] }?.pocketed == true
        }
        return flags
    }

    /** 需要连续重绘的状态：杆在动、球在动。 */
    private fun isAnimated(): Boolean {
        if (tableWidth <= 0f) return true
        if (shotInProgress) return true
        if (pocketFx.isNotEmpty()) return true
        if (strikeAnimActive || visualsPending) return true
        return anyBallMoving()
    }

    // ───────────────────────── 绘制线程 ─────────────────────────

    private inner class RenderThread(private val surfaceHolder: SurfaceHolder) :
        HandlerThread("PoolGameRender") {

        @Volatile
        private var running = true

        @Volatile
        private var choreographer: Choreographer? = null

        private var lastFrameNanos = 0L

        private val frameCallback = object : Choreographer.FrameCallback {
            override fun doFrame(frameTimeNanos: Long) {
                if (!running) return
                renderFrame(frameTimeNanos)
                // 绘制耗时超过一个 VSYNC 时，这里会自然丢掉错过的帧，不会补帧。
                if (running) choreographer?.postFrameCallback(this)
            }
        }

        override fun onLooperPrepared() {
            if (!running) {
                quitSafely()
                return
            }
            choreographer = Choreographer.getInstance()
            choreographer?.postFrameCallback(frameCallback)
        }

        fun shutdown() {
            running = false
            choreographer?.removeFrameCallback(frameCallback)
            choreographer = null
            quitSafely()
        }

        /**
         * 一个 VSYNC 周期：先算完物理和状态，再锁画布、只画、立刻提交。
         * 物理不持有画布锁；画布锁也不会包住 [updateLogic]。
         */
        private fun renderFrame(frameTimeNanos: Long) {
            val dt = if (lastFrameNanos == 0L) {
                0f
            } else {
                ((frameTimeNanos - lastFrameNanos) / 1_000_000_000f)
                    .coerceIn(0f, MAX_FRAME_SECONDS)
            }
            lastFrameNanos = frameTimeNanos

            // 静止且无动画：不锁画布、不绘制，但保持帧时间戳连续，
            // 这样下一次动起来时 dt 仍是一帧，不会一次性补几十毫秒。
            if (!needsRedraw && !isAnimated()) return

            val updateStartNs = System.nanoTime()
            updateLogic(dt)
            val updateNs = System.nanoTime() - updateStartNs
            needsRedraw = false

            val lockStartNs = System.nanoTime()
            val canvas: Canvas = try {
                surfaceHolder.lockCanvas()
            } catch (_: IllegalArgumentException) {
                running = false
                quitSafely()
                return
            } ?: return
            val lockNs = System.nanoTime() - lockStartNs

            var drawNs = 0L
            var drawSucceeded = false
            try {
                val drawStartNs = System.nanoTime()
                drawFrame(canvas)
                drawNs = System.nanoTime() - drawStartNs
                drawSucceeded = true
            } finally {
                val unlockStartNs = System.nanoTime()
                try {
                    surfaceHolder.unlockCanvasAndPost(canvas)
                } catch (_: IllegalArgumentException) {
                    running = false
                    quitSafely()
                }
                val unlockNs = System.nanoTime() - unlockStartNs
                if (drawSucceeded) {
                    recordFramePerf(updateNs, lockNs, drawNs, unlockNs, tableCacheHitForPerf)
                }
            }
        }
    }

    companion object {
        /** 帧耗时打点日志 tag。 */
        private const val PERF_TAG = "PoolPerf"

        /** 每多少帧输出一次 update/lock/draw/unlock 的 avg/max/p95。 */
        private const val PERF_SAMPLE_FRAMES = 120

        /** 木框色。 */
        private val RAIL_COLOR = Color.rgb(92, 52, 28)

        /** 球投影：模糊半径与下偏移（dp），以及投影颜色。 */
        private const val SHADOW_BLUR_DP = 4f
        private const val SHADOW_OFFSET_Y_DP = 2f
        private val SHADOW_COLOR = 0x80000000.toInt()

        /** 台面呢料色。 */
        private val FELT_COLOR = Color.rgb(34, 112, 72)

        private val POCKET_COLOR = Color.rgb(8, 12, 10)

        private val HEAD_STRING_COLOR = Color.argb(90, 255, 255, 255)

        /** 拖拽指示线颜色。 */
        private val AIM_COLOR = Color.rgb(255, 200, 120)

        /** 瞄准线（虚线）。 */
        private val AIM_LINE_COLOR = Color.argb(200, 255, 255, 255)

        /** 幽灵球轮廓。 */
        private val GHOST_COLOR = Color.argb(150, 255, 255, 255)

        /** 目标球预测轨迹。 */
        private val PREDICT_COLOR = Color.argb(210, 255, 214, 120)

        /** 球杆前段（浅木色）。 */
        private val CUE_SHAFT_COLOR = Color.rgb(232, 205, 155)

        /** 球杆后段（深木色）。 */
        private val CUE_BUTT_COLOR = Color.rgb(96, 58, 34)

        /** 进局未出图时的页面底色：台呢绿，避免旋转瞬间纯黑屏。 */
        private val PAGE_BG_COLOR = Color.rgb(0x1A, 0x6B, 0x45)


        private val HUD_TEXT_COLOR = Color.argb(235, 255, 240, 220)

        /** 满力度时球杆额外后拉的距离（dp）。 */
        private const val CUE_PULL_MAX = 26f

        /** 球杆贴图的视觉宽度（dp）：整个图片按这个宽度等比缩放。 */
        private const val CUE_BITMAP_WIDTH_DP = 7.5f

        /** 默认力度。 */
        private const val DEFAULT_POWER = 0.5f

        /** 中八摆球：五排三角，顶球 1 号、8 号在第三排正中、底角 13(花色) 与 7(全色)。 */
        private val RACK_ROWS = arrayOf(
            intArrayOf(1),
            intArrayOf(9, 2),
            intArrayOf(3, 8, 10),
            intArrayOf(11, 4, 12, 5),
            intArrayOf(13, 6, 14, 15, 7),
        )

        /** 花色球（9~15）。 */
        private fun isStriped(number: Int): Boolean = number in 9..15

        /** 球号 → 球色：Activity 的托盘圆点也用它，保证和台面同色。 */
        fun numberedBallColor(number: Int): Int = when (number) {
            1, 9 -> Color.rgb(242, 196, 48)
            2, 10 -> Color.rgb(40, 110, 220)
            3, 11 -> Color.rgb(214, 58, 58)
            4, 12 -> Color.rgb(122, 80, 190)
            5, 13 -> Color.rgb(235, 140, 40)
            6, 14 -> Color.rgb(40, 150, 90)
            7, 15 -> Color.rgb(140, 60, 60)
            8 -> Color.rgb(24, 24, 24)
            else -> Color.rgb(60, 60, 60)
        }

        private const val STOP_TIMEOUT_MS = 800L

        /** 起拖阈值与轻点时长：小于阈值的抖动不改方向；短按松手算「点哪瞄哪」。 */
        private const val TOUCH_SLOP_DP = 6f
        private const val TAP_MAX_MS = 260L

        /** 推杆动画：轻杆约 0.14s，满力约 0.23s（先收后推）。 */
        private const val STRIKE_ANIM_BASE_NS = 140_000_000L
        private const val STRIKE_ANIM_EXTRA_NS = 90_000_000f

        /** 对端帧领先本地超过这么多子步（0.6s）就直接跳到帧，避免回放越拖越久。 */
        private const val MAX_FRAME_LAG_STEPS = 360L

        /** 本地超前对端帧时最多快进补算的子步数（0.4s）。 */
        private const val MAX_FAST_FORWARD_STEPS = 240L

        /** 对端瞄准平滑速率（1/s）。 */
        private const val REMOTE_AIM_RATE = 16f

        /** 落袋动画时长。 */
        private const val POCKET_FX_NS = 220_000_000L

        /** 联机校正残差的衰减速率（1/s）：约 0.25s 追平。 */
        private const val OFFSET_DECAY_PER_S = 12f

        /** 单帧最大 dt，切后台回来不瞬移。 */
        private const val MAX_FRAME_SECONDS = 0.05f

        /** 瞄准微调滑块的角度上限（度），滑块范围是 ±45°。 */
        private const val AIM_OFFSET_LIMIT = 45f

        // ───────── 出杆加塞（文档 §3.2，与 physics.js strike 同系数） ─────────

        /** 加塞圆盘有效半径：圆盘可视半径的 78%，与 Web 端一致。 */
        private const val SPIN_PAD_LIMIT = 0.78f

        /** 侧旋产生的出杆偏移：满力满塞 0.015rad ≈ 0.86°（squirt）。 */
        private const val SQUIRT_RAD_PER_SPIN = 0.015f

        /** 高低杆传递系数：topMag = 5·v·spinB·0.85/(2R)。 */
        private const val TOP_SPIN_TRANSFER = 0.85f

        /** 左右塞传递系数：wz = spinA·5·v·0.6/(2R)。 */
        private const val SIDE_SPIN_TRANSFER = 0.6f

        /**
         * 物理固定子步长：1/600 秒，和渲染帧率解耦。
         *
         * 满力 7600mm/s 的单步位移约 12.7mm，小于球半径 26.25mm，靠这条硬约束防穿隧；
         * 每帧跑几个子步由累加器决定，不设上限（帧间隔已被 [MAX_FRAME_SECONDS] 夹到 50ms）。
         */
        private const val PHYSICS_SUBSTEP_SECONDS = 1f / 600f

        /** 球球冲量迭代轮数：多球扎堆时靠多轮把约束解开。 */
        private const val COLLISION_ITERATIONS = 6

        /**
         * 接触判据容差（px）：位置分离会把重叠球推到刚好相切（d == 半径和），
         * 只认穿透的话这一下永远检测不到，于是"只分开、不给冲量"。
         */
        private const val CONTACT_SKIN = 0.85f

        /** 球与球碰撞的恢复系数（0.9，留一点能量损失）。 */
        private const val BALL_RESTITUTION = 0.9f

        // ───────── 库边（文档 §4.3，速度松弛而非冲量解算） ─────────

        /** 库边法向恢复系数：碰撞后法向速度反向并乘它。 */
        private const val CUSHION_RESTITUTION = 0.78f

        /** 库边切向摩擦强度：`f = -0.16·(vt - R·wz)`。 */
        private const val CUSHION_FRICTION = 0.16f

        /** 库边切向的额外能量损耗（调手感用，不是物理常数）。 */
        private const val CUSHION_TANGENT_DAMPING = 0.985f

        /** 库边对滚动轴的阻尼：球贴库会被“抓”一下。 */
        private const val CUSHION_SPIN_DAMPING = 0.92f

        // ───────── 摩擦（mm 制，进循环前乘 pxPerMm 换成 px） ─────────

        /** 滑动摩擦系数：球在台呢上打滑时。 */
        private const val SLIDE_MU = 0.21f

        /** 滚动阻力系数：纯滚动时。 */
        private const val ROLL_MU = 0.05f

        /** 重力加速度（mm/s²），与球桌尺寸同一套 mm 制。 */
        private const val GRAVITY_MM = 9800f

        /** 滑动/滚动的分界：接触点滑移 10mm/s 以下按纯滚动处理。 */
        private const val SLIP_THRESHOLD_MM = 10f

        /**
         * 滚动轴力矩系数：实心球转动惯量 I = (2/5)mR²，
         * 力矩 τ = R·f 除以 I 得角加速度 (5/2R)·f，所以 Δω = (5/2R)·Δv。
         */
        private const val ROLL_TORQUE_FACTOR = 2.5f

        /** 静止判定·线速度：6mm/s（文档 §2.5）。 */
        private const val STOP_SPEED_MM = 6f

        /** 静止判定·滚动轴：|ω_roll|·R < 18mm/s（文档 §2.5）。 */
        private const val STOP_SPIN_MM = 18f

        /** 侧旋衰减：12 rad/s²，线性衰减（文档 §2.4），不吃库也会慢慢停。 */
        private const val SPIN_DECAY_RAD = 12f

        /** 侧旋冻结：|wz| < 2 rad/s 直接归零，否则会拖出一条永远转不完的尾巴。 */
        private const val SPIN_FREEZE_RAD = 2f

        /** 出杆速度上限：满力 7600mm/s（文档 §3.1），与摩擦同一把 mm→px 比例尺。 */
        private const val MAX_SPEED_MM = 7600f

        /** 母球开球点：台面高的 3/4 处（屏幕下半部分）。 */
        private const val HEAD_SPOT_RATIO = 0.75f

        /** 三角堆顶点：台面高的 30% 处（屏幕上半部分），整堆往下铺。 */
        private const val RACK_APEX_RATIO = 0.30f

        /** 球桌贴图按半分辨率生成，再放大贴到屏幕上：省内存、省生成时间。 */
        private const val TEXTURE_SCALE = 0.5f

        // ───────── 球桌整图的边界识别（四周白边裁切） ─────────

        /** 判白的亮度下限：三通道都超过它才算白。 */
        private const val TABLE_WHITE_LEVEL = 236

        /** 判白的透明度下限：低于它直接当白（原图边缘有半透明像素）。 */
        private const val TABLE_WHITE_ALPHA = 16

        /** 逐行 / 逐列采样步长的基准：按边长的 1/32 跳着测，够快也够准。 */
        private const val TABLE_BORDER_SAMPLES = 32

        /** 手动指定球桌矩形时允许的比例误差（竖桌、横桌都接受）。 */
        private const val TABLE_ASPECT_TOLERANCE = 0.02f
    }
}
