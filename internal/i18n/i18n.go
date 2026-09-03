package i18n

import (
	"embed"
	"encoding/json"
	"fmt"
	"sync"
)

//go:embed locales/*.json
var localeFS embed.FS

const DefaultLocale = "en"

var (
	mu       sync.RWMutex
	locale   = DefaultLocale
	source   = "default"
	catalogs map[string]map[string]string
)

func init() {
	if err := loadCatalogs(); err != nil {
		panic(fmt.Sprintf("i18n: load catalogs: %v", err))
	}
}

func loadCatalogs() error {
	entries, err := localeFS.ReadDir("locales")
	if err != nil {
		return err
	}
	catalogs = make(map[string]map[string]string, len(entries))
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		code := e.Name()
		if len(code) > 5 && code[len(code)-5:] == ".json" {
			code = code[:len(code)-5]
		}
		data, err := localeFS.ReadFile("locales/" + e.Name())
		if err != nil {
			return err
		}
		var messages map[string]string
		if err := json.Unmarshal(data, &messages); err != nil {
			return fmt.Errorf("parse %s: %w", e.Name(), err)
		}
		catalogs[code] = messages
	}
	return nil
}

// SetLocale sets the active locale code.
func SetLocale(code string) error {
	mu.Lock()
	defer mu.Unlock()
	if _, ok := catalogs[code]; !ok {
		return fmt.Errorf("unknown locale %q", code)
	}
	locale = code
	return nil
}

// SetSource records how the locale was resolved (flag, config, default).
func SetSource(s string) {
	mu.Lock()
	defer mu.Unlock()
	source = s
}

// ActiveLocale returns the active locale code.
func ActiveLocale() string {
	mu.RLock()
	defer mu.RUnlock()
	return locale
}

// ActiveSource returns flag, config, or default.
func ActiveSource() string {
	mu.RLock()
	defer mu.RUnlock()
	return source
}

// T returns a translated message; falls back to English then the key.
func T(key string, args ...any) string {
	mu.RLock()
	defer mu.RUnlock()
	msg := lookup(locale, key)
	if msg == "" && locale != DefaultLocale {
		msg = lookup(DefaultLocale, key)
	}
	if msg == "" {
		msg = key
	}
	if len(args) > 0 {
		return fmt.Sprintf(msg, args...)
	}
	return msg
}

func lookup(code, key string) string {
	if cat, ok := catalogs[code]; ok {
		return cat[key]
	}
	return ""
}

// CatalogKeys returns all keys for a locale (for tests).
func CatalogKeys(code string) []string {
	mu.RLock()
	defer mu.RUnlock()
	cat := catalogs[code]
	keys := make([]string, 0, len(cat))
	for k := range cat {
		keys = append(keys, k)
	}
	return keys
}

// Message returns raw message for locale/key.
func Message(code, key string) string {
	mu.RLock()
	defer mu.RUnlock()
	return lookup(code, key)
}
