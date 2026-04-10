package horoscope

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/stellara/backend/internal/domain"
)

type UseCase struct {
	horoscopeRepo HoroscopeRepo
	cache         CacheRepo
}

type HoroscopeRepo interface {
	GetDaily(ctx context.Context, sign int, date, tier, locale string) (*domain.DailyHoroscope, error)
	Create(ctx context.Context, h *domain.DailyHoroscope) error
}

type CacheRepo interface {
	SetHoroscope(ctx context.Context, sign int, date, tier, locale string, content interface{}, ttl time.Duration) error
	GetHoroscope(ctx context.Context, sign int, date, tier, locale string, dest interface{}) error
	GetChart(ctx context.Context, userID uuid.UUID, dest interface{}) error
}

func NewUseCase(horoscopeRepo HoroscopeRepo, cache CacheRepo) *UseCase {
	return &UseCase{horoscopeRepo: horoscopeRepo, cache: cache}
}

func (uc *UseCase) GetDaily(ctx context.Context, userID uuid.UUID, tier, locale string) (*domain.DailyHoroscope, error) {
	// Get user's sun sign from cached chart
	var chart domain.BirthChart
	if err := uc.cache.GetChart(ctx, userID, &chart); err != nil {
		return nil, fmt.Errorf("birth chart not found, complete onboarding")
	}

	today := time.Now().Format("2006-01-02")
	return uc.getHoroscope(ctx, chart.SunSign, today, tier, locale)
}

func (uc *UseCase) GetByDate(ctx context.Context, userID uuid.UUID, date, tier, locale string) (*domain.DailyHoroscope, error) {
	var chart domain.BirthChart
	if err := uc.cache.GetChart(ctx, userID, &chart); err != nil {
		return nil, fmt.Errorf("birth chart not found")
	}

	return uc.getHoroscope(ctx, chart.SunSign, date, tier, locale)
}

func (uc *UseCase) getHoroscope(ctx context.Context, sign int, date, tier, locale string) (*domain.DailyHoroscope, error) {
	// Try cache
	var cached domain.DailyHoroscope
	if err := uc.cache.GetHoroscope(ctx, sign, date, tier, locale, &cached); err == nil {
		return &cached, nil
	}

	// Try DB
	h, err := uc.horoscopeRepo.GetDaily(ctx, sign, date, tier, locale)
	if err != nil {
		return nil, fmt.Errorf("horoscope not available for %s on %s", domain.SignName(sign), date)
	}

	// Cache until midnight
	now := time.Now()
	midnight := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, now.Location())
	ttl := midnight.Sub(now)
	uc.cache.SetHoroscope(ctx, sign, date, tier, locale, h, ttl)

	return h, nil
}
