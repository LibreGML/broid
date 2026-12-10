package admin

import (
	"github.com/gin-gonic/gin"
)

// 文件 ugb-server/internal/admin/register.go — 路由总注册。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/admin/register.go
// 搜: 管理台 后台 运营 审核 封禁 调账 AppendAudit CurrentAdmin need mfa MFA_NOT_SETUP ADMIN_MFA_ENCRYPTION_KEY 审计 Register /api/ugb/admin /api/ugb/integrations/cos/image-audit/callback/:secret
// API: /api/ugb/admin /api/ugb/integrations/cos/image-audit/callback/:secret
// ERR: （本文件无直接 response.Error/Failure 码）
// Register 注册本域 HTTP 路由（≈ Spring 注册 Controller 映射）。
// 路由：/api/ugb/admin、/api/ugb/integrations/cos/image-audit/callback/:secret。
// 排查：路径 404 → 是否调用了本函数；401 → 是否挂了 authMiddleware。
func Register(router *gin.Engine, svc *Service, opts RegisterOptions) {
	if opts.Metrics == nil {
		opts.Metrics = noopMediaAuditMetrics{}
	}
	guard := authGuard{svc: svc, secret: opts.JWTSecret, enabled: opts.Enabled}
	// 登录与 TOTP 防重放必须共用同一个 limiter：
	// 分两个实例的话，handler 记的失败和 service 占的码各算各的，
	// 锁定与防重放都会失效一半。
	limiter := newAdminAuthGuard(opts.Redis, opts.RedisPrefix)
	svc.guard = limiter
	h := &handler{svc: svc, opts: opts, guard: limiter}

	pub := router.Group("/api/ugb/admin")
	pub.POST("/auth/login", h.login)
	pub.POST("/content/audits/callback", h.contentAuditCallback)

	// Tencent CI ReviewImage callback (path secret). Proxied under /ugb-api.
	router.POST("/api/ugb/integrations/cos/image-audit/callback/:secret", h.cosImageAuditCallback)

	// 资金写接口清单（#73/#72）：以下 7 处全部经过 moneygate.go 的唯一闸门。
	// finance 权限由这里的 requirePerm("finance") 保证，「已绑 MFA + 服务端
	// 二次校验（password/mfaCode）」在 handler 内由 h.moneyGate 完成：
	//   1. POST  /users/:id/wallet-adjust        → wallet-adjust:<幂等键>
	//   2. PUT   /vip/plans/:id                  → vip-plan:<id>:<version>（仅价格/赠币变动时）
	//   3. POST  /finance/orders/:orderNo/close   → finance-order-close:<订单号>
	//   4. POST  /mall/orders/:id/refund         → mall-refund:<订单 id>（在 registerMall）
	//   5. POST  /mall/payables/settle           → mall-payables-settle:<shopId>（在 registerMall）
	//   6. PATCH /finance/welfare-pool           → welfare-pool
	//   7. POST  /finance/orders/:orderNo/refund-mark → finance-order-refund-mark:<订单号>
	// 新增资金写接口必须同时挂闸门：否则就是一条没有二次校验的动钱路径。
	authed := router.Group("/api/ugb/admin")
	authed.Use(guard.middleware())

	authed.GET("/auth/me", h.me)
	authed.POST("/auth/password", h.changePassword)
	authed.POST("/auth/mfa/setup", h.mfaSetup)
	authed.POST("/auth/mfa/enable", h.mfaEnable)
	authed.POST("/auth/mfa/disable", requireSuperAdmin(), h.mfaDisable)

	authed.GET("/dashboard", h.dashboard)

	registerMall(authed, h)

	authed.GET("/users", h.listUsers)
	authed.GET("/users/:id", h.getUser)
	authed.PATCH("/users/:id", requirePerm("write"), h.patchUser)
	authed.POST("/users/:id/ban", requirePerm("write"), h.banUser)
	authed.POST("/users/:id/unban", requirePerm("write"), h.unbanUser)
	authed.POST("/users/:id/mute", requirePerm("write"), h.muteUser)
	authed.POST("/users/:id/unmute", requirePerm("write"), h.unmuteUser)
	// 资金写 #1：调账。h.moneyGate("wallet-adjust:<幂等键>")。
	authed.POST("/users/:id/wallet-adjust", requirePerm("finance"), h.walletAdjust)
	authed.GET("/users/:id/sessions", requirePerm("read"), h.listUserSessions)
	authed.POST("/users/:id/sessions/revoke-all", requirePerm("write"), h.revokeAllUserSessions)
	authed.POST("/users/:id/sessions/:sid/revoke", requirePerm("write"), h.revokeUserSession)
	authed.GET("/users/:id/password", requirePerm("read"), h.getUserPassword)
	authed.POST("/users/:id/password/reset", requirePerm("write"), h.resetUserPassword)
	authed.POST("/users/:id/password/clear", requirePerm("write"), h.clearUserPassword)
	// 域锁列表随用户详情返回；侧栏独立页已下线，仅保留解锁。
	authed.DELETE("/users/domain-locks", requirePerm("write"), h.unlockDomainLock)

	authed.GET("/finance/ledgers", requirePerm("read"), h.financeLedgers)
	authed.GET("/finance/ledgers/export", requirePerm("finance"), h.exportFinanceLedgers)
	authed.GET("/finance/orders", requirePerm("read"), h.financeOrders)
	// 资金写 #3：关单。h.moneyGate("finance-order-close:<订单号>")。
	authed.POST("/finance/orders/:orderNo/close", requirePerm("finance"), h.closeFinanceOrder)
	// 资金写 #7：标记现金会员单已退款。h.moneyGate("finance-order-refund-mark:<订单号>")。
	authed.POST("/finance/orders/:orderNo/refund-mark", requirePerm("finance"), h.markOrderRefund)
	authed.GET("/finance/welfare-pool", requirePerm("finance"), h.financeWelfarePool)
	// 资金写 #6：福利池冻结额。h.moneyGate("welfare-pool")。
	authed.PATCH("/finance/welfare-pool", requireSuperAdmin(), requirePerm("finance"), h.patchWelfarePool)
	authed.GET("/finance/dashboard", requirePerm("read"), h.dashboard)

	authed.GET("/vip/members", requirePerm("read"), h.vipMembers)
	authed.POST("/vip/members/grant", requirePerm("write"), h.grantVipMember)
	authed.POST("/vip/members/revoke", requirePerm("write"), h.revokeVipMember)
	authed.GET("/vip/orders", requirePerm("read"), h.listVipOrders)
	authed.GET("/vip/gift-claims", requirePerm("read"), h.listVipGiftClaims)
	authed.GET("/vip/privacy", requirePerm("read"), h.listVipPrivacy)
	authed.PUT("/vip/privacy", requirePerm("write"), h.patchVipPrivacy)
	// 会员定价：价格与赠币都是资金参数（gift_u 会按每笔购买进用户付费池），
	// 因此改价需要 finance 权限 + 服务端二次校验，不能只凭 write（含客服/运营）就改（#73）。
	// 资金写 #2：改价。h.moneyGate("vip-plan:<id>:<version>")，仅价格/赠币变动时。
	// APP 端每次都读最新（不缓存）。
	authed.GET("/vip/plans", requirePerm("read"), h.listVipPlans)
	authed.PUT("/vip/plans/:id", requirePerm("finance"), h.updateVipPlan)

	authed.GET("/content/audits", requirePerm("read"), h.listMediaAudits)
	authed.POST("/content/audits/enqueue", requirePerm("write"), h.enqueueContentAudit)
	authed.POST("/content/audits/:id/decide", requirePerm("write"), h.decideMediaAudit)
	authed.GET("/content/avatars", requirePerm("read"), h.listContentAvatars)
	authed.POST("/content/avatars/:id/reject", requirePerm("write"), h.rejectContentAvatar)
	authed.GET("/content/photos", requirePerm("read"), h.listContentPhotos)
	authed.POST("/content/photos/:id/reject", requirePerm("write"), h.rejectContentPhoto)
	authed.GET("/content/media", requirePerm("read"), h.listContentMedia)
	authed.POST("/content/media/:id/quarantine", requirePerm("write"), h.quarantineContentMedia)
	authed.GET("/content/comments", requirePerm("read"), h.listContentComments)
	authed.POST("/content/comments/:id/delete", requirePerm("write"), h.deleteContentComment)
	authed.GET("/content/topics", requirePerm("read"), h.listContentTopics)
	authed.POST("/content/topics", requirePerm("write"), h.createContentTopic)
	authed.PATCH("/content/topics/:id", requirePerm("write"), h.patchContentTopic)
	authed.GET("/content/backgrounds", requirePerm("read"), h.listContentBackgrounds)
	authed.GET("/content/trends", requirePerm("read"), h.listTrends)
	authed.POST("/content/trends/:id/delete", requirePerm("write"), h.deleteTrend)

	authed.GET("/moderation/reports", requirePerm("read"), h.listReports)
	authed.POST("/moderation/reports/:id/close", requirePerm("write"), h.closeReport)

	authed.GET("/ops/notices", requirePerm("read"), h.listNotices)
	authed.POST("/ops/notices", requirePerm("write"), h.createNotice)
	authed.PATCH("/ops/notices/:id", requirePerm("write"), h.patchNotice)
	authed.GET("/ops/banners", requirePerm("read"), h.listOpsBanners)
	authed.POST("/ops/banners", requirePerm("write"), h.createOpsBanner)
	authed.PATCH("/ops/banners/:id", requirePerm("write"), h.patchOpsBanner)
	authed.GET("/ops/user-notices", requirePerm("read"), h.listOpsUserNotices)
	authed.GET("/ops/splash", requirePerm("read"), h.splashConfig)

	authed.GET("/party/rooms", requirePerm("read"), h.listPartyRooms)
	authed.POST("/party/rooms/:id/close", requirePerm("write"), h.closePartyRoom)
	authed.POST("/party/rooms/:id/ban", requirePerm("write"), h.banPartyRoom)
	authed.GET("/party/categories", requirePerm("read"), h.listPartyCategories)
	authed.PATCH("/party/categories/:id", requirePerm("write"), h.patchPartyCategory)
	authed.GET("/party/rooms/:id/members", requirePerm("read"), h.listPartyRoomMembers)
	authed.POST("/party/rooms/:id/members/:userId/kick", requirePerm("write"), h.kickPartyRoomMember)
	authed.GET("/party/rooms/:id/seats", requirePerm("read"), h.listPartyRoomSeats)
	authed.POST("/party/rooms/:id/seats/:seatNo/force-off", requirePerm("write"), h.forceOffPartySeat)
	authed.GET("/party/audits", requirePerm("read"), h.listPartyAudits)
	authed.GET("/party/members", requirePerm("read"), h.listPartyMembersAll)
	authed.GET("/party/seats", requirePerm("read"), h.listPartySeatsAll)

	authed.GET("/cs/config", requirePerm("cs"), h.getCSConfig)
	authed.PUT("/cs/config", requirePerm("cs"), h.putCSConfig)
	authed.GET("/cs/threads", requirePerm("cs"), h.listCSThreads)
	authed.GET("/cs/threads/:key/messages", requirePerm("cs"), h.csThreadMessages)
	authed.POST("/cs/threads/:key/reply", requirePerm("cs"), h.csThreadReply)
	authed.POST("/cs/threads/:key/close", requirePerm("cs"), h.csThreadClose)

	authed.GET("/gift/catalog", requirePerm("read"), h.giftCatalog)
	authed.PATCH("/gift/catalog/:id", requirePerm("write"), h.patchGiftCatalog)
	authed.POST("/gift/catalog", requirePerm("write"), h.createGiftCatalog)
	authed.GET("/gift/records", requirePerm("read"), h.giftRecords)
	authed.GET("/items", requirePerm("read"), h.listItems)
	authed.PATCH("/items/:id", requirePerm("write"), h.patchItem)
	authed.GET("/user-items", requirePerm("read"), h.listUserItems)
	authed.POST("/user-items/grant", requirePerm("write"), h.grantUserItem)

	authed.GET("/social/fate", requirePerm("read"), h.listSocialFate)

	authed.GET("/im/conversations", requirePerm("read"), h.listIMConversations)
	authed.GET("/im/conversations/:id/messages", requirePerm("read"), h.listIMConversationMessages)
	authed.GET("/im/messages", requirePerm("read"), h.listIMMessagesRecent)
	authed.GET("/im/stickers", requirePerm("read"), h.listStickers)
	authed.DELETE("/im/stickers/:id", requirePerm("write"), h.deleteSticker)
	authed.GET("/im/tim-ops", requirePerm("read"), h.timOpsHealth)

	authed.GET("/games/sessions", requirePerm("read"), h.listGameSessions)
	authed.POST("/games/:kind/:id/force-end", requirePerm("write"), h.forceEndGame)

	authed.GET("/system/audits", requirePerm("read"), h.listAdminAudits)
	authed.GET("/system/admins", requirePerm("staff"), h.listAdmins)
	authed.POST("/system/admins", requirePerm("staff"), h.createAdmin)
	authed.PATCH("/system/admins/:id", requirePerm("staff"), h.patchSystemAdmin)
	authed.POST("/system/admins/:id/reset-password", requirePerm("staff"), h.resetSystemAdminPassword)
	authed.GET("/system/roles", requirePerm("staff"), h.listSystemRoles)
	authed.GET("/system/dict", requirePerm("read"), h.listSystemDict)
	authed.GET("/system/dict/:key", requirePerm("read"), h.getSystemDict)
	authed.PUT("/system/dict/:key", requirePerm("write"), h.putSystemDict)
	authed.GET("/system/risk", requirePerm("read"), h.listSystemRisk)
	authed.GET("/system/sensitive-words", requirePerm("read"), h.listSensitiveWords)
	authed.POST("/system/sensitive-words", requirePerm("write"), h.createSensitiveWord)
	authed.DELETE("/system/sensitive-words/:id", requirePerm("write"), h.deleteSensitiveWord)
	authed.GET("/system/health", h.systemHealth)
}
