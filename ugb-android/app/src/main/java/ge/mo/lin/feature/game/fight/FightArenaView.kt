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
    private var aimAngle = 28.0
    private var aimPower = 0.45
    private var smoothAngle = 28.0
    private var smoothPower = 0.45
    private var dragPointer = -1
    private var fingerSx = 0f
    private var fingerSy = 0f
    private var previewDots = emptyList<Pair<Float, Float>>()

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
            flightDurationMs = max(220f, flightMs.toFloat())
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
        running = true
        lastNs = 0L
        choreographer.postFrameCallback(this)
    }

    override fun onDetachedFromWindow() {
        running = false
        choreographer.removeFrameCallback(this)
        super.onDetachedFromWindow()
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
            drawRubberBand(canvas, meX)
            drawPowerMeter(canvas, meX)
            drawPreviewDots(canvas)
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
            val scale = max(w / bmp.width, h / bmp.height)
            val dw = bmp.width * scale
            val dh = bmp.height * scale
            val left = (w - dw) / 2f
            val top = (h - dh) / 2f
            bgDst.set(left, top, left + dw, top + dh)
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

    private fun drawStick(canvas: Canvas, footX: Float, pose: Pose, mine: Boolean) {
        val scale = (width / WORLD_W) * 1.12f
        val baseX = sx(footX)
        val baseY = sy(FOOT_Y)
        val faceRight = mine
        val dir = if (faceRight) 1f else -1f

        // Everyday / athletics carry people recognize:
        // IDLE — javelin rests on the throwing shoulder, tip toward opponent ~12° up,
        //        hand grips mid-shaft beside the ear (not sky-vertical, not lance-thrust).
        // AIM  — withdrawal: hand pulls further back, shaft still tip-forward.
        // THROW — arm comes through over the shoulder.
        var lean = 0.05f * dir
        var spearDeg = 18f
        var carry = true // shoulder-rest / withdrawal (hand near ear)
        when (pose) {
            Pose.IDLE -> {
                spearDeg = 18f
                lean = 0.05f * dir
                carry = true
            }
            Pose.AIM -> {
                spearDeg = smoothAngle.toFloat().coerceIn(12f, 40f)
                lean = -0.12f * dir
                carry = true
            }
            Pose.THROW -> {
                spearDeg = 18f
                lean = 0.24f * dir
                carry = false
            }
            Pose.HIT -> {
                spearDeg = 8f
                lean = 0.28f * dir
                carry = false
            }
        }
        val spearRad = if (faceRight) {
            -spearDeg * Math.PI.toFloat() / 180f
        } else {
            Math.PI.toFloat() + spearDeg * Math.PI.toFloat() / 180f
        }

        val hipX = baseX + lean * 12f * dens
        val hipY = baseY - 30f * scale
        val shX = baseX + lean * 20f * dens
        val shY = baseY - 62f * scale
        val headR = 12.5f * dens
        val headY = baseY - 86f * scale

        paint.shader = RadialGradient(
            baseX, baseY, 20f * dens,
            intArrayOf(0x55000000.toInt(), Color.TRANSPARENT),
            null, Shader.TileMode.CLAMP,
        )
        canvas.drawOval(baseX - 18f * dens, baseY - 3f * dens, baseX + 18f * dens, baseY + 10f * dens, paint)
        paint.shader = null

        stroke.color = Color.BLACK
        stroke.strokeWidth = 5.8f * dens
        val rearFootX = baseX - 16f * dens * dir * (if (pose == Pose.AIM) 1.35f else 1.15f)
        val frontFootX = baseX + 15f * dens * dir
        val frontKneeX = baseX + 9f * dens * dir
        val frontKneeY = baseY - 15f * dens
        canvas.drawLine(hipX, hipY, rearFootX, baseY, stroke)
        canvas.drawLine(hipX, hipY, frontKneeX, frontKneeY, stroke)
        canvas.drawLine(frontKneeX, frontKneeY, frontFootX, baseY, stroke)
        stroke.strokeWidth = 6.2f * dens
        canvas.drawLine(hipX, hipY, shX, shY, stroke)

        paint.color = Color.BLACK
        canvas.drawCircle(shX, headY, headR, paint)

        val handX: Float
        val handY: Float
        val elbowX: Float
        val elbowY: Float
        if (carry) {
            // Temple/ear carry: shaft beside the head (not balanced on the crown).
            val pull = if (pose == Pose.AIM) 1.4f else 1f
            elbowX = shX - 6f * dens * dir * pull
            elbowY = shY + 14f * dens
            handX = shX - 14f * dens * dir * pull
            handY = headY - headR * 0.1f
        } else {
            elbowX = shX + 12f * dens * dir
            elbowY = shY - 2f * dens
            handX = shX + 34f * dens * dir
            handY = shY - 16f * dens
        }
        stroke.strokeWidth = 5.4f * dens
        canvas.drawLine(shX, shY, elbowX, elbowY, stroke)
        canvas.drawLine(elbowX, elbowY, handX, handY, stroke)
        // Lead arm toward opponent
        canvas.drawLine(shX, shY, shX + 26f * dens * dir, shY - 4f * dens, stroke)

        // Mid-shaft grip: tip past face toward peer, butt a bit behind the head
        val tipLen = 48f * dens
        val buttLen = 34f * dens
        val tipX = handX + cos(spearRad) * tipLen
        val tipY = handY + sin(spearRad) * tipLen
        val buttX = handX - cos(spearRad) * buttLen
        val buttY = handY - sin(spearRad) * buttLen
        stroke.strokeWidth = 3.2f * dens
        stroke.color = 0xFF212121.toInt()
        canvas.drawLine(buttX, buttY, tipX, tipY, stroke)
        paint.color = 0xFFFFF8E1.toInt()
        canvas.drawCircle(tipX, tipY, 2.8f * dens, paint)
    }

    private fun drawRubberBand(canvas: Canvas, footX: Float) {
        val ox = sx(if (iAmHost) footX + 10f else footX - 10f)
        val oy = sy(FOOT_Y + 70f)
        stroke.color = 0x66FFFFFF.toInt()
        stroke.strokeWidth = 2f * dens
        stroke.pathEffect = null
        canvas.drawLine(ox, oy, fingerSx, fingerSy, stroke)
        paint.color = 0xAAFFFFFF.toInt()
        canvas.drawCircle(fingerSx, fingerSy, 6f * dens, paint)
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

    private fun drawFlight(canvas: Canvas) {
        if (flightPath.isEmpty()) return
        val idx = ((flightPath.size - 1) * flightProgress.coerceIn(0f, 1f)).toInt()
            .coerceIn(0, flightPath.lastIndex)
        for (i in 0 until idx step 2) {
            val q = flightPath[i]
            val fade = i / max(1f, idx.toFloat())
            paint.color = Color.argb((50 + fade * 140).toInt(), 255, 240, 200)
            canvas.drawCircle(sx(q.first), sy(q.second), (2.2f + fade * 2.2f) * dens, paint)
        }
        val p = flightPath[idx]
        val x = sx(p.first)
        val y = sy(p.second)
        val ang = if (idx > 0) {
            val prev = flightPath[idx - 1]
            atan2(y - sy(prev.second), x - sx(prev.first))
        } else 0f
        stroke.color = 0xFF212121.toInt()
        stroke.strokeWidth = 4.2f * dens
        val len = 32f * dens
        canvas.drawLine(x - cos(ang) * len, y - sin(ang) * len, x + cos(ang) * len, y + sin(ang) * len, stroke)
        paint.color = 0xFFFFF59D.toInt()
        canvas.drawCircle(x, y, 5.8f * dens, paint)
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

    override fun onTouchEvent(event: MotionEvent): Boolean {
        if (!canAim || ended) return false
        when (event.actionMasked) {
            MotionEvent.ACTION_DOWN -> {
                dragPointer = event.getPointerId(0)
                aiming = true
                updateAimFromTouch(event.x, event.y, snap = true)
                return true
            }
            MotionEvent.ACTION_MOVE -> {
                if (dragPointer < 0) return false
                val idx = event.findPointerIndex(dragPointer)
                if (idx < 0) return false
                updateAimFromTouch(event.getX(idx), event.getY(idx), snap = false)
                return true
            }
            MotionEvent.ACTION_UP, MotionEvent.ACTION_CANCEL -> {
                if (!aiming) return false
                aiming = false
                dragPointer = -1
                val a = smoothAngle
                val p = smoothPower
                previewDots = emptyList()
                mePose = Pose.THROW
                invalidate()
                if (event.actionMasked == MotionEvent.ACTION_UP && p >= 0.20) {
                    throwListener?.onThrow(a, p)
                } else {
                    mePose = Pose.IDLE
                }
                return true
            }
        }
        return false
    }

    private fun updateAimFromTouch(screenX: Float, screenY: Float, snap: Boolean) {
        fingerSx = screenX
        fingerSy = screenY
        val originX = if (iAmHost) LEFT_FOOT + 10f else RIGHT_FOOT - 10f
        val originY = FOOT_Y + 70f
        val wx = screenToWorldX(screenX)
        val wy = screenToWorldY(screenY)
        // Slingshot: pull opposite of throw direction
        val dx = originX - wx
        val dy = originY - wy
        val len = hypot(dx.toDouble(), dy.toDouble()).toFloat()
        // Pull distance → power (0.2..1): farther back = farther flight + higher damage.
        val pull = ((len - 20f) / 180f).coerceIn(0f, 1f)
        val eased = pull.toDouble().let { t -> t * t * (3 - 2 * t) }
        val rawPower = (0.20 + (0.50 * pull + 0.50 * eased) * 0.80).coerceIn(0.20, 1.0)
        var rawAng = if (iAmHost) {
            Math.toDegrees(atan2(dy.toDouble(), dx.toDouble()))
        } else {
            Math.toDegrees(atan2(dy.toDouble(), -dx.toDouble()))
        }
        // Compress pull direction toward ~35° athletics sweet spot (steep pulls still work,
        // but won't become near-vertical short-range lobbies).
        rawAng = rawAng.coerceIn(10.0, 70.0)
        val launchAng = (36.0 + (rawAng - 36.0) * 0.40).coerceIn(20.0, 48.0)
        if (snap) {
            smoothAngle = launchAng
            smoothPower = rawPower
        } else {
            smoothAngle += (launchAng - smoothAngle) * 0.30
            smoothPower += (rawPower - smoothPower) * 0.34
        }
        aimAngle = smoothAngle
        aimPower = smoothPower
        previewDots = simulatePreview(aimAngle, aimPower, iAmHost)
        mePose = Pose.AIM
        invalidate()
    }

    private fun simulatePreview(angleDeg: Double, power: Double, throwerIsHost: Boolean): List<Pair<Float, Float>> {
        // Must match ugb-server/internal/fight engine projectile constants.
        val rad = Math.toRadians(if (throwerIsHost) angleDeg else 180.0 - angleDeg)
        val v = V_MIN + power * (V_MAX - V_MIN)
        var x = if (throwerIsHost) LEFT_FOOT + 10f else RIGHT_FOOT - 10f
        var y = FOOT_Y + 70f
        var vx = (v * cos(rad)).toFloat()
        var vy = (v * sin(rad)).toFloat()
        val dots = ArrayList<Pair<Float, Float>>(12)
        var step = 0
        while (step < 240 && dots.size < 12) {
            vy -= (GRAVITY * DT).toFloat()
            x += vx * DT.toFloat()
            y += vy * DT.toFloat()
            if (step % 8 == 7) dots.add(x to y)
            if (y < 0f || x < -40f || x > WORLD_W + 40f) break
            step++
        }
        return dots
    }

    private fun sx(worldX: Float): Float {
        val x = if (mirrorWorld) WORLD_W - worldX else worldX
        return (x / WORLD_W) * width
    }

    private fun sy(worldY: Float): Float {
        val ground = height * 0.78f
        val scale = width / WORLD_W
        return ground - worldY * scale * 0.72f
    }

    private fun screenToWorldX(screenX: Float): Float {
        val x = screenX / width * WORLD_W
        return if (mirrorWorld) WORLD_W - x else x
    }

    private fun screenToWorldY(screenY: Float): Float {
        val ground = height * 0.78f
        val scale = width / WORLD_W * 0.72f
        return (ground - screenY) / scale
    }

    companion object {
        private const val WORLD_W = 1000f
        private const val LEFT_FOOT = 180f
        private const val RIGHT_FOOT = 820f
        private const val FOOT_Y = 210f
        private const val FIGHTER_H = 88f
        private const val GRAVITY = 1600.0
        private const val V_MIN = 560.0
        private const val V_MAX = 1000.0
        private const val DT = 1.0 / 120.0
    }
}
