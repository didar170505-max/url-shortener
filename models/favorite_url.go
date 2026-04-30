package models

import "time"

// FavoriteURL represents a user's favorite URL (many-to-many between users and urls).
// (user_id, url_id) is unique to prevent duplicates.
type FavoriteURL struct {
	UserID    uint      `gorm:"not null;index;uniqueIndex:idx_favorite_user_url" json:"user_id"`
	URLID     uint      `gorm:"not null;index;uniqueIndex:idx_favorite_user_url" json:"url_id"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`

	// Foreign keys
	User User `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"-"`
	URL  URL  `gorm:"foreignKey:URLID;constraint:OnDelete:CASCADE" json:"-"`
}

func (FavoriteURL) TableName() string { return "favorite_urls" }

