package domain

import "context"

// Repository is the persistence port for collections.
type Repository interface {
	Create(ctx context.Context, collection *Collection) error
	FindByID(ctx context.Context, id, userID uint) (*Collection, error)
	FindByToken(ctx context.Context, token string) (*Collection, error)
	ListByUser(ctx context.Context, userID uint) ([]Collection, error)
	Update(ctx context.Context, collection *Collection) error
	Delete(ctx context.Context, id, userID uint) error
	RegenerateToken(ctx context.Context, id, userID uint, token string) error
	CountContacts(ctx context.Context, collectionID uint) (int64, error)
	UnlinkContacts(ctx context.Context, collectionID uint) error
}
