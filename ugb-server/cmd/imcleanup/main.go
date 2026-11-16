// Command imcleanup deletes TIM accounts that are not mapped to ACTIVE User rows.
// Keeps administrator + DATA_GENERATION_u_<activeId>. Use to free体验-edition 100-account quota.
package main

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/yougeban/ugb-server/internal/config"
	"github.com/yougeban/ugb-server/internal/im"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// 文件 ugb-server/cmd/imcleanup/main.go — 进程入口。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/cmd/imcleanup/main.go
// 搜: main
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// loadIntListEnv：加载Int列出Env。
func loadIntListEnv(key string) []int64 {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return nil
	}
	parts := strings.FieldsFunc(raw, func(r rune) bool { return r == ',' || r == ' ' || r == ';' })
	out := make([]int64, 0, len(parts))
	for _, p := range parts {
		n, err := strconv.ParseInt(strings.TrimSpace(p), 10, 64)
		if err != nil || n <= 0 {
			continue
		}
		out = append(out, n)
	}
	return out
}

// main：main（见实现）。
func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("load configuration", "error", err)
		os.Exit(1)
	}
	if cfg.TencentIMSDKAppID == 0 || cfg.TencentIMSecretKey == "" {
		slog.Error("TENCENT_IM_SDK_APP_ID / TENCENT_IM_SECRET_KEY required")
		os.Exit(1)
	}
	dsn := cfg.MySQLDSN
	// Host-side run: docker compose uses hostname mysql.
	dsn = strings.Replace(dsn, "@tcp(mysql:", "@tcp(127.0.0.1:", 1)
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		slog.Error("open mysql", "error", err)
		os.Exit(1)
	}
	var ids []int64
	if err := db.Table("User").Where("status = ?", "ACTIVE").Pluck("id", &ids).Error; err != nil {
		slog.Error("load active users", "error", err)
		os.Exit(1)
	}
	// phoneRow 结构体：phoneRow（见实现）。
	type phoneRow struct {
		Phone string
	}
	var phones []phoneRow
	_ = db.Table("User").Select("IFNULL(phone,'') AS phone").Find(&phones).Error
	extraIDs := make([]string, 0, len(phones))
	for _, p := range phones {
		ph := strings.TrimSpace(p.Phone)
		if ph != "" {
			extraIDs = append(extraIDs, ph)
		}
	}
	var maxID int64
	_ = db.Table("User").Select("COALESCE(MAX(id),0)").Scan(&maxID).Error
	scanMax := maxID * 3
	if scanMax < 2000 {
		scanMax = 2000
	}
	if scanMax > 5000 {
		scanMax = 5000
	}
	svc, err := im.New(im.Config{
		Environment:    cfg.Env,
		SDKAppID:       cfg.TencentIMSDKAppID,
		SecretKey:      cfg.TencentIMSecretKey,
		UserSigTTL:     time.Duration(cfg.TencentIMUserSigTTL) * time.Second,
		DataGeneration: cfg.DataGeneration,
		AdminUser:      cfg.TencentIMAdminUser,
	})
	if err != nil {
		slog.Error("init im", "error", err)
		os.Exit(1)
	}
	fmt.Printf("active_users=%d scan_max=%d generation=%s extra_candidates=%d\n",
		len(ids), scanMax, cfg.DataGeneration, len(extraIDs))
	diagnoseAccounts(svc, ids)
	if os.Getenv("IMCLEANUP_DIAGNOSE_ONLY") == "1" {
		return
	}
	checked, imported, deleted, err := svc.CleanupOrphanAccounts(ids, scanMax, extraIDs...)
	if err != nil {
		slog.Error("cleanup failed", "error", err, "checked", checked, "imported", imported, "deleted", deleted)
		os.Exit(1)
	}
	fmt.Printf("done checked=%d imported_found=%d deleted_orphans=%d kept_active=%d\n",
		checked, imported, deleted, len(ids))

	// Optional second pass: explicit purge list from plan file (DISABLED seed users).
	purgeIDs := loadIntListEnv("IMCLEANUP_PURGE_IDS")
	if path := strings.TrimSpace(os.Getenv("IMCLEANUP_PLAN_JSON")); path != "" {
		// planFile 结构体：planFile（见实现）。
		type planFile struct {
			PurgeIDs []int64 `json:"purge_ids"`
			KeepIDs  []int64 `json:"keep_ids"`
		}
		raw, readErr := os.ReadFile(path)
		if readErr == nil {
			var pf planFile
			if json.Unmarshal(raw, &pf) == nil && len(pf.PurgeIDs) > 0 {
				purgeIDs = pf.PurgeIDs
			}
			if len(pf.KeepIDs) > 0 {
				ids = pf.KeepIDs
			}
		}
	}
	if len(purgeIDs) > 0 || os.Getenv("IMCLEANUP_SWEEP") == "1" {
		c2, i2, d2, sweepErr := sweepUnknownPatterns(svc, ids, purgeIDs, extraIDs)
		if sweepErr != nil {
			slog.Error("sweep failed", "error", sweepErr)
			os.Exit(1)
		}
		fmt.Printf("sweep checked=%d imported=%d deleted=%d\n", c2, i2, d2)
	}
}
