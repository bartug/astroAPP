package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/google/uuid"

	jwtpkg "github.com/stellara/backend/pkg/jwt"
)

type ctxKey string

const (
	UserIDKey ctxKey = "user_id"
	TierKey   ctxKey = "tier"
	LocaleKey ctxKey = "locale"
)

type AuthMiddleware struct {
	jwt *jwtpkg.Manager
}

func NewAuthMiddleware(jwt *jwtpkg.Manager) *AuthMiddleware {
	return &AuthMiddleware{jwt: jwt}
}

func (m *AuthMiddleware) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, `{"error":"missing authorization header"}`, http.StatusUnauthorized)
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
			http.Error(w, `{"error":"invalid authorization format"}`, http.StatusUnauthorized)
			return
		}

		claims, err := m.jwt.ValidateAccessToken(parts[1])
		if err != nil {
			http.Error(w, `{"error":"invalid or expired token"}`, http.StatusUnauthorized)
			return
		}

		// Inject user context
		ctx := r.Context()
		ctx = context.WithValue(ctx, UserIDKey, claims.UserID)
		ctx = context.WithValue(ctx, TierKey, claims.Tier)
		ctx = context.WithValue(ctx, LocaleKey, claims.Locale)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// Helper functions to extract values from context
func GetUserID(ctx context.Context) uuid.UUID {
	if id, ok := ctx.Value(UserIDKey).(uuid.UUID); ok {
		return id
	}
	return uuid.Nil
}

func GetTier(ctx context.Context) string {
	if tier, ok := ctx.Value(TierKey).(string); ok {
		return tier
	}
	return "free"
}

func GetLocale(ctx context.Context) string {
	if locale, ok := ctx.Value(LocaleKey).(string); ok {
		return locale
	}
	return "en"
}

func GetLocaleFromRequest(r *http.Request) string {
	// 1. Check context (from JWT)
	if locale := GetLocale(r.Context()); locale != "" && locale != "en" {
		return locale
	}
	// 2. Check Accept-Language header
	if lang := r.Header.Get("Accept-Language"); lang != "" {
		// Take first language
		if idx := strings.IndexAny(lang, ",;"); idx > 0 {
			return lang[:idx]
		}
		return lang
	}
	return "en"
}
