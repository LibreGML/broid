package ge.mo.lin.common.data

import ge.mo.lin.common.network.ApiService
import ge.mo.lin.common.network.GiftSendRequest
import ge.mo.lin.common.network.GiftSendResult
import ge.mo.lin.common.network.GiftItem
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.network.WalletBalance
import ge.mo.lin.common.security.AssetRequestIds

/**
 * Diamond gift economy access: catalog, wallet balance and idempotent sends.
 * Each send carries a random requestId that doubles as the server-side
 * ledger idempotency key, so retries can never double-charge.
 */
class GiftRepository(private val api: ApiService = NetworkModule.api) {

    suspend fun giftList(): List<GiftItem> = api.giftList().data

    suspend fun wallet(): WalletBalance = api.walletMe().data

    suspend fun sendGift(
        roomId: String,
        giftId: String,
        count: Int = 1,
        receiverMemberId: String? = null,
        receiverUserId: String? = null,
        requestId: String? = null,
    ): GiftSendResult {
        suspend fun send(id: String): GiftSendResult = api.giftSend(GiftSendRequest(
            roomId = roomId, giftId = giftId, count = count,
            receiverMemberId = receiverMemberId,
            receiverUserId = receiverUserId,
            requestId = id,
        )).data
        if (requestId != null) return send(requestId)
        val parameters = org.json.JSONArray(listOf(roomId, giftId, count, receiverMemberId, receiverUserId)).toString()
        return AssetRequestIds.execute("GIFT", parameters) { send(it) }
    }
}
