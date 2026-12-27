package domain

import "context"

// Repository is the persistence port for label orders.
type Repository interface {
	Create(ctx context.Context, order *LabelOrder) error
	FindBySessionID(ctx context.Context, sessionID string) (*LabelOrder, error)
	ListByUser(ctx context.Context, userID uint) ([]LabelOrder, error)
	SetSessionID(ctx context.Context, orderID uint, sessionID string) error
	UpdateStatusBySessionID(ctx context.Context, sessionID, status string) error
}
