package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/stellara/backend/internal/adapter/handler/middleware"
	"github.com/stellara/backend/internal/usecase/horoscope"
)

type HoroscopeHandler struct {
	uc *horoscope.UseCase
}

func NewHoroscopeHandler(uc *horoscope.UseCase) *HoroscopeHandler {
	return &HoroscopeHandler{uc: uc}
}

func (h *HoroscopeHandler) GetDaily(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	tier := middleware.GetTier(r.Context())
	locale := middleware.GetLocaleFromRequest(r)

	result, err := h.uc.GetDaily(r.Context(), userID, tier, locale)
	if err != nil {
		respondError(w, http.StatusNotFound, "daily horoscope not available yet")
		return
	}
	respondJSON(w, http.StatusOK, result)
}

func (h *HoroscopeHandler) GetByDate(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	tier := middleware.GetTier(r.Context())
	locale := middleware.GetLocaleFromRequest(r)
	date := chi.URLParam(r, "date")

	result, err := h.uc.GetByDate(r.Context(), userID, date, tier, locale)
	if err != nil {
		respondError(w, http.StatusNotFound, "horoscope not available for this date")
		return
	}
	respondJSON(w, http.StatusOK, result)
}
