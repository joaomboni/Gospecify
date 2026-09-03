package domain

import "testing"

func TestBuildFeatureSlug(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"continuaProjeto", "feature-continuaprojeto"},
		{"continua-projeto", "feature-continua-projeto"},
		{"feature-idioma", "feature-idioma"},
		{"  my feature  ", "feature-my-feature"},
	}
	for _, tt := range tests {
		got, err := BuildFeatureSlug(tt.in)
		if err != nil {
			t.Fatalf("BuildFeatureSlug(%q): %v", tt.in, err)
		}
		if got != tt.want {
			t.Fatalf("BuildFeatureSlug(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestBuildFeatureSlugEmpty(t *testing.T) {
	if _, err := BuildFeatureSlug(""); err == nil {
		t.Fatal("expected error for empty name")
	}
}

func TestBuildFeatureSlugInvalid(t *testing.T) {
	if _, err := BuildFeatureSlug("!!!"); err == nil {
		t.Fatal("expected error for invalid slug")
	}
}
