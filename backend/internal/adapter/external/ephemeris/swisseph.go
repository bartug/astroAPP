package ephemeris

/*
// Uncomment when Swiss Ephemeris C library is installed:
// #cgo CFLAGS: -I${SRCDIR}/swisseph
// #cgo LDFLAGS: -L${SRCDIR}/swisseph -lswe -lm
// #include "swephexp.h"
// #include <stdlib.h>
*/
import "C"

import (
	"fmt"
	"math"
	"time"
)

// Planet indices matching Swiss Ephemeris constants
const (
	SE_SUN     = 0
	SE_MOON    = 1
	SE_MERCURY = 2
	SE_VENUS   = 3
	SE_MARS    = 4
	SE_JUPITER = 5
	SE_SATURN  = 6
	SE_URANUS  = 7
	SE_NEPTUNE = 8
	SE_PLUTO   = 9
	SE_CHIRON  = 15
	SE_NNODE   = 10 // North Node (True Node)
)

// Aspect types and their angles
var AspectAngles = map[string]float64{
	"conjunction": 0,
	"sextile":     60,
	"square":      90,
	"trine":       120,
	"opposition":  180,
}

// Orb tolerances per aspect type
var AspectOrbs = map[string]float64{
	"conjunction": 8.0,
	"sextile":     6.0,
	"square":      7.0,
	"trine":       8.0,
	"opposition":  8.0,
}

// Planet names
var PlanetNames = map[int]string{
	SE_SUN: "Sun", SE_MOON: "Moon", SE_MERCURY: "Mercury",
	SE_VENUS: "Venus", SE_MARS: "Mars", SE_JUPITER: "Jupiter",
	SE_SATURN: "Saturn", SE_URANUS: "Uranus", SE_NEPTUNE: "Neptune",
	SE_PLUTO: "Pluto", SE_CHIRON: "Chiron", SE_NNODE: "North Node",
}

type SwissEphemeris struct {
	ephePath string
}

func New(ephePath string) *SwissEphemeris {
	// TODO: When CGO is enabled:
	// cpath := C.CString(ephePath)
	// defer C.free(unsafe.Pointer(cpath))
	// C.swe_set_ephe_path(cpath)
	return &SwissEphemeris{ephePath: ephePath}
}

func (s *SwissEphemeris) Close() {
	// C.swe_close()
}

// PlanetPosition holds computed position data
type PlanetPosition struct {
	Planet     string  `json:"planet"`
	Longitude  float64 `json:"longitude"`
	Latitude   float64 `json:"latitude"`
	Distance   float64 `json:"distance"`
	Speed      float64 `json:"speed"`
	Sign       int     `json:"sign"`
	Degree     float64 `json:"degree"`
	House      int     `json:"house"`
	Retrograde bool    `json:"retrograde"`
}

// HouseCusp holds house cusp data
type HouseCusp struct {
	Number int     `json:"number"`
	Sign   int     `json:"sign"`
	Degree float64 `json:"degree"`
	Cusp   float64 `json:"cusp"` // Absolute longitude
}

// Aspect holds aspect data between two planets
type Aspect struct {
	Planet1 string  `json:"planet1"`
	Planet2 string  `json:"planet2"`
	Type    string  `json:"type"`
	Angle   float64 `json:"angle"`
	Orb     float64 `json:"orb"`
	Exact   float64 `json:"exact"`
}

// ChartResult holds the complete chart calculation
type ChartResult struct {
	JulianDay float64          `json:"julian_day"`
	Planets   []PlanetPosition `json:"planets"`
	Houses    []HouseCusp      `json:"houses"`
	Aspects   []Aspect         `json:"aspects"`
	SunSign   int              `json:"sun_sign"`
	MoonSign  *int             `json:"moon_sign"`
	RisingSign *int            `json:"rising_sign"`
}

// DateToJulianDay converts a date/time to Julian Day number
func DateToJulianDay(t time.Time) float64 {
	// Julian Day calculation
	year := float64(t.Year())
	month := float64(t.Month())
	day := float64(t.Day())
	hour := float64(t.Hour()) + float64(t.Minute())/60.0 + float64(t.Second())/3600.0

	if month <= 2 {
		year--
		month += 12
	}

	a := math.Floor(year / 100)
	b := 2 - a + math.Floor(a/4)

	jd := math.Floor(365.25*(year+4716)) + math.Floor(30.6001*(month+1)) + day + hour/24.0 + b - 1524.5

	return jd
}

// CalculateChart computes the full natal chart
func (s *SwissEphemeris) CalculateChart(birthDate time.Time, birthTime *time.Time, lat, lon float64) (*ChartResult, error) {
	var calcTime time.Time
	if birthTime != nil {
		calcTime = time.Date(
			birthDate.Year(), birthDate.Month(), birthDate.Day(),
			birthTime.Hour(), birthTime.Minute(), birthTime.Second(), 0,
			time.UTC,
		)
	} else {
		// Use noon if birth time unknown
		calcTime = time.Date(
			birthDate.Year(), birthDate.Month(), birthDate.Day(),
			12, 0, 0, 0, time.UTC,
		)
	}

	jd := DateToJulianDay(calcTime)

	result := &ChartResult{
		JulianDay: jd,
	}

	// Calculate planet positions
	planetIDs := []int{SE_SUN, SE_MOON, SE_MERCURY, SE_VENUS, SE_MARS, SE_JUPITER, SE_SATURN, SE_URANUS, SE_NEPTUNE, SE_PLUTO, SE_CHIRON, SE_NNODE}

	for _, pid := range planetIDs {
		pos, err := s.calcPlanet(jd, pid)
		if err != nil {
			continue
		}
		result.Planets = append(result.Planets, *pos)
	}

	// Set sun sign
	if len(result.Planets) > 0 {
		result.SunSign = result.Planets[0].Sign
	}

	// Calculate houses if birth time is known
	if birthTime != nil {
		houses, asc, err := s.calcHouses(jd, lat, lon)
		if err == nil {
			result.Houses = houses

			// Set rising sign from ascendant
			risingSign := int(asc / 30.0)
			result.RisingSign = &risingSign

			// Set moon sign
			if len(result.Planets) > 1 {
				moonSign := result.Planets[1].Sign
				result.MoonSign = &moonSign
			}

			// Assign planets to houses
			for i := range result.Planets {
				result.Planets[i].House = findHouse(result.Planets[i].Longitude, houses)
			}
		}
	} else if len(result.Planets) > 1 {
		moonSign := result.Planets[1].Sign
		result.MoonSign = &moonSign
	}

	// Calculate aspects
	result.Aspects = s.calcAspects(result.Planets)

	return result, nil
}

// calcPlanet calculates a single planet's position
func (s *SwissEphemeris) calcPlanet(jd float64, planet int) (*PlanetPosition, error) {
	// TODO: Replace with actual Swiss Ephemeris CGO call:
	// var xx [6]C.double
	// var serr [256]C.char
	// flags := C.int(C.SEFLG_SPEED | C.SEFLG_SWIEPH)
	// ret := C.swe_calc_ut(C.double(jd), C.int(planet), flags, &xx[0], &serr[0])

	// For now, use simplified calculation based on mean motions
	longitude := estimatePlanetLongitude(jd, planet)
	speed := estimatePlanetSpeed(planet)

	sign := int(longitude / 30.0)
	degree := math.Mod(longitude, 30.0)
	retrograde := speed < 0

	name := PlanetNames[planet]
	if name == "" {
		name = fmt.Sprintf("Planet_%d", planet)
	}

	return &PlanetPosition{
		Planet:     name,
		Longitude:  longitude,
		Sign:       sign,
		Degree:     math.Round(degree*100) / 100,
		Speed:      speed,
		Retrograde: retrograde,
	}, nil
}

// calcHouses calculates Placidus house cusps
func (s *SwissEphemeris) calcHouses(jd, lat, lon float64) ([]HouseCusp, float64, error) {
	// TODO: Replace with actual Swiss Ephemeris CGO call:
	// var cusps [13]C.double  // cusps[1..12]
	// var ascmc [10]C.double  // ascmc[0]=ASC, ascmc[1]=MC
	// C.swe_houses(C.double(jd), C.double(lat), C.double(lon), C.char('P'), &cusps[0], &ascmc[0])

	// Simplified: equal house system from estimated ascendant
	// Ascendant depends on local sidereal time
	lst := estimateLST(jd, lon)
	asc := math.Mod(lst*15.0, 360.0) // Very rough approximation

	houses := make([]HouseCusp, 12)
	for i := 0; i < 12; i++ {
		cusp := math.Mod(asc+float64(i)*30.0, 360.0)
		houses[i] = HouseCusp{
			Number: i + 1,
			Sign:   int(cusp / 30.0),
			Degree: math.Round(math.Mod(cusp, 30.0)*100) / 100,
			Cusp:   cusp,
		}
	}

	return houses, asc, nil
}

// calcAspects calculates aspects between all planet pairs
func (s *SwissEphemeris) calcAspects(planets []PlanetPosition) []Aspect {
	var aspects []Aspect

	for i := 0; i < len(planets); i++ {
		for j := i + 1; j < len(planets); j++ {
			diff := math.Abs(planets[i].Longitude - planets[j].Longitude)
			if diff > 180 {
				diff = 360 - diff
			}

			for aspectName, angle := range AspectAngles {
				orb := math.Abs(diff - angle)
				maxOrb := AspectOrbs[aspectName]

				if orb <= maxOrb {
					aspects = append(aspects, Aspect{
						Planet1: planets[i].Planet,
						Planet2: planets[j].Planet,
						Type:    aspectName,
						Angle:   angle,
						Orb:     math.Round(orb*100) / 100,
						Exact:   angle,
					})
					break // Only one aspect per pair
				}
			}
		}
	}

	return aspects
}

// findHouse determines which house a longitude falls in
func findHouse(longitude float64, houses []HouseCusp) int {
	for i := 0; i < 12; i++ {
		next := (i + 1) % 12
		start := houses[i].Cusp
		end := houses[next].Cusp

		if end < start {
			// Wraps around 0 degrees
			if longitude >= start || longitude < end {
				return i + 1
			}
		} else {
			if longitude >= start && longitude < end {
				return i + 1
			}
		}
	}
	return 1
}

// --- Simplified estimation functions (to be replaced by Swiss Ephemeris) ---

// Mean daily motions in degrees
var meanMotions = map[int]float64{
	SE_SUN: 0.9856, SE_MOON: 13.1764, SE_MERCURY: 1.3833,
	SE_VENUS: 1.2, SE_MARS: 0.5240, SE_JUPITER: 0.0831,
	SE_SATURN: 0.0335, SE_URANUS: 0.0117, SE_NEPTUNE: 0.006,
	SE_PLUTO: 0.004, SE_CHIRON: 0.02, SE_NNODE: -0.0529,
}

// Reference epoch: J2000.0 = 2000-01-01 12:00 UTC = JD 2451545.0
var j2000Longitudes = map[int]float64{
	SE_SUN: 280.46, SE_MOON: 218.32, SE_MERCURY: 252.25,
	SE_VENUS: 181.98, SE_MARS: 355.45, SE_JUPITER: 34.35,
	SE_SATURN: 49.94, SE_URANUS: 313.23, SE_NEPTUNE: 304.88,
	SE_PLUTO: 238.93, SE_CHIRON: 120.0, SE_NNODE: 125.04,
}

func estimatePlanetLongitude(jd float64, planet int) float64 {
	j2000 := 2451545.0
	days := jd - j2000

	baseLong := j2000Longitudes[planet]
	motion := meanMotions[planet]

	longitude := math.Mod(baseLong+motion*days, 360.0)
	if longitude < 0 {
		longitude += 360
	}
	return longitude
}

func estimatePlanetSpeed(planet int) float64 {
	return meanMotions[planet]
}

func estimateLST(jd, lon float64) float64 {
	// Greenwich Mean Sidereal Time approximation
	j2000 := 2451545.0
	t := (jd - j2000) / 36525.0
	gmst := 280.46061837 + 360.98564736629*(jd-j2000) + 0.000387933*t*t
	lst := math.Mod(gmst+lon, 360.0) / 15.0
	if lst < 0 {
		lst += 24
	}
	return lst
}

// --- Synastry computation ---

type SynastryResult struct {
	PhysicalScore  int      `json:"physical_score"`
	EmotionalScore int      `json:"emotional_score"`
	MentalScore    int      `json:"mental_score"`
	SpiritualScore int      `json:"spiritual_score"`
	OverallScore   int      `json:"overall_score"`
	CrossAspects   []Aspect `json:"cross_aspects"`
}

// CalculateSynastry computes compatibility between two charts
func (s *SwissEphemeris) CalculateSynastry(chart1, chart2 *ChartResult) *SynastryResult {
	result := &SynastryResult{}

	// Calculate cross-chart aspects
	for _, p1 := range chart1.Planets {
		for _, p2 := range chart2.Planets {
			diff := math.Abs(p1.Longitude - p2.Longitude)
			if diff > 180 {
				diff = 360 - diff
			}

			for aspectName, angle := range AspectAngles {
				orb := math.Abs(diff - angle)
				maxOrb := AspectOrbs[aspectName] * 0.8 // Tighter orbs for synastry

				if orb <= maxOrb {
					result.CrossAspects = append(result.CrossAspects, Aspect{
						Planet1: p1.Planet,
						Planet2: p2.Planet,
						Type:    aspectName,
						Angle:   angle,
						Orb:     math.Round(orb*100) / 100,
					})
				}
			}
		}
	}

	// Score dimensions based on relevant planet pairs
	result.PhysicalScore = s.scorePhysical(result.CrossAspects)
	result.EmotionalScore = s.scoreEmotional(result.CrossAspects)
	result.MentalScore = s.scoreMental(result.CrossAspects)
	result.SpiritualScore = s.scoreSpiritual(result.CrossAspects)

	// Weighted overall
	result.OverallScore = int(
		float64(result.PhysicalScore)*0.25 +
			float64(result.EmotionalScore)*0.30 +
			float64(result.MentalScore)*0.25 +
			float64(result.SpiritualScore)*0.20,
	)

	return result
}

// Aspect weight scores
var aspectWeights = map[string]int{
	"conjunction": 10,
	"trine":       8,
	"sextile":     6,
	"square":      4,
	"opposition":  3,
}

func (s *SwissEphemeris) scorePhysical(aspects []Aspect) int {
	score := 50 // Base score
	physicalPlanets := map[string]bool{"Mars": true, "Venus": true, "Sun": true}

	for _, a := range aspects {
		if physicalPlanets[a.Planet1] || physicalPlanets[a.Planet2] {
			weight := aspectWeights[a.Type]
			if a.Type == "conjunction" || a.Type == "trine" || a.Type == "sextile" {
				score += weight
			} else {
				score += weight / 2 // Challenging aspects still create attraction
			}
		}
	}
	return clampScore(score)
}

func (s *SwissEphemeris) scoreEmotional(aspects []Aspect) int {
	score := 50
	emotionalPlanets := map[string]bool{"Moon": true, "Venus": true, "Neptune": true}

	for _, a := range aspects {
		if emotionalPlanets[a.Planet1] || emotionalPlanets[a.Planet2] {
			weight := aspectWeights[a.Type]
			if a.Type == "conjunction" || a.Type == "trine" || a.Type == "sextile" {
				score += weight
			} else {
				score -= weight / 3
			}
		}
	}
	return clampScore(score)
}

func (s *SwissEphemeris) scoreMental(aspects []Aspect) int {
	score := 50
	mentalPlanets := map[string]bool{"Mercury": true, "Jupiter": true, "Sun": true}

	for _, a := range aspects {
		if mentalPlanets[a.Planet1] || mentalPlanets[a.Planet2] {
			weight := aspectWeights[a.Type]
			score += weight
		}
	}
	return clampScore(score)
}

func (s *SwissEphemeris) scoreSpiritual(aspects []Aspect) int {
	score := 50
	spiritualPlanets := map[string]bool{"Neptune": true, "Jupiter": true, "Pluto": true, "North Node": true}

	for _, a := range aspects {
		if spiritualPlanets[a.Planet1] || spiritualPlanets[a.Planet2] {
			weight := aspectWeights[a.Type]
			score += weight
		}
	}
	return clampScore(score)
}

func clampScore(score int) int {
	if score < 0 {
		return 0
	}
	if score > 100 {
		return 100
	}
	return score
}
