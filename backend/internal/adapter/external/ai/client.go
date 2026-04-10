package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Provider string

const (
	ProviderAnthropic Provider = "anthropic"
	ProviderOpenAI    Provider = "openai"
)

type Client struct {
	provider   Provider
	apiKey     string
	model      string
	httpClient *http.Client
}

type GenerateRequest struct {
	Sign    string
	Tier    string                 // "free" or "premium"
	Locale  string
	Type    string                 // "daily", "chaos", "compatibility_narrative"
	Context map[string]interface{} // extra context (e.g., transit data, partner sign)
}

type GenerateResponse struct {
	Content    string
	TokensUsed int
}

func NewClient(provider Provider, apiKey, model string) *Client {
	return &Client{
		provider:   provider,
		apiKey:     apiKey,
		model:      model,
		httpClient: &http.Client{Timeout: 60 * time.Second},
	}
}

// GenerateHoroscope generates horoscope content using AI
func (c *Client) GenerateHoroscope(ctx context.Context, req GenerateRequest) (*GenerateResponse, error) {
	prompt := buildHoroscopePrompt(req)

	switch c.provider {
	case ProviderAnthropic:
		return c.callAnthropic(ctx, prompt)
	case ProviderOpenAI:
		return c.callOpenAI(ctx, prompt)
	default:
		return nil, fmt.Errorf("unsupported AI provider: %s", c.provider)
	}
}

// GenerateBatchHoroscopes generates horoscopes for all 12 signs
func (c *Client) GenerateBatchHoroscopes(ctx context.Context, tier, locale, contentType string) (map[string]*GenerateResponse, error) {
	signs := []string{"aries", "taurus", "gemini", "cancer", "leo", "virgo", "libra", "scorpio", "sagittarius", "capricorn", "aquarius", "pisces"}
	results := make(map[string]*GenerateResponse)

	for _, sign := range signs {
		select {
		case <-ctx.Done():
			return results, ctx.Err()
		default:
		}

		resp, err := c.GenerateHoroscope(ctx, GenerateRequest{
			Sign:   sign,
			Tier:   tier,
			Locale: locale,
			Type:   contentType,
		})
		if err != nil {
			return results, fmt.Errorf("failed to generate for %s: %w", sign, err)
		}
		results[sign] = resp
	}

	return results, nil
}

// GenerateCompatibilityNarrative generates a compatibility analysis narrative
func (c *Client) GenerateCompatibilityNarrative(ctx context.Context, sign1, sign2, dimension, locale string, score float64) (*GenerateResponse, error) {
	prompt := buildCompatibilityPrompt(sign1, sign2, dimension, locale, score)

	switch c.provider {
	case ProviderAnthropic:
		return c.callAnthropic(ctx, prompt)
	case ProviderOpenAI:
		return c.callOpenAI(ctx, prompt)
	default:
		return nil, fmt.Errorf("unsupported AI provider: %s", c.provider)
	}
}

func buildHoroscopePrompt(req GenerateRequest) string {
	base := fmt.Sprintf("Generate a daily horoscope for %s zodiac sign.", req.Sign)

	switch req.Type {
	case "daily":
		if req.Tier == "premium" {
			base += " Include detailed planetary influences, specific advice for career/love/health, and lucky numbers/colors. Be insightful and specific (200-300 words)."
		} else {
			base += " Keep it concise, positive, and general (80-120 words)."
		}
	case "chaos":
		base = fmt.Sprintf("Generate a brutally honest, roast-style horoscope for %s. Be funny, savage but not mean-spirited. Call out their zodiac stereotypes. Keep it entertaining (100-150 words).", req.Sign)
	case "compatibility_narrative":
		base = "Generate a compatibility narrative."
	}

	if req.Locale != "en" {
		base += fmt.Sprintf(" Write the response in %s language.", localeToLanguage(req.Locale))
	}

	return base
}

func buildCompatibilityPrompt(sign1, sign2, dimension, locale string, score float64) string {
	prompt := fmt.Sprintf(
		"Analyze the %s compatibility between %s and %s (score: %.0f/100). "+
			"Explain their dynamic in this dimension, strengths, challenges, and advice. "+
			"Be specific to these signs' traits. (150-200 words)",
		dimension, sign1, sign2, score,
	)

	if locale != "en" {
		prompt += fmt.Sprintf(" Write in %s language.", localeToLanguage(locale))
	}

	return prompt
}

func localeToLanguage(locale string) string {
	languages := map[string]string{
		"tr": "Turkish", "es": "Spanish", "de": "German",
		"fr": "French", "it": "Italian", "ar": "Arabic", "fa": "Persian",
	}
	if lang, ok := languages[locale]; ok {
		return lang
	}
	return "English"
}

// Anthropic Claude API
func (c *Client) callAnthropic(ctx context.Context, prompt string) (*GenerateResponse, error) {
	body := map[string]interface{}{
		"model":      c.model,
		"max_tokens": 1024,
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", "https://api.anthropic.com/v1/messages", bytes.NewReader(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", c.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("API call failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("anthropic API error (status %d): %s", resp.StatusCode, string(respBody))
	}

	var result struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
		Usage struct {
			InputTokens  int `json:"input_tokens"`
			OutputTokens int `json:"output_tokens"`
		} `json:"usage"`
	}

	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}

	if len(result.Content) == 0 {
		return nil, fmt.Errorf("empty response from Anthropic")
	}

	return &GenerateResponse{
		Content:    result.Content[0].Text,
		TokensUsed: result.Usage.InputTokens + result.Usage.OutputTokens,
	}, nil
}

// OpenAI API
func (c *Client) callOpenAI(ctx context.Context, prompt string) (*GenerateResponse, error) {
	body := map[string]interface{}{
		"model":      c.model,
		"max_tokens": 1024,
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", "https://api.openai.com/v1/chat/completions", bytes.NewReader(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("API call failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("openai API error (status %d): %s", resp.StatusCode, string(respBody))
	}

	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Usage struct {
			TotalTokens int `json:"total_tokens"`
		} `json:"usage"`
	}

	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}

	if len(result.Choices) == 0 {
		return nil, fmt.Errorf("empty response from OpenAI")
	}

	return &GenerateResponse{
		Content:    result.Choices[0].Message.Content,
		TokensUsed: result.Usage.TotalTokens,
	}, nil
}
