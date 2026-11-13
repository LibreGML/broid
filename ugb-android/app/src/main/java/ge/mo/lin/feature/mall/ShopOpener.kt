package ge.mo.lin.feature.mall

import android.app.Activity
import android.content.Intent
import android.net.Uri
import ge.mo.lin.R
import ge.mo.lin.common.network.MallShopDescriptor
import ge.mo.lin.common.security.WebUrlPolicy
import ge.mo.lin.common.ui.UgbTip
import ge.mo.lin.feature.web.WebViewActivity

/**
 * 纯 Descriptor 驱动的进店入口。
 *
 * 只认服务端归一化后的 [openIn] 原语，**禁止**按 shop.code / URL 字符串分支。
 * 新商家、新 connector.type 由后端映射到下列原语之一即可，无需发版 App。
 */
object ShopOpener {
    private const val OPEN_NATIVE_SHELF = "NATIVE_SHELF"
    private const val OPEN_SHELL_WEB = "SHELL_WEBVIEW"
    private const val OPEN_PLAIN_WEB = "PLAIN_WEBVIEW"
    private const val OPEN_BROWSER = "SYSTEM_BROWSER"
    private const val OPEN_NONE = "NONE"

    fun open(activity: Activity, shop: MallShopDescriptor) {
        when (resolveOpenIn(shop)) {
            OPEN_NATIVE_SHELF -> openNativeShelf(activity, shop)
            OPEN_SHELL_WEB -> openShellWeb(activity, shop)
            OPEN_PLAIN_WEB -> openPlainWeb(activity, shop)
            OPEN_BROWSER -> openBrowser(activity, shop)
            OPEN_NONE -> UgbTip.show(activity, R.string.mall_coming_soon)
            else -> {
                // 极端兜底：有 URL 走浏览器，保证未知类型不崩且可逛
                val url = shop.connector.params.entryUrl.trim()
                if (url.isNotBlank()) {
                    openBrowser(activity, shop)
                } else {
                    UgbTip.show(activity, R.string.mall_upgrade_required)
                }
            }
        }
    }

    /** 优先 params.openIn；缺省时按历史 connector.type 推导（兼容旧服务端）。 */
    fun resolveOpenIn(shop: MallShopDescriptor): String {
        val raw = shop.connector.params.openIn.trim().uppercase()
        if (raw.isNotBlank()) return raw
        return when (shop.connector.type.trim().uppercase()) {
            "NATIVE_SHELF" -> OPEN_NATIVE_SHELF
            "PLATFORM_H5", "EXTERNAL_H5" -> OPEN_SHELL_WEB
            "EXTERNAL_BROWSER" -> OPEN_BROWSER
            "NONE" -> OPEN_NONE
            else -> if (shop.connector.params.entryUrl.isNotBlank()) OPEN_BROWSER else OPEN_NONE
        }
    }

    /** 原生货架：按服务端下发的 shelfShopId 打开（UGB 商城 / 入驻商家共用）。 */
    private fun openNativeShelf(activity: Activity, shop: MallShopDescriptor) {
        val shelfId = shop.connector.params.shelfShopId.trim().ifBlank { shop.id.trim() }
        if (shelfId.isBlank()) {
            UgbTip.show(activity, R.string.mall_upgrade_required)
            return
        }
        MallShelfActivity.startShop(activity, shelfId, shop.name)
    }

    private fun openShellWeb(activity: Activity, shop: MallShopDescriptor) {
        val entry = shop.connector.params.entryUrl.trim()
        if (entry.isBlank()) {
            UgbTip.show(activity, R.string.mall_upgrade_required)
            return
        }
        ShopShellActivity.start(activity, shop, entry)
    }

    private fun openPlainWeb(activity: Activity, shop: MallShopDescriptor) {
        val entry = shop.connector.params.entryUrl.trim()
        if (entry.isBlank()) {
            UgbTip.show(activity, R.string.mall_upgrade_required)
            return
        }
        WebViewActivity.start(activity, entry, shop.name)
    }

    private fun openBrowser(activity: Activity, shop: MallShopDescriptor) {
        val entry = shop.connector.params.entryUrl.trim()
        if (entry.isBlank()) {
            UgbTip.show(activity, R.string.mall_coming_soon)
            return
        }
        if (!WebUrlPolicy.isHttps(entry)) {
            UgbTip.show(activity, R.string.mall_upgrade_required)
            return
        }
        runCatching {
            activity.startActivity(Intent(Intent.ACTION_VIEW, Uri.parse(entry)))
        }.onFailure {
            UgbTip.show(activity, R.string.mall_upgrade_required)
        }
    }
}
