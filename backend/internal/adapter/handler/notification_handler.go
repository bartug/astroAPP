package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/stellara/backend/internal/adapter/handler/middleware"
	"github.com/stellara/backend/internal/usecase/notification"
)

type NotificationHandler struct {
	uc *notification.UseCase
}

func NewNotificationHandler(uc *notification.UseCase) *NotificationHandler {
	return &NotificationHandler{uc: uc}
}

func (h *NotificationHandler) List(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())

	limit := 20
	offset := 0
	if l := r.URL.Query().Get("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 && v <= 100 {
			limit = v
		}
	}
	if o := r.URL.Query().Get("offset"); o != "" {
		if v, err := strconv.Atoi(o); err == nil && v >= 0 {
			offset = v
		}
	}

	notifications, err := h.uc.List(r.Context(), userID, limit, offset)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to list notifications")
		return
	}
	respondJSON(w, http.StatusOK, notifications)
}

func (h *NotificationHandler) MarkRead(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	notifID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid notification id")
		return
	}

	if err := h.uc.MarkRead(r.Context(), notifID, userID); err != nil {
		respondError(w, http.StatusInternalServerError, "failed to mark as read")
		return
	}
	respondJSON(w, http.StatusOK, map[string]string{"status": "read"})
}

type registerTokenReq struct {
	Platform string `json:"platform" validate:"required,oneof=ios android"`
	Token    string `json:"token" validate:"required"`
}

func (h *NotificationHandler) RegisterToken(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())

	var req registerTokenReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Platform == "" || req.Token == "" {
		respondError(w, http.StatusBadRequest, "platform and token are required")
		return
	}

	if err := h.uc.RegisterPushToken(r.Context(), userID, req.Platform, req.Token); err != nil {
		respondError(w, http.StatusInternalServerError, "failed to register token")
		return
	}
	respondJSON(w, http.StatusCreated, map[string]string{"status": "registered"})
}

func (h *NotificationHandler) UnregisterToken(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	token := chi.URLParam(r, "token")

	if err := h.uc.UnregisterPushToken(r.Context(), userID, token); err != nil {
		respondError(w, http.StatusInternalServerError, "failed to unregister token")
		return
	}
	respondJSON(w, http.StatusOK, map[string]string{"status": "unregistered"})
}

func (h *NotificationHandler) GetPreferences(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	prefs, err := h.uc.GetPreferences(r.Context(), userID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to get preferences")
		return
	}
	respondJSON(w, http.StatusOK, prefs)
}

func (h *NotificationHandler) UpdatePreferences(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())

	var req notification.UpdatePreferencesInput
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	prefs, err := h.uc.UpdatePreferences(r.Context(), userID, req)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to update preferences")
		return
	}
	respondJSON(w, http.StatusOK, prefs)
}
