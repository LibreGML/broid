package ge.mo.lin.feature.gift

import android.graphics.Bitmap
import android.util.LruCache

/**
 * 礼物图标解码。
 *
 * 原先每次 bind 都在主线程 `decodeStream` 全尺寸 PNG，滑动礼物面板时同几张 512² 反复解码、
 * 反复占几十 MB 堆。这里把「按目标尺寸算采样率」抽成纯逻辑，并按 (路径, 采样率) 缓存位图。
 */
object GiftAssetDecode {
    private const val CACHE_BYTES = 4 * 1024 * 1024

    private val cache = object : LruCache<String, Bitmap>(CACHE_BYTES) {
        override fun sizeOf(key: String, value: Bitmap): Int = value.byteCount
    }

    /**
     * @return 2 的幂形式的 inSampleSize，保证解码后不小于目标像素，避免糊掉图标。
     */
    fun sampleSize(sourceWidth: Int, sourceHeight: Int, targetWidth: Int, targetHeight: Int): Int {
        if (sourceWidth <= 0 || sourceHeight <= 0) return 1
        val targetW = targetWidth.coerceAtLeast(1)
        val targetH = targetHeight.coerceAtLeast(1)
        var sample = 1
        while (sourceWidth / (sample * 2) >= targetW && sourceHeight / (sample * 2) >= targetH) {
            sample *= 2
        }
        return sample
    }

    fun cacheKey(path: String, sample: Int): String = "$path#$sample"

    fun cached(path: String, sample: Int): Bitmap? = cache.get(cacheKey(path, sample))

    fun store(path: String, sample: Int, bitmap: Bitmap) {
        cache.put(cacheKey(path, sample), bitmap)
    }

    fun clear() = cache.evictAll()
}
