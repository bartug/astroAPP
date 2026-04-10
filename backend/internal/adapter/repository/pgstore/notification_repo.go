package pgstore

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/stellara/backend/internal/domain"
)

type NotificationRepository struct {
	pool *pgxpool.Pool
}

func NewNotificationRepository(pool *pgxpool.Pool) *NotificationRepository {
	return &NotificationRepository{pool: pool}
}

func (r *NotificationRepository) Create(ctx context.Context, notif *domain.Notification) error {
	query := `
		INSERT INTO notifications (id, user_id, type, title, body, data_json, is_read, is_premium, scheduled_at, sent_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`
	_, err := r.pool.Exec(ctx, query,
		notif.ID, notif.UserID, notif.Type, notif.Title, notif.Body,
		notif.Data, notif.IsRead, notif.IsPremium, notif.ScheduledAt, notif.SentAt, notif.CreatedAt,
	)
	return err
}

func (r *NotificationRepository) ListByUser(ctx context.Context, userID uuid.UUID, limit, offset int) ([]domain.Notification, error) {
	query := `
		SELECT id, user_id, type, title, body, data_json, is_read, is_premium, scheduled_at, sent_at, created_at
		FROM notifications WHERE user_id = $1
		ORDER BY created_at DESC LIMIT $2 OFFSET $3`

	rows, err := r.pool.Query(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list notifications: %w", err)
	}
	defer rows.Close()

	var notifications []domain.Notification
	for rows.Next() {
		var n domain.Notification
		if err := rows.Scan(&n.ID, &n.UserID, &n.Type, &n.Title, &n.Body, &n.Data, &n.IsRead, &n.IsPremium, &n.ScheduledAt, &n.SentAt, &n.CreatedAt); err != nil {
			return nil, err
		}
		notifications = append(notifications, n)
	}
	return notifications, nil
}

func (r *NotificationRepository) MarkRead(ctx context.Context, id, userID uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `UPDATE notifications SET is_read = true WHERE id = $1 AND user_id = $2`, id, userID)
	return err
}

func (r *NotificationRepository) CreatePushToken(ctx context.Context, token *domain.PushToken) error {
	query := `
		INSERT INTO push_tokens (id, user_id, platform, token, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (user_id, token) DO UPDATE SET is_active = true`
	_, err := r.pool.Exec(ctx, query,
		token.ID, token.UserID, token.Platform, token.Token, token.IsActive, token.CreatedAt, token.UpdatedAt,
	)
	return err
}

func (r *NotificationRepository) DeletePushToken(ctx context.Context, userID uuid.UUID, tokenStr string) error {
	_, err := r.pool.Exec(ctx, `UPDATE push_tokens SET is_active = false WHERE user_id = $1 AND token = $2`, userID, tokenStr)
	return err
}

func (r *NotificationRepository) GetPushTokens(ctx context.Context, userID uuid.UUID) ([]domain.PushToken, error) {
	query := `SELECT id, user_id, platform, token, is_active, created_at, updated_at FROM push_tokens WHERE user_id = $1 AND is_active = true`
	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tokens []domain.PushToken
	for rows.Next() {
		var t domain.PushToken
		if err := rows.Scan(&t.ID, &t.UserID, &t.Platform, &t.Token, &t.IsActive, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		tokens = append(tokens, t)
	}
	return tokens, nil
}

func (r *NotificationRepository) GetPreferences(ctx context.Context, userID uuid.UUID) (*domain.NotificationPreferences, error) {
	query := `SELECT user_id, daily_horoscope, transit_alerts, social_alerts, chaos_mode, quiet_hours_start, quiet_hours_end, updated_at FROM notification_preferences WHERE user_id = $1`
	var p domain.NotificationPreferences
	err := r.pool.QueryRow(ctx, query, userID).Scan(
		&p.UserID, &p.DailyHoroscope, &p.TransitAlerts, &p.SocialAlerts, &p.ChaosMode,
		&p.QuietHoursStart, &p.QuietHoursEnd, &p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *NotificationRepository) UpsertPreferences(ctx context.Context, prefs *domain.NotificationPreferences) error {
	query := `
		INSERT INTO notification_preferences (user_id, daily_horoscope, transit_alerts, social_alerts, chaos_mode, quiet_hours_start, quiet_hours_end)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (user_id) DO UPDATE SET
			daily_horoscope = EXCLUDED.daily_horoscope,
			transit_alerts = EXCLUDED.transit_alerts,
			social_alerts = EXCLUDED.social_alerts,
			chaos_mode = EXCLUDED.chaos_mode,
			quiet_hours_start = EXCLUDED.quiet_hours_start,
			quiet_hours_end = EXCLUDED.quiet_hours_end`
	_, err := r.pool.Exec(ctx, query,
		prefs.UserID, prefs.DailyHoroscope, prefs.TransitAlerts, prefs.SocialAlerts,
		prefs.ChaosMode, prefs.QuietHoursStart, prefs.QuietHoursEnd,
	)
	return err
}
