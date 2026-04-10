package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/stellara/backend/internal/adapter/handler/middleware"
	"github.com/stellara/backend/internal/usecase/chart"
)

type CompatibilityHandler struct {
	uc *chart.UseCase
}

func NewCompatibilityHandler(uc *chart.UseCase) *CompatibilityHandler {
	return &CompatibilityHandler{uc: uc}
}

func (h *CompatibilityHandler) GetFull(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	tier := middleware.GetTier(r.Context())
	locale := middleware.GetLocaleFromRequest(r)

	friendID, err := uuid.Parse(chi.URLParam(r, "friendID"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid friend id")
		return
	}

	result, err := h.uc.GetCompatibility(r.Context(), userID, friendID, tier, locale)
	if err != nil {
		respondError(w, http.StatusNotFound, "compatibility not available")
		return
	}
	respondJSON(w, http.StatusOK, result)
}

func (h *CompatibilityHandler) GetPhysical(w http.ResponseWriter, r *http.Request) {
	h.getDimension(w, r, "physical")
}

func (h *CompatibilityHandler) GetEmotional(w http.ResponseWriter, r *http.Request) {
	h.getDimension(w, r, "emotional")
}

func (h *CompatibilityHandler) GetMental(w http.ResponseWriter, r *http.Request) {
	h.getDimension(w, r, "mental")
}

func (h *CompatibilityHandler) getDimension(w http.ResponseWriter, r *http.Request, dimension string) {
	userID := middleware.GetUserID(r.Context())
	locale := middleware.GetLocaleFromRequest(r)

	friendID, err := uuid.Parse(chi.URLParam(r, "friendID"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid friend id")
		return
	}

	result, err := h.uc.GetCompatibilityDimension(r.Context(), userID, friendID, dimension, locale)
	if err != nil {
		respondError(w, http.StatusNotFound, "dimension analysis not available")
		return
	}
	respondJSON(w, http.StatusOK, result)
}
