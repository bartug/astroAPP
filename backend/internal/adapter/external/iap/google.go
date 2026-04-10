package iap

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type GoogleIAPVerifier struct {
	packageName    string
	serviceAccount json.RawMessage // service account JSON key
	httpClient     *http.Client
	accessToken    string
	tokenExpiry    time.Time
}

type GoogleSubscriptionInfo struct {
	Kind                 string `json:"kind"`
	StartTimeMillis      string `json:"startTimeMillis"`
	ExpiryTimeMillis     string `json:"expiryTimeMillis"`
	AutoRenewing         bool   `json:"autoRenewing"`
	PriceCurrencyCode    string `json:"priceCurrencyCode"`
	PriceAmountMicros    string `json:"priceAmountMicros"`
	PaymentState         int    `json:"paymentState"`
	CancelReason         int    `json:"cancelReason"`
	OrderID              string `json:"orderId"`
	AcknowledgementState int    `json:"acknowledgementState"`
}

type GoogleRTDNPayload struct {
	Version         string `json:"version"`
	PackageName     string `json:"packageName"`
	EventTimeMillis string `json:"eventTimeMillis"`
	SubscriptionNotification *struct {
		Version          string `json:"version"`
		NotificationType int    `json:"notificationType"`
		PurchaseToken    string `json:"purchaseToken"`
		SubscriptionID   string `json:"subscriptionId"`
	} `json:"subscriptionNotification"`
}

func NewGoogleIAPVerifier(packageName string, serviceAccountJSON json.RawMessage) *GoogleIAPVerifier {
	return &GoogleIAPVerifier{
		packageName:    packageName,
		serviceAccount: serviceAccountJSON,
		httpClient:     &http.Client{Timeout: 30 * time.Second},
	}
}

// VerifySubscription verifies a Google Play subscription purchase
func (v *GoogleIAPVerifier) VerifySubscription(ctx context.Context, subscriptionID, purchaseToken string) (*GoogleSubscriptionInfo, error) {
	// TODO: Implement OAuth2 service account auth to get access token
	// For now, placeholder

	url := fmt.Sprintf(
		"https://androidpublisher.googleapis.com/androidpublisher/v3/applications/%s/purchases/subscriptions/%s/tokens/%s",
		v.packageName, subscriptionID, purchaseToken,
	)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	// req.Header.Set("Authorization", "Bearer "+v.accessToken)

	resp, err := v.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("verify subscription: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("google play API error (status %d): %s", resp.StatusCode, string(body))
	}

	var info GoogleSubscriptionInfo
	if err := json.Unmarshal(body, &info); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}

	return &info, nil
}

// AcknowledgeSubscription acknowledges a subscription purchase
func (v *GoogleIAPVerifier) AcknowledgeSubscription(ctx context.Context, subscriptionID, purchaseToken string) error {
	url := fmt.Sprintf(
		"https://androidpublisher.googleapis.com/androidpublisher/v3/applications/%s/purchases/subscriptions/%s/tokens/%s:acknowledge",
		v.packageName, subscriptionID, purchaseToken,
	)

	req, err := http.NewRequestWithContext(ctx, "POST", url, nil)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	resp, err := v.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("acknowledge: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("acknowledge failed (status %d): %s", resp.StatusCode, string(body))
	}

	return nil
}

// ParseRTDN parses a Google Play Real-Time Developer Notification
func (v *GoogleIAPVerifier) ParseRTDN(data []byte) (*GoogleRTDNPayload, error) {
	var payload GoogleRTDNPayload
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, fmt.Errorf("unmarshal RTDN: %w", err)
	}
	return &payload, nil
}
