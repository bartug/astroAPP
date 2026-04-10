package handler

import (
	"encoding/json"
	"net/http"

	"github.com/stellara/backend/internal/adapter/handler/middleware"
	"github.com/stellara/backend/internal/usecase/subscription"
)

type SubscriptionHandler struct {
	uc *subscription.UseCase
}

func NewSubscriptionHandler(uc *subscription.UseCase) *SubscriptionHandler {
	return &SubscriptionHandler{uc: uc}
}

func (h *SubscriptionHandler) GetStatus(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	sub, err := h.uc.GetStatus(r.Context(), userID)
	if err != nil {
		respondJSON(w, http.StatusOK, map[string]string{"tier": "free"})
		return
	}
	respondJSON(w, http.StatusOK, sub)
}

type verifyAppleReq struct {
	TransactionJWS string `json:"transaction_jws" validate:"required"`
}

func (h *SubscriptionHandler) VerifyApple(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())

	var req verifyAppleReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	sub, err := h.uc.VerifyApplePurchase(r.Context(), userID, req.TransactionJWS)
	if err != nil {
		respondError(w, http.StatusBadRequest, "verification failed: "+err.Error())
		return
	}
	respondJSON(w, http.StatusOK, sub)
}

type verifyGoogleReq struct {
	PurchaseToken string `json:"purchase_token" validate:"required"`
	ProductID     string `json:"product_id" validate:"required"`
}

func (h *SubscriptionHandler) VerifyGoogle(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())

	var req verifyGoogleReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	sub, err := h.uc.VerifyGooglePurchase(r.Context(), userID, req.PurchaseToken, req.ProductID)
	if err != nil {
		respondError(w, http.StatusBadRequest, "verification failed: "+err.Error())
		return
	}
	respondJSON(w, http.StatusOK, sub)
}

func (h *SubscriptionHandler) AppleWebhook(w http.ResponseWriter, r *http.Request) {
	var payload map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		respondError(w, http.StatusBadRequest, "invalid payload")
		return
	}

	if err := h.uc.HandleAppleNotification(r.Context(), payload); err != nil {
		respondError(w, http.StatusInternalServerError, "webhook processing failed")
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (h *SubscriptionHandler) GoogleWebhook(w http.ResponseWriter, r *http.Request) {
	var payload map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		respondError(w, http.StatusBadRequest, "invalid payload")
		return
	}

	if err := h.uc.HandleGoogleNotification(r.Context(), payload); err != nil {
		respondError(w, http.StatusInternalServerError, "webhook processing failed")
		return
	}
	w.WriteHeader(http.StatusOK)
}
