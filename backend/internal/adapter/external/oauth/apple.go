package oauth

import (
	"context"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type AppleUser struct {
	ID    string
	Email string
}

type AppleVerifier struct {
	bundleID   string
	httpClient *http.Client
	publicKeys map[string]*rsa.PublicKey
}

type appleKey struct {
	Kty string `json:"kty"`
	Kid string `json:"kid"`
	Use string `json:"use"`
	Alg string `json:"alg"`
	N   string `json:"n"`
	E   string `json:"e"`
}

func NewAppleVerifier(bundleID string) *AppleVerifier {
	return &AppleVerifier{
		bundleID:   bundleID,
		httpClient: &http.Client{Timeout: 10 * time.Second},
		publicKeys: make(map[string]*rsa.PublicKey),
	}
}

// VerifyIDToken verifies an Apple identity token
func (v *AppleVerifier) VerifyIDToken(ctx context.Context, idToken string) (*AppleUser, error) {
	// Fetch Apple's public keys if not cached
	if len(v.publicKeys) == 0 {
		if err := v.fetchPublicKeys(ctx); err != nil {
			return nil, fmt.Errorf("fetch apple public keys: %w", err)
		}
	}

	// Parse the token header to get the key ID
	parts := strings.Split(idToken, ".")
	if len(parts) != 3 {
		return nil, fmt.Errorf("invalid token format")
	}

	headerBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, fmt.Errorf("decode header: %w", err)
	}

	var header struct {
		Kid string `json:"kid"`
		Alg string `json:"alg"`
	}
	if err := json.Unmarshal(headerBytes, &header); err != nil {
		return nil, fmt.Errorf("unmarshal header: %w", err)
	}

	pubKey, ok := v.publicKeys[header.Kid]
	if !ok {
		// Refetch keys in case they rotated
		if err := v.fetchPublicKeys(ctx); err != nil {
			return nil, fmt.Errorf("refetch apple public keys: %w", err)
		}
		pubKey, ok = v.publicKeys[header.Kid]
		if !ok {
			return nil, fmt.Errorf("unknown key ID: %s", header.Kid)
		}
	}

	// Parse and validate the token
	token, err := jwt.Parse(idToken, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return pubKey, nil
	}, jwt.WithValidMethods([]string{"RS256"}))

	if err != nil {
		return nil, fmt.Errorf("validate token: %w", err)
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token claims")
	}

	// Verify issuer and audience
	iss, _ := claims["iss"].(string)
	if iss != "https://appleid.apple.com" {
		return nil, fmt.Errorf("invalid issuer: %s", iss)
	}

	aud, _ := claims["aud"].(string)
	if aud != v.bundleID {
		return nil, fmt.Errorf("invalid audience: %s", aud)
	}

	sub, _ := claims["sub"].(string)
	email, _ := claims["email"].(string)

	return &AppleUser{
		ID:    sub,
		Email: email,
	}, nil
}

func (v *AppleVerifier) fetchPublicKeys(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, "GET", "https://appleid.apple.com/auth/keys", nil)
	if err != nil {
		return err
	}

	resp, err := v.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	var keySet struct {
		Keys []appleKey `json:"keys"`
	}
	if err := json.Unmarshal(body, &keySet); err != nil {
		return err
	}

	for _, key := range keySet.Keys {
		pubKey, err := parseRSAPublicKey(key)
		if err != nil {
			continue
		}
		v.publicKeys[key.Kid] = pubKey
	}

	return nil
}

func parseRSAPublicKey(key appleKey) (*rsa.PublicKey, error) {
	nBytes, err := base64.RawURLEncoding.DecodeString(key.N)
	if err != nil {
		return nil, err
	}

	eBytes, err := base64.RawURLEncoding.DecodeString(key.E)
	if err != nil {
		return nil, err
	}

	n := new(big.Int).SetBytes(nBytes)
	e := new(big.Int).SetBytes(eBytes)

	return &rsa.PublicKey{
		N: n,
		E: int(e.Int64()),
	}, nil
}
