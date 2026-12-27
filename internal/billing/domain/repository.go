package domain

import "context"

// Repository is the persistence port for billing data.
type Repository interface {
	PlanRepository
	AccountRepository
	SubscriptionRepository
	UsageRepository
}

// PlanRepository persists subscription plans and their prices.
type PlanRepository interface {
	ListPlans(ctx context.Context) ([]Plan, error)
	FindPlanByID(ctx context.Context, id uint) (*Plan, error)
	FindPlanByName(ctx context.Context, name string) (*Plan, error)
	SetPlanPriceID(ctx context.Context, planID uint, priceID string) error
	UpdatePlanPrice(ctx context.Context, planID uint, priceMonthly int) error
}

// AccountRepository persists billing accounts and account memberships.
type AccountRepository interface {
	CreateAccount(ctx context.Context, account *Account) error
	FindAccountByID(ctx context.Context, accountID uint) (*Account, error)
	FindAccountByUser(ctx context.Context, userID uint) (*Account, error)
	FindAccountByCustomerID(ctx context.Context, customerID string) (*Account, error)
	CreateMember(ctx context.Context, member *AccountMember) error
	SetAccountPlan(ctx context.Context, accountID, planID uint) error
	SetStripeCustomerID(ctx context.Context, accountID uint, customerID string) error
}

// SubscriptionRepository persists Stripe subscription records.
type SubscriptionRepository interface {
	FindSubscriptionByAccountID(ctx context.Context, accountID uint) (*Subscription, error)
	FindSubscriptionByStripeID(ctx context.Context, stripeID string) (*Subscription, error)
	CreateSubscription(ctx context.Context, sub *Subscription) error
}

// UsageRepository tracks resource usage and user roles.
type UsageRepository interface {
	GetUsage(ctx context.Context, accountID uint) (map[string]int, error)
	IncrementUsage(ctx context.Context, accountID uint, resource UsageResource) error
	DecrementUsage(ctx context.Context, accountID uint, resource UsageResource) error
	GetUserRole(ctx context.Context, userID uint) (string, error)
}
