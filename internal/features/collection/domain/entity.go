package domain

import "errors"

var (
	ErrCollectionNotFound = errors.New("collection not found")
	ErrCollectionName     = errors.New("invalid collection name")
	ErrInvalidToken       = errors.New("invalid invite token")
)

type Collection struct {
	ID           uint   `json:"id"`
	UserID       uint   `json:"user_id"`
	Name         string `json:"name"`
	InviteToken  string `json:"invite_token"`
	ContactCount int64  `json:"contact_count,omitempty"`
	CreatedAt    string `json:"created_at,omitempty"`
	UpdatedAt    string `json:"updated_at,omitempty"`
}
