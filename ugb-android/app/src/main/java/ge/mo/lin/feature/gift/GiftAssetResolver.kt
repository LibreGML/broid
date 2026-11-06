package ge.mo.lin.feature.gift

import android.widget.ImageView
import ge.mo.lin.common.network.GiftItem

/**
 * Maps gift code / animationUrl / iconUrl to local `assets/svgassets` paths.
 * Remote CDN is never used for these 12 gifts.
 */
object GiftAssetResolver {

    /** How the SVGA is fitted into the fullscreen overlay. */
    enum class Fit {
        /** Keep aspect, letterbox (default for dense single-object gifts). */
        Contain,
        /** Keep aspect, crop edges to cover the whole screen (scene / sparse canvas). */
        Cover,
    }

    data class Assets(
        val svgaAssetPath: String,
        val iconAssetPath: String,
        val displayName: String,
        val fit: Fit = Fit.Contain,
        /** Extra zoom after Cover/Contain; >1 helps sparse canvases feel full-bleed. */
        val contentZoom: Float = 1f,
    ) {
        fun scaleType(): ImageView.ScaleType = when (fit) {
            Fit.Contain -> ImageView.ScaleType.FIT_CENTER
            Fit.Cover -> ImageView.ScaleType.CENTER_CROP
        }
    }

    private data class Entry(
        val code: String,
        val name: String,
        val svga: String,
        val icon: String,
        val fit: Fit = Fit.Contain,
        val contentZoom: Float = 1f,
    )

    private val catalog = listOf(
        Entry("clover", "四叶草", "svgassets/四叶草.svga", "svgassets/四叶草.png"),
        Entry("purple_rose", "紫色玫瑰", "svgassets/紫色玫瑰.svga", "svgassets/紫色玫瑰.png"),
        Entry("heart_balloon", "爱心气球", "svgassets/爱心气球.svga", "svgassets/爱心气球.png"),
        Entry("heart_bear", "爱心熊熊", "svgassets/爱心熊熊.svga", "svgassets/爱心熊熊.png"),
        Entry("elf", "小精灵", "svgassets/小精灵.svga", "svgassets/小精灵.png"),
        Entry("drift_bottle", "爱的漂流瓶", "svgassets/爱的漂流瓶.svga", "svgassets/爱的漂流瓶.png"),
        // 透明底物件：曲奇饼(520) / 钻石(1314) / 旋转木马(5200)
        Entry("cookie", "曲奇饼", "svgassets/曲奇饼.svga", "svgassets/曲奇饼.png"),
        Entry("happy_carriage", "幸福马车", "svgassets/幸福马车.svga", "svgassets/幸福马车.png"),
        Entry("diamond", "钻石", "svgassets/钻石.svga", "svgassets/钻石.png"),
        Entry("red_supercar", "红色跑车", "svgassets/红色跑车.svga", "svgassets/红色跑车.png"),
        Entry("carousel", "旋转木马", "svgassets/giftxuanzhuanmuma.svga", "svgassets/旋转木马.png"),
        Entry("lv_bag", "LV包", "svgassets/LV包.svga", "svgassets/LV包.png"),
    )

    /** 已下架礼：旧 TIM/公屏事件静默跳过，不再回落未知资源。 */
    private val retiredCodes = setOf(
        "cupid", "pegasus", "dream_castle",
        "magpie_bridge", "meteor_shower", "crystal_shoe",
    )
    private val retiredNames = setOf(
        "丘比特", "天马", "梦幻城堡",
        "鹊桥相会", "流星雨", "水晶鞋",
    )

    private val byCode = catalog.associateBy { it.code }
    private val byName = catalog.associateBy { it.name }
    private val allowedSvga = catalog.map { it.svga }.toSet()
    private val allowedIcon = catalog.map { it.icon }.toSet()

    fun resolve(
        giftCode: String? = null,
        animationUrl: String? = null,
        iconUrl: String? = null,
        giftName: String? = null,
    ): Assets? {
        val code = giftCode?.trim().orEmpty()
        val name = giftName?.trim().orEmpty()
        if (code in retiredCodes || name in retiredNames) return null
        normalizeAssetPath(animationUrl)?.let { path ->
            // 仅允许当前 12 礼 catalog，杜绝已删 SVGA 路径回放
            val entry = byCode.values.firstOrNull { it.svga == path } ?: return null
            if (path !in allowedSvga) return null
            return entry.toAssets()
        }
        byCode[code]?.let { return it.toAssets() }
        byName[name]?.let { return it.toAssets() }
        normalizeAssetPath(iconUrl)?.let { icon ->
            if (icon !in allowedIcon) return null
            val entry = byCode.values.firstOrNull { it.icon == icon }
            if (entry != null) return entry.toAssets()
        }
        return null
    }

    private fun Entry.toAssets(): Assets =
        Assets(svga, icon, name, fit, contentZoom)

    fun resolve(gift: GiftItem): Assets? =
        resolve(gift.giftCode, gift.animationUrl, gift.iconUrl, gift.name)

    /** Asset path relative to assets/ for BitmapFactory / Coil file://asset. */
    fun iconAssetPath(gift: GiftItem): String? = resolve(gift)?.iconAssetPath

    fun iconAssetPath(codeOrName: String): String? =
        resolve(giftCode = codeOrName, giftName = codeOrName)?.iconAssetPath

    private fun normalizeAssetPath(raw: String?): String? {
        val value = raw?.trim().orEmpty()
        if (value.isEmpty()) return null
        var path = value
            .removePrefix("file:///android_asset/")
            .removePrefix("asset:///")
            .removePrefix("assets/")
            .trimStart('/')
        if (path.startsWith("http://", ignoreCase = true) ||
            path.startsWith("https://", ignoreCase = true)
        ) {
            return null
        }
        if (!path.startsWith("svgassets/")) {
            if (path.endsWith(".svga", ignoreCase = true) || path.endsWith(".png", ignoreCase = true)) {
                path = "svgassets/$path"
            } else {
                return null
            }
        }
        return path
    }
}
