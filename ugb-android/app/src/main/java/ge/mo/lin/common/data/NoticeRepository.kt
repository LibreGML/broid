package ge.mo.lin.common.data

import ge.mo.lin.common.network.ApiService
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.network.NoticeList
import ge.mo.lin.common.network.UserNoticeUnreadCount

/** 公告类列表数据源（/api/ugb/notice/list + system-feed），envelope 在此解包。 */
class NoticeRepository(private val api: ApiService = NetworkModule.api) {

    suspend fun notices(page: Int = 1, limit: Int = 20, noticeType: String? = null): NoticeList =
        api.noticeList(page, limit, noticeType).data

    suspend fun systemFeed(page: Int = 1, limit: Int = 20): NoticeList =
        api.systemNoticeFeed(page, limit).data

    suspend fun unreadCount(): UserNoticeUnreadCount =
        api.userNoticeUnreadCount().data

    suspend fun readAll() {
        api.userNoticeReadAll()
    }
}
