package pgstore

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/stellara/backend/internal/domain"
)

type SubscriptionRepository struct {
	pool *pgxpool.Pool
}

func NewSubscriptionRepository(pool *pgxpool.Pool) *SubscriptionRepository {
	return &SubscriptionRepository{pool: pool}
}

func (r *SubscriptionRepository) Create(ctx context.Context, sub *domain.Subscription) error {
	query := `
		INSERT INTO subscriptions (id, user_id, tier, platform, store_product_id, store_transaction_id, purchase_token, status, current_period_start, current_period_end, auto_renew, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)`
	_, err := r.pool.Exec(ctx, query,
		sub.ID, sub.UserID, sub.Tier, sub.Platform, sub.StoreProductID,
		sub.StoreTransactionID, sub.PurchaseToken, sub.Status,
		sub.CurrentPeriodStart, sub.CurrentPeriodEnd, sub.AutoRenew,
		sub.CreatedAt, sub.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("create subscription: %w", err)
	}
	return nil
}

func (r *SubscriptionRepository) GetByUserID(ctx context.Context, userID uuid.UUID) (*domain.Subscription, error) {
	query := `
		SELECT id, user_id, tier, platform, store_product_id, store_transaction_id, purchase_token, status, current_period_start, current_period_end, auto_renew, created_at, updated_at
		FROM subscriptions WHERE user_id = $1 ORDER BY created_at DESC LIMIT 1`
	var sub domain.Subscription
	err := r.pool.QueryRow(ctx, query, userID).Scan(
		&sub.ID, &sub.UserID, &sub.Tier, &sub.Platform, &sub.StoreProductID,
		&sub.StoreTransactionID, &sub.PurchaseToken, &sub.Status,
		&sub.CurrentPeriodStart, &sub.CurrentPeriodEnd, &sub.AutoRenew,
		&sub.CreatedAt, &sub.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("get subscription: %w", err)
	}
	return &sub, nil
}

func (r *SubscriptionRepository) GetByTransactionID(ctx context.Context, txnID string) (*domain.Subscription, error) {
	query := `
		SELECT id, user_id, tier, platform, store_product_id, store_transaction_id, purchase_token, status, current_period_start, current_period_end, auto_renew, created_at, updated_at
		FROM subscriptions WHERE store_transaction_id = $1`
	var sub domain.Subscription
	err := r.pool.QueryRow(ctx, query, txnID).Scan(
		&sub.ID, &sub.UserID, &sub.Tier, &sub.Platform, &sub.StoreProductID,
		&sub.StoreTransactionID, &sub.PurchaseToken, &sub.Status,
		&sub.CurrentPeriodStart, &sub.CurrentPeriodEnd, &sub.AutoRenew,
		&sub.CreatedAt, &sub.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("get subscription by txn: %w", err)
	}
	return &sub, nil
}

func (r *SubscriptionRepository) Update(ctx context.Context, sub *domain.Subscription) error {
	query := `
		UPDATE subscriptions SET tier = $2, status = $3, current_period_start = $4, current_period_end = $5, auto_renew = $6
		WHERE id = $1`
	_, err := r.pool.Exec(ctx, query,
		sub.ID, sub.Tier, sub.Status, sub.CurrentPeriodStart, sub.CurrentPeriodEnd, sub.AutoRenew,
	)
	return err
}
