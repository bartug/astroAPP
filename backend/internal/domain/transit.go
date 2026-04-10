package domain

import "time"

type Transit struct {
	TransitPlanet string  `json:"transit_planet"`
	NatalPlanet   string  `json:"natal_planet"`
	AspectType    string  `json:"aspect_type"`
	Orb           float64 `json:"orb"`
	IsApplying    bool    `json:"is_applying"`
	TransitHouse  int     `json:"transit_house"`
	NatalHouse    int     `json:"natal_house"`
	ExactAt       *time.Time `json:"exact_at,omitempty"`
}

type DailyHoroscope struct {
	ID             string          `json:"id"`
	Sign           int             `json:"sign"`
	Date           time.Time       `json:"date"`
	Tier           string          `json:"tier"`
	Locale         string          `json:"locale"`
	Content        HoroscopeContent `json:"content"`
	TransitContext []Transit       `json:"transit_context,omitempty"`
	CreatedAt      time.Time       `json:"created_at"`
}

type HoroscopeContent struct {
	Summary     string `json:"summary"`
	Love        string `json:"love,omitempty"`
	Career      string `json:"career,omitempty"`
	Health      string `json:"health,omitempty"`
	KeyAdvice   string `json:"key_advice,omitempty"`
	LuckyNumber int    `json:"lucky_number,omitempty"`
	Mood        string `json:"mood,omitempty"`
}
