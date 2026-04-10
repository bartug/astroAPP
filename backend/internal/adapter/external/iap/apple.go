package iap

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type AppleIAPVerifier struct {
	bundleID   string
	issSID     string // App Store Connect Issuer ID
	keyID      string
	privateKey string // .p8 private key content
	sandbox    bool
	httpClient *http.Client
}

type AppleTransactionInfo struct {
	TransactionID         string `json:"transactionId"`
	OriginalTransactionID string `json:"originalTransactionId"`
	ProductID             string `json:"productId"`
	Type                  string `json:"type"`
	ExpiresDate           int64  `json:"expiresDate"`
	PurchaseDate          int64  `json:"purchaseDate"`
	Environment           string `json:"environment"`
}

type AppleNotificationPayload struct {
	NotificationType string `json:"notificationType"`
	Subtype          string `json:"subtype"`
	Data             struct {
		SignedTransactionInfo string `json:"signedTransactionInfo"`
	} `json:"data"`
}

func NewAppleIAPVerifier(bundleID, issuerID, keyID, privateKey string, sandbox bool) *AppleIAPVerifier {
	return &AppleIAPVerifier{
		bundleID:   bundleID,
		issSID:     issuerID,
		keyID:      keyID,
		privateKey: privateKey,
		sandbox:    sandbox,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

// VerifyTransaction verifies a StoreKit 2 JWS transaction
func (v *AppleIAPVerifier) VerifyTransaction(ctx context.Context, signedTransaction string) (*AppleTransactionInfo, error) {
	// In production, decode and verify the JWS (JSON Web Signature)
	// signed by Apple's certificate chain
	// For now, this is a placeholder that parses the payload

	// TODO: Implement full JWS verification with Apple's root certificate
	// 1. Decode JWS header to get x5c certificate chain
	// 2. Verify certificate chain against Apple's root CA
	// 3. Verify JWS signature using leaf certificate
	// 4. Decode and return payload

	return nil, fmt.Errorf("apple IAP verification not yet implemented - need JWS verification")
}

// GetTransactionHistory fetches transaction history from App Store Server API
func (v *AppleIAPVerifier) GetTransactionHistory(ctx context.Context, originalTransactionID string) ([]AppleTransactionInfo, error) {
	baseURL := "https://api.storekit.itunes.apple.com"
	if v.sandbox {
		baseURL = "https://api.storekit-sandbox.itunes.apple.com"
	}

	url := fmt.Sprintf("%s/inApps/v1/history/%s", baseURL, originalTransactionID)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	// TODO: Generate JWT bearer token for App Store Server API auth
	// req.Header.Set("Authorization", "Bearer "+token)

	resp, err := v.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch history: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("app store API error (status %d): %s", resp.StatusCode, string(body))
	}

	var result struct {
		SignedTransactions []string `json:"signedTransactions"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}

	// TODO: Decode each signed transaction JWS
	return nil, nil
}

// ParseNotification parses an App Store Server Notification V2
func (v *AppleIAPVerifier) ParseNotification(signedPayload string) (*AppleNotificationPayload, error) {
	// TODO: Verify JWS and decode payload
	return nil, fmt.Errorf("notification parsing not yet implemented")
}
