package models

import (
	"time"

	"github.com/lib/pq"
)

// Post represents a blog post
type Post struct {
	ID        int            `json:"id" gorm:"primaryKey;autoIncrement"`
	Title     string         `json:"title" gorm:"type:varchar(255);not null"`
	Content   string         `json:"content" gorm:"type:text;not null"`
	Tags      pq.StringArray `json:"tags" gorm:"type:text[]"`
	CreatedAt time.Time      `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time      `json:"updated_at" gorm:"autoUpdateTime"`
}

func (Post) TableName() string {
	return "posts"
}

// ActivityLog represents audit logs for post actions
type ActivityLog struct {
	ID       int       `gorm:"primaryKey;autoIncrement;column:id" json:"id"`
	Action   string    `gorm:"type:varchar(50);not null;column:action" json:"action"`
	PostID   int       `gorm:"not null;column:post_id" json:"post_id"`
	LoggedAt time.Time `gorm:"column:logged_at;autoCreateTime" json:"logged_at"`
}

func (ActivityLog) TableName() string {
	return "activity_logs"
}
