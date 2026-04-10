package pgstore

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/stellara/backend/internal/domain"
)

type HoroscopeRepository struct {
	pool *pgxpool.Pool
}

func NewHoroscopeRepository(pool *pgxpool.Pool) *HoroscopeRepository {
	return &HoroscopeRepository{pool: pool}
}

func (r *HoroscopeRepository) GetDaily(ctx context.Context, sign int, date, tier, locale string) (*domain.DailyHoroscope, error) {
	query := `
		SELECT id, sign, date, tier, locale, content_json, transit_context, created_at
		FROM daily_horoscopes WHERE sign = $1 AND date = $2 AND tier = $3 AND locale = $4`

	var h domain.DailyHoroscope
	var contentJSON, transitJSON []byte

	err := r.pool.QueryRow(ctx, query, sign, date, tier, locale).Scan(
		&h.ID, &h.Sign, &h.Date, &h.Tier, &h.Locale,
		&contentJSON, &transitJSON, &h.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("get daily horoscope: %w", err)
	}

	json.Unmarshal(contentJSON, &h.Content)
	json.Unmarshal(transitJSON, &h.TransitContext)

	return &h, nil
}

func (r *HoroscopeRepository) Create(ctx context.Context, h *domain.DailyHoroscope) error {
	contentJSON, _ := json.Marshal(h.Content)
	transitJSON, _ := json.Marshal(h.TransitContext)

	query := `
		INSERT INTO daily_horoscopes (sign, date, tier, locale, content_json, transit_context)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (sign, date, tier, locale) DO UPDATE SET content_json = EXCLUDED.content_json, transit_context = EXCLUDED.transit_context`

	_, err := r.pool.Exec(ctx, query, h.Sign, h.Date, h.Tier, h.Locale, contentJSON, transitJSON)
	return err
}
