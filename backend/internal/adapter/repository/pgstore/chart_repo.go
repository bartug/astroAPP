package pgstore

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/stellara/backend/internal/domain"
)

type ChartRepository struct {
	pool *pgxpool.Pool
}

func NewChartRepository(pool *pgxpool.Pool) *ChartRepository {
	return &ChartRepository{pool: pool}
}

func (r *ChartRepository) Create(ctx context.Context, chart *domain.BirthChart) error {
	query := `
		INSERT INTO birth_charts (id, user_id, birth_date, birth_time, birth_time_known, latitude, longitude, place_name, place_id, sun_sign, moon_sign, rising_sign, planets_json, houses_json, aspects_json, chart_svg, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18)
		ON CONFLICT (user_id) DO UPDATE SET
			birth_date = EXCLUDED.birth_date,
			birth_time = EXCLUDED.birth_time,
			birth_time_known = EXCLUDED.birth_time_known,
			latitude = EXCLUDED.latitude,
			longitude = EXCLUDED.longitude,
			place_name = EXCLUDED.place_name,
			place_id = EXCLUDED.place_id,
			sun_sign = EXCLUDED.sun_sign,
			moon_sign = EXCLUDED.moon_sign,
			rising_sign = EXCLUDED.rising_sign,
			planets_json = EXCLUDED.planets_json,
			houses_json = EXCLUDED.houses_json,
			aspects_json = EXCLUDED.aspects_json,
			chart_svg = EXCLUDED.chart_svg`

	planetsJSON, _ := json.Marshal(chart.Planets)
	housesJSON, _ := json.Marshal(chart.Houses)
	aspectsJSON, _ := json.Marshal(chart.Aspects)

	_, err := r.pool.Exec(ctx, query,
		chart.ID, chart.UserID, chart.BirthDate, chart.BirthTime,
		chart.BirthTimeKnown, chart.Latitude, chart.Longitude,
		chart.PlaceName, chart.PlaceID, chart.SunSign,
		chart.MoonSign, chart.RisingSign,
		planetsJSON, housesJSON, aspectsJSON,
		chart.ChartSVG, chart.CreatedAt, chart.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("upsert birth chart: %w", err)
	}
	return nil
}

func (r *ChartRepository) GetByUserID(ctx context.Context, userID uuid.UUID) (*domain.BirthChart, error) {
	query := `
		SELECT id, user_id, birth_date, birth_time, birth_time_known, latitude, longitude, place_name, place_id, sun_sign, moon_sign, rising_sign, planets_json, houses_json, aspects_json, chart_svg, created_at, updated_at
		FROM birth_charts WHERE user_id = $1`

	var chart domain.BirthChart
	var planetsJSON, housesJSON, aspectsJSON []byte

	err := r.pool.QueryRow(ctx, query, userID).Scan(
		&chart.ID, &chart.UserID, &chart.BirthDate, &chart.BirthTime,
		&chart.BirthTimeKnown, &chart.Latitude, &chart.Longitude,
		&chart.PlaceName, &chart.PlaceID, &chart.SunSign,
		&chart.MoonSign, &chart.RisingSign,
		&planetsJSON, &housesJSON, &aspectsJSON,
		&chart.ChartSVG, &chart.CreatedAt, &chart.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("get birth chart: %w", err)
	}

	json.Unmarshal(planetsJSON, &chart.Planets)
	json.Unmarshal(housesJSON, &chart.Houses)
	json.Unmarshal(aspectsJSON, &chart.Aspects)

	return &chart, nil
}

func (r *ChartRepository) Update(ctx context.Context, chart *domain.BirthChart) error {
	return r.Create(ctx, chart) // Upsert
}

func (r *ChartRepository) Delete(ctx context.Context, userID uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM birth_charts WHERE user_id = $1`, userID)
	return err
}
