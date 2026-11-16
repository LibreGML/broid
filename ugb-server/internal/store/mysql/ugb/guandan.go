package ugb

import "time"

// GuandanGame is one 2v2 掼蛋 match (multiple hands until a team passes A).
// GuandanGame 掼蛋对局主表。
type GuandanGame struct {
	ID         int64     `gorm:"column:id;primaryKey;autoIncrement"`
	MatchRef   string    `gorm:"column:match_ref;size:32;not null;default:''"`
	LevelRank  int       `gorm:"column:level_rank;not null;default:2"`
	Status     string    `gorm:"column:status;size:16;not null;default:READY"`
	WinnerTeam *int      `gorm:"column:winner_team"`
	StateJSON  string    `gorm:"column:state_json;type:mediumtext"`
	Version    int       `gorm:"column:version;not null;default:0"`
	CreatedAt  time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt  time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

// TableName GORM 表名（≈ @Table）。
func (GuandanGame) TableName() string { return "ugb_guandan_game" }

// GuandanPlayer 掼蛋座位/手牌等玩家行。
type GuandanPlayer struct {
	GameID    int64 `gorm:"column:game_id;primaryKey"`
	Seat      int   `gorm:"column:seat;primaryKey"`
	UserID    int64 `gorm:"column:user_id;not null"`
	Team      int   `gorm:"column:team;not null"`
	HandCount int   `gorm:"column:hand_count;not null;default:0"`
	Active    bool  `gorm:"column:active;not null;default:1"`
}

// TableName GORM 表名（≈ @Table）。
func (GuandanPlayer) TableName() string { return "ugb_guandan_player" }
