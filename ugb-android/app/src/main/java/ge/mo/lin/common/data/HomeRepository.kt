package ge.mo.lin.common.data

import ge.mo.lin.common.network.ApiService
import ge.mo.lin.common.network.HomeBannerItem
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.network.RecentGiftItem

/** 首页运营位与礼物横幅数据源，envelope 在此解包。 */
class HomeRepository(private val api: ApiService = NetworkModule.api) {

    suspend fun banners(slot: String = "home_hot"): List<HomeBannerItem> =
        api.homeBanners(slot).data.items

    suspend fun recentGifts(limit: Int = 20): List<RecentGiftItem> =
        api.recentGifts(limit).data.items
}
