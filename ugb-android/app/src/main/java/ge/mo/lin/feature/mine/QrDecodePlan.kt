package ge.mo.lin.feature.mine

/**
 * 二维码解码的降采样。
 *
 * 原先上限 4096：4000×4000 的位图要配一个同尺寸 IntArray（64MB），
 * 低端机直接 OOM。二维码模块本来就粗，2048 足够识别。
 */
object QrDecodePlan {
    const val MAX_SIDE = 2048

    fun sampleSize(width: Int, height: Int, maxSide: Int = MAX_SIDE): Int {
        if (width <= 0 || height <= 0 || maxSide <= 0) return 1
        var sample = 1
        while (width / sample > maxSide || height / sample > maxSide) sample *= 2
        return sample
    }
}
