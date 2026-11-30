package dto

type UserDto struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	AvatarURL string `json:"avatar_url"`
	IsAdmin   bool   `json:"is_admin"` // only shows the menu: every admin endpoint checks it again
}

// MeDto: user is null when signed out; google_enabled tells the UI whether sign-in can work at all.
type MeDto struct {
	User          *UserDto `json:"user"`
	GoogleEnabled bool     `json:"google_enabled"`
}

type StartQueryDto struct {
	Next string `form:"next" binding:"omitempty,max=500"`
}

type CallbackQueryDto struct {
	Code  string `form:"code" binding:"omitempty,max=2000"`
	State string `form:"state" binding:"omitempty,max=200"`
	Error string `form:"error" binding:"omitempty,max=200"`
}
