package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type SubscriptionTier string

const (
	TierFree    SubscriptionTier = "free"
	TierPremium SubscriptionTier = "premium"
)

type SubscriptionStatus string

const (
	SubActive       SubscriptionStatus = "active"
	SubExpired      SubscriptionStatus = "expired"
	SubCancelled    SubscriptionStatus = "cancelled"
	SubGracePeriod  SubscriptionStatus = "grace_period"
	SubBillingRetry SubscriptionStatus = "billing_retry"
)

type SubscriptionPlatform string

const (
	PlatformApple  SubscriptionPlatform = "apple"
	PlatformGoogle SubscriptionPlatform = "google"
)

type Subscription struct {
	ID                 uuid.UUID            `json:"id"`
	UserID             uuid.UUID            `json:"user_id"`
	Tier               SubscriptionTier     `json:"tier"`
	Platform           SubscriptionPlatform `json:"platform"`
	StoreProductID     string               `json:"store_product_id"`
	StoreTransactionID string               `json:"store_transaction_id,omitempty"`
	PurchaseToken      string               `json:"-"`
	Status             SubscriptionStatus   `json:"status"`
	CurrentPeriodStart *time.Time           `json:"current_period_start,omitempty"`
	CurrentPeriodEnd   *time.Time           `json:"current_period_end,omitempty"`
	AutoRenew          bool                 `json:"auto_renew"`
	CreatedAt          time.Time            `json:"created_at"`
	UpdatedAt          time.Time            `json:"updated_at"`
}

func (s *Subscription) IsActive() bool {
	return s.Status == SubActive || s.Status == SubGracePeriod
}

// Products - $1/month global, 10 TL/month Turkey
const (
	ProductMonthlyGlobal = "stellara_premium_monthly"      // $1/month
	ProductMonthlyTR     = "stellara_premium_monthly_tr"    // 10 TL/month
	ProductYearlyGlobal  = "stellara_premium_yearly"        // $9.99/year
	ProductYearlyTR      = "stellara_premium_yearly_tr"     // 99.99 TL/year
)

type SubscriptionRepository interface {
	Create(ctx context.Context, sub *Subscription) error
	GetByUserID(ctx context.Context, userID uuid.UUID) (*Subscription, error)
	GetByTransactionID(ctx context.Context, txnID string) (*Subscription, error)
	Update(ctx context.Context, sub *Subscription) error
}
