package ugb

import "time"

// 文件 ugb-server/internal/store/mysql/ugb/match.go — 本文件职责：匹配（包内拆分实现）。
// 定位：出问题先看本文件导出函数/类型；包级说明见 package 注释或 doc.go。
// MatchTicket 匹配排队票。
type MatchTicket struct {
	ID         int64     `gorm:"column:id;primaryKey;autoIncrement"`
	UserID     int64     `gorm:"column:user_id;not null"`
	GameType   string    `gorm:"column:game_type;size:16;not null"`
	Mode       string    `gorm:"column:mode;size:16;not null"`
	PartyID    *int64    `gorm:"column:party_id"`
	Status     string    `gorm:"column:status;size:16;not null;default:QUEUED"`
	GameID     *int64    `gorm:"column:game_id"`
	LastSeenAt time.Time `gorm:"column:last_seen_at"`
	CreatedAt  time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt  time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

// TableName GORM 表名（≈ @Table）。
func (MatchTicket) TableName() string { return "ugb_match_ticket" }

// MatchParty 匹配队伍。
type MatchParty struct {
	ID        int64     `gorm:"column:id;primaryKey;autoIncrement"`
	GameType  string    `gorm:"column:game_type;size:16;not null"`
	LeaderID  int64     `gorm:"column:leader_id;not null"`
	Status    string    `gorm:"column:status;size:16;not null;default:OPEN"`
	GameID    *int64    `gorm:"column:game_id"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

// TableName GORM 表名（≈ @Table）。
func (MatchParty) TableName() string { return "ugb_match_party" }

// MatchPartyMember 队伍成员。
type MatchPartyMember struct {
	PartyID   int64     `gorm:"column:party_id;primaryKey"`
	UserID    int64     `gorm:"column:user_id;primaryKey"`
	Status    string    `gorm:"column:status;size:16;not null;default:INVITED"`
	Ready     bool      `gorm:"column:ready;not null;default:0"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

// TableName GORM 表名（≈ @Table）。
func (MatchPartyMember) TableName() string { return "ugb_match_party_member" }

// MatchRoom 私房。
type MatchRoom struct {
	ID        int64     `gorm:"column:id;primaryKey;autoIncrement"`
	Code      string    `gorm:"column:code;size:8;not null"`
	GameType  string    `gorm:"column:game_type;size:16;not null"`
	HostID    int64     `gorm:"column:host_id;not null"`
	Status    string    `gorm:"column:status;size:16;not null;default:OPEN"`
	GameID    *int64    `gorm:"column:game_id"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

// TableName GORM 表名（≈ @Table）。
func (MatchRoom) TableName() string { return "ugb_match_room" }

// MatchRoomSeat 私房座位。
type MatchRoomSeat struct {
	RoomID    int64     `gorm:"column:room_id;primaryKey"`
	Seat      int       `gorm:"column:seat;primaryKey"`
	UserID    int64     `gorm:"column:user_id;not null"`
	Ready     bool      `gorm:"column:ready;not null;default:0"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
}

// TableName GORM 表名（≈ @Table）。
func (MatchRoomSeat) TableName() string { return "ugb_match_room_seat" }
