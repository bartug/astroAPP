package notification

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/stellara/backend/internal/domain"
)

type UseCase struct {
	notifRepo domain.NotificationRepository
	cache     CacheRepo
}

type CacheRepo interface {
	Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error
	Get(ctx context.Context, key string, dest interface{}) error
}

func NewUseCase(notifRepo domain.NotificationRepository, cache CacheRepo) *UseCase {
	return &UseCase{notifRepo: notifRepo, cache: cache}
}

func (uc *UseCase) List(ctx context.Context, userID uuid.UUID, limit, offset int) ([]domain.Notification, error) {
	return uc.notifRepo.ListByUser(ctx, userID, limit, offset)
}

func (uc *UseCase) MarkRead(ctx context.Context, notifID, userID uuid.UUID) error {
	return uc.notifRepo.MarkRead(ctx, notifID, userID)
}

func (uc *UseCase) RegisterPushToken(ctx context.Context, userID uuid.UUID, platform, token string) error {
	pt := &domain.PushToken{
		ID:        uuid.New(),
		UserID:    userID,
		Platform:  platform,
		Token:     token,
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	return uc.notifRepo.CreatePushToken(ctx, pt)
}

func (uc *UseCase) UnregisterPushToken(ctx context.Context, userID uuid.UUID, token string) error {
	return uc.notifRepo.DeletePushToken(ctx, userID, token)
}

func (uc *UseCase) GetPreferences(ctx context.Context, userID uuid.UUID) (*domain.NotificationPreferences, error) {
	prefs, err := uc.notifRepo.GetPreferences(ctx, userID)
	if err != nil {
		// Return defaults
		return &domain.NotificationPreferences{
			UserID:         userID,
			DailyHoroscope: true,
			TransitAlerts:  true,
			SocialAlerts:   true,
			ChaosMode:      false,
		}, nil
	}
	return prefs, nil
}

type UpdatePreferencesInput struct {
	DailyHoroscope  *bool   `json:"daily_horoscope"`
	TransitAlerts   *bool   `json:"transit_alerts"`
	SocialAlerts    *bool   `json:"social_alerts"`
	ChaosMode       *bool   `json:"chaos_mode"`
	QuietHoursStart *string `json:"quiet_hours_start"`
	QuietHoursEnd   *string `json:"quiet_hours_end"`
}

func (uc *UseCase) UpdatePreferences(ctx context.Context, userID uuid.UUID, input UpdatePreferencesInput) (*domain.NotificationPreferences, error) {
	prefs, _ := uc.GetPreferences(ctx, userID)

	if input.DailyHoroscope != nil {
		prefs.DailyHoroscope = *input.DailyHoroscope
	}
	if input.TransitAlerts != nil {
		prefs.TransitAlerts = *input.TransitAlerts
	}
	if input.SocialAlerts != nil {
		prefs.SocialAlerts = *input.SocialAlerts
	}
	if input.ChaosMode != nil {
		prefs.ChaosMode = *input.ChaosMode
	}

	if err := uc.notifRepo.UpsertPreferences(ctx, prefs); err != nil {
		return nil, err
	}
	return prefs, nil
}
