package domain

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type NotificationType string

const (
	NotifTransitAlert NotificationType = "transit_alert"
	NotifSocialAlert  NotificationType = "social_alert"
	NotifDailyMessage NotificationType = "daily_message"
	NotifChaosMode    NotificationType = "chaos_mode"
	NotifSystem       NotificationType = "system"
)

type Notification struct {
	ID          uuid.UUID        `json:"id"`
	UserID      uuid.UUID        `json:"user_id"`
	Type        NotificationType `json:"type"`
	Title       string           `json:"title"`
	Body        string           `json:"body"`
	Data        json.RawMessage  `json:"data,omitempty"`
	IsRead      bool             `json:"is_read"`
	IsPremium   bool             `json:"is_premium"`
	ScheduledAt *time.Time       `json:"scheduled_at,omitempty"`
	SentAt      *time.Time       `json:"sent_at,omitempty"`
	CreatedAt   time.Time        `json:"created_at"`
}

type PushToken struct {
	ID        uuid.UUID `json:"id"`
	UserID    uuid.UUID `json:"user_id"`
	Platform  string    `json:"platform"`
	Token     string    `json:"token"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type NotificationPreferences struct {
	UserID          uuid.UUID  `json:"user_id"`
	DailyHoroscope  bool       `json:"daily_horoscope"`
	TransitAlerts   bool       `json:"transit_alerts"`
	SocialAlerts    bool       `json:"social_alerts"`
	ChaosMode       bool       `json:"chaos_mode"`
	QuietHoursStart *time.Time `json:"quiet_hours_start,omitempty"`
	QuietHoursEnd   *time.Time `json:"quiet_hours_end,omitempty"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type NotificationRepository interface {
	Create(ctx context.Context, notif *Notification) error
	ListByUser(ctx context.Context, userID uuid.UUID, limit, offset int) ([]Notification, error)
	MarkRead(ctx context.Context, id, userID uuid.UUID) error
	CreatePushToken(ctx context.Context, token *PushToken) error
	DeletePushToken(ctx context.Context, userID uuid.UUID, tokenStr string) error
	GetPushTokens(ctx context.Context, userID uuid.UUID) ([]PushToken, error)
	GetPreferences(ctx context.Context, userID uuid.UUID) (*NotificationPreferences, error)
	UpsertPreferences(ctx context.Context, prefs *NotificationPreferences) error
}
