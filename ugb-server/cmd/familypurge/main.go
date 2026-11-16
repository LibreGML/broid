// Command familypurge removes retired UGB Family (圈子) Nest conversation rows and TIM Public groups.
// Does NOT ALTER/DROP Nest table schemas. Does NOT touch DIRECT chats or Nest Circle*.
//
// Env:
//
//	FAMILY_PURGE_APPLY=1   actually delete (default: dry-run)
//	FAMILY_PURGE_SKIP_TIM=1 skip TIM destroy_group
package main

import (
	"encoding/csv"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/yougeban/ugb-server/internal/config"
	"github.com/yougeban/ugb-server/internal/im"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// 文件 ugb-server/cmd/familypurge/main.go — 进程入口。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/cmd/familypurge/main.go
// 搜: main
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
// familyConv 结构体：familyConv（见实现）。
type familyConv struct {
	ID        int64  `gorm:"column:id"`
	ImGroupID string `gorm:"column:imGroupId"`
	DirectKey string `gorm:"column:directKey"`
	Title     string `gorm:"column:title"`
}

// main：main（见实现）。
func main() {
	apply := strings.TrimSpace(os.Getenv("FAMILY_PURGE_APPLY")) == "1"
	skipTIM := strings.TrimSpace(os.Getenv("FAMILY_PURGE_SKIP_TIM")) == "1"
	cfg, err := config.Load()
	if err != nil {
		slog.Error("load configuration", "error", err)
		os.Exit(1)
	}
	dsn := cfg.MySQLDSN
	// Host-side one-shots (like imcleanup) talk to published MySQL on loopback.
	if strings.TrimSpace(os.Getenv("FAMILY_PURGE_HOST_MYSQL")) == "1" {
		dsn = strings.Replace(dsn, "@tcp(mysql:", "@tcp(127.0.0.1:", 1)
	}
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		slog.Error("open mysql", "error", err)
		os.Exit(1)
	}

	var rows []familyConv
	if err := db.Raw(`
SELECT id, IFNULL(imGroupId,'') AS imGroupId, IFNULL(directKey,'') AS directKey, IFNULL(title,'') AS title
FROM Conversation
WHERE type = 'FAMILY' OR IFNULL(directKey,'') LIKE 'family:%'
ORDER BY id`).Scan(&rows).Error; err != nil {
		slog.Error("list FAMILY conversations", "error", err)
		os.Exit(1)
	}

	var familyCount, joinCount, noticeCount int64
	if tableExists(db, "ugb_family") {
		_ = db.Raw(`SELECT COUNT(*) FROM ugb_family`).Scan(&familyCount).Error
	}
	if tableExists(db, "ugb_family_join_request") {
		_ = db.Raw(`SELECT COUNT(*) FROM ugb_family_join_request`).Scan(&joinCount).Error
	}
	_ = db.Raw(`SELECT COUNT(*) FROM ugb_user_notice WHERE ref_type='family' OR event_type LIKE 'FAMILY_%'`).Scan(&noticeCount).Error

	fmt.Printf("mode=%s family_convs=%d ugb_family=%d join_requests=%d family_notices=%d\n",
		map[bool]string{true: "APPLY", false: "DRY-RUN"}[apply], len(rows), familyCount, joinCount, noticeCount)

	backupRoot := strings.TrimSpace(os.Getenv("FAMILY_PURGE_BACKUP_DIR"))
	if backupRoot == "" {
		backupRoot = os.TempDir()
	}
	backupDir := filepath.Join(backupRoot, "familypurge-backup-"+time.Now().UTC().Format("20060102-150405"))
	if err := os.MkdirAll(backupDir, 0o700); err != nil {
		slog.Error("mkdir backup", "error", err)
		os.Exit(1)
	}
	if err := writeConvCSV(filepath.Join(backupDir, "family_conversations.csv"), rows); err != nil {
		slog.Error("backup conversations", "error", err)
		os.Exit(1)
	}
	fmt.Printf("backup_dir=%s\n", backupDir)

	ids := make([]int64, 0, len(rows))
	groupIDs := make([]string, 0, len(rows))
	seenGroup := map[string]struct{}{}
	for _, r := range rows {
		ids = append(ids, r.ID)
		gid := strings.TrimSpace(r.ImGroupID)
		if gid == "" {
			gid = fmt.Sprintf("ugb_g_%d", r.ID)
		}
		if _, ok := seenGroup[gid]; !ok {
			seenGroup[gid] = struct{}{}
			groupIDs = append(groupIDs, gid)
		}
	}

	if !apply {
		fmt.Println("dry-run only; set FAMILY_PURGE_APPLY=1 to delete")
		for _, gid := range groupIDs {
			fmt.Printf("would_destroy_group %s\n", gid)
		}
		return
	}

	if err := cascadeDelete(db, ids); err != nil {
		slog.Error("cascade delete", "error", err)
		os.Exit(1)
	}

	if !skipTIM {
		if cfg.TencentIMSDKAppID == 0 || cfg.TencentIMSecretKey == "" {
			slog.Error("TENCENT_IM_SDK_APP_ID / TENCENT_IM_SECRET_KEY required for TIM destroy")
			os.Exit(1)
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
		for _, gid := range groupIDs {
			if err := svc.DestroyPublicGroup(gid); err != nil {
				slog.Warn("destroy_group failed (rerunnable)", "group", gid, "error", err)
				continue
			}
			fmt.Printf("destroyed_group %s\n", gid)
		}
	}

	var leftConv, leftFamily int64
	_ = db.Raw(`SELECT COUNT(*) FROM Conversation WHERE type='FAMILY' OR IFNULL(directKey,'') LIKE 'family:%'`).Scan(&leftConv).Error
	if tableExists(db, "ugb_family") {
		_ = db.Raw(`SELECT COUNT(*) FROM ugb_family`).Scan(&leftFamily).Error
	}
	fmt.Printf("done left_family_convs=%d left_ugb_family=%d\n", leftConv, leftFamily)
	if leftConv > 0 || leftFamily > 0 {
		os.Exit(2)
	}
}

// writeConvCSV：写入ConvCSV。
func writeConvCSV(path string, rows []familyConv) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	w := csv.NewWriter(f)
	_ = w.Write([]string{"id", "imGroupId", "directKey", "title"})
	for _, r := range rows {
		_ = w.Write([]string{
			fmt.Sprintf("%d", r.ID),
			r.ImGroupID,
			r.DirectKey,
			r.Title,
		})
	}
	w.Flush()
	return w.Error()
}

// cascadeDelete：cascade删除。
func cascadeDelete(db *gorm.DB, ids []int64) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if len(ids) > 0 {
			if err := tx.Exec(`DELETE FROM MessageRecord WHERE conversationId IN ?`, ids).Error; err != nil {
				return fmt.Errorf("MessageRecord: %w", err)
			}
			if err := tx.Exec(`DELETE FROM ugb_conversation_clear WHERE conversation_id IN ?`, ids).Error; err != nil {
				return fmt.Errorf("ugb_conversation_clear: %w", err)
			}
			if err := tx.Exec(`DELETE FROM ConversationMember WHERE conversationId IN ?`, ids).Error; err != nil {
				return fmt.Errorf("ConversationMember: %w", err)
			}
			if err := tx.Exec(`DELETE FROM Conversation WHERE id IN ?`, ids).Error; err != nil {
				return fmt.Errorf("Conversation: %w", err)
			}
		}
		// Catch any leftover FAMILY rows (e.g. missing from id list).
		if err := tx.Exec(`DELETE FROM Conversation WHERE type='FAMILY' OR IFNULL(directKey,'') LIKE 'family:%'`).Error; err != nil {
			return fmt.Errorf("Conversation leftover: %w", err)
		}
		if tableExists(tx, "ugb_family_join_request") {
			if err := tx.Exec(`DELETE FROM ugb_family_join_request`).Error; err != nil {
				return fmt.Errorf("ugb_family_join_request: %w", err)
			}
		}
		if tableExists(tx, "ugb_family") {
			if err := tx.Exec(`DELETE FROM ugb_family`).Error; err != nil {
				return fmt.Errorf("ugb_family: %w", err)
			}
		}
		if err := tx.Exec(`DELETE FROM ugb_user_notice WHERE ref_type='family' OR event_type LIKE 'FAMILY_%'`).Error; err != nil {
			return fmt.Errorf("ugb_user_notice: %w", err)
		}
		return nil
	})
}

// tableExists：表名是否存在。
func tableExists(db *gorm.DB, name string) bool {
	var n int64
	err := db.Raw(`SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = DATABASE() AND table_name = ?`, name).Scan(&n).Error
	return err == nil && n > 0
}
