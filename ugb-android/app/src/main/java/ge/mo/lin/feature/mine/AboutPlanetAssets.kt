package ge.mo.lin.feature.mine

import android.graphics.Bitmap
import android.graphics.Color
import android.os.Handler
import android.os.HandlerThread
import java.util.Random
import java.util.concurrent.CountDownLatch
import java.util.concurrent.TimeUnit
import java.util.concurrent.atomic.AtomicBoolean
import kotlin.math.PI
import kotlin.math.abs
import kotlin.math.atan2
import kotlin.math.cos
import kotlin.math.exp
import kotlin.math.floor
import kotlin.math.pow
import kotlin.math.sin
import kotlin.math.sqrt

/**
 * Pre-baked About artwork: lit energy orb (sphere shading, not UV texture) + corona + rings.
 * Horizontal spin = Y-yaw (surface longitude moves, lighting stays in view space).
 * Prefetch from Application / 我的 / 设置 so About never waits on first bake.
 */
object AboutPlanetAssets {
    /** Soft-edged energy sphere — 3D lit volume, bright limb, alpha-only fade. */
    @Volatile
    var orb: Bitmap? = null
        private set

    /** Large soft corona / aura. */
    @Volatile
    var glow: Bitmap? = null
        private set

    /** Top-down ring disk for Y-squash + tilt draw. */
    @Volatile
    var rings: Bitmap? = null
        private set

    private val ready = AtomicBoolean(false)
    private val started = AtomicBoolean(false)
    private val latch = CountDownLatch(1)

    /** Live yaw buffers — lighting fixed, material spins around Y. */
    private const val ORB_FRAME_SIZE = 192
    private var yawPixels: IntArray? = null
    private var yawGrid: FloatArray? = null
    private var yawGw = 40
    private var yawGh = 40
    private var yawBufA: Bitmap? = null
    private var yawBufB: Bitmap? = null
    @Volatile
    private var yawFrontIsA = true
    @Volatile
    private var yawRequestRad = 0f
    private val yawThread: HandlerThread =
        HandlerThread("about-yaw").apply { start() }
    private val yawHandler = Handler(yawThread.looper)
    private val yawBake = Runnable { bakeRequestedYaw() }

    fun isReady(): Boolean = ready.get()

    fun canSpin(): Boolean = ready.get() && yawBufA != null && rings != null

    /** Latest Y-yaw orb (horizontal spin). Falls back to static [orb]. */
    fun currentOrb(): Bitmap? {
        val a = yawBufA
        val b = yawBufB
        return when {
            a != null && b != null -> if (yawFrontIsA) a else b
            else -> orb
        }
    }

    /**
     * Ask for a horizontal yaw frame at [angleDeg].
     * Coalesces to the latest angle on a background thread — continuous, not tick-stop.
     */
    fun requestYaw(angleDeg: Float) {
        if (!ready.get()) return
        var a = angleDeg % 360f
        if (a < 0f) a += 360f
        yawRequestRad = (a * (PI.toFloat() / 180f))
        yawHandler.removeCallbacks(yawBake)
        yawHandler.post(yawBake)
    }

    fun prefetch() {
        if (ready.get() && yawBufA != null && rings != null) return
        if (!started.compareAndSet(false, true)) return
        Thread({
            try {
                bakeAll()
            } finally {
                latch.countDown()
            }
        }, "about-energy-bake").apply {
            priority = Thread.NORM_PRIORITY
            start()
        }
    }

    fun ensureReady(timeoutMs: Long = 15_000L): Boolean {
        if (ready.get()) return true
        if (!started.get()) {
            if (started.compareAndSet(false, true)) {
                try {
                    bakeAll()
                } finally {
                    latch.countDown()
                }
            }
        }
        return latch.await(timeoutMs, TimeUnit.MILLISECONDS) && ready.get()
    }

    private fun bakeRequestedYaw() {
        val frontA = yawFrontIsA
        val target = if (frontA) yawBufB else yawBufA
        val pixels = yawPixels
        val grid = yawGrid
        if (target == null || pixels == null || grid == null) return
        if (target.isRecycled) return
        bakeOrbInto(target, yawRequestRad, pixels, grid, yawGw, yawGh)
        yawFrontIsA = !frontA
    }

    /** Rings + double-buffered orb at yaw 0; live Y-yaw continues on [yawHandler]. */
    private fun bakeAll() {
        glow = bakeGlow()
        rings = bakeRings()
        val size = ORB_FRAME_SIZE
        val pixels = IntArray(size * size)
        val rnd = Random(23)
        val gw = 40
        val gh = 40
        val grid = FloatArray(gw * gh) { rnd.nextFloat() }
        yawPixels = pixels
        yawGrid = grid
        yawGw = gw
        yawGh = gh
        val first = Bitmap.createBitmap(size, size, Bitmap.Config.ARGB_8888)
        bakeOrbInto(first, 0f, pixels, grid, gw, gh)
        orb = first
        yawBufA = first
        yawBufB = Bitmap.createBitmap(size, size, Bitmap.Config.ARGB_8888).also {
            bakeOrbInto(it, 0f, pixels, grid, gw, gh)
        }
        yawFrontIsA = true
        ready.set(true)
    }

    /**
     * Soft energy orb keyed to #5e9df3.
     * [spinY] radians: rotate material around vertical axis; lighting stays in view space
     * so the sphere keeps a fixed 3D light while the planet turns horizontally.
     */
    private fun bakeOrbInto(
        bmp: Bitmap,
        spinY: Float,
        pixels: IntArray,
        grid: FloatArray,
        gw: Int,
        gh: Int,
    ) {
        val size = bmp.width
        val cx = (size - 1) * 0.5f
        val cy = (size - 1) * 0.5f
        val radius = size * 0.40f
        val lx = 0.36f
        val ly = -0.20f
        val lz = 0.91f
        val invL = 1f / sqrt(lx * lx + ly * ly + lz * lz)
        val Lx = lx * invL
        val Ly = ly * invL
        val Lz = lz * invL
        val cosY = cos(spinY.toDouble()).toFloat()
        val sinY = sin(spinY.toDouble()).toFloat()

        fun noise(u: Float, v: Float): Float {
            val x = ((u % 1f) + 1f) % 1f * (gw - 1)
            val y = ((v % 1f) + 1f) % 1f * (gh - 1)
            val x0 = floor(x.toDouble()).toInt()
            val y0 = floor(y.toDouble()).toInt()
            val x1 = (x0 + 1) % gw
            val y1 = (y0 + 1) % gh
            val fx = x - x0
            val fy = y - y0
            val sx = fx * fx * (3f - 2f * fx)
            val sy = fy * fy * (3f - 2f * fy)
            val n00 = grid[y0 * gw + x0]
            val n10 = grid[y0 * gw + x1]
            val n01 = grid[y1 * gw + x0]
            val n11 = grid[y1 * gw + x1]
            return n00 + (n10 - n00) * sx + (n01 - n00) * sy + (n00 - n10 - n01 + n11) * sx * sy
        }

        fun fbm(u: Float, v: Float, octaves: Int): Float {
            var a = 0f
            var amp = 0.5f
            var freq = 1f
            var sum = 0f
            for (i in 0 until octaves) {
                a += noise(u * freq, v * freq) * amp
                sum += amp
                amp *= 0.5f
                freq *= 2.0f
            }
            return a / sum
        }

        fun smoothstep(e0: Float, e1: Float, x: Float): Float {
            val t = ((x - e0) / (e1 - e0)).coerceIn(0f, 1f)
            return t * t * (3f - 2f * t)
        }

        fun lerp(a: Float, b: Float, t: Float) = a + (b - a) * t

        // #5e9df3 — soft energy orb, no outer white corona
        val deepR = 72f; val deepG = 134f; val deepB = 222f
        val bodyR = 94f; val bodyG = 157f; val bodyB = 243f
        val coreR = 138f; val coreG = 182f; val coreB = 250f
        val mistR = 170f; val mistG = 205f; val mistB = 252f

        for (y in 0 until size) {
            for (x in 0 until size) {
                val dx = (x - cx) / radius
                val dy = (y - cy) / radius
                val d2 = dx * dx + dy * dy
                if (d2 >= 1.01f) {
                    pixels[y * size + x] = Color.TRANSPARENT
                    continue
                }
                val d = sqrt(d2)
                // Opaque disk + 1px AA — no soft halo fringe over rings
                val alpha = (1f - smoothstep(0.995f, 1.008f, d)).coerceIn(0f, 1f)
                if (alpha < 0.01f) {
                    pixels[y * size + x] = Color.TRANSPARENT
                    continue
                }

                val nz = if (d2 < 1f) sqrt(1f - d2) else 0f
                val invN = if (d2 < 1f) 1f else 1f / d.coerceAtLeast(1e-4f)
                val nx = dx * invN
                val ny = dy * invN

                // View-space lighting (fixed) — keeps the 3D limb/highlight stable
                val nDotL = (nx * Lx + ny * Ly + nz * Lz).coerceIn(-0.20f, 1f)
                val wrap = ((nDotL + 0.20f) / 1.20f).coerceIn(0f, 1f)
                val wrapS = wrap * wrap * (3f - 2f * wrap)
                val shade = 0.62f + 0.38f * wrapS

                val radial = (1f - d).coerceIn(0f, 1f)
                val core = smoothstep(0.15f, 0.95f, radial) * (0.55f + 0.45f * wrapS)

                // Material space: rotate sample dir around Y → horizontal planet spin
                val mx = nx * cosY + nz * sinY
                val mz = -nx * sinY + nz * cosY
                val my = ny
                val lon = atan2(mx, mz)
                val swirl = fbm(mx * 0.55f + 0.2f, mz * 0.55f + my * 0.32f + 0.3f, 3)
                val stripe = 0.5f + 0.5f * sin(lon * 5f + swirl * 1.4f)
                val mist = smoothstep(0.25f, 0.85f, swirl) * 0.18f + stripe * 0.20f

                var rC = lerp(bodyR, coreR, core * 0.55f)
                var gC = lerp(bodyG, coreG, core * 0.52f)
                var bC = lerp(bodyB, coreB, core * 0.50f)

                rC = lerp(rC, mistR, mist)
                gC = lerp(gC, mistG, mist)
                bC = lerp(bC, mistB, mist)

                val albedo = 0.86f + 0.18f * stripe
                rC *= albedo
                gC *= albedo
                bC *= albedo

                rC = lerp(deepR, rC, shade)
                gC = lerp(deepG, gC, shade)
                bC = lerp(deepB, bC, shade)

                val hx = Lx * 0.32f
                val hy = Ly * 0.32f
                val hz = Lz * 0.32f + 0.75f
                val invH = 1f / sqrt(hx * hx + hy * hy + hz * hz)
                val spec = (nx * hx * invH + ny * hy * invH + nz * hz * invH).coerceIn(0f, 1f)
                val specP = spec.pow(32f) * 20f
                rC = (rC + specP * 0.85f).coerceIn(0f, 255f)
                gC = (gC + specP * 0.92f).coerceIn(0f, 255f)
                bC = (bC + specP).coerceIn(0f, 255f)

                val a = (alpha * 255f).toInt().coerceIn(0, 255)
                pixels[y * size + x] = Color.argb(a, rC.toInt(), gC.toInt(), bC.toInt())
            }
        }
        bmp.setPixels(pixels, 0, size, 0, 0, size, size)
    }

    /** Unused outer corona — kept as empty stub so prefetch API stays stable. */
    private fun bakeGlow(): Bitmap {
        return Bitmap.createBitmap(1, 1, Bitmap.Config.ARGB_8888)
    }

    private fun bakeRings(): Bitmap {
        val size = 768
        val bmp = Bitmap.createBitmap(size, size, Bitmap.Config.ARGB_8888)
        val pixels = IntArray(size * size)
        val rnd = Random(77)
        val cx = (size - 1) * 0.5f
        val cy = (size - 1) * 0.5f
        val rMax = size * 0.48f

        data class Knot(val r: Float, val w: Float, val a: Float, val warm: Float)
        val knots = listOf(
            Knot(0.58f, 0.028f, 0.70f, 0.40f),
            Knot(0.64f, 0.034f, 1.05f, 0.25f),
            Knot(0.69f, 0.022f, 0.95f, 0.15f),
            Knot(0.735f, 0.010f, 0.12f, 0.0f),
            Knot(0.78f, 0.028f, 1.00f, 0.10f),
            Knot(0.84f, 0.018f, 0.82f, 0.08f),
            Knot(0.90f, 0.014f, 0.58f, 0.22f),
            Knot(0.95f, 0.012f, 0.38f, 0.35f),
        )

        fun density(rn: Float): Float {
            var d = 0f
            for (k in knots) {
                val t = abs(rn - k.r) / k.w
                if (t < 3f) d += k.a * exp(-(t * t).toDouble()).toFloat()
            }
            d += 0.12f * (0.5f + 0.5f * sin(rn * 280f))
            d += 0.07f * (0.5f + 0.5f * sin(rn * 520f))
            return d.coerceIn(0f, 1.35f)
        }

        fun warmMix(rn: Float): Float {
            var w = 0f
            var sum = 0f
            for (k in knots) {
                val t = abs(rn - k.r) / (k.w * 1.4f)
                if (t < 2.5f) {
                    val g = exp(-(t * t).toDouble()).toFloat()
                    w += k.warm * g
                    sum += g
                }
            }
            return if (sum > 1e-4f) w / sum else 0.2f
        }

        for (y in 0 until size) {
            for (x in 0 until size) {
                val dx = x - cx
                val dy = y - cy
                val dist = sqrt(dx * dx + dy * dy)
                val rn = dist / rMax
                if (rn < 0.54f || rn > 0.99f) {
                    pixels[y * size + x] = Color.TRANSPARENT
                    continue
                }
                val ang = atan2(dy, dx)
                // Strong azimuthal spokes so in-plane spin reads clearly
                val spoke = 0.62f + 0.38f * sin(ang * 6f + rn * 9f)
                val grit = 0.88f + 0.12f * rnd.nextFloat()
                val dens = density(rn) * spoke * grit
                if (dens < 0.035f) {
                    pixels[y * size + x] = Color.TRANSPARENT
                    continue
                }
                val warm = warmMix(rn)
                // Icy white / pearl rings — dens drives band contrast + alpha
                val band = (dens / 1.35f).coerceIn(0f, 1f)
                val lum = 0.56f + 0.36f * band
                val rC = ((220f + warm * 16f) * lum).toInt().coerceIn(0, 255)
                val gC = ((224f + warm * 10f) * lum).toInt().coerceIn(0, 255)
                val bC = ((232f + warm * 4f) * lum).toInt().coerceIn(0, 255)
                val edge = ((0.99f - rn) / 0.05f).coerceIn(0f, 1f) *
                    ((rn - 0.54f) / 0.04f).coerceIn(0f, 1f)
                val a = (band * 245f * (0.60f + 0.40f * edge)).toInt().coerceIn(0, 255)
                if (a < 2) {
                    pixels[y * size + x] = Color.TRANSPARENT
                    continue
                }
                pixels[y * size + x] = Color.argb(a, rC, gC, bC)
            }
        }
        bmp.setPixels(pixels, 0, size, 0, 0, size, size)
        return bmp
    }
}
