package party

import (
	"context"
	"encoding/json"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
)

// 文件 ugb-server/internal/party/settings.go — 本文件职责：settings（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/party/settings.go
// 搜: 语聊房 派对 上麦 座位 seat PARTY_ROOM_REVISION_CONFLICT BaseRevision BumpRevision 房间状态已更新 RoomDetail TableName UpdateSettings UpdateSettingsRequest PARTY_ROOM_OWNER_REQUIRED VALIDATION_FAILED ugb_party_room_extra
// API: （本文件无直接路由字符串）
// ERR: PARTY_ROOM_OWNER_REQUIRED PARTY_ROOM_REVISION_CONFLICT VALIDATION_FAILED
// 表: ugb_party_room_extra
// previewUserRow 结构体：preview用户Row。
type previewUserRow struct {
	UserID           int64   `gorm:"column:userId"`
	Nickname         string  `gorm:"column:nickname"`
	AvatarID         *int64  `gorm:"column:avatarId"`
	AvatarPath       *string `gorm:"column:avatarPath"`
	AvatarUploadPath *string `gorm:"column:avatarUploadPath"`
}

var (
	errRevisionConflict  = &serviceError{status: 409, errorCode: "PARTY_ROOM_REVISION_CONFLICT", message: "房间状态已更新，请刷新后重试"}
	errNoChanges         = &serviceError{status: 400, errorCode: "VALIDATION_FAILED", message: "未提供任何修改项"}
	errEditOwnerRequired = &serviceError{status: 403, errorCode: "PARTY_ROOM_OWNER_REQUIRED", message: "只有房主可以修改房间设置"}
)

// RoomDetail：房间Detail。
func (s *Service) RoomDetail(ctx context.Context, roomID int64, viewers ...int64) (Room, error) {
	var result Room
	err := s.membership.Transact(ctx, func(tx membershipTx) error {
		room, err := tx.LockRoom(ctx, roomID)
		if err != nil {
			return err
		}
		if err := requireRoomRead(ctx, tx, room, viewers); err != nil {
			return err
		}
		if room.Status != "OPEN" {
			return errRoomNotOpen
		}
		result, err = presentRoomDetail(ctx, tx, room)
		return err
	})
	return result, err
}

// presentRoomDetail：present房间Detail。
func presentRoomDetail(ctx context.Context, tx membershipTx, room *legacy.PartyRoom) (Room, error) {
	profile, err := tx.UserProfile(ctx, room.OwnerUserID)
	if err != nil {
		return Room{}, err
	}
	nickname := ""
	var avatarID *int64
	var avatarPath *string
	var avatarUploadPath *string
	if profile != nil {
		nickname = profile.Nickname
		avatarID = profile.AvatarID
		avatarPath = profile.AvatarPath
		avatarUploadPath = profile.AvatarUploadPath
	}
	members, err := tx.PreviewMembers(ctx, room.ID, 5)
	if err != nil {
		return Room{}, err
	}
	count, err := tx.CountActiveMembers(ctx, room.ID)
	if err != nil {
		return Room{}, err
	}
	preview := make([]PreviewUser, 0, len(members))
	for _, row := range members {
		preview = append(preview, previewUser(row.UserID, row.Nickname, row.AvatarID, row.AvatarPath, row.AvatarUploadPath))
	}
	var wallpaper *string
	if extra, err := tx.RoomExtra(ctx, room.ID); err != nil {
		return Room{}, err
	} else if extra != nil && extra.WallpaperURL != nil && *extra.WallpaperURL != "" {
		wallpaper = safeMediaURL(extra.WallpaperURL)
	}
	return Room{
		ID: idString(room.ID), OwnerUserID: idString(room.OwnerUserID),
		Title: room.Title, Category: room.Category, CoverURL: safeMediaURL(room.CoverURL),
		WallpaperURL: wallpaper,
		Announcement: room.Announcement, Status: room.Status, Visibility: room.Visibility,
		Capacity: room.Capacity, SeatCount: room.SeatCount, RTCRoomKey: room.RTCRoomKey,
		CreatedAt: room.CreatedAt, UpdatedAt: room.UpdatedAt, Revision: room.Revision,
		Owner:         previewUser(room.OwnerUserID, nickname, avatarID, avatarPath, avatarUploadPath),
		ListenerCount: int(count), PreviewMembers: preview,
	}, nil
}

// UpdateSettingsRequest 结构体：更新SettingsRequest。
type UpdateSettingsRequest struct {
	BaseRevision int
	Title        *string
	Announcement *string
	Visibility   *string
	Password     *string
	Capacity     *int
	CoverURL     *string
	WallpaperURL *string
}

// roomExtraRow 结构体：房间ExtraRow。
type roomExtraRow struct {
	RoomID       int64     `gorm:"column:room_id;primaryKey"`
	WallpaperURL *string   `gorm:"column:wallpaper_url"`
	UpdatedAt    time.Time `gorm:"column:updated_at"`
}

// TableName GORM 表名（≈ @Table）。
func (roomExtraRow) TableName() string { return "ugb_party_room_extra" }

// UpdateSettings：更新Settings。
func (s *Service) UpdateSettings(ctx context.Context, roomID, userID int64, request UpdateSettingsRequest) (Room, error) {
	var result Room
	err := s.membership.Transact(ctx, func(tx membershipTx) error {
		room, err := tx.LockRoom(ctx, roomID)
		if err != nil {
			return err
		}
		if room.Status != "OPEN" {
			return errRoomNotOpen
		}
		if room.OwnerUserID != userID {
			return errEditOwnerRequired
		}
		if request.BaseRevision != room.Revision {
			return errRevisionConflict
		}

		fields := map[string]any{}
		changed := []string{}
		now := time.Now().UTC()

		if request.Title != nil {
			title := *request.Title
			if l := runeLen(title); l < 1 || l > 100 {
				return invalidRoomConfig("房间标题不合法")
			}
			fields["title"] = title
			changed = append(changed, "title")
		}
		if request.Announcement != nil {
			announcement := *request.Announcement
			if runeLen(announcement) > 1000 {
				return invalidRoomConfig("房间公告不合法")
			}
			fields["announcement"] = announcement
			changed = append(changed, "announcement")
		}
		if request.CoverURL != nil {
			cover := *request.CoverURL
			if runeLen(cover) > 500 {
				return invalidRoomConfig("封面地址不合法")
			}
			fields["coverUrl"] = cover
			changed = append(changed, "coverUrl")
		}
		wallpaperTouched := false
		if request.WallpaperURL != nil {
			wall := *request.WallpaperURL
			if runeLen(wall) > 500 {
				return invalidRoomConfig("壁纸地址不合法")
			}
			var wallPtr *string
			if wall != "" {
				wallPtr = &wall
			}
			if err := tx.UpsertRoomExtra(ctx, roomID, wallPtr, now); err != nil {
				return err
			}
			wallpaperTouched = true
			changed = append(changed, "wallpaperUrl")
		}
		if request.Capacity != nil {
			capacity := *request.Capacity
			if capacity < 1 || capacity < room.SeatCount {
				return invalidRoomConfig("房间容量不能小于麦位数量")
			}
			active, err := tx.CountActiveMembers(ctx, roomID)
			if err != nil {
				return err
			}
			if int64(capacity) < active {
				return invalidRoomConfig("房间容量不能小于当前在房人数")
			}
			fields["capacity"] = capacity
			changed = append(changed, "capacity")
		}
		switch {
		case request.Visibility != nil && *request.Visibility == "PRIVATE":
			password := ""
			if request.Password != nil {
				password = *request.Password
			}
			if password == "" && (room.PasswordHash == nil || *room.PasswordHash == "") {
				return invalidRoomConfig("私密房必须设置密码")
			}
			if password != "" {
				if runeLen(password) > 64 {
					return invalidRoomConfig("房间密码不合法")
				}
				hash, hashErr := bcrypt.GenerateFromPassword([]byte(password), 12)
				if hashErr != nil {
					return hashErr
				}
				hashed := string(hash)
				fields["passwordHash"] = hashed
			}
			fields["visibility"] = "PRIVATE"
			changed = append(changed, "visibility")
		case request.Visibility != nil && *request.Visibility == "PUBLIC":
			if request.Password != nil && *request.Password != "" {
				return invalidRoomConfig("公开房不能设置密码")
			}
			fields["visibility"] = "PUBLIC"
			fields["passwordHash"] = nil
			changed = append(changed, "visibility")
		case request.Visibility == nil && request.Password != nil && *request.Password != "":
			// Password change while staying PRIVATE.
			if room.Visibility != "PRIVATE" {
				return invalidRoomConfig("公开房不能设置密码")
			}
			if runeLen(*request.Password) > 64 {
				return invalidRoomConfig("房间密码不合法")
			}
			hash, hashErr := bcrypt.GenerateFromPassword([]byte(*request.Password), 12)
			if hashErr != nil {
				return hashErr
			}
			hashed := string(hash)
			fields["passwordHash"] = hashed
			changed = append(changed, "password")
		}

		if len(changed) == 0 {
			return errNoChanges
		}
		if len(fields) > 0 {
			fields["updatedAt"] = now
			if err := tx.UpdateRoomFields(ctx, roomID, fields); err != nil {
				return err
			}
		} else if wallpaperTouched {
			// wallpaper-only: still bump PartyRoom.updatedAt for list/session refresh
			if err := tx.UpdateRoomFields(ctx, roomID, map[string]any{"updatedAt": now}); err != nil {
				return err
			}
		}
		revision, err := tx.BumpRevision(ctx, roomID)
		if err != nil {
			return err
		}
		metadata, metaErr := json.Marshal(map[string]any{"fields": changed})
		if metaErr != nil {
			metadata = []byte("{}")
		}
		var operatorMemberID *int64
		operator, err := tx.ActiveMember(ctx, roomID, userID)
		if err != nil {
			return err
		}
		if operator != nil {
			operatorMemberID = &operator.ID
		}
		event := legacy.PartyAuditEvent{
			RoomID: roomID, OperatorMemberID: operatorMemberID,
			Action: "ROOM_UPDATED", MetadataJSON: string(metadata), CreatedAt: now,
		}
		if err := tx.AppendAudit(ctx, event); err != nil {
			return err
		}
		updated, err := tx.RoomByID(ctx, roomID)
		if err != nil {
			return err
		}
		if updated == nil {
			return errRoomNotFound
		}
		updated.Revision = revision
		result, err = presentRoomDetail(ctx, tx, updated)
		return err
	})
	return result, err
}
