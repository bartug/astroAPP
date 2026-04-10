package middleware

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
)

type SubscriptionCache interface {
	GetSubscriptionTier(ctx context.Context, userID uuid.UUID) (string, error)
}

type SubscriptionGate struct {
	cache SubscriptionCache
}

func NewSubscriptionGate(cache SubscriptionCache) *SubscriptionGate {
	return &SubscriptionGate{cache: cache}
}

func (sg *SubscriptionGate) RequirePremium(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Fast path: check JWT claim
		tier := GetTier(r.Context())
		if tier == "premium" {
			next.ServeHTTP(w, r)
			return
		}

		// Slow path: check cache/DB
		userID := GetUserID(r.Context())
		if userID == uuid.Nil {
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}

		cachedTier, err := sg.cache.GetSubscriptionTier(r.Context(), userID)
		if err == nil && cachedTier == "premium" {
			next.ServeHTTP(w, r)
			return
		}

		// Not premium
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"error":       "premium_required",
			"message":     "This feature requires a Stellara Premium subscription",
			"upgrade_url": "stellara://subscription",
		})
	})
}

// OptionalPremium doesn't block but sets a flag in context
func (sg *SubscriptionGate) OptionalPremium(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tier := GetTier(r.Context())
		if tier != "premium" {
			userID := GetUserID(r.Context())
			if t, err := sg.cache.GetSubscriptionTier(r.Context(), userID); err == nil {
				tier = t
			}
		}
		ctx := context.WithValue(r.Context(), TierKey, tier)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
