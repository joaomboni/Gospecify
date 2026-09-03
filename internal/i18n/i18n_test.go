package i18n

import (
	"testing"
)

func TestNormalizeCode(t *testing.T) {
	tests := []struct {
		in      string
		want    string
		wantErr bool
	}{
		{"en", "en", false},
		{"pt-BR", "pt", false},
		{"es", "es", false},
		{"xx", "", true},
		{"", "", true},
	}
	for _, tt := range tests {
		got, err := NormalizeCode(tt.in)
		if (err != nil) != tt.wantErr {
			t.Fatalf("NormalizeCode(%q) err=%v wantErr=%v", tt.in, err, tt.wantErr)
		}
		if got != tt.want {
			t.Fatalf("NormalizeCode(%q)=%q want %q", tt.in, got, tt.want)
		}
	}
}

func TestResolveLang(t *testing.T) {
	code, src, err := ResolveLang("pt", "")
	if err != nil || code != "pt" || src != "flag" {
		t.Fatalf("flag: code=%s src=%s err=%v", code, src, err)
	}
	code, src, err = ResolveLang("", "es")
	if err != nil || code != "es" || src != "config" {
		t.Fatalf("config: code=%s src=%s err=%v", code, src, err)
	}
	code, src, err = ResolveLang("", "")
	if err != nil || code != "en" || src != "default" {
		t.Fatalf("default: code=%s src=%s err=%v", code, src, err)
	}
}

func TestTFallback(t *testing.T) {
	_ = SetLocale("pt")
	msg := T("init.success.title")
	if msg != "GoSpecify inicializado com sucesso." {
		t.Fatalf("got %q", msg)
	}
}

func TestAllLocalesHaveSameKeys(t *testing.T) {
	enKeys := CatalogKeys("en")
	for _, loc := range []string{"es", "pt"} {
		other := CatalogKeys(loc)
		if len(other) != len(enKeys) {
			t.Fatalf("key count mismatch en=%d %s=%d", len(enKeys), loc, len(other))
		}
		enSet := make(map[string]struct{}, len(enKeys))
		for _, k := range enKeys {
			enSet[k] = struct{}{}
		}
		for _, k := range other {
			if _, ok := enSet[k]; !ok {
				t.Fatalf("missing key %s in %s", k, loc)
			}
		}
	}
}

func TestFallbackToEnglish(t *testing.T) {
	_ = SetLocale("pt")
	// nonexistent key should fall back to key name
	if T("nonexistent.key.xyz") != "nonexistent.key.xyz" {
		t.Fatal("expected key as fallback")
	}
}
