package models

import "time"

// URL is a shortened URL owned by a user.
type URL struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	OriginalURL string    `gorm:"type:text;not null" json:"original_url"`
	ShortCode   string    `gorm:"uniqueIndex;size:16;not null" json:"short_code"`
	UserID      uint      `gorm:"index;not null" json:"user_id"`
	ClickCount  uint      `gorm:"not null;default:0" json:"click_count"`
	CreatedAt   time.Time `json:"created_at"`
}

