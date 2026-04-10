package i18n

import (
	"embed"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
)

//go:embed locales/*.json
var localeFS embed.FS

type Translator struct {
	mu       sync.RWMutex
	messages map[string]map[string]string // locale -> key -> value
	fallback string
}

var defaultTranslator *Translator

func Init(fallback string) error {
	t := &Translator{
		messages: make(map[string]map[string]string),
		fallback: fallback,
	}

	locales := []string{"en", "tr", "es", "de", "fr", "it", "ar", "fa"}
	for _, loc := range locales {
		data, err := localeFS.ReadFile(fmt.Sprintf("locales/%s.json", loc))
		if err != nil {
			continue // Locale file not found, skip
		}
		var msgs map[string]string
		if err := json.Unmarshal(data, &msgs); err != nil {
			return fmt.Errorf("parse %s locale: %w", loc, err)
		}
		t.messages[loc] = msgs
	}

	defaultTranslator = t
	return nil
}

func T(locale, key string) string {
	if defaultTranslator == nil {
		return key
	}
	return defaultTranslator.Translate(locale, key)
}

func (t *Translator) Translate(locale, key string) string {
	t.mu.RLock()
	defer t.mu.RUnlock()

	// Try exact locale
	if msgs, ok := t.messages[locale]; ok {
		if val, ok := msgs[key]; ok {
			return val
		}
	}

	// Try language part only (e.g., "tr-TR" -> "tr")
	if idx := strings.IndexByte(locale, '-'); idx > 0 {
		lang := locale[:idx]
		if msgs, ok := t.messages[lang]; ok {
			if val, ok := msgs[key]; ok {
				return val
			}
		}
	}

	// Fallback
	if msgs, ok := t.messages[t.fallback]; ok {
		if val, ok := msgs[key]; ok {
			return val
		}
	}

	return key
}

func SupportedLocales() []string {
	return []string{"en", "tr", "es", "de", "fr", "it", "ar", "fa"}
}

func IsRTL(locale string) bool {
	return locale == "ar" || locale == "fa"
}
