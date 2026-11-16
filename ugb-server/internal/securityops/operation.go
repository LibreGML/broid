// Package securityops implements schema-73 transactional receipts and ledgers.
package securityops

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"time"

	"gorm.io/gorm"
)

// 文件 ugb-server/internal/securityops/operation.go — 本文件职责：operation（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/securityops/operation.go
// 搜: 资金闸门 审计 Execute idempotency key ErrConflict ErrMissingID ugb_security_operation FOR UPDATE Ledger RequestID RequireRequestID
// API: （本文件无直接路由字符串）
// ERR: （本文件无直接 response.Error/Failure 码）
var ErrConflict = errors.New("idempotency key has different parameters")
var ErrInvalidID = errors.New("invalid idempotency key")
var ErrMissingID = errors.New("missing idempotency key")
var requestIDPattern = regexp.MustCompile(`^[A-Za-z0-9_.:-]{1,64}$`)

func Lookup[T any](tx *gorm.DB, actor int64, operation, requestID string, params any) (T, bool, error) {
	var zero T
	if enabled, err := AssetsEnabled(tx); err != nil {
		return zero, false, err
	} else if !enabled {
		return zero, false, nil
	}
	body, err := json.Marshal(params)
	if err != nil {
		return zero, false, err
	}
	digest := sha256.Sum256(body)
	var row struct {
		ID          int64
		RequestHash string
		Status      string
		ResultJSON  []byte
	}
	if err := tx.Raw(`SELECT id,request_hash,status,result_json FROM ugb_security_operation WHERE actor_user_id=? AND operation=? AND request_id=?`, actor, operation, requestID).Scan(&row).Error; err != nil {
		return zero, false, err
	}
	if row.ID == 0 {
		return zero, false, nil
	}
	if row.RequestHash != hex.EncodeToString(digest[:]) {
		return zero, false, ErrConflict
	}
	if row.Status != "DONE" {
		return zero, false, errors.New("operation is incomplete")
	}
	err = json.Unmarshal(row.ResultJSON, &zero)
	return zero, err == nil, err
}

// RequestID 从 gin 上下文取请求 ID（中间件写入）。
func RequestID(id string) (string, error) {
	if id == "" {
		var bytes [16]byte
		if _, err := rand.Read(bytes[:]); err != nil {
			return "", err
		}
		return "compat-" + hex.EncodeToString(bytes[:]), nil
	}
	if !requestIDPattern.MatchString(id) {
		return "", ErrInvalidID
	}
	return id, nil
}

// RequireRequestID：要求RequestID。
func RequireRequestID(id string) (string, error) {
	if id == "" {
		return "", ErrMissingID
	}
	if !requestIDPattern.MatchString(id) {
		return "", ErrInvalidID
	}
	return id, nil
}

// Execute must run inside the SAME transaction as every business mutation.
// InnoDB's unique insert locks serialize the same actor/operation/request key.
func Execute[T any](tx *gorm.DB, actor int64, operation, requestID string, params any, mutate func(int64) (T, error)) (T, error) {
	var zero T
	if enabled, err := AssetsEnabled(tx); err != nil {
		return zero, err
	} else if !enabled {
		return mutate(0)
	}
	body, err := json.Marshal(params)
	if err != nil {
		return zero, err
	}
	digest := sha256.Sum256(body)
	hash := hex.EncodeToString(digest[:])
	now := time.Now().UTC()
	if err := tx.Exec(`INSERT INTO ugb_security_operation (actor_user_id,operation,request_id,request_hash,status,created_at,updated_at) VALUES (?,?,?,?,'STARTED',?,?) ON DUPLICATE KEY UPDATE id=LAST_INSERT_ID(id)`, actor, operation, requestID, hash, now, now).Error; err != nil {
		return zero, err
	}
	var row struct {
		ID          int64
		RequestHash string
		Status      string
		ResultJSON  []byte
	}
	if err := tx.Raw(`SELECT id,request_hash,status,result_json FROM ugb_security_operation WHERE actor_user_id=? AND operation=? AND request_id=? FOR UPDATE`, actor, operation, requestID).Scan(&row).Error; err != nil {
		return zero, err
	}
	if row.ID <= 0 {
		return zero, errors.New("missing operation receipt")
	}
	if row.RequestHash != hash {
		return zero, ErrConflict
	}
	if row.Status == "DONE" {
		err := json.Unmarshal(row.ResultJSON, &zero)
		return zero, err
	}
	result, err := mutate(row.ID)
	if err != nil {
		return zero, err
	}
	encoded, err := json.Marshal(result)
	if err != nil {
		return zero, err
	}
	if err := tx.Exec(`UPDATE ugb_security_operation SET status='DONE',result_json=?,updated_at=? WHERE id=?`, string(encoded), time.Now().UTC(), row.ID).Error; err != nil {
		return zero, err
	}
	return result, nil
}

// Ledger：流水。
func Ledger(tx *gorm.DB, userID int64, currency string, delta, balance int64, kind, bizID string, operationID *int64) error {
	if enabled, err := AssetsEnabled(tx); err != nil {
		return err
	} else if !enabled {
		return nil
	}
	if userID <= 0 || (currency != "DIAMOND" && currency != "SILVER") || balance < 0 || delta == 0 {
		return fmt.Errorf("invalid asset ledger")
	}
	return tx.Exec(`INSERT INTO ugb_asset_ledger (user_id,currency,delta,balance_after,biz_type,biz_id,operation_id,created_at) VALUES (?,?,?,?,?,?,?,?)`, userID, currency, delta, balance, kind, bizID, operationID, time.Now().UTC()).Error
}
