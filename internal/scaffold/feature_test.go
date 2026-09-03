package scaffold

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gospecify/gospecify/internal/domain"
)

func TestRunCreateFeature(t *testing.T) {
	root := t.TempDir()
	optsInit := domain.InitOptions{
		ProjectName: "demo",
		TargetDir:   root,
		Integration: mustIntegration(t, "generic"),
		FeatureSlug: domain.DefaultFeatureSlug,
		Locale:      "en",
	}
	if err := RunInit(optsInit); err != nil {
		t.Fatal(err)
	}

	opts := domain.CreateFeatureOptions{
		ProjectRoot: root,
		FeatureSlug: "feature-continua-projeto",
		Locale:      "pt",
	}
	if err := RunCreateFeature(opts); err != nil {
		t.Fatal(err)
	}

	specPath := filepath.Join(root, ".specify", "specs", "feature-continua-projeto", "spec.md")
	data, err := os.ReadFile(specPath)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if !strings.Contains(text, "Histórias de usuário") {
		t.Fatalf("expected Portuguese template: %s", text)
	}
}

func TestRunCreateFeatureAlreadyExists(t *testing.T) {
	root := t.TempDir()
	optsInit := domain.InitOptions{
		ProjectName: "demo",
		TargetDir:   root,
		Integration: mustIntegration(t, "generic"),
		FeatureSlug: domain.DefaultFeatureSlug,
		Locale:      "en",
	}
	if err := RunInit(optsInit); err != nil {
		t.Fatal(err)
	}

	opts := domain.CreateFeatureOptions{
		ProjectRoot: root,
		FeatureSlug: "feature-dup",
		Locale:      "en",
	}
	if err := RunCreateFeature(opts); err != nil {
		t.Fatal(err)
	}
	if err := RunCreateFeature(opts); err == nil {
		t.Fatal("expected error when feature exists")
	}
}

func mustIntegration(t *testing.T, key string) domain.Integration {
	t.Helper()
	i, err := domain.IntegrationByKey(key)
	if err != nil {
		t.Fatal(err)
	}
	return i
}
