package ge.mo.lin.feature.game.pool

import android.graphics.Bitmap
import android.graphics.Canvas
import android.graphics.Color
import android.graphics.Paint
import android.graphics.Typeface
import kotlin.math.ceil
import kotlin.math.cos
import kotlin.math.max
import kotlin.math.min
import kotlin.math.pow
import kotlin.math.sin
import kotlin.math.sqrt

/**
 * 逐像素渲染的 3D 台球：球体朝向随角速度积分，号码盘与花色带跟着滚动，
 * 光照（漫反射 + 双层高光 + 边缘压暗 + 台呢反光）按屏幕空间固定光源计算。
 *
 * - 光照项只和「像素在球面上的法线」有关，按半径预计算一次（[prepare]）；
 * - 每颗球只在朝向变化时重算一遍反照率（16 颗 × 约 2k 像素，毫秒级以内）；
 * - 只在渲染线程调用，内部不加锁。
 *
 * 坐标：x 右、y 下、z 指向观察者（俯视）。无滑滚动时 ω = (−vy/R, vx/R, wz)，与物理层一致。
 */
internal class PoolBallRenderer {

    private var radius = 0f
    private var size = 0
    private var pixelCount = 0

    // 每像素预计算：世界法线、光照系数、高光、覆盖率（抗锯齿）
    private var nX = FloatArray(0)
    private var nY = FloatArray(0)
    private var nZ = FloatArray(0)
    private var diffuse = FloatArray(0)
    private var specular = FloatArray(0)
    private var bounce = FloatArray(0)
    private var coverage = FloatArray(0)
    private var buffer = IntArray(0)

    /** 每颗球（0=母球，1..15）的朝向矩阵（行主序，body→world）与缓存位图。 */
    private val orientation = Array(16) { initialOrientation(it) }
    private val bitmaps = arrayOfNulls<Bitmap>(16)
    private val dirty = BooleanArray(16) { true }

    /** 号码字形 alpha 掩码：[GLYPH]×[GLYPH]。 */
    private val glyphs = arrayOfNulls<ByteArray>(16)

    @Volatile var failed = false
        private set

    /** 半径变化时重建预计算表与位图。 */
    fun prepare(r: Float) {
        if (r <= 0f || (r == radius && size > 0)) return
        radius = r
        size = ceil(r * 2f).toInt() + 2
        pixelCount = size * size
        nX = FloatArray(pixelCount)
        nY = FloatArray(pixelCount)
        nZ = FloatArray(pixelCount)
        diffuse = FloatArray(pixelCount)
        specular = FloatArray(pixelCount)
        bounce = FloatArray(pixelCount)
        coverage = FloatArray(pixelCount)
        buffer = IntArray(pixelCount)
        val c = size / 2f
        val hx = LIGHT_X
        val hy = LIGHT_Y
        val hz = LIGHT_Z + 1f
        val hn = sqrt(hx * hx + hy * hy + hz * hz)
        for (j in 0 until size) {
            for (i in 0 until size) {
                val k = j * size + i
                val dx = (i + 0.5f - c) / r
                val dy = (j + 0.5f - c) / r
                val d = sqrt(dx * dx + dy * dy)
                // 1px 宽的边缘抗锯齿
                val cov = ((1f - d) * r + 0.5f).coerceIn(0f, 1f)
                coverage[k] = cov
                if (cov <= 0f) continue
                val dd = min(d, 0.999f)
                val sx = if (d > 1e-5f) dx / d * dd else 0f
                val sy = if (d > 1e-5f) dy / d * dd else 0f
                val sz = sqrt(max(0f, 1f - sx * sx - sy * sy))
                nX[k] = sx
                nY[k] = sy
                nZ[k] = sz
                val lam = max(0f, sx * LIGHT_X + sy * LIGHT_Y + sz * LIGHT_Z)
                // 环境 + 漫反射，边缘（掠射）再压暗一点，体积感更强
                val rim = (1f - sz).pow(2.2f)
                diffuse[k] = (0.32f + 0.78f * lam) * (1f - 0.35f * rim)
                val nh = max(0f, (sx * hx + sy * hy + sz * hz) / hn)
                // 清漆树脂球：一个锐利的点高光 + 一层宽而淡的光晕
                specular[k] = 0.95f * nh.pow(110f) + 0.16f * nh.pow(14f)
                // 下半球边缘吃到台呢的绿色反光
                bounce[k] = (max(0f, sy) * rim).coerceIn(0f, 1f) * 0.55f
            }
        }
        for (n in 0 until 16) {
            bitmaps[n]?.recycle()
            bitmaps[n] = null
            dirty[n] = true
        }
    }

    /** 开局 / 摆球：朝向复位（号码朝上）。 */
    fun resetOrientation(number: Int) {
        if (number !in 0..15) return
        initialOrientation(number).copyInto(orientation[number])
        dirty[number] = true
    }

    /**
     * 按角速度积分朝向：R ← Rot(ω·dt)·R（Rodrigues）。
     * 只在角度变化足够大时标脏，静止球不重绘。
     */
    fun integrate(number: Int, wx: Float, wy: Float, wz: Float, dt: Float) {
        if (number !in 0..15) return
        val w = sqrt(wx * wx + wy * wy + wz * wz)
        val angle = w * dt
        if (angle < 1e-4f) return
        val ax = wx / w
        val ay = wy / w
        val az = wz / w
        val c = cos(angle)
        val s = sin(angle)
        val t = 1f - c
        val r00 = t * ax * ax + c
        val r01 = t * ax * ay - s * az
        val r02 = t * ax * az + s * ay
        val r10 = t * ax * ay + s * az
        val r11 = t * ay * ay + c
        val r12 = t * ay * az - s * ax
        val r20 = t * ax * az - s * ay
        val r21 = t * ay * az + s * ax
        val r22 = t * az * az + c
        val m = orientation[number]
        for (col in 0 until 3) {
            val a = m[col]
            val b = m[3 + col]
            val d = m[6 + col]
            m[col] = r00 * a + r01 * b + r02 * d
            m[3 + col] = r10 * a + r11 * b + r12 * d
            m[6 + col] = r20 * a + r21 * b + r22 * d
        }
        orthonormalize(m)
        dirty[number] = true
    }

    /** 取球位图（含光照，不含投影）；失败返回 null，由调用方回退矢量画法。 */
    fun bitmapFor(number: Int, color: Int): Bitmap? {
        if (failed || number !in 0..15 || size <= 0) return null
        var bmp = bitmaps[number]
        if (bmp == null) {
            bmp = try {
                Bitmap.createBitmap(size, size, Bitmap.Config.ARGB_8888)
            } catch (_: OutOfMemoryError) {
                failed = true
                return null
            }
            bitmaps[number] = bmp
            dirty[number] = true
        }
        if (dirty[number]) {
            renderInto(bmp!!, number, color)
            dirty[number] = false
        }
        return bmp
    }

    fun bitmapSize(): Int = size

    fun release() {
        for (n in 0 until 16) {
            bitmaps[n]?.recycle()
            bitmaps[n] = null
        }
        size = 0
        radius = 0f
    }

    private fun renderInto(bmp: Bitmap, number: Int, color: Int) {
        val m = orientation[number]
        // R^T 的三行 = R 的三列：b = R^T · n
        val m00 = m[0]; val m10 = m[3]; val m20 = m[6]
        val m01 = m[1]; val m11 = m[4]; val m21 = m[7]
        val m02 = m[2]; val m12 = m[5]; val m22 = m[8]
        val baseR = Color.red(color) / 255f
        val baseG = Color.green(color) / 255f
        val baseB = Color.blue(color) / 255f
        val striped = number in 9..15
        val cue = number == 0
        val glyph = if (cue) null else glyphFor(number)
        val out = buffer
        for (k in 0 until pixelCount) {
            val cov = coverage[k]
            if (cov <= 0f) {
                out[k] = 0
                continue
            }
            val nx = nX[k]
            val ny = nY[k]
            val nz = nZ[k]
            // 球面点在球体自身坐标系里的位置
            val bx = m00 * nx + m10 * ny + m20 * nz
            val by = m01 * nx + m11 * ny + m21 * nz
            val bz = m02 * nx + m12 * ny + m22 * nz

            var ar: Float
            var ag: Float
            var ab: Float
            if (cue) {
                ar = 0.97f; ag = 0.96f; ab = 0.92f
            } else if (striped && (bz > STRIPE_CAP_COS || bz < -STRIPE_CAP_COS)) {
                // 花色球两端白帽
                ar = 0.96f; ag = 0.95f; ab = 0.91f
            } else {
                ar = baseR; ag = baseG; ab = baseB
            }
            if (glyph != null) {
                // 号码盘在 ±x 轴上（花色球正好落在色带中间）
                val front = bx > DISC_COS
                val back = bx < -DISC_COS
                if (front || back) {
                    ar = 0.97f; ag = 0.96f; ab = 0.92f
                    val u = (if (front) by else -by) / DISC_SIN
                    val v = bz / DISC_SIN
                    val gx = ((u * 0.5f + 0.5f) * GLYPH).toInt()
                    val gy = ((v * 0.5f + 0.5f) * GLYPH).toInt()
                    if (gx in 0 until GLYPH && gy in 0 until GLYPH) {
                        val a = (glyph[gy * GLYPH + gx].toInt() and 0xFF) / 255f
                        if (a > 0f) {
                            val ink = 0.08f
                            ar += (ink - ar) * a
                            ag += (ink - ag) * a
                            ab += (ink - ab) * a
                        }
                    }
                }
            }
            val lit = diffuse[k]
            val spec = specular[k]
            val bnc = bounce[k]
            var r = ar * lit
            var g = ag * lit
            var b = ab * lit
            r += (FELT_R * lit - r) * bnc * 0.35f
            g += (FELT_G * lit - g) * bnc * 0.35f
            b += (FELT_B * lit - b) * bnc * 0.35f
            r += spec
            g += spec
            b += spec
            val ir = (min(1f, r) * 255f).toInt()
            val ig = (min(1f, g) * 255f).toInt()
            val ib = (min(1f, b) * 255f).toInt()
            val ia = (cov * 255f).toInt()
            out[k] = (ia shl 24) or (ir shl 16) or (ig shl 8) or ib
        }
        bmp.setPixels(out, 0, size, 0, 0, size, size)
    }

    private fun glyphFor(number: Int): ByteArray? {
        if (number !in 1..15) return null
        glyphs[number]?.let { return it }
        val bmp = try {
            Bitmap.createBitmap(GLYPH, GLYPH, Bitmap.Config.ALPHA_8)
        } catch (_: OutOfMemoryError) {
            return null
        }
        val canvas = Canvas(bmp)
        val paint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
            color = Color.BLACK
            typeface = Typeface.create(Typeface.SANS_SERIF, Typeface.BOLD)
            textAlign = Paint.Align.CENTER
            textSize = GLYPH * (if (number >= 10) 0.62f else 0.78f)
        }
        val baseline = GLYPH / 2f - (paint.ascent() + paint.descent()) / 2f
        canvas.drawText(number.toString(), GLYPH / 2f, baseline, paint)
        val bytes = ByteArray(GLYPH * GLYPH)
        bmp.copyPixelsToBuffer(java.nio.ByteBuffer.wrap(bytes))
        bmp.recycle()
        glyphs[number] = bytes
        return bytes
    }

    private fun orthonormalize(m: FloatArray) {
        // Gram-Schmidt on columns to keep numeric drift out of long rolls
        var x0 = m[0]; var x1 = m[3]; var x2 = m[6]
        var l = sqrt(x0 * x0 + x1 * x1 + x2 * x2)
        if (l < 1e-6f) return
        x0 /= l; x1 /= l; x2 /= l
        var y0 = m[1]; var y1 = m[4]; var y2 = m[7]
        val d = x0 * y0 + x1 * y1 + x2 * y2
        y0 -= d * x0; y1 -= d * x1; y2 -= d * x2
        l = sqrt(y0 * y0 + y1 * y1 + y2 * y2)
        if (l < 1e-6f) return
        y0 /= l; y1 /= l; y2 /= l
        m[0] = x0; m[3] = x1; m[6] = x2
        m[1] = y0; m[4] = y1; m[7] = y2
        m[2] = x1 * y2 - x2 * y1
        m[5] = x2 * y0 - x0 * y2
        m[8] = x0 * y1 - x1 * y0
    }

    companion object {
        private const val GLYPH = 48

        // 光源：左上方偏前（归一化）
        private const val LIGHT_X = -0.36f
        private const val LIGHT_Y = -0.52f
        private const val LIGHT_Z = 0.775f

        /** 号码盘角半径 ≈ 27°。 */
        private const val DISC_COS = 0.891f
        private const val DISC_SIN = 0.454f

        /** 花色球白帽角半径 ≈ 53°（色带约占球面中间 74°）。 */
        private const val STRIPE_CAP_COS = 0.60f

        private const val FELT_R = 0.12f
        private const val FELT_G = 0.46f
        private const val FELT_B = 0.28f

        /**
         * 初始朝向：号码盘（body +x）朝向观察者，花色带水平。
         * 列 = body 轴在世界里的方向：x→(0,0,1)，y→(1,0,0)，z→(0,1,0)。
         * 每颗球再绕视线随机转一点，摆好的球堆不会整齐得像贴图。
         */
        private fun initialOrientation(number: Int): FloatArray {
            val a = ((number * 47) % 360) * (Math.PI.toFloat() / 180f) * 0.35f - 0.6f
            val c = cos(a)
            val s = sin(a)
            // Rz(a) · [ [0,1,0],[0,0,1],[1,0,0] ]
            return floatArrayOf(
                0f, c, -s,
                0f, s, c,
                1f, 0f, 0f,
            )
        }
    }
}
