package auth

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	mysqldriver "github.com/go-sql-driver/mysql"
	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
	"github.com/yougeban/ugb-server/internal/store/mysql/ugb"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// 文件 ugb-server/internal/auth/password.go — 本文件职责：密码（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/auth/password.go
// 搜: 登录 登出 踢下线 刷新令牌 session JWT 短信 密码 RevokeOthers auth login rejected backoff 刷短信 固定验证码 UGB_JWT_ACCESS_SECRET UGB_AUTH_HMAC_SECRET invalid refresh receipt ChangePassword ChangePasswordInput PasswordRegister LEGAL_AGREEMEN...
// API: （本文件无直接路由字符串）
// ERR: LEGAL_AGREEMENT_VERSION_MISMATCH
// validPassword：valid密码。
func validPassword(value string) bool {
	return utf8.ValidString(value) && utf8.RuneCountInString(value) >= 6 && utf8.RuneCountInString(value) <= 64 && len(value) <= 72
}
// allowBootstrapPassword：允许Bootstrap密码。
func allowBootstrapPassword(env, phone string) bool {
	return (env == "local" || env == "test") && phone == "18952131770"
}

// PasswordRegister：密码注册。
func (s *Service) PasswordRegister(ctx context.Context, in PasswordLoginInput) (any, error) {
	if !s.ready() {
		return nil, errUnavailable
	}
	if !phonePattern.MatchString(in.Phone) || !validPassword(in.Password) || !codePattern.MatchString(in.Code) {
		return nil, failure(400, "VALIDATION_FAILED", "请求参数不合法")
	}
	if in.UserAgreementVersion != s.cfg.UserAgreementVersion || in.PrivacyPolicyVersion != s.cfg.PrivacyPolicyVersion {
		return nil, &Error{Status: 400, Code: "LEGAL_AGREEMENT_VERSION_MISMATCH", Message: "协议版本已更新，请重新阅读并同意"}
	}
	if err := s.limit(ctx, "password-register", in.Phone, 5, 10*time.Minute); err != nil {
		return nil, err
	}
	if err := s.consumeCode(ctx, in.Phone, in.Code); err != nil {
		return nil, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	var result map[string]any
	var grantedUserID int64
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := legacy.NewUserRepository(tx)
		user, err := repo.ByPhone(ctx, in.Phone)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			pid, e := publicID()
			if e != nil {
				return e
			}
			user, err = repo.Create(ctx, legacy.CreateUserParams{Phone: in.Phone, PublicID: pid, Nickname: "用户" + in.Phone[len(in.Phone)-4:], InterestsJSON: "[]", PurposesJSON: "[]"})
			if err == nil {
				if grantErr := ugb.EnsureWalletWithLedger(ctx, tx, user.ID); grantErr != nil {
					return grantErr
				}
			}
		}
		if err != nil {
			return err
		}
		if user.Status != "ACTIVE" {
			return errDisabled
		}
		if err := lockAuthDomain(tx, user.ID); err != nil {
			return err
		}
		var row ugb.UserPassword
		if err := tx.Where("user_id=?", user.ID).Take(&row).Error; err == nil {
			return errPhoneRegistered
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if err := tx.Create(&ugb.UserPassword{UserID: user.ID, PasswordHash: string(hash), UpdatedAt: time.Now().UTC()}).Error; err != nil {
			return err
		}
		grantedUserID = user.ID
		result, err = s.issueInTransaction(tx, user, emptyToNil(in.Device), in.ClientVersion, true)
		return err
	})
	var duplicate *mysqldriver.MySQLError
	if errors.As(err, &duplicate) && duplicate.Number == 1062 {
		return nil, errPhoneRegistered
	}
	if err == nil && grantedUserID > 0 {
		s.maybeGrantSpecial(ctx, grantedUserID, in.Phone)
	}
	return result, err
}

// ChangePasswordInput 结构体：Change密码Input。
type ChangePasswordInput struct {
	OldPassword string `json:"oldPassword"`
	Code        string `json:"code"`
	NewPassword string `json:"newPassword"`
}

// ChangePassword：Change密码。
func (s *Service) ChangePassword(ctx context.Context, actor Identity, in ChangePasswordInput) error {
	if !s.ready() {
		return errUnavailable
	}
	if !validChangePassword(in.NewPassword) {
		return failure(400, "AUTH_PASSWORD_WEAK", "新密码需8–64个字符、不超过72字节，且不能全为空白")
	}
	if in.OldPassword != "" && in.OldPassword == in.NewPassword {
		return failure(400, "PASSWORD_UNCHANGED", "新密码不能与原密码相同")
	}
	if in.Code != "" && !codePattern.MatchString(in.Code) {
		return errInvalidCode
	}
	if in.OldPassword == "" && in.Code == "" {
		return failure(400, "PASSWORD_PROOF_REQUIRED", "请验证原密码或手机号验证码")
	}
	if err := s.limit(ctx, "password-change", strconv.FormatInt(actor.ID, 10), 10, 10*time.Minute); err != nil {
		return err
	}
	var user legacy.User
	if err := s.db.WithContext(ctx).Take(&user, actor.ID).Error; err != nil {
		return authLookupError(err)
	}
	if user.Status != "ACTIVE" {
		return errDisabled
	}
	if in.Code != "" {
		if err := s.consumeCode(ctx, user.Phone, in.Code); err != nil {
			return err
		}
	}
	next, err := bcrypt.GenerateFromPassword([]byte(in.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockAuthDomain(tx, actor.ID); err != nil {
			return err
		}
		var current session
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id=? AND user_id=? AND revoked_at IS NULL AND expires_at>?", actor.SessionID, actor.ID, time.Now().UTC()).Take(&current).Error; err != nil {
			return authLookupError(err)
		}
		var row ugb.UserPassword
		lookup := tx.Where("user_id=?", actor.ID).Take(&row).Error
		if lookup != nil && !errors.Is(lookup, gorm.ErrRecordNotFound) {
			return lookup
		}
		if in.Code == "" {
			if lookup != nil || bcrypt.CompareHashAndPassword([]byte(row.PasswordHash), []byte(in.OldPassword)) != nil {
				return failure(400, "PASSWORD_OLD_MISMATCH", "原密码不正确")
			}
		}
		now := time.Now().UTC()
		row = ugb.UserPassword{UserID: actor.ID, PasswordHash: string(next), UpdatedAt: now}
		if err := tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "user_id"}}, DoUpdates: clause.AssignmentColumns([]string{"password_hash", "updated_at"})}).Create(&row).Error; err != nil {
			return err
		}
		return tx.Model(&session{}).Where("user_id=? AND id<>? AND revoked_at IS NULL", actor.ID, actor.SessionID).Updates(map[string]any{"revoked_at": now, "updated_at": now}).Error
	})
}

// validChangePassword：validChange密码。
func validChangePassword(value string) bool {
	return validPassword(value) && utf8.RuneCountInString(value) >= 8 && strings.TrimSpace(value) != ""
}
