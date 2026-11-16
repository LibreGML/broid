package party

import (
	"context"
	"errors"
	"time"

	"github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
)

// 文件 ugb-server/internal/party/membership.go — 本文件职责：membership（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/party/membership.go
// 搜: 语聊房 派对 上麦 座位 seat PARTY_ROOM_REVISION_CONFLICT BaseRevision BumpRevision 房间状态已更新 ActiveMember AnyMember AppendAudit CategoryByID ClaimSeat ClearRoomSeats Close CloseRoom CountActiveMembers CreateMember CreateRoom PART...
// API: （本文件无直接路由字符串）
// ERR: PARTY_MEMBER_STATE_INVALID PARTY_ROOM_FORBIDDEN PARTY_ROOM_FULL PARTY_ROOM_NOT_FOUND PARTY_ROOM_NOT_OPEN PARTY_ROOM_OWNER_REQUIRED
var (
	errRoomNotFound    = &serviceError{status: 404, errorCode: "PARTY_ROOM_NOT_FOUND", message: "派对房间不存在"}
	errRoomNotOpen     = &serviceError{status: 409, errorCode: "PARTY_ROOM_NOT_OPEN", message: "房间已关闭"}
	errRoomPassword    = &serviceError{status: 403, errorCode: "PARTY_ROOM_FORBIDDEN", message: "房间密码错误"}
	errRoomFull        = &serviceError{status: 409, errorCode: "PARTY_ROOM_FULL", message: "房间人数已满"}
	errOwnerRequired   = &serviceError{status: 403, errorCode: "PARTY_ROOM_OWNER_REQUIRED", message: "只有房主可以关闭房间"}
	errOwnerLeave      = &serviceError{status: 409, errorCode: "PARTY_MEMBER_STATE_INVALID", message: "房主不能直接离开，请先关闭房间"}
	errMemberDuplicate = errors.New("party: duplicate member row")
)

// membershipTx 接口：membershipTx（见实现）（≈ Java interface）。
type membershipTx interface {
	LockRoom(ctx context.Context, roomID int64) (*legacy.PartyRoom, error)
	ActiveMember(ctx context.Context, roomID, userID int64) (*legacy.PartyMember, error)
	AnyMember(ctx context.Context, roomID, userID int64) (*legacy.PartyMember, error)
	CountActiveMembers(ctx context.Context, roomID int64) (int64, error)
	CreateMember(ctx context.Context, member *legacy.PartyMember) error
	UpdateMember(ctx context.Context, member *legacy.PartyMember) error
	SeatByOccupant(ctx context.Context, roomID, memberID int64) (*legacy.PartySeat, error)
	ReleaseSeat(ctx context.Context, seatID int64) error
	ClearRoomSeats(ctx context.Context, roomID int64) error
	LeaveActiveMembers(ctx context.Context, roomID int64, leftAt time.Time) error
	BumpRevision(ctx context.Context, roomID int64) (int, error)
	CloseRoom(ctx context.Context, roomID int64, closedAt time.Time) (int, error)
	AppendAudit(ctx context.Context, event legacy.PartyAuditEvent) error

	// Seat-flow operations (T5.3). They reuse the same locked transaction.
	SeatByNumber(ctx context.Context, roomID int64, seatNo int) (*legacy.PartySeat, error)
	MemberByID(ctx context.Context, roomID, memberID int64) (*legacy.PartyMember, error)
	ClaimSeat(ctx context.Context, seatID, memberID int64, now time.Time) (bool, error)
	OccupySeat(ctx context.Context, seatID, memberID int64, now time.Time) error
	UpdateSeatStatus(ctx context.Context, seatID int64, status string, now time.Time) error
	UpdateSeatMuted(ctx context.Context, seatID int64, muted bool, now time.Time) error
	SetMemberHandRaised(ctx context.Context, memberID int64, raised bool, now time.Time) error
	SetMemberRoomMuted(ctx context.Context, memberID int64, muted bool, now time.Time) error

	// Read-only queries for the seat/hand lists (no FOR UPDATE, no OPEN gate).
	RoomByID(ctx context.Context, roomID int64) (*legacy.PartyRoom, error)
	SeatsByRoom(ctx context.Context, roomID int64) ([]SeatRow, error)
	RaisedHands(ctx context.Context, roomID int64) ([]HandRow, error)

	// Room creation (T4.5/T5.6 submit path).
	CategoryByID(ctx context.Context, categoryID string) (*legacy.PartyCategory, error)
	CreateRoom(ctx context.Context, room *legacy.PartyRoom) error
	CreateSeats(ctx context.Context, roomID int64, count int, now time.Time) error
	EnsureDefaultSeats(ctx context.Context, roomID int64, now time.Time) error
	UserProfile(ctx context.Context, userID int64) (*UserProfileSummary, error)
	// OpenRoomsByOwner：该用户全部 OPEN 房，按创建时间倒序，行锁防并发再建。
	OpenRoomsByOwner(ctx context.Context, ownerUserID int64) ([]legacy.PartyRoom, error)

	// Public-screen event feed (T5.4): audit rows joined with actor/target
	// nicknames and seat numbers, read-only.
	EventsAfter(ctx context.Context, roomID, afterID int64, limit int) ([]EventRow, error)

	// Room settings (T5.6): owner-scoped patch and detail read.
	UpdateRoomFields(ctx context.Context, roomID int64, fields map[string]any) error
	PreviewMembers(ctx context.Context, roomID int64, limit int) ([]previewUserRow, error)
	RoomExtra(ctx context.Context, roomID int64) (*roomExtraRow, error)
	UpsertRoomExtra(ctx context.Context, roomID int64, wallpaperURL *string, now time.Time) error
}

// EventRow 结构体：EventRow（见实现）。
type EventRow struct {
	legacy.PartyAuditEvent
	ActorNickname  string `gorm:"column:actorNickname"`
	TargetNickname string `gorm:"column:targetNickname"`
	SeatNo         *int   `gorm:"column:seatNo"`
}

// UserProfileSummary 结构体：用户Profile汇总。
type UserProfileSummary struct {
	UserID           int64
	Nickname         string
	AvatarID         *int64
	AvatarPath       *string
	AvatarUploadPath *string
}

// membershipStore 接口：membershipStore（见实现）（≈ Java interface）。
type membershipStore interface {
	Transact(ctx context.Context, fn func(tx membershipTx) error) error
}

// gormMembershipStore 结构体：gormMembershipStore（见实现）。
type gormMembershipStore struct{ db *gorm.DB }

// Transact：Transact（见实现）。
func (s gormMembershipStore) Transact(ctx context.Context, fn func(tx membershipTx) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(gormMembershipTx{db: tx})
	})
}

// gormMembershipTx 结构体：gormMembershipTx（见实现）。
type gormMembershipTx struct{ db *gorm.DB }

// LockRoom：锁房间。
func (t gormMembershipTx) LockRoom(ctx context.Context, roomID int64) (*legacy.PartyRoom, error) {
	var room legacy.PartyRoom
	err := t.db.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", roomID).First(&room).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errRoomNotFound
	}
	if err != nil {
		return nil, err
	}
	return &room, nil
}

// ActiveMember：Active成员。
func (t gormMembershipTx) ActiveMember(ctx context.Context, roomID, userID int64) (*legacy.PartyMember, error) {
	return t.memberByStatus(ctx, roomID, userID, "ACTIVE")
}

// AnyMember：Any成员。
func (t gormMembershipTx) AnyMember(ctx context.Context, roomID, userID int64) (*legacy.PartyMember, error) {
	return t.memberByStatus(ctx, roomID, userID, "")
}

// memberByStatus：成员By状态。
func (t gormMembershipTx) memberByStatus(ctx context.Context, roomID, userID int64, status string) (*legacy.PartyMember, error) {
	query := t.db.Where("roomId = ? AND userId = ?", roomID, userID)
	if status != "" {
		query = query.Where("status = ?", status)
	}
	var member legacy.PartyMember
	err := query.First(&member).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &member, nil
}

// CountActiveMembers：计数Active成员。
func (t gormMembershipTx) CountActiveMembers(ctx context.Context, roomID int64) (int64, error) {
	var count int64
	err := t.db.Model(&legacy.PartyMember{}).Where("roomId = ? AND status = ?", roomID, "ACTIVE").Count(&count).Error
	return count, err
}

// CreateMember：创建成员。
func (t gormMembershipTx) CreateMember(ctx context.Context, member *legacy.PartyMember) error {
	err := t.db.Create(member).Error
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return errMemberDuplicate
		}
		return err
	}
	return nil
}

// UpdateMember：更新成员。
func (t gormMembershipTx) UpdateMember(ctx context.Context, member *legacy.PartyMember) error {
	// Explicit column map: GORM skips zero-valued struct fields on Updates,
	// which would silently drop handRaised/roomMuted/leftAt resets.
	return t.db.Model(&legacy.PartyMember{}).Where("id = ?", member.ID).Updates(map[string]any{
		"role": member.Role, "status": member.Status, "handRaised": member.HandRaised,
		"roomMuted": member.RoomMuted, "joinedAt": member.JoinedAt, "leftAt": member.LeftAt,
		"updatedAt": member.UpdatedAt,
	}).Error
}

// SeatByOccupant：座位ByOccupant。
func (t gormMembershipTx) SeatByOccupant(ctx context.Context, roomID, memberID int64) (*legacy.PartySeat, error) {
	var seat legacy.PartySeat
	err := t.db.Where("roomId = ? AND occupantMemberId = ?", roomID, memberID).First(&seat).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &seat, nil
}

// ReleaseSeat：Release座位。
func (t gormMembershipTx) ReleaseSeat(ctx context.Context, seatID int64) error {
	return t.db.Model(&legacy.PartySeat{}).Where("id = ?", seatID).Updates(map[string]any{
		"occupantMemberId": nil, "occupiedAt": nil, "muted": false, "updatedAt": time.Now().UTC(),
	}).Error
}

// ClearRoomSeats：清空房间Seats。
func (t gormMembershipTx) ClearRoomSeats(ctx context.Context, roomID int64) error {
	return t.db.Model(&legacy.PartySeat{}).Where("roomId = ?", roomID).Updates(map[string]any{
		"occupantMemberId": nil, "occupiedAt": nil, "muted": false, "updatedAt": time.Now().UTC(),
	}).Error
}

// LeaveActiveMembers：离开Active成员。
func (t gormMembershipTx) LeaveActiveMembers(ctx context.Context, roomID int64, leftAt time.Time) error {
	return t.db.Model(&legacy.PartyMember{}).Where("roomId = ? AND status = ?", roomID, "ACTIVE").Updates(map[string]any{
		"status": "LEFT", "handRaised": false, "roomMuted": false, "leftAt": leftAt, "updatedAt": leftAt,
	}).Error
}

// BumpRevision：Bump乐观锁版本。
func (t gormMembershipTx) BumpRevision(ctx context.Context, roomID int64) (int, error) {
	if err := t.db.Model(&legacy.PartyRoom{}).Where("id = ?", roomID).Updates(map[string]any{
		"revision": gorm.Expr("revision + 1"), "updatedAt": time.Now().UTC(),
	}).Error; err != nil {
		return 0, err
	}
	return t.roomRevision(ctx, roomID)
}

// CloseRoom：关闭房间。
func (t gormMembershipTx) CloseRoom(ctx context.Context, roomID int64, closedAt time.Time) (int, error) {
	if err := t.db.Model(&legacy.PartyRoom{}).Where("id = ?", roomID).Updates(map[string]any{
		"status": "CLOSED", "closedAt": closedAt, "revision": gorm.Expr("revision + 1"), "updatedAt": closedAt,
	}).Error; err != nil {
		return 0, err
	}
	// 关掉房间后清掉「最近访问」，避免首页「回到房间」浮条指向已关闭房。
	_ = t.db.WithContext(ctx).Exec("DELETE FROM ugb_room_visit WHERE room_id = ?", roomID).Error
	return t.roomRevision(ctx, roomID)
}

// OpenRoomsByOwner：OpenRoomsByOwner：打开/Rooms/By/Owner。
func (t gormMembershipTx) OpenRoomsByOwner(ctx context.Context, ownerUserID int64) ([]legacy.PartyRoom, error) {
	var rooms []legacy.PartyRoom
	err := t.db.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("ownerUserId = ? AND status = ?", ownerUserID, "OPEN").
		Order("createdAt DESC, id DESC").
		Find(&rooms).Error
	if err != nil {
		return nil, err
	}
	return rooms, nil
}

// roomRevision：房间乐观锁版本。
func (t gormMembershipTx) roomRevision(ctx context.Context, roomID int64) (int, error) {
	var room legacy.PartyRoom
	if err := t.db.Select("revision").Where("id = ?", roomID).First(&room).Error; err != nil {
		return 0, err
	}
	return room.Revision, nil
}

// AppendAudit 写一条管理操作审计。
func (t gormMembershipTx) AppendAudit(ctx context.Context, event legacy.PartyAuditEvent) error {
	return t.db.Create(&event).Error
}

// SeatByNumber：座位ByNumber。
func (t gormMembershipTx) SeatByNumber(ctx context.Context, roomID int64, seatNo int) (*legacy.PartySeat, error) {
	var seat legacy.PartySeat
	err := t.db.Where("roomId = ? AND seatNo = ?", roomID, seatNo).First(&seat).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &seat, nil
}

// MemberByID：成员ByID。
func (t gormMembershipTx) MemberByID(ctx context.Context, roomID, memberID int64) (*legacy.PartyMember, error) {
	var member legacy.PartyMember
	err := t.db.Where("roomId = ? AND id = ?", roomID, memberID).First(&member).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &member, nil
}

// ClaimSeat：领取座位。
func (t gormMembershipTx) ClaimSeat(ctx context.Context, seatID, memberID int64, now time.Time) (bool, error) {
	result := t.db.Model(&legacy.PartySeat{}).Where(
		"id = ? AND status = ? AND occupantMemberId IS NULL", seatID, "OPEN",
	).Updates(map[string]any{
		"occupantMemberId": memberID, "occupiedAt": now, "muted": false, "updatedAt": now,
	})
	return result.RowsAffected == 1, result.Error
}

// OccupySeat：Occupy座位。
func (t gormMembershipTx) OccupySeat(ctx context.Context, seatID, memberID int64, now time.Time) error {
	return t.db.Model(&legacy.PartySeat{}).Where("id = ?", seatID).Updates(map[string]any{
		"occupantMemberId": memberID, "occupiedAt": now, "muted": false, "updatedAt": now,
	}).Error
}

// UpdateSeatStatus：更新座位状态。
func (t gormMembershipTx) UpdateSeatStatus(ctx context.Context, seatID int64, status string, now time.Time) error {
	return t.db.Model(&legacy.PartySeat{}).Where("id = ?", seatID).Updates(map[string]any{
		"status": status, "updatedAt": now,
	}).Error
}

// UpdateSeatMuted：更新座位Muted。
func (t gormMembershipTx) UpdateSeatMuted(ctx context.Context, seatID int64, muted bool, now time.Time) error {
	return t.db.Model(&legacy.PartySeat{}).Where("id = ?", seatID).Updates(map[string]any{
		"muted": muted, "updatedAt": now,
	}).Error
}

// SetMemberHandRaised：设置成员HandRaised。
func (t gormMembershipTx) SetMemberHandRaised(ctx context.Context, memberID int64, raised bool, now time.Time) error {
	return t.db.Model(&legacy.PartyMember{}).Where("id = ?", memberID).Updates(map[string]any{
		"handRaised": raised, "updatedAt": now,
	}).Error
}

// SetMemberRoomMuted：设置成员房间Muted。
func (t gormMembershipTx) SetMemberRoomMuted(ctx context.Context, memberID int64, muted bool, now time.Time) error {
	return t.db.Model(&legacy.PartyMember{}).Where("id = ?", memberID).Updates(map[string]any{
		"roomMuted": muted, "updatedAt": now,
	}).Error
}

// RoomByID：房间ByID。
func (t gormMembershipTx) RoomByID(ctx context.Context, roomID int64) (*legacy.PartyRoom, error) {
	var room legacy.PartyRoom
	err := t.db.Where("id = ?", roomID).First(&room).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &room, nil
}

// SeatsByRoom：SeatsBy房间。
func (t gormMembershipTx) SeatsByRoom(ctx context.Context, roomID int64) ([]SeatRow, error) {
	var rows []SeatRow
	err := t.db.Table("PartySeat AS s").
		Select(`s.id, s.roomId, s.seatNo, s.occupantMemberId, s.status, s.muted, s.occupiedAt, s.updatedAt,
			u.id AS occupantUserId, u.nickname AS occupantNickname, u.avatarId AS occupantAvatarId,
			avatar.path AS occupantAvatarPath, media.path AS occupantAvatarUploadPath`).
		Joins("LEFT JOIN PartyMember AS m ON m.id = s.occupantMemberId").
		Joins("LEFT JOIN User AS u ON u.id = m.userId").
		Joins("LEFT JOIN PlatformAvatar AS avatar ON avatar.id = u.avatarId AND avatar.enabled = ? AND avatar.deletedAt IS NULL", true).
		Joins("LEFT JOIN ugb_user_avatar AS ua ON ua.user_id = u.id").
		Joins("LEFT JOIN ugb_media AS media ON media.id = ua.media_id AND media.status = ?", "NORMAL").
		Where("s.roomId = ?", roomID).
		Order("s.seatNo ASC").Scan(&rows).Error
	return rows, err
}

// RaisedHands：RaisedHands（见实现）。
func (t gormMembershipTx) RaisedHands(ctx context.Context, roomID int64) ([]HandRow, error) {
	var rows []HandRow
	err := t.db.Table("PartyMember AS m").
		Select(`m.id AS memberId, m.userId AS userId, u.nickname AS nickname,
			avatar.path AS avatarPath, media.path AS avatarUploadPath`).
		Joins("JOIN User AS u ON u.id = m.userId").
		Joins("LEFT JOIN PlatformAvatar AS avatar ON avatar.id = u.avatarId AND avatar.enabled = ? AND avatar.deletedAt IS NULL", true).
		Joins("LEFT JOIN ugb_user_avatar AS ua ON ua.user_id = u.id").
		Joins("LEFT JOIN ugb_media AS media ON media.id = ua.media_id AND media.status = ?", "NORMAL").
		Where("m.roomId = ? AND m.status = ? AND m.handRaised = ?", roomID, "ACTIVE", true).
		Order("m.joinedAt ASC").Order("m.id ASC").Scan(&rows).Error
	return rows, err
}

// CategoryByID：CategoryByID（见实现）。
func (t gormMembershipTx) CategoryByID(ctx context.Context, categoryID string) (*legacy.PartyCategory, error) {
	var category legacy.PartyCategory
	err := t.db.Where("id = ?", categoryID).First(&category).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &category, nil
}

// CreateRoom 建私房并生成 6 位房间码。
func (t gormMembershipTx) CreateRoom(ctx context.Context, room *legacy.PartyRoom) error {
	return t.db.Create(room).Error
}

// CreateSeats：创建Seats。
func (t gormMembershipTx) CreateSeats(ctx context.Context, roomID int64, count int, now time.Time) error {
	if count <= 0 {
		return nil
	}
	seats := make([]legacy.PartySeat, count)
	for index := range seats {
		seats[index] = legacy.PartySeat{
			RoomID: roomID, SeatNo: index + 1, Status: "OPEN", Muted: false, UpdatedAt: now,
		}
	}
	return t.db.Create(&seats).Error
}

// EnsureDefaultSeats：确保DefaultSeats。
func (t gormMembershipTx) EnsureDefaultSeats(ctx context.Context, roomID int64, now time.Time) error {
	const defaultSeatCount = 8
	var existing []int
	if err := t.db.WithContext(ctx).Model(&legacy.PartySeat{}).
		Where("roomId = ?", roomID).Pluck("seatNo", &existing).Error; err != nil {
		return err
	}
	have := make(map[int]struct{}, len(existing))
	for _, no := range existing {
		have[no] = struct{}{}
	}
	missing := make([]legacy.PartySeat, 0, defaultSeatCount)
	for no := 1; no <= defaultSeatCount; no++ {
		if _, ok := have[no]; ok {
			continue
		}
		missing = append(missing, legacy.PartySeat{
			RoomID: roomID, SeatNo: no, Status: "OPEN", Muted: false, UpdatedAt: now,
		})
	}
	if len(missing) == 0 {
		return nil
	}
	return t.db.WithContext(ctx).Create(&missing).Error
}

// UserProfile：用户Profile。
func (t gormMembershipTx) UserProfile(ctx context.Context, userID int64) (*UserProfileSummary, error) {
	var row struct {
		UserID           int64   `gorm:"column:userId"`
		Nickname         string  `gorm:"column:nickname"`
		AvatarID         *int64  `gorm:"column:avatarId"`
		AvatarPath       *string `gorm:"column:avatarPath"`
		AvatarUploadPath *string `gorm:"column:avatarUploadPath"`
	}
	err := t.db.Table("User AS u").
		Select(`u.id AS userId, u.nickname AS nickname, u.avatarId AS avatarId,
			avatar.path AS avatarPath, media.path AS avatarUploadPath`).
		Joins("LEFT JOIN PlatformAvatar AS avatar ON avatar.id = u.avatarId AND avatar.enabled = ? AND avatar.deletedAt IS NULL", true).
		Joins("LEFT JOIN ugb_user_avatar AS ua ON ua.user_id = u.id").
		Joins("LEFT JOIN ugb_media AS media ON media.id = ua.media_id AND media.status = ?", "NORMAL").
		Where("u.id = ?", userID).
		// Take instead of First: First would infer the anonymous row's UserID
		// field as its primary key and emit an invalid ORDER BY u.userId.
		Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &UserProfileSummary{
		UserID: row.UserID, Nickname: row.Nickname, AvatarID: row.AvatarID,
		AvatarPath: row.AvatarPath, AvatarUploadPath: row.AvatarUploadPath,
	}, nil
}

// EventsAfter：EventsAfter（见实现）。
func (t gormMembershipTx) EventsAfter(ctx context.Context, roomID, afterID int64, limit int) ([]EventRow, error) {
	base := func(db *gorm.DB) *gorm.DB {
		return db.Table("PartyAuditEvent AS e").
			Select(`e.*, opUser.nickname AS actorNickname, tgUser.nickname AS targetNickname, s.seatNo AS seatNo`).
			Joins("LEFT JOIN PartyMember AS op ON op.id = e.operatorMemberId").
			Joins("LEFT JOIN User AS opUser ON opUser.id = op.userId").
			Joins("LEFT JOIN PartyMember AS tg ON tg.id = e.targetMemberId").
			Joins("LEFT JOIN User AS tgUser ON tgUser.id = tg.userId").
			Joins("LEFT JOIN PartySeat AS s ON s.id = e.targetSeatId").
			Where("e.roomId = ?", roomID)
	}
	var rows []EventRow
	var err error
	if afterID <= 0 {
		// First load: latest `limit` events, replayed in chronological order.
		err = base(t.db.WithContext(ctx)).Order("e.id DESC").Limit(limit).Scan(&rows).Error
		for i, j := 0, len(rows)-1; i < j; i, j = i+1, j-1 {
			rows[i], rows[j] = rows[j], rows[i]
		}
		return rows, err
	}
	err = base(t.db.WithContext(ctx)).Where("e.id > ?", afterID).Order("e.id ASC").Limit(limit).Scan(&rows).Error
	return rows, err
}

// UpdateRoomFields：更新房间Fields。
func (t gormMembershipTx) UpdateRoomFields(ctx context.Context, roomID int64, fields map[string]any) error {
	if len(fields) == 0 {
		return nil
	}
	return t.db.Model(&legacy.PartyRoom{}).Where("id = ?", roomID).Updates(fields).Error
}

// PreviewMembers：Preview成员。
func (t gormMembershipTx) PreviewMembers(ctx context.Context, roomID int64, limit int) ([]previewUserRow, error) {
	var rows []previewUserRow
	err := t.db.Table("PartyMember AS m").
		Select(`m.userId AS userId, u.nickname AS nickname, u.avatarId AS avatarId,
			avatar.path AS avatarPath, media.path AS avatarUploadPath`).
		Joins("JOIN User AS u ON u.id = m.userId").
		Joins("LEFT JOIN PlatformAvatar AS avatar ON avatar.id = u.avatarId AND avatar.enabled = ? AND avatar.deletedAt IS NULL", true).
		Joins("LEFT JOIN ugb_user_avatar AS ua ON ua.user_id = u.id").
		Joins("LEFT JOIN ugb_media AS media ON media.id = ua.media_id AND media.status = ?", "NORMAL").
		Where("m.roomId = ? AND m.status = ?", roomID, "ACTIVE").
		Order("m.joinedAt ASC").Order("m.id ASC").
		Limit(limit).Scan(&rows).Error
	return rows, err
}

// RoomExtra：房间Extra。
func (t gormMembershipTx) RoomExtra(ctx context.Context, roomID int64) (*roomExtraRow, error) {
	var row roomExtraRow
	err := t.db.WithContext(ctx).Where("room_id = ?", roomID).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// UpsertRoomExtra：Upsert房间Extra。
func (t gormMembershipTx) UpsertRoomExtra(ctx context.Context, roomID int64, wallpaperURL *string, now time.Time) error {
	row := roomExtraRow{RoomID: roomID, WallpaperURL: wallpaperURL, UpdatedAt: now}
	return t.db.WithContext(ctx).Save(&row).Error
}

// verifyRoomPassword：验签房间密码。
func verifyRoomPassword(hash *string, password string) error {
	if hash == nil || *hash == "" || password == "" {
		return errRoomPassword
	}
	if bcrypt.CompareHashAndPassword([]byte(*hash), []byte(password)) != nil {
		return errRoomPassword
	}
	return nil
}

// memberRole：成员角色。
func memberRole(room *legacy.PartyRoom, userID int64) string {
	if room.OwnerUserID == userID {
		return "OWNER"
	}
	return "MEMBER"
}

// sessionSnapshot：会话/对局Snapshot。
func sessionSnapshot(room *legacy.PartyRoom, member *legacy.PartyMember, revision int) RoomSessionSnapshot {
	joinedAt := member.JoinedAt
	// Always derive role from room ownership so stale MEMBER rows still report OWNER for the host.
	role := memberRole(room, member.UserID)
	return RoomSessionSnapshot{
		RoomID: idString(room.ID), RTCRoomKey: room.RTCRoomKey, Role: role,
		MemberID: idString(member.ID), MemberStatus: member.Status, RoomStatus: room.Status,
		Revision: revision, JoinedAt: &joinedAt,
	}
}

// auditMetadata：审核Metadata。
func auditMetadata(rejoined bool) string {
	if rejoined {
		return `{"rejoined":true}`
	}
	return "{}"
}

// Join：加入。
func (s *Service) Join(ctx context.Context, roomID, userID int64, password string) (RoomSessionSnapshot, error) {
	var snapshot RoomSessionSnapshot
	err := s.membership.Transact(ctx, func(tx membershipTx) error {
		room, err := tx.LockRoom(ctx, roomID)
		if err != nil {
			return err
		}
		if room.Status != "OPEN" {
			return errRoomNotOpen
		}
		if err := tx.EnsureDefaultSeats(ctx, roomID, time.Now().UTC()); err != nil {
			return err
		}
		active, err := tx.ActiveMember(ctx, roomID, userID)
		if err != nil {
			return err
		}
		if active != nil {
			snapshot = sessionSnapshot(room, active, room.Revision)
			return nil
		}
		// Current membership and actual room ownership are already authenticated
		// authority. Former non-owner members must prove the current password again.
		if room.Visibility == "PRIVATE" && room.OwnerUserID != userID {
			if err := verifyRoomPassword(room.PasswordHash, password); err != nil {
				return err
			}
		}
		count, err := tx.CountActiveMembers(ctx, roomID)
		if err != nil {
			return err
		}
		if room.Capacity > 0 && count >= int64(room.Capacity) {
			return errRoomFull
		}
		now := time.Now().UTC()
		previous, err := tx.AnyMember(ctx, roomID, userID)
		if err != nil {
			return err
		}
		role := memberRole(room, userID)
		rejoined := previous != nil
		var member *legacy.PartyMember
		if rejoined {
			previous.Role = role
			previous.Status = "ACTIVE"
			previous.HandRaised = false
			previous.RoomMuted = false
			previous.JoinedAt = now
			previous.LeftAt = nil
			previous.UpdatedAt = now
			member = previous
			if err := tx.UpdateMember(ctx, member); err != nil {
				return err
			}
		} else {
			member = &legacy.PartyMember{
				RoomID: roomID, UserID: userID, Role: role, Status: "ACTIVE",
				JoinedAt: now, UpdatedAt: now,
			}
			if err := tx.CreateMember(ctx, member); err != nil {
				if !errors.Is(err, errMemberDuplicate) {
					return err
				}
				// A concurrent join won the (roomId,userId) unique race;
				// fall back to that row instead of failing the request.
				winner, queryErr := tx.AnyMember(ctx, roomID, userID)
				if queryErr != nil {
					return queryErr
				}
				if winner == nil {
					return errMemberDuplicate
				}
				member = winner
			}
		}
		revision, err := tx.BumpRevision(ctx, roomID)
		if err != nil {
			return err
		}
		event := legacy.PartyAuditEvent{
			RoomID: roomID, OperatorMemberID: &member.ID, TargetMemberID: &member.ID,
			Action: "MEMBER_JOINED", MetadataJSON: auditMetadata(rejoined), CreatedAt: now,
		}
		if err := tx.AppendAudit(ctx, event); err != nil {
			return err
		}
		snapshot = sessionSnapshot(room, member, revision)
		return nil
	})
	return snapshot, err
}

// Leave：离开。
func (s *Service) Leave(ctx context.Context, roomID, userID int64) (RoomSessionSnapshot, error) {
	var snapshot RoomSessionSnapshot
	err := s.membership.Transact(ctx, func(tx membershipTx) error {
		room, err := tx.LockRoom(ctx, roomID)
		if err != nil {
			return err
		}
		member, err := tx.ActiveMember(ctx, roomID, userID)
		if err != nil {
			return err
		}
		if member == nil {
			snapshot = RoomSessionSnapshot{
				RoomID: idString(roomID), RTCRoomKey: room.RTCRoomKey,
				MemberStatus: "LEFT", RoomStatus: room.Status, Revision: room.Revision,
			}
			return nil
		}
		if room.OwnerUserID == userID {
			return errOwnerLeave
		}
		now := time.Now().UTC()
		seat, err := tx.SeatByOccupant(ctx, roomID, member.ID)
		if err != nil {
			return err
		}
		if seat != nil {
			if err := tx.ReleaseSeat(ctx, seat.ID); err != nil {
				return err
			}
			event := legacy.PartyAuditEvent{
				RoomID: roomID, OperatorMemberID: &member.ID, TargetMemberID: &member.ID,
				TargetSeatID: &seat.ID, Action: "SEAT_RELEASED", MetadataJSON: "{}", CreatedAt: now,
			}
			if err := tx.AppendAudit(ctx, event); err != nil {
				return err
			}
		}
		member.Status = "LEFT"
		member.HandRaised = false
		member.RoomMuted = false
		member.LeftAt = &now
		member.UpdatedAt = now
		if err := tx.UpdateMember(ctx, member); err != nil {
			return err
		}
		revision, err := tx.BumpRevision(ctx, roomID)
		if err != nil {
			return err
		}
		event := legacy.PartyAuditEvent{
			RoomID: roomID, OperatorMemberID: &member.ID, TargetMemberID: &member.ID,
			Action: "MEMBER_LEFT", MetadataJSON: "{}", CreatedAt: now,
		}
		if err := tx.AppendAudit(ctx, event); err != nil {
			return err
		}
		snapshot = sessionSnapshot(room, member, revision)
		return nil
	})
	return snapshot, err
}

// Close：关闭。
func (s *Service) Close(ctx context.Context, roomID, userID int64) (RoomSessionSnapshot, error) {
	var snapshot RoomSessionSnapshot
	err := s.membership.Transact(ctx, func(tx membershipTx) error {
		room, err := tx.LockRoom(ctx, roomID)
		if err != nil {
			return err
		}
		if room.Status != "OPEN" {
			snapshot = RoomSessionSnapshot{
				RoomID: idString(roomID), RTCRoomKey: room.RTCRoomKey,
				RoomStatus: room.Status, Revision: room.Revision,
			}
			return nil
		}
		if room.OwnerUserID != userID {
			return errOwnerRequired
		}
		now := time.Now().UTC()
		if err := tx.ClearRoomSeats(ctx, roomID); err != nil {
			return err
		}
		if err := tx.LeaveActiveMembers(ctx, roomID, now); err != nil {
			return err
		}
		revision, err := tx.CloseRoom(ctx, roomID, now)
		if err != nil {
			return err
		}
		var operatorID *int64
		ownerRow, err := tx.AnyMember(ctx, roomID, userID)
		if err != nil {
			return err
		}
		if ownerRow != nil {
			operatorID = &ownerRow.ID
		}
		event := legacy.PartyAuditEvent{
			RoomID: roomID, OperatorMemberID: operatorID,
			Action: "ROOM_CLOSED", MetadataJSON: "{}", CreatedAt: now,
		}
		if err := tx.AppendAudit(ctx, event); err != nil {
			return err
		}
		snapshot = RoomSessionSnapshot{
			RoomID: idString(roomID), RTCRoomKey: room.RTCRoomKey,
			RoomStatus: "CLOSED", Revision: revision,
		}
		return nil
	})
	return snapshot, err
}
