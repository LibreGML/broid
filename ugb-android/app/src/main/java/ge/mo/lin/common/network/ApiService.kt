@file:OptIn(kotlinx.serialization.ExperimentalSerializationApi::class)

package ge.mo.lin.common.network

import kotlinx.serialization.EncodeDefault
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import okhttp3.MultipartBody
import retrofit2.http.Body
import retrofit2.http.DELETE
import retrofit2.http.GET
import retrofit2.http.Header
import retrofit2.http.Multipart
import retrofit2.http.PATCH
import retrofit2.http.POST
import retrofit2.http.PUT
import retrofit2.http.Part
import retrofit2.http.Path
import retrofit2.http.Query

interface ApiService {
    @GET("api/auth/sessions")
    suspend fun loginSessions(): List<LoginSession>

    @DELETE("api/auth/sessions/{id}")
    suspend fun revokeLoginSession(@Path("id") id: String)

    @DELETE("api/auth/sessions/others")
    suspend fun revokeOtherSessions()

    @POST("api/ugb/security/risk")
    suspend fun reportRisk(@Body request: ClientRiskReport): ApiEnvelope<ClientRiskResult>

    /** 前台心跳：刷新 Redis 在线 TTL（真实在线，非消息时间推断）。 */
    @POST("api/ugb/presence/heartbeat")
    suspend fun presenceHeartbeat(): ApiEnvelope<PresenceHeartbeatResult>

    /** 退后台/登出时立刻下线。 */
    @POST("api/ugb/presence/leave")
    suspend fun presenceLeave(): ApiEnvelope<PresenceOkResult>

    /** 批量查询他人真实在线态。 */
    @GET("api/ugb/presence")
    suspend fun presenceBatch(@Query("ids") ids: String): ApiEnvelope<PresenceBatchResult>
    @GET("api/auth/capabilities")
    suspend fun authCapabilities(): AuthCapabilities

    @POST("api/auth/sms/send")
    suspend fun sendSms(@Body request: SendSmsRequest): SmsSendResult

    @POST("api/auth/sms/login")
    suspend fun smsLogin(@Body request: SmsLoginRequest): AuthSession

    @POST("api/auth/password/login")
    suspend fun passwordLogin(@Body request: PasswordLoginRequest): AuthSession

    @POST("api/auth/password/register")
    suspend fun passwordRegister(@Body request: PasswordRegisterRequest): AuthSession

    @POST("api/auth/refresh")
    suspend fun refresh(@Body request: RefreshRequest): TokenPair

    @GET("api/integrations/im/usersig")
    suspend fun imCredential(): ImCredential

    @POST("api/integrations/im/ensure-accounts")
    suspend fun ensureImAccounts(@Body request: ImEnsureAccountsRequest): ImEnsureAccountsResult

    @GET("api/users/me")
    suspend fun currentUser(): CurrentUser

    @POST("api/users/me/location")
    suspend fun updateLocation(@Body request: UpdateLocationRequest): ApiEnvelope<LocationResult>

    @GET("api/ugb/geo/cities")
    suspend fun cityCatalog(): ApiEnvelope<CityCatalog>

    @GET("api/users/{id}")
    suspend fun userProfile(
        @Path("id") id: String,
        @Query("recordVisit") recordVisit: Int? = null,
    ): PublicProfile

    @GET("api/ugb/users")
    suspend fun discoverUsers(
        @Query("keyword") keyword: String? = null,
        @Query("gender") gender: String? = null,
        @Query("city") city: String? = null,
        @Query("interest") interest: String? = null,
        @Query("minAge") minAge: Int? = null,
        @Query("maxAge") maxAge: Int? = null,
        @Query("zodiac") zodiac: String? = null,
        @Query("voiceType") voiceType: String? = null,
        @Query("sort") sort: String? = "ACTIVE",
        @Query("page") page: Int = 1,
        @Query("pageSize") pageSize: Int = 20,
    ): ApiEnvelope<DiscoverUserList>

    @POST("api/users/{id}/follow")
    suspend fun followUser(@Path("id") id: String): FollowResult

    @DELETE("api/users/{id}/follow")
    suspend fun unfollowUser(@Path("id") id: String): FollowResult

    @GET("api/ugb/trends")
    suspend fun trends(
        @Query("beforeId") beforeId: String? = null,
        @Query("limit") limit: Int = 20,
        @Query("userId") userId: String? = null,
        @Query("city") city: String? = null,
    ): ApiEnvelope<TrendList>

    @POST("api/ugb/trends")
    suspend fun publishTrend(@Body request: TrendPublishRequest): ApiEnvelope<TrendItem>

    @DELETE("api/ugb/trends/{id}")
    suspend fun deleteTrend(@Path("id") id: String): ApiEnvelope<TrendDeleted>

    @POST("api/ugb/trends/{id}/like")
    suspend fun likeTrend(@Path("id") id: String): ApiEnvelope<TrendLikeResult>

    @DELETE("api/ugb/trends/{id}/like")
    suspend fun unlikeTrend(@Path("id") id: String): ApiEnvelope<TrendLikeResult>

    @GET("api/ugb/trends/{id}/likers")
    suspend fun trendLikers(@Path("id") id: String): ApiEnvelope<TrendLikerList>

    @GET("api/ugb/trends/topics")
    suspend fun trendTopics(): ApiEnvelope<TopicAggList>

    @GET("api/ugb/trends/topic")
    suspend fun topicTrends(
        @Query("name") name: String,
        @Query("beforeId") beforeId: String? = null,
        @Query("limit") limit: Int = 20,
        @Query("sort") sort: String? = null,
    ): ApiEnvelope<TrendList>

    @GET("api/ugb/trends/topic-info")
    suspend fun topicInfo(@Query("name") name: String): ApiEnvelope<TopicInfo>

    @Multipart
    @POST("api/ugb/media")
    suspend fun uploadMedia(
        @Part file: MultipartBody.Part,
        @Part("kind") kind: okhttp3.RequestBody?,
    ): ApiEnvelope<MediaUploadItem>

    @GET("api/ugb/media/{id}/audit")
    suspend fun mediaAudit(@Path("id") id: String): ApiEnvelope<MediaAuditStatus>

    @GET("api/ugb/trends/{id}")
    suspend fun trendDetail(@Path("id") id: String): ApiEnvelope<TrendDetail>

    @POST("api/ugb/trends/{id}/comments")
    suspend fun commentTrend(
        @Path("id") id: String,
        @Body request: TrendCommentRequest,
    ): ApiEnvelope<TrendCommentItem>

    @DELETE("api/ugb/trends/{id}/comments/{commentId}")
    suspend fun deleteTrendComment(@Path("id") id: String, @Path("commentId") commentId: String): ApiEnvelope<TrendDeleted>


    @POST("api/conversations/direct")
    suspend fun directConversation(@Body request: DirectConversationRequest): ApiEnvelope<DirectConversation>

    @PATCH("api/users/me")
    suspend fun updateMe(@Body request: EditProfileRequest): CurrentUser

    @GET("api/users/me/avatar-presets")
    suspend fun avatarPresets(): AvatarPresetList

    @GET("api/users/me/photos")
    suspend fun myPhotos(): UserPhotoList

    @POST("api/users/me/photos")
    suspend fun addMyPhoto(@Body request: PhotoAddRequest): UserPhotoList

    @DELETE("api/users/me/photos/{id}")
    suspend fun deleteMyPhoto(@Path("id") id: String): PhotoDeleteResult

    @POST("api/auth/logout")
    suspend fun logout(): LogoutResult

    @GET("api/party/categories")
    suspend fun partyCategories(): ApiEnvelope<PartyCategoryList>

    @GET("api/party/rooms")
    suspend fun partyRooms(
        @Query("category") category: String? = null,
        @Query("keyword") keyword: String? = null,
        @Query("favorited") favorited: String? = null,
        @Query("page") page: Int = 1,
        @Query("pageSize") pageSize: Int = 20,
    ): ApiEnvelope<PartyRoomList>

    /** 当前用户进行中的 OPEN 语聊房；没有则为 room=null。 */
    @GET("api/party/rooms/mine-open")
    suspend fun partyMyOpenRoom(): ApiEnvelope<PartyMyOpenRoom>

    @POST("api/party/rooms")
    suspend fun partyCreateRoom(@Body request: PartyCreateRequest): ApiEnvelope<PartyRoom>

    @GET("api/party/rooms/{roomId}")
    suspend fun partyRoomDetail(@Path("roomId") roomId: String): ApiEnvelope<PartyRoom>

    @POST("api/party/rooms/{roomId}/favorite")
    suspend fun partyAddFavorite(@Path("roomId") roomId: String): ApiEnvelope<Map<String, Boolean>>

    @DELETE("api/party/rooms/{roomId}/favorite")
    suspend fun partyRemoveFavorite(@Path("roomId") roomId: String): ApiEnvelope<Map<String, Boolean>>

    @GET("api/party/rooms/{roomId}/favorite")
    suspend fun partyFavoriteStatus(@Path("roomId") roomId: String): ApiEnvelope<Map<String, Boolean>>

    @PATCH("api/party/rooms/{roomId}/settings")
    suspend fun partyUpdateSettings(
        @Path("roomId") roomId: String,
        @Body request: PartyRoomSettingsRequest,
    ): ApiEnvelope<PartyRoom>

    @POST("api/party/rooms/{roomId}/barrage")
    suspend fun partyBarrage(
        @Path("roomId") roomId: String,
        @Body request: PartyBarrageRequest,
    ): ApiEnvelope<PartyRoomEvent>

    @POST("api/party/rooms/{roomId}/join")
    suspend fun partyJoin(
        @Path("roomId") roomId: String,
        @Body request: PartyJoinRequest,
    ): ApiEnvelope<PartyRoomSession>

    @POST("api/party/rooms/{roomId}/leave")
    suspend fun partyLeave(@Path("roomId") roomId: String): ApiEnvelope<PartyRoomSession>

    @POST("api/party/rooms/{roomId}/close")
    suspend fun partyClose(@Path("roomId") roomId: String): ApiEnvelope<PartyRoomSession>

    @GET("api/party/rooms/{roomId}/seats")
    suspend fun partySeats(@Path("roomId") roomId: String): ApiEnvelope<PartySeatList>

    @GET("api/party/rooms/{roomId}/hands")
    suspend fun partyHands(@Path("roomId") roomId: String): ApiEnvelope<PartyHandList>

    @GET("api/party/rooms/{roomId}/events")
    suspend fun partyEvents(
        @Path("roomId") roomId: String,
        @Query("afterId") afterId: String? = null,
        @Query("limit") limit: Int = 30,
    ): ApiEnvelope<PartyEventList>

    @GET("api/ugb/gift/list")
    suspend fun giftList(): ApiEnvelope<List<GiftItem>>

    @GET("api/ugb/wallet/me")
    suspend fun walletMe(): ApiEnvelope<WalletBalance>

    @GET("api/ugb/vip/status")
    suspend fun vipStatus(): ApiEnvelope<VipStatus>

    @GET("api/ugb/vip/plans")
    suspend fun vipPlans(): ApiEnvelope<VipPlans>

    @POST("api/ugb/vip/purchase")
    suspend fun vipPurchase(@Body request: VipPurchaseRequest): ApiEnvelope<VipPurchaseResult>

    @GET("api/ugb/vip/visitors")
    suspend fun vipVisitors(): ApiEnvelope<VipVisitorList>

    /** direction=inbound|outbound；inbound 非会员仅前 3 条 + hiddenMore. */
    @GET("api/ugb/social/visitors")
    suspend fun socialVisitors(
        @Query("direction") direction: String = "inbound",
        @Query("limit") limit: Int = 50,
    ): ApiEnvelope<VipVisitorList>

    @GET("api/ugb/vip/video-allowed")
    suspend fun vipVideoAllowed(
        @Query("peerUserId") peerUserId: String,
    ): ApiEnvelope<VipVideoAllowed>

    @GET("api/ugb/vip/privacy")
    suspend fun vipPrivacy(): ApiEnvelope<VipPrivacyPrefs>

    @PUT("api/ugb/vip/privacy")
    suspend fun vipPrivacyUpdate(@Body body: VipPrivacyUpdateRequest): ApiEnvelope<VipPrivacyPrefs>

    @POST("api/ugb/gift/send")
    suspend fun giftSend(@Body request: GiftSendRequest): ApiEnvelope<GiftSendResult>

    @GET("api/ugb/mine/gift-wall")
    suspend fun mineGiftWall(
        @Query("side") side: String = "received",
    ): ApiEnvelope<GiftWallAtlas>

    @GET("api/ugb/users/{id}/gift-wall")
    suspend fun userGiftWall(
        @Path("id") userId: String,
        @Query("side") side: String = "received",
    ): ApiEnvelope<GiftWallAtlas>

    @GET("api/ugb/notice/list")
    suspend fun noticeList(
        @Query("page") page: Int = 1,
        @Query("limit") limit: Int = 20,
        @Query("noticeType") noticeType: String? = null,
    ): ApiEnvelope<NoticeList>

    @GET("api/ugb/notice/system-feed")
    suspend fun systemNoticeFeed(
        @Query("page") page: Int = 1,
        @Query("limit") limit: Int = 20,
    ): ApiEnvelope<NoticeList>

    @GET("api/ugb/user-notices/unread-count")
    suspend fun userNoticeUnreadCount(): ApiEnvelope<UserNoticeUnreadCount>

    @POST("api/ugb/user-notices/read-all")
    suspend fun userNoticeReadAll(): ApiEnvelope<Map<String, Boolean>>

    @GET("api/ugb/fate/quota")
    suspend fun fateQuota(): ApiEnvelope<FateQuota>

    /** 缘分星球预览：平台≥20 返回年龄近邻 20 人；不足则全量。 */
    @GET("api/ugb/fate/planet-preview")
    suspend fun fatePlanetPreview(
        @Query("gender") gender: String? = null,
    ): ApiEnvelope<FatePlanetPreview>

    @POST("api/ugb/fate/match")
    suspend fun fateMatch(@Body request: FateMatchRequest): ApiEnvelope<FateMatchResult>

    @POST("api/ugb/fate/unlock-unlimited")
    suspend fun fateUnlockUnlimited(@Body request: FateUnlockRequest = FateUnlockRequest()): ApiEnvelope<FateUnlockResult>

    @GET("api/ugb/fate/records")
    suspend fun fateRecords(@Query("limit") limit: Int = 50): ApiEnvelope<FateRecordList>

    @GET("api/ugb/social/summary")
    suspend fun socialSummary(): ApiEnvelope<SocialBadgeSummary>

    @POST("api/ugb/social/visitors/read")
    suspend fun markVisitorsRead(): ApiEnvelope<SocialBadgeReadResult>

    @POST("api/ugb/social/fans/read")
    suspend fun markFansRead(): ApiEnvelope<SocialBadgeReadResult>

    @POST("api/ugb/mine/password")
    suspend fun changePassword(@Body body: ChangePasswordRequest): ApiEnvelope<ChangePasswordResult>

    @GET("api/ugb/mine/recharge/packages")
    suspend fun rechargePackages(): ApiEnvelope<RechargePackageList>

    @GET("api/ugb/mine/recharge/orders")
    suspend fun rechargeOrders(): ApiEnvelope<RechargeOrderList>

    @POST("api/ugb/pay/recharge/wechat/app")
    suspend fun createWechatAppPay(@Body request: WechatAppPayRequest): ApiEnvelope<WechatAppPayParams>

    @POST("api/ugb/pay/vip/wechat/app")
    suspend fun createVipWechatAppPay(@Body request: VipWechatPayRequest): ApiEnvelope<WechatAppPayParams>

    @GET("api/ugb/pay/recharge/orders/{orderNo}")
    suspend fun wechatOrderStatus(@Path("orderNo") orderNo: String): ApiEnvelope<WechatOrderStatus>

    @GET("api/ugb/mine/items")
    suspend fun mineItems(): ApiEnvelope<BackpackList>

    @GET("api/ugb/mine/dress/catalog")
    suspend fun dressCatalog(@Query("type") type: String? = null): ApiEnvelope<DressCatalogList>

    @POST("api/ugb/mine/dress/buy")
    suspend fun buyDress(@Body request: BuyDressRequest): ApiEnvelope<BuyDressResult>


    @GET("api/ugb/mall/hub")
    suspend fun mallHub(): ApiEnvelope<MallHubResponse>

    @GET("api/ugb/mall/shops/{id}")
    suspend fun mallShop(@Path("id") id: String): ApiEnvelope<MallShopDescriptor>

    @POST("api/ugb/mall/apply")
    suspend fun mallApply(@Body request: MallMerchantApplyRequest): ApiEnvelope<MallMerchantApplyResult>

    @GET("api/ugb/mall/apply/mine")
    suspend fun mallMyApplies(): ApiEnvelope<MallMyApplyList>

    /** 货架：UGB 商城传 "ugb_official"，入驻商家传 shelfShopId。 */
    @GET("api/ugb/mall/shops/{id}/products")
    suspend fun mallShelf(@Path("id") idOrCode: String): ApiEnvelope<MallShelf>

    @GET("api/ugb/mall/products/{id}")
    suspend fun mallProduct(@Path("id") id: String): ApiEnvelope<MallProductDetail>

    @GET("api/ugb/mall/orders/{id}")
    suspend fun mallOrder(@Path("id") id: String): ApiEnvelope<MallOrderItem>

    @GET("api/ugb/mall/addresses")
    suspend fun mallAddresses(): ApiEnvelope<MallAddressList>

    @POST("api/ugb/mall/addresses")
    suspend fun createMallAddress(@Body request: MallAddress): ApiEnvelope<MallAddress>

    @PUT("api/ugb/mall/addresses/{id}")
    suspend fun updateMallAddress(@Path("id") id: String, @Body request: MallAddress): ApiEnvelope<MallAddress>

    @DELETE("api/ugb/mall/addresses/{id}")
    suspend fun deleteMallAddress(@Path("id") id: String): ApiEnvelope<PresenceOkResult>

    @POST("api/ugb/mall/addresses/{id}/default")
    suspend fun defaultMallAddress(@Path("id") id: String): ApiEnvelope<MallAddress>

    @GET("api/ugb/mall/catalog")
    suspend fun mallCatalog(): ApiEnvelope<MallCatalog>

    @POST("api/ugb/mall/buy")
    suspend fun mallBuy(@Body request: MallBuyRequest): ApiEnvelope<MallBuyResult>

    @GET("api/ugb/mall/orders")
    suspend fun mallOrders(): ApiEnvelope<MallOrderList>

    @GET("api/ugb/mall/address")
    suspend fun mallAddress(): ApiEnvelope<MallAddress>

    @PUT("api/ugb/mall/address")
    suspend fun saveMallAddress(@Body request: MallAddress): ApiEnvelope<MallAddress>

    @POST("api/ugb/mine/items/{id}/wear")
    suspend fun toggleItemWear(@Path("id") id: String): ApiEnvelope<WearResult>

    @GET("api/ugb/mine/diamond-ledger")
    suspend fun diamondLedger(): ApiEnvelope<DiamondLedgerList>

    @GET("api/ugb/mine/u-ledger")
    suspend fun uLedger(): ApiEnvelope<DiamondLedgerList>

    @POST("api/conversations/read-all")
    suspend fun markAllRead(): ApiEnvelope<MarkAllReadResult>

    @GET("api/ugb/home/room-visit")
    suspend fun lastRoomVisit(): ApiEnvelope<LastRoomEnvelope>

    @GET("api/ugb/home/room-visits")
    suspend fun recentRoomVisits(@Query("limit") limit: Int = 50): ApiEnvelope<RoomVisitList>

    @POST("api/ugb/home/room-visit")
    suspend fun recordRoomVisit(@Body request: RoomVisitRequest): ApiEnvelope<VisitRecorded>

    /** 双向关注好友列表（消息 Tab「好友」）。 */
    @GET("api/ugb/social/friends")
    suspend fun socialFriends(): ApiEnvelope<SocialFriendsList>

    /** 与某用户的关注/好友关系（聊天设置「成为好友」时间等）。 */
    @GET("api/ugb/social/relation/{userId}")
    suspend fun socialRelation(@Path("userId") userId: String): ApiEnvelope<SocialRelationView>

    @GET("api/users/me/following")
    suspend fun myFollowing(): List<FollowUserItem>

    @GET("api/users/me/followers")
    suspend fun myFollowers(): List<FollowUserItem>

    @GET("api/users/{id}/following")
    suspend fun userFollowing(@Path("id") id: String): List<FollowUserItem>

    @GET("api/users/{id}/followers")
    suspend fun userFollowers(@Path("id") id: String): List<FollowUserItem>

    @GET("api/users/me/blocks")
    suspend fun myBlocks(): List<BlockUserItem>

    @POST("api/users/{id}/block")
    suspend fun blockUser(@Path("id") id: String): BlockResult

    @DELETE("api/users/{id}/block")
    suspend fun unblockUser(@Path("id") id: String): BlockResult

    @GET("api/ugb/home/banners")
    suspend fun homeBanners(@Query("slot") slot: String = "home_hot"): ApiEnvelope<HomeBannerList>

    @GET("api/ugb/gift/recent")
    suspend fun recentGifts(@Query("limit") limit: Int = 20): ApiEnvelope<RecentGiftList>

    @GET("api/conversations")
    suspend fun conversations(): ApiEnvelope<ConversationList>

    @GET("api/conversations/{id}/messages")
    suspend fun chatMessages(
        @Path("id") conversationId: String,
        @Query("beforeId") beforeId: String? = null,
        @Query("limit") limit: Int = 30,
    ): ApiEnvelope<ChatMessagePage>

    @PATCH("api/conversations/{id}/messages/{messageId}/text")
    suspend fun editChatText(
        @Path("id") conversationId: String,
        @Path("messageId") messageId: String,
        @Body request: ChatEditRequest,
    ): ApiEnvelope<ChatMessage>

    @POST("api/conversations/{id}/messages/{messageId}/reactions")
    suspend fun toggleChatReaction(
        @Path("id") conversationId: String,
        @Path("messageId") messageId: String,
        @Body request: ChatReactionRequest,
    ): ApiEnvelope<ChatReactionResult>

    @POST("api/conversations/{id}/messages/text")
    suspend fun sendChatText(
        @Path("id") conversationId: String,
        @Body request: ChatTextRequest,
    ): ApiEnvelope<ChatMessage>

    @POST("api/conversations/{id}/messages/outbound")
    suspend fun chatOutbound(
        @Path("id") conversationId: String,
        @Body request: ChatOutboundRequest,
    ): ApiEnvelope<ChatOutboundResult>

    @POST("api/conversations/{id}/messages/{messageId}/delivered")
    suspend fun chatDelivered(
        @Path("id") conversationId: String,
        @Path("messageId") messageId: String,
        @Body request: ChatDeliveredRequest,
    ): ApiEnvelope<OkFlag>

    @POST("api/conversations/{id}/messages/{messageId}/flash/burn")
    suspend fun burnFlashImage(
        @Path("id") conversationId: String,
        @Path("messageId") messageId: String,
    ): ApiEnvelope<FlashBurnResult>

    @POST("api/conversations/{id}/read")
    suspend fun markConversationRead(@Path("id") conversationId: String): ApiEnvelope<ConversationReadResult>

    @PATCH("api/conversations/{id}/settings")
    suspend fun updateConversationSettings(
        @Path("id") conversationId: String,
        @Body request: ConversationSettingsRequest,
    ): ApiEnvelope<OkFlag>

    @POST("api/conversations/{id}/unread")
    suspend fun markConversationUnread(@Path("id") conversationId: String): ApiEnvelope<OkFlag>

    @DELETE("api/conversations/{id}")
    suspend fun hideConversation(@Path("id") conversationId: String): ApiEnvelope<HideConversationResult>

    @DELETE("api/conversations/{id}/messages/{messageId}")
    suspend fun deleteChatMessage(
        @Path("id") conversationId: String,
        @Path("messageId") messageId: String,
    ): ApiEnvelope<OkFlag>

    @POST("api/conversations/{id}/messages/delete")
    suspend fun deleteChatMessages(
        @Path("id") conversationId: String,
        @Body request: ChatDeleteMessagesRequest,
    ): ApiEnvelope<ChatDeleteMessagesResult>

    @POST("api/conversations/{id}/messages/clear")
    suspend fun clearChatMessages(
        @Path("id") conversationId: String,
    ): ApiEnvelope<OkFlag>

    @GET("api/ugb/stickers")
    suspend fun chatStickers(): ApiEnvelope<ChatStickerList>

    @POST("api/ugb/stickers")
    suspend fun addChatSticker(@Body request: ChatStickerAddRequest): ApiEnvelope<ChatStickerItem>

    @DELETE("api/ugb/stickers/{id}")
    suspend fun deleteChatSticker(@Path("id") stickerId: String): ApiEnvelope<OkFlag>

    @POST("api/ugb/gomoku/invite")
    suspend fun inviteGomoku(@Body request: GomokuInviteRequest): ApiEnvelope<GomokuInviteResult>

    @GET("api/ugb/gomoku/{id}")
    suspend fun gomokuGame(@Path("id") id: String): ApiEnvelope<GomokuGame>

    @POST("api/ugb/gomoku/{id}/accept")
    suspend fun acceptGomoku(@Path("id") id: String): ApiEnvelope<GomokuGame>

    @POST("api/ugb/gomoku/{id}/move")
    suspend fun gomokuMove(
        @Path("id") id: String,
        @Body request: GomokuMoveRequest,
        @Header("X-Game-Revision") revision: String? = null,
    ): ApiEnvelope<GomokuGame>

    @POST("api/ugb/gomoku/{id}/resign")
    suspend fun gomokuResign(@Path("id") id: String, @Header("X-Game-Revision") revision: String? = null): ApiEnvelope<GomokuGame>

    @POST("api/ugb/gomoku/{id}/rematch")
    suspend fun gomokuRematch(@Path("id") id: String, @Header("X-Game-Revision") revision: String? = null): ApiEnvelope<GomokuGame>

    @POST("api/ugb/gomoku/{id}/leave")
    suspend fun gomokuLeave(@Path("id") id: String): ApiEnvelope<GomokuGame>

    @POST("api/ugb/littlego/invite")
    suspend fun inviteLittleGo(@Body request: GomokuInviteRequest): ApiEnvelope<LittleGoInviteResult>

    @GET("api/ugb/littlego/{id}")
    suspend fun littleGoGame(@Path("id") id: String): ApiEnvelope<LittleGoGame>

    @POST("api/ugb/littlego/{id}/accept")
    suspend fun acceptLittleGo(@Path("id") id: String): ApiEnvelope<LittleGoGame>

    @POST("api/ugb/littlego/{id}/move")
    suspend fun littleGoMove(
        @Path("id") id: String,
        @Body request: GomokuMoveRequest,
        @Header("X-Game-Revision") revision: String? = null,
    ): ApiEnvelope<LittleGoGame>

    @POST("api/ugb/littlego/{id}/resign")
    suspend fun littleGoResign(@Path("id") id: String, @Header("X-Game-Revision") revision: String? = null): ApiEnvelope<LittleGoGame>

    @POST("api/ugb/littlego/{id}/rematch")
    suspend fun littleGoRematch(@Path("id") id: String, @Header("X-Game-Revision") revision: String? = null): ApiEnvelope<LittleGoGame>

    @POST("api/ugb/littlego/{id}/leave")
    suspend fun littleGoLeave(@Path("id") id: String): ApiEnvelope<LittleGoGame>

    @POST("api/ugb/mines/invite")
    suspend fun inviteMines(@Body request: GomokuInviteRequest): ApiEnvelope<MinesInviteResult>

    @GET("api/ugb/mines/{id}")
    suspend fun minesGame(@Path("id") id: String): ApiEnvelope<MinesGame>

    @POST("api/ugb/mines/{id}/accept")
    suspend fun acceptMines(@Path("id") id: String): ApiEnvelope<MinesGame>

    @POST("api/ugb/mines/{id}/reveal")
    suspend fun minesReveal(
        @Path("id") id: String,
        @Body request: GomokuMoveRequest,
        @Header("X-Game-Revision") revision: String? = null,
    ): ApiEnvelope<MinesGame>

    @POST("api/ugb/mines/{id}/flag")
    suspend fun minesFlag(
        @Path("id") id: String,
        @Body request: GomokuMoveRequest,
        @Header("X-Game-Revision") revision: String? = null,
    ): ApiEnvelope<MinesGame>

    @POST("api/ugb/mines/{id}/chord")
    suspend fun minesChord(
        @Path("id") id: String,
        @Body request: GomokuMoveRequest,
        @Header("X-Game-Revision") revision: String? = null,
    ): ApiEnvelope<MinesGame>

    @POST("api/ugb/mines/{id}/resign")
    suspend fun minesResign(@Path("id") id: String, @Header("X-Game-Revision") revision: String? = null): ApiEnvelope<MinesGame>

    @POST("api/ugb/mines/{id}/rematch")
    suspend fun minesRematch(@Path("id") id: String, @Header("X-Game-Revision") revision: String? = null): ApiEnvelope<MinesGame>

    @POST("api/ugb/mines/{id}/leave")
    suspend fun minesLeave(@Path("id") id: String): ApiEnvelope<MinesGame>

    // 旧 api/ugb/cards/* 已冻结（invite/accept/rematch 返回 410 GAME_MIGRATED）；客户端改走 matchmaking + guandan。
    // ---- 掼蛋 2v2 + 匹配（docs/specs/guandan-2v2.md §5） ----
    @POST("api/ugb/matchmaking/queue")
    suspend fun matchEnqueue(@Body request: MatchQueueRequest): ApiEnvelope<MatchStatus>

    @DELETE("api/ugb/matchmaking/queue")
    suspend fun matchCancel(): ApiEnvelope<MatchStatus>

    @GET("api/ugb/matchmaking/ticket")
    suspend fun matchTicket(): ApiEnvelope<MatchStatus>

    @POST("api/ugb/matchmaking/party")
    suspend fun matchCreateParty(@Body request: MatchGameTypeRequest): ApiEnvelope<MatchParty>

    @GET("api/ugb/matchmaking/party/{id}")
    suspend fun matchParty(@Path("id") id: String): ApiEnvelope<MatchParty>

    @POST("api/ugb/matchmaking/party/{id}/invite")
    suspend fun matchPartyInvite(@Path("id") id: String, @Body request: GomokuInviteRequest): ApiEnvelope<MatchParty>

    @POST("api/ugb/matchmaking/party/{id}/ready")
    suspend fun matchPartyReady(@Path("id") id: String, @Body request: MatchReadyRequest): ApiEnvelope<MatchParty>

    @POST("api/ugb/matchmaking/party/{id}/leave")
    suspend fun matchPartyLeave(@Path("id") id: String): ApiEnvelope<MatchParty>

    @POST("api/ugb/matchmaking/rooms")
    suspend fun matchCreateRoom(@Body request: MatchGameTypeRequest): ApiEnvelope<MatchRoom>

    @GET("api/ugb/matchmaking/rooms/{ref}")
    suspend fun matchRoom(@Path("ref") id: String): ApiEnvelope<MatchRoom>

    @POST("api/ugb/matchmaking/rooms/{ref}/join")
    suspend fun matchJoinRoom(@Path("ref") code: String): ApiEnvelope<MatchRoom>

    @POST("api/ugb/matchmaking/rooms/{ref}/ready")
    suspend fun matchRoomReady(@Path("ref") id: String, @Body request: MatchReadyRequest): ApiEnvelope<MatchRoom>

    @POST("api/ugb/matchmaking/rooms/{ref}/start")
    suspend fun matchRoomStart(@Path("ref") id: String): ApiEnvelope<MatchRoom>

    @POST("api/ugb/matchmaking/rooms/{ref}/leave")
    suspend fun matchRoomLeave(@Path("ref") id: String): ApiEnvelope<MatchRoom>

    /** 单人练习局：三人机器人补位，便于调试牌桌 UI。 */
    @POST("api/ugb/guandan/practice")
    suspend fun guandanPractice(): ApiEnvelope<GuandanGame>

    /** [wait]=上次快照 updatedAt 时为长轮询：有变化立即返回，最多挂 15 秒。 */
    @GET("api/ugb/guandan/{id}")
    suspend fun guandanGame(@Path("id") id: String, @Query("wait") wait: String? = null): ApiEnvelope<GuandanGame>

    @POST("api/ugb/guandan/{id}/ready")
    suspend fun guandanReady(@Path("id") id: String): ApiEnvelope<GuandanGame>

    @POST("api/ugb/guandan/{id}/play")
    suspend fun guandanPlay(
        @Path("id") id: String,
        @Body request: GuandanPlayRequest,
        @Header("X-Game-Revision") revision: String? = null,
    ): ApiEnvelope<GuandanGame>

    @POST("api/ugb/guandan/{id}/pass")
    suspend fun guandanPass(@Path("id") id: String, @Header("X-Game-Revision") revision: String? = null): ApiEnvelope<GuandanGame>

    @POST("api/ugb/guandan/{id}/resign")
    suspend fun guandanResign(@Path("id") id: String): ApiEnvelope<GuandanGame>

    /** 一键托管 / 取消托管：服务端机器人代打，其他座位头像显示 bot 角标。 */
    @POST("api/ugb/guandan/{id}/hosting")
    suspend fun guandanHosting(@Path("id") id: String, @Body request: GuandanHostingRequest): ApiEnvelope<GuandanGame>

    @POST("api/ugb/fight/invite")
    suspend fun inviteFight(@Body request: GomokuInviteRequest): ApiEnvelope<FightInviteResult>

    @GET("api/ugb/fight/{id}")
    suspend fun fightGame(@Path("id") id: String): ApiEnvelope<FightGame>

    @POST("api/ugb/fight/{id}/accept")
    suspend fun acceptFight(@Path("id") id: String): ApiEnvelope<FightGame>

    @POST("api/ugb/fight/{id}/throw")
    suspend fun fightThrow(
        @Path("id") id: String,
        @Body request: FightThrowRequest,
        @Header("X-Game-Revision") revision: String? = null,
    ): ApiEnvelope<FightGame>

    @POST("api/ugb/fight/{id}/resign")
    suspend fun fightResign(@Path("id") id: String, @Header("X-Game-Revision") revision: String? = null): ApiEnvelope<FightGame>

    @POST("api/ugb/fight/{id}/rematch")
    suspend fun fightRematch(@Path("id") id: String, @Header("X-Game-Revision") revision: String? = null): ApiEnvelope<FightGame>

    @POST("api/ugb/fight/{id}/leave")
    suspend fun fightLeave(@Path("id") id: String): ApiEnvelope<FightGame>

    @POST("api/ugb/pool/invite")
    suspend fun invitePool(@Body request: GomokuInviteRequest): ApiEnvelope<PoolInviteResult>

    @GET("api/ugb/pool/{id}")
    suspend fun poolGame(@Path("id") id: String): ApiEnvelope<PoolGame>

    @POST("api/ugb/pool/{id}/accept")
    suspend fun acceptPool(@Path("id") id: String): ApiEnvelope<PoolGame>

    @POST("api/ugb/pool/{id}/aim")
    suspend fun poolAim(
        @Path("id") id: String,
        @Body request: PoolAimRequest,
        @Header("X-Game-Revision") revision: String? = null,
    ): ApiEnvelope<PoolGame>

    @POST("api/ugb/pool/{id}/strike")
    suspend fun poolStrike(
        @Path("id") id: String,
        @Body request: PoolStrikeRequest,
        @Header("X-Game-Revision") revision: String? = null,
    ): ApiEnvelope<PoolGame>

    @POST("api/ugb/pool/{id}/frame")
    suspend fun poolFrame(
        @Path("id") id: String,
        @Body request: PoolFrameRequest,
        @Header("X-Game-Revision") revision: String? = null,
    ): ApiEnvelope<PoolGame>

    @POST("api/ugb/pool/{id}/shot")
    suspend fun poolShot(
        @Path("id") id: String,
        @Body request: PoolShotRequest,
        @Header("X-Game-Revision") revision: String? = null,
    ): ApiEnvelope<PoolGame>

    @POST("api/ugb/pool/{id}/resign")
    suspend fun poolResign(@Path("id") id: String, @Header("X-Game-Revision") revision: String? = null): ApiEnvelope<PoolGame>

    @POST("api/ugb/pool/{id}/rematch")
    suspend fun poolRematch(@Path("id") id: String, @Header("X-Game-Revision") revision: String? = null): ApiEnvelope<PoolGame>

    @POST("api/ugb/pool/{id}/leave")
    suspend fun poolLeave(@Path("id") id: String): ApiEnvelope<PoolGame>

    @POST("api/ugb/drawguess/invite")
    suspend fun inviteDrawGuess(@Body request: GomokuInviteRequest): ApiEnvelope<DrawGuessInviteResult>

    @GET("api/ugb/drawguess/{id}")
    suspend fun drawGuessGame(
        @Path("id") id: String,
        @Query("afterSeq") afterSeq: Int = 0,
    ): ApiEnvelope<DrawGuessGame>

    @POST("api/ugb/drawguess/{id}/accept")
    suspend fun acceptDrawGuess(@Path("id") id: String): ApiEnvelope<DrawGuessGame>

    @POST("api/ugb/drawguess/{id}/strokes")
    suspend fun drawGuessStrokes(
        @Path("id") id: String,
        @Body request: DrawGuessStrokesRequest,
        @Header("X-Game-Round") round: Int? = null,
    ): ApiEnvelope<DrawGuessGame>

    @POST("api/ugb/drawguess/{id}/confirm")
    suspend fun drawGuessConfirm(
        @Path("id") id: String,
        @Header("X-Game-Round") round: Int? = null,
    ): ApiEnvelope<DrawGuessGame>

    @POST("api/ugb/drawguess/{id}/guess")
    suspend fun drawGuessGuess(
        @Path("id") id: String,
        @Body request: DrawGuessGuessRequest,
        @Header("X-Game-Round") round: Int? = null,
    ): ApiEnvelope<DrawGuessGame>

    @POST("api/ugb/drawguess/{id}/judge")
    suspend fun drawGuessJudge(
        @Path("id") id: String,
        @Body request: DrawGuessJudgeRequest,
        @Header("X-Game-Round") round: Int? = null,
    ): ApiEnvelope<DrawGuessGame>

    @POST("api/ugb/drawguess/{id}/clear")
    suspend fun drawGuessClear(@Path("id") id: String, @Header("X-Game-Round") round: Int? = null): ApiEnvelope<DrawGuessGame>

    @POST("api/ugb/drawguess/{id}/resign")
    suspend fun drawGuessResign(@Path("id") id: String, @Header("X-Game-Revision") revision: String? = null): ApiEnvelope<DrawGuessGame>

    @POST("api/ugb/drawguess/{id}/rematch")
    suspend fun drawGuessRematch(@Path("id") id: String, @Header("X-Game-Revision") revision: String? = null): ApiEnvelope<DrawGuessGame>

    @POST("api/ugb/drawguess/{id}/leave")
    suspend fun drawGuessLeave(@Path("id") id: String): ApiEnvelope<DrawGuessGame>

    @POST("api/party/rooms/{roomId}/seats/{seatNo}/apply")
    suspend fun partyApplySeat(
        @Path("roomId") roomId: String,
        @Path("seatNo") seatNo: Int,
    ): ApiEnvelope<PartySeatItem>

    @POST("api/party/rooms/{roomId}/seats/{seatNo}/off")
    suspend fun partyLeaveSeat(
        @Path("roomId") roomId: String,
        @Path("seatNo") seatNo: Int,
    ): ApiEnvelope<PartySeatItem>

    @POST("api/party/rooms/{roomId}/seats/{seatNo}/mute")
    suspend fun partyMuteSeat(
        @Path("roomId") roomId: String,
        @Path("seatNo") seatNo: Int,
        @Body request: PartyMuteRequest,
    ): ApiEnvelope<PartySeatItem>

    @POST("api/party/rooms/{roomId}/seats/{seatNo}/lock")
    suspend fun partyLockSeat(
        @Path("roomId") roomId: String,
        @Path("seatNo") seatNo: Int,
        @Body request: PartyLockRequest,
    ): ApiEnvelope<PartySeatItem>

    @POST("api/party/rooms/{roomId}/seats/{seatNo}/host-mute")
    suspend fun partyHostMuteSeat(
        @Path("roomId") roomId: String,
        @Path("seatNo") seatNo: Int,
        @Body request: PartyMuteRequest,
    ): ApiEnvelope<PartyMemberFlags>

    @POST("api/party/rooms/{roomId}/seats/{seatNo}/kick")
    suspend fun partyKickSeat(
        @Path("roomId") roomId: String,
        @Path("seatNo") seatNo: Int,
    ): ApiEnvelope<PartySeatItem>

    @POST("api/party/rooms/{roomId}/hands")
    suspend fun partyRaiseHand(@Path("roomId") roomId: String): ApiEnvelope<PartyMemberFlags>

    @DELETE("api/party/rooms/{roomId}/hands")
    suspend fun partyCancelHand(@Path("roomId") roomId: String): ApiEnvelope<PartyMemberFlags>

    @POST("api/party/rooms/{roomId}/hands/{memberId}/approve")
    suspend fun partyApproveHand(
        @Path("roomId") roomId: String,
        @Path("memberId") memberId: String,
        @Body request: PartyApproveHandRequest,
    ): ApiEnvelope<PartySeatItem>

    @POST("api/party/rooms/{roomId}/hands/{memberId}/deny")
    suspend fun partyDenyHand(
        @Path("roomId") roomId: String,
        @Path("memberId") memberId: String,
    ): ApiEnvelope<PartyMemberFlags>

    @GET("api/ugb/cs/messages")
    suspend fun csMessages(
        @Query("guestId") guestId: String? = null,
        @Query("limit") limit: Int = 80,
    ): ApiEnvelope<CsMessageList>

    @POST("api/ugb/cs/messages")
    suspend fun csSend(@Body request: CsSendRequest): ApiEnvelope<CsSendResult>

    /** Persist completed AI/agent reply after client-side stream (survives re-enter / cold start). */
    @POST("api/ugb/cs/messages/agent")
    suspend fun csPersistAgent(@Body request: CsPersistAgentRequest): ApiEnvelope<CsMessageItem>
}

@Serializable
data class LoginSession(
    val id: String,
    val device: String = "",
    val createdAt: String = "",
    val expiresAt: String = "",
    val isCurrent: Boolean = false,
)

@Serializable
data class ClientRiskReport(
    @EncodeDefault val version: Int = 1,
    val debuggable: Boolean,
    val debuggerAttached: Boolean,
    val testKeys: Boolean,
)

@Serializable
data class ClientRiskResult(val accepted: Boolean, val mode: String)

@Serializable
data class PresenceHeartbeatResult(val ok: Boolean = false, val ttlSec: Int = 90)

@Serializable
data class PresenceOkResult(val ok: Boolean = false)

@Serializable
data class PresenceBatchResult(val items: List<PresenceItem> = emptyList())

@Serializable
data class PresenceItem(val id: String = "", val online: Boolean = false)

@Serializable
data class RefreshRequest(val refreshToken: String, val requestId: String? = null)

@Serializable
data class TokenPair(val accessToken: String, val refreshToken: String)

@Serializable
data class AuthCapabilities(val wechat: AuthCapability, val sms: AuthCapability)

@Serializable
data class AuthCapability(val enabled: Boolean, val state: String)

@Serializable
data class SendSmsRequest(val phone: String)

@Serializable
data class SmsSendResult(
    val accepted: Boolean,
    val expiresIn: Int,
    val retryAfter: Int,
    val requestId: String,
    val provider: String,
)

@Serializable
data class SmsLoginRequest(
    val phone: String,
    val code: String,
    val device: String,
    val userAgreementVersion: String,
    val privacyPolicyVersion: String,
    val clientVersion: String,
)

@Serializable
data class PasswordLoginRequest(
    val phone: String,
    val password: String,
    val device: String,
    val userAgreementVersion: String,
    val privacyPolicyVersion: String,
    val clientVersion: String,
)

@Serializable
data class PasswordRegisterRequest(
    val phone: String,
    val password: String,
    val device: String,
    val userAgreementVersion: String,
    val privacyPolicyVersion: String,
    val clientVersion: String,
    val code: String,
)

@Serializable
data class AuthSession(
    val accessToken: String,
    val refreshToken: String,
    val expiresIn: Int,
    val user: AuthUser,
)

@Serializable
data class AuthUser(
    val id: String,
    val nickname: String,
    val role: String,
    val phone: String? = null,
)

@Serializable
data class ImCredential(
    val configured: Boolean,
    val provider: String,
    val sdkAppId: String,
    val userId: String,
    val userSig: String,
    val expiresAt: String,
)

@Serializable
data class ImEnsureAccountsRequest(val userIds: List<String> = emptyList())

@Serializable
data class ImEnsureAccountsResult(
    val ok: Boolean = false,
    val accounts: List<String> = emptyList(),
)

@Serializable
data class CurrentUser(
    // IDs in the legacy shared database exceed JavaScript's safe integer range.
    // Keep the server's decimal string verbatim across every Android layer.
    val id: String,
    val publicId: String? = null,
    val nickname: String,
    val avatarId: String? = null,
    val avatarUrl: String? = null,
    /** 主页大背景；未上传时为 null，客户端用默认图，禁止回落头像。 */
    val backgroundUrl: String? = null,
    val bio: String? = null,
    val city: String? = null,
    val region: String? = null,
    val gender: String? = null,
    val birthYear: Int? = null,
    val birthday: String? = null,
    val voiceType: String? = null,
    val personaTags: List<String> = emptyList(),
    val interests: List<String> = emptyList(),
    val purposes: List<String> = emptyList(),
    val nearbyVisible: Boolean = false,
    val strangerGreetingEnabled: Boolean = false,
    val onboardingCompleted: Boolean = false,
    val online: Boolean = false,
    val verified: Boolean = false,
    /** 注册未满三个月为 true；期满后服务端自动为 false。 */
    val isNewbie: Boolean = false,
    /** 尊贵标识：仅未过期会员为 true。 */
    val vipActive: Boolean = false,
    val vipTier: String = "NONE",
    val phone: String = "",
    val role: String = "USER",
    val status: String = "ACTIVE",
)

@Serializable
data class PartyCategoryList(
    val items: List<PartyCategory> = emptyList(),
    val totals: PartyCategoryTotals = PartyCategoryTotals(),
    val version: String? = null,
)

@Serializable
data class PartyCategory(
    val id: String,
    val label: String,
    val visual: String = "",
    val tone: String = "",
    val sortOrder: Int = 0,
    val enabled: Boolean = true,
    val openRoomCount: Int = 0,
    val activeMemberCount: Int = 0,
)

@Serializable
data class PartyCategoryTotals(
    val openRoomCount: Int = 0,
    val activeMemberCount: Int = 0,
)

@Serializable
data class PartyRoomList(
    val items: List<PartyRoom> = emptyList(),
    val total: Long = 0,
    val page: Int = 1,
    val pageSize: Int = 20,
    val nextCursor: String? = null,
    val hasMore: Boolean = false,
)

@Serializable
data class PartyMyOpenRoom(
    val room: PartyRoom? = null,
)

@Serializable
data class PartyRoom(
    val id: String,
    val ownerUserId: String,
    val conversationId: String? = null,
    val title: String,
    val category: String,
    val coverUrl: String? = null,
    val wallpaperUrl: String? = null,
    val announcement: String? = null,
    val status: String = "OPEN",
    val visibility: String = "PUBLIC",
    val capacity: Int = 0,
    val seatCount: Int = 8,
    val rtcRoomKey: String = "",
    val revision: Int = 0,
    val owner: PartyPreviewUser,
    val listenerCount: Int = 0,
    val previewMembers: List<PartyPreviewUser> = emptyList(),
)

@Serializable
data class PartyPreviewUser(
    val id: String,
    val nickname: String,
    val avatarId: String? = null,
    val avatarUrl: String? = null,
)

@Serializable
data class PartyJoinRequest(val password: String? = null)

@Serializable
data class PartyBarrageRequest(val text: String)

/** Mirrors the Nest CreatePartyDto field names; defaults live server-side. */
@Serializable
data class PartyCreateRequest(
    val title: String,
    val category: String,
    val coverUrl: String? = null,
    val announcement: String? = null,
    val visibility: String = "PUBLIC",
    val password: String? = null,
    val capacity: Int = 20,
    val seatCount: Int = 8,
)

@Serializable
data class PartyMuteRequest(val muted: Boolean)

@Serializable
data class PartyLockRequest(val locked: Boolean)

@Serializable
data class PartyApproveHandRequest(val seatNo: Int)

/** Owner settings patch; null fields are unchanged. baseRevision is the optimistic-lock guard. */
@Serializable
data class PartyRoomSettingsRequest(
    val baseRevision: Int,
    val title: String? = null,
    val announcement: String? = null,
    val visibility: String? = null,
    val password: String? = null,
    val capacity: Int? = null,
    val coverUrl: String? = null,
    val wallpaperUrl: String? = null,
)

/** Mirrors the Go SeatListItem; occupant carries the public user summary. */
@Serializable
data class PartySeatItem(
    val id: String,
    val roomId: String,
    val seatNo: Int,
    val occupantMemberId: String? = null,
    val occupant: PartySeatOccupant? = null,
    val status: String = "OPEN",
    val muted: Boolean = false,
    val occupiedAt: String? = null,
    val updatedAt: String? = null,
)

@Serializable
data class PartySeatOccupant(
    val id: String,
    val nickname: String,
    val avatarId: String? = null,
    val avatarUrl: String? = null,
)

@Serializable
data class PartySeatList(val items: List<PartySeatItem> = emptyList(), val revision: Int = 0)

@Serializable
data class PartyHandItem(
    val memberId: String,
    val userId: String,
    val nickname: String,
    val avatarUrl: String? = null,
)

@Serializable
data class PartyHandList(val items: List<PartyHandItem> = emptyList(), val revision: Int = 0)

/** Mirrors the Go RoomEvent: one public-screen system message. */
@Serializable
data class PartyRoomEvent(
    val id: String,
    val action: String,
    val text: String,
    val createdAt: String? = null,
    val giftId: String = "",
    val giftCode: String = "",
    val animationUrl: String = "",
    val giftCount: Int = 0,
    val giftName: String = "",
    val recordNo: String = "",
)

@Serializable
data class PartyEventList(val items: List<PartyRoomEvent> = emptyList(), val revision: Int = 0)

/** One gift catalog entry (/api/ugb/gift/list returns a bare array in data). */
@Serializable
data class GiftItem(
    val id: String,
    val giftCode: String = "",
    val name: String,
    val priceDiamond: Long = 0,
    val iconUrl: String? = null,
    val animationUrl: String? = null,
)

@Serializable
data class WalletBalance(
    val userId: String,
    val balanceU: Long = 0,
    val balanceDiamond: Long = 0, // 同 balanceU，过渡兼容
    val balanceWelfare: Long = 0,
    val balancePaid: Long = 0,
    val todayWelfareLeft: Long = 10,
    val todayWelfareCap: Long = 10,
) {
    fun uBalance(): Long = when {
        balanceU > 0 -> balanceU
        balanceDiamond > 0 -> balanceDiamond
        else -> balanceWelfare + balancePaid
    }
}

@Serializable
data class VipPrivilege(
    val code: String = "",
    val label: String = "",
    val icon: String = "",
    val minTier: String = "",
    val unlocked: Boolean = false,
)

@Serializable
data class VipStatus(
    val active: Boolean = false,
    val tier: String = "NONE",
    val tierLabel: String = "未开通",
    val expireAt: String? = null,
    val daysLeft: Int = 0,
    val permanent: Boolean = false,
    val giftClaimedTiers: List<String> = emptyList(),
    val privileges: List<VipPrivilege> = emptyList(),
)

@Serializable
data class VipPlan(
    val id: String,
    val tier: String = "",
    val name: String = "",
    val subtitle: String = "",
    val days: Int = 0,
    val priceFen: Int = 0,
    val priceYuan: Int = 0,
    val priceDiamond: Long = 0,
    val priceU: Long = 0,
    val giftU: Long = 0,
    val tag: String = "",
    val recommend: Boolean = false,
    val willGift: Boolean = false,
    val giftHint: String = "",
) {
    fun yuanAmount(): Int = when {
        priceYuan > 0 -> priceYuan
        priceFen > 0 -> priceFen / 100
        else -> (priceU / 10).toInt().coerceAtLeast(0)
    }
}

@Serializable
data class VipPlans(
    val plans: List<VipPlan> = emptyList(),
    val vip: List<VipPlan> = emptyList(),
    val svip: List<VipPlan> = emptyList(),
) {
    fun allPlans(): List<VipPlan> = if (plans.isNotEmpty()) plans else vip + svip
}

@Serializable
data class VipPurchaseRequest(val planId: String, val requestId: String? = null)

@Serializable
data class VipPurchaseResult(
    val status: VipStatus = VipStatus(),
    val balanceDiamond: Long = 0,
    val balanceU: Long = 0,
    val balanceWelfare: Long = 0,
    val balancePaid: Long = 0,
    val welfareDebit: Long = 0,
    val paidDebit: Long = 0,
    val planId: String = "",
    val daysAdded: Int = 0,
    val giftGranted: Boolean = false,
    val giftAmount: Long = 0,
    val action: String = "",
) {
    fun uBalance(): Long = when {
        balanceU > 0 -> balanceU
        else -> balanceDiamond
    }
}

@Serializable
data class VipVisitorItem(
    val userId: String = "",
    val nickname: String = "",
    val avatarUrl: String? = null,
    val visitCount: Int = 0,
    val lastVisitedAt: String = "",
)

@Serializable
data class VipVisitorList(
    val items: List<VipVisitorItem> = emptyList(),
    val hiddenMore: Int = 0,
    val fullAccess: Boolean = false,
)

@Serializable
data class VipVideoAllowed(
    val allowed: Boolean = false,
    val hint: String = "",
)

@Serializable
data class VipPrivacyPrefs(
    val hideOnline: Boolean = false,
    val hidePopularity: Boolean = false,
    val allowViewFans: Boolean = false,
    val quietRead: Boolean = false,
    val active: Boolean = false,
)

@Serializable
data class VipPrivacyUpdateRequest(
    val hideOnline: Boolean? = null,
    val hidePopularity: Boolean? = null,
    val allowViewFans: Boolean? = null,
)

@Serializable
data class GiftSendRequest(
    val roomId: String,
    val giftId: String,
    @EncodeDefault
    val count: Int = 1,
    val receiverMemberId: String? = null,
    val receiverUserId: String? = null,
    val requestId: String,
)

@Serializable
data class GiftSendResult(
    val recordNo: String,
    val balanceU: Long = 0,
    val balanceDiamond: Long = 0,
    val giftName: String = "",
    val giftCount: Int = 0,
    val totalU: Long = 0,
    val totalDiamond: Long = 0,
    val creditedU: Long = 0,
    val receiverUserId: String = "",
    val giftId: String = "",
    val giftCode: String = "",
    val animationUrl: String = "",
) {
    fun uBalance(): Long = if (balanceU > 0) balanceU else balanceDiamond
    fun credited(): Long = if (creditedU > 0) creditedU else 0
    fun totalSpent(): Long = if (totalU > 0) totalU else totalDiamond
}

@Serializable
data class GiftWallAtlas(
    val side: String = "received",
    val stats: GiftWallStats = GiftWallStats(),
    val items: List<GiftWallAtlasItem> = emptyList(),
)

@Serializable
data class GiftWallStats(
    val totalCount: Int = 0,
    val uniqueGifts: Int = 0,
    val totalDiamond: Long = 0,
    val totalU: Long = 0,
)

@Serializable
data class GiftWallAtlasItem(
    val giftId: String = "",
    val giftCode: String = "",
    val name: String = "",
    val priceDiamond: Long = 0,
    val iconUrl: String = "",
    val count: Int = 0,
    val lit: Boolean = false,
    val lastAt: String? = null,
)

/** Mirrors the Go NoticeItem / FeedItem / NoticeList. */
@Serializable
data class NoticeItem(
    val id: String,
    val title: String,
    val content: String = "",
    val noticeType: String = "SYSTEM",
    val publishAt: String? = null,
    val createdAt: String? = null,
    val source: String? = null,
    val eventType: String? = null,
    val actorUserId: String? = null,
    val actorNickname: String? = null,
    val actorAvatarUrl: String? = null,
    val refType: String? = null,
    val refId: String? = null,
    val read: Boolean = true,
)

@Serializable
data class NoticeList(
    val items: List<NoticeItem> = emptyList(),
    val total: Long = 0,
    val page: Int = 1,
    val limit: Int = 20,
)

@Serializable
data class UserNoticeUnreadCount(val count: Long = 0)

/** Mirrors the Go ConversationItem / ConversationList. */
@Serializable
data class ConversationItem(
    val conversationId: String,
    val type: String = "",
    val title: String = "",
    val unreadCount: Int = 0,
    val pinned: Boolean = false,
    val muted: Boolean = false,
    val lastMessageAt: String? = null,
    val otherUserId: String = "",
    val otherNickname: String = "",
    val otherAvatarUrl: String? = null,
    val lastMessage: String = "",
    val imGroupId: String = "",
    val familyId: String = "",
)

@Serializable
data class ConversationList(
    val items: List<ConversationItem> = emptyList(),
    val total: Long = 0,
)

@Serializable
data class ConversationSettingsRequest(
    val pinned: Boolean? = null,
    val muted: Boolean? = null,
)

@Serializable
data class HideConversationResult(
    val success: Boolean = false,
)

@Serializable
data class AvatarPresetItem(
    val id: String,
    val url: String? = null,
    val sortOrder: Int = 0,
)

@Serializable
data class AvatarPresetList(val items: List<AvatarPresetItem> = emptyList())

@Serializable
data class LogoutResult(val revokedSessions: Int = 0)

@Serializable
data class FollowResult(val following: Boolean = false)

@Serializable
data class DirectConversationRequest(val userId: String)

@Serializable
data class DirectConversation(val conversationId: String, val type: String = "")

/** Partial profile update; null fields are omitted (explicitNulls=false). */
@Serializable
data class EditProfileRequest(
    val nickname: String? = null,
    val avatarId: String? = null,
    val avatarMediaId: String? = null,
    val backgroundMediaId: String? = null,
    val bio: String? = null,
    val city: String? = null,
    val gender: String? = null,
    val birthYear: Int? = null,
    val birthday: String? = null,
    val voiceType: String? = null,
    val personaTags: List<String>? = null,
    val onboardingCompleted: Boolean? = null,
)

/** Mirrors the Go user.PhotoItem / PhotoList (形象照片，含"+"添加格调用体). */
@Serializable
data class UserPhotoItem(
    val id: String,
    val url: String? = null,
)

@Serializable
data class UserPhotoList(
    val items: List<UserPhotoItem> = emptyList(),
    val maxCount: Int = 6,
)

@Serializable
data class PhotoAddRequest(val mediaId: String)

@Serializable
data class PhotoDeleteResult(val deleted: Boolean = false)

/** Mirrors the Go chat.MessageItem / MessagePage. */
@Serializable
data class ChatMessage(
    val id: String,
    val senderId: String = "",
    val type: String = "TEXT",
    val content: String = "",
    val contentJson: String = "",
    val createdAt: String? = null,
    val readAt: String? = null,
    val deliveryStatus: String = "",
    val clientMessageId: String = "",
    val externalMessageId: String = "",
    val reactions: List<ChatReactionItem> = emptyList(),
)

@Serializable
data class ChatReactionItem(
    val emoji: String = "",
    val count: Int = 0,
    val reactedByMe: Boolean = false,
)

@Serializable
data class ChatReactionRequest(val emoji: String)

@Serializable
data class ChatReactionResult(
    val reactions: List<ChatReactionItem> = emptyList(),
)

@Serializable
data class ChatMessagePage(
    val items: List<ChatMessage> = emptyList(),
    val hasMore: Boolean = false,
)

@Serializable
data class ChatEditRequest(val text: String, val revision: Long)

@Serializable
data class ChatTextRequest(val text: String)

@Serializable
data class ChatOutboundRequest(
    val type: String = "TEXT",
    val text: String = "",
    val url: String = "",
    val thumbUrl: String = "",
    val durationMs: Int = 0,
    val width: Int = 0,
    val height: Int = 0,
    val sizeBytes: Long = 0,
    val clientMsgId: String = "",
    val targetUserId: String = "",
    val flash: Boolean = false,
)

@Serializable
data class FlashBurnResult(
    val message: ChatMessage = ChatMessage(id = ""),
)

@Serializable
data class ChatOutboundResult(
    val message: ChatMessage,
    val envelopeJson: String = "",
    val peerImUserId: String = "",
    val groupId: String = "",
    val contentJson: String = "",
)

@Serializable
data class ChatDeliveredRequest(
    val clientMsgId: String = "",
    val externalMessageId: String = "",
)

@Serializable
data class OkFlag(val ok: Boolean = true)

@Serializable
data class ConversationReadResult(
    val ok: Boolean = true,
    val quietReadApplied: Boolean = false,
)

@Serializable
data class ChatStickerItem(
    val id: String = "",
    val url: String = "",
    val createdAt: String? = null,
)

@Serializable
data class ChatStickerList(val items: List<ChatStickerItem> = emptyList())

@Serializable
data class ChatStickerAddRequest(val url: String)

@Serializable
data class GomokuInviteRequest(
    val peerUserId: String,
    val conversationId: String = "",
)

@Serializable
data class GomokuMoveRequest(
    val row: Int,
    val col: Int,
)

@Serializable
data class GomokuGame(
    val id: String = "",
    val conversationId: String = "",
    val blackUserId: String = "",
    val whiteUserId: String = "",
    val board: List<String> = emptyList(),
    val turnUserId: String = "",
    val status: String = "",
    val winnerUserId: String? = null,
    val lastRow: Int = -1,
    val lastCol: Int = -1,
    val moveCount: Int = 0,
    val myColor: String = "",
    val updatedAt: String = "",
)

@Serializable
data class GomokuInviteResult(
    val game: GomokuGame = GomokuGame(),
    val inviteText: String = "",
)

@Serializable
data class LittleGoGame(
    val id: String = "",
    val conversationId: String = "",
    val hostUserId: String = "",
    val guestUserId: String = "",
    val blackUserId: String = "",
    val whiteUserId: String = "",
    val board: List<String> = emptyList(),
    val turnUserId: String = "",
    val blackCaptures: Int = 0,
    val whiteCaptures: Int = 0,
    val koRow: Int = -1,
    val koCol: Int = -1,
    val status: String = "",
    val winnerUserId: String? = null,
    val lastRow: Int = -1,
    val lastCol: Int = -1,
    val moveCount: Int = 0,
    val myColor: String = "",
    val updatedAt: String = "",
)

@Serializable
data class LittleGoInviteResult(
    val game: LittleGoGame = LittleGoGame(),
    val inviteText: String = "",
)

@Serializable
data class MinesCellView(
    val revealed: Boolean = false,
    val mine: Boolean = false,
    val flagged: Boolean = false,
    val adjMines: Int = 0,
)

@Serializable
data class MinesGame(
    val id: String = "",
    val conversationId: String = "",
    val hostUserId: String = "",
    val guestUserId: String = "",
    val turnUserId: String = "",
    val status: String = "",
    val winnerUserId: String? = null,
    val grid: List<MinesCellView> = emptyList(),
    val minesLeft: Int = 10,
    val mineTotal: Int = 10,
    val myRole: String = "",
    val updatedAt: String = "",
)

@Serializable
data class MinesInviteResult(
    val game: MinesGame = MinesGame(),
    val inviteText: String = "",
)

@Serializable
data class CardsCard(
    val id: String = "",
    val rank: Int = 0,
    val suit: Int = 0,
)

@Serializable
data class CardsLastPlay(
    val userId: Long = 0,
    val card: CardsCard = CardsCard(),
)

@Serializable
data class CardsGame(
    val id: String = "",
    val conversationId: String = "",
    val hostUserId: String = "",
    val guestUserId: String = "",
    val turnUserId: String = "",
    val status: String = "",
    val winnerUserId: String? = null,
    /** 服务端 WAITING 时可能发 null；用可空避免「服务响应异常」 */
    val myHand: List<CardsCard>? = emptyList(),
    val myHandCount: Int = 0,
    val oppHandCount: Int = 0,
    val lastPlay: CardsLastPlay? = null,
    val updatedAt: String = "",
) {
    fun handOrEmpty(): List<CardsCard> = myHand.orEmpty()
}

@Serializable
data class CardsPlayRequest(val cardId: String)

@Serializable
data class CardsInviteResult(
    val game: CardsGame = CardsGame(),
    val inviteText: String = "",
)

@Serializable
data class FightThrowPoint(
    val x: Double = 0.0,
    val y: Double = 0.0,
)

@Serializable
data class FightLastThrow(
    val throwerUserId: String = "",
    val angleDeg: Double = 0.0,
    val power: Double = 0.0,
    val hitZone: String = "",
    val damage: Int = 0,
    val path: List<FightThrowPoint> = emptyList(),
    val flightMs: Long = 0,
    val thrownAt: String = "",
)

@Serializable
data class FightGame(
    val id: String = "",
    val conversationId: String = "",
    val hostUserId: String = "",
    val guestUserId: String = "",
    val turnUserId: String = "",
    val status: String = "",
    val winnerUserId: String? = null,
    val hostHp: Int = 0,
    val guestHp: Int = 0,
    val round: Int = 0,
    val phase: String = "",
    val aimDeadline: String = "",
    val matchDeadline: String = "",
    val canThrow: Boolean = false,
    val schemaOk: Boolean = true,
    val lastThrow: FightLastThrow? = null,
    val lastHostThrow: FightLastThrow? = null,
    val lastGuestThrow: FightLastThrow? = null,
    val myMoveLocked: Boolean = false,
    val roundDeadline: String = "",
    val updatedAt: String = "",
)

@Serializable
data class FightThrowRequest(
    val angleDeg: Double,
    val power: Double,
)

@Serializable
data class FightInviteResult(
    val game: FightGame = FightGame(),
    val inviteText: String = "",
)

@Serializable
data class PoolGame(
    val id: String = "",
    val conversationId: String = "",
    val hostUserId: String = "",
    val guestUserId: String = "",
    val turnUserId: String = "",
    val status: String = "",
    val winnerUserId: String? = null,
    val mySeat: Int = 0,
    val canShoot: Boolean = false,
    val phase: String = "",
    val liveSeq: Long = 0,
    val aimDx: Double = 0.0,
    val aimDy: Double = 0.0,
    val aimOffsetDeg: Double = 0.0,
    val power: Double = 0.0,
    val spinX: Double = 0.0,
    val spinY: Double = 0.0,
    val shooterUserId: String = "",
    /** 对端正在摆自由球（母球位置为台面归一化坐标）。 */
    val placing: Boolean = false,
    val cueNx: Double = 0.0,
    val cueNy: Double = 0.0,
    val stateJson: String = "",
    val updatedAt: String = "",
)

@Serializable
data class PoolAimRequest(
    val aimDx: Double = 0.0,
    val aimDy: Double = 0.0,
    val aimOffsetDeg: Double = 0.0,
    val power: Double = 0.0,
    val spinX: Double = 0.0,
    val spinY: Double = 0.0,
    /** 仅自由球阶段发送（默认值不序列化，兼容未部署新字段的服务端）。 */
    val placing: Boolean = false,
    val cueNx: Double? = null,
    val cueNy: Double? = null,
)

@Serializable
data class PoolStrikeRequest(
    val aimDx: Double = 0.0,
    val aimDy: Double = 0.0,
    val aimOffsetDeg: Double = 0.0,
    val power: Double = 0.0,
    val spinX: Double = 0.0,
    val spinY: Double = 0.0,
    val stateJson: String = "",
)

@Serializable
data class PoolFrameRequest(
    val stateJson: String = "",
)

@Serializable
data class PoolShotRequest(
    val aimDeg: Double = 0.0,
    val power: Double = 0.0,
    val spinX: Double = 0.0,
    val spinY: Double = 0.0,
    val stateJson: String = "",
)

@Serializable
data class PoolInviteResult(
    val game: PoolGame = PoolGame(),
    val inviteText: String = "",
)

@Serializable
data class DrawGuessStrokePoint(
    val x: Double = 0.0,
    val y: Double = 0.0,
)

@Serializable
data class DrawGuessStroke(
    val seq: Int = 0,
    val color: Int = 0xFF1A237E.toInt(),
    val width: Double = 4.2,
    val points: List<DrawGuessStrokePoint> = emptyList(),
)

@Serializable
data class DrawGuessGame(
    val id: String = "",
    val conversationId: String = "",
    val hostUserId: String = "",
    val guestUserId: String = "",
    val status: String = "",
    val winnerUserId: String? = null,
    val round: Int = 0,
    val drawerUserId: String = "",
    val phase: String = "",
    val word: String = "",
    val pendingGuess: String = "",
    val guessAttempts: Int = 0,
    val maxGuessAttempts: Int = 3,
    val guessed: Boolean = false,
    val hostScore: Int = 0,
    val guestScore: Int = 0,
    val strokes: List<DrawGuessStroke> = emptyList(),
    val canvasEpoch: Int = 0,
    val secondsLeft: Int = 0,
    val revealedWord: String = "",
    val roundDeadline: String = "",
    val updatedAt: String = "",
)

@Serializable
data class DrawGuessStrokesRequest(val strokes: List<DrawGuessStroke>)

@Serializable
data class DrawGuessGuessRequest(val text: String)

@Serializable
data class DrawGuessJudgeRequest(val correct: Boolean)

@Serializable
data class DrawGuessInviteResult(
    val game: DrawGuessGame = DrawGuessGame(),
    val inviteText: String = "",
)

@Serializable
data class ChatDeleteMessagesRequest(val messageIds: List<String>)

@Serializable
data class ChatDeleteMessagesResult(val ok: Boolean = false, val deleted: Long = 0)

/** Mirrors the Go trend.TrendItem / CommentItem. */
@Serializable
data class TrendItem(
    val id: String,
    val userId: String = "",
    val nickname: String = "",
    val avatarUrl: String = "",
    val content: String = "",
    val mediaJson: String = "",
    val city: String = "",
    val likesCount: Int = 0,
    val commentsCount: Int = 0,
    val liked: Boolean = false,
    val following: Boolean = false,
    val createdAt: String? = null,
)

@Serializable
data class TrendList(val items: List<TrendItem> = emptyList())

@Serializable
data class TrendPublishRequest(
    val content: String,
    val mediaJson: String = "",
    val city: String = "",
)

@Serializable
data class TrendDeleted(val deleted: Boolean = false)

@Serializable
data class TrendLikeResult(val liked: Boolean = false, val likesCount: Int = 0)

@Serializable
data class TrendLikerItem(
    val userId: String = "",
    val nickname: String = "",
    val avatarUrl: String? = null,
    val bio: String = "",
)

@Serializable
data class TrendLikerList(val items: List<TrendLikerItem> = emptyList())

@Serializable
data class TrendCommentItem(
    val id: String,
    val userId: String = "",
    val nickname: String = "",
    val avatarUrl: String? = null,
    val content: String = "",
    val createdAt: String? = null,
    val parentId: String? = null,
    val replyToUserId: String? = null,
    val replyToNickname: String? = null,
    val media: TrendCommentMedia? = null,
    val text: String? = null,
    val deleted: Boolean = false,
)

@Serializable
data class TrendCommentMedia(
    val type: String,
    val url: String,
    val durationSeconds: Int = 0,
)

@Serializable
data class TrendCommentRequest(
    val content: String,
    val parentId: String? = null,
    val media: TrendCommentMedia? = null,
)

@Serializable
data class TrendDetail(
    val trend: TrendItem,
    val comments: List<TrendCommentItem> = emptyList(),
)

@Serializable
data class FateQuota(
    val remaining: Int = 0,
    val used: Int = 0,
    val dailyLimit: Int = 10,
    val vipBonus: Int = 0,
    val date: String = "",
    val resetAt: String = "",
    val unlimitedUnlocked: Boolean = false,
    val unlockCost: Long = 5,
)

@Serializable
data class FateUnlockRequest(val requestId: String = java.util.UUID.randomUUID().toString().replace("-", ""))

@Serializable
data class FateUnlockResult(
    val unlimitedUnlocked: Boolean = false,
    val cost: Long = 0,
    val balanceDiamond: Long = 0,
    val date: String = "",
    val remaining: Int = -1,
)

@Serializable
/** peerId 已废弃：服务端真随机；保留字段仅为兼容旧包。 */
data class FateMatchRequest(val peerId: String = "", val gender: String? = null)

@Serializable
data class FateMatchResult(
    val conversationId: String = "",
    val peerId: String = "",
    val remaining: Int = 0,
    val used: Int = 0,
    val dailyLimit: Int = 10,
)

@Serializable
data class FateRecordItem(
    val id: String = "",
    val peerId: String = "",
    val nickname: String = "",
    val avatarUrl: String? = null,
    val conversationId: String = "",
    val matchedAt: String = "",
)

@Serializable
data class FateRecordList(
    val items: List<FateRecordItem> = emptyList(),
)

@Serializable
data class FatePlanetPeer(
    val id: String = "",
    val nickname: String = "",
    val avatarUrl: String? = null,
    val age: Int? = null,
    val city: String? = null,
    val gender: String? = null,
)

@Serializable
data class FatePlanetPreview(
    val items: List<FatePlanetPeer> = emptyList(),
    val total: Int = 0,
    val limit: Int = 20,
    val selfAge: Int? = null,
)

@Serializable
data class TopicAggItem(val name: String, val count: Int = 0)

@Serializable
data class TopicAggList(val items: List<TopicAggItem> = emptyList())

@Serializable
data class TopicInfo(
    val name: String,
    val description: String = "",
    val trendCount: Long = 0,
)

@Serializable
data class BackpackItem(
    val id: String,
    val name: String = "",
    val type: String = "",
    val rarity: String = "NORMAL",
    val iconUrl: String = "",
    val quantity: Int = 1,
    val worn: Boolean = false,
    val expiresAt: String? = null,
)

@Serializable
data class BackpackList(val items: List<BackpackItem> = emptyList())

@Serializable
data class DiamondLedgerList(val items: List<DiamondLedgerItem> = emptyList())

@Serializable
data class DiamondLedgerItem(
    val id: String = "",
    val title: String = "",
    val delta: Long = 0,
    val balanceAfter: Long = 0,
    val bizType: String = "",
    val createdAt: String = "",
)

@Serializable
data class DressCatalogItem(
    val id: String,
    val name: String = "",
    val type: String = "",
    val rarity: String = "NORMAL",
    val iconUrl: String = "",
    val priceDiamond: Long = 0,
)

@Serializable
data class DressCatalogList(val items: List<DressCatalogItem> = emptyList())

@Serializable
data class BuyDressRequest(
    val requestId: String? = null,
    val itemId: String = "",
    val name: String = "",
)

@Serializable
data class BuyDressResult(
    val itemId: String = "",
    val name: String = "",
    val priceDiamond: Long = 0,
    val balanceDiamond: Long = 0,
)


@Serializable
data class MallConnectorParams(
    val entryUrl: String = "",
    val shelfShopId: String = "",
    /** 打开原语：NATIVE_SHELF|SHELL_WEBVIEW|PLAIN_WEBVIEW|SYSTEM_BROWSER|NONE（服务端归一化） */
    val openIn: String = "",
    /** none | mall_wallet */
    val jsBridge: String = "",
    /** 非空则店壳展示提示条（演示/活动等，由后端下发） */
    val bannerText: String = "",
    /** 封面渐变辅色；空则客户端由 themeColor 推算 */
    val accentColor: String = "",
)

@Serializable
data class MallConnector(
    val type: String = "",
    val params: MallConnectorParams = MallConnectorParams(),
)

@Serializable
data class MallShopDescriptor(
    val schemaVersion: Int = 1,
    val id: String = "",
    val code: String = "",
    val kind: String = "",
    val name: String = "",
    val slogan: String = "",
    val logoUrl: String = "",
    val coverUrl: String = "",
    val categoryTags: List<String> = emptyList(),
    val badge: String = "",
    val themeColor: String = "#C77BFF",
    val status: String = "",
    val sortOrder: Int = 0,
    val collectMode: String = "",
    val collectLabel: String = "",
    val connector: MallConnector = MallConnector(),
)

@Serializable
data class MallHubTab(
    val key: String = "",
    val title: String = "",
)

@Serializable
data class MallHubSection(
    val key: String = "",
    val title: String = "",
    val shops: List<MallShopDescriptor> = emptyList(),
)

@Serializable
data class MallHubResponse(
    val schemaVersion: Int = 1,
    val tabs: List<MallHubTab> = emptyList(),
    val shops: List<MallShopDescriptor> = emptyList(),
    /** @deprecated schemaVersion≥3 以 tabs+shops 为准；保留给旧包络兼容 */
    val sections: List<MallHubSection> = emptyList(),
) {
    fun resolvedShops(): List<MallShopDescriptor> =
        if (shops.isNotEmpty()) shops else sections.flatMap { it.shops }

    fun resolvedTabs(): List<MallHubTab> {
        if (tabs.isNotEmpty()) return tabs
        // schemaVersion < 3 fallback: 全部 + 从店铺标签并集推导
        val derived = linkedMapOf<String, Unit>()
        resolvedShops().forEach { shop ->
            shop.categoryTags.forEach { tag ->
                val t = tag.trim()
                if (t.isNotEmpty()) derived[t] = Unit
            }
        }
        return buildList {
            add(MallHubTab(key = "__all__", title = "全部"))
            derived.keys.forEach { add(MallHubTab(key = it, title = it)) }
        }
    }
}

@Serializable
data class MallMerchantApplyRequest(
    val brandName: String,
    val contactName: String,
    val contactPhone: String,
    val category: String = "",
    val city: String = "",
    val collectPref: String = "UNSURE",
    val remark: String = "",
)

@Serializable
data class MallMerchantApplyResult(
    val id: String = "",
    val status: String = "",
)

@Serializable
data class MallProductItem(
    val id: String = "",
    val sku: String = "",
    val title: String = "",
    val subtitle: String = "",
    val iconUrl: String = "",
    val priceU: Long = 0,
    val priceDiamond: Long = 0,
    val sold: Int = 0,
    val stock: Int = 0,
    val soldOut: Boolean = false,
    val shopId: String = "",
    val description: String = "",
) {
    fun uPrice(): Long = if (priceU > 0) priceU else priceDiamond
    fun isSoldOut(): Boolean = soldOut || stock <= 0
}

@Serializable
data class MallShelf(
    val shop: MallShopDescriptor = MallShopDescriptor(),
    /** true：仅充值 U币（周边商家实物）；false：福利优先 + 充值 */
    val paidOnly: Boolean = false,
    val payHint: String = "",
    val items: List<MallProductItem> = emptyList(),
)

@Serializable
data class MallProductDetail(
    val id: String = "",
    val title: String = "",
    val subtitle: String = "",
    val description: String = "",
    val iconUrl: String = "",
    val priceU: Long = 0,
    val sold: Int = 0,
    val stock: Int = 0,
    val soldOut: Boolean = false,
    val shopId: String = "",
    val shopName: String = "",
    val shopKind: String = "",
    val paidOnly: Boolean = false,
    val payHint: String = "",
)

@Serializable
data class MallMyApply(
    val id: String = "",
    val brandName: String = "",
    val category: String = "",
    val status: String = "",
    val statusLabel: String = "",
    val rejectReason: String = "",
    val shopId: String = "",
    val createdAt: String = "",
    val reviewedAt: String = "",
)

@Serializable
data class MallMyApplyList(val items: List<MallMyApply> = emptyList())

@Serializable
data class MallAddressList(val items: List<MallAddress> = emptyList())

@Serializable
data class MallCatalog(val items: List<MallProductItem> = emptyList())

@Serializable
data class MallBuyRequest(
    val requestId: String? = null,
    val productId: String,
    val payWith: String,
    /** 数量（1-10）；金额由服务端按商品价计算，客户端不传金额 */
    val qty: Int = 1,
    val addressId: String? = null,
)

@Serializable
data class MallBuyResult(
    val orderId: String = "",
    val orderNo: String = "",
    val productId: String = "",
    val title: String = "",
    val qty: Int = 1,
    val payCurrency: String = "",
    val amount: Long = 0,
    val welfareDebit: Long = 0,
    val paidDebit: Long = 0,
    val shopId: String = "",
    val shopName: String = "",
    val shopKind: String = "",
    val status: String = "",
    val statusLabel: String = "",
    val balanceU: Long = 0,
    val balanceDiamond: Long = 0,
    val balanceWelfare: Long = 0,
    val balancePaid: Long = 0,
    val replayed: Boolean = false,
) {
    fun uBalance(): Long = if (balanceU > 0) balanceU else balanceDiamond
}

@Serializable
data class MallOrderItem(
    val id: String = "",
    val orderNo: String = "",
    val productId: String = "",
    val title: String = "",
    val iconUrl: String = "",
    val qty: Int = 1,
    val payCurrency: String = "",
    val amount: Long = 0,
    val welfareDebit: Long = 0,
    val paidDebit: Long = 0,
    val status: String = "",
    val statusLabel: String = "",
    val shopId: String = "",
    val shopName: String = "",
    val shopKind: String = "",
    val isOfficial: Boolean = false,
    val receiverName: String = "",
    val receiverPhone: String = "",
    val receiverRegion: String = "",
    val receiverDetail: String = "",
    val refundReason: String = "",
    val shippedAt: String = "",
    val refundedAt: String = "",
    val createdAt: String = "",
)

@Serializable
data class MallOrderList(val items: List<MallOrderItem> = emptyList())

@Serializable
data class MallAddress(
    val id: String = "",
    val name: String = "",
    val phone: String = "",
    val region: String = "",
    val detail: String = "",
    val isDefault: Boolean = false,
) {
    fun oneLine(): String = listOf(region, detail).filter { it.isNotBlank() }.joinToString(" ")
}

@Serializable
data class WearResult(val worn: Boolean = false)

@Serializable
data class MarkAllReadResult(val cleared: Int = 0)

@Serializable
data class RoomVisitRequest(val roomId: String)

@Serializable
data class VisitRecorded(val recorded: Boolean = false)

@Serializable
data class LastRoomItem(
    val roomId: String,
    val title: String = "",
    val coverUrl: String = "",
    val category: String = "",
)

@Serializable
data class LastRoomEnvelope(val room: LastRoomItem? = null)

@Serializable
data class RoomVisitItem(
    val roomId: String,
    val title: String = "",
    val coverUrl: String = "",
    val category: String = "",
    val open: Boolean = false,
)

@Serializable
data class RoomVisitList(val items: List<RoomVisitItem> = emptyList())

@Serializable
data class FollowUserItem(
    val id: Long,
    val nickname: String = "",
    val avatarUrl: String? = null,
    val bio: String? = null,
)

@Serializable
data class SocialFriendItem(
    val id: String,
    val nickname: String = "",
    val avatarUrl: String? = null,
    val bio: String? = null,
    val friendsSince: String = "",
    val isFriend: Boolean = true,
)

@Serializable
data class SocialFriendsList(
    val items: List<SocialFriendItem> = emptyList(),
    val total: Int = 0,
)

@Serializable
data class SocialRelationView(
    val userId: String = "",
    val isFollowing: Boolean = false,
    val isFollower: Boolean = false,
    val isFriend: Boolean = false,
    val friendsSince: String? = null,
)

@Serializable
data class UpdateLocationRequest(
    val latitude: Double,
    val longitude: Double,
    val cityHint: String? = null,
)

@Serializable
data class LocationResult(
    val province: String? = null,
    val city: String? = null,
    val district: String? = null,
    val adcode: String? = null,
    val regionResolved: Boolean = false,
)

@Serializable
data class CityProvinceItem(
    val province: String = "",
    val cities: List<String> = emptyList(),
)

@Serializable
data class CityCatalog(
    val hot: List<String> = emptyList(),
    val provinces: List<CityProvinceItem> = emptyList(),
)

@Serializable
data class DiscoverUserItem(
    val id: String,
    val publicId: String? = null,
    val nickname: String = "",
    val avatarUrl: String? = null,
    val bio: String? = null,
    val city: String? = null,
    val gender: String? = null,
    val age: Int? = null,
    val interests: List<String> = emptyList(),
    val online: Boolean = false,
    val isFollowing: Boolean = false,
)

@Serializable
data class DiscoverUserList(
    val items: List<DiscoverUserItem> = emptyList(),
    val page: Int = 1,
    val pageSize: Int = 20,
    val total: Long = 0,
    val hasMore: Boolean = false,
)

@Serializable
data class BlockUserItem(
    val id: Long,
    val nickname: String = "",
    val avatarUrl: String? = null,
    val createdAt: String? = null,
)

@Serializable
data class BlockResult(val blocked: Boolean = false)

@Serializable
data class MediaUploadItem(
    val id: String,
    val url: String = "",
    val mime: String = "",
    val auditStatus: String = "",
    val auditReason: String = "",
)

@Serializable
data class MediaAuditStatus(
    val mediaId: String = "",
    val status: String = "",
    val reason: String? = null,
    val url: String = "",
    val kind: String = "",
)


/** Mirrors the Go user.PublicProfile (subset used by the app). */
@Serializable
data class PublicProfile(
    val id: String,
    val publicId: String? = null,
    val nickname: String = "",
    val avatarUrl: String? = null,
    /** 主页大背景；未上传时为 null，客户端用默认图，禁止回落头像。 */
    val backgroundUrl: String? = null,
    val bio: String? = null,
    val city: String? = null,
    val region: String? = null,
    val gender: String? = null,
    val birthYear: Int? = null,
    val birthday: String? = null,
    val voiceType: String? = null,
    val personaTags: List<String> = emptyList(),
    val interests: List<String> = emptyList(),
    val photos: List<UserPhotoItem> = emptyList(),
    val followersCount: Int = 0,
    val followingCount: Int = 0,
    val isFollowing: Boolean = false,
    /** 我是否已拉黑该用户（主页省略号切换「移除黑名单」）。 */
    val blockedByMe: Boolean = false,
    /** 注册未满三个月为 true。 */
    val isNewbie: Boolean = false,
    /** 尊贵标识：仅未过期会员为 true。 */
    val vipActive: Boolean = false,
    val vipTier: String = "NONE",
    /** 真实前台在线（Redis 心跳）；含 VIP 在线隐身。 */
    val online: Boolean = false,
    /** 人气档位；对方隐藏人气时为 0。 */
    val popularityLevel: Int = 0,
    /** 当前访客是否可打开对方关注/粉丝列表。 */
    val fansListVisible: Boolean = false,
)

@Serializable
data class SocialBadgeSummary(
    val visitorCount: Int = 0,
    val newVisitors: Int = 0,
    val newFans: Int = 0,
)

@Serializable
data class SocialBadgeReadResult(
    val ok: Boolean = false,
)

@Serializable
data class ChangePasswordRequest(
    val oldPassword: String,
    val newPassword: String,
)

@Serializable
data class ChangePasswordResult(val ok: Boolean = false)

@Serializable
data class RechargePackageItem(
    val id: String,
    val code: String = "",
    val name: String = "",
    val priceFen: Int = 0,
    val paidPoints: Int = 0,
    val giftPoints: Int = 0,
    val description: String = "",
)

@Serializable
data class RechargePackageList(val items: List<RechargePackageItem> = emptyList())

@Serializable
data class RechargeOrderItem(
    val orderNo: String,
    val productName: String = "",
    val amountFen: Int = 0,
    val paidCoins: Int = 0,
    val bonusCoins: Int = 0,
    val status: String = "",
    val createdAt: String? = null,
)

@Serializable
data class RechargeOrderList(val items: List<RechargeOrderItem> = emptyList())

@Serializable
data class WechatAppPayRequest(val packageId: String, val requestId: String? = null)

@Serializable
data class VipWechatPayRequest(val planId: String, val requestId: String? = null)

@Serializable
data class WechatOrderStatus(val orderNo: String, val status: String)

@Serializable
data class WechatAppPayParams(
    val orderNo: String = "",
    val appId: String = "",
    val partnerId: String = "",
    val prepayId: String = "",
    val packageValue: String = "",
    val nonceStr: String = "",
    val timestamp: String = "",
    val sign: String = "",
)

/** Mirrors the Go home.BannerItem; imageKey resolves to a bundled asset. */
@Serializable
data class HomeBannerItem(
    val id: String,
    val slot: String = "",
    val title: String = "",
    val subtitle: String = "",
    val imageKey: String = "",
    val action: String = "none",
    val actionValue: String = "",
)

@Serializable
data class HomeBannerList(val items: List<HomeBannerItem> = emptyList())

/** Mirrors the Go gift.RecentGiftItem (home gift banner feed). */
@Serializable
data class RecentGiftItem(
    val recordNo: String = "",
    val roomId: String = "",
    val roomTitle: String = "",
    val senderNickname: String = "",
    val giftName: String = "",
    val giftCount: Int = 0,
    val createdAt: String? = null,
    val joinable: Boolean = false,
)

@Serializable
data class RecentGiftList(val items: List<RecentGiftItem> = emptyList())

/** Mirrors the Go MemberFlagsSnapshot. */
@Serializable
data class PartyMemberFlags(
    val roomId: String,
    val roomStatus: String = "",
    val memberId: String,
    val handRaised: Boolean = false,
    val roomMuted: Boolean = false,
    val memberStatus: String = "",
    val revision: Int = 0,
)

/** Mirrors the Go RoomSessionSnapshot; every identifier stays a decimal string. */
@Serializable
data class PartyRoomSession(
    val roomId: String,
    val rtcRoomKey: String = "",
    val role: String = "",
    val memberId: String = "",
    val memberStatus: String = "",
    val roomStatus: String = "",
    val revision: Int = 0,
    val joinedAt: String? = null,
)

@Serializable
data class CsMessageItem(
    val id: String = "",
    val role: String = "",
    val content: String = "",
    val category: String = "",
    val createdAt: String? = null,
)

@Serializable
data class CsMessageList(
    val items: List<CsMessageItem> = emptyList(),
    val online: Boolean = true,
    val notice: String = "",
)

@Serializable
data class CsSendRequest(
    val content: String,
    val guestId: String? = null,
    val skipAgent: Boolean = false,
)

@Serializable
data class CsPersistAgentRequest(
    val content: String,
    val guestId: String? = null,
)

@Serializable
data class CsSendResult(
    val userMessage: CsMessageItem,
    val agentMessage: CsMessageItem,
    val online: Boolean = true,
)

// ---- 掼蛋 2v2 + 匹配 ----
@Serializable
data class MatchQueueRequest(
    @EncodeDefault val gameType: String = "GUANDAN",
    @EncodeDefault val mode: String = "SOLO",
    @EncodeDefault val partyId: String = "",
)

@Serializable
data class MatchGameTypeRequest(@EncodeDefault val gameType: String = "GUANDAN")

@Serializable
data class MatchReadyRequest(@EncodeDefault val ready: Boolean = true)

/** IDLE | QUEUED | IN_GAME | IN_ROOM | IN_PARTY；断线重连统一入口。 */
@Serializable
data class MatchStatus(
    val status: String = "IDLE",
    val ticketId: String? = null,
    val gameType: String = "GUANDAN",
    val mode: String = "",
    val gameId: String? = null,
    val roomId: String? = null,
    val partyId: String? = null,
    val queuedSeconds: Int = 0,
    val timeoutSeconds: Int = 120,
)

@Serializable
data class MatchPartyMember(
    val userId: String = "",
    val nickname: String = "",
    val status: String = "",
    val ready: Boolean = false,
    val isLeader: Boolean = false,
    val isMe: Boolean = false,
)

@Serializable
data class MatchParty(
    val id: String = "",
    val gameType: String = "GUANDAN",
    val leaderUserId: String = "",
    val status: String = "",
    val gameId: String? = null,
    val members: List<MatchPartyMember> = emptyList(),
    val inviteText: String = "",
)

@Serializable
data class MatchRoomSeat(
    val seat: Int = 0,
    val team: Int = 0,
    val userId: String? = null,
    val nickname: String = "",
    val ready: Boolean = false,
    val isMe: Boolean = false,
    val isHost: Boolean = false,
)

@Serializable
data class MatchRoom(
    val id: String = "",
    val code: String = "",
    val gameType: String = "GUANDAN",
    val hostUserId: String = "",
    val status: String = "",
    val gameId: String? = null,
    val seats: List<MatchRoomSeat> = emptyList(),
    val inviteText: String = "",
)

/** suit: S/H/C/D/J；rank 2..14（A=14），小王 16，大王 17。 */
@Serializable
data class GuandanCard(
    val id: String = "",
    val suit: String = "",
    val rank: Int = 0,
    val deck: Int = 0,
)

@Serializable
data class GuandanCombo(
    val type: String = "",
    val size: Int = 0,
    val key: Int = 0,
    val label: String = "",
)

@Serializable
data class GuandanPlay(
    val seat: Int = 0,
    val pass: Boolean = false,
    val cards: List<GuandanCard>? = emptyList(),
    val combo: GuandanCombo? = null,
    val auto: Boolean = false,
)

@Serializable
data class GuandanTribute(
    val from: Int = 0,
    val to: Int = 0,
    val card: GuandanCard = GuandanCard(),
    @SerialName("return") val isReturn: Boolean = false,
)

@Serializable
data class GuandanHandResult(
    val round: Int = 0,
    val level: Int = 2,
    val finishOrder: List<Int> = emptyList(),
    val winnerTeam: Int = 0,
    val upgrade: Int = 0,
    val teamLevels: List<Int> = listOf(2, 2),
    val resisted: Boolean = false,
)

@Serializable
data class GuandanSeat(
    val seat: Int = 0,
    val seatName: String = "",
    val team: Int = 0,
    val userId: String = "",
    val nickname: String = "",
    val avatarUrl: String = "",
    val handCount: Int = 0,
    val ready: Boolean = false,
    val finishRank: Int = 0,
    val isMe: Boolean = false,
    /** 托管中（机器人代打）。 */
    val hosted: Boolean = false,
    /** 练习机器人席位。 */
    val bot: Boolean = false,
)

/** 服务端视角快照：手牌仅自己；他人仅张数。状态 READY|PLAYING|SETTLING|FINISHED。 */
@Serializable
data class GuandanGame(
    val id: String = "",
    val status: String = "",
    val round: Int = 0,
    val level: Int = 2,
    val levelLabel: String = "2",
    val teamLevels: List<Int> = listOf(2, 2),
    val mySeat: Int = 0,
    val myTeam: Int = 0,
    val turnSeat: Int = -1,
    val myTurn: Boolean = false,
    val canPass: Boolean = false,
    val myHosted: Boolean = false,
    /** 连续超时次数；达到 2 次服务端自动托管。 */
    val myTimeouts: Int = 0,
    val deadlineAt: String? = null,
    val seats: List<GuandanSeat> = emptyList(),
    val myHand: List<GuandanCard>? = emptyList(),
    val lastPlay: GuandanPlay? = null,
    val trick: List<GuandanPlay?>? = emptyList(),
    val tributes: List<GuandanTribute>? = emptyList(),
    val lastHand: GuandanHandResult? = null,
    val winnerTeam: Int? = null,
    val resignedSeat: Int? = null,
    val updatedAt: String = "",
)

@Serializable
data class GuandanPlayRequest(val cardIds: List<String>)

@Serializable
data class GuandanHostingRequest(@EncodeDefault val on: Boolean = true)
