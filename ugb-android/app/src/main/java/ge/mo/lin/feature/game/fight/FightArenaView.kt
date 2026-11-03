package ge.mo.lin.feature.game.fight

import android.content.Context
import android.graphics.Bitmap
import android.graphics.BitmapFactory
import android.graphics.Canvas
import android.graphics.Color
import android.graphics.LinearGradient
import android.graphics.Paint
import android.graphics.Path
import android.graphics.RadialGradient
import android.graphics.RectF
import android.graphics.Shader
import android.graphics.Typeface
import android.util.AttributeSet
import android.view.Choreographer
import android.view.MotionEvent
import android.view.View
import ge.mo.lin.R
import kotlin.math.atan2
import kotlin.math.cos
import kotlin.math.hypot
import kotlin.math.max
import kotlin.math.sin

/**
 * 对照参考图：国风雾山石柱背景 + 黑火柴人 + 彩虹力度条 + 白点预瞄 + 顶栏血条心形。
 * 本方始终画在左侧（客场镜像）；世界物理与服务端一致。
 */
class FightArenaView @JvmOverloads constructor(
    context: Context,
    attrs: AttributeSet? = null,
) : View(context, attrs), Choreographer.FrameCallback {

    fun interface ThrowListener {
        fun onThrow(angleDeg: Double, power: Double)
    }

    var throwListener: ThrowListener? = null

    private val dens = resources.displayMetrics.density
    private val choreographer = Choreographer.getInstance()
    private var running = false
    private var lastNs = 0L
    private var time = 0f

    private var myHp = 100
    private var peerHp = 100
    private var round = 1
    private var statusLine = ""
    private var myName = "我"
    private var peerName = "对手"
    private var canAim = false
    private var ended = false
    private var iAmHost = true
    private var mirrorWorld = false
    private var aimRemainSec = -1
    private var matchRemainSec = -1
    private var phase = "AIMING"

    private var aiming = false
    /** 拉够最小距离才算上弦；轻点或拉得太短松手不出手。 */
    private var armed = false
    private var aimAngle = 30.0
    private var aimPower = 0.15
    private var dragPointer = -1
    private var downSx = 0f
    private var downSy = 0f
    private var previewDots = emptyList<Pair<Float, Float>>()

    // 等比投影：世界坐标锚定到背景图两根石柱（左右同一比例，抛物线不被压扁）。
    private var pxPerUnit = 1f
    private var worldLeftSx = 0f
    private var footSy = 0f

    private var flightPath = emptyList<Pair<Float, Float>>()
    private var flightProgress = 0f
    private var flightDurationMs = 900f
    private var flightActive = false
    private var lastThrowKey = ""
    private var hitFlash = 0f
    private var floatDmg = 0
    private var floatDmgT = 0f
    private var floatDmgOnPeer = true
    private var mePose = Pose.IDLE
    private var peerPose = Pose.IDLE

    private var bg: Bitmap? = null
    private val bgDst = RectF()

    private val paint = Paint(Paint.ANTI_ALIAS_FLAG)
    private val stroke = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        style = Paint.Style.STROKE
        strokeCap = Paint.Cap.ROUND
        strokeJoin = Paint.Join.ROUND
    }
    private val text = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        typeface = Typeface.create("sans-serif-medium", Typeface.NORMAL)
        textAlign = Paint.Align.CENTER
    }
    private val tmpPath = Path()
    private val tmpRect = RectF()

    fun bindMatch(
        myHp: Int,
        peerHp: Int,
        round: Int,
        status: String,
        myName: String,
        peerName: String,
        canAim: Boolean,
        ended: Boolean,
        iAmHost: Boolean,
        phase: String,
        aimRemainSec: Int,
        matchRemainSec: Int = -1,
        lastThrowKey: String,
        pathWorld: List<Pair<Float, Float>>,
        flightMs: Long,
        damage: Int,
        throwerIsMe: Boolean,
        hitZone: String,
    ) {
        this.myHp = myHp.coerceIn(0, 100)
        this.peerHp = peerHp.coerceIn(0, 100)
        this.round = round
        this.statusLine = status
        this.myName = myName
        this.peerName = peerName
        this.canAim = canAim && !ended
        this.ended = ended
        this.iAmHost = iAmHost
        this.mirrorWorld = !iAmHost
        this.phase = phase
        this.aimRemainSec = aimRemainSec
        this.matchRemainSec = matchRemainSec
        if (lastThrowKey.isNotBlank() && lastThrowKey != this.lastThrowKey && pathWorld.isNotEmpty()) {
            this.lastThrowKey = lastThrowKey
            flightPath = pathWorld
            // 服务端 flightMs 即真实模拟时长，按原速回放。
            flightDurationMs = max(120f, flightMs.toFloat())
            flightProgress = 0f
            flightActive = true
            mePose = if (throwerIsMe) Pose.THROW else Pose.IDLE
            peerPose = if (!throwerIsMe) Pose.THROW else Pose.IDLE
            if (damage > 0) {
                floatDmg = damage
                floatDmgT = 1.2f
                floatDmgOnPeer = throwerIsMe
                hitFlash = 0.45f
                if (throwerIsMe) peerPose = Pose.HIT else mePose = Pose.HIT
            }
        }
        if (phase == "AIMING" && !flightActive && !aiming) {
            // Idle ready stance for both; only pull-back enters AIM.
            mePose = Pose.IDLE
            peerPose = Pose.IDLE
        }
        invalidate()
    }

    override fun onAttachedToWindow() {
        super.onAttachedToWindow()
        if (bg == null) {
            bg = BitmapFactory.decodeResource(resources, R.drawable.javelin_arena_bg)
        }
        layoutWorld(width, height)
        running = true
        lastNs = 0L
        choreographer.postFrameCallback(this)
    }

    override fun onDetachedFromWindow() {
        running = false
        choreographer.removeFrameCallback(this)
        super.onDetachedFromWindow()
    }

    override fun onSizeChanged(w: Int, h: Int, oldw: Int, oldh: Int) {
        super.onSizeChanged(w, h, oldw, oldh)
        layoutWorld(w, h)
    }

    /** 背景 cover 铺满；世界 x=LEFT_FOOT/RIGHT_FOOT 落在两根石柱上，y=FOOT_Y 落在柱顶。 */
    private fun layoutWorld(w: Int, h: Int) {
        if (w <= 0 || h <= 0) return
        val bw = (bg?.width ?: BG_W).toFloat()
        val bh = (bg?.height ?: BG_H).toFloat()
        val scale = max(w / bw, h / bh)
        val dw = bw * scale
        val dh = bh * scale
        val left = (w - dw) / 2f
        val top = (h - dh) / 2f
        bgDst.set(left, top, left + dw, top + dh)
        pxPerUnit = dw * (RIGHT_PILLAR_FX - LEFT_PILLAR_FX) / (RIGHT_FOOT - LEFT_FOOT)
        worldLeftSx = left + dw * LEFT_PILLAR_FX - LEFT_FOOT * pxPerUnit
        footSy = top + dh * PILLAR_TOP_FY
    }

    override fun doFrame(frameTimeNs: Long) {
        if (!running) return
        val dt = if (lastNs == 0L) 0.016f else ((frameTimeNs - lastNs) / 1e9f).coerceIn(0.008f, 0.05f)
        lastNs = frameTimeNs
        time += dt
        if (hitFlash > 0f) hitFlash -= dt
        if (floatDmgT > 0f) floatDmgT -= dt
        if (flightActive) {
            flightProgress += dt * 1000f / flightDurationMs
            if (flightProgress >= 1f) {
                flightProgress = 1f
                flightActive = false
            }
        }
        invalidate()
        choreographer.postFrameCallback(this)
    }

    override fun onDraw(canvas: Canvas) {
        val w = width.toFloat()
        val h = height.toFloat()
        if (w <= 0f || h <= 0f) return

        drawBackground(canvas, w, h)

        val meX = if (iAmHost) LEFT_FOOT else RIGHT_FOOT
        val peerX = if (iAmHost) RIGHT_FOOT else LEFT_FOOT
        drawStick(canvas, meX, mePose, mine = true)
        drawStick(canvas, peerX, peerPose, mine = false)

        if (aiming && canAim) {
            drawRubberBand(canvas, pullSx, pullSy)
            drawPowerMeter(canvas, meX)
            if (armed) drawPreviewDots(canvas)
        }
        if (flightActive || (flightPath.isNotEmpty() && phase == "FLYING")) {
            drawFlight(canvas)
        }

        drawHud(canvas, w, h)

        if (hitFlash > 0f) {
            canvas.drawColor(Color.argb((hitFlash.coerceIn(0f, 1f) * 80).toInt(), 255, 250, 230))
        }
        if (floatDmgT > 0f && floatDmg > 0) {
            val tx = sx(if (floatDmgOnPeer) peerX else meX)
            val ty = sy(FOOT_Y + FIGHTER_H + 28f) - (1f - floatDmgT.coerceIn(0f, 1f)) * 60f * dens
            text.textSize = 26f * dens
            text.color = 0xFFFF3D57.toInt()
            text.isFakeBoldText = true
            canvas.drawText("-$floatDmg", tx, ty, text)
            text.isFakeBoldText = false
        }
    }

    private fun drawBackground(canvas: Canvas, w: Float, h: Float) {
        val bmp = bg
        if (bmp != null && !bmp.isRecycled) {
            canvas.drawBitmap(bmp, null, bgDst, paint)
        } else {
            paint.shader = LinearGradient(
                0f, 0f, 0f, h,
                intArrayOf(0xFF9BB5A0.toInt(), 0xFFD8CBB0.toInt(), 0xFFE8A060.toInt()),
                floatArrayOf(0f, 0.55f, 1f),
                Shader.TileMode.CLAMP,
            )
            canvas.drawRect(0f, 0f, w, h, paint)
            paint.shader = null
        }
    }

    private enum class Pose { IDLE, AIM, THROW, HIT }

    /**
     * 火柴人全部按世界坐标绘制，与服务端判定框重合：
     * 腿 202–246、躯干 224–284、头 268–308（见 ugb-server/internal/fight/engine.go fighterBoxes）。
     * 出手点 = 世界 (footX±10, FOOT_Y+70)，即持枪手的位置。
     */
    private fun drawStick(canvas: Canvas, footX: Float, pose: Pose, mine: Boolean) {
        val u = pxPerUnit
        val baseX = sx(footX)
        // 本方永远画在左侧朝右，对手在右侧朝左。
        val dir = if (mine) 1f else -1f
        fun px(dx: Float) = baseX + dx * u * dir
        fun py(wy: Float) = sy(wy)

        val lean = when (pose) {
            Pose.IDLE -> 1f
            Pose.AIM -> -4f
            Pose.THROW -> 6f
            Pose.HIT -> -7f
        }
        val hipX = lean * 0.4f
        val shX = lean
        val hipY = FOOT_Y + 34f
        val shY = FOOT_Y + 64f
        val headY = FOOT_Y + 80f
        val headR = 14f

        paint.shader = RadialGradient(
            baseX, py(FOOT_Y), 22f * u,
            intArrayOf(0x55000000.toInt(), Color.TRANSPARENT),
            null, Shader.TileMode.CLAMP,
        )
        canvas.drawOval(baseX - 20f * u, py(FOOT_Y) - 3f * u, baseX + 20f * u, py(FOOT_Y) + 6f * u, paint)
        paint.shader = null

        stroke.color = Color.BLACK
        stroke.strokeWidth = 4.2f * u
        val rearFoot = if (pose == Pose.AIM) -16f else -12f
        canvas.drawLine(px(hipX), py(hipY), px(rearFoot), py(FOOT_Y), stroke)
        canvas.drawLine(px(hipX), py(hipY), px(9f), py(FOOT_Y + 16f), stroke)
        canvas.drawLine(px(9f), py(FOOT_Y + 16f), px(13f), py(FOOT_Y), stroke)
        stroke.strokeWidth = 4.6f * u
        canvas.drawLine(px(hipX), py(hipY), px(shX), py(shY), stroke)

        paint.color = Color.BLACK
        canvas.drawCircle(px(shX + 1f), py(headY), headR * u, paint)

        // 持枪手：IDLE 扛在肩侧，AIM 随拉弓后撤，THROW 手臂前送（枪已出手不再画）。
        val carry = pose == Pose.IDLE || pose == Pose.AIM
        val (elbowDx, elbowY, handDx, handY) = when (pose) {
            Pose.IDLE -> Quad(-8f, shY - 8f, -10f, FOOT_Y + 70f)
            Pose.AIM -> Quad(-14f, shY - 6f, -10f - 14f * aimPower.toFloat(), FOOT_Y + 70f)
            Pose.THROW -> Quad(10f, shY + 4f, 22f, shY + 14f)
            Pose.HIT -> Quad(-6f, shY - 12f, -14f, shY - 4f)
        }
        stroke.strokeWidth = 3.8f * u
        canvas.drawLine(px(shX), py(shY), px(elbowDx), py(elbowY), stroke)
        canvas.drawLine(px(elbowDx), py(elbowY), px(handDx), py(handY), stroke)
        // 前导手指向对手
        canvas.drawLine(px(shX), py(shY), px(shX + 18f), py(shY + 2f), stroke)

        if (carry) {
            // 瞄准时枪身角度 = 实际出手角，所见即所投。
            val deg = if (pose == Pose.AIM && mine) aimAngle.toFloat() else 16f
            val rad = Math.toRadians(deg.toDouble())
            val c = cos(rad).toFloat()
            val s = sin(rad).toFloat()
            val tipLen = 46f
            val buttLen = 34f
            val hx = px(handDx)
            val hy = py(handY)
            val tipX = hx + c * tipLen * u * dir
            val tipY = hy - s * tipLen * u
            val buttX = hx - c * buttLen * u * dir
            val buttY = hy + s * buttLen * u
            stroke.strokeWidth = 2.4f * u
            stroke.color = 0xFF212121.toInt()
            canvas.drawLine(buttX, buttY, tipX, tipY, stroke)
            paint.color = 0xFFFFF8E1.toInt()
            canvas.drawCircle(tipX, tipY, 2.2f * u, paint)
        }
    }

    private data class Quad(val a: Float, val b: Float, val c: Float, val d: Float)

    /** 皮筋：从持枪手连到「手 + 拖拽向量」，方向与力度同手指一致。 */
    private fun drawRubberBand(canvas: Canvas, pullSx: Float, pullSy: Float) {
        val ox = sx(launchX(iAmHost))
        val oy = sy(LAUNCH_Y)
        stroke.color = 0x88FFFFFF.toInt()
        stroke.strokeWidth = 2f * dens
        stroke.pathEffect = null
        canvas.drawLine(ox, oy, ox - pullSx, oy - pullSy, stroke)
        paint.color = if (armed) 0xDDFFFFFF.toInt() else 0x66FFFFFF
        canvas.drawCircle(ox - pullSx, oy - pullSy, 6f * dens, paint)
    }

    private fun drawPowerMeter(canvas: Canvas, footX: Float) {
        val x = sx(footX)
        val top = sy(FOOT_Y + FIGHTER_H + 40f)
        val bottom = sy(FOOT_Y + 6f)
        val left = x - 62f * dens
        val right = left + 18f * dens
        tmpRect.set(left, top, right, bottom)

        paint.color = 0x77000000.toInt()
        canvas.drawRoundRect(tmpRect, 9f * dens, 9f * dens, paint)

        paint.shader = LinearGradient(
            left, bottom, left, top,
            intArrayOf(0xFF00E5FF.toInt(), 0xFF76FF03.toInt(), 0xFFFFEA00.toInt(), 0xFFFF1744.toInt()),
            floatArrayOf(0f, 0.35f, 0.7f, 1f),
            Shader.TileMode.CLAMP,
        )
        val fillH = (bottom - top) * aimPower.toFloat()
        canvas.drawRoundRect(
            left + 2.5f * dens, bottom - fillH, right - 2.5f * dens, bottom - 2.5f * dens,
            7f * dens, 7f * dens, paint,
        )
        paint.shader = null
        stroke.style = Paint.Style.STROKE
        stroke.strokeWidth = 1.6f * dens
        stroke.color = 0xEEFFFFFF.toInt()
        canvas.drawRoundRect(tmpRect, 9f * dens, 9f * dens, stroke)
        stroke.style = Paint.Style.STROKE
    }

    private fun drawPreviewDots(canvas: Canvas) {
        previewDots.forEachIndexed { i, p ->
            val t = i / max(1f, (previewDots.size - 1).toFloat())
            val px = sx(p.first)
            val py = sy(p.second)
            val r = (5.6f - t * 2f) * dens
            paint.shader = RadialGradient(
                px, py, r * 2.4f,
                intArrayOf(Color.argb(90, 255, 255, 255), Color.TRANSPARENT),
                null, Shader.TileMode.CLAMP,
            )
            canvas.drawCircle(px, py, r * 2.4f, paint)
            paint.shader = null
            paint.color = Color.argb((235 - t * 80).toInt(), 255, 255, 255)
            canvas.drawCircle(px, py, r, paint)
        }
    }

    /** 按时间在服务端路径点之间线性插值（点按等时间间隔采样），枪身沿速度方向。 */
    private fun drawFlight(canvas: Canvas) {
        if (flightPath.isEmpty()) return
        val f = (flightPath.size - 1) * flightProgress.coerceIn(0f, 1f)
        val i0 = f.toInt().coerceIn(0, flightPath.lastIndex)
        val i1 = (i0 + 1).coerceAtMost(flightPath.lastIndex)
        val t = f - i0
        for (i in 0 until i0 step 2) {
            val q = flightPath[i]
            val fade = i / max(1f, i0.toFloat())
            paint.color = Color.argb((50 + fade * 140).toInt(), 255, 240, 200)
            canvas.drawCircle(sx(q.first), sy(q.second), (2.2f + fade * 2.2f) * dens, paint)
        }
        val p0 = flightPath[i0]
        val p1 = flightPath[i1]
        val x = sx(p0.first + (p1.first - p0.first) * t)
        val y = sy(p0.second + (p1.second - p0.second) * t)
        val (ax, ay) = if (i1 > i0) p0 to p1 else (flightPath.getOrNull(i0 - 1) ?: p0) to p0
        val ang = if (ax != ay) atan2(sy(ay.second) - sy(ax.second), sx(ay.first) - sx(ax.first)) else 0f
        stroke.color = 0xFF212121.toInt()
        stroke.strokeWidth = 2.6f * pxPerUnit
        val len = 40f * pxPerUnit
        // 手持点在枪身中部偏后：尖端在前 0.55，尾端在后 0.45。
        canvas.drawLine(x - cos(ang) * len * 0.45f, y - sin(ang) * len * 0.45f, x + cos(ang) * len * 0.55f, y + sin(ang) * len * 0.55f, stroke)
        paint.color = 0xFFFFF59D.toInt()
        canvas.drawCircle(x + cos(ang) * len * 0.55f, y + sin(ang) * len * 0.55f, 2.6f * pxPerUnit, paint)
    }

    private fun drawHud(canvas: Canvas, w: Float, h: Float) {
        val topPad = 10f * dens
        val barH = 16f * dens
        val side = 48f * dens
        val mid = w * 0.5f

        // Soft top vignette for readability
        paint.shader = LinearGradient(
            0f, 0f, 0f, 88f * dens,
            intArrayOf(0x77000000.toInt(), Color.TRANSPARENT),
            null, Shader.TileMode.CLAMP,
        )
        canvas.drawRect(0f, 0f, w, 88f * dens, paint)
        paint.shader = null

        drawPlayerPlate(canvas, side, mid - 52f * dens, topPad, barH, myHp, myName, left = true)
        drawPlayerPlate(canvas, mid + 52f * dens, w - side, topPad, barH, peerHp, peerName, left = false)

        // Center timer pill (match clock style)
        val chip = RectF(mid - 38f * dens, topPad + 2f * dens, mid + 38f * dens, topPad + 34f * dens)
        paint.color = 0xEEFFFFFF.toInt()
        canvas.drawRoundRect(chip, 14f * dens, 14f * dens, paint)
        text.color = 0xFF2C2118.toInt()
        text.textSize = 14f * dens
        text.isFakeBoldText = true
        val clock = when {
            ended -> "结束"
            matchRemainSec >= 0 -> formatClock(matchRemainSec)
            aimRemainSec >= 0 -> "${aimRemainSec}s"
            else -> "R$round"
        }
        canvas.drawText(clock, mid, topPad + 24f * dens, text)
        text.isFakeBoldText = false

        // Ammo deco under timer
        text.textSize = 11f * dens
        text.color = 0xEEFFF8E1.toInt()
        val ammo = if (ended) "结束" else if (canAim) "自由投" else "…"
        canvas.drawText(ammo, mid, topPad + 48f * dens, text)

        // Bottom status glass
        tmpRect.set(mid - 168f * dens, h - 42f * dens, mid + 168f * dens, h - 12f * dens)
        paint.color = 0x99000000.toInt()
        canvas.drawRoundRect(tmpRect, 16f * dens, 16f * dens, paint)
        text.color = Color.WHITE
        text.textSize = 13f * dens
        canvas.drawText(statusLine, mid, h - 20f * dens, text)

        if (!ended && canAim && !statusLine.contains("后拉")) {
            text.textSize = 11f * dens
            text.color = 0xFFFFE082.toInt()
            canvas.drawText("后拉调力 · 松手投掷", mid, h - 50f * dens, text)
        }
    }

    private fun drawPlayerPlate(
        canvas: Canvas,
        x0: Float,
        x1: Float,
        y: Float,
        barH: Float,
        hp: Int,
        name: String,
        left: Boolean,
    ) {
        val barW = (x1 - x0).coerceAtLeast(100f * dens)
        val bx = if (left) x0 else x1 - barW

        // Name ribbon
        text.textSize = 11f * dens
        text.color = Color.WHITE
        text.textAlign = if (left) Paint.Align.LEFT else Paint.Align.RIGHT
        paint.color = if (left) 0xCCE53935.toInt() else 0xCC1E88E5.toInt()
        val nameW = text.measureText(name.ifBlank { "玩家" }).coerceAtMost(barW * 0.7f) + 18f * dens
        val nx0 = if (left) bx else bx + barW - nameW
        tmpPath.reset()
        if (left) {
            tmpPath.moveTo(nx0, y - 2f * dens)
            tmpPath.lineTo(nx0 + nameW, y - 2f * dens)
            tmpPath.lineTo(nx0 + nameW - 8f * dens, y + 16f * dens)
            tmpPath.lineTo(nx0, y + 16f * dens)
        } else {
            tmpPath.moveTo(nx0 + 8f * dens, y - 2f * dens)
            tmpPath.lineTo(nx0 + nameW, y - 2f * dens)
            tmpPath.lineTo(nx0 + nameW, y + 16f * dens)
            tmpPath.lineTo(nx0, y + 16f * dens)
        }
        tmpPath.close()
        canvas.drawPath(tmpPath, paint)
        canvas.drawText(name.ifBlank { "玩家" }, if (left) nx0 + 8f * dens else nx0 + nameW - 8f * dens, y + 11f * dens, text)

        // HP bar
        val by = y + 20f * dens
        paint.color = 0x66000000.toInt()
        canvas.drawRoundRect(bx, by, bx + barW, by + barH, 8f * dens, 8f * dens, paint)
        val frac = (hp / 100f).coerceIn(0f, 1f)
        paint.shader = LinearGradient(
            bx, by, bx + barW, by,
            intArrayOf(0xFFE53935.toInt(), 0xFFFF7043.toInt()),
            null, Shader.TileMode.CLAMP,
        )
        if (left) {
            canvas.drawRoundRect(bx, by, bx + barW * frac, by + barH, 8f * dens, 8f * dens, paint)
        } else {
            canvas.drawRoundRect(bx + barW * (1f - frac), by, bx + barW, by + barH, 8f * dens, 8f * dens, paint)
        }
        paint.shader = null

        text.textAlign = Paint.Align.CENTER
        text.textSize = 10f * dens
        text.color = Color.WHITE
        canvas.drawText("$hp/100", bx + barW / 2f, by + barH - 3.5f * dens, text)

        // Hearts
        val hearts = when {
            hp > 66 -> 3
            hp > 33 -> 2
            hp > 0 -> 1
            else -> 0
        }
        val hy = by + barH + 14f * dens
        for (i in 0 until 3) {
            val hx = if (left) bx + 12f * dens + i * 18f * dens else bx + barW - 12f * dens - i * 18f * dens
            drawHeart(canvas, hx, hy, 7f * dens, i < hearts)
        }
        text.textAlign = Paint.Align.CENTER
    }

    private fun drawHeart(canvas: Canvas, cx: Float, cy: Float, r: Float, filled: Boolean) {
        tmpPath.reset()
        tmpPath.moveTo(cx, cy + r * 0.75f)
        tmpPath.cubicTo(cx - r * 1.7f, cy - r * 0.15f, cx - r * 0.55f, cy - r * 1.25f, cx, cy - r * 0.28f)
        tmpPath.cubicTo(cx + r * 0.55f, cy - r * 1.25f, cx + r * 1.7f, cy - r * 0.15f, cx, cy + r * 0.75f)
        tmpPath.close()
        paint.color = if (filled) 0xFFE53935.toInt() else 0x55FFFFFF.toInt()
        canvas.drawPath(tmpPath, paint)
        if (filled) {
            paint.color = 0x66FFFFFF.toInt()
            canvas.drawCircle(cx - r * 0.28f, cy - r * 0.28f, r * 0.28f, paint)
        }
    }

    private fun formatClock(sec: Int): String {
        val s = sec.coerceAtLeast(0)
        return "%02d:%02d".format(s / 60, s % 60)
    }

    private var pullSx = 0f
    private var pullSy = 0f

    /**
     * 弹弓式瞄准：按下处为锚点，往反方向拉。
     * - 出手方向 = 拖拽向量的反方向（屏幕等比，所见即所得），夹到服务端同一窗口 18°–50°；
     * - 力度与拉伸长度线性（弹性势能 → 出手速度 v∝x），无平滑滞后，松手用的就是手指所在位置；
     * - 拉伸不足 [MIN_PULL_DP] 视为取消，轻点不会误投。
     */
    override fun onTouchEvent(event: MotionEvent): Boolean {
        if (ended || (!canAim && !aiming)) return false
        when (event.actionMasked) {
            MotionEvent.ACTION_DOWN -> {
                dragPointer = event.getPointerId(0)
                downSx = event.x
                downSy = event.y
                aiming = true
                armed = false
                pullSx = 0f
                pullSy = 0f
                previewDots = emptyList()
                parent?.requestDisallowInterceptTouchEvent(true)
                invalidate()
                return true
            }
            MotionEvent.ACTION_MOVE -> {
                val idx = event.findPointerIndex(dragPointer)
                if (!aiming || idx < 0) return aiming
                updateAim(event.getX(idx), event.getY(idx))
                return true
            }
            MotionEvent.ACTION_POINTER_UP -> {
                if (event.getPointerId(event.actionIndex) == dragPointer) finishAim(event, release = true)
                return true
            }
            MotionEvent.ACTION_UP -> {
                finishAim(event, release = true)
                return true
            }
            MotionEvent.ACTION_CANCEL -> {
                finishAim(event, release = false)
                return true
            }
        }
        return aiming
    }

    private fun finishAim(event: MotionEvent, release: Boolean) {
        if (!aiming) return
        val idx = event.findPointerIndex(dragPointer)
        if (release && idx >= 0) updateAim(event.getX(idx), event.getY(idx))
        val fire = release && armed && canAim
        aiming = false
        armed = false
        dragPointer = -1
        previewDots = emptyList()
        mePose = if (fire) Pose.THROW else Pose.IDLE
        invalidate()
        if (fire) throwListener?.onThrow(aimAngle, aimPower)
    }

    private fun updateAim(screenX: Float, screenY: Float) {
        // 拉伸向量（手 → 皮筋末端），屏幕 y 向下。
        pullSx = downSx - screenX
        pullSy = downSy - screenY
        val lenDp = hypot(pullSx.toDouble(), pullSy.toDouble()).toFloat() / dens
        armed = lenDp >= MIN_PULL_DP
        // 本方永远在左侧朝右：往左下拉 → 向右上投。
        val raw = Math.toDegrees(atan2((screenY - downSy).toDouble(), (downSx - screenX).toDouble()))
        aimAngle = raw.coerceIn(MIN_ANGLE, MAX_ANGLE)
        val t = ((lenDp - MIN_PULL_DP) / (FULL_PULL_DP - MIN_PULL_DP)).coerceIn(0f, 1f)
        aimPower = MIN_POWER + (1.0 - MIN_POWER) * t
        // 皮筋长度封顶在满弓，方向按夹紧后的出手角显示。
        val shownLen = (lenDp.coerceAtMost(FULL_PULL_DP) * dens).toDouble()
        val rad = Math.toRadians(aimAngle)
        pullSx = (cos(rad) * shownLen).toFloat()
        pullSy = (-sin(rad) * shownLen).toFloat()
        previewDots = if (armed) simulatePreview(aimAngle, aimPower, iAmHost) else emptyList()
        mePose = Pose.AIM
        invalidate()
    }

    /** 与服务端 simulateThrow 同一积分器与常量（半隐式欧拉，dt=1/120）。 */
    private fun simulatePreview(angleDeg: Double, power: Double, throwerIsHost: Boolean): List<Pair<Float, Float>> {
        val a = angleDeg.coerceIn(MIN_ANGLE, MAX_ANGLE)
        val p = power.coerceIn(MIN_POWER, 1.0)
        val rad = Math.toRadians(if (throwerIsHost) a else 180.0 - a)
        val v = V_MIN + p * (V_MAX - V_MIN)
        var x = launchX(throwerIsHost)
        var y = LAUNCH_Y
        val vx = (v * cos(rad)).toFloat()
        var vy = (v * sin(rad)).toFloat()
        val dots = ArrayList<Pair<Float, Float>>(PREVIEW_DOTS)
        var step = 0
        while (step < 240 && dots.size < PREVIEW_DOTS) {
            vy -= (GRAVITY * DT).toFloat()
            x += vx * DT.toFloat()
            y += vy * DT.toFloat()
            if (y < 0f || x < -40f || x > WORLD_W + 40f) break
            if (step % 8 == 7) dots.add(x to y)
            step++
        }
        return dots
    }

    private fun launchX(throwerIsHost: Boolean): Float =
        if (throwerIsHost) LEFT_FOOT + 10f else RIGHT_FOOT - 10f

    private fun sx(worldX: Float): Float {
        val x = if (mirrorWorld) WORLD_W - worldX else worldX
        return worldLeftSx + x * pxPerUnit
    }

    private fun sy(worldY: Float): Float = footSy - (worldY - FOOT_Y) * pxPerUnit

    companion object {
        private const val WORLD_W = 1000f
        private const val LEFT_FOOT = 180f
        private const val RIGHT_FOOT = 820f
        private const val FOOT_Y = 210f
        private const val FIGHTER_H = 88f
        private const val GRAVITY = 1600.0
        private const val V_MIN = 650.0
        private const val V_MAX = 1250.0
        private const val DT = 1.0 / 120.0
        private const val LAUNCH_Y = FOOT_Y + 70f

        // 服务端 clampThrow 窗口。
        private const val MIN_ANGLE = 18.0
        private const val MAX_ANGLE = 50.0
        private const val MIN_POWER = 0.15

        private const val MIN_PULL_DP = 24f
        private const val FULL_PULL_DP = 170f
        private const val PREVIEW_DOTS = 12

        // javelin_arena_bg.jpg（1280×720）里两根石柱的位置：柱心 x 比例与柱顶 y 比例。
        private const val BG_W = 1280
        private const val BG_H = 720
        private const val LEFT_PILLAR_FX = 0.220f
        private const val RIGHT_PILLAR_FX = 0.773f
        private const val PILLAR_TOP_FY = 0.490f
    }
}
