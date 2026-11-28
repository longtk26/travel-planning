package in

import "context"

// UserRef is a signed-up account as other modules may see it.
type UserRef struct {
	ID        string
	Name      string
	Email     string
	AvatarURL string
}

// IUserDirectory lets other modules look up accounts (Epic 5: add a group member by email). Implemented by
// AccountUseCases.
type IUserDirectory interface {
	// FindByEmail returns the account with that email (case-insensitive), or nil when nobody signed up with it.
	FindByEmail(ctx context.Context, email string) (*UserRef, error)
}
