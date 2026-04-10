package domain

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type PlanetPosition struct {
	Planet     string  `json:"planet"`
	Sign       int     `json:"sign"`
	Degree     float64 `json:"degree"`
	House      int     `json:"house,omitempty"`
	Retrograde bool    `json:"retrograde"`
}

type HouseCusp struct {
	Number int     `json:"number"`
	Sign   int     `json:"sign"`
	Degree float64 `json:"degree"`
}

type Aspect struct {
	Planet1    string  `json:"planet1"`
	Planet2    string  `json:"planet2"`
	Type       string  `json:"type"`
	Orb        float64 `json:"orb"`
}

type BirthChart struct {
	ID             uuid.UUID        `json:"id"`
	UserID         uuid.UUID        `json:"user_id"`
	BirthDate      time.Time        `json:"birth_date"`
	BirthTime      *time.Time       `json:"birth_time,omitempty"`
	BirthTimeKnown bool             `json:"birth_time_known"`
	Latitude       float64          `json:"latitude"`
	Longitude      float64          `json:"longitude"`
	PlaceName      string           `json:"place_name"`
	PlaceID        string           `json:"place_id,omitempty"`
	SunSign        int              `json:"sun_sign"`
	MoonSign       *int             `json:"moon_sign,omitempty"`
	RisingSign     *int             `json:"rising_sign,omitempty"`
	Planets        []PlanetPosition `json:"planets"`
	Houses         []HouseCusp      `json:"houses,omitempty"`
	Aspects        []Aspect         `json:"aspects"`
	ChartSVG       string           `json:"chart_svg,omitempty"`
	CreatedAt      time.Time        `json:"created_at"`
	UpdatedAt      time.Time        `json:"updated_at"`
}

func (bc *BirthChart) PlanetsJSON() json.RawMessage {
	data, _ := json.Marshal(bc.Planets)
	return data
}

func (bc *BirthChart) HousesJSON() json.RawMessage {
	data, _ := json.Marshal(bc.Houses)
	return data
}

func (bc *BirthChart) AspectsJSON() json.RawMessage {
	data, _ := json.Marshal(bc.Aspects)
	return data
}

// SignName returns the zodiac sign name for a given index (0=Aries..11=Pisces)
func SignName(index int) string {
	signs := []string{
		"Aries", "Taurus", "Gemini", "Cancer",
		"Leo", "Virgo", "Libra", "Scorpio",
		"Sagittarius", "Capricorn", "Aquarius", "Pisces",
	}
	if index < 0 || index > 11 {
		return "Unknown"
	}
	return signs[index]
}

type ChartRepository interface {
	Create(ctx context.Context, chart *BirthChart) error
	GetByUserID(ctx context.Context, userID uuid.UUID) (*BirthChart, error)
	Update(ctx context.Context, chart *BirthChart) error
	Delete(ctx context.Context, userID uuid.UUID) error
}
