package handler

import (
	"encoding/json"
	"net/http"

	"github.com/stellara/backend/internal/adapter/handler/middleware"
	"github.com/stellara/backend/internal/usecase/auth"
)

type AuthHandler struct {
	uc *auth.UseCase
}

func NewAuthHandler(uc *auth.UseCase) *AuthHandler {
	return &AuthHandler{uc: uc}
}

type googleSignInRequest struct {
	IDToken    string `json:"id_token" validate:"required"`
	DeviceInfo string `json:"device_info"`
}

func (h *AuthHandler) GoogleSignIn(w http.ResponseWriter, r *http.Request) {
	var req googleSignInRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.IDToken == "" {
		respondError(w, http.StatusBadRequest, "id_token is required")
		return
	}

	result, err := h.uc.GoogleSignIn(r.Context(), req.IDToken, req.DeviceInfo)
	if err != nil {
		respondError(w, http.StatusUnauthorized, "authentication failed")
		return
	}

	respondJSON(w, http.StatusOK, result)
}

type appleSignInRequest struct {
	IdentityToken     string `json:"identity_token" validate:"required"`
	AuthorizationCode string `json:"authorization_code"`
	FullName          string `json:"full_name"`
	DeviceInfo        string `json:"device_info"`
}

func (h *AuthHandler) AppleSignIn(w http.ResponseWriter, r *http.Request) {
	var req appleSignInRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.IdentityToken == "" {
		respondError(w, http.StatusBadRequest, "identity_token is required")
		return
	}

	result, err := h.uc.AppleSignIn(r.Context(), req.IdentityToken, req.AuthorizationCode, req.FullName, req.DeviceInfo)
	if err != nil {
		respondError(w, http.StatusUnauthorized, "authentication failed")
		return
	}

	respondJSON(w, http.StatusOK, result)
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
	DeviceInfo   string `json:"device_info"`
}

func (h *AuthHandler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	var req refreshRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.RefreshToken == "" {
		respondError(w, http.StatusBadRequest, "refresh_token is required")
		return
	}

	tokenPair, err := h.uc.RefreshToken(r.Context(), req.RefreshToken, req.DeviceInfo)
	if err != nil {
		respondError(w, http.StatusUnauthorized, "invalid refresh token")
		return
	}

	respondJSON(w, http.StatusOK, tokenPair)
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	_ = h.uc.Logout(r.Context(), req.RefreshToken)
	respondJSON(w, http.StatusOK, map[string]string{"status": "logged_out"})
}

func (h *AuthHandler) DeleteAccount(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	if err := h.uc.DeleteAccount(r.Context(), userID); err != nil {
		respondError(w, http.StatusInternalServerError, "failed to delete account")
		return
	}
	respondJSON(w, http.StatusOK, map[string]string{"status": "account_deleted"})
}
