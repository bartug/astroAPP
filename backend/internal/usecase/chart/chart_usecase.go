package chart

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/stellara/backend/internal/config"
	"github.com/stellara/backend/internal/domain"
)

type UseCase struct {
	chartRepo domain.ChartRepository
	cache     CacheRepo
	ephemCfg  config.EphemerisConfig
}

type CacheRepo interface {
	SetChart(ctx context.Context, userID uuid.UUID, chart interface{}) error
	GetChart(ctx context.Context, userID uuid.UUID, dest interface{}) error
	InvalidateChart(ctx context.Context, userID uuid.UUID) error
	SetTransits(ctx context.Context, userID uuid.UUID, transits interface{}) error
	GetTransits(ctx context.Context, userID uuid.UUID, dest interface{}) error
	SetCompatibility(ctx context.Context, uid1, uid2 uuid.UUID, data interface{}) error
	GetCompatibility(ctx context.Context, uid1, uid2 uuid.UUID, dest interface{}) error
}

func NewUseCase(chartRepo domain.ChartRepository, cache CacheRepo, ephemCfg config.EphemerisConfig) *UseCase {
	return &UseCase{chartRepo: chartRepo, cache: cache, ephemCfg: ephemCfg}
}

type CreateChartInput struct {
	BirthDate      string
	BirthTime      string
	BirthTimeKnown bool
	Latitude       float64
	Longitude      float64
	PlaceName      string
	PlaceID        string
}

func (uc *UseCase) CreateOrUpdate(ctx context.Context, userID uuid.UUID, input CreateChartInput) (*domain.BirthChart, error) {
	birthDate, err := time.Parse("2006-01-02", input.BirthDate)
	if err != nil {
		return nil, fmt.Errorf("invalid birth date format: %w", err)
	}

	var birthTime *time.Time
	if input.BirthTimeKnown && input.BirthTime != "" {
		t, err := time.Parse("15:04", input.BirthTime)
		if err != nil {
			return nil, fmt.Errorf("invalid birth time format: %w", err)
		}
		birthTime = &t
	}

	// Compute chart using Swiss Ephemeris
	// TODO: Integrate actual Swiss Ephemeris CGO calculations
	planets, houses, aspects, sunSign, moonSign, risingSign := computeChart(
		birthDate, birthTime, input.Latitude, input.Longitude,
	)

	chart := &domain.BirthChart{
		ID:             uuid.New(),
		UserID:         userID,
		BirthDate:      birthDate,
		BirthTime:      birthTime,
		BirthTimeKnown: input.BirthTimeKnown,
		Latitude:       input.Latitude,
		Longitude:      input.Longitude,
		PlaceName:      input.PlaceName,
		PlaceID:        input.PlaceID,
		SunSign:        sunSign,
		MoonSign:       moonSign,
		RisingSign:     risingSign,
		Planets:        planets,
		Houses:         houses,
		Aspects:        aspects,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	if err := uc.chartRepo.Create(ctx, chart); err != nil {
		return nil, fmt.Errorf("save chart: %w", err)
	}

	// Cache and invalidate
	uc.cache.InvalidateChart(ctx, userID)
	uc.cache.SetChart(ctx, userID, chart)

	return chart, nil
}

func (uc *UseCase) GetByUserID(ctx context.Context, userID uuid.UUID) (*domain.BirthChart, error) {
	// Try cache first
	var cached domain.BirthChart
	if err := uc.cache.GetChart(ctx, userID, &cached); err == nil {
		return &cached, nil
	}

	chart, err := uc.chartRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	uc.cache.SetChart(ctx, userID, chart)
	return chart, nil
}

type HouseAnalysis struct {
	House       int    `json:"house"`
	Sign        string `json:"sign"`
	Description string `json:"description"`
	Planets     []string `json:"planets_in_house"`
}

func (uc *UseCase) GetHouseAnalysis(ctx context.Context, userID uuid.UUID, tier, locale string) ([]HouseAnalysis, error) {
	chart, err := uc.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	// TODO: Generate full house analysis with AI for premium, basic for free
	var analyses []HouseAnalysis
	for i := 1; i <= 12; i++ {
		analysis := HouseAnalysis{
			House: i,
		}
		if chart.Houses != nil && len(chart.Houses) >= i {
			analysis.Sign = domain.SignName(chart.Houses[i-1].Sign)
		}
		// Find planets in this house
		for _, p := range chart.Planets {
			if p.House == i {
				analysis.Planets = append(analysis.Planets, p.Planet)
			}
		}
		analyses = append(analyses, analysis)
	}
	return analyses, nil
}

func (uc *UseCase) GetCurrentTransits(ctx context.Context, userID uuid.UUID, locale string) ([]domain.Transit, error) {
	// Try cache
	var cached []domain.Transit
	if err := uc.cache.GetTransits(ctx, userID, &cached); err == nil {
		return cached, nil
	}

	// TODO: Compute current transits against natal chart using Swiss Ephemeris
	transits := []domain.Transit{}

	uc.cache.SetTransits(ctx, userID, transits)
	return transits, nil
}

type CompatibilityResult struct {
	OverallScore   int                         `json:"overall_score"`
	PhysicalScore  int                         `json:"physical_score"`
	EmotionalScore int                         `json:"emotional_score"`
	MentalScore    int                         `json:"mental_score"`
	SpiritualScore int                         `json:"spiritual_score"`
	Aspects        []domain.Aspect             `json:"aspects,omitempty"`
	Narrative      map[string]string           `json:"narrative,omitempty"`
	RadarData      map[string]int              `json:"radar_data"`
}

func (uc *UseCase) GetCompatibility(ctx context.Context, userID, friendID uuid.UUID, tier, locale string) (*CompatibilityResult, error) {
	// Try cache
	var cached CompatibilityResult
	if err := uc.cache.GetCompatibility(ctx, userID, friendID, &cached); err == nil {
		if tier == "free" {
			// Strip detailed data for free users
			cached.Aspects = nil
			cached.Narrative = nil
		}
		return &cached, nil
	}

	// TODO: Load both charts and compute synastry
	result := &CompatibilityResult{
		OverallScore:   75,
		PhysicalScore:  80,
		EmotionalScore: 70,
		MentalScore:    78,
		SpiritualScore: 72,
		RadarData: map[string]int{
			"physical":  80,
			"emotional": 70,
			"mental":    78,
			"spiritual": 72,
		},
	}

	uc.cache.SetCompatibility(ctx, userID, friendID, result)
	return result, nil
}

func (uc *UseCase) GetCompatibilityDimension(ctx context.Context, userID, friendID uuid.UUID, dimension, locale string) (map[string]interface{}, error) {
	full, err := uc.GetCompatibility(ctx, userID, friendID, "premium", locale)
	if err != nil {
		return nil, err
	}

	result := map[string]interface{}{
		"dimension": dimension,
	}

	switch dimension {
	case "physical":
		result["score"] = full.PhysicalScore
		result["description"] = "Mars-Venus cross-aspects analysis"
	case "emotional":
		result["score"] = full.EmotionalScore
		result["description"] = "Moon aspects and emotional compatibility"
	case "mental":
		result["score"] = full.MentalScore
		result["description"] = "Mercury aspects and intellectual compatibility"
	}

	return result, nil
}

// computeChart is a placeholder for Swiss Ephemeris integration
func computeChart(birthDate time.Time, birthTime *time.Time, lat, lon float64) (
	planets []domain.PlanetPosition,
	houses []domain.HouseCusp,
	aspects []domain.Aspect,
	sunSign int,
	moonSign *int,
	risingSign *int,
) {
	// TODO: Replace with actual Swiss Ephemeris CGO calls
	// This is placeholder data for development

	// Approximate sun sign from birth date
	month := birthDate.Month()
	day := birthDate.Day()
	sunSign = approximateSunSign(int(month), day)

	planets = []domain.PlanetPosition{
		{Planet: "Sun", Sign: sunSign, Degree: 15.0, House: 1},
		{Planet: "Moon", Sign: (sunSign + 3) % 12, Degree: 22.0, House: 4},
		{Planet: "Mercury", Sign: sunSign, Degree: 10.0, House: 1},
		{Planet: "Venus", Sign: (sunSign + 1) % 12, Degree: 8.0, House: 2},
		{Planet: "Mars", Sign: (sunSign + 5) % 12, Degree: 18.0, House: 6},
		{Planet: "Jupiter", Sign: (sunSign + 7) % 12, Degree: 12.0, House: 8},
		{Planet: "Saturn", Sign: (sunSign + 9) % 12, Degree: 25.0, House: 10},
		{Planet: "Uranus", Sign: 0, Degree: 20.0, House: 3},
		{Planet: "Neptune", Sign: 11, Degree: 28.0, House: 3},
		{Planet: "Pluto", Sign: 9, Degree: 1.0, House: 1},
	}

	if birthTime != nil {
		moon := (sunSign + 3) % 12
		rising := (sunSign + 6) % 12
		moonSign = &moon
		risingSign = &rising

		houses = make([]domain.HouseCusp, 12)
		for i := 0; i < 12; i++ {
			houses[i] = domain.HouseCusp{
				Number: i + 1,
				Sign:   (rising + i) % 12,
				Degree: float64(i) * 30.0,
			}
		}
	}

	aspects = []domain.Aspect{
		{Planet1: "Sun", Planet2: "Moon", Type: "trine", Orb: 2.5},
		{Planet1: "Venus", Planet2: "Mars", Type: "sextile", Orb: 3.0},
		{Planet1: "Mercury", Planet2: "Jupiter", Type: "square", Orb: 1.8},
	}

	return
}

func approximateSunSign(month, day int) int {
	switch {
	case (month == 3 && day >= 21) || (month == 4 && day <= 19):
		return 0 // Aries
	case (month == 4 && day >= 20) || (month == 5 && day <= 20):
		return 1 // Taurus
	case (month == 5 && day >= 21) || (month == 6 && day <= 20):
		return 2 // Gemini
	case (month == 6 && day >= 21) || (month == 7 && day <= 22):
		return 3 // Cancer
	case (month == 7 && day >= 23) || (month == 8 && day <= 22):
		return 4 // Leo
	case (month == 8 && day >= 23) || (month == 9 && day <= 22):
		return 5 // Virgo
	case (month == 9 && day >= 23) || (month == 10 && day <= 22):
		return 6 // Libra
	case (month == 10 && day >= 23) || (month == 11 && day <= 21):
		return 7 // Scorpio
	case (month == 11 && day >= 22) || (month == 12 && day <= 21):
		return 8 // Sagittarius
	case (month == 12 && day >= 22) || (month == 1 && day <= 19):
		return 9 // Capricorn
	case (month == 1 && day >= 20) || (month == 2 && day <= 18):
		return 10 // Aquarius
	default:
		return 11 // Pisces
	}
}
