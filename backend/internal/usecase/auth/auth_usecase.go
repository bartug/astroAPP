package auth

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/stellara/backend/internal/config"
	"github.com/stellara/backend/internal/domain"
	jwtpkg "github.com/stellara/backend/pkg/jwt"
)

type UseCase struct {
	userRepo  domain.UserRepository
	tokenRepo domain.RefreshTokenRepository
	cache     CacheRepository
	jwt       *jwtpkg.Manager
	oauth     config.OAuthConfig
}

type CacheRepository interface {
	Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error
	Get(ctx context.Context, key string, dest interface{}) error
	Del(ctx context.Context, key string) error
	GetSubscriptionTier(ctx context.Context, userID uuid.UUID) (string, error)
}

func NewUseCase(
	userRepo domain.UserRepository,
	tokenRepo domain.RefreshTokenRepository,
	cache CacheRepository,
	jwt *jwtpkg.Manager,
	oauth config.OAuthConfig,
) *UseCase {
	return &UseCase{
		userRepo:  userRepo,
		tokenRepo: tokenRepo,
		cache:     cache,
		jwt:       jwt,
		oauth:     oauth,
	}
}

type AuthResult struct {
	TokenPair *jwtpkg.TokenPair `json:"tokens"`
	User      *domain.User      `json:"user"`
	IsNewUser bool              `json:"is_new_user"`
}

// GoogleSignIn verifies the Google ID token and signs in / registers the user
func (uc *UseCase) GoogleSignIn(ctx context.Context, idToken, deviceInfo string) (*AuthResult, error) {
	// Verify Google ID token
	payload, err := verifyGoogleIDToken(ctx, idToken, uc.oauth.GoogleClientID)
	if err != nil {
		return nil, fmt.Errorf("verify google token: %w", err)
	}

	return uc.signInWithProvider(ctx, domain.AuthProviderGoogle, payload, deviceInfo)
}

// AppleSignIn verifies the Apple identity token and signs in / registers the user
func (uc *UseCase) AppleSignIn(ctx context.Context, identityToken, authCode, fullName, deviceInfo string) (*AuthResult, error) {
	payload, err := verifyAppleIdentityToken(ctx, identityToken, uc.oauth.AppleTeamID)
	if err != nil {
		return nil, fmt.Errorf("verify apple token: %w", err)
	}

	// Apple only sends name on first sign-in
	if fullName != "" {
		payload.Name = fullName
	}

	return uc.signInWithProvider(ctx, domain.AuthProviderApple, payload, deviceInfo)
}

func (uc *UseCase) signInWithProvider(ctx context.Context, provider domain.AuthProvider, payload *OAuthPayload, deviceInfo string) (*AuthResult, error) {
	isNewUser := false

	// Find or create user
	user, err := uc.userRepo.GetByProvider(ctx, provider, payload.Sub)
	if err != nil {
		// Create new user
		user = &domain.User{
			ID:           uuid.New(),
			Email:        payload.Email,
			DisplayName:  payload.Name,
			AvatarURL:    payload.Picture,
			AuthProvider: provider,
			ProviderID:   payload.Sub,
			Locale:       "en",
			Timezone:     "UTC",
			IsActive:     true,
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		}
		if err := uc.userRepo.Create(ctx, user); err != nil {
			return nil, fmt.Errorf("create user: %w", err)
		}
		isNewUser = true
		slog.Info("new user registered", "user_id", user.ID, "provider", provider)
	}

	if !user.IsActive {
		return nil, fmt.Errorf("user account is deactivated")
	}

	// Get subscription tier
	tier := "free"
	if t, err := uc.cache.GetSubscriptionTier(ctx, user.ID); err == nil {
		tier = t
	}

	// Generate token pair
	tokenPair, refreshHash, err := uc.jwt.GenerateTokenPair(user.ID, tier, user.Locale)
	if err != nil {
		return nil, fmt.Errorf("generate tokens: %w", err)
	}

	// Store refresh token
	refreshToken := &domain.RefreshToken{
		ID:         uuid.New(),
		UserID:     user.ID,
		TokenHash:  refreshHash,
		DeviceInfo: deviceInfo,
		ExpiresAt:  time.Now().Add(uc.jwt.RefreshExpiry()),
		CreatedAt:  time.Now(),
	}
	if err := uc.tokenRepo.Create(ctx, refreshToken); err != nil {
		return nil, fmt.Errorf("store refresh token: %w", err)
	}

	return &AuthResult{
		TokenPair: tokenPair,
		User:      user,
		IsNewUser: isNewUser,
	}, nil
}

// RefreshToken validates and rotates a refresh token
func (uc *UseCase) RefreshToken(ctx context.Context, rawToken, deviceInfo string) (*jwtpkg.TokenPair, error) {
	hash := jwtpkg.HashToken(rawToken)

	// Look up refresh token
	stored, err := uc.tokenRepo.GetByHash(ctx, hash)
	if err != nil {
		return nil, fmt.Errorf("invalid refresh token")
	}

	// Check if revoked (possible token theft)
	if stored.RevokedAt != nil {
		slog.Warn("revoked refresh token reuse detected, revoking all tokens", "user_id", stored.UserID)
		_ = uc.tokenRepo.RevokeAllForUser(ctx, stored.UserID)
		return nil, fmt.Errorf("refresh token has been revoked")
	}

	// Check expiry
	if time.Now().After(stored.ExpiresAt) {
		return nil, fmt.Errorf("refresh token expired")
	}

	// Revoke old token
	if err := uc.tokenRepo.Revoke(ctx, stored.ID); err != nil {
		return nil, fmt.Errorf("revoke old token: %w", err)
	}

	// Get user
	user, err := uc.userRepo.GetByID(ctx, stored.UserID)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}

	// Get subscription tier
	tier := "free"
	if t, err := uc.cache.GetSubscriptionTier(ctx, user.ID); err == nil {
		tier = t
	}

	// Generate new token pair
	tokenPair, newRefreshHash, err := uc.jwt.GenerateTokenPair(user.ID, tier, user.Locale)
	if err != nil {
		return nil, fmt.Errorf("generate tokens: %w", err)
	}

	// Store new refresh token
	newRefreshToken := &domain.RefreshToken{
		ID:         uuid.New(),
		UserID:     user.ID,
		TokenHash:  newRefreshHash,
		DeviceInfo: deviceInfo,
		ExpiresAt:  time.Now().Add(uc.jwt.RefreshExpiry()),
		CreatedAt:  time.Now(),
	}
	if err := uc.tokenRepo.Create(ctx, newRefreshToken); err != nil {
		return nil, fmt.Errorf("store new refresh token: %w", err)
	}

	return tokenPair, nil
}

// Logout revokes the refresh token
func (uc *UseCase) Logout(ctx context.Context, rawToken string) error {
	hash := jwtpkg.HashToken(rawToken)
	stored, err := uc.tokenRepo.GetByHash(ctx, hash)
	if err != nil {
		return nil
	}
	return uc.tokenRepo.Revoke(ctx, stored.ID)
}

// DeleteAccount removes the user and all associated data
func (uc *UseCase) DeleteAccount(ctx context.Context, userID uuid.UUID) error {
	if err := uc.tokenRepo.RevokeAllForUser(ctx, userID); err != nil {
		slog.Error("failed to revoke tokens during account deletion", "error", err)
	}
	return uc.userRepo.Delete(ctx, userID)
}

// GetUser returns user by ID
func (uc *UseCase) GetUser(ctx context.Context, userID uuid.UUID) (*domain.User, error) {
	return uc.userRepo.GetByID(ctx, userID)
}

// UpdateUser updates user profile fields
func (uc *UseCase) UpdateUser(ctx context.Context, user *domain.User) error {
	return uc.userRepo.Update(ctx, user)
}

// --- OAuth Token Verification ---

type OAuthPayload struct {
	Sub     string `json:"sub"`
	Email   string `json:"email"`
	Name    string `json:"name"`
	Picture string `json:"picture"`
}

func verifyGoogleIDToken(ctx context.Context, idToken, clientID string) (*OAuthPayload, error) {
	// Call Google's tokeninfo endpoint to verify
	url := "https://oauth2.googleapis.com/tokeninfo?id_token=" + idToken

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("google token verification request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("google token invalid (status %d): %s", resp.StatusCode, body)
	}

	var result struct {
		Sub      string `json:"sub"`
		Email    string `json:"email"`
		Name     string `json:"name"`
		Picture  string `json:"picture"`
		Aud      string `json:"aud"`
		Iss      string `json:"iss"`
		EmailVerified string `json:"email_verified"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode google response: %w", err)
	}

	// Verify audience
	if result.Aud != clientID {
		return nil, fmt.Errorf("token audience mismatch: expected %s, got %s", clientID, result.Aud)
	}

	// Verify issuer
	if result.Iss != "accounts.google.com" && result.Iss != "https://accounts.google.com" {
		return nil, fmt.Errorf("token issuer invalid: %s", result.Iss)
	}

	return &OAuthPayload{
		Sub:     result.Sub,
		Email:   result.Email,
		Name:    result.Name,
		Picture: result.Picture,
	}, nil
}

func verifyAppleIdentityToken(ctx context.Context, identityToken, teamID string) (*OAuthPayload, error) {
	// Apple identity token is a JWT signed by Apple
	// In production, verify against Apple's public keys from https://appleid.apple.com/auth/keys
	// For now, decode without verification and verify in production with proper key fetching

	// TODO: Implement full Apple JWT verification with cached public keys
	// This is a placeholder that extracts claims - production must verify signature

	parts := splitJWT(identityToken)
	if len(parts) != 3 {
		return nil, fmt.Errorf("invalid JWT format")
	}

	// Decode payload (middle part)
	payload, err := decodeJWTPayload(parts[1])
	if err != nil {
		return nil, fmt.Errorf("decode apple token payload: %w", err)
	}

	var claims struct {
		Sub   string `json:"sub"`
		Email string `json:"email"`
		Iss   string `json:"iss"`
		Aud   string `json:"aud"`
	}
	if err := json.Unmarshal(payload, &claims); err != nil {
		return nil, fmt.Errorf("unmarshal apple claims: %w", err)
	}

	if claims.Iss != "https://appleid.apple.com" {
		return nil, fmt.Errorf("invalid apple token issuer: %s", claims.Iss)
	}

	return &OAuthPayload{
		Sub:   claims.Sub,
		Email: claims.Email,
	}, nil
}

func splitJWT(token string) []string {
	var parts []string
	start := 0
	for i := 0; i < len(token); i++ {
		if token[i] == '.' {
			parts = append(parts, token[start:i])
			start = i + 1
		}
	}
	parts = append(parts, token[start:])
	return parts
}

func decodeJWTPayload(payload string) ([]byte, error) {
	// Add padding if needed
	switch len(payload) % 4 {
	case 2:
		payload += "=="
	case 3:
		payload += "="
	}

	return base64.URLEncoding.DecodeString(payload)
}
