package handler

import (
	"encoding/json"
	"net/http"

	"github.com/stellara/backend/internal/adapter/handler/middleware"
	"github.com/stellara/backend/internal/usecase/chart"
)

type ChartHandler struct {
	uc *chart.UseCase
}

func NewChartHandler(uc *chart.UseCase) *ChartHandler {
	return &ChartHandler{uc: uc}
}

type createChartRequest struct {
	BirthDate      string  `json:"birth_date" validate:"required"`
	BirthTime      string  `json:"birth_time"`
	BirthTimeKnown bool    `json:"birth_time_known"`
	Latitude       float64 `json:"latitude" validate:"required"`
	Longitude      float64 `json:"longitude" validate:"required"`
	PlaceName      string  `json:"place_name" validate:"required"`
	PlaceID        string  `json:"place_id"`
}

func (h *ChartHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())

	var req createChartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.BirthDate == "" || req.PlaceName == "" {
		respondError(w, http.StatusBadRequest, "birth_date, latitude, longitude, and place_name are required")
		return
	}

	result, err := h.uc.CreateOrUpdate(r.Context(), userID, chart.CreateChartInput{
		BirthDate:      req.BirthDate,
		BirthTime:      req.BirthTime,
		BirthTimeKnown: req.BirthTimeKnown,
		Latitude:       req.Latitude,
		Longitude:      req.Longitude,
		PlaceName:      req.PlaceName,
		PlaceID:        req.PlaceID,
	})
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to compute birth chart")
		return
	}

	respondJSON(w, http.StatusCreated, result)
}

func (h *ChartHandler) GetMy(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	result, err := h.uc.GetByUserID(r.Context(), userID)
	if err != nil {
		respondError(w, http.StatusNotFound, "birth chart not found, complete onboarding first")
		return
	}
	respondJSON(w, http.StatusOK, result)
}

func (h *ChartHandler) GetHouses(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	tier := middleware.GetTier(r.Context())
	locale := middleware.GetLocaleFromRequest(r)

	houses, err := h.uc.GetHouseAnalysis(r.Context(), userID, tier, locale)
	if err != nil {
		respondError(w, http.StatusNotFound, "birth chart not found")
		return
	}
	respondJSON(w, http.StatusOK, houses)
}

func (h *ChartHandler) GetTransits(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	locale := middleware.GetLocaleFromRequest(r)

	transits, err := h.uc.GetCurrentTransits(r.Context(), userID, locale)
	if err != nil {
		respondError(w, http.StatusNotFound, "birth chart not found")
		return
	}
	respondJSON(w, http.StatusOK, transits)
}
