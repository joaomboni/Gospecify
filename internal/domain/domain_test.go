package domain

import "testing"

func TestValidateSlug(t *testing.T) {
	tests := []struct {
		name    string
		slug    string
		wantErr bool
	}{
		{"valid simple", "myproject", false},
		{"valid kebab", "feature-inicial", false},
		{"valid with numbers", "test-proj-01", false},
		{"empty", "", true},
		{"path traversal", "../evil", true},
		{"spaces", "My Project", true},
		{"uppercase", "MyProject", true},
		{"slash", "a/b", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateSlug(tt.slug)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ValidateSlug(%q) error = %v, wantErr %v", tt.slug, err, tt.wantErr)
			}
		})
	}
}

func TestIntegrationByKey(t *testing.T) {
	i, err := IntegrationByKey("cursor-agent")
	if err != nil {
		t.Fatal(err)
	}
	if i.DisplayName != "Cursor" {
		t.Fatalf("got %q", i.DisplayName)
	}
	if _, err := IntegrationByKey("invalid"); err == nil {
		t.Fatal("expected error")
	}
}
