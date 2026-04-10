package domain

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type CompatibilityDetails struct {
	ID              uuid.UUID       `json:"id"`
	FriendshipID    uuid.UUID       `json:"friendship_id"`
	PhysicalScore   int             `json:"physical_score"`
	EmotionalScore  int             `json:"emotional_score"`
	MentalScore     int             `json:"mental_score"`
	SpiritualScore  int             `json:"spiritual_score"`
	OverallScore    int             `json:"overall_score"`
	Aspects         json.RawMessage `json:"aspects"`
	Narrative       json.RawMessage `json:"narrative,omitempty"`
	RadarData       json.RawMessage `json:"radar_data"`
	CreatedAt       time.Time       `json:"created_at"`
}

// Dimension weights for overall score calculation
const (
	WeightPhysical  = 0.25
	WeightEmotional = 0.30
	WeightMental    = 0.25
	WeightSpiritual = 0.20
)

func (c *CompatibilityDetails) CalculateOverall() {
	c.OverallScore = int(
		float64(c.PhysicalScore)*WeightPhysical +
			float64(c.EmotionalScore)*WeightEmotional +
			float64(c.MentalScore)*WeightMental +
			float64(c.SpiritualScore)*WeightSpiritual,
	)
}
