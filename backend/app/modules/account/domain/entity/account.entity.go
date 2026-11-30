// Package entity holds accounts (Epic 8, Google sign-in only) and their sessions.
package entity

import "time"

// User is a Google account. Name, email and avatar come from Google sign-in and are refreshed at each login.
type User struct {
	ID          string
	GoogleSub   string
	Email       string
	Name        string
	AvatarURL   string
	Locale      string
	CreatedAt   time.Time
	LastLoginAt *time.Time
	LastSeenAt  *time.Time
}

// Session is a signed-in browser. Only the token's hash is stored; the token rotates and the previous one stays valid
// for a short grace period so parallel requests made during the rotation do not sign the user out.
type Session struct {
	ID                string
	UserID            string
	TokenHash         string
	PreviousTokenHash *string
	RotatedAt         time.Time
	ExpiresAt         time.Time
	RevokedAt         *time.Time
	UserAgent         string
}

// Identity is what Google tells us about the person who signed in.
type Identity struct {
	Sub           string
	Email         string
	EmailVerified bool
	Name          string
	Picture       string
	Locale        string
	Nonce         string
}
