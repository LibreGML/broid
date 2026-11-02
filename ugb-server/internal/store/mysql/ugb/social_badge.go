package ugb

import "time"

// ProfileVisit is one visitor→host pair (upserted on each profile open).
type ProfileVisit struct {
	HostID        int64     `gorm:"column:host_id;primaryKey"`
	VisitorID     int64     `gorm:"column:visitor_id;primaryKey"`
	VisitCount    int       `gorm:"column:visit_count"`
	LastVisitedAt time.Time `gorm:"column:last_visited_at"`
	CreatedAt     time.Time `gorm:"column:created_at"`
}

func (ProfileVisit) TableName() string { return "ugb_profile_visit" }

// SocialReadCursor stores when the user last opened visitors / fans lists.
type SocialReadCursor struct {
	UserID         int64     `gorm:"column:user_id;primaryKey"`
	VisitorsReadAt time.Time `gorm:"column:visitors_read_at"`
	FansReadAt     time.Time `gorm:"column:fans_read_at"`
	UpdatedAt      time.Time `gorm:"column:updated_at"`
}

func (SocialReadCursor) TableName() string { return "ugb_social_read_cursor" }
