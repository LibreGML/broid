package ge.mo.lin.common.data

import ge.mo.lin.common.network.ApiService
import ge.mo.lin.common.network.PartyBarrageRequest
import ge.mo.lin.common.network.PartyRoom
import ge.mo.lin.common.network.PartyRoomEvent
import ge.mo.lin.common.network.NetworkModule
import ge.mo.lin.common.network.PartyCategoryList
import ge.mo.lin.common.network.PartyHandList
import ge.mo.lin.common.network.PartyJoinRequest
import ge.mo.lin.common.network.PartyLockRequest
import ge.mo.lin.common.network.PartyMemberFlags
import ge.mo.lin.common.network.PartyMuteRequest
import ge.mo.lin.common.network.PartyRoomList
import ge.mo.lin.common.network.PartyRoomSession
import ge.mo.lin.common.network.PartySeatItem
import ge.mo.lin.common.network.PartySeatList
import ge.mo.lin.common.network.PartyApproveHandRequest
import ge.mo.lin.common.network.PartyCreateRequest
import ge.mo.lin.common.network.PartyEventList

/**
 * Single access point for party room HTTP calls. The shared ApiEnvelope is
 * unwrapped here so ViewModels and Activities only see domain objects and
 * never the transport envelope.
 */
class PartyRoomRepository(private val api: ApiService = NetworkModule.api) {

    suspend fun categories(): PartyCategoryList = api.partyCategories().data

    suspend fun rooms(category: String? = null, page: Int = 1, pageSize: Int = 20, favorited: Boolean = false): PartyRoomList =
        api.partyRooms(
            category = category,
            page = page,
            pageSize = pageSize,
            favorited = if (favorited) "1" else null,
        ).data

    suspend fun favoriteRooms(page: Int = 1, pageSize: Int = 20): PartyRoomList =
        rooms(page = page, pageSize = pageSize, favorited = true)

    suspend fun addFavorite(roomId: String) {
        api.partyAddFavorite(roomId)
    }

    suspend fun removeFavorite(roomId: String) {
        api.partyRemoveFavorite(roomId)
    }

    suspend fun isFavorite(roomId: String): Boolean =
        api.partyFavoriteStatus(roomId).data["favorited"] == true

    suspend fun searchRooms(keyword: String, page: Int = 1, pageSize: Int = 20): PartyRoomList =
        api.partyRooms(keyword = keyword, page = page, pageSize = pageSize).data

    suspend fun join(roomId: String, password: String? = null): PartyRoomSession =
        api.partyJoin(roomId, PartyJoinRequest(password)).data

    suspend fun createRoom(request: PartyCreateRequest): PartyRoom = api.partyCreateRoom(request).data

    /** 当前用户 OPEN 房；没有则 null。 */
    suspend fun myOpenRoom(): PartyRoom? = api.partyMyOpenRoom().data.room

    suspend fun roomDetail(roomId: String): PartyRoom = api.partyRoomDetail(roomId).data

    suspend fun sendBarrage(roomId: String, text: String): PartyRoomEvent =
        api.partyBarrage(roomId, PartyBarrageRequest(text)).data

    suspend fun closeRoom(roomId: String): PartyRoomSession = api.partyClose(roomId).data

    suspend fun updateSettings(roomId: String, request: ge.mo.lin.common.network.PartyRoomSettingsRequest): PartyRoom =
        api.partyUpdateSettings(roomId, request).data

    suspend fun leave(roomId: String): PartyRoomSession = api.partyLeave(roomId).data

    suspend fun close(roomId: String): PartyRoomSession = api.partyClose(roomId).data

    suspend fun seats(roomId: String): PartySeatList = api.partySeats(roomId).data

    suspend fun hands(roomId: String): PartyHandList = api.partyHands(roomId).data

    suspend fun events(roomId: String, afterId: String? = null): PartyEventList =
        api.partyEvents(roomId, afterId).data

    suspend fun applySeat(roomId: String, seatNo: Int): PartySeatItem = api.partyApplySeat(roomId, seatNo).data

    suspend fun leaveSeat(roomId: String, seatNo: Int): PartySeatItem = api.partyLeaveSeat(roomId, seatNo).data

    suspend fun muteSeat(roomId: String, seatNo: Int, muted: Boolean): PartySeatItem =
        api.partyMuteSeat(roomId, seatNo, PartyMuteRequest(muted)).data

    suspend fun lockSeat(roomId: String, seatNo: Int, locked: Boolean): PartySeatItem =
        api.partyLockSeat(roomId, seatNo, PartyLockRequest(locked)).data

    suspend fun hostMuteSeat(roomId: String, seatNo: Int, muted: Boolean): PartyMemberFlags =
        api.partyHostMuteSeat(roomId, seatNo, PartyMuteRequest(muted)).data

    suspend fun kickSeat(roomId: String, seatNo: Int): PartySeatItem = api.partyKickSeat(roomId, seatNo).data

    suspend fun raiseHand(roomId: String): PartyMemberFlags = api.partyRaiseHand(roomId).data

    suspend fun cancelHand(roomId: String): PartyMemberFlags = api.partyCancelHand(roomId).data

    suspend fun approveHand(roomId: String, memberId: String, seatNo: Int): PartySeatItem =
        api.partyApproveHand(roomId, memberId, PartyApproveHandRequest(seatNo)).data

    suspend fun denyHand(roomId: String, memberId: String): PartyMemberFlags =
        api.partyDenyHand(roomId, memberId).data
}
