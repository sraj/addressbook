package domain

import "context"

// Repository is the persistence port for authentication data.
type Repository interface {
	UserRepository
	ResetTokenRepository
}

// UserRepository persists user accounts and their credentials.
type UserRepository interface {
	Create(ctx context.Context, user *User) error
	FindByEmail(ctx context.Context, email string) (*User, error)
	FindByID(ctx context.Context, id uint) (*User, error)
	ExistsByEmail(ctx context.Context, email string) (bool, error)
	UpdateName(ctx context.Context, userID uint, name string) error
	UpdatePreferences(ctx context.Context, userID uint, preferences *Preferences) error
	UpdatePassword(ctx context.Context, userID uint, passwordHash string) error
}

// ResetTokenRepository persists password reset tokens.
type ResetTokenRepository interface {
	CreateResetToken(ctx context.Context, token *PasswordResetToken) error
	FindResetToken(ctx context.Context, token string) (*PasswordResetToken, error)
	MarkResetTokenUsed(ctx context.Context, tokenID uint) error
}
