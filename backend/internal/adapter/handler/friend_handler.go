package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/stellara/backend/internal/adapter/handler/middleware"
	"github.com/stellara/backend/internal/usecase/friendship"
)

type FriendHandler struct {
	uc *friendship.UseCase
}

func NewFriendHandler(uc *friendship.UseCase) *FriendHandler {
	return &FriendHandler{uc: uc}
}

func (h *FriendHandler) List(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	friends, err := h.uc.ListFriends(r.Context(), userID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to list friends")
		return
	}
	respondJSON(w, http.StatusOK, friends)
}

type sendRequestReq struct {
	Code   string `json:"code"`
	UserID string `json:"user_id"`
}

func (h *FriendHandler) SendRequest(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())

	var req sendRequestReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Code == "" && req.UserID == "" {
		respondError(w, http.StatusBadRequest, "code or user_id is required")
		return
	}

	var targetID uuid.UUID
	var err error

	if req.Code != "" {
		targetID, err = h.uc.ResolveCode(r.Context(), req.Code)
		if err != nil {
			respondError(w, http.StatusNotFound, "invalid friend code")
			return
		}
	} else {
		targetID, err = uuid.Parse(req.UserID)
		if err != nil {
			respondError(w, http.StatusBadRequest, "invalid user_id")
			return
		}
	}

	if targetID == userID {
		respondError(w, http.StatusBadRequest, "cannot add yourself as a friend")
		return
	}

	result, err := h.uc.SendRequest(r.Context(), userID, targetID)
	if err != nil {
		respondError(w, http.StatusConflict, err.Error())
		return
	}

	respondJSON(w, http.StatusCreated, result)
}

func (h *FriendHandler) Accept(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	friendshipID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid friendship id")
		return
	}

	if err := h.uc.AcceptRequest(r.Context(), userID, friendshipID); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"status": "accepted"})
}

func (h *FriendHandler) Remove(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	friendshipID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid friendship id")
		return
	}

	if err := h.uc.RemoveFriend(r.Context(), userID, friendshipID); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"status": "removed"})
}

func (h *FriendHandler) PendingRequests(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	pending, err := h.uc.ListPending(r.Context(), userID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to list pending requests")
		return
	}
	respondJSON(w, http.StatusOK, pending)
}

func (h *FriendHandler) GenerateCode(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	code, err := h.uc.GenerateCode(r.Context(), userID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to generate code")
		return
	}
	respondJSON(w, http.StatusCreated, code)
}

func (h *FriendHandler) ResolveCode(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")
	preview, err := h.uc.GetCodePreview(r.Context(), code)
	if err != nil {
		respondError(w, http.StatusNotFound, "invalid or expired code")
		return
	}
	respondJSON(w, http.StatusOK, preview)
}
