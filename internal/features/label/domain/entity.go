package domain

import "errors"

var ErrOrderNotFound = errors.New("label order not found")

const (
	StatusPending  = "pending"
	StatusPaid     = "paid"
	StatusCanceled = "canceled"
)

type LabelOrder struct {
	ID              uint   `json:"id"`
	UserID          uint   `json:"user_id"`
	CollectionID    uint   `json:"collection_id,omitempty"`
	ContactCount    int    `json:"contact_count"`
	SheetCount      int    `json:"sheet_count"`
	AmountCents     int64  `json:"amount_cents"`
	Currency        string `json:"currency"`
	Status          string `json:"status"`
	LabelType       string `json:"label_type,omitempty"`
	StripeSessionID string `json:"stripe_session_id,omitempty"`
	CreatedAt       string `json:"created_at,omitempty"`
}
