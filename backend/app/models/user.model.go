package models

import "time"

// User is a Google account (Epic 8, Google sign-in only).
type User struct {
	ID          string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	GoogleSub   string
	Email       string
	Name        string
	AvatarURL   string
	Locale      string
	CreatedAt   time.Time `gorm:"autoCreateTime"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime"`
	LastLoginAt *time.Time
	LastSeenAt  *time.Time
}

func (User) TableName() string { return "users" }

type UserSession struct {
	ID                string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID            string `gorm:"type:uuid"`
	TokenHash         string
	PreviousTokenHash *string
	CreatedAt         time.Time `gorm:"autoCreateTime"`
	RotatedAt         time.Time
	ExpiresAt         time.Time
	RevokedAt         *time.Time
	UserAgent         string
}

func (UserSession) TableName() string { return "user_sessions" }
