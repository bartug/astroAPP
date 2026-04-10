package subscription

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/stellara/backend/internal/config"
	"github.com/stellara/backend/internal/domain"
)

type UseCase struct {
	subRepo domain.SubscriptionRepository
	cache   CacheRepo
	iapCfg  config.IAPConfig
}

type CacheRepo interface {
	GetSubscriptionTier(ctx context.Context, userID uuid.UUID) (string, error)
	SetSubscriptionTier(ctx context.Context, userID uuid.UUID, tier string) error
}

func NewUseCase(subRepo domain.SubscriptionRepository, cache CacheRepo, iapCfg config.IAPConfig) *UseCase {
	return &UseCase{subRepo: subRepo, cache: cache, iapCfg: iapCfg}
}

func (uc *UseCase) GetStatus(ctx context.Context, userID uuid.UUID) (*domain.Subscription, error) {
	return uc.subRepo.GetByUserID(ctx, userID)
}

func (uc *UseCase) VerifyApplePurchase(ctx context.Context, userID uuid.UUID, transactionJWS string) (*domain.Subscription, error) {
	// TODO: Verify JWS signature using Apple's public certificates
	// TODO: Extract transaction details from decoded JWS
	// For now, create subscription with placeholder data

	slog.Info("verifying Apple purchase", "user_id", userID)

	now := time.Now()
	periodEnd := now.AddDate(0, 1, 0) // 1 month

	sub := &domain.Subscription{
		ID:                 uuid.New(),
		UserID:             userID,
		Tier:               domain.TierPremium,
		Platform:           domain.PlatformApple,
		StoreProductID:     domain.ProductMonthlyGlobal,
		StoreTransactionID: fmt.Sprintf("apple_%s", uuid.New().String()[:8]),
		Status:             domain.SubActive,
		CurrentPeriodStart: &now,
		CurrentPeriodEnd:   &periodEnd,
		AutoRenew:          true,
		CreatedAt:          now,
		UpdatedAt:          now,
	}

	if err := uc.subRepo.Create(ctx, sub); err != nil {
		return nil, fmt.Errorf("create subscription: %w", err)
	}

	// Update cache
	uc.cache.SetSubscriptionTier(ctx, userID, string(domain.TierPremium))

	return sub, nil
}

func (uc *UseCase) VerifyGooglePurchase(ctx context.Context, userID uuid.UUID, purchaseToken, productID string) (*domain.Subscription, error) {
	// TODO: Verify with Google Play Developer API
	// TODO: Acknowledge purchase

	slog.Info("verifying Google purchase", "user_id", userID, "product_id", productID)

	now := time.Now()
	periodEnd := now.AddDate(0, 1, 0)

	sub := &domain.Subscription{
		ID:                 uuid.New(),
		UserID:             userID,
		Tier:               domain.TierPremium,
		Platform:           domain.PlatformGoogle,
		StoreProductID:     productID,
		StoreTransactionID: fmt.Sprintf("google_%s", uuid.New().String()[:8]),
		PurchaseToken:      purchaseToken,
		Status:             domain.SubActive,
		CurrentPeriodStart: &now,
		CurrentPeriodEnd:   &periodEnd,
		AutoRenew:          true,
		CreatedAt:          now,
		UpdatedAt:          now,
	}

	if err := uc.subRepo.Create(ctx, sub); err != nil {
		return nil, fmt.Errorf("create subscription: %w", err)
	}

	uc.cache.SetSubscriptionTier(ctx, userID, string(domain.TierPremium))

	return sub, nil
}

func (uc *UseCase) HandleAppleNotification(ctx context.Context, payload map[string]interface{}) error {
	// TODO: Verify Apple server-to-server notification signature
	// TODO: Extract notification type and handle accordingly:
	// DID_RENEW, EXPIRED, DID_CHANGE_RENEWAL_STATUS, GRACE_PERIOD, etc.
	slog.Info("received Apple notification", "type", payload["notificationType"])
	return nil
}

func (uc *UseCase) HandleGoogleNotification(ctx context.Context, payload map[string]interface{}) error {
	// TODO: Verify Google RTDN via Pub/Sub
	// TODO: Call Developer API to get current subscription state
	slog.Info("received Google notification", "payload", payload)
	return nil
}
