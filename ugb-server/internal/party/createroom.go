package party

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/yougeban/ugb-server/internal/store/mysql/legacy"
)

// 文件 ugb-server/internal/party/createroom.go — 本文件职责：createroom（见实现）（包内拆分实现）。
// 定位：全局搜索本文件 LOC: 行，或下方 搜:/ERR:/API: 关键词。
// LOC: ugb-server/internal/party/createroom.go
// 搜: 语聊房 派对 上麦 座位 seat PARTY_ROOM_REVISION_CONFLICT BaseRevision BumpRevision 房间状态已更新 CoverCatalog CreateRoom MyOpenRoom /api/party/media/room-covers/ PARTY_CATEGORY_INVALID PARTY_ROOM_ALREADY_OPEN VALIDATION_FAILED
// API: /api/party/media/room-covers/
// ERR: PARTY_CATEGORY_INVALID PARTY_ROOM_ALREADY_OPEN VALIDATION_FAILED
// 语聊房封面池：建房未选手动封面时按分类随机，避免列表同质化。
var (
	goddessCoverFiles = []string{
		"room_cover_g01.png", "room_cover_g02.png", "room_cover_g03.png",
		"room_cover_goddess_01.png", "room_cover_m01.png", "room_cover_m03.png",
	}
	godCoverFiles = []string{
		"room_cover_b01.png", "room_cover_b02.png", "room_cover_guys_01.png",
		"room_cover_m02.png", "room_cover_portrait_a.png", "room_cover_portrait_b.png",
	}
	allCoverFiles = []string{
		"room_cover_g01.png", "room_cover_g02.png", "room_cover_g03.png",
		"room_cover_b01.png", "room_cover_b02.png",
		"room_cover_m01.png", "room_cover_m02.png", "room_cover_m03.png",
		"room_cover_goddess_01.png", "room_cover_guys_01.png",
		"room_cover_portrait_a.png", "room_cover_portrait_b.png", "room_cover_sing_01.png",
	}
)

// pickCoverFile：pickCoverFile（见实现）。
func pickCoverFile(pool []string) string {
	if len(pool) == 0 {
		return "room_cover_m01.png"
	}
	var b [1]byte
	if _, err := rand.Read(b[:]); err != nil {
		return pool[0]
	}
	return pool[int(b[0])%len(pool)]
}

// defaultRoomCoverURL 按分类从封面池随机（公开静态路由）。
func defaultRoomCoverURL(category string) *string {
	pool := allCoverFiles
	switch strings.ToUpper(strings.TrimSpace(category)) {
	case "GODDESS":
		pool = goddessCoverFiles
	case "GOD":
		pool = godCoverFiles
	}
	url := "/api/party/media/room-covers/" + pickCoverFile(pool)
	return &url
}

// CoverCatalog 返回可选封面 URL 列表（建房选图）。
// CoverCatalog：Cover目录。
func CoverCatalog() []string {
	out := make([]string, 0, len(allCoverFiles))
	for _, file := range allCoverFiles {
		out = append(out, "/api/party/media/room-covers/"+file)
	}
	return out
}

var errCategoryInvalid = &serviceError{status: 400, errorCode: "PARTY_CATEGORY_INVALID", message: "派对分类不存在或已停用"}

// 一人仅一间 OPEN：再建返回冲突，避免静默复用误导用户「又建了一间」。
var errRoomAlreadyOpen = &serviceError{
	status: 409, errorCode: "PARTY_ROOM_ALREADY_OPEN",
	message: "你已有一个进行中的语聊房，请先进入或关闭后再创建",
}

// invalidRoomConfig：invalid房间配置。
func invalidRoomConfig(message string) *serviceError {
	return &serviceError{status: 400, errorCode: "VALIDATION_FAILED", message: message}
}

// randomRoomKey：random房间Key。
func randomRoomKey() (string, error) {
	buffer := make([]byte, 16)
	if _, err := rand.Read(buffer); err != nil {
		return "", err
	}
	return "party-" + hex.EncodeToString(buffer), nil
}

// CreateRoom 建私房并生成 6 位房间码。
func (s *Service) CreateRoom(ctx context.Context, userID int64, request CreateRoomRequest) (Room, error) {
	var result Room
	err := s.membership.Transact(ctx, func(tx membershipTx) error {
		if err := validateCreateRequest(request); err != nil {
			return err
		}
		if request.Capacity < request.SeatCount {
			return invalidRoomConfig("房间容量不能小于麦位数量")
		}
		if request.Visibility == "PRIVATE" && request.Password == "" {
			return invalidRoomConfig("私密房必须设置密码")
		}
		if request.Visibility == "PUBLIC" && request.Password != "" {
			return invalidRoomConfig("公开房不能设置密码")
		}
		category, err := tx.CategoryByID(ctx, request.Category)
		if err != nil {
			return err
		}
		if category == nil || !category.Enabled {
			return errCategoryInvalid
		}
		now := time.Now().UTC()
		// 一人仅一间 OPEN：已有则拒绝再建；多余僵尸房顺带关掉。
		opens, openErr := tx.OpenRoomsByOwner(ctx, userID)
		if openErr != nil {
			return openErr
		}
		if len(opens) > 0 {
			for i := 1; i < len(opens); i++ {
				if err := forceCloseOpenRoomTx(ctx, tx, opens[i].ID, userID, now); err != nil {
					return err
				}
			}
			return errRoomAlreadyOpen
		}
		var passwordHash *string
		if request.Visibility == "PRIVATE" {
			hash, hashErr := bcrypt.GenerateFromPassword([]byte(request.Password), 12)
			if hashErr != nil {
				return hashErr
			}
			hashed := string(hash)
			passwordHash = &hashed
		}
		roomKey, keyErr := randomRoomKey()
		if keyErr != nil {
			return keyErr
		}
		coverURL := request.CoverURL
		if coverURL == nil || strings.TrimSpace(*coverURL) == "" {
			coverURL = defaultRoomCoverURL(request.Category)
		}
		room := &legacy.PartyRoom{
			OwnerUserID: userID, Title: request.Title, Category: request.Category,
			CoverURL: coverURL, Announcement: request.Announcement,
			Status: "OPEN", Visibility: request.Visibility, PasswordHash: passwordHash,
			Capacity: request.Capacity, SeatCount: request.SeatCount, RTCRoomKey: roomKey,
			CreatedAt: now, UpdatedAt: now,
		}
		if err := tx.CreateRoom(ctx, room); err != nil {
			return err
		}
		member := &legacy.PartyMember{
			RoomID: room.ID, UserID: userID, Role: "OWNER", Status: "ACTIVE",
			JoinedAt: now, UpdatedAt: now,
		}
		if err := tx.CreateMember(ctx, member); err != nil {
			return err
		}
		if err := tx.CreateSeats(ctx, room.ID, request.SeatCount, now); err != nil {
			return err
		}
		// 房主默认占主持位（seatNo=1），对齐 CUCU 建房即上麦主持位体验。
		hostSeat, seatErr := tx.SeatByNumber(ctx, room.ID, 1)
		if seatErr != nil {
			return seatErr
		}
		if hostSeat != nil {
			claimed, claimErr := tx.ClaimSeat(ctx, hostSeat.ID, member.ID, now)
			if claimErr != nil {
				return claimErr
			}
			if claimed {
				seatEvent := legacy.PartyAuditEvent{
					RoomID: room.ID, OperatorMemberID: &member.ID, TargetMemberID: &member.ID,
					TargetSeatID: &hostSeat.ID, Action: "SEAT_ASSIGNED", MetadataJSON: "{}", CreatedAt: now,
				}
				if err := tx.AppendAudit(ctx, seatEvent); err != nil {
					return err
				}
			}
		}
		event := legacy.PartyAuditEvent{
			RoomID: room.ID, OperatorMemberID: &member.ID, TargetMemberID: &member.ID,
			Action: "ROOM_CREATED", MetadataJSON: "{}", CreatedAt: now,
		}
		if err := tx.AppendAudit(ctx, event); err != nil {
			return err
		}
		profile, err := tx.UserProfile(ctx, userID)
		if err != nil {
			return err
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
		owner := previewUser(userID, nickname, avatarID, avatarPath, avatarUploadPath)
		result = Room{
			ID: idString(room.ID), OwnerUserID: idString(userID),
			Title: room.Title, Category: room.Category, CoverURL: safeMediaURL(room.CoverURL),
			Announcement: room.Announcement, Status: room.Status, Visibility: room.Visibility,
			Capacity: room.Capacity, SeatCount: room.SeatCount, RTCRoomKey: room.RTCRoomKey,
			CreatedAt: room.CreatedAt, UpdatedAt: room.UpdatedAt, Revision: room.Revision,
			Owner:         owner,
			ListenerCount: 1,
			PreviewMembers: []PreviewUser{
				{
					ID: owner.ID, Nickname: owner.Nickname, AvatarID: owner.AvatarID, AvatarURL: owner.AvatarURL,
				},
			},
		}
		return nil
	})
	if err != nil {
		return Room{}, err
	}
	return result, nil
}

// validateCreateRequest：校验创建Request。
func validateCreateRequest(request CreateRoomRequest) error {
	if length := runeLen(request.Title); length < 1 || length > 100 {
		return invalidRoomConfig("房间标题不合法")
	}
	if length := runeLen(request.Category); length < 1 || length > 32 {
		return invalidRoomConfig("房间分类不合法")
	}
	if request.CoverURL != nil && runeLen(*request.CoverURL) > 500 {
		return invalidRoomConfig("封面地址不合法")
	}
	if request.Announcement != nil && runeLen(*request.Announcement) > 1000 {
		return invalidRoomConfig("房间公告不合法")
	}
	if request.Visibility != "PUBLIC" && request.Visibility != "PRIVATE" {
		return invalidRoomConfig("房间可见性不合法")
	}
	if request.Capacity < 1 || request.SeatCount < 1 || request.SeatCount > 8 {
		return invalidRoomConfig("麦位数量必须是 1 至 8")
	}
	if request.Visibility == "PRIVATE" && runeLen(request.Password) > 64 {
		return invalidRoomConfig("房间密码不合法")
	}
	return nil
}

// runeLen：runeLen（见实现）。
func runeLen(value string) int {
	return len([]rune(value))
}

// forceCloseOpenRoomTx 在建房事务内关掉多余 OPEN 房（清麦/成员/状态/审计）。
func forceCloseOpenRoomTx(ctx context.Context, tx membershipTx, roomID, operatorUserID int64, now time.Time) error {
	room, err := tx.LockRoom(ctx, roomID)
	if err != nil {
		return err
	}
	if room.Status != "OPEN" {
		return nil
	}
	if err := tx.ClearRoomSeats(ctx, roomID); err != nil {
		return err
	}
	if err := tx.LeaveActiveMembers(ctx, roomID, now); err != nil {
		return err
	}
	if _, err := tx.CloseRoom(ctx, roomID, now); err != nil {
		return err
	}
	var operatorID *int64
	if ownerRow, err := tx.AnyMember(ctx, roomID, operatorUserID); err != nil {
		return err
	} else if ownerRow != nil {
		operatorID = &ownerRow.ID
	}
	return tx.AppendAudit(ctx, legacy.PartyAuditEvent{
		RoomID: roomID, OperatorMemberID: operatorID,
		Action: "ROOM_CLOSED", MetadataJSON: "{}", CreatedAt: now,
	})
}

// MyOpenRoom 返回当前用户最新一间 OPEN 房；没有则 room=nil。供建房入口预检。
// MyOpenRoom：My打开房间。
func (s *Service) MyOpenRoom(ctx context.Context, userID int64) (*Room, error) {
	var out *Room
	err := s.membership.Transact(ctx, func(tx membershipTx) error {
		opens, openErr := tx.OpenRoomsByOwner(ctx, userID)
		if openErr != nil {
			return openErr
		}
		if len(opens) == 0 {
			return nil
		}
		built, buildErr := roomViewFromExisting(ctx, tx, &opens[0])
		if buildErr != nil {
			return buildErr
		}
		out = &built
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// roomViewFromExisting：roomViewFromExisting：房间/View/From/Existing。
func roomViewFromExisting(ctx context.Context, tx membershipTx, room *legacy.PartyRoom) (Room, error) {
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
	owner := previewUser(room.OwnerUserID, nickname, avatarID, avatarPath, avatarUploadPath)
	listeners, err := tx.CountActiveMembers(ctx, room.ID)
	if err != nil {
		return Room{}, err
	}
	return Room{
		ID: idString(room.ID), OwnerUserID: idString(room.OwnerUserID),
		Title: room.Title, Category: room.Category, CoverURL: safeMediaURL(room.CoverURL),
		Announcement: room.Announcement, Status: room.Status, Visibility: room.Visibility,
		Capacity: room.Capacity, SeatCount: room.SeatCount, RTCRoomKey: room.RTCRoomKey,
		CreatedAt: room.CreatedAt, UpdatedAt: room.UpdatedAt, Revision: room.Revision,
		Owner:         owner,
		ListenerCount: int(listeners),
		PreviewMembers: []PreviewUser{
			{ID: owner.ID, Nickname: owner.Nickname, AvatarID: owner.AvatarID, AvatarURL: owner.AvatarURL},
		},
	}, nil
}
