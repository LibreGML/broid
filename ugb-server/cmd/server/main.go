// UGB App 主进程：读配置 → MySQL/Redis → 挂各域 Register → 信号优雅退出。
// 【Java对照】Spring Boot main + 手写组装 Bean（无 IoC 容器）。
// 【入口】本文件 main()；各业务在 internal/*/handler.go 的 Register。
// 【排查】启动失败看 schema_guard；路由 404 看是否调用了对应 Register。
//
// Go 对照 Java（速查）：
//
//	package≈Java package；type Foo struct≈class Foo（值类型；*Foo 才像引用）。
//	(T, error) 双返回值：error!=nil 即失败（不抛业务异常）。
//	context.Context=请求上下文；*gin.Context≈Request+Response。
//	Handler≈@RestController；Service≈@Service；json/gorm 标签≈Jackson/JPA。
//	上手指南：ugb-server/docs/JAVA-ONBOARDING.md
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yougeban/ugb-server/internal/admin"
	"github.com/yougeban/ugb-server/internal/auth"
	"github.com/yougeban/ugb-server/internal/cards"
	"github.com/yougeban/ugb-server/internal/chat"
	"github.com/yougeban/ugb-server/internal/config"
	ugbcos "github.com/yougeban/ugb-server/internal/cos"
	"github.com/yougeban/ugb-server/internal/cs"
	"github.com/yougeban/ugb-server/internal/drawguess"
	"github.com/yougeban/ugb-server/internal/fate"
	"github.com/yougeban/ugb-server/internal/fight"
	"github.com/yougeban/ugb-server/internal/geo"
	"github.com/yougeban/ugb-server/internal/gift"
	"github.com/yougeban/ugb-server/internal/gomoku"
	"github.com/yougeban/ugb-server/internal/guandan"
	"github.com/yougeban/ugb-server/internal/home"
	"github.com/yougeban/ugb-server/internal/im"
	"github.com/yougeban/ugb-server/internal/littlego"
	"github.com/yougeban/ugb-server/internal/mall"
	"github.com/yougeban/ugb-server/internal/matchmaking"
	"github.com/yougeban/ugb-server/internal/mine"
	"github.com/yougeban/ugb-server/internal/mines"
	"github.com/yougeban/ugb-server/internal/notice"
	"github.com/yougeban/ugb-server/internal/office"
	"github.com/yougeban/ugb-server/internal/party"
	"github.com/yougeban/ugb-server/internal/pay"
	"github.com/yougeban/ugb-server/internal/pool"
	"github.com/yougeban/ugb-server/internal/presence"
	"github.com/yougeban/ugb-server/internal/relation"
	"github.com/yougeban/ugb-server/internal/risk"
	"github.com/yougeban/ugb-server/internal/schema_guard"
	"github.com/yougeban/ugb-server/internal/securityops"
	"github.com/yougeban/ugb-server/internal/server"
	"github.com/yougeban/ugb-server/internal/social"
	"github.com/yougeban/ugb-server/internal/sticker"
	mysqlstore "github.com/yougeban/ugb-server/internal/store/mysql"
	redisstore "github.com/yougeban/ugb-server/internal/store/redis"
	"github.com/yougeban/ugb-server/internal/trend"
	"github.com/yougeban/ugb-server/internal/upload"
	"github.com/yougeban/ugb-server/internal/user"
	"github.com/yougeban/ugb-server/internal/vip"
)

// 文件 ugb-server/cmd/server/main.go — 进程入口。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/cmd/server/main.go
// 搜: 中间件 限流 降级 指标 UGB_DEGRADE_NONCRITICAL_WRITES DEGRADED 高峰降级 redis_rate_limit Fail open ready 探针
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// main：main（见实现）。
func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("load configuration", "error", err)
		os.Exit(1)
	}
	if cfg.Env == "production" || cfg.Env == "staging" {
		gin.SetMode(gin.ReleaseMode)
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel()}))
	mysql, err := mysqlstore.New(cfg)
	if err != nil {
		logger.Error("create mysql store", "error", err)
		os.Exit(1)
	}
	defer mysql.Close()

	redis, err := redisstore.New(cfg)
	if err != nil {
		logger.Error("create redis store", "error", err)
		os.Exit(1)
	}
	defer redis.Close()
	authService, err := auth.New(mysql.GORM(), redis.Client(), auth.Config{
		Environment: cfg.Env, AccessSecret: cfg.JWTAccessSecret, RefreshSecret: cfg.JWTRefreshSecret,
		HMACSecret: cfg.AuthHMACSecret, AccessTTL: time.Duration(cfg.JWTAccessTTLSeconds) * time.Second,
		RefreshTTL:           time.Duration(cfg.JWTRefreshTTLSeconds) * time.Second,
		UserAgreementVersion: cfg.UserAgreementVersion, PrivacyPolicyVersion: cfg.PrivacyPolicyVersion,
		SmsDevFixedCode:   cfg.SmsDevFixedCode,
		SecuritySessionV2: cfg.SecuritySessionV2,
	}, nil)
	if err != nil {
		logger.Error("create auth service", "error", err)
		os.Exit(1)
	}
	userService := user.New(mysql.GORM(), geo.Config{
		Provider: cfg.MapProvider,
		MapKey:   cfg.TencentMapKey,
		Timeout:  time.Duration(cfg.TencentMapTimeoutMs) * time.Millisecond,
	})
	presenceTracker := presence.New(redis.Client(), redis.KeyPrefix()+":", mysql.GORM())
	userService.SetPresence(presenceTracker)
	partyService := party.New(mysql.GORM())
	imService, err := im.New(im.Config{
		Environment: cfg.Env, SDKAppID: cfg.TencentIMSDKAppID, SecretKey: cfg.TencentIMSecretKey,
		UserSigTTL:     time.Duration(cfg.TencentIMUserSigTTL) * time.Second,
		DataGeneration: cfg.DataGeneration, AdminUser: cfg.TencentIMAdminUser,
		EnvelopeSecret: cfg.TencentIMEnvelopeSecret, CallbackToken: cfg.TencentIMCallbackToken,
		StrictCallback: cfg.SecurityStrictIMCallback,
	})
	if err != nil {
		logger.Error("create Tencent IM service", "error", err)
		os.Exit(1)
	}
	guandanService := guandan.New(mysql.GORM())
	chatService := chat.NewService(chat.New(mysql.GORM()))
	noticePublisher := notice.NewPublisher(mysql.GORM())
	noticeService := notice.NewService(notice.New(mysql.GORM()))
	noticeService.SetPublisher(noticePublisher)
	userService.SetNotices(noticePublisher)
	vipService := vip.NewService(vip.New(mysql.GORM()))
	vipService.SetNotices(noticePublisher)
	vipService.SetPresenceChanged(presenceTracker.VisibilityChanged)
	mallService := mall.NewService(mall.New(mysql.GORM()))
	mallService.SetNotices(noticePublisher)
	mallService.SetAdminToken(os.Getenv("UGB_MALL_ADMIN_TOKEN"))
	mallFenPerU, _ := strconv.ParseInt(strings.TrimSpace(os.Getenv("UGB_MALL_FEN_PER_U")), 10, 64)
	mallDefaultBps, _ := strconv.Atoi(strings.TrimSpace(os.Getenv("UGB_MALL_DEFAULT_COMMISSION_BPS")))
	mallService.SetSettlement(mallFenPerU, mallDefaultBps)

	if cfg.SchemaGuardEnabled {
		guardCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		err = schema_guard.Run(guardCtx, mysql.SQLDB(), redis, schema_guard.Options{
			CheckIndexes: cfg.SchemaGuardCheckIndexes,
		})
		cancel()
		if err != nil {
			logger.Error("schema guard rejected startup", "error", err)
			os.Exit(1)
		}
		logger.Info("schema guard passed")
	} else {
		logger.Warn("schema guard disabled; local-only skeleton mode")
	}

	if cfg.SchemaGuardEnabled {
		assetCtx, assetCancel := context.WithTimeout(context.Background(), 20*time.Second)
		err = securityops.Prepare(assetCtx, mysql.GORM(), cfg.SecurityAssetsV3)
		assetCancel()
		if err != nil {
			logger.Error("asset protocol preparation failed")
			os.Exit(1)
		}
	}

	callbackURL := strings.TrimSpace(cfg.COSImageAuditCallbackURL)
	if callbackURL == "" && cfg.ImageAuditCallbackSecret != "" {
		callbackURL = "https://minip.jsxzygb.com/ugb-api/api/ugb/integrations/cos/image-audit/callback/" + cfg.ImageAuditCallbackSecret
	}
	cosClient, cosErr := ugbcos.New(ugbcos.Config{
		SecretID: cfg.TencentSecretID, SecretKey: cfg.TencentSecretKey,
		Region: cfg.COSRegion, Bucket: cfg.COSBucketName, CDNBaseURL: cfg.CDNBaseURL,
		Enabled: cfg.COSImageAuditEnabled, SubmitAudit: cfg.COSImageAuditSubmit,
		CallbackURL: callbackURL,
	})
	if cosErr != nil {
		logger.Error("create cos client", "error", cosErr)
		os.Exit(1)
	}
	if cosClient.Ready() {
		logger.Info("cos image audit ready", "bucket", cfg.COSBucketName, "region", cfg.COSRegion)
	} else {
		logger.Warn("cos image audit disabled or missing TENCENT_SECRET_*")
	}

	metrics := server.NewMetricsWithPools(mysql.SQLDB(), redis.Client())
	paySvc, payErr := pay.New(mysql.GORM(), pay.Config{
		Enabled:        cfg.WechatPayEnabled,
		AppID:          cfg.WechatPayAppID,
		MchID:          cfg.WechatPayMchID,
		APIKey:         cfg.WechatPayAPIKey,
		MchSerialNo:    cfg.WechatPayMchSerialNo,
		PubKeyID:       cfg.WechatPayPubKeyID,
		PrivateKeyPath: cfg.WechatPayPrivateKeyPath,
		PublicKeyPath:  cfg.WechatPayPublicKeyPath,
		NotifyURL:      cfg.WechatPayNotifyURL,
	})
	if payErr != nil {
		logger.Error("create wechat pay service", "error", payErr)
		os.Exit(1)
	}
	paySvc.SetNotices(noticePublisher)
	paySvc.SetVIP(vipService)
	// 主动查单（#72 F0）：回调会丢（微信重试耗尽/网关 5xx/发布切连接），
	// 没有补偿路径时订单会永远停在 CREATED，用户付了钱却拿不到权益。
	// 这里每分钟扫一次「超过 2 分钟仍未支付」的微信单，命中成功就复用 MarkPaid 补单，
	// 与回调并发也不会重复履约（MarkPaid 按订单加行锁 + 状态机推进）。
	reconcileCtx, reconcileCancel := context.WithCancel(context.Background())
	defer reconcileCancel()
	paySvc.StartReconcileLoop(reconcileCtx, time.Minute)
	if cfg.WechatPayEnabled {
		logger.Info("payment reconcile loop started", "interval", "1m")
	}

	httpServer := &http.Server{
		Addr: cfg.HTTPAddr,
		Handler: server.NewWithOptions(logger, mysql, redis, server.Options{
			RedisClient: redis.Client(),
			RedisPrefix: redis.KeyPrefix(),
			MySQLDB:     mysql.SQLDB(),
			Metrics:     metrics,
		},
			func(router *gin.Engine) {
				risk.Register(router, authService.RequireAuth(), redis.Client(), redis.KeyPrefix(), cfg.RASPMode, logger)
			},
			func(router *gin.Engine) { auth.Register(router, authService) },
			func(router *gin.Engine) { user.Register(router, userService, authService.RequireAuth()) },
			func(router *gin.Engine) {
				presence.Register(router, presenceTracker, mysql.GORM(), authService.RequireAuth(), authService.Authenticate)
			},
			func(router *gin.Engine) { party.Register(router, partyService, authService.RequireAuth()) },
			func(router *gin.Engine) {
				giftService := gift.NewService(gift.New(mysql.GORM()), partyService)
				giftService.SetNotices(noticePublisher, mysql.GORM())
				giftService.SetIM(imService)
				giftService.SetChat(chatService)
				gift.Register(router, giftService, partyService, authService.RequireAuth(), func(c *gin.Context) (int64, bool) {
					identity := auth.CurrentUser(c)
					return identity.ID, identity.ID > 0
				})
			},
			func(router *gin.Engine) {
				notice.Register(router, noticeService, authService.RequireAuth())
			},
			func(router *gin.Engine) {
				office.Register(router, office.New(mysql.GORM()))
			},
			func(router *gin.Engine) {
				cs.Register(router, cs.NewService(cs.New(mysql.GORM()), mysql.GORM()), authService.OptionalAuth())
			},
			func(router *gin.Engine) {
				home.Register(router, home.NewService(home.New(mysql.GORM())), authService.RequireAuth(), func(c *gin.Context) (int64, bool) {
					identity := auth.CurrentUser(c)
					return identity.ID, identity.ID > 0
				})
			},
			func(router *gin.Engine) {
				mineService := mine.NewService(mine.New(mysql.GORM()))
				mineService.SetNotices(noticePublisher)
				mine.Register(router, mineService, authService.RequireAuth(), func(c *gin.Context) (int64, bool) {
					identity := auth.CurrentUser(c)
					return identity.ID, identity.ID > 0
				})
			},
			func(router *gin.Engine) {
				mall.Register(router, mallService, authService.RequireAuth(), func(c *gin.Context) (int64, bool) {
					identity := auth.CurrentUser(c)
					return identity.ID, identity.ID > 0
				})
			},
			func(router *gin.Engine) {
				vip.Register(router, vipService, authService.RequireAuth(), func(c *gin.Context) (int64, bool) {
					identity := auth.CurrentUser(c)
					return identity.ID, identity.ID > 0
				})
			},
			func(router *gin.Engine) {
				trendService := trend.NewService(trend.New(mysql.GORM()))
				trendService.SetNotices(noticePublisher)
				trend.Register(router, trendService, authService.RequireAuth(), func(c *gin.Context) (int64, bool) {
					identity := auth.CurrentUser(c)
					return identity.ID, identity.ID > 0
				})
			},
			func(router *gin.Engine) {
				relationService := relation.NewService(relation.New(mysql.GORM()), imService)
				relationService.SetNotices(noticePublisher)
				relation.Register(router, relationService, authService.RequireAuth(), func(c *gin.Context) (int64, bool) {
					identity := auth.CurrentUser(c)
					return identity.ID, identity.ID > 0
				})
			},
			func(router *gin.Engine) {
				social.Register(router, social.NewService(social.New(mysql.GORM())), authService.RequireAuth(), func(c *gin.Context) (int64, bool) {
					identity := auth.CurrentUser(c)
					return identity.ID, identity.ID > 0
				})
			},
			func(router *gin.Engine) {
				fateService := fate.NewService(
					fate.NewStore(mysql.GORM()),
					chatService,
					redis.Client(),
					redis.KeyPrefix(),
				)
				fateService.SetNotices(noticePublisher)
				fate.Register(router, fateService, authService.RequireAuth(), func(c *gin.Context) (int64, bool) {
					identity := auth.CurrentUser(c)
					return identity.ID, identity.ID > 0
				})
			},
			func(router *gin.Engine) {
				upload.Register(router, mysql.GORM(), authService.RequireAuth(), func(c *gin.Context) (int64, bool) {
					identity := auth.CurrentUser(c)
					return identity.ID, identity.ID > 0
				}, upload.Options{
					Cos: cosClient,
					AfterImage: func(ctx context.Context, mediaID, userID int64, biz, publicURL, objectKey, jobID, suggestion string) {
						status := "PENDING"
						if objectKey != "" {
							status = "REVIEW"
						} else if suggestion != "" {
							status = "REVIEW"
						}
						mid := mediaID
						_, _ = admin.EnqueueMediaAudit(ctx, mysql.GORM(), admin.EnqueueMediaAuditInput{
							MediaID: &mid, UserID: userID, Biz: biz, URL: publicURL,
							ObjectKey: objectKey, JobID: jobID, Status: status, Suggestion: suggestion,
						})
					},
				})
			},
			func(router *gin.Engine) {
				chat.Register(router, chatService, authService.RequireAuth(), func(c *gin.Context) (int64, bool) {
					identity := auth.CurrentUser(c)
					return identity.ID, identity.ID > 0
				})
				autoReplyDeps := im.AutoReplyDeps{
					DB:       mysql.GORM(),
					Redis:    redis.Client(),
					Prefix:   redis.KeyPrefix(),
					Presence: presenceTracker,
					Social:   social.NewService(social.New(mysql.GORM())),
					Chat:     chatService,
					IM:       imService,
				}
				im.RegisterCallback(router, imService, chatService, autoReplyDeps)
				im.RegisterOutbound(router, imService, chatService, authService.RequireAuth(), func(c *gin.Context) (int64, bool) {
					identity := auth.CurrentUser(c)
					return identity.ID, identity.ID > 0
				}, autoReplyDeps)
				sticker.Register(router, sticker.NewService(sticker.New(mysql.GORM()), mysql.GORM()), authService.RequireAuth(), func(c *gin.Context) (int64, bool) {
					identity := auth.CurrentUser(c)
					return identity.ID, identity.ID > 0
				})
				gomoku.Register(router, gomoku.New(mysql.GORM()), authService.RequireAuth(), func(c *gin.Context) (int64, bool) {
					identity := auth.CurrentUser(c)
					return identity.ID, identity.ID > 0
				})
				littlego.Register(router, littlego.New(mysql.GORM()), authService.RequireAuth(), func(c *gin.Context) (int64, bool) {
					identity := auth.CurrentUser(c)
					return identity.ID, identity.ID > 0
				})
				mines.Register(router, mines.New(mysql.GORM()), authService.RequireAuth(), func(c *gin.Context) (int64, bool) {
					identity := auth.CurrentUser(c)
					return identity.ID, identity.ID > 0
				})
				cards.Register(router, cards.New(mysql.GORM()), authService.RequireAuth(), func(c *gin.Context) (int64, bool) {
					identity := auth.CurrentUser(c)
					return identity.ID, identity.ID > 0
				})
				guandan.Register(router, guandanService, authService.RequireAuth(), func(c *gin.Context) (int64, bool) {
					identity := auth.CurrentUser(c)
					return identity.ID, identity.ID > 0
				})
				matchmaking.Register(router, matchmaking.New(mysql.GORM()), authService.RequireAuth(), func(c *gin.Context) (int64, bool) {
					identity := auth.CurrentUser(c)
					return identity.ID, identity.ID > 0
				})
				fight.Register(router, authService.RequireAuth())
				pool.Register(router, pool.New(mysql.GORM()), authService.RequireAuth(), func(c *gin.Context) (int64, bool) {
					identity := auth.CurrentUser(c)
					return identity.ID, identity.ID > 0
				})
				drawguess.Register(router, drawguess.New(mysql.GORM()), authService.RequireAuth(), func(c *gin.Context) (int64, bool) {
					identity := auth.CurrentUser(c)
					return identity.ID, identity.ID > 0
				})
			},
			func(router *gin.Engine) {
				im.Register(router, imService, authService.RequireAuth(), func(c *gin.Context) (int64, bool) {
					identity := auth.CurrentUser(c)
					return identity.ID, identity.ID > 0
				}, im.NewAccountValidator(mysql.GORM()))
			},
			func(router *gin.Engine) {
				if regErr := pay.Register(router, paySvc, authService.RequireAuth(), func(c *gin.Context) (int64, bool) {
					identity := auth.CurrentUser(c)
					return identity.ID, identity.ID > 0
				}); regErr != nil {
					logger.Error("register wechat pay routes", "error", regErr)
					os.Exit(1)
				}
			},
			func(router *gin.Engine) {
				adminSvc := admin.NewService(mysql.GORM())
				secret := cfg.AdminJWTAccessSecret
				if secret == "" {
					secret = cfg.JWTAccessSecret
				}
				rdb := redis.Client()
				admin.Register(router, adminSvc, admin.RegisterOptions{
					JWTSecret:                secret,
					Enabled:                  cfg.AdminAuthEnabled,
					Env:                      cfg.Env,
					MFAEncryptionKey:         cfg.AdminMFAEncryptionKey,
					TencentSecretID:          cfg.TencentSecretID,
					TencentSecretKey:         cfg.TencentSecretKey,
					ImageAuditCallbackSecret: cfg.ImageAuditCallbackSecret,
					WechatPayEnabled:         cfg.WechatPayEnabled,
					Cos:                      cosClient,
					Notices:                  noticePublisher,
					Mall:                     mallService,
					// 封禁/踢下线走 auth 域：同时失效 Auth 缓存，否则被封身份在 TTL 内仍可访问。
					AuthRevoker: adminAuthRevoker{svc: authService},
					// 后台关单先走微信 closeorder，再决定本地终态（pay 域持有 client 与订单表）。
					OrderCloser: payOrderCloser{svc: paySvc},
					Metrics:     metrics,
					PingRedis: func(ctx context.Context) error {
						return rdb.Ping(ctx).Err()
					},
					// 登录/二次校验的失败计数与 TOTP 防重放走 Redis：#74 要求
					// 双副本共享计数，本机内存计数在负载均衡下等于各锁各的。
					Redis:           rdb,
					RedisPrefix:     redis.KeyPrefix(),
					PresenceChanged: presenceTracker.VisibilityChanged,
				})
			},
		).Router(),
		// Aligned with OpenResty proxy_read_timeout (30s) + upstream keepalive.
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	go func() {
		logger.Info("http server starting", "addr", cfg.HTTPAddr, "env", cfg.Env, "redisPrefix", redis.KeyPrefix())
		if serveErr := httpServer.ListenAndServe(); serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			logger.Error("http server stopped unexpectedly", "error", serveErr)
			os.Exit(1)
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	presenceStopped := make(chan struct{})
	go func() {
		defer close(presenceStopped)
		presenceTracker.Run(ctx)
	}()
	// 掼蛋：服务端到点推进超时/托管，不依赖客户端轮询。
	go guandanService.Run(ctx)
	// 媒体审核对账：补传/补提交超时仍 AUDITING 的图；超阈转人工并告警。
	mediaReconciler := admin.NewMediaAuditReconciler(mysql.GORM(), cosClient, mediaDir(), metrics,
		admin.AuditSideEffects{Cos: cosClient, Notices: noticePublisher})
	if n, cErr := mediaReconciler.StuckMediaCount(ctx); cErr == nil {
		metrics.SetMediaAuditingStuck(int(n))
	}
	go mediaReconciler.Run(ctx)
	go func() {
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				cleanupCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
				err := authService.CleanupRetryReceipts(cleanupCtx)
				cancel()
				if err != nil && ctx.Err() == nil {
					logger.Warn("refresh receipt cleanup unavailable")
				}
			}
		}
	}()
	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", "error", err)
		os.Exit(1)
	}
	// net/http does not wait for hijacked WebSocket connections.
	select {
	case <-presenceStopped:
	case <-shutdownCtx.Done():
		logger.Warn("presence shutdown timed out")
	}
	logger.Info("http server stopped")
}

// adminAuthRevoker 把 auth.Service 适配为 admin.AuthRevoker（封禁/踢下线同步失效 Auth 缓存）。
type adminAuthRevoker struct{ svc *auth.Service }

func (a adminAuthRevoker) RevokeAllSessions(ctx context.Context, userID int64) (int64, error) {
	return a.svc.RevokeAllByID(ctx, userID)
}

func (a adminAuthRevoker) RevokeSession(ctx context.Context, userID, sessionID int64) error {
	return a.svc.RevokeSessionByID(ctx, userID, sessionID)
}

// payOrderCloser 把 pay.Service 适配为 admin.OrderCloser：管理台不直接依赖 pay 域。
type payOrderCloser struct{ svc *pay.Service }

func (p payOrderCloser) CloseOrder(ctx context.Context, orderNo string) (admin.OrderCloseResult, error) {
	res, err := p.svc.CloseOrder(ctx, orderNo)
	out := admin.OrderCloseResult{
		WechatResult:  res.WechatResult,
		LocalStatus:   res.LocalStatus,
		AlreadyClosed: res.AlreadyClosed,
	}
	if errors.Is(err, pay.ErrOrderPaid) {
		// 微信已支付、本地未入账：交管理台对账，不能当作失败重试。
		out.Paid = true
		return out, nil
	}
	return out, err
}

// mediaDir 与 upload 包同一口径：未配置时用生产挂载点。
func mediaDir() string {
	if dir := strings.TrimSpace(os.Getenv("UGB_MEDIA_DIR")); dir != "" {
		return dir
	}
	return "/data/ugb-media"
}
